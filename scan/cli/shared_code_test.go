package cli

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"flag"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/judge"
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
// are stored under rule3/.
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
