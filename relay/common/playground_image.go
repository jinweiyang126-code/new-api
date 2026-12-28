package common

import (
	"context"
	crand "crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

// Experience Center (/pg/videos) uploads the first-frame image as a multipart
// file. Most video adaptors only read image strings from TaskSubmitReq, and some
// upstreams (e.g. several MioRouter models) only accept HTTP(S) URLs, so the file
// is parked in Redis and exposed through a short-lived public URL.

const (
	PlaygroundImageRoutePrefix = "/pg/assets/"

	playgroundVideoSubmitPath      = "/pg/videos"
	playgroundImageKeyPrefix       = "pg:image:"
	playgroundImageTaskKeyPrefix   = "pg:image:task:"
	playgroundImageURLContextKey   = "pg_image_url"
	playgroundImageTokenContextKey = "pg_image_token"
	playgroundImageTokenBytes      = 32
	playgroundImageRedisTimeout    = 5 * time.Second
)

var playgroundImageFormFields = []string{"input_reference", "image", "images"}

var playgroundImageAllowedTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

// Adaptors for these channel types read the multipart file themselves.
var playgroundImageNativeFileChannels = map[int]bool{
	constant.ChannelTypeGemini:   true,
	constant.ChannelTypeVertexAi: true,
	constant.ChannelTypeJimeng:   true,
	constant.ChannelTypeSora:     true,
	constant.ChannelTypeOpenAI:   true,
}

func playgroundImageTTL() time.Duration {
	return time.Duration(common.GetEnvOrDefault("PLAYGROUND_IMAGE_TTL_SECONDS", 7200)) * time.Second
}

func playgroundImageMaxBytes() int64 {
	return int64(common.GetEnvOrDefault("PLAYGROUND_IMAGE_MAX_MB", 10)) << 20
}

func isPlaygroundVideoSubmit(c *gin.Context) bool {
	return c.Request.Method == http.MethodPost &&
		strings.TrimRight(c.Request.URL.Path, "/") == playgroundVideoSubmitPath &&
		strings.HasPrefix(c.GetHeader("Content-Type"), "multipart/form-data")
}

// attachPlaygroundUploadedImage fills req.Images with a temporary public URL for
// the uploaded file when the request carries no image string of its own.
func attachPlaygroundUploadedImage(c *gin.Context, info *RelayInfo, req *TaskSubmitReq) *dto.TaskError {
	if !isPlaygroundVideoSubmit(c) || !common.RedisEnabled {
		return nil
	}
	if req.HasImage() || strings.TrimSpace(req.Image) != "" || strings.TrimSpace(req.InputReference) != "" {
		return nil
	}
	if info != nil && info.ChannelMeta != nil && playgroundImageNativeFileChannels[info.ChannelType] {
		return nil
	}
	// Retries re-run validation; reuse the image stored by the first attempt.
	if url := c.GetString(playgroundImageURLContextKey); url != "" {
		req.Images = []string{url}
		return nil
	}

	form, err := common.ParseMultipartFormReusable(c)
	if err != nil {
		return nil
	}
	var file *multipart.FileHeader
	for _, field := range playgroundImageFormFields {
		if files := form.File[field]; len(files) > 0 {
			file = files[0]
			break
		}
	}
	if file == nil {
		return nil
	}

	maxBytes := playgroundImageMaxBytes()
	if file.Size > maxBytes {
		return createTaskError(fmt.Errorf("image must not exceed %d MB", maxBytes>>20), "image_too_large", http.StatusBadRequest, true)
	}
	data, err := readPlaygroundImage(file, maxBytes)
	if err != nil {
		return createTaskError(err, "read_uploaded_image_failed", http.StatusBadRequest, true)
	}
	contentType := http.DetectContentType(data)
	if !playgroundImageAllowedTypes[contentType] {
		return createTaskError(errors.New("only jpg, png and webp images are supported"), "unsupported_image_type", http.StatusBadRequest, true)
	}

	token, err := newPlaygroundImageToken()
	if err != nil {
		return createTaskError(err, "store_uploaded_image_failed", http.StatusInternalServerError, true)
	}
	if err := storePlaygroundImage(token, contentType, data); err != nil {
		return createTaskError(err, "store_uploaded_image_failed", http.StatusInternalServerError, true)
	}

	url := strings.TrimRight(system_setting.ServerAddress, "/") + PlaygroundImageRoutePrefix + token
	c.Set(playgroundImageURLContextKey, url)
	c.Set(playgroundImageTokenContextKey, token)
	req.Images = []string{url}
	return nil
}

func readPlaygroundImage(file *multipart.FileHeader, maxBytes int64) ([]byte, error) {
	r, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("image must not exceed %d MB", maxBytes>>20)
	}
	if len(data) == 0 {
		return nil, errors.New("uploaded image is empty")
	}
	return data, nil
}

