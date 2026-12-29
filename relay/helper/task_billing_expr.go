package helper

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	hosttypes "github.com/QuantumNous/new-api/types"

	"github.com/gin-gonic/gin"
)

// ModelUsesTaskTieredExpr reports whether the model is configured with a
// tiered expression that uses task usage variables (seconds/resolution/…).
func ModelUsesTaskTieredExpr(modelName string) bool {
	if billing_setting.GetBillingMode(modelName) != billing_setting.BillingModeTieredExpr {
		return false
	}
	expr, ok := billing_setting.GetBillingExpr(modelName)
	if !ok || strings.TrimSpace(expr) == "" {
		return false
	}
	return billingexpr.UsesTaskUsageVars(expr)
}

// ResolveTaskUsageFromRequest builds TaskUsage from the stored task submit request
// and optional EstimateBilling ratios (seconds / input_seconds / output_seconds / image_count).
func ResolveTaskUsageFromRequest(req relaycommon.TaskSubmitReq, estimatedRatios map[string]float64) billingexpr.TaskUsage {
	usage := billingexpr.TaskUsage{
		Resolution:      normalizeTaskResolution(req),
		ImageCount:      1,
		InputImageCount: resolveInputImageCount(req),
		Audio:           resolveTaskAudio(req),
		HDR:             resolveTaskHDR(req),
	}

	seconds, _ := strconv.Atoi(strings.TrimSpace(req.Seconds))
	if seconds <= 0 {
		seconds = req.Duration
	}
	if seconds <= 0 && req.Metadata != nil {
		switch v := req.Metadata["duration"].(type) {
		case float64:
			seconds = int(v)
		case int:
			seconds = v
		case string:
			seconds, _ = strconv.Atoi(strings.TrimSpace(v))
		}
	}
	inputSeconds := resolveMetaSeconds(req, "input_seconds", "input_duration", "input_video_duration", "video_duration")
	outputSeconds := resolveMetaSeconds(req, "output_seconds", "output_duration", "output_video_duration")
	if estimatedRatios != nil {
		if s, ok := estimatedRatios["seconds"]; ok && s > 0 {
			seconds = int(s)
		}
		if s, ok := estimatedRatios["input_seconds"]; ok && s >= 0 {
			inputSeconds = s
		}
		if s, ok := estimatedRatios["output_seconds"]; ok && s >= 0 {
			outputSeconds = s
		}
		if n, ok := estimatedRatios["image_count"]; ok && n > 0 {
			usage.ImageCount = n
		} else if n, ok := estimatedRatios["n"]; ok && n > 0 {
			usage.ImageCount = n
		}
		if n, ok := estimatedRatios["input_image_count"]; ok && n >= 0 {
			usage.InputImageCount = n
		}
		if h, ok := estimatedRatios["hdr"]; ok && h > 0 {
			usage.HDR = 1
		}
		if p, ok := estimatedRatios["resolution_p"]; ok && p > 0 {
			usage.Resolution = fmt.Sprintf("%dp", int(p))
		}
	}
	if seconds <= 0 {
		if outputSeconds > 0 {
			seconds = int(outputSeconds)
		} else if inputSeconds > 0 {
			seconds = int(inputSeconds)
		} else {
			seconds = 5
		}
	}
	usage.Seconds = float64(seconds)
	usage.Duration = float64(seconds)
	// VIDEO_INPUT_OUTPUT models set both via EstimateBilling. Legacy single-seconds
	// models leave InputSeconds=0 and treat Seconds as OutputSeconds.
	if inputSeconds > 0 || outputSeconds > 0 {
		usage.InputSeconds = inputSeconds
		if outputSeconds > 0 {
			usage.OutputSeconds = outputSeconds
		} else {
			usage.OutputSeconds = float64(seconds)
		}
	} else {
		usage.OutputSeconds = float64(seconds)
	}

	if usage.ImageCount <= 1 && req.Metadata != nil {
		for _, key := range []string{"image_count", "n", "count"} {
			switch v := req.Metadata[key].(type) {
			case float64:
				if v > 1 {
					usage.ImageCount = v
				}
			case int:
				if v > 1 {
					usage.ImageCount = float64(v)
				}
			}
		}
	}
	return usage
}

