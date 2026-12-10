package happywan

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
				ModelPrice: 0.05, // $0.05 / sec at 480P base
				GroupRatio: 1,
				OtherRatios: map[string]float64{
					"size": 2,
				},
			},
		},
		Data: []byte(`{
			"output":{"task_id":"t1","task_status":"SUCCEEDED","video_url":"https://example.com/v.mp4"},
			"usage":{"duration":5,"input_video_duration":0,"output_video_duration":5,"SR":720}
		}`),
	}
	quota := a.AdjustBillingOnComplete(task, nil)
	// 0.05 * 5s * 2 * 1 * 500000 = 250000
	require.Equal(t, 250000, quota)
}

func TestAdjustBillingOnCompleteTaskExprInputOutput(t *testing.T) {
	old := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = old })

	a := &TaskAdaptor{}
	task := &model.Task{
		PrivateData: model.TaskPrivateData{
			BillingContext: &model.TaskBillingContext{
				TaskExprMode: true,
				ExprString:   "input_seconds * 0.168 + output_seconds * 0.28",
				GroupRatio:   1,
			},
		},
	}
	result := &relaycommon.TaskInfo{
		HasUpstreamUsage: true,
		InputSeconds:     4,
		OutputSeconds:    6,
		Resolution:       "1080P",
	}
	quota := a.AdjustBillingOnComplete(task, result)
	// (4*0.168 + 6*0.28) * 500000 = (0.672 + 1.68) * 500000 = 1176000
	require.Equal(t, 1176000, quota)
}

func TestConvertEditDefaultsDurationAndRatio(t *testing.T) {
	a := &TaskAdaptor{}
	info := &relaycommon.RelayInfo{}
	req := relaycommon.TaskSubmitReq{
		Model:  "happywan",
		Prompt: "局部改风格",
		Metadata: map[string]interface{}{
			"reference_task_type": "edit",
			"media": []interface{}{
				map[string]interface{}{"type": "reference_video", "url": "https://cdn.example.com/a.mp4"},
			},
		},
	}
	hwReq, err := a.convertToHappyWanRequest(info, req)
	require.NoError(t, err)
	require.Equal(t, "edit", hwReq.Parameters.ReferenceTaskType)
	require.Equal(t, "adaptive", hwReq.Parameters.Ratio)
	require.NotNil(t, hwReq.Parameters.Duration)
	require.Equal(t, -1, *hwReq.Parameters.Duration)
}
