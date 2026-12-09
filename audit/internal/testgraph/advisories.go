package testgraph

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
)

// ghsaAlphabet is the character set of GitHub advisory IDs.
const ghsaAlphabet = "23456789cfghjmpqrvwx"

// ghsaID is a valid GitHub advisory ID for advisory k.
func ghsaID(k int) string {
	var b [4]byte
	for i := 3; i >= 0; i-- {
		b[i] = ghsaAlphabet[k%len(ghsaAlphabet)]
		k /= len(ghsaAlphabet)
	}
	return "GHSA-gggg-hhhh-" + string(b[:])
}

var severities = []string{"critical", "high", "moderate", "low"}

// generatedAdvisories spreads a.Count advisories over the vulnerable packages and records each
// one's OSV record in f.OSV. It returns the npm audit via entries by package.
func generatedAdvisories(f *Fixture, names []string, a Advisories) map[string][]any {
	via := map[string][]any{}
	if a.Count == 0 || len(names) == 0 {
		return via
	}
	f.OSV = map[string][]byte{}
	second := int(math.Round(float64(a.Count) * max(a.Occurrences-1, 0)))
	for k := range a.Count {
		id := ghsaID(k)
		affected := []string{names[k%len(names)]}
		if k < second && len(names) > 1 {
			affected = append(affected, names[(k+1+len(names)/2)%len(names)])
		}
		severity := severities[k%len(severities)]
		title := fmt.Sprintf("Generated advisory %d allows a crafted input to exhaust memory", k)
		for _, name := range affected {
			via[name] = append(via[name], map[string]any{"source": 5000 + k, "name": name, "title": title,
				"url": "https://github.com/advisories/" + id, "severity": severity, "range": "<1.5.0"})
		}
		f.OSV[id] = osvRecord(k, id, title, affected, a.References)
	}
	return via
}

// osvRecord is advisory k's OSV record: a description with an Impact heading, one CVE alias,
// a CVSS vector, a CWE, the affected packages fixed at 1.5.0, and references of every kind,
// generic web pages first and fix-shaped URLs among them.
func osvRecord(k int, id, title string, affected []string, references int) []byte {
	var packages []any
	for _, name := range affected {
		packages = append(packages, map[string]any{"package": map[string]string{"ecosystem": "npm", "name": name},
			"ranges": []any{map[string]any{"type": "SEMVER", "events": []any{map[string]string{"introduced": "0"}, map[string]string{"fixed": "1.5.0"}}}}})
	}
	cve := fmt.Sprintf("CVE-2099-%04d", 1000+k)
	repo := fmt.Sprintf("https://github.com/zz-generated/package-%d", k%40)
	var refs []any
	add := func(kind, url string) {
		if len(refs) < references {
			refs = append(refs, map[string]string{"type": kind, "url": url})
		}
	}
	add("ADVISORY", "https://github.com/advisories/"+id)
	add("ADVISORY", "https://nvd.nist.gov/vuln/detail/"+cve)
	for n := 0; len(refs) < references-6; n++ {
		add("WEB", fmt.Sprintf("https://example.org/zz-generated/%d/discussion-%d", k, n))
	}
	add("WEB", fmt.Sprintf("%s/commit/%040x", repo, 0xabc000+k))
	add("WEB", fmt.Sprintf("%s/pull/%d", repo, 100+k))
	add("WEB", fmt.Sprintf("%s/releases/tag/v1.5.0", repo))
	add("WEB", fmt.Sprintf("%s/compare/v1.4.0...v1.5.0", repo))
	add("PACKAGE", repo)
	add("WEB", fmt.Sprintf("%s/security/advisories/%s", repo, id))
	details := "### Impact\n" + title + " when the parser receives deeply nested input. " +
		"Applications that pass untrusted data to the parse function are affected, and a single request can stall the process for several seconds. " +
		"The issue was introduced in 1.0.0.\n\n### Patches\nUpgrade to 1.5.0 or later.\n\n### Workarounds\nLimit the input size before parsing. " +
		strings.Repeat("Further background on the parser design follows. ", 6)
	return mustJSON(map[string]any{"id": id, "summary": title, "details": details, "aliases": []string{cve},
		"modified": "2026-01-01T00:00:00Z", "published": "2026-01-01T00:00:00Z", "schema_version": "1.6.0",
		"severity":          []any{map[string]string{"type": "CVSS_V3", "score": "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:N/I:N/A:H"}},
		"database_specific": map[string]any{"cwe_ids": []string{"CWE-400"}, "severity": strings.ToUpper(severities[k%len(severities)])},
		"affected":          packages, "references": refs})
}

// Advisories serves the generated OSV records as api.osv.dev does and answers 404 for anything
// else.
func (f Fixture) Advisories() http.RoundTripper { return osvService(f.OSV) }

type osvService map[string][]byte

func (s osvService) RoundTrip(req *http.Request) (*http.Response, error) {
	id := strings.TrimPrefix(req.URL.Path, "/v1/vulns/")
	if body, ok := s[id]; ok && req.URL.Host == "api.osv.dev" {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}},
			Body: io.NopCloser(bytes.NewReader(body)), Request: req}, nil
	}
	return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody, Request: req}, nil
}
