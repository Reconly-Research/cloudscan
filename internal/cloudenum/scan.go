package cloudenum

import (
	"context"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"

	"cloudscan/internal/model"
)

type Result struct {
	Keywords       []string
	CandidateCount int
	Signals        []model.CloudEnumSignal
}

func Scan(ctx context.Context, client *http.Client, domain string, maxNames int) Result {
	if client == nil {
		client = http.DefaultClient
	}
	if maxNames <= 0 {
		// Align with cmd default; one domain keyword × ~80 mutations × 5 forms ≈ 400 names max.
		maxNames = 400
	}
	bases := KeywordsFromDomain(domain)
	if len(bases) == 0 {
		return Result{}
	}
	names := BuildCandidateNames(bases, MutationList(), maxNames)

	r := Result{Keywords: bases, CandidateCount: len(names)}
	if len(names) == 0 {
		return r
	}

	seen := map[string]model.CloudEnumSignal{}
	add := func(s model.CloudEnumSignal) {
		if s.Target == "" {
			return
		}
		k := s.Provider + "|" + s.Type + "|" + s.Target
		seen[k] = s
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, 12)
	for _, n := range names {
		n := n
		if n == "" {
			continue
		}
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			for _, s := range checkAWS(ctx, client, n) {
				add(s)
			}
			for _, s := range checkAzure(ctx, client, n) {
				add(s)
			}
			for _, s := range checkDO(ctx, client, n) {
				add(s)
			}
		}()
	}
	wg.Wait()

	r.Signals = make([]model.CloudEnumSignal, 0, len(seen))
	for _, s := range seen {
		r.Signals = append(r.Signals, s)
	}
	sort.Slice(r.Signals, func(i, j int) bool {
		if r.Signals[i].Provider != r.Signals[j].Provider {
			return r.Signals[i].Provider < r.Signals[j].Provider
		}
		if r.Signals[i].Type != r.Signals[j].Type {
			return r.Signals[i].Type < r.Signals[j].Type
		}
		return r.Signals[i].Target < r.Signals[j].Target
	})
	return r
}

func checkAWS(ctx context.Context, client *http.Client, name string) []model.CloudEnumSignal {
	u := "https://" + name + ".s3.amazonaws.com/"
	if s := probeByStatus(ctx, client, u, "aws", "s3_bucket"); s != nil {
		return []model.CloudEnumSignal{*s}
	}
	return nil
}

func checkAzure(ctx context.Context, client *http.Client, name string) []model.CloudEnumSignal {
	suffixes := []string{"blob.core.windows.net", "file.core.windows.net", "queue.core.windows.net", "table.core.windows.net"}
	var out []model.CloudEnumSignal
	for _, sx := range suffixes {
		u := "https://" + name + "." + sx + "/"
		if s := probeByStatus(ctx, client, u, "azure", "storage_account"); s != nil {
			out = append(out, *s)
		}
	}
	return out
}

func checkDO(ctx context.Context, client *http.Client, name string) []model.CloudEnumSignal {
	regions := []string{"nyc3", "ams3", "sgp1", "fra1", "sfo3"}
	var out []model.CloudEnumSignal
	for _, reg := range regions {
		u := "https://" + name + "." + reg + ".digitaloceanspaces.com/"
		if s := probeByStatus(ctx, client, u, "digitalocean", "spaces_bucket"); s != nil {
			out = append(out, *s)
		}
	}
	return out
}

func probeByStatus(ctx context.Context, client *http.Client, rawURL, provider, typ string) *model.CloudEnumSignal {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", "cloudscan/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 2048))

	access := ""
	switch resp.StatusCode {
	case 200:
		access = "public"
	case 403:
		access = "restricted"
	case 301, 302, 307, 308:
		access = "reachable"
	case 404:
		return nil
	default:
		if resp.StatusCode >= 500 {
			access = "reachable"
		}
	}
	if access == "" {
		return nil
	}
	return &model.CloudEnumSignal{
		Provider: provider,
		Type:     typ,
		Target:   rawURL,
		Access:   access,
		Detail:   "HTTP " + strconv.Itoa(resp.StatusCode) + " " + strings.TrimSpace(resp.Status),
	}
}
