package happywan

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

// HappyWan uses Alibaba Model Studio workspace hosts + DashScope async video-synthesis.
// Channel Base URL must be the workspace endpoint, e.g.
// https://{WorkspaceId}.ap-southeast-1.maas.aliyuncs.com

type MediaItem struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type VideoInput struct {
	Prompt string      `json:"prompt,omitempty"`
	Media  []MediaItem `json:"media,omitempty"`
}

type VideoParameters struct {
	ReferenceTaskType string `json:"reference_task_type,omitempty"`
	Resolution        string `json:"resolution,omitempty"`
	Ratio             string `json:"ratio,omitempty"`
	Duration          *int   `json:"duration,omitempty"`
	Audio             *bool  `json:"audio,omitempty"`
	ReturnLastFrame   *bool  `json:"return_last_frame,omitempty"`
	OutputFormat      string `json:"output_format,omitempty"`
	Watermark         *bool  `json:"watermark,omitempty"`
}

type VideoRequest struct {
	Model      string           `json:"model"`
	Input      VideoInput       `json:"input"`
	Parameters *VideoParameters `json:"parameters,omitempty"`
}

type Usage struct {
	VideoCount          dto.IntValue `json:"video_count,omitempty"`
	Duration            float64      `json:"duration,omitempty"`
	InputVideoDuration  float64      `json:"input_video_duration,omitempty"`
	OutputVideoDuration float64      `json:"output_video_duration,omitempty"`
	FPS                 dto.IntValue `json:"fps,omitempty"`
	SR                  dto.IntValue `json:"SR,omitempty"`
	Ratio               string       `json:"ratio,omitempty"`
	OutputFormat        string       `json:"output_format,omitempty"`
}

type VideoOutput struct {
	TaskID        string `json:"task_id"`
	TaskStatus    string `json:"task_status"`
	SubmitTime    string `json:"submit_time,omitempty"`
	ScheduledTime string `json:"scheduled_time,omitempty"`
	EndTime       string `json:"end_time,omitempty"`
	OrigPrompt    string `json:"orig_prompt,omitempty"`
	VideoURL      string `json:"video_url,omitempty"`
	Code          string `json:"code,omitempty"`
	Message       string `json:"message,omitempty"`
}

type VideoResponse struct {
	Output    VideoOutput `json:"output"`
	RequestID string      `json:"request_id"`
	Code      string      `json:"code,omitempty"`
	Message   string      `json:"message,omitempty"`
	Usage     *Usage      `json:"usage,omitempty"`
}

// Metadata overlays optional HappyWan fields from TaskSubmitReq.Metadata.
type Metadata struct {
	Media             []MediaItem `json:"media,omitempty"`
	ReferenceTaskType *string     `json:"reference_task_type,omitempty"`
	Resolution        *string     `json:"resolution,omitempty"`
	Ratio             *string     `json:"ratio,omitempty"`
	Duration          *int        `json:"duration,omitempty"`
	Audio             *bool       `json:"audio,omitempty"`
	ReturnLastFrame   *bool       `json:"return_last_frame,omitempty"`
	OutputFormat      *string     `json:"output_format,omitempty"`
	Watermark         *bool       `json:"watermark,omitempty"`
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
	a.apiKey = info.ApiKey
}

func (a *TaskAdaptor) ValidateRequestAndSetAction(c *gin.Context, info *relaycommon.RelayInfo) (taskErr *taskdto.TaskError) {
	return relaycommon.ValidateMultipartDirect(c, info)
}

func (a *TaskAdaptor) BuildRequestURL(info *relaycommon.RelayInfo) (string, error) {
	if strings.TrimSpace(a.baseURL) == "" {
		return "", fmt.Errorf("HappyWan channel Base URL is required (workspace host, e.g. https://{WorkspaceId}.ap-southeast-1.maas.aliyuncs.com)")
	}
	return fmt.Sprintf("%s/api/v1/services/aigc/video-generation/video-synthesis", a.baseURL), nil
}

