package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

var updateOperationFunction = flag.Bool("update-operation-function", false, "rewrite testdata/operation-function pins")

// functionRoot is absolute, because a scan changes the working directory.
var functionRoot, _ = filepath.Abs("testdata/operation-function")

// functionScan is one judged scan of a fixture of testdata/operation-function:
// the saved findings and SARIF of its bundle and the request bodies the local
// stub judge received.
type functionScan struct {
	raw, sarif []byte
	bodies     [][]byte
}

// scanFunctionFixture scans a copy of a fixture tree, under the root label
// app, with every family judged by the local stub of settingStub.
func scanFunctionFixture(t *testing.T, fixture string, extra ...string) functionScan {
	t.Helper()
	t.Setenv("SCAN_FINDINGS_DIR", "")
	t.Setenv("JUDGE_SKIP_FAMILY", "")
	t.Setenv("JUDGE_ONLY_FAMILY", "")
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	from := fixture
	if !filepath.IsAbs(from) {
		from = filepath.Join(functionRoot, fixture)
	}
	copyTree(t, from, filepath.Join(parent, "app"))
	t.Chdir(parent)
	stub := &settingStub{}
	old := newJudgeClient
	t.Cleanup(func() { newJudgeClient = old })
	newJudgeClient = stub.client(t)
	t.Setenv("OPENAI_API_KEY", "synthetic-key")
	outDir := t.TempDir()
	var out, errOut bytes.Buffer
	args := append([]string{"--analyze", "--judge", "openai", "--judge-model", "gpt-6-luna", "--output-dir", outDir}, extra...)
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
	read := func(name string) []byte {
		raw, err := os.ReadFile(filepath.Join(filepath.Dir(found[0]), name))
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	return functionScan{raw: read("findings.json"), sarif: read("findings.sarif"), bodies: stub.bodies}
}

// functionParityRecord is what the parity pin keeps of one result record.
type functionParityRecord struct {
	Use           string `json:"use"`
	Entry         string `json:"entry"`
	Invocation    string `json:"invocation"`
	Finding       string `json:"finding"`
	Kind          string `json:"kind"`
	RecordType    string `json:"record_type"`
	Status        string `json:"status"`
	Assessment    string `json:"assessment"`
	GroupedInto   string `json:"grouped_into,omitempty"`
	RequestDigest string `json:"request_digest,omitempty"`
	Strategy      string `json:"strategy,omitempty"`
}

type functionParity struct {
	Entries  []string               `json:"entries"`
	Records  []functionParityRecord `json:"records"`
	Requests []string               `json:"requests"`
	HTML     string                 `json:"html_sha256"`
	Text     string                 `json:"text_sha256"`
	SARIF    string                 `json:"sarif_sha256"`
}

func functionDigest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func functionParityOf(t *testing.T, scan functionScan) functionParity {
	t.Helper()
	saved, err := analysis.ReadSaved(scan.raw)
	if err != nil {
		t.Fatal(err)
	}
	// The page names the build that renders it; the digest leaves that part
	// out, since every change of the scanner changes it.
	var page, text bytes.Buffer
	if err := reportpkg.HTML(&page, saved); err != nil {
		t.Fatal(err)
	}
	html := page.String()
	start := strings.Index(html, "<summary>Current HTML renderer</summary>")
	end := strings.Index(html[max(start, 0):], "</details>")
	if start < 0 || end < 0 {
		t.Fatal("the page does not name its renderer")
	}
	html = html[:start] + html[start+end:]
	reportpkg.Text(&text, saved)
	p := functionParity{HTML: functionDigest([]byte(html)), Text: functionDigest(text.Bytes()), SARIF: functionDigest(scan.sarif)}
	for _, e := range saved.Entries {
		p.Entries = append(p.Entries, e.ID)
	}
	finding := map[string]analysis.Finding{}
	for _, f := range saved.Findings {
		finding[f.UseID] = f
	}
	for _, u := range saved.Uses {
		f := finding[u.ID]
		r := functionParityRecord{Use: u.ID, Entry: u.EntryID, Invocation: u.InvocationContextID, Finding: f.ID,
			Kind: u.Kind, RecordType: f.RecordType, Status: f.Status, Assessment: u.Assessment.Status, GroupedInto: f.GroupedInto,
			RequestDigest: u.Assessment.RequestDigest}
		if f.Strategy != nil {
			strategy, err := json.Marshal(f.Strategy)
			if err != nil {
				t.Fatal(err)
			}
			r.Strategy = string(strategy)
		}
		p.Records = append(p.Records, r)
	}
	for _, b := range scan.bodies {
		p.Requests = append(p.Requests, functionDigest(b))
	}
	slices.Sort(p.Entries)
	slices.SortFunc(p.Records, func(a, b functionParityRecord) int { return strings.Compare(a.Use, b.Use) })
	slices.Sort(p.Requests)
	return p
}

// functionRuns are the scans the parity pin and the caller audit cover:
// five synthetic applications, TypeScript with one route and Python with
// its function entries only.
var functionRuns = []struct {
	name, fixture string
	args          []string
}{
	{"ts", "ts", nil},
	{"js", "js", nil},
	{"py", "py", nil},
	{"php", "php", nil},
	{"mixed", "mixed", nil},
	{"ts-route", "ts", []string{"--route", "/alerts"}},
	{"py-kind", "py", []string{"--entry-kind", "function"}},
}

// checkFunctionPin compares body with a pin of testdata/operation-function,
// or rewrites the pin with -update-operation-function.
func checkFunctionPin(t *testing.T, name string, body []byte) {
	t.Helper()
	pin := filepath.Join(functionRoot, name)
	if *updateOperationFunction {
		if err := os.WriteFile(pin, body, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(pin)
	if err != nil || !bytes.Equal(want, body) {
		t.Fatalf("%s differs from the scanner's output; run go test ./scan/cli -run TestOperationFunction -update-operation-function", pin)
	}
}

// TestOperationFunctionParity pins, for each run of functionRuns, the entry,
// use, invocation and finding IDs with their statuses, assessments, folds and
// strategies, the digest of every request body the stub judge received, and
// the digests of the HTML and text views of the saved report, without the
// build that renders the page, and of the bundle's SARIF. The pins were
// written before a use could name the function around its operation:
// recording that function keeps every byte of them. The ts and py runs also
// pin their whole report, the base of the readers' mutation corpus.
func TestOperationFunctionParity(t *testing.T) {
	for _, c := range functionRuns {
		t.Run(c.name, func(t *testing.T) {
			scan := scanFunctionFixture(t, c.fixture, c.args...)
			if len(scan.bodies) == 0 {
				t.Fatal("the stub received no request")
			}
			first := functionParityOf(t, scan)
			got, err := json.MarshalIndent(first, "", " ")
			if err != nil {
				t.Fatal(err)
			}
			checkFunctionPin(t, "parity-"+c.name+".json", append(got, '\n'))
			if c.name == "ts" || c.name == "py" {
				checkFunctionPin(t, "capture-"+c.name+".json", scan.raw)
			}
			again := scanFunctionFixture(t, c.fixture, c.args...)
			if !bytes.Equal(scan.raw, again.raw) {
				t.Fatal("two scans of the same source give different reports")
			}
		})
	}
}

// functionAuditPair is one expected pair of entry and operation of the caller
// audit, written from the fixture's source. Function is the label of the
// function around the operation and Lines its first and last line, or
// both are empty and None says why there is none.
type functionAuditPair struct {
	Entry     string `json:"entry"`
	Operation string `json:"operation"`
	Kind      string `json:"kind"`
	Function  string `json:"function,omitempty"`
	Lines     string `json:"lines,omitempty"`
	None      string `json:"none,omitempty"`
}

// functionAuditMissing is a pair of entry and operation that the fixture's
// source has and the scan does not record, with the limit that explains it.
type functionAuditMissing struct {
	Entry     string `json:"entry"`
	Operation string `json:"operation"`
	Kind      string `json:"kind"`
	Limit     string `json:"limit"`
}

type functionAudit struct {
	Note    string                            `json:"note"`
	Missing map[string][]functionAuditMissing `json:"missing"`
	Runs    map[string][]functionAuditPair    `json:"runs"`
}

func readFunctionAudit(t *testing.T) functionAudit {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(functionRoot, "audit.json"))
	if err != nil {
		t.Fatal(err)
	}
	var audit functionAudit
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&audit); err != nil {
		t.Fatal(err)
	}
	return audit
}

// functionPairsOf returns the pairs of entry and operation of a saved report,
// sorted, with each entry by its label and the place of its registration, as
// two entries can have one label, each operation by file and line, and the
// label and lines of the function the use names. The saved report does not
// say why a use names none, so None stays empty.
func functionPairsOf(saved *analysis.AnalysisReport) []functionAuditPair {
	labels := map[string]string{}
	for _, e := range saved.Entries {
		at := e.Location.Span
		labels[e.ID] = reportpkg.EntryLabel(e) + " @ " + at.File + ":" + strconv.Itoa(at.StartLine)
	}
	rows := map[string]analysis.EnclosingFunction{}
	for _, f := range saved.Functions {
		rows[f.ID] = f
	}
	var pairs []functionAuditPair
	for _, u := range saved.Uses {
		s := u.Sink.Span
		pair := functionAuditPair{Entry: labels[u.EntryID], Operation: s.File + ":" + strconv.Itoa(s.StartLine), Kind: u.Kind}
		if f, ok := rows[u.FunctionID]; ok {
			pair.Function, pair.Lines = f.Name, strconv.Itoa(f.Span.StartLine)+"-"+strconv.Itoa(f.Span.EndLine)
		}
		pairs = append(pairs, pair)
	}
	slices.SortFunc(pairs, compareFunctionPairs)
	return pairs
}

func compareFunctionPairs(a, b functionAuditPair) int {
	return strings.Compare(a.Entry+"\x00"+a.Operation+"\x00"+a.Kind+"\x00"+a.Function, b.Entry+"\x00"+b.Operation+"\x00"+b.Kind+"\x00"+b.Function)
}

// TestOperationFunctionAudit is the caller audit: for each run, the pairs of
// entry and operation that the source inventory in audit.json expects are
// exactly the pairs of the saved report, no pair new and none lost, and each
// use names the function the inventory gives, with its lines, or none. Each
// pair that the source has and the scan does not record is listed with its
// limit: its entry and its operation are in the report, the pair is not.
func TestOperationFunctionAudit(t *testing.T) {
	audit := readFunctionAudit(t)
	if len(audit.Runs) != len(functionRuns) {
		t.Fatalf("audit runs %d, want %d", len(audit.Runs), len(functionRuns))
	}
	for run := range audit.Missing {
		if _, ok := audit.Runs[run]; !ok {
			t.Fatalf("unrecorded pairs of an unknown run %s", run)
		}
	}
	for _, c := range functionRuns {
		t.Run(c.name, func(t *testing.T) {
			want := slices.Clone(audit.Runs[c.name])
			for i := range want {
				want[i].None = ""
			}
			slices.SortFunc(want, compareFunctionPairs)
			saved, err := analysis.ReadSaved(scanFunctionFixture(t, c.fixture, c.args...).raw)
			if err != nil {
				t.Fatal(err)
			}
			got := functionPairsOf(saved)
			if len(got) != len(want) {
				t.Errorf("pairs %d, want %d", len(got), len(want))
			}
			for _, p := range got {
				if !slices.Contains(want, p) {
					t.Errorf("unexpected pair %+v", p)
				}
			}
			for _, p := range want {
				if !slices.Contains(got, p) {
					t.Errorf("missing pair %+v", p)
				}
			}
			for _, m := range audit.Missing[c.name] {
				if m.Limit == "" {
					t.Errorf("unrecorded pair %+v states no limit", m)
				}
				entry, operation := false, false
				for _, p := range got {
					entry = entry || p.Entry == m.Entry
					operation = operation || p.Operation == m.Operation && p.Kind == m.Kind
					if p.Entry == m.Entry && p.Operation == m.Operation && p.Kind == m.Kind {
						t.Errorf("unrecorded pair %+v is recorded now: move it to the runs", m)
					}
				}
				if !operation {
					t.Errorf("unrecorded pair %+v: the report has no such operation", m)
				}
				if !entry && !functionEntryRecorded(saved, m.Entry) {
					t.Errorf("unrecorded pair %+v: the report has no such entry", m)
				}
			}
		})
	}
}

// functionEntryRecorded reports an entry of the saved report by its audit
// label, also one without a use.
func functionEntryRecorded(saved *analysis.AnalysisReport, label string) bool {
	for _, e := range saved.Entries {
		at := e.Location.Span
		if reportpkg.EntryLabel(e)+" @ "+at.File+":"+strconv.Itoa(at.StartLine) == label {
			return true
		}
	}
	return false
}

// functionRows returns the saved report of a scan and its function rows by
// label and file.
func functionRows(t *testing.T, scan functionScan) (*analysis.AnalysisReport, map[string]analysis.EnclosingFunction) {
	t.Helper()
	saved, err := analysis.ReadSaved(scan.raw)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Functions == nil {
		t.Fatal("a new report has no function table")
	}
	rows := map[string]analysis.EnclosingFunction{}
	for _, f := range saved.Functions {
		rows[f.Name+" @ "+f.Span.File] = f
	}
	return saved, rows
}

// usesAt returns the function IDs of the uses at file:line.
func usesAt(saved *analysis.AnalysisReport, file string, line int) []string {
	var ids []string
	for _, u := range saved.Uses {
		if u.Sink.Span.File == file && u.Sink.Span.StartLine == line {
			ids = append(ids, u.FunctionID)
		}
	}
	return ids
}

// TestOperationFunctionJourney follows the function around an operation
// through judged scans: two operations of one function name one row that
// starts at the function's own bytes; equal names in other files or classes
// are other rows; one table holds the rows of every language; a narrowed scan
// keeps only the rows its uses name and the function around one of them; and
// the use of a function entry names the function the entry is.
func TestOperationFunctionJourney(t *testing.T) {
	t.Run("two operations of one function", func(t *testing.T) {
		saved, rows := functionRows(t, scanFunctionFixture(t, "ts"))
		relay, ok := rows["relay @ lib/relay.ts"]
		if !ok {
			t.Fatalf("no row for relay: %v", saved.Functions)
		}
		src, err := os.ReadFile(filepath.Join(functionRoot, "ts", "lib", "relay.ts"))
		if err != nil {
			t.Fatal(err)
		}
		start := bytes.Index(src, []byte("async (target"))
		if relay.Span.StartByte != start || relay.Span.EndByte != bytes.LastIndex(src, []byte("}"))+1 {
			t.Fatalf("relay span %+v, want the arrow function from byte %d", relay.Span, start)
		}
		if relay.SHA256 != functionDigest(src) || relay.ID != analysis.FunctionID("lib/relay.ts", relay.SHA256, relay.Span.StartByte, relay.Span.EndByte) {
			t.Fatalf("relay row %+v", relay)
		}
		for _, line := range []int{4, 5} {
			ids := usesAt(saved, "lib/relay.ts", line)
			if len(ids) == 0 {
				t.Fatalf("no use at lib/relay.ts:%d", line)
			}
			for _, id := range ids {
				if id != relay.ID {
					t.Fatalf("use at lib/relay.ts:%d names %q, want relay", line, id)
				}
			}
		}
		if n := len(saved.Functions); n != 10 {
			t.Fatalf("rows %d, want relay, sendDigest, guard and the function it returns, four route handlers, and fanout with its callback", n)
		}
		// The judged records keep the reference of their use.
		judged := 0
		for _, f := range saved.Findings {
			for _, u := range saved.Uses {
				if u.ID == f.UseID && u.Sink.Span.File == "lib/relay.ts" {
					judged++
					if u.FunctionID != relay.ID {
						t.Fatalf("judged use %s lost its function", u.ID)
					}
				}
			}
		}
		if judged == 0 {
			t.Fatal("no judged record of relay")
		}
	})
	t.Run("equal names are other rows", func(t *testing.T) {
		_, rows := functionRows(t, scanFunctionFixture(t, "py"))
		a, b := rows["purge @ tools.py"], rows["purge @ other.py"]
		if a.ID == "" || b.ID == "" || a.ID == b.ID {
			t.Fatalf("purge rows %+v %+v", a, b)
		}
		_, rows = functionRows(t, scanFunctionFixture(t, "js"))
		a, b = rows["Archive.open @ lib/services.js"], rows["Mirror.open @ lib/services.js"]
		if a.ID == "" || b.ID == "" || a.ID == b.ID {
			t.Fatalf("open rows %+v %+v", a, b)
		}
	})
	t.Run("one table for every language", func(t *testing.T) {
		_, rows := functionRows(t, scanFunctionFixture(t, "mixed"))
		for _, key := range []string{"queueJob @ node/lib/jobs.js", "queue_job @ api/app.py", "jobs @ api/app.py", "queue_job @ site/jobs.php"} {
			if _, ok := rows[key]; !ok {
				t.Fatalf("no row %s: %v", key, rows)
			}
		}
	})
	t.Run("a narrowed scan keeps the rows its uses name", func(t *testing.T) {
		_, rows := functionRows(t, scanFunctionFixture(t, "ts", "--route", "/alerts"))
		_, relay := rows["relay @ lib/relay.ts"]
		if _, handler := rows["function (no name) (server.ts:8) @ server.ts"]; !relay || !handler || len(rows) != 2 {
			t.Fatalf("route rows %v, want relay and the handler of the route", rows)
		}
		saved, rows := functionRows(t, scanFunctionFixture(t, "py", "--entry-kind", "function"))
		store, ok := rows["Vault.store @ tools.py"]
		lambda, around := rows["function (no name) (app.py:41) @ app.py"], rows["mapped_route @ app.py"]
		if !ok || lambda.ID == "" || lambda.ParentID != around.ID || lambda.Returned || len(rows) != 3 {
			t.Fatalf("function-kind rows %v, want Vault.store, the lambda and the function around it", rows)
		}
		// The entry is the function itself: its use names the row of the
		// method that the entry's location opens.
		for _, e := range saved.Entries {
			if e.Location.Span.File == "tools.py" && e.Location.Span.StartLine == store.Span.StartLine {
				return
			}
		}
		t.Fatalf("no entry at the start of Vault.store: %v", saved.Entries)
	})
}

// TestOperationFunctionEditChangesID edits lib/relay.ts twice. A line added
// above relay moves it: same name, new range and ID. A line added at the end
// moves nothing, yet the ID changes with the file's digest. A function in
// another file keeps its ID both times.
func TestOperationFunctionEditChangesID(t *testing.T) {
	_, before := functionRows(t, scanFunctionFixture(t, "ts"))
	edited := func(edit func(src []byte) []byte) map[string]analysis.EnclosingFunction {
		dir := filepath.Join(t.TempDir(), "ts")
		copyTree(t, filepath.Join(functionRoot, "ts"), dir)
		file := filepath.Join(dir, "lib", "relay.ts")
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, edit(src), 0o644); err != nil {
			t.Fatal(err)
		}
		_, rows := functionRows(t, scanFunctionFixture(t, dir))
		return rows
	}
	const note = "// reviewed\n"
	a := before["relay @ lib/relay.ts"]
	above := edited(func(src []byte) []byte { return append([]byte(note), src...) })
	b := above["relay @ lib/relay.ts"]
	if a.ID == "" || b.ID == a.ID || b.Span.StartByte != a.Span.StartByte+len(note) || b.Span.StartLine != a.Span.StartLine+1 {
		t.Fatalf("relay before %+v, after an edit above %+v", a, b)
	}
	below := edited(func(src []byte) []byte { return append(src, note...) })
	c := below["relay @ lib/relay.ts"]
	if c.ID == a.ID || c.Span != a.Span || c.SHA256 == a.SHA256 {
		t.Fatalf("relay before %+v, after an edit below %+v", a, c)
	}
	for _, rows := range []map[string]analysis.EnclosingFunction{above, below} {
		if d := before["sendDigest @ server.ts"]; d.ID == "" || rows["sendDigest @ server.ts"] != d {
			t.Fatalf("sendDigest before %+v after %+v", d, rows["sendDigest @ server.ts"])
		}
	}
}

