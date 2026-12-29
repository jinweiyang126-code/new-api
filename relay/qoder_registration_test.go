package relay

import (
	"strconv"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/stretchr/testify/require"
)

func TestQoderAdaptorRegistration(t *testing.T) {
	apiType, ok := common.ChannelType2APIType(constant.ChannelTypeQoder)
	require.False(t, ok)
	require.Equal(t, constant.APITypeOpenAI, apiType)

	taskAdaptor := GetTaskAdaptor(constant.TaskPlatform(strconv.Itoa(constant.ChannelTypeQoder)))
	require.NotNil(t, taskAdaptor)
	require.Equal(t, "qoder", taskAdaptor.GetChannelName())
	require.Equal(t, []string{"video_happywan", "video_happywan_prime"}, taskAdaptor.GetModelList())

	require.Equal(t, "https://api.qoder.com/api/v1/torch", constant.ChannelBaseURLs[constant.ChannelTypeQoder])
	require.Equal(t, "Qoder", constant.GetChannelTypeName(constant.ChannelTypeQoder))

	endpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeQoder, "video_happywan")
	require.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAIVideo}, endpoints)
}
