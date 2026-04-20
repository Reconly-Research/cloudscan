package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"golang.org/x/term"

	"cloudscan/internal/cloudenum"
	"cloudscan/internal/logging"
	"cloudscan/internal/model"
	"cloudscan/internal/modules"
	"cloudscan/internal/output"
	"cloudscan/internal/report"
	"cloudscan/internal/ui"
	"cloudscan/internal/util"
)

func Run(cfg model.Config, logger *logging.Logger) (model.ScanResult, output.Paths, error) {
	useTea := term.IsTerminal(int(os.Stdout.Fd()))
	progress := ui.NewProgress(useTea)
	defer progress.Done()

	domain := util.SanitizeDomain(cfg.Domain)
	if domain == "" {
		return model.ScanResult{}, output.Paths{}, fmt.Errorf("invalid domain")
	}
	baseDir := filepath.Join(cfg.OutRoot, domain)
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return model.ScanResult{}, output.Paths{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout*60)
	defer cancel()
	started := time.Now()

	logger.Info("scan started", fmt.Sprintf("domain=%s out=%s", domain, baseDir))
	httpClient := &http.Client{Timeout: cfg.Timeout * 2}

	progress.Update("Step 1/4 Spider + scrape", fmt.Sprintf("Headless crawl depth=%d", cfg.Depth))
	spiderRes := modules.SpiderAndDetect(ctx, domain, cfg.Depth, cfg.MaxPages, cfg.Timeout*2)

	progress.Update("Step 2/4 Curated name generation", fmt.Sprintf("Domain × ~80 suffixes, cap %d candidates", cfg.MaxPermutations))
	enumRes := cloudenum.Scan(ctx, httpClient, domain, cfg.MaxPermutations)

	allAssets := mergeAssets(spiderRes.Assets, enumSignalsToAssets(enumRes.Signals))

	progress.Update("Step 3/4 Access checks", "Testing public listing and capturing up to 20 entries")
	for i := range allAssets {
		checkCtx, ccancel := context.WithTimeout(ctx, cfg.Timeout*2)
		allAssets[i] = modules.EvaluateAssetAccess(checkCtx, httpClient, allAssets[i], 20)
		ccancel()
	}
	sort.Slice(allAssets, func(i, j int) bool {
		if allAssets[i].Provider != allAssets[j].Provider {
			return allAssets[i].Provider < allAssets[j].Provider
		}
		if allAssets[i].Type != allAssets[j].Type {
			return allAssets[i].Type < allAssets[j].Type
		}
		return allAssets[i].Name < allAssets[j].Name
	})

	scanDoc := model.ScanJSON{}
	scanDoc.Metadata = model.ScanMetadata{
		ToolVersion:  model.Version,
		Domain:       domain,
		ScannedAtUTC: time.Now().UTC().Format(time.RFC3339),
		Elapsed:      time.Since(started).String(),
		OutDir:       baseDir,
	}
	scanDoc.Spider.SeedURLs = spiderRes.SeedURLs
	scanDoc.Spider.Depth = cfg.Depth
	scanDoc.Spider.PagesCrawled = len(spiderRes.Pages)
	scanDoc.Spider.URLsCollected = len(spiderRes.URLs)
	scanDoc.Spider.URLs = spiderRes.URLs
	scanDoc.Step1Assets = spiderRes.Assets
	scanDoc.CloudEnum.Keywords = enumRes.Keywords
	scanDoc.CloudEnum.CandidateCount = enumRes.CandidateCount
	scanDoc.CloudEnum.Signals = enumRes.Signals
	scanDoc.CloudEnum.SignalsByProvider = signalProviderCounts(enumRes.Signals)
	scanDoc.CloudAssets = allAssets

	progress.Update("Write scan.json", "Saving scan.json and summary.json")
	paths, err := output.Write(baseDir, scanDoc)
	if err != nil {
		return model.ScanResult{}, output.Paths{}, fmt.Errorf("write output: %w", err)
	}

	progress.Update("Step 4/4 PDF report", "Generating cloudscan-report.pdf")
	pdfPath, err := report.WritePDF(scanDoc, baseDir)
	if err != nil {
		return model.ScanResult{}, output.Paths{}, fmt.Errorf("write pdf: %w", err)
	}
	paths.PDF = pdfPath

	publicAssets := 0
	restrictedAssets := 0
	for _, a := range allAssets {
		if a.Public {
			publicAssets++
		} else if strings.EqualFold(a.Status, "restricted") {
			restrictedAssets++
		}
	}

	progress.Update("Completed", fmt.Sprintf("Output saved to %s", baseDir))
	result := model.ScanResult{
		BaseDir:          baseDir,
		Metadata:         scanDoc.Metadata,
		SpiderPages:      len(spiderRes.Pages),
		SpiderURLs:       len(spiderRes.URLs),
		Step1Assets:      len(spiderRes.Assets),
		CloudEnumSignals: len(enumRes.Signals),
		CloudAssets:      len(allAssets),
		PublicAssets:     publicAssets,
		RestrictedAssets: restrictedAssets,
		Elapsed:          time.Since(started),
	}
	return result, paths, nil
}

func enumSignalsToAssets(signals []model.CloudEnumSignal) []model.CloudAsset {
	out := make([]model.CloudAsset, 0, len(signals))
	for _, s := range signals {
		name := resourceNameFromTarget(s.Target)
		out = append(out, model.CloudAsset{
			Provider: s.Provider,
			Type:     s.Type,
			Name:     name,
			Endpoint: s.Target,
			Source:   "cloud_enum",
			Status:   "unverified",
		})
	}
	return out
}

func mergeAssets(groups ...[]model.CloudAsset) []model.CloudAsset {
	seen := map[string]model.CloudAsset{}
	for _, g := range groups {
		for _, a := range g {
			k := a.Provider + "|" + a.Type + "|" + a.Name + "|" + a.Endpoint
			if old, ok := seen[k]; ok {
				if old.Source == "" && a.Source != "" {
					old.Source = a.Source
				}
				seen[k] = old
				continue
			}
			seen[k] = a
		}
	}
	out := make([]model.CloudAsset, 0, len(seen))
	for _, a := range seen {
		out = append(out, a)
	}
	return out
}

func signalProviderCounts(signals []model.CloudEnumSignal) map[string]int {
	out := map[string]int{}
	for _, s := range signals {
		out[s.Provider]++
	}
	return out
}

func resourceNameFromTarget(target string) string {
	t := strings.TrimSpace(target)
	t = strings.TrimPrefix(t, "https://")
	t = strings.TrimPrefix(t, "http://")
	t = strings.Trim(t, "/")
	return t
}
