package relay

import (
	"strconv"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/stretchr/testify/require"
)

func TestHappyWanAdaptorRegistration(t *testing.T) {
	apiType, ok := common.ChannelType2APIType(constant.ChannelTypeHappyWan)
	require.False(t, ok) // video-only task channel; no chat APIType mapping
	require.Equal(t, constant.APITypeOpenAI, apiType)

	taskAdaptor := GetTaskAdaptor(constant.TaskPlatform(strconv.Itoa(constant.ChannelTypeHappyWan)))
	require.NotNil(t, taskAdaptor)
	require.Equal(t, "happywan", taskAdaptor.GetChannelName())

	require.Equal(t, "", constant.ChannelBaseURLs[constant.ChannelTypeHappyWan])
	require.Equal(t, "HappyWan", constant.GetChannelTypeName(constant.ChannelTypeHappyWan))

	endpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeHappyWan, "happywan")
	require.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAIVideo}, endpoints)
}
