package happywan

import (
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/stretchr/testify/require"
)

func TestConvertToHappyWanRequestTextToVideo(t *testing.T) {
	a := &TaskAdaptor{}
	info := &relaycommon.RelayInfo{}
	req := relaycommon.TaskSubmitReq{
		Model:    "happywan",
		Prompt:   "a kitten runs across a rooftop",
		Duration: 8,
		Size:     "720P",
	}

	hwReq, err := a.convertToHappyWanRequest(info, req)
	require.NoError(t, err)
	require.Equal(t, "happywan", hwReq.Model)
	require.Equal(t, "a kitten runs across a rooftop", hwReq.Input.Prompt)
	require.Empty(t, hwReq.Input.Media)
	require.Equal(t, "auto", hwReq.Parameters.ReferenceTaskType)
	require.Equal(t, "720P", hwReq.Parameters.Resolution)
	require.Equal(t, "adaptive", hwReq.Parameters.Ratio)
	require.NotNil(t, hwReq.Parameters.Duration)
	require.Equal(t, 8, *hwReq.Parameters.Duration)
	require.NotNil(t, hwReq.Parameters.Audio)
	require.True(t, *hwReq.Parameters.Audio)
}

func TestConvertToHappyWanRequestImageToVideo(t *testing.T) {
	a := &TaskAdaptor{}
	info := &relaycommon.RelayInfo{}
	req := relaycommon.TaskSubmitReq{
		Model:  "happywan-prime",
		Prompt: "pumpkin cracks open",
		Image:  "https://cdn.example.com/first.webp",
		Images: []string{"https://cdn.example.com/first.webp", "https://cdn.example.com/last.webp"},
		Seconds: "5",
	}

	hwReq, err := a.convertToHappyWanRequest(info, req)
	require.NoError(t, err)
	require.Equal(t, "happywan-prime", hwReq.Model)
	require.Len(t, hwReq.Input.Media, 2)
	require.Equal(t, "first_frame", hwReq.Input.Media[0].Type)
	require.Equal(t, "https://cdn.example.com/first.webp", hwReq.Input.Media[0].URL)
	require.Equal(t, "last_frame", hwReq.Input.Media[1].Type)
	require.Equal(t, "https://cdn.example.com/last.webp", hwReq.Input.Media[1].URL)
	require.NotNil(t, hwReq.Parameters.Duration)
	require.Equal(t, 5, *hwReq.Parameters.Duration)
}

func TestConvertToHappyWanRequestMetadataMediaOverride(t *testing.T) {
	a := &TaskAdaptor{}
	info := &relaycommon.RelayInfo{}
	req := relaycommon.TaskSubmitReq{
		Model:  "happywan",
		Prompt: "图1中的人物站在雨夜街头",
		Image:  "https://cdn.example.com/ignored.jpg",
		Metadata: map[string]interface{}{
			"media": []interface{}{
				map[string]interface{}{"type": "reference_image", "url": "https://cdn.example.com/a.jpg"},
			},
			"reference_task_type": "reference",
			"resolution":         "1080P",
			"ratio":              "16:9",
			"duration":           10,
		},
	}

	hwReq, err := a.convertToHappyWanRequest(info, req)
	require.NoError(t, err)
	require.Equal(t, "reference", hwReq.Parameters.ReferenceTaskType)
	require.Equal(t, "1080P", hwReq.Parameters.Resolution)
	require.Equal(t, "16:9", hwReq.Parameters.Ratio)
	require.NotNil(t, hwReq.Parameters.Duration)
	require.Equal(t, 10, *hwReq.Parameters.Duration)
	require.Len(t, hwReq.Input.Media, 1)
	require.Equal(t, "reference_image", hwReq.Input.Media[0].Type)
}

func TestBuildRequestURLRequiresBaseURL(t *testing.T) {
	a := &TaskAdaptor{}
	a.Init(&relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{ChannelBaseUrl: ""}})
	_, err := a.BuildRequestURL(&relaycommon.RelayInfo{})
	require.Error(t, err)
}

func TestParseTaskResultSucceededUsage(t *testing.T) {
	a := &TaskAdaptor{}
	body := []byte(`{
		"output": {"task_id":"t1","task_status":"SUCCEEDED","video_url":"https://example.com/v.mp4"},
		"usage": {"input_video_duration":0,"output_video_duration":5.0,"SR":720}
	}`)
	info, err := a.ParseTaskResult(body)
	require.NoError(t, err)
	require.Equal(t, "SUCCESS", info.Status)
	require.Equal(t, "https://example.com/v.mp4", info.Url)
	require.True(t, info.HasUpstreamUsage)
	require.Equal(t, 5.0, info.OutputSeconds)
	require.Equal(t, "720P", info.Resolution)
}
