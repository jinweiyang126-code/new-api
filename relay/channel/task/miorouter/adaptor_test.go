package miorouter

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestDoResponseCapturesMioRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/videos", nil)

	body := `{
		"code":"200",
		"request_id":"mio-hist-req-42",
		"output":{"task_id":"upstream-task-1","task_status":"PENDING"}
	}`
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
	info := &relaycommon.RelayInfo{OriginModelName: "mtree/Berry1.0"}
	info.TaskRelayInfo = &relaycommon.TaskRelayInfo{PublicTaskID: "task_public_1"}

	a := &TaskAdaptor{}
	upstreamID, _, taskErr := a.DoResponse(c, resp, info)
	require.Nil(t, taskErr)
	require.Equal(t, "upstream-task-1", upstreamID)
	require.Equal(t, "mio-hist-req-42", c.GetString(common.UpstreamRequestIdKey))
}

func TestGenerationURL(t *testing.T) {
	require.Equal(t,
		"https://api.miorouter.com/vendors/mtree/Berry0.2_i2v_lora/v1/generation",
		generationURL("https://api.miorouter.com", "mtree/Berry0.2_i2v_lora", ""),
	)
	require.Equal(t,
		"https://api.miorouter.com/vendors/mtree/Berry0.2_i2v_lora/v1/generation/abc-123",
		generationURL("https://api.miorouter.com/", "mtree/Berry0.2_i2v_lora", "abc-123"),
	)
}

func TestNormalizeResolution(t *testing.T) {
	require.Equal(t, "480p", normalizeResolution("480p"))
	require.Equal(t, "720p", normalizeResolution("720P"))
	require.Equal(t, "720p", normalizeResolution("1280x720"))
	require.Equal(t, "720p", normalizeResolution("720x1280"))
	require.Equal(t, "1080p", normalizeResolution("1920x1080"))
	require.Equal(t, "2k", normalizeResolution("2K"))
	require.Equal(t, "1k", normalizeResolution("1K"))
	require.Equal(t, "4k", normalizeResolution("4k"))
	require.Equal(t, "4k", normalizeResolution("3840x2160"))
	require.Equal(t, "", normalizeResolution("weird"))
}

func TestAdjustBillingOnCompleteNormalizesUppercaseResolution(t *testing.T) {
	a := &TaskAdaptor{}
	// Same tier shape as Berry1.0_HD: 2k must not fall through to the 1080p default.
	expr := `tier("Berry1.0_HD", seconds * (resolution == "4k" ? 0.075 : (resolution == "2k" ? 0.065 : (resolution == "1080p" ? 0.06 : 0.06))))`
	task := &model.Task{
		PrivateData: model.TaskPrivateData{
			BillingContext: &model.TaskBillingContext{
				TaskExprMode:   true,
				ExprString:     expr,
				GroupRatio:     1,
				TaskSeconds:    5,
				TaskResolution: "1080p",
			},
		},
		Data: json.RawMessage(`{
			"code":"200",
			"usage":{"duration":5,"resolution":"2K","output_video_duration":5},
			"output":{"task_id":"t1","task_status":"SUCCEEDED"}
		}`),
	}
	quota := a.AdjustBillingOnComplete(task, nil)
	// 5 * 0.065 * 500000 = 162500 (not 5 * 0.06 = 150000)
	require.Equal(t, 162500, quota)
}

func TestResolutionPriceRatio(t *testing.T) {
	require.Equal(t, 1.0, resolutionPriceRatio("480p"))
	require.Equal(t, 2.0, resolutionPriceRatio("720p"))
	require.Equal(t, 2.0, resolutionPriceRatio("1080p"))
}

func TestEstimateBillingSecondsAndResolution(t *testing.T) {
	a := &TaskAdaptor{}
	req := relaycommon.TaskSubmitReq{
		Seconds: "5",
		Size:    "1280x720",
	}
	ratios := map[string]float64{}
	seconds := resolveSeconds(req)
	ratios["seconds"] = float64(seconds)
	resolution := resolveResolution(req)
	if ratio := resolutionPriceRatio(resolution); ratio != 1 {
		ratios["size"] = ratio
	}
	_ = a
	require.Equal(t, 5.0, ratios["seconds"])
	require.Equal(t, 2.0, ratios["size"])
	require.Equal(t, "720p", resolution)
}

func TestEstimateBillingImageCount(t *testing.T) {
	req := relaycommon.TaskSubmitReq{
		Metadata: map[string]interface{}{
			"n": 3,
		},
	}
	require.Equal(t, 3, resolveImageCount(req))
}

