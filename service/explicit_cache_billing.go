package service

import (
	"strings"

	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
)

const (
	cacheModeImplicit = "implicit"
	cacheModeExplicit = "explicit"
	cacheModeFallback = "fallback"
)

func resolveCacheHitRatio(relayInfo *relaycommon.RelayInfo, usage *dto.Usage, implicitRatio float64) (float64, string) {
	if relayInfo == nil || !relayInfo.PriceData.ExplicitCacheEnabled {
		return implicitRatio, ""
	}
	if relayInfo.ChannelMeta != nil &&
		relayInfo.ChannelType != constant.ChannelTypeAli &&
		relayInfo.ChannelType != constant.ChannelTypeMioRouter {
		return implicitRatio, ""
	}
	explicitRatio := relayInfo.PriceData.ExplicitCacheRatio
	switch detectAlibabaCacheMode(relayInfo, usage) {
	case cacheModeExplicit:
		return explicitRatio, cacheModeExplicit
	case cacheModeImplicit:
		return implicitRatio, cacheModeImplicit
	default:
		if explicitRatio > implicitRatio {
			return explicitRatio, cacheModeFallback
		}
		return implicitRatio, cacheModeFallback
	}
}

func detectAlibabaCacheMode(relayInfo *relaycommon.RelayInfo, usage *dto.Usage) string {
	if usageHasExplicitCacheMarkers(usage) {
		return cacheModeExplicit
	}
	if relayInfo != nil && relayInfo.ExplicitCacheRequested {
		return cacheModeExplicit
	}
	if relayInfo != nil && relayInfo.ExplicitCacheRequestKnown && !relayInfo.ExplicitCacheRequested {
		return cacheModeImplicit
	}
	if usage == nil {
		return cacheModeFallback
	}
	if usage.PromptTokensDetails.CachedTokens == 0 && usage.PromptTokensDetails.CacheCreationTokensTotal() == 0 {
		return cacheModeImplicit
	}
	return cacheModeFallback
}

func usageHasExplicitCacheMarkers(usage *dto.Usage) bool {
	if usage == nil {
		return false
	}
	details := usage.PromptTokensDetails
	if strings.EqualFold(strings.TrimSpace(details.CacheType), "ephemeral") {
		return true
	}
	if details.CacheCreationInputTokens > 0 || details.CacheWriteTokens > 0 || details.CachedCreationTokens > 0 {
		return true
	}
	if usage.InputTokensDetails != nil {
		in := usage.InputTokensDetails
		if strings.EqualFold(strings.TrimSpace(in.CacheType), "ephemeral") {
			return true
		}
		if in.CacheCreationInputTokens > 0 || in.CacheWriteTokens > 0 || in.CachedCreationTokens > 0 {
			return true
		}
	}
	return false
}