func resolveMetaSeconds(req relaycommon.TaskSubmitReq, keys ...string) float64 {
	if req.Metadata == nil {
		return 0
	}
	for _, key := range keys {
		switch v := req.Metadata[key].(type) {
		case float64:
			if v > 0 {
				return v
			}
		case int:
			if v > 0 {
				return float64(v)
			}
		case string:
			if n, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil && n > 0 {
				return n
			}
		}
	}
	return 0
}

func resolveInputImageCount(req relaycommon.TaskSubmitReq) float64 {
	n := len(req.Images)
	if n == 0 && strings.TrimSpace(req.Image) != "" {
		n = 1
	}
	if n == 0 && strings.TrimSpace(req.InputReference) != "" {
		// Multipart / URL first-frame style input — count as one reference image.
		n = 1
	}
	if n < 0 {
		return 0
	}
	return float64(n)
}

func resolveTaskAudio(req relaycommon.TaskSubmitReq) float64 {
	if req.Metadata == nil {
		return 0
	}
	for _, key := range []string{"audio", "with_audio", "enable_audio"} {
		switch v := req.Metadata[key].(type) {
		case bool:
			if v {
				return 1
			}
		case float64:
			if v != 0 {
				return 1
			}
		case int:
			if v != 0 {
				return 1
			}
		case string:
			s := strings.ToLower(strings.TrimSpace(v))
			if s == "1" || s == "true" || s == "yes" || s == "on" {
				return 1
			}
		}
	}
	return 0
}

func resolveTaskHDR(req relaycommon.TaskSubmitReq) float64 {
	if req.Metadata == nil {
		return 0
	}
	if v, ok := req.Metadata["hdr"]; ok {
		switch typed := v.(type) {
		case bool:
			if typed {
				return 1
			}
		case float64:
			if typed != 0 {
				return 1
			}
		case int:
			if typed != 0 {
				return 1
			}
		case string:
			s := strings.ToLower(strings.TrimSpace(typed))
			if s == "1" || s == "true" || s == "yes" || s == "on" || s == "hdr" {
				return 1
			}
		}
	}
	for _, key := range []string{"dynamic_range", "dynamicRange"} {
		if v, ok := req.Metadata[key].(string); ok && strings.EqualFold(strings.TrimSpace(v), "hdr") {
			return 1
		}
	}
	return 0
}

func normalizeTaskResolution(req relaycommon.TaskSubmitReq) string {
	if req.Metadata != nil {
		if v, ok := req.Metadata["resolution"].(string); ok {
			if r := normalizeResolutionLabel(v); r != "" {
				return r
			}
		}
		if params, ok := req.Metadata["parameters"].(map[string]interface{}); ok {
			if v, ok := params["resolution"].(string); ok {
				if r := normalizeResolutionLabel(v); r != "" {
					return r
				}
			}
		}
	}
	if r := normalizeResolutionLabel(req.Size); r != "" {
		return r
	}
	return "480p"
}

func normalizeResolutionLabel(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "*", "x")
	switch s {
	case "480p", "480":
		return "480p"
	case "720p", "720":
		return "720p"
	case "1080p", "1080":
		return "1080p"
	case "1k", "1024":
		return "1k"
	case "2k", "2048", "1440p", "1440":
		return "2k"
	case "4k", "2160p", "2160", "3840":
		return "4k"
	}
	if strings.Contains(s, "3840") || strings.Contains(s, "2160") {
		return "4k"
	}
	if strings.Contains(s, "2048") || strings.Contains(s, "1440") {
		return "2k"
	}
	// Quenepa / experience pixel sizes → image 1k/2k tiers when square-ish.
	if strings.Contains(s, "1024") || strings.Contains(s, "1280x1280") {
		return "1k"
	}
	if strings.Contains(s, "1920") || strings.Contains(s, "1080x1920") || strings.Contains(s, "1080x1080") {
		return "1080p"
	}
	if strings.Contains(s, "1280") || strings.Contains(s, "720x1280") || strings.Contains(s, "720x720") {
		return "720p"
	}
	if strings.Contains(s, "854") || strings.Contains(s, "640") || (strings.Contains(s, "480") && !strings.Contains(s, "1480")) {
		return "480p"
	}
	return ""
}

