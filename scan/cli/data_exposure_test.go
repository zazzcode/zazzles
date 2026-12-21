package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/judge"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

var updateDataExposure = flag.Bool("update-data-exposure", false, "rewrite the captures of testdata/data-exposure")

// exposureRoot is absolute, because a scan changes the working directory.
var exposureRoot, _ = filepath.Abs("testdata/data-exposure")

// exposureRuns are the two pinned scans of testdata/data-exposure/app: without
// a model, where a scanner rule sets a status, and with a local stub that
// answers every question as a finding would.
var exposureRuns = map[string][]string{
	"free":   nil,
	"judged": {"--judge", "openai", "--judge-model", "gpt-6-luna", "--only-family", "logging,exposure,sql"},
}

// exposureStubClient answers each question of the logging, exposure, SQL and
// origin protocols as a finding would.
func exposureStubClient(t *testing.T) func(string, string, string) (*judge.Client, error) {
	t.Helper()
	return exposureStubAnswers(t, map[string]string{"data_class": "credential", "content_exposure": "yes", "redaction": "no", "log_exposure": "vulnerable",
		"exposure_output": "internal_state", "exposure_reach": "reachable", analysis.FunctionOriginQuestion: "outside",
		"injection_protection": "vulnerable", "operation": "runs_sql", "request_control": "statement_text"})
}

