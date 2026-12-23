package cli

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/judge"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

// sharedCodeStubClient answers the SQL statement questions for a local
// stub judge. A request whose source reads the shelf parameter is answered
// as data only, so that use is protected; one whose source holds
// cookie_name as vulnerable statement text; every other request as
// statement text. Other questions get unknown.
func sharedCodeStubClient(t *testing.T) func(string, string, string) (*judge.Client, error) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := new(bytes.Buffer)
		_, _ = raw.ReadFrom(r.Body)
		var body struct {
			Questions []struct {
				Name    string `json:"name"`
				Choices []struct {
					Value string `json:"value"`
				} `json:"choices"`
			} `json:"questions"`
		}
		_ = json.Unmarshal(raw.Bytes(), &body)
		control, injection := "statement_text", "unknown"
		switch {
		case strings.Contains(raw.String(), "cookie_name"):
			// The cards fixture: a cookie value reaches the query text.
			injection = "vulnerable"
		case strings.Contains(raw.String(), "shelf"):
			control, injection = "data_only", "protected"
		}
		values := map[string]string{"operation": "runs_sql", "request_control": control, "injection_protection": injection}
		answers := []map[string]any{}
		for _, q := range body.Questions {
			choice, ok := values[q.Name]
			if !ok {
				choice = "unknown"
				if strings.HasPrefix(q.Name, "resolve_") {
					choice = "cite_none"
				}
				if len(q.Choices) > 0 && !slices.ContainsFunc(q.Choices, func(c struct {
					Value string `json:"value"`
				}) bool {
					return c.Value == choice
				}) {
					choice = q.Choices[len(q.Choices)-1].Value
				}
			}
			answers = append(answers, map[string]any{"name": q.Name, "type": "choice", "choice": choice,
				"probabilities": []map[string]any{{"value": choice, "probability": 0.97}}, "confidence": 0.5})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"model": "fixture-model", "answers": answers})
	}))
	t.Cleanup(server.Close)
	return func(provider, model, key string) (*judge.Client, error) {
		c, err := judge.New(provider, model, "synthetic-key")
		if err == nil {
			c.UseEndpoint(server.URL, server.Client())
		}
		return c, err
	}
}

// sharedFixtureRoot is absolute, because a scan changes the working directory.
var sharedFixtureRoot, _ = filepath.Abs("testdata/shared-code")

// scanSharedCodeFixture copies a fixture tree of testdata/shared-code under
// the root label app, scans
// it with the local stub judge for the named families and returns the saved
// findings bytes and the scanner's standard error.
func scanSharedCodeFixture(t *testing.T, fixture, families string, extra ...string) ([]byte, string) {
	t.Helper()
	t.Setenv("SCAN_FINDINGS_DIR", "")
	t.Setenv("JUDGE_SKIP_FAMILY", "")
	t.Setenv("JUDGE_ONLY_FAMILY", "")
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	copyTree(t, filepath.Join(sharedFixtureRoot, fixture), filepath.Join(parent, "app"))
	t.Chdir(parent)
	old := newJudgeClient
	newJudgeClient = sharedCodeStubClient(t)
	t.Cleanup(func() { newJudgeClient = old })
	t.Setenv("OPENAI_API_KEY", "synthetic-key")
	outDir := t.TempDir()
	var out, errOut bytes.Buffer
	args := append([]string{"--analyze", "--judge", "openai", "--judge-model", "gpt-6-luna", "--only-family", families, "--output-dir", outDir}, extra...)
	if code := run(append(args, "app"), &out, &errOut); code != exitOK {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	var found []string
	_ = filepath.WalkDir(outDir, func(path string, d os.DirEntry, err error) error {
		if err == nil && d.Name() == "findings.json" {
			found = append(found, path)
		}
		return nil
	})
	if len(found) != 1 {
		t.Fatalf("findings files: %v", found)
	}
	raw, err := os.ReadFile(found[0])
	if err != nil {
		t.Fatal(err)
	}
	return raw, errOut.String()
}

func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, path)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o700)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(to, rel), data, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// sharedPlaceAt returns the place of a role whose location starts on a line
// of a file, or nil.
func sharedPlaceAt(s *analysis.SharedCodeReport, role, file string, line int) *analysis.SharedPlace {
	for i := range s.Places {
		p := &s.Places[i]
		if p.Role == role && p.Location.File == file && p.Location.StartLine == line {
			return p
		}
	}
	return nil
}

type sharedFixture struct {
	dir, families         string
	operationFile         string
	operationLine         int
	operationTitle        string
	stepFile              string
	stepLine              int
	stepTitle             string
	connectionFile        string
	connectionLine        int
	inputValidationPlaces int
}

var sharedFixtures = map[string]sharedFixture{
	"javascript": {dir: "js", families: "sql,xss", operationFile: "lib/store.js", operationLine: 9,
		operationTitle: "function findByName(name) {", stepFile: "lib/store.js", stepLine: 12, stepTitle: "function themeName(req) {",
		connectionFile: "lib/store.js", connectionLine: 4, inputValidationPlaces: 1},
	"python": {dir: "py", families: "sql,xss", operationFile: "store.py", operationLine: 11,
		operationTitle: "def find_by_name(name):", stepFile: "store.py", stepLine: 14, stepTitle: "def theme_name():",
		connectionFile: "store.py", connectionLine: 6, inputValidationPlaces: 1},
	"php": {dir: "php", families: "sql,xss", operationFile: "store.php", operationLine: 8,
		operationTitle: "function find_by_name($name) {", stepFile: "store.php", stepLine: 12, stepTitle: "function theme_name() {",
		connectionFile: "store.php", connectionLine: 2},
}

