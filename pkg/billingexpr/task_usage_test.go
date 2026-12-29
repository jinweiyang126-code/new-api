package billingexpr_test

import (
	"math"
	"testing"

	"github.com/QuantumNous/new-api/pkg/billingexpr"
)

const berryExpr = `seconds * (resolution == "720p" || resolution == "1080p" ? 0.03 : 0.015)`

func TestTaskExpr_Berry480p(t *testing.T) {
	cost, _, err := billingexpr.RunExprWithUsage(
		berryExpr,
		billingexpr.TokenParams{},
		billingexpr.RequestInput{},
		billingexpr.TaskUsage{Seconds: 5, Resolution: "480p"},
	)
	if err != nil {
		t.Fatal(err)
	}
	want := 5 * 0.015
	if math.Abs(cost-want) > 1e-9 {
		t.Fatalf("cost=%v want=%v", cost, want)
	}
}

func TestTaskExpr_Berry720p(t *testing.T) {
	cost, _, err := billingexpr.RunExprWithUsage(
		berryExpr,
		billingexpr.TokenParams{},
		billingexpr.RequestInput{},
		billingexpr.TaskUsage{Seconds: 8, Resolution: "720p"},
	)
	if err != nil {
		t.Fatal(err)
	}
	want := 8 * 0.03
	if math.Abs(cost-want) > 1e-9 {
		t.Fatalf("cost=%v want=%v", cost, want)
	}
}

func TestTaskExpr_ImageCount(t *testing.T) {
	expr := `image_count * 0.02`
	cost, _, err := billingexpr.RunExprWithUsage(
		expr,
		billingexpr.TokenParams{},
		billingexpr.RequestInput{},
		billingexpr.TaskUsage{ImageCount: 3},
	)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(cost-0.06) > 1e-9 {
		t.Fatalf("cost=%v want=0.06", cost)
	}
}

func TestTaskExpr_InputImageCount(t *testing.T) {
	expr := `tier("q3", image_count * 0.0225 + input_image_count * 0.00225)`
	cost, _, err := billingexpr.RunExprWithUsage(
		expr,
		billingexpr.TokenParams{},
		billingexpr.RequestInput{},
		billingexpr.TaskUsage{ImageCount: 1, InputImageCount: 2},
	)
	if err != nil {
		t.Fatal(err)
	}
	want := 0.0225 + 2*0.00225
	if math.Abs(cost-want) > 1e-9 {
		t.Fatalf("cost=%v want=%v", cost, want)
	}
}

func TestUsesTaskUsageVars(t *testing.T) {
	if !billingexpr.UsesTaskUsageVars(berryExpr) {
		t.Fatal("expected berry expr to use task vars")
	}
	if billingexpr.UsesTaskUsageVars(`tier("base", p * 2 + c * 4)`) {
		t.Fatal("chat expr should not be task usage")
	}
	audioExpr := `seconds * (resolution == "720p" ? (audio == 1 ? 0.0375 : 0.01875) : 0.01875)`
	if !billingexpr.UsesTaskUsageVars(audioExpr) {
		t.Fatal("expected audio expr to use task vars")
	}
	if !billingexpr.UsesTaskUsageVars(`image_count * 0.02 + input_image_count * 0.00225`) {
		t.Fatal("expected input_image_count expr to use task vars")
	}
	if !billingexpr.UsesTaskUsageVars(`(input_seconds + output_seconds) * 0.075`) {
		t.Fatal("expected input/output seconds expr to use task vars")
	}
	hdrExpr := `seconds * (hdr == 1 ? 0.2 : 0.1)`
	if !billingexpr.UsesTaskUsageVars(hdrExpr) {
		t.Fatal("expected hdr expr to use task vars")
	}
	cost, _, err := billingexpr.RunExprWithUsage(
		hdrExpr,
		billingexpr.TokenParams{},
		billingexpr.RequestInput{},
		billingexpr.TaskUsage{Seconds: 5, HDR: 1},
	)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(cost-1.0) > 1e-9 {
		t.Fatalf("cost=%v want=1", cost)
	}
}

