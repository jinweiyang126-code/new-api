package service

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCaptureUpstreamRequestIDFromJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)

	CaptureUpstreamRequestIDFromJSON(c, []byte(`{"code":"ok","request_id":"afb15008ddb4f948163ffcc8a0d394d6","message":""}`))
	require.Equal(t, "afb15008ddb4f948163ffcc8a0d394d6", c.GetString(common.UpstreamRequestIdKey))

	// Does not overwrite an existing value.
	CaptureUpstreamRequestIDFromJSON(c, []byte(`{"request_id":"other"}`))
	require.Equal(t, "afb15008ddb4f948163ffcc8a0d394d6", c.GetString(common.UpstreamRequestIdKey))
}

func TestCaptureUpstreamRequestIDFromHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)
	h := http.Header{}
	h.Set("X-Request-Id", "hdr-req-1")
	CaptureUpstreamRequestIDFromHeaders(c, h)
	require.Equal(t, "hdr-req-1", c.GetString(common.UpstreamRequestIdKey))
}

func TestCaptureUpstreamRequestIDFromResponseNonStream(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)
	body := `{"id":"chatcmpl-x","request_id":"mio-abc123","choices":[]}`
	resp := &http.Response{
		Header: http.Header{},
		Body:   io.NopCloser(strings.NewReader(body)),
	}
	CaptureUpstreamRequestIDFromResponse(c, resp, false)
	require.Equal(t, "mio-abc123", c.GetString(common.UpstreamRequestIdKey))

	restored, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, body, string(restored))
}

func TestCaptureUpstreamRequestIDFallsBackToOpenAIID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)
	CaptureUpstreamRequestIDFromJSON(c, []byte(`{"id":"chatcmpl-a80e45ee-65c5-9e29-b2ef-921023172073","object":"chat.completion","choices":[]}`))
	require.Equal(t, "chatcmpl-a80e45ee-65c5-9e29-b2ef-921023172073", c.GetString(common.UpstreamRequestIdKey))
}

func TestCaptureUpstreamRequestIDFromResponseStream(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)
	payload := "data: {\"request_id\":\"stream-rid-9\",\"choices\":[]}\n\n"
	resp := &http.Response{
		Header: http.Header{},
		Body:   io.NopCloser(strings.NewReader(payload)),
	}
	CaptureUpstreamRequestIDFromResponse(c, resp, true)
	got, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, payload, string(got))
	require.Equal(t, "stream-rid-9", c.GetString(common.UpstreamRequestIdKey))
}
