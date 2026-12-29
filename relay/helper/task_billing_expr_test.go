package helper

import (
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/stretchr/testify/require"
)

func TestResolveTaskUsageFromRequest(t *testing.T) {
	usage := ResolveTaskUsageFromRequest(relaycommon.TaskSubmitReq{
		Seconds: "5",
		Size:    "1280x720",
		Metadata: map[string]interface{}{
			"n": 2,
		},
	}, nil)
	require.Equal(t, 5.0, usage.Seconds)
	require.Equal(t, "720p", usage.Resolution)
	require.Equal(t, 2.0, usage.ImageCount)

	usage = ResolveTaskUsageFromRequest(relaycommon.TaskSubmitReq{}, map[string]float64{
		"seconds":     8,
		"image_count": 3,
	})
	require.Equal(t, 8.0, usage.Seconds)
	require.Equal(t, 3.0, usage.ImageCount)
	require.Equal(t, "480p", usage.Resolution)

	usage = ResolveTaskUsageFromRequest(relaycommon.TaskSubmitReq{}, map[string]float64{
		"seconds":      5,
		"resolution_p": 1080,
	})
	require.Equal(t, 5.0, usage.Seconds)
	require.Equal(t, "1080p", usage.Resolution)

	usage = ResolveTaskUsageFromRequest(relaycommon.TaskSubmitReq{
		Seconds: "5",
		Size:    "3840x2160",
		Metadata: map[string]interface{}{
			"dynamic_range": "hdr",
		},
	}, nil)
	require.Equal(t, 5.0, usage.Seconds)
	require.Equal(t, "4k", usage.Resolution)
	require.Equal(t, 1.0, usage.HDR)
}

func TestNormalizeResolutionLabel(t *testing.T) {
	require.Equal(t, "480p", normalizeResolutionLabel("480p"))
	require.Equal(t, "720p", normalizeResolutionLabel("720x1280"))
	require.Equal(t, "1080p", normalizeResolutionLabel("1920x1080"))
}
