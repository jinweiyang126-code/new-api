package helper

import (
	"encoding/json"
	"fmt"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
)

func ChannelUsesAlibabaExplicitCache(channelType int) bool {
	return channelType == constant.ChannelTypeAli || channelType == constant.ChannelTypeMioRouter
}

func JSONHasExplicitCacheMarkers(body []byte) bool {
	if len(body) == 0 {
		return false
	}
	var payload any
	if err := common.Unmarshal(body, &payload); err != nil {
		return false
	}
	return valueHasExplicitCacheMarkers(payload)
}

func StripExplicitCacheMarkersJSON(body []byte) ([]byte, error) {
	if len(body) == 0 {
		return body, nil
	}
	var payload any
	if err := common.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	stripExplicitCacheMarkers(payload)
	return common.Marshal(payload)
}

func ApplyExplicitCacheRequestPolicy(info *relaycommon.RelayInfo, body []byte) ([]byte, error) {
	if info == nil {
		return body, nil
	}
	requested := JSONHasExplicitCacheMarkers(body)
	info.ExplicitCacheRequestKnown = true

	channelType := 0
	if info.ChannelMeta != nil {
		channelType = info.ChannelType
	}
	if ChannelUsesAlibabaExplicitCache(channelType) && !ratio_setting.ExplicitCacheOperational(info.OriginModelName) {
		stripped, err := StripExplicitCacheMarkersJSON(body)
		if err != nil {
			return nil, fmt.Errorf("strip explicit cache markers: %w", err)
		}
		info.ExplicitCacheRequested = false
		return stripped, nil
	}

	info.ExplicitCacheRequested = requested
	return body, nil
}

func ApplyExplicitCachePolicyToBodyStorage(c *gin.Context, info *relaycommon.RelayInfo) error {
	storage, err := common.GetBodyStorage(c)
	if err != nil {
		return err
	}
	raw, err := storage.Bytes()
	if err != nil {
		return err
	}
	patched, err := ApplyExplicitCacheRequestPolicy(info, raw)
	if err != nil {
		return err
	}
	if string(patched) == string(raw) {
		return nil
	}
	next, err := common.CreateBodyStorage(patched)
	if err != nil {
		return err
	}
	c.Set(common.KeyBodyStorage, next)
	return nil
}

func valueHasExplicitCacheMarkers(value any) bool {
	switch typed := value.(type) {
	case map[string]any:
		if cacheControlPresent(typed["cache_control"]) {
			return true
		}
		if enabled, ok := typed["enable_cache_control"].(bool); ok && enabled {
			return true
		}
		if _, ok := typed["prompt_cache_options"]; ok && typed["prompt_cache_options"] != nil {
			return true
		}
		for _, child := range typed {
			if valueHasExplicitCacheMarkers(child) {
				return true
			}
		}
	case []any:
		for _, child := range typed {
			if valueHasExplicitCacheMarkers(child) {
				return true
			}
		}
	}
	return false
}

func stripExplicitCacheMarkers(value any) {
	switch typed := value.(type) {
	case map[string]any:
		delete(typed, "cache_control")
		delete(typed, "enable_cache_control")
		delete(typed, "prompt_cache_options")
		for _, child := range typed {
			stripExplicitCacheMarkers(child)
		}
	case []any:
		for _, child := range typed {
			stripExplicitCacheMarkers(child)
		}
	}
}

func cacheControlPresent(value any) bool {
	if value == nil {
		return false
	}
	switch typed := value.(type) {
	case string:
		return typed != ""
	case json.RawMessage:
		return len(typed) > 0 && string(typed) != "null"
	default:
		return true
	}
}
