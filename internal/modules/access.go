package modules

import (
	"context"
	"encoding/xml"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"cloudscan/internal/model"
)

type s3ListBucketResult struct {
	XMLName  xml.Name `xml:"ListBucketResult"`
	Contents []struct {
		Key          string `xml:"Key"`
		LastModified string `xml:"LastModified"`
		Size         int64  `xml:"Size"`
	} `xml:"Contents"`
	CommonPrefixes []struct {
		Prefix string `xml:"Prefix"`
	} `xml:"CommonPrefixes"`
}

type azureListResult struct {
	XMLName xml.Name `xml:"EnumerationResults"`
	Blobs   struct {
		BlobPrefix []struct {
			Name string `xml:"Name"`
		} `xml:"BlobPrefix"`
		Blob []struct {
			Name       string `xml:"Name"`
			Properties struct {
				LastModified  string `xml:"Last-Modified"`
				ContentLength string `xml:"Content-Length"`
			} `xml:"Properties"`
		} `xml:"Blob"`
	} `xml:"Blobs"`
}

func EvaluateAssetAccess(ctx context.Context, client *http.Client, in model.CloudAsset, maxItems int) model.CloudAsset {
	if maxItems <= 0 {
		maxItems = 20
	}
	if client == nil {
		client = http.DefaultClient
	}
	out := in
	out.ListedItems = nil
	out.Public = false
	out.Status = "restricted"

	switch in.Provider {
	case "aws":
		checkS3(ctx, client, &out, maxItems)
	case "digitalocean":
		checkSpaces(ctx, client, &out, maxItems)
	case "azure":
		checkAzureBlob(ctx, client, &out, maxItems)
	default:
		out.Status = "unsupported"
	}
	return out
}

func checkS3(ctx context.Context, client *http.Client, out *model.CloudAsset, maxItems int) {
	bucket := normalizeS3BucketName(out.Name, out.Endpoint)
	if bucket == "" {
		out.Status = "unknown"
		return
	}
	out.Name = bucket
	u := "https://" + bucket + ".s3.amazonaws.com/?list-type=2&max-keys=" + strconv.Itoa(maxItems)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		out.Status = "error"
		out.Error = err.Error()
		return
	}
	resp, err := client.Do(req)
	if err != nil {
		out.Status = "error"
		out.Error = err.Error()
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode == 200 {
		var parsed s3ListBucketResult
		if err := xml.Unmarshal(body, &parsed); err == nil {
			for _, p := range parsed.CommonPrefixes {
				if len(out.ListedItems) >= maxItems {
					break
				}
				out.ListedItems = append(out.ListedItems, model.AssetItem{Name: p.Prefix, Kind: "directory"})
			}
			for _, c := range parsed.Contents {
				if len(out.ListedItems) >= maxItems {
					break
				}
				out.ListedItems = append(out.ListedItems, model.AssetItem{Name: c.Key, Kind: "file", LastModified: c.LastModified, Size: c.Size})
			}
		}
		out.Public = true
		out.Status = "public_listable"
		return
	}
	if resp.StatusCode == 403 {
		out.Status = "restricted"
		return
	}
	if resp.StatusCode == 404 {
		out.Status = "not_found"
		return
	}
	out.Status = "http_" + strconv.Itoa(resp.StatusCode)
}

func checkSpaces(ctx context.Context, client *http.Client, out *model.CloudAsset, maxItems int) {
	endpoint := strings.TrimSpace(out.Endpoint)
	if endpoint == "" {
		out.Status = "unknown"
		return
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		out.Status = "error"
		out.Error = "invalid endpoint"
		return
	}
	raw := "https://" + u.Host + "/?list-type=2&max-keys=" + strconv.Itoa(maxItems)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		out.Status = "error"
		out.Error = err.Error()
		return
	}
	resp, err := client.Do(req)
	if err != nil {
		out.Status = "error"
		out.Error = err.Error()
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode == 200 {
		var parsed s3ListBucketResult
		if err := xml.Unmarshal(body, &parsed); err == nil {
			for _, p := range parsed.CommonPrefixes {
				if len(out.ListedItems) >= maxItems {
					break
				}
				out.ListedItems = append(out.ListedItems, model.AssetItem{Name: p.Prefix, Kind: "directory"})
			}
			for _, c := range parsed.Contents {
				if len(out.ListedItems) >= maxItems {
					break
				}
				out.ListedItems = append(out.ListedItems, model.AssetItem{Name: c.Key, Kind: "file", LastModified: c.LastModified, Size: c.Size})
			}
		}
		out.Public = true
		out.Status = "public_listable"
		return
	}
	if resp.StatusCode == 403 {
		out.Status = "restricted"
		return
	}
	if resp.StatusCode == 404 {
		out.Status = "not_found"
		return
	}
	out.Status = "http_" + strconv.Itoa(resp.StatusCode)
}

