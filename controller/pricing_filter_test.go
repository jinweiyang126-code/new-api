package controller

import (
	"testing"

	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/stretchr/testify/require"
)

func TestFilterPricingByBillingConfigAcceptUnsetKeepsAll(t *testing.T) {
	pricing := []model.Pricing{
		{ModelName: "zz-unpriced-a"},
		{ModelName: "zz-unpriced-b"},
	}
	got := filterPricingByBillingConfig(pricing, true)
	require.Equal(t, pricing, got)
}

func TestFilterPricingByBillingConfigDropsUnpriced(t *testing.T) {
	originalSelfUse := operation_setting.SelfUseModeEnabled
	operation_setting.SelfUseModeEnabled = false
	originalRatio := ratio_setting.ModelRatio2JSONString()
	t.Cleanup(func() {
		operation_setting.SelfUseModeEnabled = originalSelfUse
		_ = ratio_setting.UpdateModelRatioByJSONString(originalRatio)
	})

	pricedName := "zz-priced-filter-model"
	unpricedName := "zz-unpriced-filter-model"
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(
		`{"`+pricedName+`":1}`,
	))

	pricing := []model.Pricing{
		{ModelName: pricedName},
		{ModelName: unpricedName},
	}
	got := filterPricingByBillingConfig(pricing, false)
	require.Len(t, got, 1)
	require.Equal(t, pricedName, got[0].ModelName)
}
