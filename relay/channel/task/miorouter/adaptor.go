package miorouter

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	taskdto "github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/relay/channel"
	"github.com/QuantumNous/new-api/relay/channel/task/taskcommon"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

// TaskAdaptor maps experience / OpenAI-video requests onto MioRouter vendor generation.
// Berry-first, reusable for other mtree (and similar) models that share
// POST/GET /vendors/{model}/v1/generation + input.payload.
type TaskAdaptor struct {
	taskcommon.BaseBilling
	ChannelType int
	apiKey      string
	baseURL     string
}

type generationEnvelope struct {
	Model string `json:"model"`
	Input struct {
		Payload map[string]any `json:"payload"`
	} `json:"input"`
}

type mioResponse struct {
	Code      json.RawMessage `json:"code"`
	Message   string          `json:"message"`
	RequestID string          `json:"request_id"`
	// Usage is at response root (sibling of output) on Mio poll/result bodies.
	Usage  json.RawMessage `json:"usage"`
	Output mioOutput       `json:"output"`
}

type mioOutput struct {
	TaskID          string          `json:"task_id"`
	TaskStatus      string          `json:"task_status"`
	VideoURL        json.RawMessage `json:"video_url"`
	ImageURL        json.RawMessage `json:"image_url"`
	Images          json.RawMessage `json:"images"`
	OutputImages    json.RawMessage `json:"output_images"`
	Data            json.RawMessage `json:"data"`
	GeneratedPrompt string          `json:"generated_prompt"`
	Code            json.RawMessage `json:"code"`
	Message         string          `json:"message"`
	TaskMsg         string          `json:"task_msg"`
	// Optional duration fields when upstream exposes VIDEO_INPUT_OUTPUT usage.
	InputVideoDuration  json.RawMessage `json:"input_video_duration"`
	OutputVideoDuration json.RawMessage `json:"output_video_duration"`
	Duration            json.RawMessage `json:"duration"`
	Usage               json.RawMessage `json:"usage"`
}

func (a *TaskAdaptor) Init(info *relaycommon.RelayInfo) {
	a.ChannelType = info.ChannelType
	a.baseURL = info.ChannelBaseUrl
	if a.baseURL == "" {
		a.baseURL = defaultBaseURL
	}
	a.apiKey = info.ApiKey
}

func (a *TaskAdaptor) ValidateRequestAndSetAction(c *gin.Context, info *relaycommon.RelayInfo) *taskdto.TaskError {
	if taskErr := relaycommon.ValidateMultipartDirect(c, info); taskErr != nil {
		return taskErr
	}
	modelName := strings.TrimSpace(info.OriginModelName)
	if modelName == "" {
		if req, err := relaycommon.GetTaskRequest(c); err == nil {
			modelName = strings.TrimSpace(req.Model)
		}
	}
	if isImageOutputKind(detectPayloadKind(modelName)) {
		info.Action = constant.TaskActionImageGenerate
	}
	return nil
}

