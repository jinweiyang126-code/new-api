package miorouter

import (
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/stretchr/testify/require"
)

func TestDetectPayloadKind(t *testing.T) {
	require.Equal(t, kindBerryI2V, detectPayloadKind("mtree/Berry0.2_i2v_lora"))
	require.Equal(t, kindBerryImgURLI2V, detectPayloadKind("mtree/Berry0.5_i2v_preview"))
	require.Equal(t, kindBerryImgURLI2V, detectPayloadKind("mtree/Berry0.6_i2v_flash"))
	require.Equal(t, kindBerry07Media, detectPayloadKind("mtree/Berry0.7_i2v"))
	require.Equal(t, kindBerry07Media, detectPayloadKind("mtree/Berry0.7_i2v_pro"))
	require.Equal(t, kindBerryR2V, detectPayloadKind("mtree/Berry0.7_r2v"))
	require.Equal(t, kindBerryVideoEdit, detectPayloadKind("mtree/Berry0.7_videoedit"))
	require.Equal(t, kindBerry10, detectPayloadKind("mtree/Berry1.0"))
	require.Equal(t, kindBerry10, detectPayloadKind("mtree/Berry1.0_FHD_Turbo"))
	require.Equal(t, kindBlueberry, detectPayloadKind("mtree/Blueberry1.1"))
	require.Equal(t, kindFlashvsr, detectPayloadKind("mtree/Flashvsr"))
	require.Equal(t, kindWAnimate, detectPayloadKind("mtree/W_animate"))
	require.Equal(t, kindFaceSwap, detectPayloadKind("mtree/Faces_swap"))
	require.Equal(t, kindPromptGen, detectPayloadKind("mtree/Berry0.2_pro_prompt"))
	require.Equal(t, kindImageGen, detectPayloadKind("mtree/Zimage1.0_pro"))
	require.Equal(t, kindBerry07Image, detectPayloadKind("mtree/Berry0.7_image"))
	require.Equal(t, kindBerry07Image, detectPayloadKind("mtree/Berry0.7_image_pro"))
	require.Equal(t, kindQuenepaImage, detectPayloadKind("mtree/Quenepa_image_2.0"))
	require.Equal(t, kindQuenepaImage, detectPayloadKind("mtree/Quenepa-Image-2.1-pro"))
	require.Equal(t, kindImageEdit, detectPayloadKind("mtree/Quenepa_image_edit_pro"))
	require.Equal(t, kindImageEdit, detectPayloadKind("mtree/Quenepa_image_edit2.1_pro"))
}

func TestIsImageOutputKind(t *testing.T) {
	for _, m := range []string{
		"mtree/Zimage2.0_pro",
		"mtree/Zimage1.0_pro",
		"mtree/Quenepa_image_3.0_pro",
		"mtree/Quenepa_image_edit_pro",
		"mtree/Berry0.7_image",
		"mtree/Faces_swap",
		"mtree/Head_swap",
	} {
		require.True(t, isImageOutputKind(detectPayloadKind(m)), m)
	}
	for _, m := range []string{
		"mtree/Berry1.0",
		"mtree/Berry0.7_i2v",
		"mtree/Berry0.7_videoedit",
		"mtree/Zimage1.0_pro_prompt",
		"mtree/Blueberry1.1",
	} {
		require.False(t, isImageOutputKind(detectPayloadKind(m)), m)
	}
}

func TestBuildBlueberryPayload(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{Prompt: "move slowly", Size: "1920x1080"}
	payload := buildBlueberryPayload(req, "https://cdn/a.png")
	require.Equal(t, "move slowly", payload["prompt"])
	require.Equal(t, "1080P", payload["resolution"])
	media, ok := payload["media"].([]map[string]any)
	require.True(t, ok)
	require.Equal(t, "first_frame", media[0]["type"])
	require.Equal(t, "https://cdn/a.png", media[0]["url"])
}

func TestBuildFlashvsrPayload(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{
		Prompt:   "should not be forwarded",
		Metadata: map[string]interface{}{"video": "https://cdn/v.mp4"},
		Size:     "1080p",
	}
	payload := buildFlashvsrPayload(req, "")
	require.Equal(t, "https://cdn/v.mp4", payload["video"])
	require.Equal(t, "1080p", payload["target_resolution"])
	require.Nil(t, payload["prompt"])
}

func TestBuildPromptGenPayload(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{Prompt: "a cat"}
	payload := buildPromptGenPayload(req, "https://cdn/i.png")
	require.Equal(t, "a cat", payload["text"])
	require.Equal(t, "https://cdn/i.png", payload["image"])
	require.Nil(t, payload["prompt"])
}

