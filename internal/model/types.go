package model

import "time"

const Version = "0.1.0"

type Config struct {
	Domain          string
	OutRoot         string
	Depth           int
	MaxPages        int
	Timeout         time.Duration
	MaxPermutations int
	Verbose         bool
	Quiet           bool
}

type ScanMetadata struct {
	ToolVersion  string `json:"tool_version"`
	Domain       string `json:"domain"`
	ScannedAtUTC string `json:"scanned_at_utc"`
	Elapsed      string `json:"elapsed"`
	OutDir       string `json:"output_directory"`
}

type SpiderURL struct {
	URL      string `json:"url"`
	Depth    int    `json:"depth"`
	Source   string `json:"source,omitempty"`
	FromPage string `json:"from_page,omitempty"`
}

type CloudAsset struct {
	Provider string `json:"provider"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Endpoint string `json:"endpoint"`
	Source   string `json:"source"`
	Public   bool   `json:"public"`
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`

	ListedItems []AssetItem `json:"listed_items,omitempty"`
}

type AssetItem struct {
	Name         string `json:"name"`
	Kind         string `json:"kind"`
	LastModified string `json:"last_modified,omitempty"`
	Size         int64  `json:"size,omitempty"`
}

type CloudEnumSignal struct {
	Provider string `json:"provider"`
	Type     string `json:"type"`
	Target   string `json:"target"`
	Access   string `json:"access"`
	Detail   string `json:"detail,omitempty"`
}

type ScanJSON struct {
	Metadata ScanMetadata `json:"metadata"`

	Spider struct {
		SeedURLs      []string    `json:"seed_urls"`
		Depth         int         `json:"depth"`
		PagesCrawled  int         `json:"pages_crawled"`
		URLsCollected int         `json:"urls_collected"`
		URLs          []SpiderURL `json:"urls"`
	} `json:"spider"`

	Step1Assets []CloudAsset `json:"step1_assets"`

	CloudEnum struct {
		Keywords          []string          `json:"keywords"`
		CandidateCount    int               `json:"candidate_count"`
		Signals           []CloudEnumSignal `json:"signals"`
		SignalsByProvider map[string]int    `json:"signals_by_provider"`
	} `json:"cloud_enum"`

	CloudAssets []CloudAsset `json:"cloud_assets"`
}

type FullReport struct {
	Scan ScanJSON `json:"scan"`
}

type ScanResult struct {
	BaseDir          string
	Metadata         ScanMetadata
	SpiderPages      int
	SpiderURLs       int
	Step1Assets      int
	CloudEnumSignals int
	CloudAssets      int
	PublicAssets     int
	RestrictedAssets int
	Elapsed          time.Duration
}