func (a *TaskAdaptor) EstimateBilling(c *gin.Context, info *relaycommon.RelayInfo) map[string]float64 {
	req, err := relaycommon.GetTaskRequest(c)
	if err != nil {
		return nil
	}

	modelName := info.UpstreamModelName
	if modelName == "" {
		modelName = req.Model
	}
	kind := detectPayloadKind(modelName)
	ratios := map[string]float64{}

	switch kind {
	case kindImageEdit:
		// Official Quenepa edit tiers bill by input image count (1/2/3).
		n := len(req.Images)
		if n == 0 && strings.TrimSpace(req.Image) != "" {
			n = 1
		}
		if n < 1 {
			n = resolveImageCount(req)
		}
		if n < 1 {
			n = 1
		}
		if n > 3 {
			n = 3
		}
		ratios["image_count"] = float64(n)
	case kindImageGen, kindQuenepaImage, kindBerry07Image, kindFaceSwap, kindPromptGen:
		if count := resolveImageCount(req); count > 1 {
			ratios["image_count"] = float64(count)
		}
		// Count what we actually forward (deduped), matching buildQuenepaImagePayload.
		if in := len(collectImageURLs(&req, "")); in > 0 {
			ratios["input_image_count"] = float64(in)
		}
	case kindBerryVideoEdit:
		// Official VIDEO_INPUT_OUTPUT: bill input_video_duration + output_video_duration.
		outSec := resolveSeconds(req)
		inSec := resolveInputSeconds(req)
		if inSec <= 0 {
			inSec = outSec
		}
		if outSec <= 0 {
			outSec = inSec
		}
		if inSec <= 0 {
			inSec = defaultDuration
			outSec = defaultDuration
		}
		ratios["seconds"] = float64(outSec)
		ratios["input_seconds"] = float64(inSec)
		ratios["output_seconds"] = float64(outSec)
		resolution := resolveResolution(req)
		if ratio := resolutionPriceRatio(resolution); ratio != 1 {
			ratios["size"] = ratio
		}
	default:
		seconds := resolveSeconds(req)
		if seconds > 0 {
			ratios["seconds"] = float64(seconds)
		}
		resolution := resolveResolution(req)
		if kind == kindBerry10 {
			resolution = clampBerry10ResolutionNormalized(modelName, resolution)
		}
		if ratio := resolutionPriceRatio(resolution); ratio != 1 {
			ratios["size"] = ratio
		}
		if count := resolveImageCount(req); count > 1 {
			ratios["image_count"] = float64(count)
		}
	}

	if len(ratios) == 0 {
		return nil
	}
	return ratios
}

func (a *TaskAdaptor) BuildRequestURL(info *relaycommon.RelayInfo) (string, error) {
	modelName := strings.TrimSpace(info.UpstreamModelName)
	if modelName == "" {
		return "", errors.New("upstream model name is empty")
	}
	return generationURL(a.baseURL, modelName, ""), nil
}

func (a *TaskAdaptor) BuildRequestHeader(_ *gin.Context, req *http.Request, _ *relaycommon.RelayInfo) error {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.apiKey)
	return nil
}

func (a *TaskAdaptor) BuildRequestBody(c *gin.Context, info *relaycommon.RelayInfo) (io.Reader, error) {
	req, err := relaycommon.GetTaskRequest(c)
	if err != nil {
		return nil, err
	}

	imageURL, err := resolveImageURL(c, &req)
	if err != nil {
		return nil, err
	}

	modelName := strings.TrimSpace(info.UpstreamModelName)
	if modelName == "" {
		modelName = strings.TrimSpace(req.Model)
	}
	if modelName == "" {
		return nil, errors.New("model is required")
	}

	kind := detectPayloadKind(modelName)
	images := collectImageURLs(&req, imageURL)
	payload := buildGenerationPayload(kind, modelName, &req, imageURL, images)

	body := generationEnvelope{Model: modelName}
	body.Input.Payload = payload

	data, err := common.Marshal(body)
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(data), nil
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

	parsed, err := parseMioResponse(responseBody)
	if err != nil {
		taskErr = service.TaskErrorWrapper(errors.Wrapf(err, "body: %s", responseBody), "unmarshal_response_body_failed", http.StatusInternalServerError)
		return
	}

	// Persist Mio History request_id onto usage logs written after submit.
	service.SetUpstreamRequestIDIfEmpty(c, parsed.RequestID)

	upstreamID := strings.TrimSpace(parsed.Output.TaskID)
	if upstreamID == "" {
		taskErr = service.TaskErrorWrapper(fmt.Errorf("task_id is empty: %s", string(responseBody)), "invalid_response", http.StatusInternalServerError)
		return
	}

	ov := dto.NewOpenAIVideo()
	ov.ID = info.PublicTaskID
	ov.TaskID = info.PublicTaskID
	ov.CreatedAt = time.Now().Unix()
	ov.Model = info.OriginModelName
	ov.Status = dto.VideoStatusQueued
	c.JSON(http.StatusOK, ov)
	return upstreamID, responseBody, nil
}

func (a *TaskAdaptor) FetchTask(baseURL, key string, body map[string]any, proxy string) (*http.Response, error) {
	return a.doGenerationHTTP(http.MethodGet, baseURL, key, body, proxy)
}

