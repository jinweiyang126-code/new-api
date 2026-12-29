package qoder

import (
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/stretchr/testify/require"
)

func TestConvertToQoderRequestTextToVideo(t *testing.T) {
	a := &TaskAdaptor{}
	info := &relaycommon.RelayInfo{}
	req := relaycommon.TaskSubmitReq{
		Model:    "video_happywan",
		Prompt:   "a kitten runs across a rooftop",
		Duration: 8,
		Size:     "1280x720",
	}

	qoderReq, err := a.convertToQoderRequest(info, req)
	require.NoError(t, err)
	require.Equal(t, "video_happywan", qoderReq.Model)
	require.Equal(t, "a kitten runs across a rooftop", qoderReq.Prompt)
	require.Equal(t, "720P", qoderReq.Resolution)
	require.Equal(t, "16:9", qoderReq.Ratio)
	require.Nil(t, qoderReq.InputReference)
	require.NotNil(t, qoderReq.Seconds)
	require.Equal(t, 8, *qoderReq.Seconds)
	require.NotNil(t, qoderReq.Audio)
	require.True(t, *qoderReq.Audio)
}

func TestConvertToQoderRequestImageToVideo(t *testing.T) {
	a := &TaskAdaptor{}
	info := &relaycommon.RelayInfo{}
	req := relaycommon.TaskSubmitReq{
		Model:   "video_happywan",
		Prompt:  "the kitten turns toward the camera",
		Image:   "https://cdn.example.com/first.webp",
		Seconds: "5",
		Size:    "720x1280",
	}

	qoderReq, err := a.convertToQoderRequest(info, req)
	require.NoError(t, err)
	require.NotNil(t, qoderReq.InputReference)
	require.Equal(t, "first_frame", qoderReq.InputReference.Type)
	require.Equal(t, "https://cdn.example.com/first.webp", qoderReq.InputReference.ImageURL)
	require.Equal(t, "9:16", qoderReq.Ratio)
	require.Equal(t, 5, *qoderReq.Seconds)
}

func TestConvertToQoderRequestPrime4KHDR(t *testing.T) {
	a := &TaskAdaptor{}
	info := &relaycommon.RelayInfo{}
	req := relaycommon.TaskSubmitReq{
		Model:  "video_happywan_prime",
		Prompt: "sunrise over a snowy ridge",
		Size:   "3840x2160",
		Metadata: map[string]interface{}{
			"dynamic_range": "hdr",
		},
	}

	qoderReq, err := a.convertToQoderRequest(info, req)
	require.NoError(t, err)
	require.Equal(t, "4K", qoderReq.Resolution)
	require.Equal(t, "hdr", qoderReq.DynamicRange)
}

func TestConvertToQoderRequestRejects4KAndHDROnBaseModel(t *testing.T) {
	a := &TaskAdaptor{}
	info := &relaycommon.RelayInfo{}

	_, err := a.convertToQoderRequest(info, relaycommon.TaskSubmitReq{
		Model:  "video_happywan",
		Prompt: "a kitten",
		Size:   "3840x2160",
	})
	require.ErrorContains(t, err, "4K")

	_, err = a.convertToQoderRequest(info, relaycommon.TaskSubmitReq{
		Model:  "video_happywan",
		Prompt: "a kitten",
		Metadata: map[string]interface{}{
			"dynamic_range": "hdr",
		},
	})
	require.ErrorContains(t, err, "HDR")
}

func TestConvertToQoderRequestRejectsLocalImage(t *testing.T) {
	a := &TaskAdaptor{}
	_, err := a.convertToQoderRequest(&relaycommon.RelayInfo{}, relaycommon.TaskSubmitReq{
		Model:  "video_happywan",
		Prompt: "a kitten",
		Image:  "data:image/png;base64,abc",
	})
	require.ErrorContains(t, err, "HTTP(S) URL")
}

func TestConvertToQoderRequestRejectsOutOfRangeSeconds(t *testing.T) {
	a := &TaskAdaptor{}
	_, err := a.convertToQoderRequest(&relaycommon.RelayInfo{}, relaycommon.TaskSubmitReq{
		Model:   "video_happywan",
		Prompt:  "a kitten",
		Seconds: "1",
	})
	require.ErrorContains(t, err, "seconds must be between")
}

func TestParseTaskResultCompleted(t *testing.T) {
	a := &TaskAdaptor{}
	body := []byte(`{
		"id":"video_01","object":"video","status":"completed","progress":100,
		"seconds":"5","resolution":"720p","video_url":"https://example.com/v.mp4",
		"usage":{"credits":75.19}
	}`)
	info, err := a.ParseTaskResult(body)
	require.NoError(t, err)
	require.Equal(t, "SUCCESS", info.Status)
	require.Equal(t, "https://example.com/v.mp4", info.Url)
	require.True(t, info.HasUpstreamUsage)
	require.Equal(t, 5.0, info.OutputSeconds)
	require.Equal(t, "720p", info.Resolution)
}

func TestParseTaskResultFailed(t *testing.T) {
	a := &TaskAdaptor{}
	info, err := a.ParseTaskResult([]byte(`{"id":"video_01","status":"failed","error":{"message":"upstream failed","type":"invalid_request_error","code":"bad"}}`))
	require.NoError(t, err)
	require.Equal(t, "FAILURE", info.Status)
	require.Equal(t, "upstream failed", info.Reason)
}

func TestBuildRequestURLDefaultBase(t *testing.T) {
	a := &TaskAdaptor{}
	a.Init(&relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{ChannelBaseUrl: ""}})
	url, err := a.BuildRequestURL(&relaycommon.RelayInfo{})
	require.NoError(t, err)
	require.Equal(t, "https://api.qoder.com/api/v1/torch/tasks", url)
}
