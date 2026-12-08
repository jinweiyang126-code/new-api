package miorouter

const (
	ChannelName    = "miorouter"
	defaultBaseURL = "https://api.miorouter.com"

	defaultDuration    = 5
	defaultResolution  = "480p"
	resolutionRatio720 = 2.0
)

// ModelList is intentionally empty — MioRouter models are channel-configured.
var ModelList []string
