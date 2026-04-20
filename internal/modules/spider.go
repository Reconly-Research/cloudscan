package modules

import (
	"context"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"cloudscan/internal/model"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"golang.org/x/net/publicsuffix"
)

type SpiderResult struct {
	SeedURLs []string
	Pages    []model.SpiderURL
	URLs     []model.SpiderURL
	Assets   []model.CloudAsset
}

type crawlJob struct {
	url   string
	depth int
	src   string
}

func SpiderAndDetect(ctx context.Context, domain string, maxDepth, maxPages int, timeout time.Duration) SpiderResult {
	if maxDepth < 1 {
		maxDepth = 1
	}
	if maxPages < 1 {
		maxPages = 1
	}
	seeds := []string{"https://" + domain, "http://" + domain}

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, chromeAllocatorOptions()...)
	defer cancelAlloc()
	browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()

	q := []crawlJob{{url: seeds[0], depth: 0, src: "seed"}, {url: seeds[1], depth: 0, src: "seed"}}
	visitedPages := map[string]struct{}{}
	seenURLs := map[string]model.SpiderURL{}
	seenAsset := map[string]model.CloudAsset{}
	pages := make([]model.SpiderURL, 0)

	for len(q) > 0 && len(pages) < maxPages {
		job := q[0]
		q = q[1:]
		norm := normalizeURL(job.url)
		if norm == "" {
			continue
		}
		if _, ok := visitedPages[norm]; ok {
			continue
		}
		visitedPages[norm] = struct{}{}

		runCtx, cancel := context.WithTimeout(browserCtx, timeout)
		result := crawlOne(runCtx, norm)
		cancel()

		pages = append(pages, model.SpiderURL{URL: norm, Depth: job.depth, Source: job.src})
		addURL := func(raw, src string) {
			raw = normalizeURL(raw)
			if raw == "" {
				return
			}
			if _, ok := seenURLs[raw]; !ok {
				seenURLs[raw] = model.SpiderURL{URL: raw, Depth: job.depth + 1, Source: src, FromPage: norm}
			}
			for _, a := range DetectCloudAssetsFromURL(raw, src) {
				key := a.Provider + "|" + a.Type + "|" + a.Name + "|" + a.Endpoint
				if _, ok := seenAsset[key]; !ok {
					seenAsset[key] = a
				}
			}
		}
		for _, a := range DetectCloudAssetsFromText(result.HTML, "html_source") {
			key := a.Provider + "|" + a.Type + "|" + a.Name + "|" + a.Endpoint
			if _, ok := seenAsset[key]; !ok {
				seenAsset[key] = a
			}
		}
		for _, u := range result.DocumentURLs {
			addURL(u, "dom_link")
		}
		for _, u := range result.NetworkURLs {
			addURL(u, "network_request")
		}

		if job.depth >= maxDepth {
			continue
		}
		for _, u := range result.DocumentURLs {
			n := normalizeURL(u)
			if n == "" {
				continue
			}
			if !sameSite(domain, n) {
				continue
			}
			if _, ok := visitedPages[n]; ok {
				continue
			}
			q = append(q, crawlJob{url: n, depth: job.depth + 1, src: "spider"})
		}
	}

	allURLs := make([]model.SpiderURL, 0, len(seenURLs))
	for _, u := range seenURLs {
		allURLs = append(allURLs, u)
	}
	sort.Slice(allURLs, func(i, j int) bool { return allURLs[i].URL < allURLs[j].URL })
	assets := make([]model.CloudAsset, 0, len(seenAsset))
	for _, a := range seenAsset {
		assets = append(assets, a)
	}
	sort.Slice(assets, func(i, j int) bool {
		if assets[i].Provider != assets[j].Provider {
			return assets[i].Provider < assets[j].Provider
		}
		if assets[i].Type != assets[j].Type {
			return assets[i].Type < assets[j].Type
		}
		return assets[i].Name < assets[j].Name
	})

	return SpiderResult{SeedURLs: seeds, Pages: pages, URLs: allURLs, Assets: assets}
}

type crawlOneResult struct {
	HTML         string
	DocumentURLs []string
	NetworkURLs  []string
}

func crawlOne(ctx context.Context, pageURL string) crawlOneResult {
	var (
		html string
		dom  []string
		mu   sync.Mutex
		netw = map[string]struct{}{}
	)

	chromedp.ListenTarget(ctx, func(ev any) {
		switch ev := ev.(type) {
		case *network.EventRequestWillBeSent:
			raw := strings.TrimSpace(ev.Request.URL)
			if raw == "" {
				return
			}
			// include XHR/fetch/doc/script/image/css and all HTTP URLs.
			if !(strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://")) {
				return
			}
			mu.Lock()
			netw[raw] = struct{}{}
			mu.Unlock()
		}
	})

	_ = chromedp.Run(ctx,
		network.Enable(),
		chromedp.Navigate(pageURL),
		chromedp.Sleep(1200*time.Millisecond),
		chromedp.Evaluate(`[...new Set((() => {
			const out = [];
			const push = (v) => { if (!v) return; out.push(String(v)); };
			document.querySelectorAll('a[href]').forEach((el) => push(el.href));
			document.querySelectorAll('script[src]').forEach((el) => push(el.src));
			document.querySelectorAll('link[href]').forEach((el) => push(el.href));
			document.querySelectorAll('img[src]').forEach((el) => push(el.src));
			document.querySelectorAll('iframe[src]').forEach((el) => push(el.src));
			return out;
		})())]`, &dom),
		chromedp.OuterHTML("html", &html),
		chromedp.Evaluate(`window.scrollTo(0, document.body.scrollHeight);`, nil),
		chromedp.Sleep(900*time.Millisecond),
	)

	networkURLs := make([]string, 0, len(netw))
	for u := range netw {
		networkURLs = append(networkURLs, u)
	}
	sort.Strings(networkURLs)
	sort.Strings(dom)
	return crawlOneResult{HTML: html, DocumentURLs: dom, NetworkURLs: networkURLs}
}

func normalizeURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	u.Fragment = ""
	return strings.TrimSpace(u.String())
}

func sameSite(domain, rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	h := strings.ToLower(strings.TrimSpace(u.Hostname()))
	d := strings.ToLower(strings.TrimSpace(domain))
	if h == "" || d == "" {
		return false
	}
	if h == d || strings.HasSuffix(h, "."+d) {
		return true
	}
	hRoot, errH := publicsuffix.EffectiveTLDPlusOne(h)
	dRoot, errD := publicsuffix.EffectiveTLDPlusOne(d)
	if errH == nil && errD == nil {
		return hRoot == dRoot
	}
	return false
}
