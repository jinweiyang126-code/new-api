package qoder

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	taskdto "github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/relay/channel"
	"github.com/QuantumNous/new-api/relay/channel/task/taskcommon"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/billing_setting"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

// Qoder torch VideoGen API:
//   POST {base}/tasks
//   GET  {base}/tasks/{id}
// Base URL default: https://api.qoder.com/api/v1/torch

type InputReference struct {
	Type     string `json:"type"`
	ImageURL string `json:"image_url,omitempty"`
}

type VideoRequest struct {
	Model          string          `json:"model"`
	Prompt         string          `json:"prompt"`
	Seconds        *int            `json:"seconds,omitempty"`
	Resolution     string          `json:"resolution,omitempty"`
	Ratio          string          `json:"ratio,omitempty"`
	Audio          *bool           `json:"audio,omitempty"`
	DynamicRange   string          `json:"dynamic_range,omitempty"`
	InputReference *InputReference `json:"input_reference,omitempty"`
}

type APIError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code"`
}

type VideoResponse struct {
	ID           string          `json:"id"`
	TaskID       string          `json:"task_id,omitempty"`
	Object       string          `json:"object,omitempty"`
	Model        string          `json:"model,omitempty"`
	Status       string          `json:"status,omitempty"`
	Progress     int             `json:"progress,omitempty"`
	CreatedAt    int64           `json:"created_at,omitempty"`
	CompletedAt  int64           `json:"completed_at,omitempty"`
	ExpiresAt    int64           `json:"expires_at,omitempty"`
	Prompt       string          `json:"prompt,omitempty"`
	Seconds      dto.StringValue `json:"seconds,omitempty"`
	Resolution   string          `json:"resolution,omitempty"`
	VideoURL     string          `json:"video_url,omitempty"`
	DynamicRange string          `json:"dynamic_range,omitempty"`
	Error        *APIError       `json:"error,omitempty"`
	Usage        *Usage          `json:"usage,omitempty"`
}

type Usage struct {
	Credits float64 `json:"credits,omitempty"`
}

type Metadata struct {
	Resolution   *string `json:"resolution,omitempty"`
	Ratio        *string `json:"ratio,omitempty"`
	Duration     *int    `json:"duration,omitempty"`
	Audio        *bool   `json:"audio,omitempty"`
	DynamicRange *string `json:"dynamic_range,omitempty"`
	HDR          *bool   `json:"hdr,omitempty"`
}

type TaskAdaptor struct {
	taskcommon.BaseBilling
	ChannelType int
	apiKey      string
	baseURL     string
}

func (a *TaskAdaptor) Init(info *relaycommon.RelayInfo) {
	if info == nil || !info.HasChannelMeta() {
		return
	}
	a.ChannelType = info.ChannelType
	a.baseURL = strings.TrimRight(info.ChannelBaseUrl, "/")
	if a.baseURL == "" {
		a.baseURL = defaultBaseURL
	}
	a.apiKey = info.ApiKey
}

func (a *TaskAdaptor) ValidateRequestAndSetAction(c *gin.Context, info *relaycommon.RelayInfo) (taskErr *taskdto.TaskError) {
	return relaycommon.ValidateMultipartDirect(c, info)
}

func (a *TaskAdaptor) BuildRequestURL(info *relaycommon.RelayInfo) (string, error) {
	base := a.baseURL
	if base == "" {
		base = defaultBaseURL
	}
	return strings.TrimRight(base, "/") + "/tasks", nil
}

