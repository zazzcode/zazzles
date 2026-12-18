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
	if err := reportpkg.HTMLStandaloneSaved(&page, saved); err != nil {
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
// build that renders the page, and of the bundle's SARIF. The pins were written before
// a use could name the function around its operation: recording that
// function keeps every byte of them.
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
			again := scanFunctionFixture(t, c.fixture, c.args...)
			if !bytes.Equal(scan.raw, again.raw) {
				t.Fatal("two scans of the same source give different reports")
			}
		})
	}
}

// functionAuditPair is one expected pair of entry and operation of the caller
// audit, written from the fixture's source. Function is the label of the
// named function around the operation and Lines its first and last line, or
// both are empty and None says why there is none.
type functionAuditPair struct {
	Entry     string `json:"entry"`
	Operation string `json:"operation"`
	Kind      string `json:"kind"`
	Function  string `json:"function,omitempty"`
	Lines     string `json:"lines,omitempty"`
	None      string `json:"none,omitempty"`
}

type functionAudit struct {
	Note string                         `json:"note"`
	Runs map[string][]functionAuditPair `json:"runs"`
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
// two entries can have one label, and each operation by file and line.
func functionPairsOf(saved *analysis.AnalysisReport) []functionAuditPair {
	labels := map[string]string{}
	for _, e := range saved.Entries {
		at := e.Location.Span
		labels[e.ID] = reportpkg.EntryLabel(e) + " @ " + at.File + ":" + strconv.Itoa(at.StartLine)
	}
	var pairs []functionAuditPair
	for _, u := range saved.Uses {
		s := u.Sink.Span
		pairs = append(pairs, functionAuditPair{Entry: labels[u.EntryID], Operation: s.File + ":" + strconv.Itoa(s.StartLine), Kind: u.Kind})
	}
	slices.SortFunc(pairs, compareFunctionPairs)
	return pairs
}

func compareFunctionPairs(a, b functionAuditPair) int {
	return strings.Compare(a.Entry+"\x00"+a.Operation+"\x00"+a.Kind, b.Entry+"\x00"+b.Operation+"\x00"+b.Kind)
}

// TestOperationFunctionAudit is the caller audit: for each run, the pairs of
// entry and operation that the source inventory in audit.json expects are
// exactly the pairs of the saved report. No pair is new and none is lost.
func TestOperationFunctionAudit(t *testing.T) {
	audit := readFunctionAudit(t)
	if len(audit.Runs) != len(functionRuns) {
		t.Fatalf("audit runs %d, want %d", len(audit.Runs), len(functionRuns))
	}
	for _, c := range functionRuns {
		t.Run(c.name, func(t *testing.T) {
			want := slices.Clone(audit.Runs[c.name])
			for i := range want {
				want[i].Function, want[i].Lines, want[i].None = "", "", ""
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
		})
	}
}
