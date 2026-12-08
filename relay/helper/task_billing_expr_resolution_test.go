package helper

import (
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

func TestNormalizeTaskResolution_Image1k2k(t *testing.T) {
	cases := []struct {
		size string
		want string
	}{
		{"1k", "1k"},
		{"1K", "1k"},
		{"1024*1024", "1k"},
		{"1024x1024", "1k"},
		{"2k", "2k"},
		{"2K", "2k"},
	}
	for _, tc := range cases {
		got := normalizeTaskResolution(relaycommon.TaskSubmitReq{Size: tc.size})
		if got != tc.want {
			t.Fatalf("size=%q got=%q want=%q", tc.size, got, tc.want)
		}
	}
}