// ModelPriceHelperPerCallTiered evaluates a task-side USD expression and returns
// PriceData with UsePrice=true so settlement treats it as per-call.
func ModelPriceHelperPerCallTiered(c *gin.Context, info *relaycommon.RelayInfo, usage billingexpr.TaskUsage) (hosttypes.PriceData, error) {
	groupRatioInfo := HandleGroupRatio(c, info)

	exprStr, ok := billing_setting.GetBillingExpr(info.OriginModelName)
	if !ok || strings.TrimSpace(exprStr) == "" {
		return hosttypes.PriceData{}, fmt.Errorf("model %s is configured as tiered_expr but has no billing expression", info.OriginModelName)
	}

	rawUSD, trace, err := billingexpr.RunExprWithUsage(exprStr, billingexpr.TokenParams{}, billingexpr.RequestInput{}, usage)
	if err != nil {
		return hosttypes.PriceData{}, fmt.Errorf("model %s task expr run failed: %w", info.OriginModelName, err)
	}
	if rawUSD < 0 {
		return hosttypes.PriceData{}, fmt.Errorf("model %s task expr returned negative cost %f", info.OriginModelName, rawUSD)
	}

	quotaBeforeGroup := rawUSD * common.QuotaPerUnit
	quota, err := billingexpr.QuotaRoundStrict(quotaBeforeGroup * groupRatioInfo.GroupRatio)
	if err != nil {
		return hosttypes.PriceData{}, err
	}

	freeModel := false
	if !operation_setting.GetQuotaSetting().EnableFreeModelPreConsume {
		if groupRatioInfo.GroupRatio == 0 || rawUSD == 0 {
			quota = 0
			freeModel = true
		}
	}

	snapshot := &billingexpr.BillingSnapshot{
		BillingMode:               billing_setting.BillingModeTieredExpr,
		ModelName:                 info.OriginModelName,
		ExprString:                exprStr,
		ExprHash:                  billingexpr.ExprHashString(exprStr),
		GroupRatio:                groupRatioInfo.GroupRatio,
		EstimatedQuotaBeforeGroup: quotaBeforeGroup,
		EstimatedQuotaAfterGroup:  quota,
		EstimatedTier:             trace.MatchedTier,
		QuotaPerUnit:              common.QuotaPerUnit,
		ExprVersion:               billingexpr.ExprVersion(exprStr),
		TaskMode:                  true,
		TaskSeconds:               usage.Seconds,
		TaskInputSeconds:          usage.InputSeconds,
		TaskOutputSeconds:         usage.OutputSeconds,
		TaskResolution:            usage.Resolution,
		TaskImageCount:            usage.ImageCount,
		TaskInputImageCount:       usage.InputImageCount,
		TaskAudio:                 usage.Audio,
		TaskHDR:                   usage.HDR,
	}
	info.TieredBillingSnapshot = snapshot

	priceData := hosttypes.PriceData{
		FreeModel:      freeModel,
		ModelPrice:     rawUSD,
		UsePrice:       true,
		Quota:          quota,
		GroupRatioInfo: groupRatioInfo,
	}

	logger.LogDebug(c, "model_price_helper_per_call_tiered: model=%s usd=%.6f seconds=%.0f input_seconds=%.0f output_seconds=%.0f resolution=%s image_count=%.0f input_image_count=%.0f quota=%d tier=%s",
		info.OriginModelName, rawUSD, usage.Seconds, usage.InputSeconds, usage.OutputSeconds, usage.Resolution, usage.ImageCount, usage.InputImageCount, quota, trace.MatchedTier)

	info.PriceData = priceData
	return priceData, nil
}