// TestSharedCodePlaces scans one synthetic application per language: two
// entries call a helper that runs a database call on their value and a third
// entry's use there is protected; a helper reads a cookie itself and returns
// it to two entries; a connection helper serves the database helper.
func TestSharedCodePlaces(t *testing.T) {
	for _, language := range []string{"javascript", "python", "php"} {
		t.Run(language, func(t *testing.T) {
			fx := sharedFixtures[language]
			raw, _ := scanSharedCodeFixture(t, fx.dir, fx.families)
			saved, err := analysis.ReadSaved(raw)
			if err != nil {
				t.Fatal(err)
			}
			s := saved.SharedCode
			if s == nil || s.Version != analysis.SharedCodeRuleVersion {
				t.Fatalf("shared code missing: %+v", s)
			}
			op := sharedPlaceAt(s, analysis.SharedRoleOperation, fx.operationFile, fx.operationLine)
			if op == nil {
				t.Fatalf("no operation place at %s:%d in %+v", fx.operationFile, fx.operationLine, s.Places)
			}
			if op.Title != fx.operationTitle || op.Counts.Entries != 3 || op.Counts.Protected != 1 || op.Counts.Review != 2 {
				t.Fatalf("operation place: %q %+v", op.Title, op.Counts)
			}
			for _, e := range op.Entries {
				if e.InputSourceHere != nil || len(e.UseIDs) != 1 {
					t.Fatalf("operation entry: %+v", e)
				}
			}
			step := sharedPlaceAt(s, analysis.SharedRoleValueStep, fx.stepFile, fx.stepLine)
			if step == nil || step.Title != fx.stepTitle || step.Counts.Entries != 2 || step.Counts.PoorPractice != 2 || step.Counts.EntriesToRepair != 2 || step.EvidenceKind != "helper_definition" {
				t.Fatalf("value step: %+v", step)
			}
			for _, e := range step.Entries {
				if e.InputSourceHere == nil || *e.InputSourceHere != analysis.InputSourceInside {
					t.Fatalf("value step entry: %+v", e)
				}
			}
			if sharedPlaceAt(s, analysis.SharedRoleValueStep, fx.connectionFile, fx.connectionLine) != nil {
				t.Fatal("the connection helper is listed as a value step")
			}
			validation := 0
			for _, p := range s.Places {
				switch {
				case p.ID == op.ID || p.ID == step.ID:
				case p.Role == analysis.SharedRoleOperation && slices.Equal(p.Entries[0].Statuses, []string{"needs_review"}):
					validation++
				default:
					t.Errorf("unexpected place %s %s:%d %q", p.Role, p.Location.File, p.Location.StartLine, p.Title)
				}
				if p.Role == analysis.SharedRoleWrapper || len(p.SiblingsWithout) != 0 {
					t.Errorf("wrapper or siblings in a fixture without wrappers: %+v", p)
				}
			}
			if validation != fx.inputValidationPlaces {
				t.Errorf("input-validation operation places: got %d, want %d", validation, fx.inputValidationPlaces)
			}
		})
	}
}

// entryByRoute returns the ID of the entry with a method and path.
func entryByRoute(t *testing.T, r *analysis.AnalysisReport, method, path string) string {
	t.Helper()
	for _, e := range r.Entries {
		if e.HTTP != nil && e.HTTP.Method == method && e.HTTP.Path == path {
			return e.ID
		}
	}
	t.Fatalf("no entry %s %s", method, path)
	return ""
}

// TestSharedCodeWrappers scans a Next.js application with two wrappers. Each
// wrapper place lists every entry that records it, with all uses of those
// entries, and the entries in their folders that record neither it nor the
// other wrapper. The Flask and plain PHP fixtures record no wrapper.
func TestSharedCodeWrappers(t *testing.T) {
	raw, _ := scanSharedCodeFixture(t, "next", "command")
	saved, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	s := saved.SharedCode
	endpoint := sharedPlaceAt(s, analysis.SharedRoleWrapper, "lib/endpoint.js", 1)
	guarded := sharedPlaceAt(s, analysis.SharedRoleWrapper, "lib/guarded.js", 1)
	if endpoint == nil || guarded == nil {
		t.Fatalf("wrapper places: %+v", s.Places)
	}
	itemsGet, itemsPost, itemsPut := entryByRoute(t, saved, "GET", "/api/items"), entryByRoute(t, saved, "POST", "/api/items"), entryByRoute(t, saved, "PUT", "/api/items")
	notesGet := entryByRoute(t, saved, "GET", "/api/notes")
	statusGet, statusPost := entryByRoute(t, saved, "GET", "/api/status"), entryByRoute(t, saved, "POST", "/api/status")
	sorted := func(ids ...string) []string { slices.Sort(ids); return ids }
	entryIDs := func(p *analysis.SharedPlace) []string {
		var out []string
		for _, e := range p.Entries {
			out = append(out, e.EntryID)
		}
		return out
	}
	if got := entryIDs(endpoint); !slices.Equal(got, sorted(itemsGet, notesGet)) {
		t.Fatalf("endpoint entries %v", got)
	}
	if got := entryIDs(guarded); !slices.Equal(got, sorted(itemsPut, statusGet)) {
		t.Fatalf("guarded entries %v", got)
	}
	var itemsUses []string
	for _, u := range saved.Uses {
		if u.EntryID == itemsGet {
			itemsUses = append(itemsUses, u.ID)
		}
	}
	slices.Sort(itemsUses)
	for _, e := range endpoint.Entries {
		switch e.EntryID {
		case itemsGet:
			if !slices.Equal(e.UseIDs, itemsUses) || len(itemsUses) == 0 {
				t.Fatalf("endpoint uses %v, want every use of the entry %v", e.UseIDs, itemsUses)
			}
		case notesGet:
			if len(e.UseIDs) != 0 || len(e.Statuses) != 0 {
				t.Fatalf("an entry without uses lists %+v", e)
			}
		}
		if e.InputSourceHere != nil {
			t.Fatalf("wrapper entry with input_source_here: %+v", e)
		}
	}
	status := map[string]string{}
	for _, f := range saved.Findings {
		status[f.UseID] = f.Status
	}
	if endpoint.Counts != analysis.SharedCountsOf(endpoint.Entries, status) || endpoint.Counts.Entries != 2 ||
		endpoint.Counts.Active()+endpoint.Counts.Protected+endpoint.Counts.NotApplicable != len(itemsUses) {
		t.Fatalf("endpoint counts %+v", endpoint.Counts)
	}
	// The PUT route records the other wrapper place and is not a sibling of
	// this one; the status routes are in another folder.
	if !slices.Equal(endpoint.SiblingsWithout, []string{itemsPost}) {
		t.Fatalf("endpoint siblings %v, want %v", endpoint.SiblingsWithout, itemsPost)
	}
	if !slices.Equal(guarded.SiblingsWithout, sorted(itemsPost, statusPost)) {
		t.Fatalf("guarded siblings %v", guarded.SiblingsWithout)
	}
	for _, p := range s.Places {
		if p.Role != analysis.SharedRoleWrapper && p.Role != analysis.SharedRoleOperation && p.Role != analysis.SharedRoleValueStep {
			t.Fatalf("unexpected role %q", p.Role)
		}
	}
	for _, language := range []string{"python", "php"} {
		fx := sharedFixtures[language]
		raw, _ := scanSharedCodeFixture(t, fx.dir, fx.families)
		saved, err := analysis.ReadSaved(raw)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range saved.SharedCode.Places {
			if p.Role == analysis.SharedRoleWrapper {
				t.Fatalf("%s: wrapper place %+v", language, p)
			}
		}
	}
}

