package ratio_setting

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/types"
)

var (
	explicitCacheModels     = map[string]struct{}{}
	explicitCacheModelsLock sync.RWMutex
	explicitCacheRatioMap   = types.NewRWMap[string, float64]()
)

func ExplicitCacheModels2JSONString() string {
	explicitCacheModelsLock.RLock()
	names := make([]string, 0, len(explicitCacheModels))
	for name := range explicitCacheModels {
		names = append(names, name)
	}
	explicitCacheModelsLock.RUnlock()
	sort.Strings(names)
	bytes, err := json.Marshal(names)
	if err != nil {
		return "[]"
	}
	return string(bytes)
}

func ExplicitCacheRatio2JSONString() string {
	return explicitCacheRatioMap.MarshalJSONString()
}

func UpdateExplicitCacheModelsByJSONString(jsonStr string) error {
	parsed, err := parseExplicitCacheModels(jsonStr)
	if err != nil {
		return err
	}
	explicitCacheModelsLock.Lock()
	explicitCacheModels = parsed
	explicitCacheModelsLock.Unlock()
	InvalidateExposedDataCache()
	return nil
}

func UpdateExplicitCacheRatioByJSONString(jsonStr string) error {
	return types.LoadFromJsonStringWithCallback(explicitCacheRatioMap, jsonStr, InvalidateExposedDataCache)
}

func ValidateExplicitCacheModelsJSON(jsonStr string) error {
	_, err := parseExplicitCacheModels(jsonStr)
	return err
}

func parseExplicitCacheModels(jsonStr string) (map[string]struct{}, error) {
	trimmed := strings.TrimSpace(jsonStr)
	if trimmed == "" {
		return map[string]struct{}{}, nil
	}
	var names []string
	if err := json.Unmarshal([]byte(trimmed), &names); err != nil {
		return nil, fmt.Errorf("explicit cache models must be a JSON array of model names: %w", err)
	}
	out := make(map[string]struct{}, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		out[name] = struct{}{}
	}
	return out, nil
}

func IsExplicitCacheListed(name string) bool {
	explicitCacheModelsLock.RLock()
	_, ok := explicitCacheModels[name]
	explicitCacheModelsLock.RUnlock()
	return ok
}

func GetExplicitCacheRatio(name string) (float64, bool) {
	return explicitCacheRatioMap.Get(name)
}

func GetExplicitCacheRatioCopy() map[string]float64 {
	return explicitCacheRatioMap.ReadAll()
}

func GetExplicitCacheModelsCopy() []string {
	explicitCacheModelsLock.RLock()
	names := make([]string, 0, len(explicitCacheModels))
	for name := range explicitCacheModels {
		names = append(names, name)
	}
	explicitCacheModelsLock.RUnlock()
	return names
}

// ExplicitCacheOperational reports whether this model may use Alibaba-style
// explicit cache. The allowlist alone is not enough: implicit hit, explicit
// hit, and cache-write ratios must all be configured, and the model must use
// per-token ratio billing so the two hit prices can be applied.
func ExplicitCacheOperational(name string) bool {
	if !IsExplicitCacheListed(name) {
		return false
	}
	if _, ok := cacheRatioMap.Get(name); !ok {
		return false
	}
	if _, ok := explicitCacheRatioMap.Get(name); !ok {
		return false
	}
	if _, ok := createCacheRatioMap.Get(name); !ok {
		return false
	}
	if billing_setting.GetBillingMode(name) == billing_setting.BillingModeTieredExpr {
		return false
	}
	if _, usePrice := GetModelPrice(name, false); usePrice {
		return false
	}
	return true
}
