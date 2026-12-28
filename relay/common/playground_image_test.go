package common

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
)

var testPNG = append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0x01}, 64)...)

func usePlaygroundImageRedis(t *testing.T) *miniredis.Miniredis {
	t.Helper()
	prevEnabled, prevRDB, prevAddr := common.RedisEnabled, common.RDB, system_setting.ServerAddress
	server := miniredis.RunT(t)
	common.RedisEnabled = true
	common.RDB = redis.NewClient(&redis.Options{Addr: server.Addr()})
	system_setting.ServerAddress = "https://um.example.com/"
	t.Cleanup(func() {
		_ = common.RDB.Close()
		common.RedisEnabled, common.RDB, system_setting.ServerAddress = prevEnabled, prevRDB, prevAddr
	})
	return server
}

func newPlaygroundVideoContext(t *testing.T, path string, image []byte) *gin.Context {
	t.Helper()
	gin.SetMode(gin.TestMode)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	require.NoError(t, writer.WriteField("model", "mtree/Berry0.7_i2v"))
	require.NoError(t, writer.WriteField("prompt", "animate"))
	require.NoError(t, writer.WriteField("seconds", "5"))
	if image != nil {
		part, err := writer.CreateFormFile("input_reference", "first.png")
		require.NoError(t, err)
		_, err = part.Write(image)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())

	request := httptest.NewRequest(http.MethodPost, path, &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = request
	// Mirrors controller.RelayTask, which hands adaptors a reusable body.
	storage, err := common.GetBodyStorage(c)
	require.NoError(t, err)
	c.Request.Body = io.NopCloser(storage)
	return c
}

func newPlaygroundRelayInfo(channelType int) *RelayInfo {
	return &RelayInfo{
		TaskRelayInfo: &TaskRelayInfo{},
		ChannelMeta:   &ChannelMeta{ChannelType: channelType},
	}
}

func imageKeys(server *miniredis.Miniredis) []string {
	var keys []string
	for _, key := range server.Keys() {
		if strings.HasPrefix(key, playgroundImageKeyPrefix) && !strings.HasPrefix(key, playgroundImageTaskKeyPrefix) {
			keys = append(keys, key)
		}
	}
	return keys
}

func TestPlaygroundUploadedImageBecomesTemporaryURL(t *testing.T) {
	server := usePlaygroundImageRedis(t)
	c := newPlaygroundVideoContext(t, "/pg/videos", testPNG)
	info := newPlaygroundRelayInfo(constant.ChannelTypeMioRouter)

	require.Nil(t, ValidateMultipartDirect(c, info))

	req, err := GetTaskRequest(c)
	require.NoError(t, err)
	require.Len(t, req.Images, 1)
	require.True(t, strings.HasPrefix(req.Images[0], "https://um.example.com/pg/assets/"))
	require.Equal(t, constant.TaskActionGenerate, info.Action)

	token := strings.TrimPrefix(req.Images[0], "https://um.example.com"+PlaygroundImageRoutePrefix)
	require.True(t, IsValidPlaygroundImageToken(token))
	contentType, data, ok, err := GetPlaygroundImage(token)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "image/png", contentType)
	require.Equal(t, testPNG, data)
	require.Greater(t, server.TTL(playgroundImageKeyPrefix+token).Seconds(), 0.0)
}

func TestPlaygroundUploadedImageBasicValidator(t *testing.T) {
	usePlaygroundImageRedis(t)
	c := newPlaygroundVideoContext(t, "/pg/videos", testPNG)

	require.Nil(t, ValidateBasicTaskRequest(c, newPlaygroundRelayInfo(constant.ChannelTypeDoubaoVideo), constant.TaskActionGenerate))

	req, err := GetTaskRequest(c)
	require.NoError(t, err)
	require.Len(t, req.Images, 1)
	require.True(t, strings.HasPrefix(req.Images[0], "https://um.example.com/pg/assets/"))
}

func TestPlaygroundUploadedImageSkippedWhenNotApplicable(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		channelType int
	}{
		{name: "public API path", path: "/v1/videos", channelType: constant.ChannelTypeMioRouter},
		{name: "channel reads multipart file itself", path: "/pg/videos", channelType: constant.ChannelTypeGemini},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := usePlaygroundImageRedis(t)
			c := newPlaygroundVideoContext(t, tt.path, testPNG)

			require.Nil(t, ValidateMultipartDirect(c, newPlaygroundRelayInfo(tt.channelType)))

			req, err := GetTaskRequest(c)
			require.NoError(t, err)
			require.Empty(t, req.Images)
			require.Empty(t, imageKeys(server))
		})
	}
}

func TestPlaygroundUploadedImageRejectsInvalidFiles(t *testing.T) {
	t.Run("unsupported type", func(t *testing.T) {
		usePlaygroundImageRedis(t)
		c := newPlaygroundVideoContext(t, "/pg/videos", []byte("plain text, not an image"))

		taskErr := ValidateMultipartDirect(c, newPlaygroundRelayInfo(constant.ChannelTypeMioRouter))

		require.NotNil(t, taskErr)
		require.Equal(t, "unsupported_image_type", taskErr.Code)
		require.Equal(t, http.StatusBadRequest, taskErr.StatusCode)
	})
	t.Run("too large", func(t *testing.T) {
		usePlaygroundImageRedis(t)
		t.Setenv("PLAYGROUND_IMAGE_MAX_MB", "1")
		large := append(append([]byte{}, testPNG...), bytes.Repeat([]byte{0x02}, 1<<20)...)
		c := newPlaygroundVideoContext(t, "/pg/videos", large)

		taskErr := ValidateMultipartDirect(c, newPlaygroundRelayInfo(constant.ChannelTypeMioRouter))

		require.NotNil(t, taskErr)
		require.Equal(t, "image_too_large", taskErr.Code)
	})
}

func TestPlaygroundUploadedImageReusedAcrossRetries(t *testing.T) {
	server := usePlaygroundImageRedis(t)
	c := newPlaygroundVideoContext(t, "/pg/videos", testPNG)

	require.Nil(t, ValidateMultipartDirect(c, newPlaygroundRelayInfo(constant.ChannelTypeMioRouter)))
	first, err := GetTaskRequest(c)
	require.NoError(t, err)
	require.Nil(t, ValidateBasicTaskRequest(c, newPlaygroundRelayInfo(constant.ChannelTypeKling), constant.TaskActionGenerate))
	second, err := GetTaskRequest(c)
	require.NoError(t, err)

	require.Equal(t, first.Images, second.Images)
	require.Len(t, imageKeys(server), 1)
}

func TestPlaygroundImageDeletedWhenTaskFinishes(t *testing.T) {
	server := usePlaygroundImageRedis(t)
	c := newPlaygroundVideoContext(t, "/pg/videos", testPNG)
	require.Nil(t, ValidateMultipartDirect(c, newPlaygroundRelayInfo(constant.ChannelTypeMioRouter)))
	require.Len(t, imageKeys(server), 1)

	BindPlaygroundImageToTask(c, "task_abc")
	require.True(t, server.Exists(playgroundImageTaskKeyPrefix+"task_abc"))

	DeletePlaygroundImageForTask("task_abc")
	require.Empty(t, imageKeys(server))
	require.False(t, server.Exists(playgroundImageTaskKeyPrefix+"task_abc"))

	// Tasks without an uploaded image are a no-op.
	DeletePlaygroundImageForTask("task_without_image")
}