var updateSharedCodeCapture = flag.Bool("update-shared-code-capture", false, "rewrite the pinned rule 3 shared code captures and the page pin")

// sharedCodeCaptures are judged reports of this scanner for the JavaScript,
// Python, PHP, Next.js, cards and hostile-text fixtures, pinned so that both
// saved-report readers and the Agent's packet read real scanner output with
// operation, value step and wrapper places, cards and an included page. They
// are written by rule 3, the only rule this build reads, under rule3/.
var sharedCodeCaptures = []struct {
	file, fixture, families string
	files                   map[string]string
	// args select entries; a run of one route lists no place.
	args []string
}{
	{"testdata/shared-code-capture/rule3/js/findings.json", "js", "sql,xss", nil, nil},
	{"testdata/shared-code-capture/rule3/py/findings.json", "py", "sql,xss", nil, nil},
	{"testdata/shared-code-capture/rule3/php/findings.json", "php", "sql,xss", nil, nil},
	{"testdata/shared-code-capture/rule3/next/findings.json", "next", "command", nil, nil},
	{"testdata/shared-code-capture/rule3/js-kind/findings.json", "js", "sql,xss", nil, []string{"--entry-kind", "http"}},
	{"testdata/shared-code-capture/rule3/js-route/findings.json", "js", "sql,xss", nil, []string{"--route", "/one"}},
	{sharedCardsCapture, "cards", "sql,xss", nil, nil},
	// Last: scanSharedCodeFiles moves the fixture root until the test ends.
	{"testdata/shared-code-capture/rule3/hostile/findings.json.gz", "", "sql,xss", sharedHostileApp, nil},
}

// sharedCardsCapture is the judged report of the cards fixture: one
// function's two lines with three callers, Confirmed vulnerability, Poor practice and
// Review at one line, a line whose records are all Protected, a line outside
// a function on three entries and an included page.
const sharedCardsCapture = "testdata/shared-code-capture/rule3/cards/findings.json"

