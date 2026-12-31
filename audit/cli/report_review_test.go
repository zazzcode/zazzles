package cli

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
)

// Tests for the independent review of 09 (section 13).

// R1: a run whose advisory sources were not fetched marks them as limiting trust.
func TestReportMarksSourcesNotFetched(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	out := filepath.Join(dir, "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out)
	doc := reportDoc(t, out)
	m := regexp.MustCompile(`(?s)<dt>Advisory sources</dt><dd>(.*?)</dd>`).FindStringSubmatch(doc)
	if m == nil || !strings.Contains(m[1], "not fetched") || !strings.Contains(m[1], "Coverage gap") {
		t.Fatalf("advisory sources condition: %v", m)
	}
}

// P5: stored records whose residual line IDs differ from the placement show no copies; the page says so.
func TestReportResidualIDMismatch(t *testing.T) {
	parallel(t)
	out := copyBundle(t, queryTwoControllers(t))
	records := storedDependencyRecords(t, out)
	renamed := ""
	for i := range records {
		if len(records[i].Residual) > 0 {
			records[i].Residual[0].ID += "-old"
			renamed = records[i].Residual[0].ID
			break
		}
	}
	if renamed == "" {
		t.Fatal("the fixture has no residual entry")
	}
	data, err := depdigest.Encode(records)
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(out, dependenciesName), data)
	m := runManifest(t, out)
	m.Dependencies.SHA256 = digest(data)
	if err := writeRunManifest(out, m); err != nil {
		t.Fatal(err)
	}
	expect(t, 0, testEnv(), "report", "--out", out)
	expectNoCopies(t, reportDoc(t, out))
}

// S5: the first screen's text is in the static markup and in no script element; a mutation that
// moves it into a script fails this.
func TestFirstScreenTextIsStatic(t *testing.T) {
	parallel(t)
	out := queryTwoControllers(t)
	doc := reportDoc(t, out)
	s := screenOffsets(t, doc)
	scripts := strings.Join(scriptBlock.FindAllString(doc, -1), "")
	static := scriptBlock.ReplaceAllString(doc[s.verdict:s.end], "")
	const verdict = "5 affected copies in 1 project: 4 production, 1 development."
	if !strings.Contains(string(get(t, filepath.Join(out, digestName))), verdict) || !strings.Contains(static, verdict) || strings.Contains(scripts, verdict) {
		t.Fatalf("the verdict %q is in a script or missing from the static first screen", verdict)
	}
	for _, r := range storedDependencyRecords(t, out) {
		if strings.Contains(scripts, r.ID) {
			t.Fatalf("row %s is in a script", r.ID)
		}
	}
}