func TestEstimateBillingVideoEditInputOutputSeconds(t *testing.T) {
	req := relaycommon.TaskSubmitReq{
		Model:   "mtree/Berry0.7_videoedit",
		Seconds: "8",
		Size:    "720p",
		Metadata: map[string]interface{}{
			"input_video_duration": 6,
		},
	}
	inSec := resolveInputSeconds(req)
	outSec := resolveSeconds(req)
	require.Equal(t, 6, inSec)
	require.Equal(t, 8, outSec)
	require.Equal(t, kindBerryVideoEdit, detectPayloadKind(req.Model))
}

func TestExtractMioDurationsFromUsage(t *testing.T) {
	out := mioOutput{
		Usage: json.RawMessage(`{"input_video_duration":4.2,"output_video_duration":"5"}`),
	}
	in, outSec := extractMioDurations(out)
	require.InDelta(t, 4.2, in, 1e-9)
	require.InDelta(t, 5.0, outSec, 1e-9)
}

func TestExtractMioUsageQuenepaImages(t *testing.T) {
	out := mioOutput{
		Usage: json.RawMessage(`{
			"input_image_type":"qima_input_1k",
			"input_image_count":1,
			"output_image_type":"qima_output_1k",
			"output_image_count":1
		}`),
	}
	u := extractMioUsage(out)
	require.True(t, u.found)
	require.True(t, u.hasInputImages)
	require.Equal(t, 1.0, u.inputImageCount)
	require.True(t, u.hasOutputImages)
	require.Equal(t, 1.0, u.outputImageCount)
	require.Equal(t, "1k", u.resolution)
}

func TestExtractMioUsageMeteredTotal(t *testing.T) {
	out := mioOutput{
		Usage: json.RawMessage(`{"duration":10.1}`),
	}
	u := extractMioUsage(out)
	require.True(t, u.found)
	require.InDelta(t, 10.1, u.totalSeconds, 1e-9)
	require.Equal(t, 0.0, u.inputSeconds)
	require.Equal(t, 0.0, u.outputSeconds)
}

func TestAdjustBillingOnCompleteVideoeditFractional(t *testing.T) {
	a := &TaskAdaptor{}
	expr := `tier("videoedit", (input_seconds + output_seconds) * (resolution == "1080p" ? 0.1125 : 0.075))`
	task := &model.Task{
		PrivateData: model.TaskPrivateData{
			BillingContext: &model.TaskBillingContext{
				TaskExprMode:      true,
				ExprString:        expr,
				GroupRatio:        1,
				TaskInputSeconds:  5,
				TaskOutputSeconds: 5,
				TaskResolution:    "720p",
			},
		},
		Data: json.RawMessage(`{
			"code":"ok",
			"output":{
				"task_id":"t1",
				"task_status":"SUCCEEDED",
				"usage":{"input_video_duration":5.05,"output_video_duration":5.05}
			}
		}`),
	}
	quota := a.AdjustBillingOnComplete(task, nil)
	// 10.1 * 0.075 * 500000 = 378750
	require.Equal(t, 378750, quota)
}

func TestAdjustBillingOnCompleteVideoeditRootUsage(t *testing.T) {
	// Live Mio poll bodies put usage at response root, not under output.
	a := &TaskAdaptor{}
	expr := `tier("videoedit", (input_seconds + output_seconds) * (resolution == "1080p" ? 0.1125 : 0.075))`
	task := &model.Task{
		PrivateData: model.TaskPrivateData{
			BillingContext: &model.TaskBillingContext{
				TaskExprMode:      true,
				ExprString:        expr,
				GroupRatio:        1,
				TaskInputSeconds:  5,
				TaskOutputSeconds: 5,
				TaskResolution:    "720p",
			},
		},
		Data: json.RawMessage(`{
			"code":"200",
			"usage":{
				"SR":720,
				"duration":10.04,
				"resolution":"720p",
				"input_video_duration":5.02,
				"output_video_duration":5.02
			},
			"output":{
				"task_id":"t1",
				"task_status":"SUCCEEDED",
				"video_url":["https://cdn.example/v.mp4"]
			}
		}`),
	}
	quota := a.AdjustBillingOnComplete(task, nil)
	// 10.04 * 0.075 * 500000 = 376500
	require.Equal(t, 376500, quota)
}

func TestParseTaskResultRootUsage(t *testing.T) {
	a := &TaskAdaptor{}
	body := []byte(`{
		"code":"200",
		"usage":{"input_video_duration":5.02,"output_video_duration":5.02,"duration":10.04},
		"output":{
			"task_id":"tid-1",
			"task_status":"SUCCEEDED",
			"video_url":"https://cdn.example/v.mp4"
		}
	}`)
	info, err := a.ParseTaskResult(body)
	require.NoError(t, err)
	require.True(t, info.HasUpstreamUsage)
	require.Equal(t, 5.02, info.InputSeconds)
	require.Equal(t, 5.02, info.OutputSeconds)
}

