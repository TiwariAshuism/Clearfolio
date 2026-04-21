package coingecko

import (
	"encoding/json"
	"fmt"
	"strings"
)

func ParseAssetMapJSON(raw string) (map[string]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return map[string]string{}, nil
	}

	var m map[string]string
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("parse COINGECKO_ASSET_MAP_JSON: %w", err)
	}

	out := make(map[string]string, len(m))
	for k, v := range m {
		kk := strings.ToUpper(strings.TrimSpace(k))
		vv := strings.TrimSpace(v)
		if kk == "" || vv == "" {
			continue
		}
		out[kk] = vv
	}
	return out, nil
}

