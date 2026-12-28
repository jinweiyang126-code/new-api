package model_setting

import (
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/config"
)

type MioRouterModelKind string

const (
	MioRouterModelKindUnclassified MioRouterModelKind = ""
	MioRouterModelKindChat         MioRouterModelKind = "chat"
	MioRouterModelKindImage        MioRouterModelKind = "image"
	MioRouterModelKindVideo        MioRouterModelKind = "video"
)

// MioRouterSettings classifies MioRouter catalog models by case-insensitive
// substring match. Lists are checked in order: unclassified, chat, image, video.
type MioRouterSettings struct {
	UnclassifiedModelKeywords []string `json:"unclassified_model_keywords"`
	ChatModelKeywords         []string `json:"chat_model_keywords"`
	ImageModelKeywords        []string `json:"image_model_keywords"`
	VideoModelKeywords        []string `json:"video_model_keywords"`
}

var defaultMioRouterSettings = MioRouterSettings{
	UnclassifiedModelKeywords: []string{
		"pro_prompt",
	},
	ChatModelKeywords: []string{
		"papaya",
		"quenepa3.8",
		"quenepa_plus",
		"deepseek",
	},
	ImageModelKeywords: []string{
		"_image",
		"-image",
		"zimage",
		"faces_swap",
		"head_swap",
	},
	VideoModelKeywords: []string{
		"berry",
		"flashvsr",
		"w_animate",
	},
}

var mioRouterSettings = defaultMioRouterSettings

func init() {
	config.GlobalConfig.Register("miorouter", &mioRouterSettings)
}

func GetMioRouterSettings() *MioRouterSettings {
	return &mioRouterSettings
}

func GetMioRouterModelKind(modelName string) MioRouterModelKind {
	lower := strings.ToLower(modelName)
	switch {
	case containsAnyKeyword(lower, mioRouterSettings.UnclassifiedModelKeywords):
		return MioRouterModelKindUnclassified
	case containsAnyKeyword(lower, mioRouterSettings.ChatModelKeywords):
		return MioRouterModelKindChat
	case containsAnyKeyword(lower, mioRouterSettings.ImageModelKeywords):
		return MioRouterModelKindImage
	case containsAnyKeyword(lower, mioRouterSettings.VideoModelKeywords):
		return MioRouterModelKindVideo
	default:
		return MioRouterModelKindUnclassified
	}
}

func IsMioRouterModelKeywordsOptionKey(key string) bool {
	switch key {
	case "miorouter.unclassified_model_keywords",
		"miorouter.chat_model_keywords",
		"miorouter.image_model_keywords",
		"miorouter.video_model_keywords":
		return true
	default:
		return false
	}
}

func ValidateMioRouterModelKeywords(value string) error {
	var keywords []string
	if err := common.UnmarshalJsonStr(value, &keywords); err != nil {
		return fmt.Errorf("MioRouter model keywords must be a JSON array of strings: %w", err)
	}
	return nil
}

func containsAnyKeyword(lowerModelName string, keywords []string) bool {
	for _, keyword := range keywords {
		keyword = strings.ToLower(strings.TrimSpace(keyword))
		if keyword != "" && strings.Contains(lowerModelName, keyword) {
			return true
		}
	}
	return false
}