func TestBuildFaceSwapPayload(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{Metadata: map[string]interface{}{"seed": 42}}
	payload := buildFaceSwapPayload("mtree/Faces_swap", req, "", []string{"https://cdn/target.png", "https://cdn/face.png"})
	require.Equal(t, "https://cdn/target.png", payload["image"])
	require.Equal(t, "https://cdn/face.png", payload["face_image"])
	require.Nil(t, payload["images"])
	require.Nil(t, payload["prompt"])
	require.Equal(t, 42, payload["seed"])

	head := buildFaceSwapPayload("mtree/Head_swap", req, "", []string{"https://cdn/target.png", "https://cdn/head.png"})
	require.Equal(t, "https://cdn/head.png", head["head_image"])
	require.Nil(t, head["face_image"])
}

func TestBuildImageGenPayload(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{Prompt: "cup", Size: "1024x768"}
	payload := buildImageGenPayload(req, "", nil)
	require.Equal(t, "cup", payload["prompt"])
	require.Equal(t, 1024, payload["width"])
	require.Equal(t, 768, payload["height"])
}

func TestBuildBerryImgURLI2VPayload05(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{Prompt: "clouds", Seconds: "5", Size: "720p"}
	payload := buildBerryImgURLI2VPayload("mtree/Berry0.5_i2v_preview", req, "https://cdn/a.png")
	require.Equal(t, "https://cdn/a.png", payload["img_url"])
	require.Nil(t, payload["image"])
	require.Equal(t, "720P", payload["resolution"])
	require.Equal(t, 5, payload["duration"])
	require.Equal(t, "clouds", payload["prompt"])
}

func TestBuildBerryImgURLI2VPayload06Clamps480(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{Prompt: "zoom", Seconds: "5", Size: "480p"}
	payload := buildBerryImgURLI2VPayload("mtree/Berry0.6_i2v_flash", req, "https://cdn/a.png")
	require.Equal(t, "https://cdn/a.png", payload["img_url"])
	require.Equal(t, "720P", payload["resolution"])
	require.Equal(t, 5, payload["duration"])
}

func TestBuildQuenepaImagePayload(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{Prompt: "cup", Size: "1024x1024"}
	payload := buildQuenepaImagePayload(req, "", nil)
	require.Equal(t, "cup", payload["prompt"])
	require.Equal(t, "1024*1024", payload["size"])
	require.Equal(t, 1, payload["n"])
	require.Nil(t, payload["width"])
	require.Nil(t, payload["image"])
	require.Nil(t, payload["images"])
}

func TestBuildQuenepaImagePayloadWithRefs(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{Prompt: "warmer", Size: "1024*1024"}
	payload := buildQuenepaImagePayload(req, "https://cdn/a.png", nil)
	require.Equal(t, "https://cdn/a.png", payload["image"])
	require.Nil(t, payload["images"])
	require.Equal(t, "direct", payload["prompt_extend_mode"])

	payload2 := buildQuenepaImagePayload(req, "", []string{"https://cdn/a.png", "https://cdn/b.png"})
	arr, ok := payload2["image"].([]string)
	require.True(t, ok)
	require.Equal(t, []string{"https://cdn/a.png", "https://cdn/b.png"}, arr)
	require.Nil(t, payload2["images"])
}

func TestBuildBerry07ImagePayload(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{Prompt: "cafe", Size: "1920x1080"}
	payload := buildBerry07ImagePayload(req, "", nil)
	require.Equal(t, "cafe", payload["prompt"])
	require.Equal(t, "2K", payload["size"])
	require.Equal(t, true, payload["thinking_mode"])
	require.Nil(t, payload["width"])
}

func TestBuildBerry07MediaPayload(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{Prompt: "walk", Seconds: "5", Size: "1280x720"}
	payload := buildBerry07MediaPayload("mtree/Berry0.7_i2v", req, "https://cdn/a.png", nil)
	require.Equal(t, "walk", payload["prompt"])
	require.Equal(t, "720P", payload["resolution"])
	media, ok := payload["media"].([]map[string]any)
	require.True(t, ok)
	require.Equal(t, "first_frame", media[0]["type"])
	require.Nil(t, payload["first_frame"])

	pro := buildBerry07MediaPayload("mtree/Berry0.7_i2v_pro", req, "https://cdn/a.png", nil)
	require.Equal(t, "https://cdn/a.png", pro["first_frame"])
	require.Nil(t, pro["media"])
}

