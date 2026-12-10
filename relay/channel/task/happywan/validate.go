package happywan

import (
	"fmt"
	"strings"
)

const (
	taskTypeAuto      = "auto"
	taskTypeReference = "reference"
	taskTypeEdit      = "edit"
	taskTypeExtend    = "extend"

	mediaFirstFrame      = "first_frame"
	mediaLastFrame       = "last_frame"
	mediaReferenceImage  = "reference_image"
	mediaReferenceVideo  = "reference_video"
	mediaReferenceAudio  = "reference_audio"
)

type mediaCounts struct {
	firstFrame int
	lastFrame  int
	refImage   int
	refVideo   int
	refAudio   int
	unknown    []string
}

func countMedia(media []MediaItem) mediaCounts {
	var c mediaCounts
	for _, item := range media {
		switch strings.TrimSpace(item.Type) {
		case mediaFirstFrame:
			c.firstFrame++
		case mediaLastFrame:
			c.lastFrame++
		case mediaReferenceImage:
			c.refImage++
		case mediaReferenceVideo:
			c.refVideo++
		case mediaReferenceAudio:
			c.refAudio++
		default:
			if t := strings.TrimSpace(item.Type); t != "" {
				c.unknown = append(c.unknown, t)
			}
		}
		if strings.TrimSpace(item.URL) == "" {
			c.unknown = append(c.unknown, "empty_url")
		}
	}
	return c
}

func (c mediaCounts) hasFrame() bool {
	return c.firstFrame > 0 || c.lastFrame > 0
}

func (c mediaCounts) hasReference() bool {
	return c.refImage > 0 || c.refVideo > 0 || c.refAudio > 0
}

// validateHappyWanRequest enforces HappyWan media/task_type hard constraints
// from the Model Studio integration guide (MVP + edit/extend/reference).
func validateHappyWanRequest(req *VideoRequest) error {
	if req == nil || req.Parameters == nil {
		return fmt.Errorf("invalid happywan request")
	}
	taskType := strings.ToLower(strings.TrimSpace(req.Parameters.ReferenceTaskType))
	if taskType == "" {
		taskType = taskTypeAuto
		req.Parameters.ReferenceTaskType = taskTypeAuto
	}
	switch taskType {
	case taskTypeAuto, taskTypeReference, taskTypeEdit, taskTypeExtend:
	default:
		return fmt.Errorf("reference_task_type must be auto|reference|edit|extend")
	}

	counts := countMedia(req.Input.Media)
	for _, u := range counts.unknown {
		if u == "empty_url" {
			return fmt.Errorf("media.url is required for every media item")
		}
		return fmt.Errorf("unsupported media.type: %s", u)
	}
	if counts.firstFrame > 1 || counts.lastFrame > 1 {
		return fmt.Errorf("first_frame and last_frame allow at most one each")
	}
	if counts.refImage > 50 {
		return fmt.Errorf("reference_image allows at most 50 items")
	}
	if counts.refVideo > 10 {
		return fmt.Errorf("reference_video allows at most 10 items")
	}
	if counts.refAudio > 10 {
		return fmt.Errorf("reference_audio allows at most 10 items")
	}
	if counts.hasFrame() && counts.hasReference() {
		return fmt.Errorf("first_frame/last_frame cannot mix with reference_image/video/audio")
	}

	prompt := strings.TrimSpace(req.Input.Prompt)
	if len([]rune(prompt)) > 25000 {
		return fmt.Errorf("prompt exceeds 25000 characters")
	}

	duration := 0
	if req.Parameters.Duration != nil {
		duration = *req.Parameters.Duration
	}
	ratio := strings.TrimSpace(req.Parameters.Ratio)

	switch taskType {
	case taskTypeAuto:
		if !counts.hasFrame() && !counts.hasReference() {
			if prompt == "" {
				return fmt.Errorf("text-to-video requires prompt")
			}
		}
		if counts.hasReference() {
			return fmt.Errorf("auto task_type cannot use reference_* media; use reference/edit/extend")
		}
		if duration == -1 {
			// allowed for smart duration
		} else if duration < 2 || duration > 45 {
			return fmt.Errorf("duration must be between 2 and 45, or -1")
		}
	case taskTypeReference:
		if !counts.hasReference() {
			return fmt.Errorf("reference task_type requires reference_image/video/audio")
		}
		if counts.hasFrame() {
			return fmt.Errorf("reference task_type cannot use first_frame/last_frame")
		}
		if prompt == "" && !counts.hasReference() {
			return fmt.Errorf("prompt or reference media is required")
		}
		if duration != -1 && (duration < 2 || duration > 45) {
			return fmt.Errorf("duration must be between 2 and 45, or -1")
		}
	case taskTypeEdit:
		if counts.refVideo < 1 {
			return fmt.Errorf("edit task_type requires at least one reference_video")
		}
		if counts.hasFrame() {
			return fmt.Errorf("edit task_type cannot use first_frame/last_frame")
		}
		if duration != -1 {
			return fmt.Errorf("edit task_type requires duration=-1")
		}
		if !strings.EqualFold(ratio, "adaptive") {
			return fmt.Errorf("edit task_type requires ratio=adaptive")
		}
	case taskTypeExtend:
		if counts.refVideo < 1 {
			return fmt.Errorf("extend task_type requires at least one reference_video")
		}
		if counts.refImage > 0 || counts.refAudio > 0 || counts.hasFrame() {
			return fmt.Errorf("extend task_type only allows reference_video media")
		}
		if !strings.EqualFold(ratio, "adaptive") {
			return fmt.Errorf("extend task_type requires ratio=adaptive")
		}
		if duration != -1 && (duration < 2 || duration > 45) {
			return fmt.Errorf("duration must be between 2 and 45, or -1")
		}
	}

	if prompt == "" && len(req.Input.Media) == 0 {
		return fmt.Errorf("prompt or media is required")
	}
	return nil
}