func (a *TaskAdaptor) BuildRequestHeader(c *gin.Context, req *http.Request, info *relaycommon.RelayInfo) error {
	req.Header.Set("Authorization", "Bearer "+a.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	return nil
}

func (a *TaskAdaptor) BuildRequestBody(c *gin.Context, info *relaycommon.RelayInfo) (io.Reader, error) {
	taskReq, err := relaycommon.GetTaskRequest(c)
	if err != nil {
		return nil, errors.Wrap(err, "get_task_request_failed")
	}
	qoderReq, err := a.convertToQoderRequest(info, taskReq)
	if err != nil {
		return nil, errors.Wrap(err, "convert_to_qoder_request_failed")
	}
	logger.LogJson(c, "qoder video request body", qoderReq)
	bodyBytes, err := common.Marshal(qoderReq)
	if err != nil {
		return nil, errors.Wrap(err, "marshal_qoder_request_failed")
	}
	return bytes.NewReader(bodyBytes), nil
}

func firstTaskImage(req relaycommon.TaskSubmitReq) string {
	if image := strings.TrimSpace(req.Image); image != "" {
		return image
	}
	for _, image := range req.Images {
		if trimmed := strings.TrimSpace(image); trimmed != "" {
			return trimmed
		}
	}
	return strings.TrimSpace(req.InputReference)
}

func isPrimeModel(modelName string) bool {
	return strings.Contains(strings.ToLower(modelName), primeModelMarker)
}

func requests4K(raw string) bool {
	s := strings.ToUpper(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "*", "X")
	return strings.Contains(s, "4K") || strings.Contains(s, "2160") || strings.Contains(s, "3840")
}

func normalizeResolution(raw string) string {
	s := strings.ToUpper(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "*", "X")
	switch {
	case strings.Contains(s, "4K") || strings.Contains(s, "2160") || strings.Contains(s, "3840"):
		return resolution4K
	case strings.Contains(s, "1080"):
		return resolution1080P
	case strings.Contains(s, "480"):
		return resolution480P
	case strings.Contains(s, "720"):
		return resolution720P
	default:
		return resolution720P
	}
}

func inferRatio(size string) string {
	s := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(size), "*", "x"))
	parts := strings.Split(s, "x")
	if len(parts) != 2 {
		return "16:9"
	}
	w, errW := strconv.Atoi(strings.TrimSpace(parts[0]))
	h, errH := strconv.Atoi(strings.TrimSpace(parts[1]))
	if errW != nil || errH != nil || w <= 0 || h <= 0 {
		return "16:9"
	}
	if w == h {
		return "1:1"
	}
	if h > w {
		return "9:16"
	}
	return "16:9"
}

func resolutionMultiplier(resolution string) float64 {
	switch strings.ToUpper(strings.TrimSpace(resolution)) {
	case resolution480P:
		return 1
	case resolution1080P:
		return 4
	case resolution4K:
		return 8
	default:
		return 2
	}
}

func isHTTPURL(raw string) bool {
	lower := strings.ToLower(strings.TrimSpace(raw))
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}

func metadataWantsHDR(req relaycommon.TaskSubmitReq, meta Metadata) bool {
	if meta.HDR != nil && *meta.HDR {
		return true
	}
	if meta.DynamicRange != nil && strings.EqualFold(strings.TrimSpace(*meta.DynamicRange), dynamicRangeHDR) {
		return true
	}
	if req.Metadata == nil {
		return false
	}
	if v, ok := req.Metadata["hdr"]; ok {
		switch typed := v.(type) {
		case bool:
			return typed
		case float64:
			return typed != 0
		case int:
			return typed != 0
		case string:
			s := strings.ToLower(strings.TrimSpace(typed))
			return s == "1" || s == "true" || s == "yes" || s == "on" || s == "hdr"
		}
	}
	if v, ok := req.Metadata["dynamic_range"].(string); ok {
		return strings.EqualFold(strings.TrimSpace(v), dynamicRangeHDR)
	}
	return false
}

