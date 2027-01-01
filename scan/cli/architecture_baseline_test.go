package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/judge"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

// The architecture baseline pins what a structural refactor must not change for
// every parse fixture repository: candidate IDs in report order, the offline
// judge request and equivalence-signature digests of each candidate, normalized
// report and SARIF hashes, and the record counts. It has its own update flag so a
// broad -update run cannot rebaseline it by accident.
var updateArchitectureBaseline = flag.Bool("update-architecture-baseline", false, "rewrite the architecture compatibility golden")

const (
	architectureBaselineGolden = "testdata/architecture-baseline.json"
	scanModuleRoot             = ".."
	predecessorRepositoryRoot  = "../.."
)

type baselineUse struct {
	ID              string `json:"id"`
	Kind            string `json:"kind"`
	RequestSHA256   string `json:"request_sha256,omitempty"`
	PreviewError    string `json:"preview_error,omitempty"`
	SignatureSHA256 string `json:"signature_sha256,omitempty"`
	SignatureError  string `json:"signature_error,omitempty"`
	// SensitiveFieldEntries pins the list entries that found a name. The report
	// digest is taken without them and without the summary of the list, so a
	// change of the list alone changes no digest.
	SensitiveFieldEntries string `json:"sensitive_field_entries,omitempty"`
}

type baselineFixture struct {
	Uses         []baselineUse `json:"uses"`
	ReportSHA256 string        `json:"report_sha256"`
	SARIFSHA256  string        `json:"sarif_sha256"`
	// StrategySHA256 pins every finding's strategy apart from the report and
	// SARIF digests, which are taken without it: a strategy change cannot
	// hide a change to a status or a recommendation, nor be hidden by one.
	StrategySHA256 string `json:"strategy_sha256"`
	// SharedCodeSHA256 pins the shared code list in the same way: the report
	// and SARIF digests are taken without it and its related locations.
	// FunctionsSHA256 pins the functions table and each use's reference to
	// it: the report digest is taken without both.
	SharedCodeSHA256 string `json:"shared_code_sha256"`
	FunctionsSHA256  string `json:"functions_sha256"`
	Entries          int    `json:"entries"`
	Registrations    int    `json:"registrations"`
	Dispatch         int    `json:"dispatch_bindings"`
	Callables        int    `json:"callables"`
	Invocations      int    `json:"invocation_contexts"`
	UsesCount        int    `json:"uses_count"`
	Gaps             int    `json:"gaps"`
}

func TestArchitectureBaseline(t *testing.T) {
	fixtures := architectureFixtures(t)
	got := map[string]baselineFixture{}
	for _, rel := range fixtures {
		root := filepath.Join(scanModuleRoot, filepath.FromSlash(rel))
		first := architectureSnapshot(t, root, rel)
		second := architectureSnapshot(t, root, rel)
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("%s: analysis is not deterministic across two runs: %s", rel, firstBaselineDifference(first, second))
		}
		got[rel] = first
	}
	encoded, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	encoded = append(encoded, '\n')
	if *updateArchitectureBaseline {
		if err := os.WriteFile(architectureBaselineGolden, encoded, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(architectureBaselineGolden)
	if err != nil {
		t.Fatalf("architecture golden missing (%v); run go test ./scan/cli -run TestArchitectureBaseline -update-architecture-baseline", err)
	}
	if bytes.Equal(raw, encoded) {
		return
	}
	var want map[string]baselineFixture
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatalf("architecture golden is not valid JSON: %v", err)
	}
	for _, rel := range fixtures {
		w, ok := want[rel]
		if !ok {
			t.Errorf("%s: fixture is not in the architecture golden", rel)
			continue
		}
		if !reflect.DeepEqual(w, got[rel]) {
			t.Errorf("%s: architecture baseline changed: %s", rel, firstBaselineDifference(w, got[rel]))
		}
	}
	for rel := range want {
		if _, ok := got[rel]; !ok {
			t.Errorf("%s: golden fixture no longer exists", rel)
		}
	}
	if !t.Failed() {
		t.Fatal("architecture golden bytes differ from the generated baseline (formatting only)")
	}
}

