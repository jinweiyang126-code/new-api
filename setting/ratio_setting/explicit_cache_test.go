package ratio_setting

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExplicitCacheOperationalRequiresCompletePrices(t *testing.T) {
	origModels := ExplicitCacheModels2JSONString()
	origRatios := ExplicitCacheRatio2JSONString()
	origCache := CacheRatio2JSONString()
	origCreate := CreateCacheRatio2JSONString()
	t.Cleanup(func() {
		_ = UpdateExplicitCacheModelsByJSONString(origModels)
		_ = UpdateExplicitCacheRatioByJSONString(origRatios)
		_ = UpdateCacheRatioByJSONString(origCache)
		_ = UpdateCreateCacheRatioByJSONString(origCreate)
	})

	require.NoError(t, UpdateCacheRatioByJSONString(`{"mtree/Quenepa3.8_max":0.125}`))
	require.NoError(t, UpdateCreateCacheRatioByJSONString(`{"mtree/Quenepa3.8_max":1.25}`))
	require.NoError(t, UpdateExplicitCacheRatioByJSONString(`{"mtree/Quenepa3.8_max":0.085}`))
	require.NoError(t, UpdateExplicitCacheModelsByJSONString(`["mtree/Quenepa3.8_max"]`))

	require.True(t, ExplicitCacheOperational("mtree/Quenepa3.8_max"))
	require.False(t, ExplicitCacheOperational("mtree/other"))

	require.NoError(t, UpdateExplicitCacheRatioByJSONString(`{}`))
	require.False(t, ExplicitCacheOperational("mtree/Quenepa3.8_max"))
}

func TestUpdateExplicitCacheModelsRejectsObject(t *testing.T) {
	err := UpdateExplicitCacheModelsByJSONString(`{"mtree/Quenepa3.8_max":true}`)
	require.Error(t, err)
}
