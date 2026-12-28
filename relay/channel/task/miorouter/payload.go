package miorouter

import (
	"fmt"
	"strconv"
	"strings"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

// payloadKind selects generation input.payload shape from the catalog model id.
type payloadKind int

const (
	kindBerryI2V payloadKind = iota
	kindBerryImgURLI2V // Berry0.5 / 0.6: img_url + uppercase resolution
	kindBerry07Media
	kindBerryR2V
	kindBerryVideoEdit
	kindBerry10
	kindBlueberry
	kindFlashvsr
	kindWAnimate
	kindFaceSwap
	kindImageEdit
	kindPromptGen
	kindImageGen     // Zimage-style width/height
	kindQuenepaImage // size "W*H" + n
	kindBerry07Image // size tier e.g. "2K"
)

func detectPayloadKind(modelName string) payloadKind {
	lower := strings.ToLower(modelName)
	switch {
	case strings.Contains(lower, "blueberry"):
		return kindBlueberry
	case strings.Contains(lower, "flashvsr"):
		return kindFlashvsr
	case strings.Contains(lower, "w_animate"):
		return kindWAnimate
	case strings.Contains(lower, "faces_swap"), strings.Contains(lower, "head_swap"):
		return kindFaceSwap
	case strings.Contains(lower, "pro_prompt"):
		return kindPromptGen
	case strings.Contains(lower, "videoedit"):
		return kindBerryVideoEdit
	case strings.Contains(lower, "r2v"):
		return kindBerryR2V
	case strings.Contains(lower, "berry1.0"), strings.Contains(lower, "berry1_0"):
		return kindBerry10
	case strings.Contains(lower, "berry0.7_i2v"), strings.Contains(lower, "berry0.7-i2v"):
		return kindBerry07Media
	case strings.Contains(lower, "berry0.5_i2v"), strings.Contains(lower, "berry0.5-i2v"),
		strings.Contains(lower, "berry0.6_i2v"), strings.Contains(lower, "berry0.6-i2v"):
		return kindBerryImgURLI2V
	case strings.Contains(lower, "image_edit"),
		strings.Contains(lower, "image-edit"),
		strings.Contains(lower, "_edit_pro"),
		strings.Contains(lower, "_edit2"):
		return kindImageEdit
	case strings.Contains(lower, "berry0.7_image"), strings.Contains(lower, "berry0.7-image"):
		return kindBerry07Image
	case strings.Contains(lower, "quenepa_image"), strings.Contains(lower, "quenepa-image"):
		return kindQuenepaImage
	case strings.Contains(lower, "zimage"),
		strings.Contains(lower, "_image"):
		if strings.Contains(lower, "i2v") ||
			strings.Contains(lower, "r2v") ||
			strings.Contains(lower, "videoedit") ||
			strings.Contains(lower, "video") {
			return kindBerryI2V
		}
		return kindImageGen
	default:
		return kindBerryI2V
	}
}

func isImageOutputKind(kind payloadKind) bool {
	switch kind {
	case kindImageGen, kindQuenepaImage, kindBerry07Image, kindImageEdit, kindFaceSwap:
		return true
	default:
		return false
	}
}

func buildGenerationPayload(kind payloadKind, modelName string, req *relaycommon.TaskSubmitReq, imageURL string, images []string) map[string]any {
	var payload map[string]any
	switch kind {
	case kindBlueberry:
		payload = buildBlueberryPayload(req, imageURL)
	case kindFlashvsr:
		payload = buildFlashvsrPayload(req, imageURL)
	case kindWAnimate:
		payload = buildWAnimatePayload(req, imageURL)
	case kindFaceSwap:
		payload = buildFaceSwapPayload(modelName, req, imageURL, images)
	case kindImageEdit:
		payload = buildImageEditPayload(req, imageURL, images)
	case kindPromptGen:
		payload = buildPromptGenPayload(req, imageURL)
	case kindImageGen:
		payload = buildImageGenPayload(req, imageURL, images)
	case kindQuenepaImage:
		payload = buildQuenepaImagePayload(req, imageURL, images)
	case kindBerry07Image:
		payload = buildBerry07ImagePayload(req, imageURL, images)
	case kindBerryImgURLI2V:
		payload = buildBerryImgURLI2VPayload(modelName, req, imageURL)
	case kindBerry07Media:
		payload = buildBerry07MediaPayload(modelName, req, imageURL, images)
	case kindBerryR2V:
		payload = buildBerryR2VPayload(req, imageURL, images)
	case kindBerryVideoEdit:
		payload = buildBerryVideoEditPayload(req, imageURL)
	case kindBerry10:
		payload = buildBerry10Payload(modelName, req, imageURL, images)
	default:
		payload = buildBerryI2VPayload(req, imageURL)
	}
	// Allow model-specific extras via metadata without clobbering template keys.
	mergeMissingMetadata(req, payload)
	// i2v_pro rejects media[]; strip even if metadata tried to reintroduce it.
	if kind == kindBerry07Media && strings.Contains(strings.ToLower(modelName), "i2v_pro") {
		delete(payload, "media")
	}
	return payload
}

func mergeMissingMetadata(req *relaycommon.TaskSubmitReq, payload map[string]any) {
	if req == nil || req.Metadata == nil || payload == nil {
		return
	}
	skip := map[string]bool{
		"count": true, "n": true, "image_count": true, "quality": true,
		"response": true, "duration": true, "resolution": true,
		// Consumed into other payload shapes (media[] / image+face_image / etc.).
		"reference_images": true, "reference_videos": true, "reference_audios": true,
		"face_image": true, "head_image": true, "img_url": true,
		"first_frame": true, "last_frame": true, "last_image": true,
		"driving_audio": true, "first_clip": true,
		// videoedit folds metadata.video into media[{type:video}]; Flashvsr/W_animate
		// already set payload["video"] so the exists-check also covers them.
		"video": true,
	}
	for k, v := range req.Metadata {
		if skip[k] {
			continue
		}
		if _, exists := payload[k]; exists {
			continue
		}
		payload[k] = v
	}
}

func buildBerryI2VPayload(req *relaycommon.TaskSubmitReq, imageURL string) map[string]any {
	payload := map[string]any{
		"prompt":     req.Prompt,
		"duration":   resolveSeconds(*req),
		"resolution": resolveResolution(*req),
	}
	if imageURL != "" {
		payload["image"] = imageURL
	}
	copyMetadataKeys(req, payload, "last_image", "seed", "loras", "high_noise_loras", "low_noise_loras")
	return payload
}

// Berry0.5_i2v_preview / Berry0.6_i2v_flash: official docs use img_url + uppercase Pn.
func buildBerryImgURLI2VPayload(modelName string, req *relaycommon.TaskSubmitReq, imageURL string) map[string]any {
	lower := strings.ToLower(modelName)
	is06 := strings.Contains(lower, "berry0.6")

	seconds := resolveSeconds(*req)
	if is06 {
		if seconds < 2 {
			seconds = 2
		}
		if seconds > 15 {
			seconds = 15
		}
	} else {
		// Berry0.5: only 5 or 10.
		if seconds <= 5 {
			seconds = 5
		} else {
			seconds = 10
		}
	}

	fallback := "1080P"
	res := resolveResolutionUpper(*req, fallback)
	if is06 && res == "480P" {
		res = "720P"
	}

	payload := map[string]any{
		"duration":   seconds,
		"resolution": res,
	}
	if req.Prompt != "" {
		payload["prompt"] = req.Prompt
	}
	img := firstNonEmpty(imageURL, metaString(req, "img_url"), metaString(req, "image"))
	if img != "" {
		payload["img_url"] = img
	}
	if audioURL := firstNonEmpty(metaString(req, "audio_url"), metaString(req, "driving_audio")); audioURL != "" {
		payload["audio_url"] = audioURL
	}
	copyMetadataKeys(req, payload,
		"negative_prompt", "prompt_extend", "watermark", "seed",
		"disable_content_moderation", "audio", "shot_type")
	return payload
}

func buildQuenepaImagePayload(req *relaycommon.TaskSubmitReq, imageURL string, images []string) map[string]any {
	// Official Quenepa_image_2.0/3.0 docs: reference images go in payload.image
	// (string | array, 1–3). Field name is "image", not "images".
	payload := map[string]any{
		"prompt": req.Prompt,
		"size":   resolveQuenepaSize(req),
		"n":      resolveImageCount(*req),
	}
	urls := collectNonVideoURLs(imageURL, images)
	if len(urls) == 0 {
		urls = collectImageURLs(req, imageURL)
	}
	if len(urls) > 3 {
		urls = urls[:3]
	}
	if len(urls) == 1 {
		payload["image"] = urls[0]
	} else if len(urls) > 1 {
		payload["image"] = urls
	}
	copyMetadataKeys(req, payload,
		"prompt_extend", "prompt_extend_mode", "enable_thinking",
		"watermark", "seed", "disable_content_moderation", "negative_prompt")
	// Docs: agent rewriting cannot be combined with image inputs.
	if len(urls) > 0 {
		if _, ok := payload["prompt_extend_mode"]; !ok {
			payload["prompt_extend_mode"] = "direct"
		}
	}
	if s := metaString(req, "size"); s != "" {
		payload["size"] = s
	}
	return payload
}

func buildBerry07ImagePayload(req *relaycommon.TaskSubmitReq, imageURL string, images []string) map[string]any {
	payload := map[string]any{
		"prompt":            req.Prompt,
		"size":              resolveBerry07ImageSize(req),
		"n":                 resolveImageCount(*req),
		"enable_sequential": false,
		"thinking_mode":     true,
	}
	urls := collectNonVideoURLs(imageURL, images)
	if len(urls) == 0 {
		urls = collectImageURLs(req, imageURL)
	}
	if len(urls) == 1 {
		payload["images"] = urls
	} else if len(urls) > 1 {
		payload["images"] = urls
	}
	copyMetadataKeys(req, payload,
		"enable_sequential", "thinking_mode", "watermark", "seed",
		"disable_content_moderation", "negative_prompt")
	if s := metaString(req, "size"); s != "" {
		payload["size"] = s
	}
	return payload
}

func resolveQuenepaSize(req *relaycommon.TaskSubmitReq) string {
	if s := metaString(req, "size"); s != "" {
		return s
	}
	raw := strings.TrimSpace(req.Size)
	if raw == "" {
		return "1024*1024"
	}
	if strings.Contains(raw, "*") {
		return raw
	}
	w, h := parseSizeWH(raw)
	if w > 0 && h > 0 {
		return strconv.Itoa(w) + "*" + strconv.Itoa(h)
	}
	return "1024*1024"
}

func resolveBerry07ImageSize(req *relaycommon.TaskSubmitReq) string {
	if s := metaString(req, "size"); s != "" {
		return s
	}
	raw := strings.TrimSpace(req.Size)
	if raw == "" {
		return "2K"
	}
	upper := strings.ToUpper(raw)
	switch upper {
	case "1K", "2K", "4K":
		return upper
	}
	// Pixel sizes from experience → nearest tier label.
	w, h := parseSizeWH(raw)
	maxSide := w
	if h > maxSide {
		maxSide = h
	}
	if maxSide >= 3000 {
		return "4K"
	}
	if maxSide >= 1500 {
		return "2K"
	}
	if maxSide > 0 {
		return "1K"
	}
	return "2K"
}

// Berry0.7_i2v uses media[] roles; Berry0.7_i2v_pro uses top-level first_frame
// (official curl) and rejects media as an unexpected input option.
func buildBerry07MediaPayload(modelName string, req *relaycommon.TaskSubmitReq, imageURL string, images []string) map[string]any {
	payload := map[string]any{
		"duration":   resolveSeconds(*req),
		"resolution": resolveResolutionUpper(*req, "1080P"),
	}
	if req.Prompt != "" {
		payload["prompt"] = req.Prompt
	}
	firstURL := firstNonEmpty(
		imageURL,
		firstImageURL(images),
		metaString(req, "first_frame"),
		mediaURLByType(metaAny(req, "media"), "first_frame"),
	)
	isPro := strings.Contains(strings.ToLower(modelName), "i2v_pro")
	if isPro {
		if firstURL != "" && !looksLikeVideoURL(firstURL) {
			payload["first_frame"] = firstURL
		}
		lastExtra := ""
		if len(images) > 1 {
			lastExtra = strings.TrimSpace(images[1])
		}
		if last := firstNonEmpty(metaString(req, "last_frame"), metaString(req, "last_image"), lastExtra); last != "" {
			payload["last_frame"] = last
		}
		copyMetadataKeys(req, payload,
			"negative_prompt", "prompt_extend", "watermark", "seed", "audio", "disable_content_moderation")
		return payload
	}
	if media := metaAny(req, "media"); media != nil {
		payload["media"] = media
	} else {
		items := make([]map[string]any, 0, 3)
		first := firstURL
		if first != "" {
			role := "first_frame"
			if looksLikeVideoURL(first) || metaString(req, "first_clip") != "" {
				if clip := metaString(req, "first_clip"); clip != "" {
					first = clip
				}
				role = "first_clip"
			}
			items = append(items, map[string]any{"type": role, "url": first})
		}
		if last := firstNonEmpty(metaString(req, "last_frame"), metaString(req, "last_image")); last != "" {
			items = append(items, map[string]any{"type": "last_frame", "url": last})
		} else if len(images) > 1 {
			items = append(items, map[string]any{"type": "last_frame", "url": images[1]})
		}
		if audio := metaString(req, "driving_audio"); audio != "" {
			items = append(items, map[string]any{"type": "driving_audio", "url": audio})
		}
		if len(items) > 0 {
			payload["media"] = items
		}
	}
	copyMetadataKeys(req, payload,
		"negative_prompt", "prompt_extend", "watermark", "seed", "disable_content_moderation")
	return payload
}

func firstImageURL(images []string) string {
	if len(images) == 0 {
		return ""
	}
	return strings.TrimSpace(images[0])
}

func mediaURLByType(media any, wantType string) string {
	wantType = strings.TrimSpace(wantType)
	if media == nil || wantType == "" {
		return ""
	}
	switch items := media.(type) {
	case []map[string]any:
		for _, item := range items {
			if strings.EqualFold(fmt.Sprint(item["type"]), wantType) {
				if u := strings.TrimSpace(fmt.Sprint(item["url"])); u != "" && u != "<nil>" {
					return u
				}
			}
		}
	case []any:
		for _, raw := range items {
			item, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if strings.EqualFold(fmt.Sprint(item["type"]), wantType) {
				if u := strings.TrimSpace(fmt.Sprint(item["url"])); u != "" && u != "<nil>" {
					return u
				}
			}
		}
	}
	return ""
}

// Berry0.7_r2v: official curl uses media[] with type reference_image / reference_video
// (not reference_images[] / reference_videos[]), plus prompt/duration/resolution.
func buildBerryR2VPayload(req *relaycommon.TaskSubmitReq, imageURL string, images []string) map[string]any {
	payload := map[string]any{
		"duration":   resolveSeconds(*req),
		"resolution": resolveResolutionUpper(*req, "1080P"),
	}
	if req.Prompt != "" {
		payload["prompt"] = req.Prompt
	}

	if media := metaAny(req, "media"); media != nil {
		payload["media"] = media
		copyMetadataKeys(req, payload, "seed", "prompt_extend", "negative_prompt")
		return payload
	}

	items := make([]map[string]any, 0, 5)
	appendRef := func(typ, url string) {
		url = strings.TrimSpace(url)
		if url == "" {
			return
		}
		items = append(items, map[string]any{"type": typ, "url": url})
	}

	for _, u := range metaStringSlice(req, "reference_images") {
		appendRef("reference_image", u)
	}
	for _, u := range metaStringSlice(req, "reference_videos") {
		appendRef("reference_video", u)
	}
	if v := metaString(req, "video"); v != "" {
		appendRef("reference_video", v)
	}
	for _, u := range collectNonVideoURLs(imageURL, images) {
		appendRef("reference_image", u)
	}
	if looksLikeVideoURL(imageURL) {
		appendRef("reference_video", imageURL)
	}
	// Cap at 5 items per official limits.
	if len(items) > 5 {
		items = items[:5]
	}
	if len(items) > 0 {
		payload["media"] = items
	}

	copyMetadataKeys(req, payload, "seed", "prompt_extend", "negative_prompt")
	return payload
}

// Berry0.7_videoedit: official curl uses media[{type:video,url}] + prompt + resolution
// (not a top-level "video" field). Optional reference images also go in media[].
func buildBerryVideoEditPayload(req *relaycommon.TaskSubmitReq, imageURL string) map[string]any {
	payload := map[string]any{
		"resolution": resolveResolutionUpper(*req, "720P"),
	}
	if req.Prompt != "" {
		payload["prompt"] = req.Prompt
	}

	if media := metaAny(req, "media"); media != nil {
		payload["media"] = media
		copyMetadataKeys(req, payload, "negative_prompt", "seed", "prompt_extend", "watermark")
		return payload
	}

	items := make([]map[string]any, 0, 5)
	video := metaString(req, "video")
	if video == "" && looksLikeVideoURL(imageURL) {
		video = imageURL
	}
	if video != "" {
		items = append(items, map[string]any{"type": "video", "url": video})
	}
	for _, u := range metaStringSlice(req, "reference_images") {
		u = strings.TrimSpace(u)
		if u != "" {
			items = append(items, map[string]any{"type": "reference_image", "url": u})
		}
	}
	// Cap: 1 video + up to 4 reference images.
	if len(items) > 5 {
		items = items[:5]
	}
	if len(items) > 0 {
		payload["media"] = items
	}

	copyMetadataKeys(req, payload, "negative_prompt", "seed", "prompt_extend", "watermark")
	return payload
}

// Berry1.0 family: keyframe via media[] (first_frame/last_frame) or reference mode.
// Upstream rejects top-level payload.first_frame — must be media[{type,url}].
func buildBerry10Payload(modelName string, req *relaycommon.TaskSubmitReq, imageURL string, images []string) map[string]any {
	payload := map[string]any{
		"duration": resolveSeconds(*req),
		// Official partner videoPricing.sr differs by SKU (HD≥1080p, FHD≥2k).
		"resolution": clampBerry10ResolutionUpper(modelName, resolveResolutionUpper(*req, "1080P")),
	}
	if req.Prompt != "" {
		payload["prompt"] = req.Prompt
	}

	hasRefMode := metaAny(req, "reference_images") != nil ||
		metaAny(req, "reference_videos") != nil ||
		metaAny(req, "reference_audios") != nil ||
		metaString(req, "file") != "" ||
		metaString(req, "link") != "" ||
		metaString(req, "video") != ""

	if hasRefMode {
		if refs := metaStringSlice(req, "reference_images"); len(refs) > 0 {
			payload["reference_images"] = refs
		} else if imgs := collectNonVideoURLs(imageURL, images); len(imgs) > 0 {
			payload["reference_images"] = imgs
		}
		if vids := metaStringSlice(req, "reference_videos"); len(vids) > 0 {
			payload["reference_videos"] = vids
		} else if v := metaString(req, "video"); v != "" {
			payload["reference_videos"] = []string{v}
		}
		if auds := metaStringSlice(req, "reference_audios"); len(auds) > 0 {
			payload["reference_audios"] = auds
		}
		copyMetadataKeys(req, payload, "file", "link")
	} else if media := metaAny(req, "media"); media != nil {
		payload["media"] = media
	} else {
		items := make([]map[string]any, 0, 2)
		first := firstNonEmpty(metaString(req, "first_frame"), imageURL)
		if first == "" && len(images) > 0 {
			first = images[0]
		}
		if first != "" {
			// Upstream: at most one first_frame entry in media[].
			items = append(items, map[string]any{"type": "first_frame", "url": first})
		}
		last := firstNonEmpty(metaString(req, "last_frame"), metaString(req, "last_image"))
		if last == "" && len(images) > 1 {
			last = images[1]
		}
		if last != "" {
			items = append(items, map[string]any{"type": "last_frame", "url": last})
		}
		if len(items) > 0 {
			payload["media"] = items
		}
	}

	copyMetadataKeys(req, payload, "ratio", "audio", "seed", "prompt_extend", "negative_prompt")
	return payload
}

func buildBlueberryPayload(req *relaycommon.TaskSubmitReq, imageURL string) map[string]any {
	res := resolveResolution(*req)
	// Docs use uppercase P for Blueberry (e.g. 1080P).
	resUpper := strings.ToUpper(res)
	payload := map[string]any{
		"prompt":     req.Prompt,
		"resolution": resUpper,
	}
	if imageURL != "" {
		payload["media"] = []map[string]any{
			{"type": "first_frame", "url": imageURL},
		}
	}
	copyMetadataKeys(req, payload, "seed")
	if req.Metadata != nil {
		if v, ok := req.Metadata["media"]; ok {
			payload["media"] = v
		}
	}
	return payload
}

// Flashvsr official curl is video + target_resolution only (no prompt).
func buildFlashvsrPayload(req *relaycommon.TaskSubmitReq, imageURL string) map[string]any {
	video := metaString(req, "video")
	if video == "" {
		video = imageURL // allow passing video URL via image/input_reference field
	}
	target := metaString(req, "target_resolution")
	if target == "" {
		target = resolveResolution(*req)
	}
	return map[string]any{
		"video":             video,
		"target_resolution": target,
	}
}

func buildWAnimatePayload(req *relaycommon.TaskSubmitReq, imageURL string) map[string]any {
	mode := metaString(req, "mode")
	if mode == "" {
		mode = "animate"
	}
	payload := map[string]any{
		"mode":       mode,
		"resolution": resolveResolution(*req),
	}
	if imageURL != "" {
		payload["image"] = imageURL
	}
	if v := metaString(req, "video"); v != "" {
		payload["video"] = v
	}
	if req.Prompt != "" {
		payload["prompt"] = req.Prompt
	}
	copyMetadataKeys(req, payload, "seed")
	return payload
}

// Faces_swap / Head_swap official curl uses image + face_image (or head_image), not prompt/images[].
func buildFaceSwapPayload(modelName string, req *relaycommon.TaskSubmitReq, imageURL string, images []string) map[string]any {
	payload := map[string]any{}
	target := imageURL
	ref := ""
	if len(images) >= 1 && images[0] != "" {
		target = images[0]
	}
	if len(images) >= 2 && images[1] != "" {
		ref = images[1]
	}
	if req != nil && req.Metadata != nil {
		if v, ok := req.Metadata["image"].(string); ok && v != "" {
			target = v
		}
		if v, ok := req.Metadata["face_image"].(string); ok && v != "" {
			ref = v
		}
		if v, ok := req.Metadata["head_image"].(string); ok && v != "" {
			ref = v
		}
	}
	if target != "" {
		payload["image"] = target
	}
	if ref != "" {
		if strings.Contains(strings.ToLower(modelName), "head_swap") {
			payload["head_image"] = ref
		} else {
			payload["face_image"] = ref
		}
	}
	copyMetadataKeys(req, payload, "seed")
	return payload
}

// Quenepa image edit: prompt + source image(s).
func buildImageEditPayload(req *relaycommon.TaskSubmitReq, imageURL string, images []string) map[string]any {
	payload := map[string]any{}
	if req.Prompt != "" {
		payload["prompt"] = req.Prompt
	}
	urls := images
	if len(urls) == 0 && imageURL != "" {
		urls = []string{imageURL}
	}
	if len(urls) == 1 {
		payload["image"] = urls[0]
	} else if len(urls) > 1 {
		payload["images"] = urls
		payload["image"] = urls[0]
	}
	w, h := parseSizeWH(req.Size)
	if w > 0 && h > 0 {
		payload["width"] = w
		payload["height"] = h
	}
	copyMetadataKeys(req, payload, "seed", "width", "height", "strength", "mask")
	return payload
}

func buildPromptGenPayload(req *relaycommon.TaskSubmitReq, imageURL string) map[string]any {
	text := req.Prompt
	if text == "" {
		text = metaString(req, "text")
	}
	payload := map[string]any{
		"text": text,
	}
	if imageURL != "" {
		payload["image"] = imageURL
	}
	return payload
}

func buildImageGenPayload(req *relaycommon.TaskSubmitReq, imageURL string, images []string) map[string]any {
	payload := map[string]any{
		"prompt": req.Prompt,
	}
	w, h := parseSizeWH(req.Size)
	if w > 0 && h > 0 {
		payload["width"] = w
		payload["height"] = h
	} else {
		payload["width"] = 1024
		payload["height"] = 1024
	}
	if imageURL != "" {
		payload["image"] = imageURL
	}
	if len(images) > 1 {
		payload["images"] = images
	}
	copyMetadataKeys(req, payload, "seed", "width", "height")
	if req.Prompt != "" {
		payload["prompt"] = req.Prompt
	}
	return payload
}

func copyMetadataKeys(req *relaycommon.TaskSubmitReq, payload map[string]any, keys ...string) {
	if req.Metadata == nil {
		return
	}
	for _, key := range keys {
		if v, ok := req.Metadata[key]; ok {
			payload[key] = v
		}
	}
}

func metaString(req *relaycommon.TaskSubmitReq, key string) string {
	if req.Metadata == nil {
		return ""
	}
	if v, ok := req.Metadata[key].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

func metaAny(req *relaycommon.TaskSubmitReq, key string) any {
	if req == nil || req.Metadata == nil {
		return nil
	}
	v, ok := req.Metadata[key]
	if !ok || v == nil {
		return nil
	}
	return v
}

func metaStringSlice(req *relaycommon.TaskSubmitReq, key string) []string {
	v := metaAny(req, key)
	if v == nil {
		return nil
	}
	switch t := v.(type) {
	case []string:
		return trimNonEmpty(t)
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			if s, ok := item.(string); ok {
				s = strings.TrimSpace(s)
				if s != "" {
					out = append(out, s)
				}
			}
		}
		return out
	case string:
		s := strings.TrimSpace(t)
		if s == "" {
			return nil
		}
		return []string{s}
	default:
		return nil
	}
}

func trimNonEmpty(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func collectNonVideoURLs(primary string, images []string) []string {
	out := make([]string, 0, len(images)+1)
	seen := map[string]bool{}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] || looksLikeVideoURL(s) {
			return
		}
		seen[s] = true
		out = append(out, s)
	}
	add(primary)
	for _, img := range images {
		add(img)
	}
	return out
}

