package judge

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const (
	repoRoot          = "../../.."
	resultsDoc        = "docs/scan/interpreting-results.md"
	decidedAnchor     = "how-a-result-is-decided"
	decidedAnchorLine = `<a id="` + decidedAnchor + `"></a>`
)

var (
	docLink     = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	docNumber   = regexp.MustCompile(`\b0\.\d+\b`)
	docAnchorID = regexp.MustCompile(`<a id="([^"]+)"></a>`)
	docHeading  = regexp.MustCompile(`(?m)^#{1,6} +(.+)$`)
	slugDrop    = regexp.MustCompile(`[^a-z0-9 _-]`)
)

func readDoc(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot, rel))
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
// database policies apply. The only other figure in the section is the
// measured wrong answer it cites as the reason for the limit.
func TestDecidedDocsStateProtectedFloor(t *testing.T) {
	floor := strconv.FormatFloat(documentProtectedFloor, 'f', -1, 64)
	section := decidedSection(t)
	for _, phrase := range []string{"probability below " + floor, "probability of " + floor + " or more", "So " + floor + " is not a guarantee"} {
		if !strings.Contains(strings.Join(strings.Fields(section), " "), phrase) {
			t.Errorf("%s omits %q", resultsDoc, phrase)
		}
	}
	for _, n := range docNumber.FindAllString(section, -1) {
		if n != floor && n != "0.98" {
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

// resolveLink reports why a relative link from file rel does not resolve, or "".
func resolveLink(t *testing.T, rel, link string) string {
	t.Helper()
	if strings.Contains(link, "://") || strings.HasPrefix(link, "mailto:") {
		return ""
	}
	target, anchor, _ := strings.Cut(link, "#")
	file := rel
	if target != "" {
		file = filepath.ToSlash(filepath.Join(filepath.Dir(rel), target))
	}
	b, err := os.ReadFile(filepath.Join(repoRoot, file))
	if err != nil {
		return "missing file " + file
	}
	if anchor != "" && !docAnchors(string(b))[anchor] {
		return "missing anchor " + file + "#" + anchor
	}
	return ""
}

// Every link on the results page resolves, and every link to the new section
// anywhere in the user documentation, the README or the installed guides does.
func TestDecidedDocsLinksResolve(t *testing.T) {
	for _, m := range docLink.FindAllStringSubmatch(readDoc(t, resultsDoc), -1) {
		if why := resolveLink(t, resultsDoc, m[1]); why != "" {
			t.Errorf("%s: link %s: %s", resultsDoc, m[1], why)
		}
	}
	files := []string{"README.md"}
	for _, dir := range []string{"docs", "agent/assets"} {
		err := filepath.WalkDir(filepath.Join(repoRoot, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
				return err
			}
			rel, err := filepath.Rel(repoRoot, path)
			files = append(files, filepath.ToSlash(rel))
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	linked := map[string]bool{}
	for _, rel := range files {
		for _, m := range docLink.FindAllStringSubmatch(readDoc(t, rel), -1) {
			if !strings.HasSuffix(m[1], "#"+decidedAnchor) {
				continue
			}
			linked[rel] = true
			if why := resolveLink(t, rel, m[1]); why != "" {
				t.Errorf("%s: link %s: %s", rel, m[1], why)
			}
		}
	}
	for _, rel := range []string{"README.md", resultsDoc, "docs/scan/decision-models.md", "docs/scan/detection-capabilities/nosql-injection.md",
		"docs/scan/detection-capabilities/sql-injection.md", "docs/agent/code-scan-evidence.md"} {
		if !linked[rel] {
			t.Errorf("%s does not link #%s", rel, decidedAnchor)
		}
	}
}