// TestSharedCodeCapture holds the pinned rule 3 captures equal to the
// scanner's output. Run it with -update-shared-code-capture after a
// deliberate change; it rewrites rule3/ only.
func TestSharedCodeCapture(t *testing.T) {
	paths := make([]string, len(sharedCodeCaptures))
	for n, c := range sharedCodeCaptures {
		path, err := filepath.Abs(c.file)
		if err != nil {
			t.Fatal(err)
		}
		paths[n] = path
	}
	for n, c := range sharedCodeCaptures {
		file, path := c.file, paths[n]
		var raw []byte
		if c.files != nil {
			raw, _ = scanSharedCodeFiles(t, c.files, c.families)
		} else {
			raw, _ = scanSharedCodeFixture(t, c.fixture, c.families, c.args...)
		}
		saved, err := analysis.ReadSaved(raw)
		if err != nil {
			t.Fatal(err)
		}
		if len(saved.SharedCode.Places) == 0 && !slices.Contains(c.args, "--route") {
			t.Fatalf("%s: capture lists no place", file)
		}
		if *updateSharedCodeCapture {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, sharedCaptureEncode(t, path, raw), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err == nil && strings.HasSuffix(path, ".gz") {
			want, err = sharedCaptureDecode(want)
		}
		if err != nil || !bytes.Equal(want, raw) {
			t.Fatalf("%s differs from the scanner's output; run go test ./scan/cli -run TestSharedCodeCapture -update-shared-code-capture", file)
		}
	}
}

// sharedCaptureEncode stores a capture as written, or gzip-compressed when its
// name ends in .gz. The hostile-text capture holds control characters on
// purpose, which the documentation lint refuses in a plain file. The gzip
// header carries no time and no name, so an update is reproducible.
func sharedCaptureEncode(t *testing.T, path string, raw []byte) []byte {
	t.Helper()
	if !strings.HasSuffix(path, ".gz") {
		return raw
	}
	var out bytes.Buffer
	w, err := gzip.NewWriterLevel(&out, gzip.BestCompression)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func sharedCaptureDecode(data []byte) ([]byte, error) {
	r, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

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
	const want = "scan: shared code and middleware: 2 places on 2 cards, one card for each function that 2+ entries reach, hold 2 problems to check (vulnerable=0 exposed=0 poor-practice=0 review=2); " +
		"problems to check in all 4 (settings 0, single entries 2); 1 function the input passes through and 0 wrappers listed as facts; " +
		"analyzer families selected, unjudged records counted with their unjudged status; middleware not listed; see Shared code and middleware in findings.html\n"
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
	if !regexp.MustCompile(`scan: shared code and middleware: 0 places on 0 cards, one card for each function that 2\+ entries reach, hold 0 problems to check \(vulnerable=0 exposed=0 poor-practice=0 review=0\); ` +
		`problems to check in all \d+ \(settings 0, single entries \d+\); 0 functions the input passes through and 0 wrappers listed as facts; ` +
		`analyzer families selected, unjudged records counted with their unjudged status; middleware not listed; see Shared code and middleware in findings.html\n`).MatchString(stderr) {
		t.Fatalf("stderr without places:\n%s", stderr)
	}
}

// scanSharedCodeFiles writes files into a fresh tree and scans it like
// scanSharedCodeFixture, with a run manifest.
func scanSharedCodeFiles(t *testing.T, files map[string]string, families string, extra ...string) ([]byte, string) {
	t.Helper()
	dir := t.TempDir()
	for name, source := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	old := sharedFixtureRoot
	sharedFixtureRoot = filepath.Dir(dir)
	t.Cleanup(func() { sharedFixtureRoot = old })
	return scanSharedCodeFixture(t, filepath.Base(dir), families, extra...)
}

// sharedHostileApp puts hostile text on the first line of each shared
// function: a raw carriage return, a tab, NUL, a line separator and invalid
// UTF-8 inside a string and a comment, and a file with carriage returns only.
var sharedHostileApp = map[string]string{
	"server.js": `const express = require('express');
const { findByName } = require('./lib/store');
const { themeName } = require('./lib/theme');
const app = express();

app.get('/one', (req, res) => {
  findByName(req.query.name);
  res.send('<p>' + themeName(req) + '</p>');
});

app.get('/two', (req, res) => {
  findByName(req.query.title);
  res.send('<div>' + themeName(req) + '</div>');
});
`,
	"lib/store.js": "const mysql = require('mysql');\nconst pool = mysql.createPool({ host: 'localhost' });\n\n" +
		"function findByName(name) { /* \xff\xfe */ const tag = `a\tb\x00c\x1bd\u2028e\rf`; return pool.query('SELECT * FROM items WHERE name = ?', [name]); }\n\n" +
		"module.exports = { findByName };\n",
	"lib/theme.js": "function themeName(req) {\r  const theme = req.cookies.theme;\r  return theme;\r}\r\rmodule.exports = { themeName };\r",
}

// TestSharedCodeHostileText scans source whose shared functions start with
// hostile text, with a run manifest: the scan succeeds, every title is one
// safe line, and the saved report passes the scanner's reader and its HTML
// and SARIF exports. The pinned capture of this scan feeds the Agent's reader.
func TestSharedCodeHostileText(t *testing.T) {
	raw, _ := scanSharedCodeFiles(t, sharedHostileApp, "sql,xss", "--run-manifest")
	saved, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.SharedCode.Places) < 2 {
		t.Fatalf("hostile fixture places: %+v", saved.SharedCode.Places)
	}
	for _, p := range saved.SharedCode.Places {
		if !analysis.SharedTitleValid(p.Title) || strings.ContainsAny(p.Title, "\r\n\t\x00 ") {
			t.Fatalf("unsafe title %q", p.Title)
		}
	}
	path := filepath.Join(t.TempDir(), "findings.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"--export-html", "--export-sarif"} {
		var out, errOut bytes.Buffer
		if code := run([]string{mode, path}, &out, &errOut); code != exitOK {
			t.Fatalf("%s exit %d: %s", mode, code, errOut.String())
		}
	}
}

// cardPagePinFile pins the page's setting groups and card rows of the cards
// capture, and the SARIF problem keys of each, for the Agent's tests, which
// cannot import the scanner.
const cardPagePinFile = "testdata/shared-code-capture/rule3/cards/page-pin.json"

// settingPagePinFile pins, in the same form, the setting groups of step 01's
// PHP setting capture.
const settingPagePinFile = "testdata/setting-scope/page-pin-php.json"

// rangelessCaptureFile is step 01's capture-php-unknown.json whose two
// settings of unknown scope in config/packages/framework.yaml keep their file
// and lose their byte range; rangelessPagePinFile pins its setting groups.
// TestCardPagePin writes both.
const (
	rangelessSource      = "testdata/setting-scope/capture-php-unknown.json"
	rangelessCaptureFile = "testdata/setting-scope/capture-php-rangeless.json"
	rangelessPagePinFile = "testdata/setting-scope/page-pin-php-rangeless.json"
	rangelessFile        = "config/packages/framework.yaml"
	// repairPagePinFile pins the capture with settings to repair, and
	// exposurePagePinFile the judged data exposure capture, whose card is
	// Exposed and whose routes tie between Vulnerable and Exposed.
	repairPagePinFile   = "testdata/setting-scope/page-pin-php-repair.json"
	exposurePagePinFile = "testdata/data-exposure/judged/page-pin.json"
	// functionPagePinFile pins the capture of one card per function (07.15): cards of
	// problems that one entry reaches each, some by a registration.
	functionPagePinFile = "testdata/registrations/capture/functions/page-pin.json"
	// inlinePagePinFile pins the same for functions without a name.
	inlinePagePinFile = "testdata/registrations/capture/inline/page-pin.json"
	// blockPagePinFile pins it for functions with callbacks (07.16).
	blockPagePinFile = "testdata/registrations/capture/blocks/page-pin.json"
)

type pagePin struct {
	Schema         string           `json:"schema"`
	FindingsSHA256 string           `json:"findings_sha256"`
	Settings       []pagePinSetting `json:"settings"`
	Cards          []pagePinCard    `json:"cards"`
	// Routes are the entries with problems of their own, in rank order.
	Routes []pagePinRoute `json:"routes"`
}

// pagePinRank is the repair rank of a home item over the whole report, its
// worst outcome and its impact_entries (null without repair work or a
// recorded reach), as the page and the Agent give them.
type pagePinRank struct {
	Rank   int    `json:"rank"`
	Worst  string `json:"worst"`
	Impact *int   `json:"impact_entries"`
}

// pagePinRoute is one entry with problems of its own.
type pagePinRoute struct {
	ID string `json:"id"`
	pagePinRank
}

// pinRank is the rank of an item of the home index.
func pinRank(h *analysis.Homes, kind, id string) pagePinRank {
	it := h.RankOf(kind, id)
	return pagePinRank{Rank: it.Rank, Worst: it.Worst.Key(), Impact: it.Impact}
}

// pagePinSetting is one setting group in page order, keyed by its
// analysis.SettingGroupKey: one application holds one group, whatever the
// targets of its settings. Targets lists, as data, the distinct targets of
// its problems in problem order: each a SettingTarget, or "not_recorded"
// and the use ID for a setting without a recorded scope.
type pagePinSetting struct {
	Row     int     `json:"row"`
	Key     string  `json:"key"`
	Kind    string  `json:"kind"`
	Targets [][]any `json:"targets"`
	pagePinRank
	pagePinCounts
	UseIDs   []string `json:"use_ids"`
	Problems []string `json:"problems"`
}

// pagePinCounts are the six columns of a row.
type pagePinCounts struct {
	Vulnerable    int `json:"vulnerable"`
	Exposed       int `json:"exposed"`
	PoorPractice  int `json:"poor_practice"`
	Review        int `json:"review"`
	Protected     int `json:"protected"`
	NotApplicable int `json:"not_applicable"`
}

// pagePinColumns reads the six columns of a row from six numbers in a row.
func pagePinColumns(values []string) pagePinCounts {
	var n [6]int
	for i := range n {
		n[i], _ = strconv.Atoi(values[i])
	}
	return pagePinCounts{n[0], n[1], n[2], n[3], n[4], n[5]}
}

// pagePinCard is one card row in page order with its columns, its entry
// counts, its entry kinds when they are mixed, and the sorted problem keys
// of its SARIF results.
type pagePinCard struct {
	ID  string `json:"id"`
	Row int    `json:"row"`
	pagePinRank
	pagePinCounts
	EntriesTotal  int            `json:"entries_total"`
	EntriesActive int            `json:"entries_active"`
	Kinds         map[string]int `json:"kinds,omitempty"`
	Problems      []string       `json:"problems"`
}

// pagePinFromHomes is the pin as BuildHomes gives it; the problem keys come
// from the problems of each home.
func pagePinFromHomes(t *testing.T, r *analysis.AnalysisReport, raw []byte) pagePin {
	t.Helper()
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatalf("homes: %v", err)
	}
	sum := sha256.Sum256(raw)
	pin := pagePin{Schema: "zazzles.test.page-pin/v1", FindingsSHA256: hex.EncodeToString(sum[:]), Settings: []pagePinSetting{}, Cards: []pagePinCard{},
		Routes: []pagePinRoute{}}
	keys := func(problems []int) []string {
		out := []string{}
		for _, p := range problems {
			out = append(out, h.Problems[p].Key)
		}
		return out
	}
	entryOf := map[string]*analysis.EntryPoint{}
	for i := range r.Entries {
		if _, seen := entryOf[r.Entries[i].ID]; !seen {
			entryOf[r.Entries[i].ID] = &r.Entries[i]
		}
	}
	for n, g := range h.Settings {
		s := pagePinSetting{Row: n + 1, Key: g.Key, Kind: g.Home.Kind, pagePinRank: pinRank(h, scanmeaning.HomeSetting, g.Key), pagePinCounts: pagePinCounts(g.Counts),
			Problems: keys(g.Problems), UseIDs: []string{}, Targets: [][]any{}}
		seen := map[string]bool{}
		for _, p := range g.Problems {
			for _, i := range h.Problems[p].Records {
				s.UseIDs = append(s.UseIDs, r.Uses[h.Use[i]].ID)
			}
			u := &r.Uses[h.Use[h.Problems[p].Records[0]]]
			home, _ := analysis.SettingHomeOf(u, entryOf[u.EntryID])
			target := analysis.SettingTarget(home)
			if !home.Recorded {
				target = []any{"not_recorded", u.ID}
			}
			if raw := string(must(json.Marshal(target))); !seen[raw] {
				seen[raw] = true
				s.Targets = append(s.Targets, target)
			}
		}
		slices.Sort(s.UseIDs)
		pin.Settings = append(pin.Settings, s)
	}
	kindOf := map[string]string{}
	for _, e := range r.Entries {
		kindOf[e.ID] = e.Kind
	}
	for n, c := range h.Cards {
		card := pagePinCard{ID: c.ID, Row: n + 1, pagePinRank: pinRank(h, scanmeaning.HomeCard, c.ID), pagePinCounts: pagePinCounts(c.Counts),
			EntriesTotal: len(c.Entries), EntriesActive: c.EntriesActive, Problems: keys(c.Problems)}
		kinds := map[string]int{}
		for _, e := range c.Entries {
			kinds[kindOf[e]]++
		}
		if len(kinds) > 1 {
			card.Kinds = kinds
		}
		slices.Sort(card.Problems)
		pin.Cards = append(pin.Cards, card)
	}
	for _, it := range h.Repair {
		if it.Kind == scanmeaning.HomeRoute {
			pin.Routes = append(pin.Routes, pagePinRoute{ID: it.ID, pagePinRank: pinRank(h, it.Kind, it.ID)})
		}
	}
	return pin
}

