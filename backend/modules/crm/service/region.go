package service

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
)

// crmRegionCodesData is generated from china-division's pca-code data.
//
//go:embed region_codes.json
var crmRegionCodesData []byte

var (
	crmRegionCodesOnce sync.Once
	crmRegionCodes     map[string]string
)

// formatCrmExportRegion converts stored region codes such as
// "44,4401,440114" to a readable string like "广东省 / 广州市 / 花都区".
func formatCrmExportRegion(value any) string {
	raw := strings.TrimSpace(formatCrmExportValue(value))
	if raw == "" {
		return ""
	}

	codes := strings.Split(raw, ",")
	names := make([]string, 0, len(codes))
	for _, code := range codes {
		code = strings.TrimSpace(code)
		if code == "" {
			continue
		}
		if name := getCrmRegionName(code); name != "" {
			names = append(names, name)
			continue
		}
		// Keep unknown codes visible instead of silently dropping them.
		names = append(names, code)
	}
	if len(names) == 0 {
		return raw
	}
	return strings.Join(names, " / ")
}

func getCrmRegionName(code string) string {
	crmRegionCodesOnce.Do(func() {
		crmRegionCodes = make(map[string]string)
		_ = json.Unmarshal(crmRegionCodesData, &crmRegionCodes)
	})
	return crmRegionCodes[code]
}
