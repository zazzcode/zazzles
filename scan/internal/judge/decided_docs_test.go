package judge

import (
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const (
	resultsDoc        = "docs/scan/interpreting-results.md"
	decidedAnchor     = "how-a-result-is-decided"
	decidedAnchorLine = `<a id="` + decidedAnchor + `"></a>`
)

// decidedDocs are the files these tests read, by module path. Each path is a
// complete literal, so test selection knows which documents select this package.
var decidedDocs = map[string]string{
	resultsDoc: "../../../docs/scan/interpreting-results.md",
	"docs/scan/analysis/database-injection.md": "../../../docs/scan/analysis/database-injection.md",
	"README.md":                    "../../../README.md",
	"docs/scan/decision-models.md": "../../../docs/scan/decision-models.md",
	"docs/scan/detection-capabilities/nosql-injection.md": "../../../docs/scan/detection-capabilities/nosql-injection.md",
	"docs/scan/detection-capabilities/sql-injection.md":   "../../../docs/scan/detection-capabilities/sql-injection.md",
	"docs/agent/code-scan-evidence.md":                    "../../../docs/agent/code-scan-evidence.md",
}

var (
	docLink     = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	docNumber   = regexp.MustCompile(`\b0\.\d+\b`)
	docPercent  = regexp.MustCompile(`(?i)\b\d+(\.\d+)? ?(%|percent)`)
	docAnchorID = regexp.MustCompile(`<a id="([^"]+)"></a>`)
	docHeading  = regexp.MustCompile(`(?m)^#{1,6} +(.+)$`)
	slugDrop    = regexp.MustCompile(`[^a-z0-9 _-]`)
)

func readDoc(t *testing.T, rel string) string {
	t.Helper()
	file, ok := decidedDocs[rel]
	if !ok {
		t.Fatalf("%s is not in decidedDocs", rel)
	}
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// decidedSection is the "How Code Scan decides a result" section, up to the
// next second-level heading.
func decidedSection(t *testing.T) string {
	t.Helper()
	_, section, ok := strings.Cut(readDoc(t, resultsDoc), decidedAnchorLine)
	if !ok {
		t.Fatalf("%s has no %s", resultsDoc, decidedAnchorLine)
	}
	section, _, _ = strings.Cut(section, "\n## ")
	return section
}

// The limit the user documentation states for Protected is the one the two
// database policies apply. The only other figures in the section are the
// measured wrong answer it cites as the reason for the limit, and the two limits
// for the origin of a function's values.
func TestDecidedDocsStateProtectedFloor(t *testing.T) {
	floor := strconv.FormatFloat(documentProtectedFloor, 'f', -1, 64)
	section := decidedSection(t)
	for _, phrase := range []string{"probability below " + floor, "probability of " + floor + " or more", "So " + floor + " is not a guarantee"} {
		if !strings.Contains(strings.Join(strings.Fields(section), " "), phrase) {
			t.Errorf("%s omits %q", resultsDoc, phrase)
		}
	}
	if n := docPercent.FindString(section); n != "" {
		t.Errorf("%s states %q; the limit is a probability, written as %s", resultsDoc, n, floor)
	}
	origin := strconv.FormatFloat(originFloor, 'f', 2, 64)
	ceiling := strconv.FormatFloat(originOutsideCeiling, 'f', 2, 64)
	if flat := strings.Join(strings.Fields(section), " "); !strings.Contains(flat, "Below "+origin) || !strings.Contains(flat, "above "+ceiling) {
		t.Errorf("%s omits the limits %s and %s for the origin of a function's values", resultsDoc, origin, ceiling)
	}
	for _, n := range docNumber.FindAllString(section, -1) {
		if n != floor && n != origin && n != ceiling && n != "0.98" {
			t.Errorf("%s states %s, which is not the Protected limit %s", resultsDoc, n, floor)
		}
	}
	guide := strings.Join(strings.Fields(readDoc(t, "docs/scan/analysis/database-injection.md")), " ")
	for _, phrase := range []string{"`data_only` at a probability of " + floor + " or more", "`data_only` at " + floor + " or more"} {
		if !strings.Contains(guide, phrase) {
			t.Errorf("database-injection.md omits %q", phrase)
		}
	}
}

func headingSlug(text string) string {
	text = strings.ToLower(strings.TrimSpace(text))
	text = strings.NewReplacer("`", "", "*", "").Replace(text)
	return strings.ReplaceAll(slugDrop.ReplaceAllString(text, ""), " ", "-")
}

func docAnchors(text string) map[string]bool {
	out := map[string]bool{}
	for _, m := range docAnchorID.FindAllStringSubmatch(text, -1) {
		out[m[1]] = true
	}
	for _, m := range docHeading.FindAllStringSubmatch(text, -1) {
		out[headingSlug(m[1])] = true
	}
	return out
}

// Every link to the new section resolves to the anchor on the results page,
// every same-page link there resolves, and each page that explains a result
// or its database checks links the section.
func TestDecidedDocsLinksResolve(t *testing.T) {
	results := readDoc(t, resultsDoc)
	anchors := docAnchors(results)
	for _, m := range docLink.FindAllStringSubmatch(results, -1) {
		if anchor, ok := strings.CutPrefix(m[1], "#"); ok && !anchors[anchor] {
			t.Errorf("%s: link %s has no anchor", resultsDoc, m[1])
		}
	}
	for rel := range decidedDocs {
		dir := rel[:strings.LastIndex(rel, "/")+1]
		linked := false
		for _, m := range docLink.FindAllStringSubmatch(readDoc(t, rel), -1) {
			target, ok := strings.CutSuffix(m[1], "#"+decidedAnchor)
			if !ok {
				continue
			}
			linked = true
			if target != "" {
				target = path.Clean(dir + target)
			} else {
				target = rel
			}
			if target != resultsDoc {
				t.Errorf("%s: link %s leads to %s, not %s", rel, m[1], target, resultsDoc)
			}
		}
		if !linked && rel != "docs/scan/analysis/database-injection.md" {
			t.Errorf("%s does not link #%s", rel, decidedAnchor)
		}
	}
}