func TestTaskExpr_InputOutputSeconds(t *testing.T) {
	expr := `tier("videoedit", (input_seconds + output_seconds) * (resolution == "1080p" ? 0.1125 : 0.075))`
	cost, _, err := billingexpr.RunExprWithUsage(
		expr,
		billingexpr.TokenParams{},
		billingexpr.RequestInput{},
		billingexpr.TaskUsage{InputSeconds: 5, OutputSeconds: 5, Resolution: "720p"},
	)
	if err != nil {
		t.Fatal(err)
	}
	want := 10 * 0.075
	if math.Abs(cost-want) > 1e-9 {
		t.Fatalf("cost=%v want=%v", cost, want)
	}
}

func TestTaskExpr_AudioAnd2k(t *testing.T) {
	expr := `tier("Berry0.6", seconds * (resolution == "1080p" ? (audio == 1 ? 0.05625 : 0.028125) : (resolution == "720p" ? (audio == 1 ? 0.0375 : 0.01875) : 0.01875)))`
	cost, _, err := billingexpr.RunExprWithUsage(
		expr,
		billingexpr.TokenParams{},
		billingexpr.RequestInput{},
		billingexpr.TaskUsage{Seconds: 5, Resolution: "720p", Audio: 1},
	)
	if err != nil {
		t.Fatal(err)
	}
	want := 5 * 0.0375
	if math.Abs(cost-want) > 1e-9 {
		t.Fatalf("audio cost=%v want=%v", cost, want)
	}

	expr2k := `tier("FHD", seconds * (resolution == "4k" ? 0.18 : (resolution == "2k" ? 0.168 : 0.168)))`
	cost2k, _, err := billingexpr.RunExprWithUsage(
		expr2k,
		billingexpr.TokenParams{},
		billingexpr.RequestInput{},
		billingexpr.TaskUsage{Seconds: 5, Resolution: "2k"},
	)
	if err != nil {
		t.Fatal(err)
	}
	want2k := 5 * 0.168
	if math.Abs(cost2k-want2k) > 1e-9 {
		t.Fatalf("2k cost=%v want=%v", cost2k, want2k)
	}
}

func TestTaskExpr_DeepSeekCacheRead(t *testing.T) {
	expr := `tier("peak", p * 0.225 + c * 0.9 + cr * 0.0045)`
	cost, _, err := billingexpr.RunExprWithUsage(
		expr,
		billingexpr.TokenParams{P: 1000, C: 100, CR: 500},
		billingexpr.RequestInput{},
		billingexpr.TaskUsage{},
	)
	if err != nil {
		t.Fatal(err)
	}
	want := 1000*0.225 + 100*0.9 + 500*0.0045
	if math.Abs(cost-want) > 1e-9 {
		t.Fatalf("cost=%v want=%v", cost, want)
	}
}

func TestComputeTieredQuota_TaskModeUsesFrozenInputImages(t *testing.T) {
	expr := `tier("q3", image_count * 0.0225 + input_image_count * 0.00225)`
	snap := &billingexpr.BillingSnapshot{
		BillingMode:               "tiered_expr",
		ExprString:                expr,
		ExprHash:                  billingexpr.ExprHashString(expr),
		GroupRatio:                1,
		QuotaPerUnit:              500000,
		TaskMode:                  true,
		TaskSeconds:               1,
		TaskResolution:            "1k",
		TaskImageCount:            1,
		TaskInputImageCount:       2,
		EstimatedQuotaBeforeGroup: (0.0225 + 0.0045) * 500000,
	}
	result, err := billingexpr.ComputeTieredQuotaWithUsage(
		snap,
		billingexpr.TokenParams{},
		billingexpr.RequestInput{},
		billingexpr.TaskUsage{},
	)
	if err != nil {
		t.Fatal(err)
	}
	wantUSD := 0.0225 + 2*0.00225
	wantQuota := wantUSD * 500000
	if math.Abs(result.ActualQuotaBeforeGroup-wantQuota) > 1e-6 {
		t.Fatalf("quota=%v want=%v", result.ActualQuotaBeforeGroup, wantQuota)
	}
}