func looksLikeVideoURL(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	for _, ext := range []string{".mp4", ".mov", ".webm", ".avi", ".mkv"} {
		if strings.Contains(lower, ext) {
			return true
		}
	}
	return false
}

func parseSizeWH(size string) (int, int) {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(size)), "x")
	if len(parts) != 2 {
		return 0, 0
	}
	w, err1 := strconv.Atoi(parts[0])
	h, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || w <= 0 || h <= 0 {
		return 0, 0
	}
	return w, h
}

func collectImageURLs(req *relaycommon.TaskSubmitReq, primary string) []string {
	out := make([]string, 0, len(req.Images)+1)
	seen := map[string]bool{}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			return
		}
		seen[s] = true
		out = append(out, s)
	}
	add(primary)
	for _, img := range req.Images {
		add(img)
	}
	if req.Image != "" {
		add(req.Image)
	}
	return out
}

func resolveResolutionUpper(req relaycommon.TaskSubmitReq, fallback string) string {
	r := resolveResolution(req)
	if r == "" {
		return fallback
	}
	return strings.ToUpper(r)
}

// clampBerry10ResolutionUpper maps a requested resolution onto the SKU's
// billable set from MioRouter partner videoPricing.sr (uppercase for payload).
//
//	Berry1.0_FHD / _FHD_Turbo → 2K | 4K
//	Berry1.0_HD  / _HD_Turbo  → 1080P | 2K | 4K
//	Berry1.0_SD  / _SD_Turbo  → 720P | 1080P | 2K | 4K
//	Berry1.0 / _Turbo         → 480P | 720P | 1080P
func clampBerry10ResolutionUpper(modelName, resUpper string) string {
	res := strings.ToUpper(strings.TrimSpace(resUpper))
	if res == "" {
		res = "1080P"
	}
	lower := strings.ToLower(modelName)
	switch {
	case strings.Contains(lower, "berry1.0_fhd"), strings.Contains(lower, "berry1.0-fhd"):
		switch res {
		case "2K", "4K":
			return res
		default:
			return "2K"
		}
	case strings.Contains(lower, "berry1.0_hd"), strings.Contains(lower, "berry1.0-hd"):
		switch res {
		case "1080P", "2K", "4K":
			return res
		default:
			return "1080P"
		}
	case strings.Contains(lower, "berry1.0_sd"), strings.Contains(lower, "berry1.0-sd"):
		switch res {
		case "720P", "1080P", "2K", "4K":
			return res
		default:
			return "720P"
		}
	default:
		// Base Berry1.0 / Berry1.0_Turbo: 480P | 720P | 1080P
		switch res {
		case "480P", "720P", "1080P":
			return res
		case "2K", "4K":
			return "1080P"
		default:
			return "1080P"
		}
	}
}

// clampBerry10ResolutionNormalized is the lowercase billing form of clampBerry10ResolutionUpper.
func clampBerry10ResolutionNormalized(modelName, resolution string) string {
	upper := clampBerry10ResolutionUpper(modelName, strings.ToUpper(strings.TrimSpace(resolution)))
	return strings.ToLower(upper)
}