func TestBuildBerryR2VPayload(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{
		Prompt:  "ref style",
		Seconds: "5",
		Size:    "1080p",
		Metadata: map[string]interface{}{
			"reference_videos": []string{"https://cdn/v.mp4"},
		},
	}
	payload := buildBerryR2VPayload(req, "https://cdn/r.png", nil)
	require.Nil(t, payload["reference_images"])
	require.Nil(t, payload["reference_videos"])
	media, ok := payload["media"].([]map[string]any)
	require.True(t, ok)
	require.Len(t, media, 2)
	require.Equal(t, "reference_video", media[0]["type"])
	require.Equal(t, "https://cdn/v.mp4", media[0]["url"])
	require.Equal(t, "reference_image", media[1]["type"])
	require.Equal(t, "https://cdn/r.png", media[1]["url"])
	require.Equal(t, "1080P", payload["resolution"])
	require.Equal(t, 5, payload["duration"])
}

func TestBuildBerryVideoEditPayload(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{
		Prompt: "color grade",
		Size:   "720p",
		Metadata: map[string]interface{}{"video": "https://cdn/src.mp4"},
	}
	payload := buildBerryVideoEditPayload(req, "")
	require.Nil(t, payload["video"])
	require.Equal(t, "color grade", payload["prompt"])
	require.Equal(t, "720P", payload["resolution"])
	media, ok := payload["media"].([]map[string]any)
	require.True(t, ok)
	require.Equal(t, "video", media[0]["type"])
	require.Equal(t, "https://cdn/src.mp4", media[0]["url"])
}

func TestBuildBerry10PayloadKeyframe(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{Prompt: "orbit", Seconds: "5", Size: "1080p"}
	payload := buildBerry10Payload("mtree/Berry1.0", req, "https://cdn/f.png", nil)
	require.Nil(t, payload["first_frame"])
	require.Equal(t, "1080P", payload["resolution"])
	media, ok := payload["media"].([]map[string]any)
	require.True(t, ok)
	require.Len(t, media, 1)
	require.Equal(t, "first_frame", media[0]["type"])
	require.Equal(t, "https://cdn/f.png", media[0]["url"])
}

func TestClampBerry10ResolutionUpper(t *testing.T) {
	require.Equal(t, "1080P", clampBerry10ResolutionUpper("mtree/Berry1.0_HD", "720P"))
	require.Equal(t, "1080P", clampBerry10ResolutionUpper("mtree/Berry1.0_HD_Turbo", "480P"))
	require.Equal(t, "2K", clampBerry10ResolutionUpper("mtree/Berry1.0_HD", "2K"))
	require.Equal(t, "2K", clampBerry10ResolutionUpper("mtree/Berry1.0_FHD", "1080P"))
	require.Equal(t, "2K", clampBerry10ResolutionUpper("mtree/Berry1.0_FHD_Turbo", "720P"))
	require.Equal(t, "4K", clampBerry10ResolutionUpper("mtree/Berry1.0_FHD", "4K"))
	require.Equal(t, "720P", clampBerry10ResolutionUpper("mtree/Berry1.0_SD", "480P"))
	require.Equal(t, "1080P", clampBerry10ResolutionUpper("mtree/Berry1.0", "4K"))
}

func TestBuildBerry10PayloadKeyframeFromMetadata(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{
		Prompt:  "orbit",
		Seconds: "5",
		Size:    "720p",
		Metadata: map[string]interface{}{
			"first_frame": "https://cdn/ff.png",
			"last_frame":  "https://cdn/lf.png",
		},
	}
	payload := buildBerry10Payload("mtree/Berry1.0_HD", req, "", nil)
	require.Equal(t, "1080P", payload["resolution"]) // 720p clamped for HD
	require.Nil(t, payload["first_frame"])
	require.Nil(t, payload["last_frame"])
	media, ok := payload["media"].([]map[string]any)
	require.True(t, ok)
	require.Len(t, media, 2)
	require.Equal(t, "first_frame", media[0]["type"])
	require.Equal(t, "https://cdn/ff.png", media[0]["url"])
	require.Equal(t, "last_frame", media[1]["type"])
	require.Equal(t, "https://cdn/lf.png", media[1]["url"])
}

func TestBuildImageEditPayload(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{Prompt: "remove bg"}
	payload := buildImageEditPayload(req, "https://cdn/i.png", nil)
	require.Equal(t, "https://cdn/i.png", payload["image"])
	require.Equal(t, "remove bg", payload["prompt"])
}