func (a *TaskAdaptor) BuildRequestHeader(c *gin.Context, req *http.Request, info *relaycommon.RelayInfo) error {
	req.Header.Set("Authorization", "Bearer "+a.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-DashScope-Async", "enable")
	return nil
}

func (a *TaskAdaptor) BuildRequestBody(c *gin.Context, info *relaycommon.RelayInfo) (io.Reader, error) {
	taskReq, err := relaycommon.GetTaskRequest(c)
	if err != nil {
		return nil, errors.Wrap(err, "get_task_request_failed")
	}
	hwReq, err := a.convertToHappyWanRequest(info, taskReq)
	if err != nil {
		return nil, errors.Wrap(err, "convert_to_happywan_request_failed")
	}
	logger.LogJson(c, "happywan video request body", hwReq)
	bodyBytes, err := common.Marshal(hwReq)
	if err != nil {
		return nil, errors.Wrap(err, "marshal_happywan_request_failed")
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

func secondTaskImage(req relaycommon.TaskSubmitReq) string {
	seen := 0
	for _, image := range req.Images {
		trimmed := strings.TrimSpace(image)
		if trimmed == "" {
			continue
		}
		seen++
		if seen == 2 {
			return trimmed
		}
	}
	return ""
}

func normalizeResolution(raw string) string {
	resolution := strings.ToUpper(strings.TrimSpace(raw))
	if resolution == "" {
		return "720P"
	}
	if !strings.HasSuffix(resolution, "P") {
		resolution += "P"
	}
	switch resolution {
	case "480P", "720P", "1080P":
		return resolution
	default:
		return "720P"
	}
}

func (a *TaskAdaptor) convertToHappyWanRequest(info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) (*VideoRequest, error) {
	upstreamModel := req.Model
	if info != nil && info.HasChannelMeta() && info.IsModelMapped {
		upstreamModel = info.UpstreamModelName
	}
	if strings.TrimSpace(upstreamModel) == "" {
		return nil, fmt.Errorf("model is required")
	}

	hwReq := &VideoRequest{
		Model: upstreamModel,
		Input: VideoInput{
			Prompt: strings.TrimSpace(req.Prompt),
		},
		Parameters: &VideoParameters{
			ReferenceTaskType: "auto",
			Resolution:        "720P",
			Ratio:             "adaptive",
		},
	}
	audioTrue := true
	hwReq.Parameters.Audio = &audioTrue

	// OpenAI-video style image fields → HappyWan first/last frame media (MVP i2v).
	firstFrame := firstTaskImage(req)
	lastFrame := secondTaskImage(req)
	if firstFrame != "" {
		hwReq.Input.Media = append(hwReq.Input.Media, MediaItem{Type: "first_frame", URL: firstFrame})
	}
	if lastFrame != "" {
		hwReq.Input.Media = append(hwReq.Input.Media, MediaItem{Type: "last_frame", URL: lastFrame})
	}

	duration := 0
	if req.Duration > 0 {
		duration = req.Duration
	} else if req.Seconds != "" {
		seconds, err := strconv.Atoi(req.Seconds)
		if err != nil {
			return nil, errors.Wrap(err, "convert seconds to int failed")
		}
		duration = seconds
	}

	if req.Size != "" {
		// Accept 720P / 1280x720 / 1280*720 style hints as resolution buckets.
		size := strings.ToUpper(req.Size)
		switch {
		case strings.Contains(size, "1080"):
			hwReq.Parameters.Resolution = "1080P"
		case strings.Contains(size, "720"):
			hwReq.Parameters.Resolution = "720P"
		case strings.Contains(size, "480"):
			hwReq.Parameters.Resolution = "480P"
		default:
			hwReq.Parameters.Resolution = normalizeResolution(req.Size)
		}
	}

	var meta Metadata
	if req.Metadata != nil {
		if metaBytes, err := common.Marshal(req.Metadata); err == nil {
			if err := common.Unmarshal(metaBytes, &meta); err == nil {
				if len(meta.Media) > 0 {
					hwReq.Input.Media = meta.Media
				}
				if meta.ReferenceTaskType != nil && strings.TrimSpace(*meta.ReferenceTaskType) != "" {
					hwReq.Parameters.ReferenceTaskType = strings.TrimSpace(*meta.ReferenceTaskType)
				}
				if meta.Resolution != nil {
					hwReq.Parameters.Resolution = normalizeResolution(*meta.Resolution)
				}
				if meta.Ratio != nil && strings.TrimSpace(*meta.Ratio) != "" {
					hwReq.Parameters.Ratio = strings.TrimSpace(*meta.Ratio)
				}
				if meta.Duration != nil {
					duration = *meta.Duration
				}
				if meta.Audio != nil {
					hwReq.Parameters.Audio = meta.Audio
				}
				if meta.ReturnLastFrame != nil {
					hwReq.Parameters.ReturnLastFrame = meta.ReturnLastFrame
				}
				if meta.OutputFormat != nil {
					hwReq.Parameters.OutputFormat = strings.TrimSpace(*meta.OutputFormat)
				}
				if meta.Watermark != nil {
					hwReq.Parameters.Watermark = meta.Watermark
				}
			}
		}
	}

	taskType := strings.ToLower(strings.TrimSpace(hwReq.Parameters.ReferenceTaskType))
	// edit requires duration=-1; default it when omitted.
	if duration == 0 && taskType == taskTypeEdit {
		duration = -1
	}
	if duration == 0 {
		duration = 5
	}
	if taskType == taskTypeEdit || taskType == taskTypeExtend {
		if strings.TrimSpace(hwReq.Parameters.Ratio) == "" {
			hwReq.Parameters.Ratio = "adaptive"
		}
	}
	hwReq.Parameters.Duration = &duration
	hwReq.Parameters.Resolution = normalizeResolution(hwReq.Parameters.Resolution)
	if err := validateHappyWanRequest(hwReq); err != nil {
		return nil, err
	}
	return hwReq, nil
}

func resolutionMultiplier(resolution string) float64 {
	switch normalizeResolution(resolution) {
	case "480P":
		return 1
	case "1080P":
		return 4
	default:
		return 2
	}
}

func (a *TaskAdaptor) EstimateBilling(c *gin.Context, info *relaycommon.RelayInfo) map[string]float64 {
	taskReq, err := relaycommon.GetTaskRequest(c)
	if err != nil {
		return nil
	}
	hwReq, err := a.convertToHappyWanRequest(info, taskReq)
	if err != nil || hwReq.Parameters == nil {
		return nil
	}

	taskType := strings.ToLower(strings.TrimSpace(hwReq.Parameters.ReferenceTaskType))
	outSec := 5.0
	inSec := 0.0
	if hwReq.Parameters.Duration != nil {
		if *hwReq.Parameters.Duration == -1 {
			outSec = 5
			// edit/extend bill input video seconds too; pre-charge a conservative guess.
			if taskType == taskTypeEdit || taskType == taskTypeExtend {
				inSec = 5
			}
		} else {
			outSec = float64(*hwReq.Parameters.Duration)
		}
	}
	if taskReq.Metadata != nil {
		if v, ok := metaFloat(taskReq.Metadata, "input_seconds", "input_video_duration"); ok {
			inSec = v
		}
		if v, ok := metaFloat(taskReq.Metadata, "output_seconds", "output_video_duration"); ok {
			outSec = v
		}
	}

	seconds := outSec + inSec
	if seconds <= 0 {
		seconds = 5
	}
	res := normalizeResolution(hwReq.Parameters.Resolution)
	modelName := info.OriginModelName
	if modelName == "" {
		modelName = info.UpstreamModelName
	}
	// tiered_expr path keeps usage vars (not re-multiplied). model_price path
	// only multiplies seconds × size once (avoid seconds×output_seconds×resolution).
	if billing_setting.GetBillingMode(modelName) == billing_setting.BillingModeTieredExpr {
		return map[string]float64{
			"seconds":        seconds,
			"input_seconds":  inSec,
			"output_seconds": outSec,
		}
	}
	otherRatios := map[string]float64{"seconds": seconds}
	if mult := resolutionMultiplier(res); mult != 1 {
		otherRatios["size"] = mult
	}
	return otherRatios
}

func metaFloat(meta map[string]interface{}, keys ...string) (float64, bool) {
	for _, key := range keys {
		raw, ok := meta[key]
		if !ok || raw == nil {
			continue
		}
		switch v := raw.(type) {
		case float64:
			return v, true
		case float32:
			return float64(v), true
		case int:
			return float64(v), true
		case int64:
			return float64(v), true
		case string:
			f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
			if err == nil {
				return f, true
			}
		}
	}
	return 0, false
}

// AdjustBillingOnComplete true-ups from upstream usage.
// - TaskExprMode: re-run billing expression with input/output seconds + resolution.
// - Model price path: ModelPrice × billable_seconds × resolution_multiplier × group.
func (a *TaskAdaptor) AdjustBillingOnComplete(task *model.Task, taskResult *relaycommon.TaskInfo) int {
	if task == nil {
		return 0
	}
	bc := task.PrivateData.BillingContext
	if bc == nil {
		return 0
	}

	inSec, outSec, totalSec, resolution, ok := extractHappyWanUsage(task, taskResult)
	if !ok {
		return 0
	}
	if inSec < 0 {
		inSec = 0
	}
	if outSec < 0 {
		outSec = 0
	}
	billable := totalSec
	if billable <= 0 {
		billable = inSec + outSec
	}
	if billable <= 0 {
		return 0
	}
	if resolution == "" {
		resolution = bc.TaskResolution
	}
	if resolution == "" {
		resolution = "720P"
	}

	groupRatio := bc.GroupRatio
	if groupRatio <= 0 {
		groupRatio = 1
	}

	normRes := normalizeResolution(resolution)
	if bc.TaskExprMode && strings.TrimSpace(bc.ExprString) != "" {
		// Upstream sometimes only reports total duration (t2v). Treat as output.
		if outSec <= 0 && inSec <= 0 && billable > 0 {
			outSec = billable
		}
		usage := billingexpr.TaskUsage{
			Seconds:       billable,
			Duration:      billable,
			InputSeconds:  inSec,
			OutputSeconds: outSec,
			Resolution:    strings.ToLower(normRes),
			Audio:         bc.TaskAudio,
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
	resMult := resolutionMultiplier(normRes)
	if bc.OtherRatios != nil {
		if v, ok := bc.OtherRatios["resolution-"+normRes]; ok && v > 0 {
			resMult = v
		} else if v, ok := bc.OtherRatios["size"]; ok && v > 0 {
			resMult = v
		} else if v, ok := bc.OtherRatios["resolution"]; ok && v > 0 {
			resMult = v
		}
	}
	quota, err := billingexpr.QuotaRoundStrict(bc.ModelPrice * billable * resMult * groupRatio * common.QuotaPerUnit)
	if err != nil || quota <= 0 {
		return 0
	}
	return quota
}

func extractHappyWanUsage(task *model.Task, taskResult *relaycommon.TaskInfo) (inSec, outSec, totalSec float64, resolution string, ok bool) {
	if taskResult != nil && taskResult.HasUpstreamUsage {
		inSec = taskResult.InputSeconds
		outSec = taskResult.OutputSeconds
		totalSec = inSec + outSec
		resolution = taskResult.Resolution
		if totalSec > 0 || outSec > 0 || inSec > 0 {
			return inSec, outSec, totalSec, resolution, true
		}
	}
	if task == nil || len(task.Data) == 0 {
		return 0, 0, 0, "", false
	}
	var hwResp VideoResponse
	if err := common.Unmarshal(task.Data, &hwResp); err != nil || hwResp.Usage == nil {
		return 0, 0, 0, "", false
	}
	inSec = hwResp.Usage.InputVideoDuration
	outSec = hwResp.Usage.OutputVideoDuration
	totalSec = hwResp.Usage.Duration
	if totalSec <= 0 {
		totalSec = inSec + outSec
	}
	if outSec <= 0 && inSec <= 0 && totalSec > 0 {
		outSec = totalSec
	}
	if sr := int(hwResp.Usage.SR); sr > 0 {
		resolution = fmt.Sprintf("%dP", sr)
	}
	if totalSec > 0 || outSec > 0 || inSec > 0 {
		return inSec, outSec, totalSec, resolution, true
	}
	return 0, 0, 0, "", false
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

	var hwResp VideoResponse
	if err := common.Unmarshal(responseBody, &hwResp); err != nil {
		taskErr = service.TaskErrorWrapper(errors.Wrapf(err, "body: %s", responseBody), "unmarshal_response_body_failed", http.StatusInternalServerError)
		return
	}
	if hwResp.Code != "" {
		taskErr = service.TaskErrorWrapper(fmt.Errorf("%s: %s", hwResp.Code, hwResp.Message), "happywan_api_error", resp.StatusCode)
		return
	}
	if hwResp.Output.TaskID == "" {
		taskErr = service.TaskErrorWrapper(fmt.Errorf("task_id is empty"), "invalid_response", http.StatusInternalServerError)
		return
	}

	openAIResp := dto.NewOpenAIVideo()
	openAIResp.ID = info.PublicTaskID
	openAIResp.TaskID = info.PublicTaskID
	openAIResp.Model = c.GetString("model")
	if openAIResp.Model == "" && info != nil {
		openAIResp.Model = info.OriginModelName
	}
	openAIResp.Status = convertStatus(hwResp.Output.TaskStatus)
	openAIResp.CreatedAt = common.GetTimestamp()
	c.JSON(http.StatusOK, openAIResp)
	return hwResp.Output.TaskID, responseBody, nil
}

func (a *TaskAdaptor) FetchTask(baseUrl, key string, body map[string]any, proxy string) (*http.Response, error) {
	taskID, ok := body["task_id"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid task_id")
	}
	uri := fmt.Sprintf("%s/api/v1/tasks/%s", strings.TrimRight(baseUrl, "/"), taskID)
	req, err := http.NewRequest(http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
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
	var hwResp VideoResponse
	if err := common.Unmarshal(respBody, &hwResp); err != nil {
		return nil, errors.Wrap(err, "unmarshal task result failed")
	}

	taskResult := relaycommon.TaskInfo{Code: 0}
	switch hwResp.Output.TaskStatus {
	case "PENDING":
		taskResult.Status = model.TaskStatusQueued
	case "RUNNING":
		taskResult.Status = model.TaskStatusInProgress
	case "SUCCEEDED":
		taskResult.Status = model.TaskStatusSuccess
		taskResult.Url = hwResp.Output.VideoURL
		if hwResp.Usage != nil {
			taskResult.HasUpstreamUsage = true
			taskResult.InputSeconds = hwResp.Usage.InputVideoDuration
			taskResult.OutputSeconds = hwResp.Usage.OutputVideoDuration
			if taskResult.OutputSeconds <= 0 && hwResp.Usage.Duration > 0 && taskResult.InputSeconds <= 0 {
				taskResult.OutputSeconds = hwResp.Usage.Duration
			}
			if sr := int(hwResp.Usage.SR); sr > 0 {
				taskResult.Resolution = fmt.Sprintf("%dP", sr)
			}
		}
	case "FAILED", "CANCELED", "UNKNOWN":
		taskResult.Status = model.TaskStatusFailure
		if hwResp.Message != "" {
			taskResult.Reason = hwResp.Message
		} else if hwResp.Output.Message != "" {
			taskResult.Reason = fmt.Sprintf("task failed, code: %s , message: %s", hwResp.Output.Code, hwResp.Output.Message)
		} else {
			taskResult.Reason = "task failed"
		}
	default:
		taskResult.Status = model.TaskStatusQueued
	}
	return &taskResult, nil
}

func (a *TaskAdaptor) ConvertToOpenAIVideo(task *model.Task) ([]byte, error) {
	var hwResp VideoResponse
	if err := common.Unmarshal(task.Data, &hwResp); err != nil {
		return nil, errors.Wrap(err, "unmarshal happywan response failed")
	}

	openAIResp := dto.NewOpenAIVideo()
	openAIResp.ID = task.TaskID
	openAIResp.Status = convertStatus(hwResp.Output.TaskStatus)
	openAIResp.Model = task.Properties.OriginModelName
	openAIResp.SetProgressStr(task.Progress)
	openAIResp.CreatedAt = task.CreatedAt
	openAIResp.CompletedAt = task.UpdatedAt
	openAIResp.SetMetadata("url", hwResp.Output.VideoURL)
	if hwResp.Code != "" {
		openAIResp.Error = &dto.OpenAIVideoError{Code: hwResp.Code, Message: hwResp.Message}
	} else if hwResp.Output.Code != "" {
		openAIResp.Error = &dto.OpenAIVideoError{Code: hwResp.Output.Code, Message: hwResp.Output.Message}
	}
	return common.Marshal(openAIResp)
}

func convertStatus(status string) string {
	switch status {
	case "PENDING":
		return dto.VideoStatusQueued
	case "RUNNING":
		return dto.VideoStatusInProgress
	case "SUCCEEDED":
		return dto.VideoStatusCompleted
	case "FAILED", "CANCELED", "UNKNOWN":
		return dto.VideoStatusFailed
	default:
		return dto.VideoStatusUnknown
	}
}