// TestReturnedFunctionReference follows a function without a name that a
// factory returns (contract 06, 06.R) through a judged scan: the route
// handler that guard('audit') returns in lib/tasks.ts gets a row of its own,
// with the bytes of the returned arrow function and the label "function
// returned by guard", and its operation names that row, never the factory
// guard, whose row is there only because the returned one names it.
func TestReturnedFunctionReference(t *testing.T) {
	saved, rows := functionRows(t, scanFunctionFixture(t, "ts"))
	returned, ok := rows["function returned by guard @ lib/tasks.ts"]
	if !ok {
		t.Fatalf("no row for the function returned by guard: %v", saved.Functions)
	}
	if guard := rows["guard @ lib/tasks.ts"]; guard.ID == "" || returned.ParentID != guard.ID || !returned.Returned {
		t.Fatalf("returned %+v, want returned by the factory %+v", returned, guard)
	}
	for _, u := range saved.Uses {
		if u.FunctionID == rows["guard @ lib/tasks.ts"].ID {
			t.Fatalf("use %s is credited to the factory guard", u.ID)
		}
	}
	src, err := os.ReadFile(filepath.Join(functionRoot, "ts", "lib", "tasks.ts"))
	if err != nil {
		t.Fatal(err)
	}
	start := bytes.Index(src, []byte("(req: Request, res: Response) =>"))
	end := bytes.Index(src, []byte("  };\n}")) + len("  }")
	if returned.Span.StartByte != start || returned.Span.EndByte != end || returned.Span.StartLine != 9 || returned.Span.EndLine != 12 {
		t.Fatalf("returned span %+v, want the arrow function, bytes %d-%d", returned.Span, start, end)
	}
	if returned.ID != analysis.FunctionID("lib/tasks.ts", functionDigest(src), start, end) {
		t.Fatalf("returned row %+v", returned)
	}
	ids := usesAt(saved, "lib/tasks.ts", 10)
	if len(ids) == 0 {
		t.Fatal("no use at lib/tasks.ts:10")
	}
	for _, id := range ids {
		if id != returned.ID {
			t.Fatalf("use at lib/tasks.ts:10 names %q, want the returned function", id)
		}
	}
}