// architectureFixtures lists every fixture repository by its stable logical ID
// (the predecessor internal/... path): each directory directly under the
// language and mixed testdata trees (Python's in scan/internal/langpy, PHP's in
// scan/internal/langphp), plus the top-level JS/TS repositories. The list is
// computed and sorted so a new fixture is pinned on its next update instead of
// going stale in a hand-kept list.
func architectureFixtures(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, tree := range []string{"internal/langjs/testdata/javascript", "internal/langjs/testdata/typescript", "internal/langpy/testdata", "internal/langphp/testdata", "internal/pipeline/testdata/mixed"} {
		entries, err := os.ReadDir(filepath.Join(scanModuleRoot, tree))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if tree == "internal/langphp/testdata" && e.IsDir() && e.Name() == "symfony" {
				group := tree + "/symfony"
				cases, err := os.ReadDir(filepath.Join(scanModuleRoot, group))
				if err != nil {
					t.Fatal(err)
				}
				for _, fixture := range cases {
					if fixture.IsDir() {
						out = append(out, group+"/"+fixture.Name())
					}
				}
				continue
			}
			if e.IsDir() {
				out = append(out, tree+"/"+e.Name())
			}
		}
	}
	out = append(out, "internal/langjs/testdata/deserialization/js", "internal/langjs/testdata/deserialization/ts",
		"internal/langjs/testdata/express-login", "internal/langjs/testdata/string-flow",
		"internal/langjs/testdata/pollution/lodash-old", "internal/langjs/testdata/pollution/source-writes")
	// One fixture per added write shape; the probes repeat their vulnerable function.
	for _, pattern := range []string{"shapes-*", "explore-*", "start-*"} {
		shapes, err := filepath.Glob(filepath.Join(scanModuleRoot, "internal/langjs/testdata/pollution", pattern))
		if err != nil {
			t.Fatal(err)
		}
		for _, shape := range shapes {
			if filepath.Base(shape) == "start-probes" {
				continue
			}
			out = append(out, "internal/langjs/testdata/pollution/"+filepath.Base(shape))
		}
	}
	sort.Strings(out)
	return out
}

