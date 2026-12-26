package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

// TestSharedCodePlaceIDs scans one tree twice and then after an edit to the
// file that holds its places: the IDs are equal across the two scans and all
// differ after the edit, since an ID contains the file digest.
func TestSharedCodePlaceIDs(t *testing.T) {
	ids := func(raw []byte) []string {
		saved, err := analysis.ReadSaved(raw)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, p := range saved.SharedCode.Places {
			out = append(out, p.ID)
		}
		slices.Sort(out)
		return out
	}
	first, _ := scanSharedCodeFixture(t, "js", "sql,xss")
	second, _ := scanSharedCodeFixture(t, "js", "sql,xss")
	a, b := ids(first), ids(second)
	if len(a) == 0 || !slices.Equal(a, b) {
		t.Fatalf("place IDs differ across two scans: %v %v", a, b)
	}
	edited := filepath.Join(t.TempDir(), "js")
	copyTree(t, filepath.Join(sharedFixtureRoot, "js"), edited)
	store := filepath.Join(edited, "lib", "store.js")
	source, err := os.ReadFile(store)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store, append(source, []byte("// edited\n")...), 0o600); err != nil {
		t.Fatal(err)
	}
	old := sharedFixtureRoot
	sharedFixtureRoot = filepath.Dir(edited)
	t.Cleanup(func() { sharedFixtureRoot = old })
	third, _ := scanSharedCodeFixture(t, "js", "sql,xss")
	c := ids(third)
	if len(c) != len(a) {
		t.Fatalf("places after the edit: %v", c)
	}
	for _, id := range c {
		if slices.Contains(a, id) {
			t.Fatalf("place %s kept its ID after an edit to its file", id)
		}
	}
}

// TestSharedCodeExportPaths checks each path that runs Enrich: the text
// output and the HTML of a report built in memory without presentation. HTML
// of a saved report without the list reads it as written: the page says that
// the build did not record the list. A file without presentation 7 asks for a
// rescan.
func TestSharedCodeExportPaths(t *testing.T) {
	raw, err := os.ReadFile("testdata/shared-code-capture/rule3/js/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	var report map[string]any
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	delete(report, "shared_code")
	older, _ := json.Marshal(report)
	dir := t.TempDir()
	olderPath := filepath.Join(dir, "older.json")
	if err := os.WriteFile(olderPath, older, 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"--export-html", olderPath}, &out, &errOut); code != exitOK {
		t.Fatalf("export-html exit %d: %s", code, errOut.String())
	}
	// The cards come from the records; the facts list is not recorded.
	if html := out.String(); !strings.Contains(html, `class="part shared-code"`) || !strings.Contains(html, "Functions an input passes through and wrappers are not recorded by the build that wrote this report.") {
		t.Fatal("native HTML of an older report")
	}
	report["presentation_version"] = 0.0
	delete(report, "findings")
	unpresented, _ := json.Marshal(report)
	unpresentedPath := filepath.Join(dir, "presentation0.json")
	if err := os.WriteFile(unpresentedPath, unpresented, 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"--export-html", unpresentedPath}, &out, &errOut); code != exitError || out.Len() != 0 ||
		errOut.String() != "scan: "+(&analysis.OtherVersionError{Field: "presentation_version", Found: "0", Want: "7"}).Error()+"\n" {
		t.Fatalf("export-html exit %d: %s", code, errOut.String())
	}
	saved, err := analysis.ReadSaved(older)
	if err != nil {
		t.Fatal(err)
	}
	reportpkg.Text(io.Discard, saved)
	if saved.SharedCode == nil || len(saved.SharedCode.Places) != 3 {
		t.Fatal("text output did not compute the list")
	}
	// Two operations on cards; the function the input passes through is a
	// fact computed from the records.
	saved, _ = analysis.ReadSaved(older)
	saved.PresentationVersion, saved.Findings = 0, nil
	out.Reset()
	if err := reportpkg.HTML(&out, saved); err != nil || !strings.Contains(out.String(), `data-shared-code-places="2"`) || !strings.Contains(out.String(), `id="shared-facts"`) {
		t.Fatalf("HTML of a report without presentation lacks the computed section: %v", err)
	}
}