func TestAdjustBillingOnCompleteVideoeditMeteredTotal(t *testing.T) {
	a := &TaskAdaptor{}
	expr := `tier("videoedit", (input_seconds + output_seconds) * 0.075)`
	task := &model.Task{
		PrivateData: model.TaskPrivateData{
			BillingContext: &model.TaskBillingContext{
				TaskExprMode:      true,
				ExprString:        expr,
				GroupRatio:        1,
				TaskInputSeconds:  5,
				TaskOutputSeconds: 5,
			},
		},
		Data: json.RawMessage(`{
			"output":{"task_status":"SUCCEEDED","usage":{"duration":10.1}}
		}`),
	}
	quota := a.AdjustBillingOnComplete(task, nil)
	require.Equal(t, 378750, quota)
}

func TestAdjustBillingOnCompleteQuenepaInputImageTrueUp(t *testing.T) {
	a := &TaskAdaptor{}
	expr := `tier("Quenepa_image_3.0", image_count * 0.0225 + input_image_count * 0.00225)`
	task := &model.Task{
		PrivateData: model.TaskPrivateData{
			BillingContext: &model.TaskBillingContext{
				TaskExprMode:        true,
				ExprString:          expr,
				GroupRatio:          1,
				TaskImageCount:      1,
				TaskInputImageCount: 2, // pre-charge overcounted
			},
		},
		Data: json.RawMessage(`{
			"output":{
				"task_status":"SUCCEEDED",
				"usage":{
					"input_image_count":1,
					"output_image_count":1,
					"output_image_type":"qima_output_1k"
				}
			}
		}`),
	}
	quota := a.AdjustBillingOnComplete(task, nil)
	// 0.0225 + 0.00225 = 0.02475 → 12375
	require.Equal(t, 12375, quota)
}

func TestParseTaskResultSucceeded(t *testing.T) {
	a := &TaskAdaptor{}
	body := []byte(`{
		"code":"ok",
		"message":"success",
		"output":{
			"task_id":"tid-1",
			"task_status":"SUCCEEDED",
			"video_url":"https://cdn.example/v.mp4"
		}
	}`)
	info, err := a.ParseTaskResult(body)
	require.NoError(t, err)
	require.Equal(t, "SUCCESS", string(info.Status))
	require.Equal(t, "https://cdn.example/v.mp4", info.Url)
}

func TestParseTaskResultZimageOutputImages(t *testing.T) {
	a := &TaskAdaptor{}
	body := []byte(`{
		"code":"200",
		"message":"Success",
		"output":{
			"task_status":"SUCCEEDED",
			"data":["https://files.miorouter.com/a.png?sig=1"],
			"task_id":"task_8754691",
			"output_images":["https://files.miorouter.com/a.png?sig=1"]
		},
		"request_id":"177bb7f3"
	}`)
	info, err := a.ParseTaskResult(body)
	require.NoError(t, err)
	require.Equal(t, "SUCCESS", string(info.Status))
	require.Equal(t, "https://files.miorouter.com/a.png?sig=1", info.Url)
}

func TestParseTaskResultDataOnly(t *testing.T) {
	a := &TaskAdaptor{}
	body := []byte(`{"output":{"task_id":"t","task_status":"SUCCEEDED","data":["https://files.miorouter.com/b.png"]}}`)
	info, err := a.ParseTaskResult(body)
	require.NoError(t, err)
	require.Equal(t, "SUCCESS", string(info.Status))
	require.Equal(t, "https://files.miorouter.com/b.png", info.Url)
}

func TestParseTaskResultSucceededWaitsForURL(t *testing.T) {
	a := &TaskAdaptor{}
	body := []byte(`{"output":{"task_id":"tid-1","task_status":"SUCCEEDED","video_url":null}}`)
	info, err := a.ParseTaskResult(body)
	require.NoError(t, err)
	require.Equal(t, "IN_PROGRESS", string(info.Status))
}

func TestParseTaskResultFailed(t *testing.T) {
	a := &TaskAdaptor{}
	body := []byte(`{
		"output":{
			"task_id":"tid-1",
			"task_status":"FAILED",
			"task_msg":"safety check failed"
		}
	}`)
	info, err := a.ParseTaskResult(body)
	require.NoError(t, err)
	require.Equal(t, "FAILURE", string(info.Status))
	require.Contains(t, info.Reason, "safety check")
}

func TestParseTaskResultVideoURLArray(t *testing.T) {
	a := &TaskAdaptor{}
	body := []byte(`{
		"output":{
			"task_id":"tid-1",
			"task_status":"SUCCEEDED",
			"video_url":["https://cdn.example/a.mp4","https://cdn.example/b.mp4"]
		}
	}`)
	info, err := a.ParseTaskResult(body)
	require.NoError(t, err)
	require.Equal(t, "https://cdn.example/a.mp4", info.Url)
}