func (a *TaskAdaptor) convertToQoderRequest(info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) (*VideoRequest, error) {
	upstreamModel := req.Model
	if info != nil && info.HasChannelMeta() && info.IsModelMapped {
		upstreamModel = info.UpstreamModelName
	}
	upstreamModel = strings.TrimSpace(upstreamModel)
	if upstreamModel == "" {
		return nil, fmt.Errorf("model is required")
	}

	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return nil, fmt.Errorf("prompt is required")
	}

	prime := isPrimeModel(upstreamModel)
	seconds := defaultSeconds
	if req.Duration > 0 {
		seconds = req.Duration
	} else if req.Seconds != "" {
		parsed, err := strconv.Atoi(req.Seconds)
		if err != nil {
			return nil, errors.Wrap(err, "convert seconds to int failed")
		}
		seconds = parsed
	}

	resolution := resolution720P
	ratio := "16:9"
	if req.Size != "" {
		if !prime && requests4K(req.Size) {
			return nil, fmt.Errorf("4K is only supported on video_happywan_prime")
		}
		resolution = normalizeResolution(req.Size)
		ratio = inferRatio(req.Size)
	}

	audioTrue := true
	qoderReq := &VideoRequest{
		Model:      upstreamModel,
		Prompt:     prompt,
		Resolution: resolution,
		Ratio:      ratio,
		Audio:      &audioTrue,
	}

	firstFrame := firstTaskImage(req)
	if firstFrame != "" {
		if !isHTTPURL(firstFrame) {
			return nil, fmt.Errorf("first-frame image must be an HTTP(S) URL")
		}
		qoderReq.InputReference = &InputReference{
			Type:     firstFrameType,
			ImageURL: firstFrame,
		}
	}

	var meta Metadata
	if req.Metadata != nil {
		if metaBytes, err := common.Marshal(req.Metadata); err == nil {
			_ = common.Unmarshal(metaBytes, &meta)
		}
		if meta.Resolution != nil {
			if !prime && requests4K(*meta.Resolution) {
				return nil, fmt.Errorf("4K is only supported on video_happywan_prime")
			}
			qoderReq.Resolution = normalizeResolution(*meta.Resolution)
		}
		if meta.Ratio != nil && strings.TrimSpace(*meta.Ratio) != "" {
			qoderReq.Ratio = strings.TrimSpace(*meta.Ratio)
		}
		if meta.Duration != nil {
			seconds = *meta.Duration
		}
		if meta.Audio != nil {
			qoderReq.Audio = meta.Audio
		}
	}

	if seconds == 0 {
		seconds = defaultSeconds
	}
	if seconds < minSeconds || seconds > maxSeconds {
		return nil, fmt.Errorf("seconds must be between %d and %d", minSeconds, maxSeconds)
	}
	qoderReq.Seconds = &seconds

	if metadataWantsHDR(req, meta) {
		if !prime {
			return nil, fmt.Errorf("HDR is only supported on video_happywan_prime")
		}
		qoderReq.DynamicRange = dynamicRangeHDR
	}
	if qoderReq.Resolution == resolution4K && !prime {
		return nil, fmt.Errorf("4K is only supported on video_happywan_prime")
	}
	return qoderReq, nil
}

func (a *TaskAdaptor) EstimateBilling(c *gin.Context, info *relaycommon.RelayInfo) map[string]float64 {
	taskReq, err := relaycommon.GetTaskRequest(c)
	if err != nil {
		return nil
	}
	qoderReq, err := a.convertToQoderRequest(info, taskReq)
	if err != nil || qoderReq.Seconds == nil {
		return nil
	}
	seconds := float64(*qoderReq.Seconds)
	if seconds <= 0 {
		seconds = defaultSeconds
	}
	modelName := info.OriginModelName
	if modelName == "" {
		modelName = info.UpstreamModelName
	}
	if billing_setting.GetBillingMode(modelName) == billing_setting.BillingModeTieredExpr {
		usage := map[string]float64{
			"seconds":        seconds,
			"output_seconds": seconds,
		}
		if qoderReq.DynamicRange == dynamicRangeHDR {
			usage["hdr"] = 1
		}
		return usage
	}
	otherRatios := map[string]float64{"seconds": seconds}
	if mult := resolutionMultiplier(qoderReq.Resolution); mult != 1 {
		otherRatios["size"] = mult
	}
	return otherRatios
}

