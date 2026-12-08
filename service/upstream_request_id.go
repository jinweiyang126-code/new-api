package service

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/QuantumNous/new-api/common"

	"github.com/gin-gonic/gin"
)

// Headers commonly used by upstreams for their own request id (besides
// X-Oneapi-Request-Id which DoApiRequest already captures).
var upstreamRequestIDHeaders = []string{
	"X-Request-Id",
	"Request-Id",
	"x-mio-request-id",
}

// Matches "request_id":"..." in JSON / SSE fragments without full parse.
var requestIDJSONRe = regexp.MustCompile(`"request_id"\s*:\s*"([^"\\]+)"`)

const upstreamRequestIDScanCap = 64 << 10 // 64 KiB

// SetUpstreamRequestIDIfEmpty stores id on the Gin context when no upstream id
// has been captured yet. Empty / whitespace ids are ignored.
func SetUpstreamRequestIDIfEmpty(c *gin.Context, id string) {
	if c == nil {
		return
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return
	}
	if strings.TrimSpace(c.GetString(common.UpstreamRequestIdKey)) != "" {
		return
	}
	c.Set(common.UpstreamRequestIdKey, id)
}

// CaptureUpstreamRequestIDFromHeaders copies a known request-id response header
// into the Gin context when UpstreamRequestId is still empty.
func CaptureUpstreamRequestIDFromHeaders(c *gin.Context, header http.Header) {
	if c == nil || header == nil {
		return
	}
	if v := header.Get(common.RequestIdKey); v != "" {
		SetUpstreamRequestIDIfEmpty(c, v)
	}
	for _, name := range upstreamRequestIDHeaders {
		if v := header.Get(name); v != "" {
			SetUpstreamRequestIDIfEmpty(c, v)
			return
		}
	}
}

// CaptureUpstreamRequestIDFromJSON extracts an upstream id from a JSON body.
// Preference: top-level "request_id" (Mio generation / errors / History), then
// OpenAI-compatible "id" (chatcmpl-… / resp_…), then a regex scan for
// request_id in SSE/error fragments.
func CaptureUpstreamRequestIDFromJSON(c *gin.Context, body []byte) {
	if c == nil || len(body) == 0 {
		return
	}
	var envelope struct {
		RequestID string `json:"request_id"`
		ID        string `json:"id"`
	}
	if err := json.Unmarshal(body, &envelope); err == nil {
		SetUpstreamRequestIDIfEmpty(c, envelope.RequestID)
		SetUpstreamRequestIDIfEmpty(c, envelope.ID)
	}
	if strings.TrimSpace(c.GetString(common.UpstreamRequestIdKey)) != "" {
		return
	}
	if m := requestIDJSONRe.FindSubmatch(body); len(m) == 2 {
		SetUpstreamRequestIDIfEmpty(c, string(m[1]))
	}
}

// CaptureUpstreamRequestIDFromResponse reads headers and, for non-stream JSON
// bodies, peeks request_id then restores Body. For streams, wraps Body so the
// first request_id fragment seen while reading is captured.
func CaptureUpstreamRequestIDFromResponse(c *gin.Context, resp *http.Response, isStream bool) {
	if c == nil || resp == nil {
		return
	}
	CaptureUpstreamRequestIDFromHeaders(c, resp.Header)
	if resp.Body == nil {
		return
	}
	if isStream {
		resp.Body = wrapUpstreamRequestIDScanner(c, resp.Body)
		return
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		resp.Body = io.NopCloser(bytes.NewReader(nil))
		return
	}
	CaptureUpstreamRequestIDFromJSON(c, body)
	resp.Body = io.NopCloser(bytes.NewReader(body))
}

type upstreamRequestIDScanner struct {
	inner   io.ReadCloser
	c       *gin.Context
	buf     bytes.Buffer
	done    bool
}

func wrapUpstreamRequestIDScanner(c *gin.Context, inner io.ReadCloser) io.ReadCloser {
	return &upstreamRequestIDScanner{inner: inner, c: c}
}

func (s *upstreamRequestIDScanner) Read(p []byte) (int, error) {
	n, err := s.inner.Read(p)
	if n > 0 && !s.done {
		remain := upstreamRequestIDScanCap - s.buf.Len()
		if remain > 0 {
			chunk := p[:n]
			if len(chunk) > remain {
				chunk = chunk[:remain]
			}
			_, _ = s.buf.Write(chunk)
			if m := requestIDJSONRe.FindSubmatch(s.buf.Bytes()); len(m) == 2 {
				SetUpstreamRequestIDIfEmpty(s.c, string(m[1]))
				s.done = true
				s.buf.Reset()
			} else if s.buf.Len() >= upstreamRequestIDScanCap {
				s.done = true
				s.buf.Reset()
			}
		} else {
			s.done = true
			s.buf.Reset()
		}
	}
	if err == io.EOF {
		if !s.done && s.buf.Len() > 0 {
			CaptureUpstreamRequestIDFromJSON(s.c, s.buf.Bytes())
			s.done = true
			s.buf.Reset()
		}
	}
	return n, err
}

func (s *upstreamRequestIDScanner) Close() error {
	return s.inner.Close()
}
