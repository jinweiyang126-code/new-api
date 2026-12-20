package helper

import (
	"testing"

	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/stretchr/testify/require"
)

func TestStripExplicitCacheMarkersJSON(t *testing.T) {
	in := []byte(`{"model":"qwen","enable_cache_control":true,"messages":[{"role":"user","content":[{"type":"text","text":"hi","cache_control":{"type":"ephemeral"}}]}]}`)
	require.True(t, JSONHasExplicitCacheMarkers(in))

	out, err := StripExplicitCacheMarkersJSON(in)
	require.NoError(t, err)
	require.False(t, JSONHasExplicitCacheMarkers(out))
	require.Contains(t, string(out), `"text":"hi"`)
}

func TestApplyExplicitCacheRequestPolicyStripsOffListMioRouter(t *testing.T) {
	orig := ratio_setting.ExplicitCacheModels2JSONString()
	t.Cleanup(func() {
		_ = ratio_setting.UpdateExplicitCacheModelsByJSONString(orig)
	})
	require.NoError(t, ratio_setting.UpdateExplicitCacheModelsByJSONString(`[]`))

	info := &relaycommon.RelayInfo{
		OriginModelName: "mtree/Quenepa3.8_max",
		ChannelMeta:     &relaycommon.ChannelMeta{ChannelType: constant.ChannelTypeMioRouter},
	}
	in := []byte(`{"messages":[{"content":[{"type":"text","text":"hi","cache_control":{"type":"ephemeral"}}]}]}`)
	out, err := ApplyExplicitCacheRequestPolicy(info, in)
	require.NoError(t, err)
	require.True(t, info.ExplicitCacheRequestKnown)
	require.False(t, info.ExplicitCacheRequested)
	require.False(t, JSONHasExplicitCacheMarkers(out))
}

func TestApplyExplicitCacheRequestPolicyKeepsClaudeChannel(t *testing.T) {
	info := &relaycommon.RelayInfo{
		OriginModelName: "claude-sonnet-4",
		ChannelMeta:     &relaycommon.ChannelMeta{ChannelType: constant.ChannelTypeAnthropic},
	}
	in := []byte(`{"messages":[{"content":[{"type":"text","text":"hi","cache_control":{"type":"ephemeral"}}]}]}`)
	out, err := ApplyExplicitCacheRequestPolicy(info, in)
	require.NoError(t, err)
	require.True(t, info.ExplicitCacheRequested)
	require.True(t, JSONHasExplicitCacheMarkers(out))
}