// exposureStubAnswers is a local stub model that gives each question its
// value of values.
func exposureStubAnswers(t *testing.T, values map[string]string) func(string, string, string) (*judge.Client, error) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Questions []struct {
				Name string `json:"name"`
			} `json:"questions"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		answers := []map[string]any{}
		for _, q := range body.Questions {
			answers = append(answers, map[string]any{"name": q.Name, "type": "choice", "choice": values[q.Name],
				"probabilities": []map[string]any{{"value": values[q.Name], "probability": 0.95}}, "confidence": 0.5})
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

// scanExposureFixture scans the fixture application as one of exposureRuns and
// returns the report and the manifest, which names no scanner binary so that
// every build writes the same bytes.
func scanExposureFixture(t *testing.T, run string) (findings, manifest []byte) {
	t.Helper()
	return scanExposureApp(t, exposureRoot, exposureStubClient(t), exposureRuns[run]...)
}

// scanExposureApp scans the application app of a folder with a stub model.
func scanExposureApp(t *testing.T, folder string, stub func(string, string, string) (*judge.Client, error), args ...string) (findings, manifest []byte) {
	t.Helper()
	findings, manifest, _ = scanExposureBundle(t, folder, stub, args...)
	return findings, manifest
}

// scanExposureBundle is scanExposureApp with the folder of the published
// bundle, for a test that reads another file of it.
func scanExposureBundle(t *testing.T, folder string, stub func(string, string, string) (*judge.Client, error), args ...string) (findings, manifest []byte, bundle string) {
	t.Helper()
	for _, name := range []string{"SCAN_FINDINGS_DIR", "JUDGE_SKIP_FAMILY", "JUDGE_ONLY_FAMILY"} {
		t.Setenv(name, "")
	}
	t.Setenv("OPENAI_API_KEY", "synthetic-key")
	t.Chdir(folder)
	old := newJudgeClient
	newJudgeClient = stub
	defer func() { newJudgeClient = old }()
	raw, findings, bundle := buildCoverageTestRun(t, "app", args...)
	var m analysis.RunManifest
	decodeCoverageFixture(t, raw, &m)
	m.Producer = analysis.RunProducer{}
	m.Limits = append(sharedHelperEvidenceLimits(m.Limits), "binary_sha256_unknown", "build_revision_unknown", "scanner_version_unknown")
	slices.Sort(m.Limits)
	manifest, err := analysis.RunCanonicalJSON(m)
	if err != nil {
		t.Fatal(err)
	}
	return findings, manifest, bundle
}

func exposureCapture(t *testing.T, run, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(exposureRoot, run, name))
	if err != nil {
		t.Fatalf("%v; run go test ./scan/cli -run TestExposureRoundTrip -update-data-exposure", err)
	}
	return raw
}

// exposureRow is what a capture says of one record.
type exposureRow struct {
	At, Status, RecordType, Assessment, Raw, Basis string
	Folded                                         bool
}

func exposureRows(r *analysis.AnalysisReport) []exposureRow {
	var rows []exposureRow
	for i, u := range r.Uses {
		if u.Kind == "input_validation_candidate" {
			continue
		}
		f, basis := r.Findings[i], ""
		if f.Strategy != nil && f.Strategy.Basis != nil {
			basis = *f.Strategy.Basis
		}
		rows = append(rows, exposureRow{fmt.Sprintf("%s:%d", u.Sink.Span.File, u.Sink.Span.StartLine), f.Status, f.RecordType, u.Assessment.Status, u.Assessment.FindingStatus, basis, f.GroupedInto != ""})
	}
	return rows
}

// TestExposureRoundTrip is 350.19 and 350.20 on real scans: the header that a
// shared function logs is an exposure with and without a model, the control
// that logs only its presence and the whole body without an answer are not,
// and the saved assessment keeps the model's own word. The report a scan
// writes is read and shown with the same statuses.
func TestExposureRoundTrip(t *testing.T) {
	const exposed, vulnerable = "confirmed_data_exposure", "confirmed_vulnerability"
	want := map[string][]exposureRow{
		"free": {
			{"trace.js:2", exposed, "finding", "not_run", "", "practice_rule", false},
			{"trace.js:2", exposed, "finding", "not_run", "", "practice_rule", true},
			{"server.js:10", "protected_for_claim", "protection", "not_run", "", "", false},
			{"server.js:11", "needs_review", "analysis", "not_run", "", "kind", false},
			{"server.js:13", "poor_practice", "finding", "not_run", "", "practice_rule", false},
			{"worker.js:2", "poor_practice", "finding", "not_run", "", "practice_rule", false},
			{"server.js:12", "needs_review", "analysis", "not_run", "", "kind", false},
		},
		"judged": {
			{"trace.js:2", exposed, "finding", "completed", vulnerable, "answer", false},
			{"trace.js:2", exposed, "finding", "completed", vulnerable, "answer", true},
			{"server.js:10", "needs_evidence", "analysis", "completed", "needs_evidence", "answer", false},
			{"server.js:11", exposed, "finding", "completed", vulnerable, "answer", false},
			{"server.js:13", vulnerable, "finding", "completed", vulnerable, "answer", false},
			{"worker.js:2", exposed, "finding", "completed", vulnerable, "answer", false},
			{"server.js:12", exposed, "finding", "completed", vulnerable, "answer", false},
		},
	}
	for run := range exposureRuns {
		t.Run(run, func(t *testing.T) {
			findings, manifest := scanExposureFixture(t, run)
			for name, got := range map[string][]byte{analysis.RunFindingsName: findings, analysis.RunManifestName: manifest} {
				if *updateDataExposure {
					if err := os.MkdirAll(filepath.Join(exposureRoot, run), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(exposureRoot, run, name), got, 0o644); err != nil {
						t.Fatal(err)
					}
				}
				if !bytes.Equal(exposureCapture(t, run, name), got) {
					t.Fatalf("%s/%s differs from the scanner's output; run go test ./scan/cli -run TestExposureRoundTrip -update-data-exposure", run, name)
				}
			}
			saved, err := analysis.ReadSaved(findings)
			if err != nil {
				t.Fatal(err)
			}
			if err := reportpkg.ValidateSavedGroups(saved); err != nil {
				t.Fatal(err)
			}
			if got := exposureRows(saved); !reflect.DeepEqual(got, want[run]) {
				t.Errorf("the records are\n%+v\nwant\n%+v", got, want[run])
			}
			checkSavedExports(t, findings, true)
			checkExposureViews(t, saved)
		})
	}
}

// checkExposureViews reads the page, the text and SARIF of a capture. Each
// starts with or marks the shared exposure, and SARIF gives it the level of a
// confirmed vulnerability.
func checkExposureViews(t *testing.T, saved *analysis.AnalysisReport) {
	t.Helper()
	var page, text bytes.Buffer
	if err := reportpkg.HTMLSaved(&page, saved, nil); err != nil {
		t.Fatal(err)
	}
	reportpkg.Text(&text, saved)
	raw, err := json.Marshal(reportpkg.SARIF(saved))
	if err != nil {
		t.Fatal(err)
	}
	if want := "start here: Repair 1 · 1 Exposed, 1 Review · 2 affected routes · trace() at trace.js:2\n"; !strings.Contains(text.String(), want) {
		t.Errorf("the text lacks %q", want)
	}
	if want := `data-record-type="finding" data-record-status="confirmed_data_exposure"`; !strings.Contains(page.String(), want) {
		t.Errorf("the page lacks %q", want)
	}
	var log struct {
		Runs []struct {
			Results []struct {
				Kind, Level string
				Locations   []struct {
					PhysicalLocation struct {
						ArtifactLocation struct{ URI string }
						Region           struct{ StartLine int }
					}
				}
			}
		}
	}
	decodeCoverageFixture(t, raw, &log)
	found := 0
	for _, r := range log.Runs[0].Results {
		at := r.Locations[0].PhysicalLocation
		if at.ArtifactLocation.URI == "trace.js" && r.Kind == "fail" {
			if found++; r.Level != "error" || at.Region.StartLine != 2 {
				t.Errorf("the SARIF result of the exposure is %+v", r)
			}
		}
	}
	if found != 1 {
		t.Errorf("SARIF has %d results of the shared exposure, want one", found)
	}
}

// exposureMutation is one change of testdata/data-exposure/mutations.json,
// which the Agent's TestExposureIntake applies too.
type exposureMutation struct {
	Name, Capture string
	Record        struct {
		Kind, File string
		Line       int
	}
	Finding, Use   map[string]any
	Counts         map[string]int
	Scanner, Agent string
}

// TestExposureCoverage is 350.12 and 350.20 for the counts and the refusals:
// the receipt and the shared place count every exposure, folded ones too, and
// each change of the corpus is refused by the rule it names.
func TestExposureCoverage(t *testing.T) {
	for run, want := range map[string]map[string]int{
		"free":   {"confirmed_data_exposure": 2, "poor_practice": 2, "needs_review": 6, "protected_for_claim": 1},
		"judged": {"confirmed_data_exposure": 5, "confirmed_vulnerability": 1, "needs_review": 4, "needs_evidence": 1},
	} {
		var m analysis.RunManifest
		receipt := exposureCapture(t, run, analysis.RunManifestName)
		decodeCoverageFixture(t, receipt, &m)
		dir := t.TempDir()
		writeCoverageFixture(t, dir, analysis.RunFindingsName, string(exposureCapture(t, run, analysis.RunFindingsName)))
		validateCoveragePair(t, dir, receipt, "")
		if !maps.Equal(m.Coverage.Counts.FindingsByStatus, want) {
			t.Errorf("%s: the receipt counts %v, want %v", run, m.Coverage.Counts.FindingsByStatus, want)
		}
		saved, err := analysis.ReadSaved(exposureCapture(t, run, analysis.RunFindingsName))
		if err != nil {
			t.Fatal(err)
		}
		place := sharedPlaceAt(saved.SharedCode, analysis.SharedRoleOperation, "trace.js", 2)
		if place == nil || place.Counts != (analysis.SharedPlaceCounts{Entries: 2, EntriesToRepair: 2, Exposed: 2}) {
			t.Errorf("%s: the shared place is %+v", run, place)
		}
	}
	var corpus struct{ Cases []exposureMutation }
	raw, err := os.ReadFile(filepath.Join(exposureRoot, "mutations.json"))
	if err != nil {
		t.Fatal(err)
	}
	decodeCoverageFixture(t, raw, &corpus)
	for _, c := range corpus.Cases {
		t.Run(c.Name, func(t *testing.T) {
			findings := mutateExposureCapture(t, exposureCapture(t, c.Capture, analysis.RunFindingsName), c)
			var m analysis.RunManifest
			decodeCoverageFixture(t, exposureCapture(t, c.Capture, analysis.RunManifestName), &m)
			m.Artifact.Bytes, m.Artifact.SHA256 = int64(len(findings)), fmt.Sprintf("%x", sha256.Sum256(findings))
			for status, n := range c.Counts {
				m.Coverage.Counts.FindingsByStatus[status] += n
			}
			manifest, err := analysis.RunCanonicalJSON(m)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			writeCoverageFixture(t, dir, analysis.RunFindingsName, string(findings))
			if c.Scanner == "" {
				t.Fatal("the case names no rule")
			}
			validateCoveragePair(t, dir, manifest, c.Scanner)
			checkSavedExports(t, findings, c.Counts != nil)
		})
	}
}

// mutateExposureCapture applies the finding and use changes of one case.
func mutateExposureCapture(t *testing.T, raw []byte, c exposureMutation) []byte {
	t.Helper()
	if c.Finding == nil && c.Use == nil {
		return raw
	}
	var doc map[string]any
	decodeCoverageFixture(t, raw, &doc)
	for i, v := range doc["uses"].([]any) {
		u := v.(map[string]any)
		span := u["sink"].(map[string]any)["span"].(map[string]any)
		if u["kind"] != c.Record.Kind || span["file"] != c.Record.File || span["start_line"] != float64(c.Record.Line) {
			continue
		}
		for target, changes := range map[string]map[string]any{"finding": c.Finding, "use": c.Use} {
			object := u
			if target == "finding" {
				object = doc["findings"].([]any)[i].(map[string]any)
			}
			for key, value := range changes {
				in, path := object, strings.Split(key, ".")
				for _, member := range path[:len(path)-1] {
					in = in[member].(map[string]any)
				}
				if in[path[len(path)-1]] = value; value == nil {
					delete(in, path[len(path)-1])
				}
			}
		}
		out, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	t.Fatalf("no record at %+v", c.Record)
	return nil
}