func newPlaygroundImageToken() (string, error) {
	b := make([]byte, playgroundImageTokenBytes)
	if _, err := crand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// IsValidPlaygroundImageToken guards Redis key construction from the public route.
func IsValidPlaygroundImageToken(token string) bool {
	if len(token) != playgroundImageTokenBytes*2 {
		return false
	}
	_, err := hex.DecodeString(token)
	return err == nil
}

// Uses common.RDB directly: the common.Redis* helpers log full values in debug mode.
func storePlaygroundImage(token, contentType string, data []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), playgroundImageRedisTimeout)
	defer cancel()
	key := playgroundImageKeyPrefix + token
	pipe := common.RDB.TxPipeline()
	pipe.HSet(ctx, key, "content_type", contentType, "data", data)
	pipe.Expire(ctx, key, playgroundImageTTL())
	_, err := pipe.Exec(ctx)
	return err
}

// GetPlaygroundImage returns the stored image; ok is false when it is missing or expired.
func GetPlaygroundImage(token string) (contentType string, data []byte, ok bool, err error) {
	if !common.RedisEnabled {
		return "", nil, false, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), playgroundImageRedisTimeout)
	defer cancel()
	values, err := common.RDB.HMGet(ctx, playgroundImageKeyPrefix+token, "content_type", "data").Result()
	if err != nil {
		return "", nil, false, err
	}
	ct, _ := values[0].(string)
	raw, _ := values[1].(string)
	if ct == "" || raw == "" {
		return "", nil, false, nil
	}
	return ct, []byte(raw), true, nil
}

// BindPlaygroundImageToTask records which stored image belongs to a submitted
// task so it can be removed as soon as the task finishes.
func BindPlaygroundImageToTask(c *gin.Context, taskID string) {
	token := c.GetString(playgroundImageTokenContextKey)
	if token == "" || taskID == "" || !common.RedisEnabled {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), playgroundImageRedisTimeout)
	defer cancel()
	if err := common.RDB.Set(ctx, playgroundImageTaskKeyPrefix+taskID, token, playgroundImageTTL()).Err(); err != nil {
		common.SysError(fmt.Sprintf("bind playground image to task %s failed: %s", taskID, err.Error()))
	}
}

// DeletePlaygroundImageForTask removes the image bound to a finished task.
func DeletePlaygroundImageForTask(taskID string) {
	if taskID == "" || !common.RedisEnabled {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), playgroundImageRedisTimeout)
	defer cancel()
	taskKey := playgroundImageTaskKeyPrefix + taskID
	token, err := common.RDB.Get(ctx, taskKey).Result()
	if errors.Is(err, redis.Nil) {
		return
	}
	if err != nil {
		common.SysError(fmt.Sprintf("lookup playground image for task %s failed: %s", taskID, err.Error()))
		return
	}
	if err := common.RDB.Del(ctx, taskKey, playgroundImageKeyPrefix+token).Err(); err != nil {
		common.SysError(fmt.Sprintf("delete playground image for task %s failed: %s", taskID, err.Error()))
	}
}