var (
	pinSettingGroup = regexp.MustCompile(`<div class="settings-group" id="[^"]*" data-setting-group="([^"]*)" data-repair-rank="(\d+)"(?: data-impact-entries="(\d+)")?>`)
	pinCardRow      = regexp.MustCompile(`<div class="place" id="[^"]*" data-filter-row data-card-id="([^"]*)" data-label="[^"]*" data-vulnerable="(\d+)" data-exposed="(\d+)" data-poor-practice="(\d+)" data-review="(\d+)" data-protected="(\d+)" data-not-applicable="(\d+)" data-behind="(\d+)" data-active="(\d+)" data-gaps="0" data-elsewhere="0" data-repair-rank="(\d+)"(?: data-impact-entries="(\d+)")?>`)
	pinEntryRow     = regexp.MustCompile(`<details class="entry" id="[^"]*" data-entry-id="([^"]*)"[^>]*>`)
	pinRepairData   = regexp.MustCompile(` data-repair-rank="(\d+)"(?: data-impact-entries="(\d+)")?>$`)
	pinProblem      = regexp.MustCompile(` data-problem="([^"]*)"`)
	pinSettingRow   = regexp.MustCompile(`<details class="entry setting"[^>]* data-vulnerable="(\d+)" data-exposed="(\d+)" data-poor-practice="(\d+)" data-review="(\d+)" data-protected="(\d+)" data-not-applicable="(\d+)"`)
)

// pinImpact is an optional captured impact of a page attribute, "null"
// when the attribute is absent.
func pinImpact(html string, start, end int) string {
	if start < 0 {
		return "null"
	}
	return html[start:end]
}

func pinImpactWords(n *int) string {
	if n == nil {
		return "null"
	}
	return fmt.Sprint(*n)
}

