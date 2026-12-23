package report

import (
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// maxAdvisoryLinks is the most links an advisory block shows.
const maxAdvisoryLinks = 5

// adviceLink is one link of an advisory block.
type adviceLink struct{ Label, URL string }

// Rule: fix links are chosen by URL shape before reference type, in this order of kind,
// because stored advisory database references carry no fix type and NVD Patch tags also sit on
// vendor bulletins.
var fixShapes = []struct {
	label string
	shape *regexp.Regexp
}{
	{"Commit", regexp.MustCompile(`/(?:-/)?commits?/[0-9a-fA-F]{7,40}(?:[/?#.]|$)`)},
	{"Pull request", regexp.MustCompile(`/(?:-/)?(?:pull|pulls|merge_requests)/[0-9]+(?:[/?#]|$)`)},
	{"Release", regexp.MustCompile(`/releases/tag/|/(?:-/)?tags/[^/]+$`)},
	{"Compare", regexp.MustCompile(`/(?:-/)?compare/`)},
	{"Patch", regexp.MustCompile(`\.(?:patch|diff)(?:[?#]|$)`)},
}

// fixShape is the kind of a fix-shaped URL, or -1.
func fixShape(url string) int {
	for i, s := range fixShapes {
		if s.shape.MatchString(url) {
			return i
		}
	}
	return -1
}

// fixTyped reports whether a reference is typed or tagged as a fix, patch or release.
func fixTyped(r model.Reference) bool {
	for _, word := range append([]string{r.Type}, r.Tags...) {
		w := strings.ToLower(word)
		if strings.Contains(w, "fix") || strings.Contains(w, "patch") || strings.Contains(w, "release") {
			return true
		}
	}
	return false
}

// advisoryLinks chooses at most five links: the advisory database record, the NVD record of
// each CVE (at most two), fix-shaped URLs by kind in source order (advisory database first,
// then NVD), then references typed or tagged as a fix, patch or release.
func advisoryLinks(a model.Advisory, cves []string) []adviceLink {
	var links []adviceLink
	seen := map[string]bool{}
	add := func(label, url string) {
		if len(links) < maxAdvisoryLinks && model.AdvisoryURL(url) != "" && !seen[url] {
			seen[url] = true
			links = append(links, adviceLink{Label: label, URL: url})
		}
	}
	if a.Source == model.SourcePublisher {
		// GitHub's database can lack it.
		add("Publisher's advisory", a.URL)
	} else {
		add("Advisory database record", advisoryRecordURL(a))
	}
	for i, cve := range cves {
		if i == 2 {
			break
		}
		add("NVD "+cve, model.NVDURL(cve))
	}
	var refs []model.Reference
	if e := a.Enrichment; e != nil {
		if e.OSV != nil {
			refs = append(refs, e.OSV.References...)
		}
		for _, n := range e.NVD {
			refs = append(refs, n.References...)
		}
	}
	for kind := range fixShapes {
		for _, r := range refs {
			if fixShape(r.URL) == kind {
				add(fixShapes[kind].label, r.URL)
			}
		}
	}
	for _, r := range refs {
		if fixTyped(r) {
			add("Fix reference", r.URL)
		}
	}
	return links
}

// advisoryRecordURL is the advisory database's page for the advisory: the GitHub advisory for
// a GHSA ID, else the tool's advisory link when it is not an NVD page, else the OSV page.
func advisoryRecordURL(a model.Advisory) string {
	id := a.ID()
	if strings.HasPrefix(id, "GHSA-") {
		return "https://github.com/advisories/" + id
	}
	if url := model.AdvisoryURL(a.URL); url != "" && !slices.ContainsFunc(a.IDs, func(id string) bool { return model.NVDURL(id) == url }) {
		return url
	}
	if a.Enrichment != nil && a.Enrichment.OSV != nil && a.Enrichment.OSV.ID != "" {
		return "https://osv.dev/vulnerability/" + a.Enrichment.OSV.ID
	}
	return ""
}

// advisoryCVEs lists the advisory's CVE IDs in alias order: its own IDs, the aliases, then the
// CVEs the enrichment looked up.
func advisoryCVEs(a model.Advisory) []string {
	var cves []string
	ids := slices.Clone(a.IDs)
	if a.Enrichment != nil {
		ids = append(ids, a.Enrichment.Aliases...)
		for _, c := range a.Enrichment.CVEStatus {
			ids = append(ids, c.CVE)
		}
		for _, n := range a.Enrichment.NVD {
			ids = append(ids, n.CVE)
		}
	}
	for _, id := range ids {
		if model.NVDURL(id) != "" && !slices.Contains(cves, id) {
			cves = append(cves, id)
		}
	}
	return cves
}
