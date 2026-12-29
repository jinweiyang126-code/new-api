package qoder

var ModelList = []string{
	"video_happywan",
	"video_happywan_prime",
}

var ChannelName = "qoder"

const (
	defaultBaseURL   = "https://api.qoder.com/api/v1/torch"
	defaultSeconds   = 5
	minSeconds       = 2
	maxSeconds       = 45
	resolution480P   = "480P"
	resolution720P   = "720P"
	resolution1080P  = "1080P"
	resolution4K     = "4K"
	dynamicRangeHDR  = "hdr"
	firstFrameType   = "first_frame"
	primeModelMarker = "prime"
)
