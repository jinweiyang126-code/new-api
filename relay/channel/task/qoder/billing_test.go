package qoder

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/stretchr/testify/require"
)

func TestAdjustBillingOnCompleteModelPrice(t *testing.T) {
	old := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = old })

	a := &TaskAdaptor{}
	task := &model.Task{
		PrivateData: model.TaskPrivateData{
			BillingContext: &model.TaskBillingContext{
				ModelPrice: 0.05,
				GroupRatio: 1,
				OtherRatios: map[string]float64{
					"seconds": 5,
					"size":    2,
				},
			},
		},
		Data: []byte(`{
			"id":"video_01","status":"completed","seconds":"5","resolution":"720p",
			"video_url":"https://example.com/v.mp4"
		}`),
	}
	quota := a.AdjustBillingOnComplete(task, nil)
	// 0.05 * 5s * 2 * 1 * 500000 = 250000
	require.Equal(t, 250000, quota)
}

func TestAdjustBillingOnCompleteTaskExprHDR(t *testing.T) {
	old := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = old })

	a := &TaskAdaptor{}
	task := &model.Task{
		PrivateData: model.TaskPrivateData{
			BillingContext: &model.TaskBillingContext{
				TaskExprMode:   true,
				ExprString:     `seconds * (resolution == "4k" ? 0.4 : 0.1) * (hdr == 1 ? 1.5 : 1)`,
				GroupRatio:     1,
				TaskSeconds:    5,
				TaskResolution: "4k",
				TaskHDR:        1,
			},
		},
		Data: []byte(`{"id":"video_01","status":"completed","seconds":"5","resolution":"4K","dynamic_range":"hdr"}`),
	}
	quota := a.AdjustBillingOnComplete(task, &relaycommon.TaskInfo{
		HasUpstreamUsage: true,
		OutputSeconds:    5,
		Resolution:       "4K",
	})
	// 5 * 0.4 * 1.5 * 500000 = 1500000
	require.Equal(t, 1500000, quota)
}
