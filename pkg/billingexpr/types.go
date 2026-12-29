package billingexpr

import (
	"crypto/sha256"
	"fmt"

	"github.com/QuantumNous/new-api/common"
)

type RequestInput struct {
	Headers map[string]string
	Body    []byte
}

// TaskUsage holds async-task dimensions for simple-env expressions
// (seconds / input_seconds / output_seconds / resolution / image_count /
// input_image_count / audio / hdr). Chat expressions ignore these.
type TaskUsage struct {
	Seconds         float64
	Duration        float64 // alias of Seconds when Duration is 0
	InputSeconds    float64 // input media duration (e.g. videoedit)
	OutputSeconds   float64 // output media duration (e.g. videoedit)
	Resolution      string  // e.g. "480p", "720p", "1k", "2k", "4k"
	ImageCount      float64 // output image count (n); default 1
	InputImageCount float64 // reference / input image count; default 0
	Audio           float64 // 1 when request enables audio; 0 otherwise
	HDR             float64 // 1 when request enables HDR; 0 otherwise
}

// TokenParams holds all token dimensions passed into an Expr evaluation.
// Fields beyond P and C are optional — when absent they default to 0,
// which means cache-unaware expressions keep working unchanged.
type TokenParams struct {
	P    float64 // prompt tokens (text) — auto-excludes sub-categories priced separately
	C    float64 // completion tokens (text) — auto-excludes sub-categories priced separately
	Len  float64 // total input context length for tier conditions (non-Claude: raw prompt_tokens; Claude: text + cache read + cache creation)
	CR   float64 // cache read (hit) tokens
	CC   float64 // cache creation tokens (5-min TTL for Claude, generic for others)
	CC1h float64 // cache creation tokens — 1-hour TTL (Claude only)
	Img  float64 // image input tokens
	ImgO float64 // image output tokens
	AI   float64 // audio input tokens
	AO   float64 // audio output tokens
}

// TraceResult holds side-channel info captured by the tier() function
// during Expr execution. This replaces the old Breakdown mechanism —
// the Expr itself is the single source of truth for billing logic.
type TraceResult struct {
	MatchedTier string  `json:"matched_tier"`
	Cost        float64 `json:"cost"`
}

// BillingSnapshot captures billing state at pre-consume time. Expression and
// request fields stay frozen; group-dependent fields are refreshed before an
// auto-group retry and settlement. It is fully serializable and contains no
// compiled program pointers.
type BillingSnapshot struct {
	BillingMode               string  `json:"billing_mode"`
	ModelName                 string  `json:"model_name"`
	ExprString                string  `json:"expr_string"`
	ExprHash                  string  `json:"expr_hash"`
	GroupRatio                float64 `json:"group_ratio"`
	EstimatedPromptTokens     int     `json:"estimated_prompt_tokens"`
	EstimatedCompletionTokens int     `json:"estimated_completion_tokens"`
	EstimatedQuotaBeforeGroup float64 `json:"estimated_quota_before_group"`
	EstimatedQuotaAfterGroup  int     `json:"estimated_quota_after_group"`
	EstimatedTier             string  `json:"estimated_tier"`
	QuotaPerUnit              float64 `json:"quota_per_unit"`
	ExprVersion               int     `json:"expr_version"`
	// TaskMode: expression returns USD (task / video), not $/1M token prices.
	TaskMode bool `json:"task_mode,omitempty"`
	// Frozen task usage for settlement / audit.
	TaskSeconds         float64 `json:"task_seconds,omitempty"`
	TaskInputSeconds    float64 `json:"task_input_seconds,omitempty"`
	TaskOutputSeconds   float64 `json:"task_output_seconds,omitempty"`
	TaskResolution      string  `json:"task_resolution,omitempty"`
	TaskImageCount      float64 `json:"task_image_count,omitempty"`
	TaskInputImageCount float64 `json:"task_input_image_count,omitempty"`
	TaskAudio           float64 `json:"task_audio,omitempty"`
	TaskHDR             float64 `json:"task_hdr,omitempty"`
}

// TieredResult holds everything needed after running tiered settlement.
type TieredResult struct {
	ActualQuotaBeforeGroup float64 `json:"actual_quota_before_group"`
	ActualQuotaAfterGroup  int     `json:"actual_quota_after_group"`
	MatchedTier            string  `json:"matched_tier"`
	CrossedTier            bool    `json:"crossed_tier"`
	// Clamp records an int32 saturation event during quota conversion so the
	// caller can surface it on the consume log for admin auditing. Nil when no
	// clamping occurred. Not serialized: the marker is attached separately via
	// the shared quota-saturation audit path.
	Clamp *common.QuotaClamp `json:"-"`
}

// ExprHashString returns the SHA-256 hex digest of an expression string.
func ExprHashString(expr string) string {
	h := sha256.Sum256([]byte(expr))
	return fmt.Sprintf("%x", h)
}