// TestSARIFSharedCode carries each result's places as related locations, at
// most five in saved order, and on the run the rule version, the place count
// by role and the counts of cards and included pages.
func TestSARIFSharedCode(t *testing.T) {
	saved, err := analysis.ReadSaved(func() []byte {
		raw, err := os.ReadFile("testdata/shared-code-capture/rule3/js/findings.json")
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}())
	if err != nil {
		t.Fatal(err)
	}
	places := map[string][]analysis.SharedPlace{}
	for _, p := range saved.SharedCode.Places {
		for _, e := range p.Entries {
			for _, id := range e.UseIDs {
				places[id] = append(places[id], p)
			}
		}
	}
	sarif := reportpkg.SARIF(saved)
	encoded, _ := json.Marshal(sarif)
	var decoded struct {
		Runs []struct {
			Results []struct {
				Properties       map[string]json.RawMessage `json:"properties"`
				RelatedLocations []struct {
					ID      int `json:"id"`
					Message struct {
						Text string `json:"text"`
					} `json:"message"`
					Properties map[string]string `json:"properties"`
				} `json:"relatedLocations"`
			} `json:"results"`
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, result := range decoded.Runs[0].Results {
		var use string
		_ = json.Unmarshal(result.Properties["scan.useId"], &use)
		var got []string
		for _, loc := range result.RelatedLocations {
			if id := loc.Properties["scan.sharedPlaceId"]; id != "" {
				got = append(got, id+" "+loc.Message.Text)
			}
		}
		var want []string
		for _, p := range places[use] {
			want = append(want, fmt.Sprintf("%s Shared code: %s, reached by %d entries, vulnerable=%d exposed=%d poor-practice=%d", p.ID,
				map[string]string{"operation": "operation", "value_step": "function the input passes through"}[p.Role], p.Counts.Entries, p.Counts.Vulnerable, p.Counts.Exposed, p.Counts.PoorPractice))
		}
		if !slices.Equal(got, want) {
			t.Fatalf("use %s related places %v, want %v", use, got, want)
		}
		seen += len(got)
	}
	if seen == 0 || string(decoded.Runs[0].Properties["zazzles_shared_code"]) != `{"counts":{"cards":2,"included_pages":0},"places":{"operation":2,"value_step":1,"wrapper":0},"version":5}` {
		t.Fatalf("run property %s, related %d", decoded.Runs[0].Properties["zazzles_shared_code"], seen)
	}
}

// TestScanConsoleSharedCode prints the shared code line after the judgment
// line for a fixture with places and for one without.
func TestScanConsoleSharedCode(t *testing.T) {
	_, stderr := scanSharedCodeFixture(t, "js", "sql,xss", "--run-manifest")
	// The two operations are two cards with a Review problem each; the two
	// findings are the entries' own, reached through the listed function.
	const want = "scan: shared code and middleware: 2 places on 2 cards, each card reached by 2+ entries, hold 2 problems to check (vulnerable=0 exposed=0 poor-practice=0 review=2); " +
		"problems to check in all 4 (settings 0, single entries 2); 1 function the input passes through and 0 wrappers listed as facts; other functions or classes recorded as facts: 0; " +
		"analyzer families selected, unjudged records counted with their unjudged status; see Shared code and middleware in findings.html\n"
	judgment := strings.Index(stderr, "scan: judgment ")
	line := strings.Index(stderr, want)
	if judgment < 0 || line < judgment {
		t.Fatalf("stderr:\n%s", stderr)
	}
	// A run of one route counts places within that route only and says so.
	_, scoped := scanSharedCodeFixture(t, "js", "sql,xss", "--route", "/one")
	if !strings.Contains(scoped, "; counted within the selected entries only, shared use outside them is not shown;") ||
		strings.Contains(scoped, "value step") {
		t.Fatalf("stderr of a scoped run:\n%s", scoped)
	}
	raw, stderr := scanSharedCodeFiles(t, map[string]string{"server.js": `const express=require('express');const app=express();
app.get('/ok',(req,res)=>{res.end('ok')});`}, "sql", "--run-manifest")
	saved, err := analysis.ReadSaved(raw)
	if err != nil || len(saved.SharedCode.Places) != 0 {
		t.Fatalf("zero-place fixture: %v", err)
	}
	if !regexp.MustCompile(`scan: shared code and middleware: 0 problems to check \(vulnerable=0 exposed=0 poor-practice=0 review=0\); ` +
		`problems to check in all \d+ \(settings 0, single entries \d+\); 0 functions the input passes through and 0 wrappers listed as facts; other functions or classes recorded as facts: 0; ` +
		`analyzer families selected, unjudged records counted with their unjudged status; see Shared code and middleware in findings.html\n`).MatchString(stderr) {
		t.Fatalf("stderr without places:\n%s", stderr)
	}
}

// ruleTwoForm rewrites a report of this build into the form a build of
// rule 2 wrote: version 2 and, for each place, the one combined count of
// findings and of entries with a finding in place of the counts of rule 3.
// It fails when the report has no shared place, so each use tests a report
// with rule 2's own count names.
func ruleTwoForm(t *testing.T, raw []byte) []byte {
	t.Helper()
	var doc map[string]any
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := d.Decode(&doc); err != nil {
		t.Fatal(err)
	}
	shared := doc["shared_code"].(map[string]any)
	shared["version"] = 2
	places := shared["places"].([]any)
	if len(places) == 0 {
		t.Fatal("the report has no shared place")
	}
	for _, p := range places {
		c := p.(map[string]any)["counts"].(map[string]any)
		findings := 0
		for _, key := range []string{"vulnerable", "exposed", "poor_practice"} {
			n, err := strconv.Atoi(c[key].(json.Number).String())
			if err != nil {
				t.Fatal(err)
			}
			findings += n
			delete(c, key)
		}
		c["findings"], c["entries_with_finding"] = findings, c["entries_to_repair"]
		delete(c, "entries_to_repair")
	}
	return must(json.Marshal(doc))
}

// otherRuleReports are reports of another shared code rule made from a rule 3
// report: the rule number alone changed to 1, 2 and 99, and the form a build
// of rule 2 really wrote, with its own count names.
func otherRuleReports(t *testing.T, raw []byte) []struct {
	name    string
	version int
	data    []byte
} {
	t.Helper()
	renumber := func(version int) []byte {
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		doc["shared_code"].(map[string]any)["version"] = version
		return must(json.Marshal(doc))
	}
	return []struct {
		name    string
		version int
		data    []byte
	}{
		{"rule 1", 1, renumber(1)},
		{"rule 2", 2, renumber(2)},
		{"rule 99", 99, renumber(99)},
		{"rule 2 with its own counts", 2, ruleTwoForm(t, raw)},
	}
}

// TestCardOtherRuleExport: the page and SARIF exports of a report of another
// shared code rule, the cards capture under rule 1, 2 or 99 and in the form
// rule 2 wrote, write nothing and give the one message that names the rule
// and asks for a rescan.
func TestCardOtherRuleExport(t *testing.T) {
	for _, tc := range otherRuleReports(t, must(os.ReadFile(sharedCardsCapture))) {
		path := filepath.Join(t.TempDir(), "other.json")
		if err := os.WriteFile(path, tc.data, 0o600); err != nil {
			t.Fatal(err)
		}
		for _, flag := range []string{"--export-html", "--export-sarif"} {
			var out, errOut bytes.Buffer
			code := run([]string{flag, path}, &out, &errOut)
			want := (&analysis.OtherRuleError{Version: tc.version, Want: analysis.SharedCodeRuleVersion}).Error()
			if code != exitError || out.Len() > 0 || errOut.String() != "scan: "+want+"\n" {
				t.Errorf("%s of %s: exit %d, %d bytes, %q", flag, tc.name, code, out.Len(), errOut.String())
			}
		}
	}
}

// TestCardNoRuleNumber: shared code without a version is a report of another
// rule, as a report without schema_version is one of another version, and
// gets the rescan message; a version that is null is malformed and gets none.
// The Agent's reader decides both the same way (the card corpus).
func TestCardNoRuleNumber(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(shared map[string]any)
		want string
	}{
		{"no version", func(s map[string]any) { delete(s, "version") },
			(&analysis.OtherRuleError{Want: analysis.SharedCodeRuleVersion, NoRule: true}).Error()},
		{"null version", func(s map[string]any) { s["version"] = nil }, "shared_code.version: expected integer version"},
	} {
		var doc map[string]any
		if err := json.Unmarshal(must(os.ReadFile(sharedCardsCapture)), &doc); err != nil {
			t.Fatal(err)
		}
		tc.edit(doc["shared_code"].(map[string]any))
		path := filepath.Join(t.TempDir(), "other.json")
		if err := os.WriteFile(path, must(json.Marshal(doc)), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, flag := range []string{"--export-html", "--export-sarif"} {
			var out, errOut bytes.Buffer
			if code := run([]string{flag, path}, &out, &errOut); code != exitError || out.Len() > 0 || errOut.String() != "scan: "+tc.want+"\n" {
				t.Errorf("%s of %s: exit %d, %d bytes, %q", flag, tc.name, code, out.Len(), errOut.String())
			}
		}
	}
}

// TestCardOtherRuleValidateRun: --validate-run of a run whose shared code was
// saved under another rule, the form rule 2 wrote included, exits 1 with the
// one message of the exports, as do --export-html with the run's manifest and
// --export-sarif; the unchanged run validates.
func TestCardOtherRuleValidateRun(t *testing.T) {
	t.Setenv("SCAN_FINDINGS_DIR", "")
	t.Setenv("JUDGE_SKIP_FAMILY", "")
	t.Setenv("JUDGE_ONLY_FAMILY", "")
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	copyTree(t, filepath.Join(sharedFixtureRoot, "cards"), filepath.Join(parent, "app"))
	t.Chdir(parent)
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	if code := run([]string{"--analyze", "--output-dir", dir, "--run-manifest", "app"}, &out, &errOut); code != exitOK {
		t.Fatalf("scan: exit %d: %s", code, errOut.String())
	}
	found, _ := filepath.Glob(filepath.Join(dir, "*", "run-*"))
	if len(found) != 1 {
		t.Fatalf("bundles: %v", found)
	}
	bundle := found[0]
	findingsPath, manifestPath := filepath.Join(bundle, analysis.RunFindingsName), filepath.Join(bundle, analysis.RunManifestName)
	original, manifestRaw := must(os.ReadFile(findingsPath)), must(os.ReadFile(manifestPath))
	out.Reset()
	errOut.Reset()
	if code := run([]string{"--validate-run", bundle}, &out, &errOut); code != exitOK {
		t.Fatalf("rule 3 run: exit %d: %s", code, errOut.String())
	}
	for _, tc := range otherRuleReports(t, original) {
		var m analysis.RunManifest
		if err := json.Unmarshal(manifestRaw, &m); err != nil {
			t.Fatal(err)
		}
		m.Artifact.Bytes = int64(len(tc.data))
		m.Artifact.SHA256 = fmt.Sprintf("%x", sha256.Sum256(tc.data))
		receipt, err := analysis.RunCanonicalJSON(m)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(findingsPath, tc.data, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(manifestPath, receipt, 0o600); err != nil {
			t.Fatal(err)
		}
		want := "scan: " + (&analysis.OtherRuleError{Version: tc.version, Want: analysis.SharedCodeRuleVersion}).Error() + "\n"
		for _, args := range [][]string{{"--validate-run", bundle}, {"--export-html", findingsPath, "--run-manifest-file", manifestPath}, {"--export-sarif", findingsPath}} {
			out.Reset()
			errOut.Reset()
			if code := run(args, &out, &errOut); code != exitError || out.Len() > 0 || errOut.String() != want {
				t.Errorf("%v of %s: exit %d, %d bytes, %q", args, tc.name, code, out.Len(), errOut.String())
			}
		}
	}
}

func must(data []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return data
}

// TestExposureExport checks that the exported page of a saved report counts
// its records as the file does, read without a script. A published sample
// keeps its own statuses and its own saved words; the same report with two of
// its confirmed records saved as exposures shows six results.
func TestExposureExport(t *testing.T) {
	older := must(os.ReadFile("../testdata/saved-reports/juice-shop/findings.json"))
	var doc map[string]any
	if err := json.Unmarshal(older, &doc); err != nil {
		t.Fatal(err)
	}
	exposed := 0
	for _, v := range doc["findings"].([]any) {
		if f := v.(map[string]any); f["status"] == "confirmed_vulnerability" && exposed < 2 {
			f["status"] = "confirmed_data_exposure"
			exposed++
		}
	}
	path := filepath.Join(t.TempDir(), "six.json")
	if err := os.WriteFile(path, must(json.Marshal(doc)), 0o600); err != nil {
		t.Fatal(err)
	}
	count := regexp.MustCompile(`data-record-count="([a-z_]+)">(\d+) ([A-Za-z ]+)</span>`)
	for name, tc := range map[string]struct {
		path    string
		exposed int
	}{"published sample": {"../testdata/saved-reports/juice-shop/findings.json", 0}, "six results": {path, 2}} {
		var saved struct {
			Findings []struct {
				RecordType string `json:"record_type"`
				Status     string `json:"status"`
			} `json:"findings"`
		}
		if err := json.Unmarshal(must(os.ReadFile(tc.path)), &saved); err != nil {
			t.Fatal(err)
		}
		want := map[string]int{}
		for _, f := range saved.Findings {
			want[scanmeaning.OutcomeOf(f.RecordType, f.Status).Key()]++
		}
		var out, errOut bytes.Buffer
		if code := run([]string{"--export-html", tc.path}, &out, &errOut); code != exitOK {
			t.Fatalf("%s: exit %d: %s", name, code, errOut.String())
		}
		page := regexp.MustCompile(`(?s)<script>.*?</script>`).ReplaceAllString(out.String(), "")
		if !strings.Contains(page, fmt.Sprintf(`data-record-total="%d"`, len(saved.Findings))) {
			t.Errorf("%s: the page does not count %d records", name, len(saved.Findings))
		}
		counts := count.FindAllStringSubmatch(page, -1)
		if len(counts) != 6 || want["exposed"] != tc.exposed {
			t.Fatalf("%s: %d counts, saved %v", name, len(counts), want)
		}
		for i, o := range scanmeaning.Outcomes() {
			if c := counts[i]; c[1] != o.Key() || c[2] != fmt.Sprint(want[o.Key()]) || c[3] != o.Column() {
				t.Errorf("%s: the page counts %q, the file has %d %s", name, c, want[o.Key()], o.Column())
			}
		}
		// The type list is saved text: a report of an earlier build keeps it.
		if !strings.Contains(page, "A confirmed record is a static source judgment") {
			t.Errorf("%s: the saved words of a type were rewritten", name)
		}
	}
}
