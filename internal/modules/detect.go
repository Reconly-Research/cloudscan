package modules

import (
	"net/url"
	"regexp"
	"strings"

	"cloudscan/internal/model"
)

var (
	reS3Host      = regexp.MustCompile(`(?i)([a-z0-9.-]+)\.s3\.amazonaws\.com`)
	reS3Path      = regexp.MustCompile(`(?i)s3\.amazonaws\.com/([a-z0-9.-]+)`)
	reAzureBlob   = regexp.MustCompile(`(?i)([a-z0-9-]+)\.blob\.core\.windows\.net(?:/([a-z0-9-]+))?`)
	reDOHosted    = regexp.MustCompile(`(?i)([a-z0-9.-]+)\.([a-z0-9-]+)\.digitaloceanspaces\.com`)
	reDOPathStyle = regexp.MustCompile(`(?i)([a-z0-9-]+)\.digitaloceanspaces\.com/([a-z0-9.-]+)`)
)

func DetectCloudAssetsFromText(text, source string) []model.CloudAsset {
	t := strings.TrimSpace(text)
	if t == "" {
		return nil
	}
	var out []model.CloudAsset
	seen := map[string]struct{}{}
	add := func(a model.CloudAsset) {
		key := a.Provider + "|" + a.Type + "|" + a.Name + "|" + a.Endpoint
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		out = append(out, a)
	}

	for _, m := range reS3Host.FindAllStringSubmatch(t, -1) {
		if len(m) < 2 {
			continue
		}
		bucket := strings.Trim(m[1], ".")
		if bucket == "" {
			continue
		}
		add(model.CloudAsset{Provider: "aws", Type: "s3_bucket", Name: bucket, Endpoint: "https://" + bucket + ".s3.amazonaws.com", Source: source, Status: "unverified"})
	}
	for _, m := range reS3Path.FindAllStringSubmatch(t, -1) {
		if len(m) < 2 {
			continue
		}
		bucket := strings.Trim(m[1], ".")
		if bucket == "" {
			continue
		}
		add(model.CloudAsset{Provider: "aws", Type: "s3_bucket", Name: bucket, Endpoint: "https://" + bucket + ".s3.amazonaws.com", Source: source, Status: "unverified"})
	}

	for _, m := range reAzureBlob.FindAllStringSubmatch(t, -1) {
		if len(m) < 2 {
			continue
		}
		acct := strings.TrimSpace(m[1])
		container := ""
		if len(m) > 2 {
			container = strings.TrimSpace(m[2])
		}
		if acct == "" {
			continue
		}
		endpoint := "https://" + acct + ".blob.core.windows.net"
		typeName := "azure_blob_account"
		name := acct
		if container != "" {
			typeName = "azure_blob_container"
			name = acct + "/" + container
			endpoint += "/" + container
		}
		add(model.CloudAsset{Provider: "azure", Type: typeName, Name: name, Endpoint: endpoint, Source: source, Status: "unverified"})
	}

	for _, m := range reDOHosted.FindAllStringSubmatch(t, -1) {
		if len(m) < 3 {
			continue
		}
		bucket := strings.TrimSpace(m[1])
		region := strings.TrimSpace(m[2])
		if bucket == "" || region == "" {
			continue
		}
		add(model.CloudAsset{Provider: "digitalocean", Type: "spaces_bucket", Name: bucket, Endpoint: "https://" + bucket + "." + region + ".digitaloceanspaces.com", Source: source, Status: "unverified"})
	}

	for _, m := range reDOPathStyle.FindAllStringSubmatch(t, -1) {
		if len(m) < 3 {
			continue
		}
		region := strings.TrimSpace(m[1])
		bucket := strings.TrimSpace(m[2])
		if bucket == "" || region == "" {
			continue
		}
		add(model.CloudAsset{Provider: "digitalocean", Type: "spaces_bucket", Name: bucket, Endpoint: "https://" + bucket + "." + region + ".digitaloceanspaces.com", Source: source, Status: "unverified"})
	}

	return out
}

func DetectCloudAssetsFromURL(raw, source string) []model.CloudAsset {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return nil
	}
	host := strings.ToLower(u.Hostname())
	path := strings.Trim(strings.TrimSpace(u.EscapedPath()), "/")
	candidate := host
	if path != "" {
		candidate += "/" + path
	}
	return DetectCloudAssetsFromText(candidate, source)
}
