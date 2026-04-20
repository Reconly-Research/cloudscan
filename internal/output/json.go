package output

import (
	"encoding/json"
	"os"
	"path/filepath"

	"cloudscan/internal/model"
)

type Paths struct {
	Scan    string
	Summary string
	PDF     string
}

type summaryDoc struct {
	Metadata         model.ScanMetadata `json:"metadata"`
	SpiderPages      int                `json:"spider_pages"`
	SpiderURLs       int                `json:"spider_urls"`
	Step1Assets      int                `json:"step1_assets"`
	CloudEnumSignals int                `json:"cloud_enum_signals"`
	CloudAssets      int                `json:"cloud_assets"`
	PublicAssets     int                `json:"public_assets"`
	RestrictedAssets int                `json:"restricted_assets"`
}

func Write(baseDir string, scan model.ScanJSON) (Paths, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return Paths{}, err
	}
	scanPath := filepath.Join(baseDir, "scan.json")
	summaryPath := filepath.Join(baseDir, "summary.json")

	if err := writeJSON(scanPath, scan); err != nil {
		return Paths{}, err
	}
	if err := writeJSON(summaryPath, summaryFrom(scan)); err != nil {
		return Paths{}, err
	}
	return Paths{Scan: scanPath, Summary: summaryPath}, nil
}

func summaryFrom(scan model.ScanJSON) summaryDoc {
	pub := 0
	rest := 0
	for _, a := range scan.CloudAssets {
		if a.Public {
			pub++
		} else if a.Status == "restricted" {
			rest++
		}
	}
	return summaryDoc{
		Metadata:         scan.Metadata,
		SpiderPages:      scan.Spider.PagesCrawled,
		SpiderURLs:       scan.Spider.URLsCollected,
		Step1Assets:      len(scan.Step1Assets),
		CloudEnumSignals: len(scan.CloudEnum.Signals),
		CloudAssets:      len(scan.CloudAssets),
		PublicAssets:     pub,
		RestrictedAssets: rest,
	}
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
