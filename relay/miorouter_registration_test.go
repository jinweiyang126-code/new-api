package relay

import (
	"strconv"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/stretchr/testify/require"
)

func TestMioRouterAdaptorRegistration(t *testing.T) {
	apiType, ok := common.ChannelType2APIType(constant.ChannelTypeMioRouter)
	require.True(t, ok)
	require.Equal(t, constant.APITypeMioRouter, apiType)

	adaptor := GetAdaptor(apiType)
	require.NotNil(t, adaptor)
	require.Equal(t, "miorouter", adaptor.GetChannelName())

	taskAdaptor := GetTaskAdaptor(constant.TaskPlatform(strconv.Itoa(constant.ChannelTypeMioRouter)))
	require.NotNil(t, taskAdaptor)
	require.Equal(t, "miorouter", taskAdaptor.GetChannelName())

	require.Equal(t, "https://api.miorouter.com", constant.ChannelBaseURLs[constant.ChannelTypeMioRouter])
	require.Equal(t, "MioRouter", constant.GetChannelTypeName(constant.ChannelTypeMioRouter))
}