func (a *TaskAdaptor) AdjustBillingOnComplete(task *model.Task, taskResult *relaycommon.TaskInfo) int {
	if task == nil {
		return 0
	}
	bc := task.PrivateData.BillingContext
	if bc == nil {
		return 0
	}

	seconds, resolution, hdr := extractQoderUsage(task, taskResult, bc)
	if seconds <= 0 {
		return 0
	}
	if resolution == "" {
		resolution = "720p"
	}
	groupRatio := bc.GroupRatio
	if groupRatio <= 0 {
		groupRatio = 1
	}

	if bc.TaskExprMode && strings.TrimSpace(bc.ExprString) != "" {
		usage := billingexpr.TaskUsage{
			Seconds:       seconds,
			Duration:      seconds,
			OutputSeconds: seconds,
			Resolution:    strings.ToLower(normalizeResolution(resolution)),
			Audio:         bc.TaskAudio,
			HDR:           hdr,
		}
		rawUSD, _, err := billingexpr.RunExprWithUsage(bc.ExprString, billingexpr.TokenParams{}, billingexpr.RequestInput{}, usage)
		if err != nil || rawUSD < 0 {
			return 0
		}
		quota, err := billingexpr.QuotaRoundStrict(rawUSD * groupRatio * common.QuotaPerUnit)
		if err != nil || quota <= 0 {
			return 0
		}
		return quota
	}

	if bc.ModelPrice <= 0 {
		return 0
	}
	resMult := resolutionMultiplier(normalizeResolution(resolution))
	if bc.OtherRatios != nil {
		if v, ok := bc.OtherRatios["size"]; ok && v > 0 {
			resMult = v
		}
	}
	quota, err := billingexpr.QuotaRoundStrict(bc.ModelPrice * seconds * resMult * groupRatio * common.QuotaPerUnit)
	if err != nil || quota <= 0 {
		return 0
	}
	return quota
}

func extractQoderUsage(task *model.Task, taskResult *relaycommon.TaskInfo, bc *model.TaskBillingContext) (seconds float64, resolution string, hdr float64) {
	if bc != nil {
		seconds = bc.TaskSeconds
		resolution = bc.TaskResolution
		hdr = bc.TaskHDR
		if seconds <= 0 {
			if v, ok := bc.OtherRatios["seconds"]; ok && v > 0 {
				seconds = v
			}
		}
	}
	if taskResult != nil && taskResult.HasUpstreamUsage && taskResult.OutputSeconds > 0 {
		seconds = taskResult.OutputSeconds
		if taskResult.Resolution != "" {
			resolution = taskResult.Resolution
		}
	}
	if task != nil && len(task.Data) > 0 {
		var resp VideoResponse
		if err := common.Unmarshal(task.Data, &resp); err == nil {
			if parsed, err := strconv.ParseFloat(strings.TrimSpace(string(resp.Seconds)), 64); err == nil && parsed > 0 {
				seconds = parsed
			}
			if resp.Resolution != "" {
				resolution = resp.Resolution
			}
			if strings.EqualFold(resp.DynamicRange, dynamicRangeHDR) {
				hdr = 1
			}
		}
	}
	return seconds, resolution, hdr
}

func (a *TaskAdaptor) DoRequest(c *gin.Context, info *relaycommon.RelayInfo, requestBody io.Reader) (*http.Response, error) {
	return channel.DoTaskApiRequest(a, c, info, requestBody)
}

func (a *TaskAdaptor) DoResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (taskID string, taskData []byte, taskErr *taskdto.TaskError) {
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		taskErr = service.TaskErrorWrapper(err, "read_response_body_failed", http.StatusInternalServerError)
		return
	}
	_ = resp.Body.Close()

	var qoderResp VideoResponse
	if err := common.Unmarshal(responseBody, &qoderResp); err != nil {
		taskErr = service.TaskErrorWrapper(errors.Wrapf(err, "body: %s", responseBody), "unmarshal_response_body_failed", http.StatusInternalServerError)
		return
	}
	if qoderResp.Error != nil && qoderResp.Error.Message != "" {
		status := resp.StatusCode
		if status < 400 {
			status = http.StatusBadRequest
		}
		taskErr = service.TaskErrorWrapper(fmt.Errorf("%s", qoderResp.Error.Message), "qoder_api_error", status)
		return
	}
	upstreamID := qoderResp.ID
	if upstreamID == "" {
		upstreamID = qoderResp.TaskID
	}
	if upstreamID == "" {
		taskErr = service.TaskErrorWrapper(fmt.Errorf("task_id is empty, body: %s", responseBody), "invalid_response", http.StatusInternalServerError)
		return
	}

	openAIResp := dto.NewOpenAIVideo()
	openAIResp.ID = info.PublicTaskID
	openAIResp.TaskID = info.PublicTaskID
	openAIResp.Model = c.GetString("model")
	if openAIResp.Model == "" && info != nil {
		openAIResp.Model = info.OriginModelName
	}
	openAIResp.Status = convertStatus(qoderResp.Status)
	openAIResp.CreatedAt = common.GetTimestamp()
	c.JSON(http.StatusOK, openAIResp)
	return upstreamID, responseBody, nil
}

