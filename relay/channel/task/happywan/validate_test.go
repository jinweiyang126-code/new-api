package happywan

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func intPtr(v int) *int { return &v }

func TestValidateEditRequiresVideoAndSmartDuration(t *testing.T) {
	req := &VideoRequest{
		Model: "happywan",
		Input: VideoInput{
			Prompt: "0-3秒转为黏土风格",
			Media:  []MediaItem{{Type: "reference_video", URL: "https://cdn.example.com/a.mp4"}},
		},
		Parameters: &VideoParameters{
			ReferenceTaskType: "edit",
			Resolution:        "1080P",
			Ratio:             "adaptive",
			Duration:          intPtr(-1),
		},
	}
	require.NoError(t, validateHappyWanRequest(req))
}

func TestValidateEditRejectsPositiveDuration(t *testing.T) {
	req := &VideoRequest{
		Model: "happywan",
		Input: VideoInput{
			Media: []MediaItem{{Type: "reference_video", URL: "https://cdn.example.com/a.mp4"}},
		},
		Parameters: &VideoParameters{
			ReferenceTaskType: "edit",
			Ratio:             "adaptive",
			Duration:          intPtr(5),
		},
	}
	require.Error(t, validateHappyWanRequest(req))
}

func TestValidateExtendRejectsImages(t *testing.T) {
	req := &VideoRequest{
		Model: "happywan",
		Input: VideoInput{
			Media: []MediaItem{
				{Type: "reference_video", URL: "https://cdn.example.com/a.mp4"},
				{Type: "reference_image", URL: "https://cdn.example.com/a.jpg"},
			},
		},
		Parameters: &VideoParameters{
			ReferenceTaskType: "extend",
			Ratio:             "adaptive",
			Duration:          intPtr(5),
		},
	}
	require.Error(t, validateHappyWanRequest(req))
}

func TestValidateRejectsFrameAndReferenceMix(t *testing.T) {
	req := &VideoRequest{
		Model: "happywan",
		Input: VideoInput{
			Prompt: "x",
			Media: []MediaItem{
				{Type: "first_frame", URL: "https://cdn.example.com/f.jpg"},
				{Type: "reference_image", URL: "https://cdn.example.com/r.jpg"},
			},
		},
		Parameters: &VideoParameters{
			ReferenceTaskType: "auto",
			Duration:          intPtr(5),
		},
	}
	require.Error(t, validateHappyWanRequest(req))
}

func TestValidateReferenceRequiresReferenceMedia(t *testing.T) {
	req := &VideoRequest{
		Model: "happywan",
		Input: VideoInput{Prompt: "图1人物"},
		Parameters: &VideoParameters{
			ReferenceTaskType: "reference",
			Duration:          intPtr(8),
		},
	}
	require.Error(t, validateHappyWanRequest(req))
}
