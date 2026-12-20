package service

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	hosttypes "github.com/QuantumNous/new-api/types"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestResolveCacheHitRatioUsesExplicitWhenConfirmed(t *testing.T) {
	info := &relaycommon.RelayInfo{
		ChannelMeta:               &relaycommon.ChannelMeta{ChannelType: constant.ChannelTypeMioRouter},
		ExplicitCacheRequested:    true,
		ExplicitCacheRequestKnown: true,
		PriceData: hosttypes.PriceData{
			ExplicitCacheEnabled: true,
			ExplicitCacheRatio:   0.085,
			CacheRatio:           0.125,
		},
	}
	usage := &dto.Usage{
		PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 100},
	}
	ratio, mode := resolveCacheHitRatio(info, usage, 0.125)
	require.Equal(t, 0.085, ratio)
	require.Equal(t, cacheModeExplicit, mode)
}

func TestResolveCacheHitRatioFallsBackToHigherPriceWhenUncertain(t *testing.T) {
	info := &relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{ChannelType: constant.ChannelTypeMioRouter},
		PriceData: hosttypes.PriceData{
			ExplicitCacheEnabled: true,
			ExplicitCacheRatio:   0.085,
			CacheRatio:           0.125,
		},
	}
	usage := &dto.Usage{
		PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 100},
	}
	ratio, mode := resolveCacheHitRatio(info, usage, 0.125)
	require.Equal(t, 0.125, ratio)
	require.Equal(t, cacheModeFallback, mode)
}

func TestCalculateTextQuotaSummaryBillsAlibabaCacheWrites(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)

	usage := &dto.Usage{
		PromptTokens:     1000,
		CompletionTokens: 0,
		PromptTokensDetails: dto.InputTokenDetails{
			CacheCreationInputTokens: 200,
			CacheType:                "ephemeral",
		},
	}
	info := &relaycommon.RelayInfo{
		ChannelMeta:               &relaycommon.ChannelMeta{ChannelType: constant.ChannelTypeMioRouter},
		OriginModelName:           "mtree/Quenepa3.8_max",
		ExplicitCacheRequested:    true,
		ExplicitCacheRequestKnown: true,
		StartTime:                 time.Now(),
		PriceData: hosttypes.PriceData{
			ModelRatio:           1,
			CompletionRatio:      1,
			CacheRatio:           0.125,
			ExplicitCacheEnabled: true,
			ExplicitCacheRatio:   0.085,
			CacheCreationRatio:   1.25,
			GroupRatioInfo:       hosttypes.GroupRatioInfo{GroupRatio: 1},
		},
	}

	summary := calculateTextQuotaSummary(ctx, info, usage)
	require.Equal(t, 200, summary.CacheCreationTokens)
	require.Equal(t, cacheModeExplicit, summary.CacheMode)
}

func TestResolveCacheHitRatioKeepsClaudeChannelOnImplicitRatio(t *testing.T) {
	info := &relaycommon.RelayInfo{
		ChannelMeta:               &relaycommon.ChannelMeta{ChannelType: constant.ChannelTypeAnthropic},
		ExplicitCacheRequested:    true,
		ExplicitCacheRequestKnown: true,
		PriceData: hosttypes.PriceData{
			ExplicitCacheEnabled: true,
			ExplicitCacheRatio:   0.085,
			CacheRatio:           0.125,
		},
	}
	usage := &dto.Usage{
		PromptTokensDetails: dto.InputTokenDetails{
			CachedTokens:         100,
			CachedCreationTokens: 20,
		},
	}
	ratio, mode := resolveCacheHitRatio(info, usage, 0.125)
	require.Equal(t, 0.125, ratio)
	require.Equal(t, "", mode)
}