func (a *TaskAdaptor) FetchTask(baseUrl, key string, body map[string]any, proxy string) (*http.Response, error) {
	taskID, ok := body["task_id"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid task_id")
	}
	base := strings.TrimRight(baseUrl, "/")
	if base == "" {
		base = defaultBaseURL
	}
	uri := fmt.Sprintf("%s/tasks/%s", base, taskID)
	req, err := http.NewRequest(http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Accept", "application/json")
	client, err := service.GetHttpClientWithProxy(proxy)
	if err != nil {
		return nil, fmt.Errorf("new proxy http client failed: %w", err)
	}
	return client.Do(req)
}

func (a *TaskAdaptor) GetModelList() []string {
	return ModelList
}

func (a *TaskAdaptor) GetChannelName() string {
	return ChannelName
}

func (a *TaskAdaptor) ParseTaskResult(respBody []byte) (*relaycommon.TaskInfo, error) {
	var qoderResp VideoResponse
	if err := common.Unmarshal(respBody, &qoderResp); err != nil {
		return nil, errors.Wrap(err, "unmarshal task result failed")
	}

	taskResult := relaycommon.TaskInfo{Code: 0}
	switch strings.ToLower(qoderResp.Status) {
	case "queued", "pending":
		taskResult.Status = model.TaskStatusQueued
	case "in_progress", "processing":
		taskResult.Status = model.TaskStatusInProgress
	case "completed":
		taskResult.Status = model.TaskStatusSuccess
		taskResult.Url = qoderResp.VideoURL
		if parsed, err := strconv.ParseFloat(strings.TrimSpace(string(qoderResp.Seconds)), 64); err == nil && parsed > 0 {
			taskResult.HasUpstreamUsage = true
			taskResult.OutputSeconds = parsed
		}
		if qoderResp.Resolution != "" {
			taskResult.Resolution = qoderResp.Resolution
		}
	case "failed", "cancelled", "canceled":
		taskResult.Status = model.TaskStatusFailure
		if qoderResp.Error != nil && qoderResp.Error.Message != "" {
			taskResult.Reason = qoderResp.Error.Message
		} else {
			taskResult.Reason = "task failed"
		}
	default:
		if qoderResp.Error != nil && qoderResp.Error.Message != "" {
			taskResult.Status = model.TaskStatusFailure
			taskResult.Reason = qoderResp.Error.Message
		} else {
			taskResult.Status = model.TaskStatusQueued
		}
	}
	if qoderResp.Progress > 0 && qoderResp.Progress < 100 {
		taskResult.Progress = fmt.Sprintf("%d%%", qoderResp.Progress)
	}
	return &taskResult, nil
}

func (a *TaskAdaptor) ConvertToOpenAIVideo(task *model.Task) ([]byte, error) {
	var qoderResp VideoResponse
	if err := common.Unmarshal(task.Data, &qoderResp); err != nil {
		return nil, errors.Wrap(err, "unmarshal qoder response failed")
	}

	openAIResp := dto.NewOpenAIVideo()
	openAIResp.ID = task.TaskID
	openAIResp.Status = convertStatus(qoderResp.Status)
	openAIResp.Model = task.Properties.OriginModelName
	openAIResp.SetProgressStr(task.Progress)
	openAIResp.CreatedAt = task.CreatedAt
	openAIResp.CompletedAt = task.UpdatedAt
	if qoderResp.VideoURL != "" {
		openAIResp.SetMetadata("url", qoderResp.VideoURL)
	}
	if qoderResp.Error != nil {
		openAIResp.Error = &dto.OpenAIVideoError{Code: qoderResp.Error.Code, Message: qoderResp.Error.Message}
	}
	return common.Marshal(openAIResp)
}

func convertStatus(status string) string {
	switch strings.ToLower(status) {
	case "queued", "pending":
		return dto.VideoStatusQueued
	case "in_progress", "processing":
		return dto.VideoStatusInProgress
	case "completed":
		return dto.VideoStatusCompleted
	case "failed", "cancelled", "canceled":
		return dto.VideoStatusFailed
	default:
		return dto.VideoStatusUnknown
	}
}
