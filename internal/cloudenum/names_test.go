package cloudenum

import (
	"slices"
	"testing"
)

// Curated fuzz.txt is intentionally small (~80 lines); guard against accidental bloat.
func TestMutationListReasonableSize(t *testing.T) {
	n := len(MutationList())
	if n < 60 || n > 120 {
		t.Fatalf("expected ~80 curated mutations, got %d (adjust test if fuzz.txt is intentionally resized)", n)
	}
}

func TestKeywordsFromDomain_godesi(t *testing.T) {
	kw := KeywordsFromDomain("godesi.in")
	if !slices.Contains(kw, "godesi") {
		t.Fatalf("expected godesi in keywords, got %#v", kw)
	}
}

func TestBuildCandidateNames_includesBrandDataHyphen(t *testing.T) {
	// godesi-data.s3.amazonaws.com → bucket name godesi-data
	bases := KeywordsFromDomain("godesi.in")
	mutations := MutationList()
	names := BuildCandidateNames(bases, mutations, 400)
	found := false
	for _, n := range names {
		if n == "godesi-data" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected godesi-data in candidates (for godesi.in + data mutation), got %d names, first 20: %v", len(names), firstN(names, 20))
	}
}

func firstN(ss []string, n int) []string {
	if len(ss) <= n {
		return ss
	}
	return ss[:n]
}
