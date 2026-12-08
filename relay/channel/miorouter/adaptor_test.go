package miorouter

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/stretchr/testify/require"
)

func TestGetRequestURL_ChatCompletions(t *testing.T) {
	a := &Adaptor{}
	info := &relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{
			ChannelBaseUrl:    "https://api.miorouter.com",
			UpstreamModelName: "mtree/deepseek_v4.1_flash",
		},
		RelayMode: relayconstant.RelayModeChatCompletions,
	}
	url, err := a.GetRequestURL(info)
	require.NoError(t, err)
	require.Equal(t, "https://api.miorouter.com/vendors/mtree/deepseek_v4.1_flash/v1/chat/completions", url)
}

func TestGetRequestURL_Responses(t *testing.T) {
	a := &Adaptor{}
	info := &relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{
			ChannelBaseUrl:    "https://api.miorouter.com",
			UpstreamModelName: "mtree/Papaya1.0",
		},
		RelayMode: relayconstant.RelayModeResponses,
	}
	url, err := a.GetRequestURL(info)
	require.NoError(t, err)
	require.Equal(t, "https://api.miorouter.com/vendors/mtree/Papaya1.0/v1/responses", url)
}

func TestGetRequestURL_MessagesFromPath(t *testing.T) {
	a := &Adaptor{}
	info := &relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{
			ChannelBaseUrl:    "https://api.miorouter.com",
			UpstreamModelName: "mtree/Quenepa_plus_character",
		},
		RequestURLPath: "/v1/messages",
	}
	url, err := a.GetRequestURL(info)
	require.NoError(t, err)
	require.Equal(t, "https://api.miorouter.com/vendors/mtree/Quenepa_plus_character/v1/messages", url)
}

func TestSetupRequestHeader_PassesMioRouterHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	a := &Adaptor{}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-miorouter-aca-version", "v2")
	req.Header.Set("X-Other", "nope")
	c, _ := gin.CreateTestContext(nil)
	c.Request = req

	out := http.Header{}
	info := &relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{ApiKey: "k"},
	}
	err := a.SetupRequestHeader(c, &out, info)
	require.NoError(t, err)
	require.Equal(t, "Bearer k", out.Get("Authorization"))
	require.Equal(t, "v2", out.Get("x-miorouter-aca-version"))
	require.Empty(t, out.Get("X-Other"))
}
