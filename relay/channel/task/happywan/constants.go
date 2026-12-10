package happywan

var ModelList = []string{
	"happywan",       // standard
	"happywan-prime", // faster / split input+output pricing
}

var ChannelName = "happywan"

// Integration notes (ops):
//
// Base URL must be the Model Studio workspace host, e.g.
//   https://{WorkspaceId}.ap-southeast-1.maas.aliyuncs.com
//
// Billing (official USD / sec by output resolution):
//   happywan:       I/O both 480P $0.05 / 720P $0.10 / 1080P $0.20
//   happywan-prime: input 480P $0.0408 / 720P $0.084 / 1080P $0.168
//                   output 480P $0.068 / 720P $0.14 / 1080P $0.28
// Prefer billing_mode=tiered_expr with input_seconds/output_seconds.
// model_price fallback uses 480P base × size(1/2/4) × billable seconds.
//
// Result URL from upstream is valid ~24h. Clients should download promptly;
// VideoProxy can stream while the upstream URL remains reachable. Platform-wide
// OSS transfer / EventBridge callbacks are not HappyWan-specific and are not
// implemented in this adaptor.