// DeleteTask cancels/deletes an upstream generation task:
// DELETE /vendors/{model}/v1/generation/{task_id}
func (a *TaskAdaptor) DeleteTask(baseURL, key string, body map[string]any, proxy string) (*http.Response, error) {
	return a.doGenerationHTTP(http.MethodDelete, baseURL, key, body, proxy)
}

func (a *TaskAdaptor) doGenerationHTTP(method, baseURL, key string, body map[string]any, proxy string) (*http.Response, error) {
	taskID, _ := body["task_id"].(string)
	if strings.TrimSpace(taskID) == "" {
		return nil, fmt.Errorf("invalid task_id")
	}
	modelName, _ := body["model"].(string)
	if strings.TrimSpace(modelName) == "" {
		return nil, fmt.Errorf("model is required for MioRouter generation %s", method)
	}
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	uri := generationURL(baseURL, modelName, taskID)
	req, err := http.NewRequest(method, uri, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	client, err := service.GetHttpClientWithProxy(proxy)
	if err != nil {
		return nil, fmt.Errorf("new proxy http client failed: %w", err)
	}
	return client.Do(req)
}

func (a *TaskAdaptor) ParseTaskResult(respBody []byte) (*relaycommon.TaskInfo, error) {
	parsed, err := parseMioResponse(respBody)
	if err != nil {
		return nil, errors.Wrap(err, "unmarshal miorouter poll failed")
	}
	taskResult := &relaycommon.TaskInfo{Code: 0}
	status := strings.ToUpper(strings.TrimSpace(parsed.Output.TaskStatus))
	switch status {
	case "PENDING", "QUEUED":
		taskResult.Status = model.TaskStatusQueued
		taskResult.Progress = taskcommon.ProgressQueued
	case "RUNNING", "PROCESSING", "IN_PROGRESS":
		taskResult.Status = model.TaskStatusInProgress
		taskResult.Progress = taskcommon.ProgressInProgress
	case "SUCCEEDED", "SUCCESS", "COMPLETED":
		urls := extractMediaURLs(parsed.Output)
		if len(urls) == 0 && strings.TrimSpace(parsed.Output.GeneratedPrompt) == "" {
			// Status flipped before result attachment — keep polling.
			taskResult.Status = model.TaskStatusInProgress
			taskResult.Progress = taskcommon.ProgressInProgress
			break
		}
		taskResult.Status = model.TaskStatusSuccess
		taskResult.Progress = taskcommon.ProgressComplete
		if len(urls) > 0 {
			taskResult.Url = urls[0]
		}
		if u := extractMioUsageFromResponse(parsed); u.found {
			taskResult.HasUpstreamUsage = true
			if u.inputSeconds > 0 {
				taskResult.InputSeconds = u.inputSeconds
			}
			if u.outputSeconds > 0 {
				taskResult.OutputSeconds = u.outputSeconds
			}
			// Single metered total (History "Metered Duration") with no I/O split:
			// put into OutputSeconds so (input+output) and seconds exprs both work.
			if u.inputSeconds <= 0 && u.outputSeconds <= 0 && u.totalSeconds > 0 {
				taskResult.OutputSeconds = u.totalSeconds
			}
			if u.hasInputImages {
				taskResult.InputImageCount = u.inputImageCount
				taskResult.HasInputImageCount = true
			}
			if u.hasOutputImages {
				taskResult.ImageCount = u.outputImageCount
				taskResult.HasImageCount = true
			}
			if u.resolution != "" {
				taskResult.Resolution = u.resolution
			}
		}
	case "FAILED", "CANCELED", "CANCELLED", "ERROR":
		taskResult.Status = model.TaskStatusFailure
		taskResult.Progress = taskcommon.ProgressComplete
		taskResult.Reason = firstNonEmpty(
			parsed.Output.TaskMsg,
			parsed.Output.Message,
			parsed.Message,
			"generation failed",
		)
	default:
		taskResult.Status = model.TaskStatusInProgress
		taskResult.Progress = taskcommon.ProgressSubmitted
	}
	return taskResult, nil
}

func (a *TaskAdaptor) ConvertToOpenAIVideo(originTask *model.Task) ([]byte, error) {
	openAIVideo := dto.NewOpenAIVideo()
	openAIVideo.ID = originTask.TaskID
	openAIVideo.TaskID = originTask.TaskID
	openAIVideo.Status = originTask.Status.ToVideoStatus()
	openAIVideo.SetProgressStr(originTask.Progress)
	openAIVideo.CreatedAt = originTask.CreatedAt
	openAIVideo.CompletedAt = originTask.UpdatedAt
	openAIVideo.Model = originTask.Properties.OriginModelName

	if len(originTask.Data) > 0 {
		if parsed, err := parseMioResponse(originTask.Data); err == nil {
			if urls := extractMediaURLs(parsed.Output); len(urls) > 0 {
				openAIVideo.SetMetadata("url", urls[0])
				if len(urls) > 1 {
					openAIVideo.SetMetadata("images", urls)
				}
			}
			if parsed.Output.GeneratedPrompt != "" {
				openAIVideo.SetMetadata("revised_prompt", parsed.Output.GeneratedPrompt)
			}
			if originTask.Status == model.TaskStatusFailure {
				msg := firstNonEmpty(parsed.Output.TaskMsg, parsed.Output.Message, parsed.Message, originTask.FailReason, "generation failed")
				openAIVideo.Error = &dto.OpenAIVideoError{
					Message: msg,
					Code:    "miorouter_video_failed",
				}
			}
		}
	}
	if resultURL := originTask.GetResultURL(); resultURL != "" {
		if openAIVideo.Metadata == nil || openAIVideo.Metadata["url"] == nil {
			openAIVideo.SetMetadata("url", resultURL)
		}
	}
	return common.Marshal(openAIVideo)
}

func (a *TaskAdaptor) GetModelList() []string {
	return ModelList
}

func (a *TaskAdaptor) GetChannelName() string {
	return ChannelName
}

// AdjustBillingOnComplete true-ups task-expr billing from upstream usage:
// VIDEO_INPUT_OUTPUT durations (keep fractional seconds) and Quenepa-style
// input_image_count / image_count / resolution. Returns 0 to keep the
// pre-charged amount when upstream provides nothing better.
func (a *TaskAdaptor) AdjustBillingOnComplete(task *model.Task, taskResult *relaycommon.TaskInfo) int {
	taskID := ""
	modelName := ""
	if task != nil {
		taskID = task.TaskID
		modelName = task.Properties.OriginModelName
		if modelName == "" {
			modelName = task.Properties.UpstreamModelName
		}
	}
	logKeepPrecharge := func(reason string) {
		common.SysLog(fmt.Sprintf(
			"miorouter true-up keep precharge: task=%s model=%s reason=%s",
			taskID, modelName, reason,
		))
	}

	bc := task.PrivateData.BillingContext
	if bc == nil || !bc.TaskExprMode || strings.TrimSpace(bc.ExprString) == "" {
		return 0
	}
	used := billingexpr.UsedVars(bc.ExprString)
	needsDuration := used["input_seconds"] || used["output_seconds"] || used["seconds"] || used["duration"]
	needsImages := used["input_image_count"] || used["image_count"]
	needsRes := used["resolution"]
	if !needsDuration && !needsImages && !needsRes {
		return 0
	}

	inSec := bc.TaskInputSeconds
	outSec := bc.TaskOutputSeconds
	seconds := bc.TaskSeconds
	inImg := bc.TaskInputImageCount
	imgCount := bc.TaskImageCount
	if imgCount <= 0 {
		imgCount = 1
	}
	resolution := bc.TaskResolution
	changed := false

	applyUsage := func(u mioParsedUsage) {
		if !u.found {
			return
		}
		if needsDuration {
			hasIO := u.inputSeconds > 0 || u.outputSeconds > 0
			switch {
			case hasIO:
				if used["input_seconds"] && used["output_seconds"] {
					// Replace both sides from upstream so a stale pre-charge half
					// is not kept when only one side is present.
					inSec = u.inputSeconds
					outSec = u.outputSeconds
				} else {
					if u.inputSeconds > 0 {
						inSec = u.inputSeconds
					}
					if u.outputSeconds > 0 {
						outSec = u.outputSeconds
					}
				}
				if sum := inSec + outSec; sum > 0 {
					seconds = sum
				}
				changed = true
			case u.totalSeconds > 0:
				// Mio "Metered Duration" with no I/O split — bill the total once.
				if used["input_seconds"] && used["output_seconds"] {
					inSec = 0
					outSec = u.totalSeconds
				} else {
					outSec = u.totalSeconds
				}
				seconds = u.totalSeconds
				changed = true
			}
		}
		if needsImages {
			if u.hasInputImages && used["input_image_count"] {
				inImg = u.inputImageCount
				changed = true
			}
			if u.hasOutputImages && used["image_count"] && u.outputImageCount > 0 {
				imgCount = u.outputImageCount
				changed = true
			}
		}
		if needsRes && u.resolution != "" {
			// Billing exprs compare lowercase labels (2k/1080p); Mio may return 2K/1080P.
			if r := normalizeResolution(u.resolution); r != "" {
				resolution = r
			} else {
				resolution = strings.ToLower(strings.TrimSpace(u.resolution))
			}
			changed = true
		}
	}

	// Prefer full poll body (has usage JSON); fall back to TaskInfo duration/res.
	parseErr := false
	if len(task.Data) > 0 {
		if parsed, err := parseMioResponse(task.Data); err == nil {
			applyUsage(extractMioUsageFromResponse(parsed))
		} else {
			parseErr = true
		}
	}
	if !changed && taskResult != nil && taskResult.HasUpstreamUsage {
		u := mioParsedUsage{found: true}
		u.inputSeconds = taskResult.InputSeconds
		u.outputSeconds = taskResult.OutputSeconds
		// ParseTaskResult folds bare total into OutputSeconds when I/O absent.
		if taskResult.InputSeconds <= 0 && taskResult.OutputSeconds > 0 &&
			used["input_seconds"] && used["output_seconds"] {
			u.totalSeconds = taskResult.OutputSeconds
			u.outputSeconds = 0
		}
		if taskResult.HasInputImageCount {
			u.hasInputImages = true
			u.inputImageCount = taskResult.InputImageCount
		}
		if taskResult.HasImageCount {
			u.hasOutputImages = true
			u.outputImageCount = taskResult.ImageCount
		}
		u.resolution = taskResult.Resolution
		applyUsage(u)
	}

	if !changed {
		reason := "no_upstream_usage"
		if parseErr {
			reason = "parse_task_data_failed"
		} else if len(task.Data) == 0 && (taskResult == nil || !taskResult.HasUpstreamUsage) {
			reason = "empty_task_data_and_no_taskinfo_usage"
		}
		logKeepPrecharge(reason)
		return 0
	}
	if inSec < 0 {
		inSec = 0
	}
	if outSec < 0 {
		outSec = 0
	}
	if seconds <= 0 {
		seconds = outSec
		if seconds <= 0 {
			seconds = inSec
		}
	}
	if needsDuration && used["input_seconds"] && used["output_seconds"] && inSec == 0 && outSec == 0 {
		logKeepPrecharge("io_seconds_both_zero_after_usage")
		return 0
	}
	if r := normalizeResolution(resolution); r != "" {
		resolution = r
	} else if resolution != "" {
		resolution = strings.ToLower(strings.TrimSpace(resolution))
	}

	usage := billingexpr.TaskUsage{
		Seconds:         seconds,
		Duration:        seconds,
		InputSeconds:    inSec,
		OutputSeconds:   outSec,
		Resolution:      resolution,
		ImageCount:      imgCount,
		InputImageCount: inImg,
		Audio:           bc.TaskAudio,
	}
	rawUSD, _, err := billingexpr.RunExprWithUsage(bc.ExprString, billingexpr.TokenParams{}, billingexpr.RequestInput{}, usage)
	if err != nil {
		logKeepPrecharge(fmt.Sprintf("expr_run_error: %v", err))
		return 0
	}
	if rawUSD < 0 {
		logKeepPrecharge(fmt.Sprintf("expr_negative_usd: %.6f", rawUSD))
		return 0
	}
	groupRatio := bc.GroupRatio
	if groupRatio <= 0 {
		groupRatio = 1
	}
	quota, err := billingexpr.QuotaRoundStrict(rawUSD * groupRatio * common.QuotaPerUnit)
	if err != nil {
		logKeepPrecharge(fmt.Sprintf("quota_round_error: %v usd=%.6f", err, rawUSD))
		return 0
	}
	if quota <= 0 {
		logKeepPrecharge(fmt.Sprintf("quota_non_positive: %d usd=%.6f", quota, rawUSD))
		return 0
	}
	return quota
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func generationURL(baseURL, modelName, taskID string) string {
	base := strings.TrimRight(baseURL, "/")
	pathModel := strings.Trim(strings.TrimSpace(modelName), "/")
	uri := fmt.Sprintf("%s/vendors/%s/v1/generation", base, pathModel)
	if taskID != "" {
		uri += "/" + taskID
	}
	return uri
}

func parseMioResponse(body []byte) (mioResponse, error) {
	var resp mioResponse
	if err := common.Unmarshal(body, &resp); err != nil {
		return resp, err
	}
	// Some gateways nest output one level deeper or return task fields at top level.
	if resp.Output.TaskID == "" && resp.Output.TaskStatus == "" {
		var flat struct {
			TaskID     string          `json:"task_id"`
			TaskStatus string          `json:"task_status"`
			VideoURL   json.RawMessage `json:"video_url"`
			Message    string          `json:"message"`
		}
		if err := common.Unmarshal(body, &flat); err == nil && (flat.TaskID != "" || flat.TaskStatus != "") {
			resp.Output.TaskID = flat.TaskID
			resp.Output.TaskStatus = flat.TaskStatus
			resp.Output.VideoURL = flat.VideoURL
			if resp.Message == "" {
				resp.Message = flat.Message
			}
		}
	}
	return resp, nil
}

func extractMediaURLs(out mioOutput) []string {
	for _, raw := range []json.RawMessage{out.VideoURL, out.ImageURL, out.Images, out.OutputImages, out.Data} {
		if urls := extractURLList(raw); len(urls) > 0 {
			return urls
		}
	}
	return nil
}

func extractURLList(raw json.RawMessage) []string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	switch trimmed[0] {
	case '"':
		var s string
		if err := common.Unmarshal(trimmed, &s); err != nil {
			return nil
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return nil
		}
		return []string{s}
	case '[':
		var list []string
		if err := common.Unmarshal(trimmed, &list); err != nil {
			return nil
		}
		out := make([]string, 0, len(list))
		for _, s := range list {
			s = strings.TrimSpace(s)
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func resolveSeconds(req relaycommon.TaskSubmitReq) int {
	seconds, _ := strconv.Atoi(strings.TrimSpace(req.Seconds))
	if seconds <= 0 {
		seconds = req.Duration
	}
	if seconds <= 0 && req.Metadata != nil {
		switch v := req.Metadata["duration"].(type) {
		case float64:
			seconds = int(v)
		case int:
			seconds = v
		case string:
			seconds, _ = strconv.Atoi(strings.TrimSpace(v))
		}
	}
	if seconds <= 0 {
		return defaultDuration
	}
	return seconds
}

func resolveInputSeconds(req relaycommon.TaskSubmitReq) int {
	if req.Metadata == nil {
		return 0
	}
	for _, key := range []string{"input_seconds", "input_duration", "input_video_duration", "video_duration"} {
		switch v := req.Metadata[key].(type) {
		case float64:
			if v > 0 {
				return int(v)
			}
		case int:
			if v > 0 {
				return v
			}
		case string:
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 {
				return n
			}
		}
	}
	return 0
}

// mioParsedUsage holds upstream metered fields used for settle true-up.
type mioParsedUsage struct {
	found            bool
	inputSeconds     float64
	outputSeconds    float64
	totalSeconds     float64 // single metered duration when I/O split absent
	inputImageCount  float64
	outputImageCount float64
	hasInputImages   bool
	hasOutputImages  bool
	resolution       string
}

// extractMioUsageFromResponse reads usage from root (Mio's real shape) or
// nested under output (legacy / unit-test fixtures).
func extractMioUsageFromResponse(parsed mioResponse) mioParsedUsage {
	out := parsed.Output
	if len(parsed.Usage) > 0 {
		out.Usage = parsed.Usage
	}
	return extractMioUsage(out)
}

func extractMioUsage(out mioOutput) mioParsedUsage {
	u := mioParsedUsage{}
	u.inputSeconds = parseDurationFloat(out.InputVideoDuration)
	u.outputSeconds = parseDurationFloat(out.OutputVideoDuration)
	topDuration := parseDurationFloat(out.Duration)

	if len(out.Usage) > 0 {
		var usage map[string]json.RawMessage
		if err := common.Unmarshal(out.Usage, &usage); err == nil {
			if u.inputSeconds <= 0 {
				u.inputSeconds = firstDurationFloat(usage, "input_video_duration", "input_seconds")
			}
			if u.outputSeconds <= 0 {
				u.outputSeconds = firstDurationFloat(usage, "output_video_duration", "output_seconds")
			}
			if topDuration <= 0 {
				topDuration = firstDurationFloat(usage, "duration", "metered_duration", "total_duration", "video_duration")
			}
			if raw, ok := usage["input_image_count"]; ok {
				if n, ok := parseNonNegFloat(raw); ok {
					u.inputImageCount = n
					u.hasInputImages = true
				}
			}
			if raw, ok := usage["output_image_count"]; ok {
				if n, ok := parseNonNegFloat(raw); ok {
					u.outputImageCount = n
					u.hasOutputImages = true
				}
			}
			// Quenepa usage types: qima_output_1k / qima_output_2k / qima_input_1k…
			u.resolution = resolutionFromMioUsageType(usage["output_image_type"])
			if u.resolution == "" {
				u.resolution = resolutionFromMioUsageType(usage["input_image_type"])
			}
			// Video SKUs often report a plain resolution label (2K / 1080P / 720p).
			if u.resolution == "" {
				if raw, ok := usage["resolution"]; ok {
					var label string
					if err := common.Unmarshal(raw, &label); err == nil {
						if r := normalizeResolution(label); r != "" {
							u.resolution = r
						} else if label = strings.ToLower(strings.TrimSpace(label)); label != "" {
							u.resolution = label
						}
					}
				}
			}
		}
	}

	if u.inputSeconds > 0 || u.outputSeconds > 0 {
		u.found = true
		// Top-level duration is only a total fallback when I/O is missing.
	} else if topDuration > 0 {
		u.totalSeconds = topDuration
		u.found = true
	}
	if u.hasInputImages || u.hasOutputImages || u.resolution != "" {
		u.found = true
	}
	return u
}

// extractMioDurations keeps the old two-value helper for tests / callers.
func extractMioDurations(out mioOutput) (inputSeconds, outputSeconds float64) {
	u := extractMioUsage(out)
	if u.inputSeconds > 0 || u.outputSeconds > 0 {
		return u.inputSeconds, u.outputSeconds
	}
	if u.totalSeconds > 0 {
		return 0, u.totalSeconds
	}
	return 0, 0
}

func firstDurationFloat(usage map[string]json.RawMessage, keys ...string) float64 {
	for _, key := range keys {
		if v := parseDurationFloat(usage[key]); v > 0 {
			return v
		}
	}
	return 0
}

func parseDurationFloat(raw json.RawMessage) float64 {
	n, ok := parseNonNegFloat(raw)
	if !ok || n <= 0 {
		return 0
	}
	return n
}

func parseNonNegFloat(raw json.RawMessage) (float64, bool) {
	if len(raw) == 0 {
		return 0, false
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return 0, false
	}
	var f float64
	if err := common.Unmarshal(trimmed, &f); err == nil && f >= 0 {
		return f, true
	}
	var s string
	if err := common.Unmarshal(trimmed, &s); err == nil {
		if n, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil && n >= 0 {
			return n, true
		}
	}
	return 0, false
}

func resolutionFromMioUsageType(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := common.Unmarshal(raw, &s); err != nil {
		return ""
	}
	s = strings.ToLower(strings.TrimSpace(s))
	switch {
	case strings.Contains(s, "4k"):
		return "4k"
	case strings.Contains(s, "2k"):
		return "2k"
	case strings.Contains(s, "1k"):
		return "1k"
	case strings.Contains(s, "1080"):
		return "1080p"
	case strings.Contains(s, "720"):
		return "720p"
	case strings.Contains(s, "480"):
		return "480p"
	default:
		return ""
	}
}

func resolveResolution(req relaycommon.TaskSubmitReq) string {
	if req.Metadata != nil {
		if v, ok := req.Metadata["resolution"].(string); ok {
			if r := normalizeResolution(v); r != "" {
				return r
			}
		}
	}
	if r := normalizeResolution(req.Size); r != "" {
		return r
	}
	return defaultResolution
}

func normalizeResolution(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "480p", "480":
		return "480p"
	case "720p", "720":
		return "720p"
	case "1080p", "1080":
		return "1080p"
	case "1k", "1024":
		return "1k"
	case "2k", "2048", "1440p", "1440":
		return "2k"
	case "4k", "2160p", "2160", "3840":
		return "4k"
	}
	// Pixel sizes from experience mapVideoPixelSize.
	if strings.Contains(s, "3840") || strings.Contains(s, "2160") {
		return "4k"
	}
	if strings.Contains(s, "2048") || strings.Contains(s, "1440") {
		return "2k"
	}
	if strings.Contains(s, "1920") || strings.Contains(s, "1080x1920") || strings.Contains(s, "1080x1080") {
		return "1080p"
	}
	if strings.Contains(s, "1280") || strings.Contains(s, "720x1280") || strings.Contains(s, "720x720") {
		return "720p"
	}
	if strings.Contains(s, "854") || strings.Contains(s, "640") || strings.Contains(s, "480") {
		return "480p"
	}
	return ""
}

// resolutionPriceRatio assumes model_price is the 480p per-second (or per-call) base.
// 720p is 2× for Berry ($0.03 / $0.015). 1080p left at 2× unless configured otherwise.
func resolutionPriceRatio(resolution string) float64 {
	switch strings.ToLower(resolution) {
	case "720p", "1080p":
		return resolutionRatio720
	default:
		return 1
	}
}

func resolveImageCount(req relaycommon.TaskSubmitReq) int {
	if req.Metadata == nil {
		return 1
	}
	for _, key := range []string{"image_count", "n", "count"} {
		switch v := req.Metadata[key].(type) {
		case float64:
			if v > 1 {
				return int(v)
			}
		case int:
			if v > 1 {
				return v
			}
		case string:
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 1 {
				return n
			}
		}
	}
	return 1
}

func resolveImageURL(c *gin.Context, req *relaycommon.TaskSubmitReq) (string, error) {
	if req.HasImage() {
		return strings.TrimSpace(req.Images[0]), nil
	}
	if strings.TrimSpace(req.Image) != "" {
		return strings.TrimSpace(req.Image), nil
	}
	if strings.TrimSpace(req.InputReference) != "" {
		// May be a URL string when JSON; multipart file handled below.
		if looksLikeURLOrData(req.InputReference) {
			return strings.TrimSpace(req.InputReference), nil
		}
	}

	contentType := c.GetHeader("Content-Type")
	if !strings.Contains(contentType, "multipart/form-data") {
		return "", nil
	}
	form, err := common.ParseMultipartFormReusable(c)
	if err != nil {
		return "", nil
	}
	for _, field := range []string{"input_reference", "image", "images"} {
		files := form.File[field]
		if len(files) == 0 {
			continue
		}
		fh := files[0]
		f, err := fh.Open()
		if err != nil {
			return "", errors.Wrap(err, "open uploaded image failed")
		}
		data, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			return "", errors.Wrap(err, "read uploaded image failed")
		}
		ct := fh.Header.Get("Content-Type")
		if ct == "" || ct == "application/octet-stream" {
			ct = http.DetectContentType(data)
		}
		return "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(data), nil
	}
	return "", nil
}

func looksLikeURLOrData(s string) bool {
	s = strings.TrimSpace(s)
	return strings.HasPrefix(s, "http://") ||
		strings.HasPrefix(s, "https://") ||
		strings.HasPrefix(s, "data:")
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
