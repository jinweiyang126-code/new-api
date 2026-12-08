package miorouter

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/relay/channel"
	"github.com/QuantumNous/new-api/relay/channel/openai"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
)

// Adaptor is OpenAI-compatible chat for MioRouter vendor paths:
//
//	POST /vendors/{catalog_id}/v1/chat/completions
//	POST /vendors/{catalog_id}/v1/responses
//	POST /vendors/{catalog_id}/v1/messages
//
// Async generation uses relay/channel/task/miorouter instead.
type Adaptor struct {
	openai.Adaptor
}

func (a *Adaptor) Init(info *relaycommon.RelayInfo) {
	a.Adaptor.Init(info)
}

func (a *Adaptor) GetRequestURL(info *relaycommon.RelayInfo) (string, error) {
	base := strings.TrimRight(info.ChannelBaseUrl, "/")
	if base == "" {
		base = defaultBaseURL
	}
	modelName := strings.Trim(strings.TrimSpace(info.UpstreamModelName), "/")
	if modelName == "" {
		return "", fmt.Errorf("miorouter upstream model is empty")
	}

	suffix := vendorAPISuffix(info)
	if suffix == "" {
		return "", fmt.Errorf("miorouter unsupported relay mode: %d path=%s", info.RelayMode, info.RequestURLPath)
	}
	return fmt.Sprintf("%s/vendors/%s%s", base, modelName, suffix), nil
}

func vendorAPISuffix(info *relaycommon.RelayInfo) string {
	switch info.RelayMode {
	case relayconstant.RelayModeChatCompletions:
		return "/v1/chat/completions"
	case relayconstant.RelayModeCompletions:
		return "/v1/completions"
	case relayconstant.RelayModeEmbeddings:
		return "/v1/embeddings"
	case relayconstant.RelayModeResponses:
		return "/v1/responses"
	case relayconstant.RelayModeResponsesCompact:
		return "/v1/responses/compact"
	default:
		path := info.RequestURLPath
		if i := strings.Index(path, "?"); i >= 0 {
			path = path[:i]
		}
		path = strings.TrimSpace(path)
		if strings.HasPrefix(path, "/v1/") || path == "/v1" {
			return path
		}
		// Claude messages often arrives as /v1/messages via RequestURLPath.
		if strings.Contains(path, "/messages") {
			return "/v1/messages"
		}
		return ""
	}
}

func (a *Adaptor) SetupRequestHeader(c *gin.Context, req *http.Header, info *relaycommon.RelayInfo) error {
	channel.SetupApiRequestHeader(info, c, req)
	req.Set("Authorization", "Bearer "+info.ApiKey)
	// Pass through MioRouter vendor headers (e.g. x-miorouter-aca-version).
	if c != nil && c.Request != nil {
		for name, values := range c.Request.Header {
			lower := strings.ToLower(name)
			if !strings.HasPrefix(lower, "x-miorouter-") {
				continue
			}
			for _, v := range values {
				if strings.TrimSpace(v) == "" {
					continue
				}
				req.Add(name, v)
			}
		}
	}
	return nil
}

func (a *Adaptor) ConvertOpenAIRequest(c *gin.Context, info *relaycommon.RelayInfo, request *dto.GeneralOpenAIRequest) (any, error) {
	if request == nil {
		return nil, fmt.Errorf("request is nil")
	}
	if info != nil && info.IsStream {
		request.StreamOptions = &dto.StreamOptions{IncludeUsage: true}
	}
	if info != nil && info.UpstreamModelName != "" {
		request.Model = info.UpstreamModelName
	}
	// Keep thinking / reasoning fields as-is (EnableThinking, ReasoningEffort, THINKING, …).
	return request, nil
}

func (a *Adaptor) ConvertClaudeRequest(c *gin.Context, info *relaycommon.RelayInfo, request *dto.ClaudeRequest) (any, error) {
	return a.Adaptor.ConvertClaudeRequest(c, info, request)
}

func (a *Adaptor) ConvertGeminiRequest(c *gin.Context, info *relaycommon.RelayInfo, request *dto.GeminiChatRequest) (any, error) {
	return nil, fmt.Errorf("miorouter does not support gemini format via this adaptor")
}

func (a *Adaptor) ConvertRerankRequest(c *gin.Context, relayMode int, request dto.RerankRequest) (any, error) {
	return nil, fmt.Errorf("not implemented")
}

func (a *Adaptor) ConvertEmbeddingRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.EmbeddingRequest) (any, error) {
	if info != nil && info.UpstreamModelName != "" {
		request.Model = info.UpstreamModelName
	}
	return request, nil
}

func (a *Adaptor) ConvertAudioRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.AudioRequest) (io.Reader, error) {
	return nil, fmt.Errorf("not implemented")
}

func (a *Adaptor) ConvertOpenAIResponsesRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.OpenAIResponsesRequest) (any, error) {
	if info != nil && info.UpstreamModelName != "" {
		request.Model = info.UpstreamModelName
	}
	return request, nil
}

func (a *Adaptor) ConvertImageRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.ImageRequest) (any, error) {
	return nil, fmt.Errorf("miorouter image generation is async; use /v1/videos or task submit with generation adaptor")
}

func (a *Adaptor) DoRequest(c *gin.Context, info *relaycommon.RelayInfo, requestBody io.Reader) (any, error) {
	resp, err := channel.DoApiRequest(a, c, info, requestBody)
	if err != nil {
		return resp, err
	}
	if resp != nil {
		// Mio History uses body.request_id; header X-Oneapi-Request-Id is rare.
		service.CaptureUpstreamRequestIDFromResponse(c, resp, info != nil && info.IsStream)
	}
	return resp, nil
}

func (a *Adaptor) DoResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (usage any, err *types.NewAPIError) {
	return a.Adaptor.DoResponse(c, resp, info)
}

func (a *Adaptor) GetModelList() []string {
	return ModelList
}

func (a *Adaptor) GetChannelName() string {
	return ChannelName
}