// TestCardPagePin (04.7) holds each page pin equal to three readings of
// its capture: BuildHomes, the rendered page and the SARIF export: the
// cards capture's setting groups and card rows, and the setting groups of
// step 01's PHP setting capture. -update-shared-code-capture rewrites the
// pins from the captures.
func TestCardPagePin(t *testing.T) {
	rangeless := rangelessCapture(t)
	if *updateSharedCodeCapture {
		if err := os.WriteFile(rangelessCaptureFile, rangeless, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(must(os.ReadFile(rangelessCaptureFile)), rangeless) {
		t.Fatalf("%s differs from %s without the byte ranges; run with -update-shared-code-capture", rangelessCaptureFile, rangelessSource)
	}
	for _, c := range []struct{ capture, pin string }{
		{"testdata/shared-code-capture/rule3/cards/findings.json", cardPagePinFile},
		{"testdata/setting-scope/capture-php.json", settingPagePinFile},
		{rangelessCaptureFile, rangelessPagePinFile},
		{"testdata/setting-scope/" + settingRepairCapture, repairPagePinFile},
		{"testdata/data-exposure/judged/findings.json", exposurePagePinFile},
		{"testdata/registrations/capture/functions/findings.json", functionPagePinFile},
		{"testdata/registrations/capture/inline/findings.json", inlinePagePinFile},
		{"testdata/registrations/capture/blocks/findings.json", blockPagePinFile},
	} {
		t.Run(filepath.Base(c.pin), func(t *testing.T) { checkPagePin(t, c.capture, c.pin) })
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

// sectionEnd is the end of the section that starts at start, past the
// sections inside it: a card of a function holds one for each line.
func sectionEnd(html string, start int) int {
	depth := 0
	for at := start; at < len(html); {
		open, end := strings.Index(html[at:], "<section"), strings.Index(html[at:], "</section>")
		switch {
		case end < 0:
			return len(html)
		case open >= 0 && open < end:
			depth++
			at += open + len("<section")
		default:
			depth--
			at += end + len("</section>")
			if depth == 0 {
				return at
			}
		}
	}
	return len(html)
}

func checkPagePin(t *testing.T, capture, pinFile string) {
	raw, err := os.ReadFile(capture)
	if err != nil {
		t.Fatal(err)
	}
	r, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	homes := pagePinFromHomes(t, r, raw)
	if *updateSharedCodeCapture {
		data, _ := json.MarshalIndent(homes, "", "  ")
		if err := os.WriteFile(pinFile, append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(pinFile)
	if err != nil {
		t.Fatal(err)
	}
	var pin pagePin
	if err := json.Unmarshal(data, &pin); err != nil {
		t.Fatal(err)
	}
	if want, _ := json.Marshal(pin); !bytes.Equal(must(json.Marshal(homes)), want) {
		t.Fatalf("%s differs from BuildHomes; run go test ./scan/cli -run 'TestSharedCodeCapture|TestCardPagePin' -update-shared-code-capture", pinFile)
	}
	noSettings := []string{exposurePagePinFile, functionPagePinFile, inlinePagePinFile, blockPagePinFile}
	if (len(pin.Settings) == 0 && !slices.Contains(noSettings, pinFile)) || (pinFile == cardPagePinFile && len(pin.Cards) < 2) {
		t.Fatalf("the pin holds %d setting groups and %d cards", len(pin.Settings), len(pin.Cards))
	}

	// The page: setting groups and card rows in document order, each with
	// its problem keys.
	p, err := reportpkg.PrepareSaved(r)
	if err != nil {
		t.Fatal(err)
	}
	var page bytes.Buffer
	if err := reportpkg.HTMLPrepared(&page, p, nil); err != nil {
		t.Fatal(err)
	}
	html := page.String()
	settings := pinSettingGroup.FindAllStringSubmatchIndex(html, -1)
	shared := strings.Index(html, `<section class="part shared-code"`)
	if len(settings) != len(pin.Settings) || shared < 0 {
		t.Fatalf("page: %d setting groups, pin %d", len(settings), len(pin.Settings))
	}
	for n, m := range settings {
		end := shared
		if n+1 < len(settings) {
			end = settings[n+1][0]
		}
		var got []string
		for _, k := range pinProblem.FindAllStringSubmatch(html[m[1]:end], -1) {
			got = append(got, k[1])
		}
		// The group's columns are the sums of its rows' columns.
		var sum analysis.OutcomeCounts
		for _, row := range pinSettingRow.FindAllStringSubmatch(html[m[1]:end], -1) {
			sum = sum.Plus(analysis.OutcomeCounts(pagePinColumns(row[1:])))
		}
		counts := pagePinCounts(sum)
		s := pin.Settings[n]
		if html[m[2]:m[3]] != s.Kind || !slices.Equal(got, s.Problems) || counts != s.pagePinCounts || html[m[4]:m[5]] != fmt.Sprint(s.Rank) || pinImpact(html, m[6], m[7]) != pinImpactWords(s.Impact) {
			t.Errorf("setting group %d: page %s %v %v rank %s, pin %s %v %+v", n+1, html[m[2]:m[3]], got, counts, html[m[4]:m[5]], s.Kind, s.Problems, s)
		}
	}
	cards := pinCardRow.FindAllStringSubmatchIndex(html, -1)
	if len(cards) != len(pin.Cards) {
		t.Fatalf("page: %d card rows, pin %d", len(cards), len(pin.Cards))
	}
	for n, m := range cards {
		c := pin.Cards[n]
		end := len(html)
		if n+1 < len(cards) {
			end = cards[n+1][0]
		} else {
			end = sectionEnd(html, shared)
		}
		var got []string
		for _, k := range pinProblem.FindAllStringSubmatch(html[m[1]:end], -1) {
			got = append(got, k[1])
		}
		slices.Sort(got)
		got = slices.Compact(got)
		attr := func(k int) string { return html[m[2*k]:m[2*k+1]] }
		want := []string{c.ID, fmt.Sprint(c.Vulnerable), fmt.Sprint(c.Exposed), fmt.Sprint(c.PoorPractice), fmt.Sprint(c.Review), fmt.Sprint(c.Protected), fmt.Sprint(c.NotApplicable), fmt.Sprint(c.EntriesTotal), fmt.Sprint(c.EntriesActive), fmt.Sprint(c.Rank)}
		for k, w := range want {
			if attr(k+1) != w {
				t.Errorf("card row %d: attribute %d is %s, pin %s", n+1, k+1, attr(k+1), w)
			}
		}
		if got := pinImpact(html, m[22], m[23]); got != pinImpactWords(c.Impact) {
			t.Errorf("card row %d: impact %s, pin %s", n+1, got, pinImpactWords(c.Impact))
		}
		if !slices.Equal(got, c.Problems) {
			t.Errorf("card row %d: page problems %v, pin %v", n+1, got, c.Problems)
		}
	}

	// Entry rows: every entry with problems of its own has its rank and
	// impact, and no other entry has one.
	routes := map[string]string{}
	for _, m := range pinEntryRow.FindAllStringSubmatch(html, -1) {
		if r := pinRepairData.FindStringSubmatchIndex(m[0]); r != nil {
			routes[m[1]] = m[0][r[2]:r[3]] + " " + pinImpact(m[0], r[4], r[5])
		}
	}
	want := map[string]string{}
	for _, r := range pin.Routes {
		want[r.ID] = fmt.Sprint(r.Rank) + " " + pinImpactWords(r.Impact)
	}
	if !maps.Equal(routes, want) {
		t.Errorf("entry rows have the ranks %v, pin %v", routes, want)
	}

	// SARIF: the results of each card and of the settings, by problem key.
	var log struct {
		Runs []struct {
			Results []struct {
				Fingerprints map[string]string `json:"partialFingerprints"`
				Properties   struct {
					Home   string `json:"scan.home"`
					CardID string `json:"scan.cardId"`
				} `json:"properties"`
			} `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(must(json.Marshal(reportpkg.SARIF(r))), &log); err != nil {
		t.Fatal(err)
	}
	byCard := map[string][]string{}
	var settingKeys, wantSettings []string
	for _, res := range log.Runs[0].Results {
		key := res.Fingerprints["zazzlesProblem/v1"]
		switch res.Properties.Home {
		case "shared":
			byCard[res.Properties.CardID] = append(byCard[res.Properties.CardID], key)
		case "settings":
			settingKeys = append(settingKeys, key)
		}
	}
	for _, c := range pin.Cards {
		got := byCard[c.ID]
		slices.Sort(got)
		if !slices.Equal(got, c.Problems) {
			t.Errorf("card %s: SARIF keys %v, pin %v", c.ID, got, c.Problems)
		}
	}
	for _, s := range pin.Settings {
		wantSettings = append(wantSettings, s.Problems...)
	}
	slices.Sort(settingKeys)
	slices.Sort(wantSettings)
	if len(byCard) != len(pin.Cards) || !slices.Equal(settingKeys, wantSettings) {
		t.Errorf("SARIF: %d cards, settings %v; pin %d cards, settings %v", len(byCard), settingKeys, len(pin.Cards), wantSettings)
	}
}

// TestPagePinRepairOrder reads the two pins that hold what no other capture
// does. Settings to repair: a group counts the members of its application
// as its impact, the wider one first; a setting to repair whose reach is
// not recorded has no impact and comes after them, yet before a Poor
// practice route and every Review. The page's "Start here" leads to the
// first group by its own anchor, and text says impact=unknown. Data
// exposure: the Exposed card of two entries is first, and Vulnerable and
// Exposed routes tie, so their IDs decide.
func TestPagePinRepairOrder(t *testing.T) {
	capture := "testdata/setting-scope/" + settingRepairCapture
	var pin pagePin
	if err := json.Unmarshal(must(os.ReadFile(repairPagePinFile)), &pin); err != nil {
		t.Fatal(err)
	}
	r, err := analysis.ReadSaved(must(os.ReadFile(capture)))
	if err != nil {
		t.Fatal(err)
	}
	members := []int{}
	for _, a := range r.Applications {
		members = append(members, len(a.EntryIDs))
	}
	slices.Sort(members)
	slices.Reverse(members)
	if len(members) != 2 || members[0] <= members[1] || members[1] < 2 {
		t.Fatalf("applications of %v members", members)
	}
	unrecorded, lastRepair := 0, 0
	for n, s := range pin.Settings {
		if s.Worst != "vulnerable" {
			continue
		}
		lastRepair = s.Rank
		switch {
		case n < 2:
			if s.Kind != analysis.SettingApplication || s.Rank != n+1 || s.Impact == nil || *s.Impact != members[n] {
				t.Errorf("setting group %d is %s rank %d impact %s, want the application of %d members", n+1, s.Kind, s.Rank, pinImpactWords(s.Impact), members[n])
			}
		case s.Impact != nil || s.Rank != n+1:
			t.Errorf("setting group %d of unrecorded reach has rank %d impact %s", n+1, s.Rank, pinImpactWords(s.Impact))
		default:
			unrecorded++
		}
	}
	if unrecorded < 2 {
		t.Fatalf("%d settings to repair of unrecorded reach", unrecorded)
	}
	review := pin.Settings[len(pin.Settings)-1]
	if len(pin.Routes) < 3 || pin.Routes[0].Worst != "poor_practice" || pin.Routes[0].Rank != lastRepair+1 || pin.Routes[0].Impact == nil || *pin.Routes[0].Impact != 1 ||
		review.Worst != "review" || review.Rank != lastRepair+3 || pin.Routes[2].Worst != "review" || pin.Routes[2].Rank != review.Rank+1 {
		t.Errorf("after the settings to repair (last rank %d): routes %+v, Review setting %+v", lastRepair, pin.Routes, review.pagePinRank)
	}
	var page, text bytes.Buffer
	if err := reportpkg.HTML(&page, r); err != nil {
		t.Fatal(err)
	}
	reportpkg.Text(&text, r)
	words := fmt.Sprintf("Repair 1 · 5 Vulnerable · %d affected routes · App-wide settings · application at the scan root", members[0])
	group := pinSettingGroup.FindStringSubmatch(page.String())
	id := regexp.MustCompile(` id="([^"]*)"`).FindStringSubmatch(group[0])
	if !strings.Contains(page.String(), `<a class="start-row" data-review-link href="#`+id[1]+`" data-start-rank="1" title="`+words+`">`) || group[2] != "1" {
		t.Errorf("Start here does not lead to the first setting group %s with %q", group[0], words)
	}
	for _, want := range []string{"\nstart here: " + words + "\n", fmt.Sprintf(" rank=1 impact=%d\n", members[0]), fmt.Sprintf(" rank=2 impact=%d\n", members[1]),
		" rank=3 impact=unknown\n", fmt.Sprintf(" rank=%d impact=none\n", review.Rank)} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("text lacks %q", want)
		}
	}

	var exposure pagePin
	if err := json.Unmarshal(must(os.ReadFile(exposurePagePinFile)), &exposure); err != nil {
		t.Fatal(err)
	}
	if c := exposure.Cards; len(c) != 1 || c[0].Rank != 1 || c[0].Worst != "exposed" || c[0].Impact == nil || *c[0].Impact != 2 || c[0].Exposed != 1 {
		t.Fatalf("the data exposure card is %+v", c)
	}
	var worst []string
	for n, route := range exposure.Routes[:4] {
		worst = append(worst, route.Worst)
		if route.Rank != n+2 || route.Impact == nil || *route.Impact != 1 || n > 0 && route.ID <= exposure.Routes[n-1].ID {
			t.Errorf("route %d is %+v", n+1, route)
		}
	}
	if !slices.Equal(worst, []string{"exposed", "vulnerable", "exposed", "exposed"}) {
		t.Errorf("the routes to repair are %v: Vulnerable and Exposed tie, the ID decides", worst)
	}
}

// TestPagePinSettingGroupTargets reads the PHP settings pin: one
// application with settings under project, deployment and when@prod is one
// group, keyed by its group key with each target under it; no application
// has two groups; the groups public and docs, whose reach is not recorded,
// are two groups with equal counts.
func TestPagePinSettingGroupTargets(t *testing.T) {
	var pin pagePin
	if err := json.Unmarshal(must(os.ReadFile(settingPagePinFile)), &pin); err != nil {
		t.Fatal(err)
	}
	groupOf := map[any]string{}
	scopes := map[string]pagePinSetting{}
	threeTargets := false
	for _, g := range pin.Settings {
		if !strings.HasPrefix(g.Key, "setting:") || len(g.Targets) == 0 {
			t.Fatalf("group %+v", g)
		}
		var qualifiers []string
		for _, target := range g.Targets {
			if g.Kind == analysis.SettingApplication {
				if target[0] != analysis.SettingApplication || target[1] == nil {
					t.Fatalf("target %v in application group %s", target, g.Key)
				}
				if key, seen := groupOf[target[1]]; seen && key != g.Key {
					t.Fatalf("application %v in groups %s and %s", target[1], key, g.Key)
				}
				groupOf[target[1]] = g.Key
			}
			if q, ok := target[2].(string); ok {
				qualifiers = append(qualifiers, q)
			}
		}
		slices.Sort(qualifiers)
		if slices.Equal(qualifiers, []string{"deployment", "project", "when@prod"}) {
			threeTargets = true
		}
		if len(qualifiers) == 1 {
			scopes[qualifiers[0]] = g
		}
	}
	public, docs := scopes["public"], scopes["docs"]
	if !threeTargets || public.Key == "" || docs.Key == "" || public.Key == docs.Key ||
		public.pagePinCounts != docs.pagePinCounts {
		t.Fatalf("groups: %+v", pin.Settings)
	}
}

// rangelessCapture is the source capture with the sink and setting spans of
// its two unknown-scope settings in rangelessFile cut to no byte range.
func rangelessCapture(t *testing.T) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(must(os.ReadFile(rangelessSource)), &doc); err != nil {
		t.Fatal(err)
	}
	cut := 0
	for _, raw := range doc["uses"].([]any) {
		u := raw.(map[string]any)
		scope, _ := u["setting_scope"].(map[string]any)
		sink := u["sink"].(map[string]any)["span"].(map[string]any)
		if scope == nil || scope["kind"] != "unknown" || sink["file"] != rangelessFile {
			continue
		}
		setting := u["configuration"].(map[string]any)["setting"].(map[string]any)["span"].(map[string]any)
		for _, span := range []map[string]any{sink, setting} {
			span["start_byte"], span["end_byte"] = 0, 0
		}
		cut++
	}
	if cut != 2 {
		t.Fatalf("%s: %d settings of unknown scope in %s, want 2", rangelessSource, cut, rangelessFile)
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(data, '\n')
}

// TestPagePinRangelessSettings reads the rangeless pin: each of the two
// settings without a byte range is a group of its own, keyed by
// analysis.SettingGroupKey of its name "record <finding ID> 0", and its one
// SARIF result has no problem key.
func TestPagePinRangelessSettings(t *testing.T) {
	r, err := analysis.ReadSaved(must(os.ReadFile(rangelessCaptureFile)))
	if err != nil {
		t.Fatal(err)
	}
	var pin pagePin
	if err := json.Unmarshal(must(os.ReadFile(rangelessPagePinFile)), &pin); err != nil {
		t.Fatal(err)
	}
	keys := map[string]pagePinSetting{}
	for _, g := range pin.Settings {
		keys[g.Key] = g
	}
	findingOf := map[string]string{}
	for _, f := range r.Findings {
		findingOf[f.UseID] = f.ID
	}
	found := 0
	for _, u := range r.Uses {
		s := u.Sink.Span
		if u.SettingScope == nil || u.SettingScope.Kind != analysis.SettingUnknown || s.File != rangelessFile {
			continue
		}
		if s.EndByte > s.StartByte {
			t.Fatalf("use %s keeps a byte range", u.ID)
		}
		key := analysis.SettingGroupKey(analysis.SettingHome{Kind: analysis.SettingUnknown}, "record "+findingOf[u.ID]+" 0")
		g, ok := keys[key]
		if !ok || !slices.Equal(g.UseIDs, []string{u.ID}) || !slices.Equal(g.Problems, []string{""}) {
			t.Fatalf("use %s: group %s %+v", u.ID, key, g)
		}
		found++
	}
	if found != 2 {
		t.Fatalf("%d rangeless settings", found)
	}
}

func must(data []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return data
}

// TestExposureExport is 350.25: the exported page of a saved report counts
// its records as the file does, read without a script. A published sample
// keeps its own statuses and its own saved words; the same report with two of
// its confirmed records saved as exposures shows six results.
func TestExposureExport(t *testing.T) {
	older := must(os.ReadFile("../../docs/samples/juice-shop/findings.json"))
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
	}{"published sample": {"../../docs/samples/juice-shop/findings.json", 0}, "six results": {path, 2}} {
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