// architectureSnapshot follows the CLI order in runAnalysisConfigured: analyze,
// select, record checks, build each judge request, then Enrich before hashing the
// report users receive. The client is offline: Preview builds the same request
// bytes AssessTrace would send, and the key never leaves the process.
func architectureSnapshot(t *testing.T, root, logicalRel string) baselineFixture {
	t.Helper()
	report, err := pipeline.AnalyzeWithOptions(root, "", nil, pipeline.Options{})
	if err != nil {
		t.Fatalf("%s: %v", root, err)
	}
	// Normalize only the relocated repository fixture root back to its
	// predecessor spelling so the report digest checks scanner behavior rather
	// than the testdata directory prefix.
	report.Root = filepath.Join(predecessorRepositoryRoot, filepath.FromSlash(logicalRel))
	report.SelectedScope = &analysis.EntrySelection{}
	report.RecordCheckMatches(nil)
	client, err := judge.New("openai", "fixture-model", "never-persist-test-key")
	if err != nil {
		t.Fatal(err)
	}
	out := baselineFixture{
		Uses:          []baselineUse{},
		Entries:       len(report.Entries),
		Registrations: len(report.Registrations),
		Dispatch:      len(report.DispatchBindings),
		Callables:     len(report.Callables),
		Invocations:   len(report.InvocationContexts),
		UsesCount:     len(report.Uses),
		Gaps:          len(report.Gaps),
	}
	for _, u := range report.Uses {
		// Without its components a record is never sent to the model.
		if u.APIModel != nil {
			if _, err := analysispacks.Select(u); err != nil {
				t.Errorf("%s: %s %s with %s: %v", logicalRel, u.Kind, u.ID, u.APIModel.ID, err)
			}
		}
		row := baselineUse{ID: u.ID, Kind: u.Kind, SensitiveFieldEntries: strings.Join(u.SensitiveFieldEntries, " ")}
		if trace, err := client.Preview(u); err != nil {
			row.PreviewError = err.Error()
		} else {
			row.RequestSHA256 = sha256Hex(trace.Request)
		}
		if signature, err := client.EquivalenceSignature(u); err != nil {
			row.SignatureError = err.Error()
		} else {
			row.SignatureSHA256 = sha256Hex([]byte(signature))
		}
		out.Uses = append(out.Uses, row)
	}
	sarif := reportpkg.SARIF(report) // runs Enrich
	strategies := make([]*analysis.StrategyChoice, len(report.Findings))
	for i := range report.Findings {
		strategies[i], report.Findings[i].Strategy = report.Findings[i].Strategy, nil
	}
	shared := report.SharedCode
	report.SharedCode, report.SensitiveFields, report.PackageFolders = nil, nil, nil
	functions := struct {
		Rows       []analysis.EnclosingFunction `json:"rows"`
		References []string                     `json:"references"`
	}{Rows: report.Functions}
	report.Functions = nil
	for i := range report.Uses {
		report.Uses[i].SensitiveFieldEntries = nil
		functions.References = append(functions.References, report.Uses[i].FunctionID)
		report.Uses[i].FunctionID = ""
	}
	for _, run := range sarif["runs"].([]any) {
		delete(run.(map[string]any)["properties"].(map[string]any), "zazzles_shared_code")
		for _, result := range run.(map[string]any)["results"].([]any) {
			if related, ok := result.(map[string]any)["relatedLocations"].([]any); ok {
				related = slices.DeleteFunc(related, func(loc any) bool {
					props, ok := loc.(map[string]any)["properties"].(map[string]any)
					return ok && props["scan.sharedPlaceId"] != nil
				})
				if len(related) == 0 {
					delete(result.(map[string]any), "relatedLocations")
				} else {
					result.(map[string]any)["relatedLocations"] = related
				}
			}
			props := result.(map[string]any)["properties"].(map[string]any)
			delete(props, "scan.strategy")
			finding := props["scan.finding"].(analysis.Finding)
			finding.Strategy = nil
			props["scan.finding"] = finding
		}
	}
	out.ReportSHA256 = sha256Hex(mustJSON(t, report))
	out.SARIFSHA256 = sha256Hex(mustJSON(t, sarif))
	out.StrategySHA256 = sha256Hex(mustJSON(t, strategies))
	out.SharedCodeSHA256 = sha256Hex(mustJSON(t, shared))
	out.FunctionsSHA256 = sha256Hex(mustJSON(t, functions))
	return out
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	encoded, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

// firstBaselineDifference names the first differing use ID so a mismatch can be
// localized without storing full reports in the golden.
func firstBaselineDifference(want, got baselineFixture) string {
	for i := 0; i < len(want.Uses) || i < len(got.Uses); i++ {
		switch {
		case i >= len(want.Uses):
			return "first differing use " + got.Uses[i].ID + " (added)"
		case i >= len(got.Uses):
			return "first differing use " + want.Uses[i].ID + " (removed)"
		case want.Uses[i] != got.Uses[i]:
			if want.Uses[i].ID != got.Uses[i].ID {
				return "first differing use " + want.Uses[i].ID + " (now " + got.Uses[i].ID + ")"
			}
			return "first differing use " + got.Uses[i].ID + " (request or signature digest)"
		}
	}
	w, g := want, got
	w.Uses, g.Uses = nil, nil
	return "uses unchanged; report, SARIF or counts differ: want " + baselineSummary(w) + ", got " + baselineSummary(g)
}

func baselineSummary(f baselineFixture) string {
	raw, _ := json.Marshal(f)
	return string(raw)
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