func normalizeS3BucketName(name, endpoint string) string {
	name = strings.TrimSpace(strings.ToLower(name))
	name = strings.Trim(name, "/")
	name = strings.TrimPrefix(name, "https://")
	name = strings.TrimPrefix(name, "http://")
	if strings.Contains(name, ".s3.amazonaws.com") {
		name = strings.TrimSuffix(name, ".s3.amazonaws.com")
		if i := strings.Index(name, "/"); i >= 0 {
			name = name[:i]
		}
		name = strings.Trim(name, ".")
		if name != "" {
			return name
		}
	}
	if strings.Contains(name, "s3.amazonaws.com/") {
		if i := strings.Index(name, "s3.amazonaws.com/"); i >= 0 {
			cand := name[i+len("s3.amazonaws.com/"):]
			if j := strings.Index(cand, "/"); j >= 0 {
				cand = cand[:j]
			}
			cand = strings.Trim(cand, ".")
			if cand != "" {
				return cand
			}
		}
	}

	if endpoint != "" {
		u, err := url.Parse(strings.TrimSpace(endpoint))
		if err == nil {
			h := strings.ToLower(strings.TrimSpace(u.Hostname()))
			if strings.HasSuffix(h, ".s3.amazonaws.com") {
				cand := strings.TrimSuffix(h, ".s3.amazonaws.com")
				cand = strings.Trim(cand, ".")
				if cand != "" {
					return cand
				}
			}
			if strings.EqualFold(h, "s3.amazonaws.com") {
				cand := strings.Trim(strings.TrimSpace(u.Path), "/")
				if i := strings.Index(cand, "/"); i >= 0 {
					cand = cand[:i]
				}
				cand = strings.Trim(cand, ".")
				if cand != "" {
					return cand
				}
			}
		}
	}
	return strings.Trim(name, ".")
}

func checkAzureBlob(ctx context.Context, client *http.Client, out *model.CloudAsset, maxItems int) {
	endpoint := strings.TrimSpace(out.Endpoint)
	if endpoint == "" {
		out.Status = "unknown"
		return
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		out.Status = "error"
		out.Error = "invalid endpoint"
		return
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		out.Status = "container_unknown"
		out.Error = "need container path (account/container) to list"
		return
	}
	container := parts[0]
	listURL := "https://" + u.Host + "/" + container + "?restype=container&comp=list&maxresults=" + strconv.Itoa(maxItems)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, listURL, nil)
	if err != nil {
		out.Status = "error"
		out.Error = err.Error()
		return
	}
	resp, err := client.Do(req)
	if err != nil {
		out.Status = "error"
		out.Error = err.Error()
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode == 200 {
		var parsed azureListResult
		if err := xml.Unmarshal(body, &parsed); err == nil {
			for _, p := range parsed.Blobs.BlobPrefix {
				if len(out.ListedItems) >= maxItems {
					break
				}
				out.ListedItems = append(out.ListedItems, model.AssetItem{Name: p.Name, Kind: "directory"})
			}
			for _, b := range parsed.Blobs.Blob {
				if len(out.ListedItems) >= maxItems {
					break
				}
				sz, _ := strconv.ParseInt(strings.TrimSpace(b.Properties.ContentLength), 10, 64)
				out.ListedItems = append(out.ListedItems, model.AssetItem{Name: b.Name, Kind: "file", LastModified: b.Properties.LastModified, Size: sz})
			}
		}
		out.Public = true
		out.Status = "public_listable"
		return
	}
	if resp.StatusCode == 403 {
		out.Status = "restricted"
		return
	}
	if resp.StatusCode == 404 {
		out.Status = "not_found"
		return
	}
	out.Status = "http_" + strconv.Itoa(resp.StatusCode)
}
