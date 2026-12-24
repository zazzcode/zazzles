package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestCoverageMatrix(t *testing.T) {
	root := t.TempDir()
	writeCoverageFixture(t, root, "browser.js", "document.body.innerHTML = location.hash;")
	policy := `[{"id":"matched-empty","selector":{"kind":"browser","category":"script","name":"browser.js"},"kind":"sql_query","fields":["id"],"validation":"integer","protection":"bound"},{"id":"absent-one","method":"GET","path":"/missing-one","kind":"sql_query","fields":["id"],"validation":"integer","protection":"bound"},{"id":"absent-two","method":"GET","path":"/missing-two","kind":"sql_query","fields":["id"],"validation":"integer","protection":"bound"}]`
	checks := t.TempDir()
	writeCoverageFixture(t, checks, "checks.json", policy)
	manifest, findings, _ := buildCoverageTestRun(t, root, "--checks", filepath.Join(checks, "checks.json"))
	var saved struct {
		CheckMatches []struct {
			CheckID  string `json:"check_id"`
			UseCount int    `json:"use_count"`
		} `json:"check_matches"`
	}
	decodeCoverageFixture(t, findings, &saved)
	if len(saved.CheckMatches) != 1 || saved.CheckMatches[0].CheckID != "matched-empty" || saved.CheckMatches[0].UseCount != 0 {
		t.Fatalf("fixture needs one known zero-use match and two absent selectors: %+v", saved.CheckMatches)
	}
	var receipt struct {
		Coverage *struct {
			Rows []struct {
				CheckID *string  `json:"check_id"`
				EntryID *string  `json:"entry_id"`
				State   string   `json:"state"`
				Reasons []string `json:"reasons"`
			} `json:"rows"`
		} `json:"coverage"`
	}
	decodeCoverageFixture(t, manifest, &receipt)
	if receipt.Coverage == nil {
		t.Fatal("run lacks coverage rows distinguishing matched zero uses from absent selectors")
	}
	states := map[string]bool{}
	for _, row := range receipt.Coverage.Rows {
		if row.CheckID == nil {
			continue
		}
		id := *row.CheckID
		reason := "selector_unmatched"
		if id == "matched-empty" {
			reason = "operation_unresolved"
		}
		states[id] = row.State == "unknown" && (row.EntryID != nil) == (id == "matched-empty") && slices.Contains(row.Reasons, reason)
	}
	for _, id := range []string{"matched-empty", "absent-one", "absent-two"} {
		if !states[id] {
			t.Errorf("%s has no correctly qualified coverage row", id)
		}
	}
}

func TestCoverageProfile(t *testing.T) {
	root := t.TempDir()
	writeCoverageFixture(t, root, "browser.js", "document.body.innerHTML = location.hash;")
	policy := `[{"id":"matched-empty","selector":{"kind":"browser","category":"script","name":"browser.js"},"kind":"sql_query","fields":["id"],"validation":"integer","protection":"bound"}]`
	checks := t.TempDir()
	writeCoverageFixture(t, checks, "checks.json", policy)
	manifest, _, bundle := buildCoverageTestRun(t, root, "--checks", filepath.Join(checks, "checks.json"))
	var receipt analysis.RunManifest
	decodeCoverageFixture(t, manifest, &receipt)
	if receipt.Profile != analysis.RunCoverageProfile || receipt.Coverage == nil || receipt.Judgment == nil || receipt.Claims == nil {
		t.Fatalf("fresh opt-in receipt is missing the %q profile sections", analysis.RunCoverageProfile)
	}
	if receipt.Judgment.Stop.State != "disabled" || receipt.Judgment.Counts.TransportAttempts != 0 {
		t.Fatal("unjudged run fabricated decisions or physical attempts")
	}
	validateCoveragePair(t, bundle, manifest, "")
	for _, tc := range []struct {
		name, code string
		edit       func(*analysis.RunManifest)
	}{
		{"prior inputs", "", func(m *analysis.RunManifest) {
			m.Profile = analysis.RunInputsProfile
			m.Coverage, m.Claims, m.Judgment = nil, nil, nil
			m.Limits = append(m.Limits, "coverage_unrecorded")
			slices.Sort(m.Limits)
		}},
		{"prior report", "", func(m *analysis.RunManifest) {
			m.Profile = analysis.RunReportProfile
			m.Target, m.Scope, m.Coverage, m.Claims, m.Judgment = nil, nil, nil, nil, nil
			m.Limits = []string{"coverage_unrecorded", "inputs_unrecorded"}
			if m.Producer.BinarySHA256 == nil {
				m.Limits = append(m.Limits, "binary_sha256_unknown")
			}
			if m.Producer.BuildRevision == nil {
				m.Limits = append(m.Limits, "build_revision_unknown")
			}
			if m.Producer.ScannerVersion == nil {
				m.Limits = append(m.Limits, "scanner_version_unknown")
			}
			slices.Sort(m.Limits)
		}},
		{"impossible count", "invalid_reference", func(m *analysis.RunManifest) { m.Coverage.Counts.ContextualUses++ }},
		{"orphan row", "invalid_reference", func(m *analysis.RunManifest) {
			id := "entry:orphan"
			m.Coverage.Rows[0].EntryID = &id
		}},
		{"duplicate row", "invalid_reference", func(m *analysis.RunManifest) {
			m.Coverage.Rows = append(m.Coverage.Rows, m.Coverage.Rows[0])
			m.Coverage.Counts.Rows++
		}},
		{"non-completion cannot attest zero", "invalid_reference", func(m *analysis.RunManifest) {
			for i := range m.Coverage.Rows {
				if row := &m.Coverage.Rows[i]; row.CheckID != nil {
					row.State, row.Complete, row.Reasons = "checked_zero", true, []string{}
				}
			}
		}},
		{"orphan use", "invalid_reference", func(m *analysis.RunManifest) {
			m.Coverage.Rows[0].UseIDs = []string{"use:absent"}
		}},
		{"dropped event", "invalid_reference", func(m *analysis.RunManifest) {
			m.Coverage.Events = m.Coverage.Events[1:]
		}},
		{"input hash remains bound", "invalid_reference", func(m *analysis.RunManifest) { m.Target.InputsSHA256 = strings.Repeat("0", 64) }},
		{"nil section", "invalid_schema", func(m *analysis.RunManifest) { m.Claims = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var pair analysis.RunManifest
			decodeCoverageFixture(t, manifest, &pair)
			tc.edit(&pair)
			mutated, err := analysis.RunCanonicalJSON(pair)
			if err != nil {
				t.Fatal(err)
			}
			validateCoveragePair(t, bundle, mutated, tc.code)
		})
	}

	t.Run("duplicate nested wire before shape", func(t *testing.T) {
		mutated := bytes.Replace(manifest, []byte(`"selected_entries":1`), []byte(`"selected_entries":null,"selected_entries":1`), 1)
		if bytes.Equal(mutated, manifest) {
			t.Fatal("fixture lacks selected-entry count")
		}
		validateCoveragePair(t, bundle, mutated, "invalid_json")
	})
	t.Run("historical count projections", testHistoricalCoverageProjections)
}

func validateCoveragePair(t *testing.T, bundle string, data []byte, code string) {
	t.Helper()
	writeCoverageFixture(t, bundle, analysis.RunManifestName, string(data))
	var out, stderr bytes.Buffer
	result := Run([]string{"--validate-run", bundle}, &out, &stderr)
	switch {
	case code == "" && (result != 0 || !bytes.Contains(out.Bytes(), []byte(`"profile"`))):
		t.Fatalf("valid receipt exit %d: %s", result, &stderr)
	case code != "" && (result != 1 || !strings.Contains(stderr.String(), code) || out.Len() != 0):
		t.Fatalf("invalid receipt exit %d, want %s: %s", result, code, &stderr)
	}
}

func testHistoricalCoverageProjections(t *testing.T) {
	var uses, reps, folded, gaps, usesWithGaps, practices int
	statuses := map[string]int{}
	for _, sample := range []struct {
		name, digest                   string
		uses, reps, gaps, usesWithGaps int
	}{
		{"ThreatByte", "ec72fbebc3660babf8c84d7731e93f12f32e5b6b51619fe9aa3541e7193d3b17", 64, 64, 47, 38},
		{"juice-shop", "5878d455f6e60e75daa52611c0fa4d7fef21af38b994b595578a6ca176f7a9f2", 347, 210, 70, 292},
		{"nodejs-goof", "871733547012b6bdcd78ba883dcfbff99ce0c376956131e82af048d218068d8f", 36, 36, 0, 36},
		{"oss-oopssec-store", "8f70dfc0d6ac0eac82f4e9dce64b85174008fc2404026bc9a602634f8a98a1c7", 128, 95, 48, 126},
		{"python-insecure-app", "cab6724dfd1e7310e66eb1f5e2712c3033b52e046d76875f4eb8c7b54d679f1d", 2, 2, 0, 2},
		{"vuln-nextjs", "c8d6b8fc0f8426a71c8a5be0e671a44127169b3533ac525018de6d8f3aa8b31b", 54, 54, 0, 44},
		{"vuln-symfony", "08e5de8771afd74609f8633652f4e175050f8333194a862cef30f1b60f48a4cf", 84, 71, 0, 23},
		{"vulnerable-flask-app", "787391cf5ee397e5ffd73cbbc0cbe17f53990da77163f07f5eab4101af7cf2ce", 30, 30, 0, 23},
		{"vulnerable-typescript-app", "ee37c75a27f98045b7a4cea0e9f307542c71d7f39cff65b2118cea9fcee141ce", 27, 27, 0, 27},
	} {
		t.Run(sample.name, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("..", "testdata", "saved-reports", sample.name, "findings.json"))
			if err != nil {
				t.Fatal(err)
			}
			if fmt.Sprintf("%x", sha256.Sum256(raw)) != sample.digest {
				t.Fatal("historical sample digest changed")
			}
			// Project existing raw counts, including original OopsSec, without
			// claiming that it passes native publication or recording telemetry.
			saved, err := analysis.DecodeRunFindings(raw)
			if err != nil {
				t.Fatal(err)
			}
			p := analysis.ProjectCoverageCounts(saved)
			uses += p.ContextualUses
			reps += p.Representatives
			folded += p.FoldedMembers
			gaps += p.ReportGaps
			usesWithGaps += p.UsesWithGaps
			practices += p.PracticeObservations
			for status, count := range p.FindingsByStatus {
				statuses[status] += count
			}
			if p.ContextualUses != sample.uses || p.Representatives != sample.reps || p.FoldedMembers != sample.uses-sample.reps ||
				p.ReportGaps != sample.gaps || p.UsesWithGaps != sample.usesWithGaps || p.Rows != 0 {
				t.Fatalf("historical counts drifted: %+v", p)
			}
		})
	}
	wantStatuses := map[string]int{
		"confirmed_vulnerability": 174, "poor_practice": 5, "needs_review": 454,
		"needs_evidence": 48, "protected_for_claim": 86, "not_applicable": 5,
	}
	if uses != 772 || reps != 589 || folded != 183 || gaps != 165 || usesWithGaps != 611 || practices != 53 || !maps.Equal(statuses, wantStatuses) {
		t.Fatalf("historical totals: uses=%d representatives=%d folded=%d report gaps=%d uses with gaps=%d practices=%d statuses=%v",
			uses, reps, folded, gaps, usesWithGaps, practices, statuses)
	}
}

func buildCoverageTestRun(t *testing.T, root string, extra ...string) ([]byte, []byte, string) {
	t.Helper()
	dir := t.TempDir()
	args := append([]string{"--analyze", "--run-manifest", "--output-dir", dir}, extra...)
	var out, stderr bytes.Buffer
	if code := Run(append(args, root), &out, &stderr); code != 0 {
		t.Fatalf("fixture scan exit %d: %s", code, &stderr)
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*", "run-*", "scan-run.json"))
	if err != nil || len(paths) != 1 {
		t.Fatalf("expected one published receipt, got %d: %v", len(paths), err)
	}
	manifest, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Dir(paths[0])
	findings, err := os.ReadFile(filepath.Join(bundle, "findings.json"))
	if err != nil {
		t.Fatal(err)
	}
	return manifest, findings, bundle
}

func writeCoverageFixture(t *testing.T, dir, name, value string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
}

func decodeCoverageFixture(t *testing.T, data []byte, target any) {
	t.Helper()
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatal(err)
	}
}

func TestCoverageProfileAccounting(t *testing.T) {
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	t.Setenv("OPENAI_API_KEY", "synthetic-offline-key")
	t.Setenv("JUDGE_ONLY_FAMILY", "")
	t.Setenv("JUDGE_SKIP_FAMILY", "")
	root := "../internal/langjs/testdata/javascript/path-traversal"
	var reference []byte
	for _, record := range []bool{false, true} {
		destination := t.TempDir()
		stub := &coverageTestTransport{}
		http.DefaultTransport = stub
		args := []string{"--analyze", "--judge", "openai", "--judge-limit", "1", "--entry", "server.js", "--output-dir", destination}
		if record {
			args = append(args, "--run-manifest")
		}
		var out, stderr bytes.Buffer
		if code := Run(append(args, root), &out, &stderr); code != 1 || len(stub.requests) != 1 {
			t.Fatalf("offline stop exit %d, requests %d: %s", code, len(stub.requests), &stderr)
		}
		if strings.Contains(stderr.String(), "scan: judgment") != record {
			t.Errorf("manifest=%t, diagnostic %q", record, stderr.String())
		}
		if !record {
			reference = stub.requests[0]
			continue
		}
		if !bytes.Equal(reference, stub.requests[0]) {
			t.Fatal("recording changed the request payload")
		}
		paths, err := filepath.Glob(filepath.Join(destination, "*", "run-*", "scan-run.json"))
		if err != nil || len(paths) != 1 {
			t.Fatalf("expected one publishable manifest, got %d: %v", len(paths), err)
		}
		raw, err := os.ReadFile(paths[0])
		if err != nil {
			t.Fatal(err)
		}
		var m analysis.RunManifest
		decodeCoverageFixture(t, raw, &m)
		j := m.Judgment
		if j == nil || j.Stop.State != "stopped" || j.Counts.TransportAttempts != len(stub.requests) ||
			j.Counts.Failed != 1 || len(j.Attempts) != len(stub.requests) ||
			j.Attempts[0].RequestSHA256 != fmt.Sprintf("%x", sha256.Sum256(stub.requests[0])) {
			t.Fatalf("receipt does not reconcile actual transport attempts: %+v", j)
		}
		if !strings.Contains(stderr.String(), "failed=1") || !strings.Contains(stderr.String(), "transport_attempts=1") {
			t.Errorf("missing failed attempt in %q", stderr.String())
		}
		validateCoveragePair(t, filepath.Dir(paths[0]), raw, "")
	}
}

type coverageTestTransport struct {
	requests [][]byte
}

func (s *coverageTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	data, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	s.requests = append(s.requests, data)
	return &http.Response{StatusCode: http.StatusUnauthorized, Header: http.Header{},
		Body: io.NopCloser(strings.NewReader(`{"error":{"type":"invalid_api_key","message":"fixture" }}`)), Request: req}, nil
}

func TestCoverageFilteredCaller(t *testing.T) {
	root := t.TempDir()
	writeCoverageFixture(t, root, "server.js", `
const express = require('express');
const first = express(), second = express();
function shared(req, res) { res.send('fixture') }
first.get('/shared', shared);
second.get('/shared', shared);
`)
	raw, _, _ := buildCoverageTestRun(t, root, "--route", "/shared")
	var full analysis.RunManifest
	decodeCoverageFixture(t, raw, &full)
	selected := full.Scope.Applied.SelectedEntries
	if len(selected) != 2 {
		t.Fatalf("expected distinct entry IDs for both callers, got %d", len(selected))
	}
	raw, _, bundle := buildCoverageTestRun(t, root, "--entry-id", selected[0])
	var narrowed analysis.RunManifest
	decodeCoverageFixture(t, raw, &narrowed)
	index := slices.IndexFunc(full.Coverage.Rows, func(row analysis.CoverageRow) bool {
		return row.EntryID != nil && *row.EntryID == selected[1] && row.InvocationContextID != nil
	})
	if index < 0 {
		t.Fatal("full scan did not record the second invocation")
	}
	cut := full.Coverage.Rows[index]
	index = slices.IndexFunc(narrowed.Coverage.Rows, func(row analysis.CoverageRow) bool {
		return row.ID == cut.ID && row.State == "excluded" && !row.Complete && len(row.UseIDs) == 0 &&
			row.InvocationContextID != nil && *row.InvocationContextID == *cut.InvocationContextID
	})
	if index < 0 {
		t.Fatal("narrowed scope lost the second caller's exact invocation")
	}
	validateCoveragePair(t, bundle, raw, "")
}

func TestCoveragePythonUnresolvedCannotComplete(t *testing.T) {
	root := t.TempDir()
	writeCoverageFixture(t, root, "app.py", "from flask import Flask\napp = Flask(__name__)\n@app.route('/empty')\ndef fixture():\n    return 'empty'\n")
	policy := `[{"id":"policy","method":"GET","path":"/empty","kind":"sql_query","fields":["id"],"validation":"integer","protection":"bound"}]`
	checks := t.TempDir()
	writeCoverageFixture(t, checks, "checks.json", policy)
	raw, findings, bundle := buildCoverageTestRun(t, root, "--checks", filepath.Join(checks, "checks.json"))
	var m analysis.RunManifest
	decodeCoverageFixture(t, raw, &m)
	saved, err := analysis.DecodeRunFindings(findings)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.CheckMatches) != 1 || saved.CheckMatches[0].UseCount != 0 ||
		!slices.ContainsFunc(saved.Gaps, func(gap analysis.Gap) bool { return gap.Kind == "python_check_unresolved" }) {
		t.Fatal("fixture does not have a matched unresolved Python check")
	}
	match := saved.CheckMatches[0]
	validateCoveragePair(t, bundle, raw, "")
	events := saved.ObserveCoverageScope(nil)
	events = append(events, analysis.Observation{Surface: "http", EntryID: match.EntryID, InvocationContextID: match.InvocationContextID, CheckID: match.CheckID, State: "completed"})
	forged, err := analysis.BuildCoverage(saved, events)
	if err != nil {
		t.Fatal(err)
	}
	forged.Counts.BlockedClaims = m.Coverage.Counts.BlockedClaims
	m.Coverage = &forged
	m.Claims = analysis.DescribeClaims(saved, forged.Rows)
	raw, err = analysis.RunCanonicalJSON(m)
	if err != nil {
		t.Fatal(err)
	}
	validateCoveragePair(t, bundle, raw, "invalid_reference")
}

func TestCoverageCompletedPythonChecks(t *testing.T) {
	root := t.TempDir()
	source := `from flask import Flask, request
import sqlite3
app = Flask(__name__)

def fetch(value):
    db = sqlite3.connect(":memory:")
    return db.execute("SELECT ?", (value,)).fetchall()

@app.get("/one")
def one():
    return str(fetch(request.args["id"]))

@app.get("/two")
def two():
    return str(fetch(request.args["id"]))
`
	writeCoverageFixture(t, root, "app.py", source)
	checks := t.TempDir()
	policy := `[{"id":"one-policy","method":"GET","path":"/one","kind":"sql_query","fields":["id"],"validation":"integer","protection":"bound"},{"id":"two-policy","method":"GET","path":"/two","kind":"sql_query","fields":["id"],"validation":"integer","protection":"bound"}]`
	writeCoverageFixture(t, checks, "checks.json", policy)
	file := filepath.Join(checks, "checks.json")
	raw, findings, bundle := buildCoverageTestRun(t, root, "--checks", file)
	var manifest analysis.RunManifest
	decodeCoverageFixture(t, raw, &manifest)
	saved, err := analysis.DecodeRunFindings(findings)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.CheckMatches) != 2 || len(saved.Uses) != 2 {
		t.Fatalf("fixture must contain two matching SQL operations, matches=%d uses=%d", len(saved.CheckMatches), len(saved.Uses))
	}
	if manifest.Coverage.Counts.Representatives != 1 || manifest.Coverage.Counts.FoldedMembers != 1 {
		t.Fatal("two scoped callers at one helper must remain one display group")
	}
	validateCoveragePair(t, bundle, raw, "")

	for _, check := range []string{"one-policy", "two-policy"} {
		i := slices.IndexFunc(manifest.Coverage.Rows, func(row analysis.CoverageRow) bool {
			return row.CheckID != nil && *row.CheckID == check && row.State == "observed" && row.Complete && len(row.UseIDs) == 1
		})
		if i < 0 {
			t.Errorf("missing affirmative completed coverage for %s", check)
		}
	}
	for _, tc := range []struct {
		name string
		edit func(*analysis.CandidateUse, analysis.CandidateUse)
	}{
		{"query evidence masquerades as parameters", func(u *analysis.CandidateUse, other analysis.CandidateUse) {
			u.Completeness.Evidence["bound_parameters"] = u.Completeness.Evidence["query_text"]
		}},
		{"query span relabeled as parameters", func(u *analysis.CandidateUse, other analysis.CandidateUse) {
			argument := u.Completeness.Evidence["query_text"][0]
			argument.Kind = "bound_parameters"
			u.Completeness.Evidence["bound_parameters"] = []analysis.Evidence{argument}
		}},
		{"parameter flow mislabelled as SQL text", func(u *analysis.CandidateUse, other analysis.CandidateUse) {
			u.Dependencies[0].SinkSlot = "sql_text"
		}},
		{"check selector points elsewhere", func(u *analysis.CandidateUse, other analysis.CandidateUse) {
			u.Check.Selector.Path = "/unrelated"
		}},
		{"other caller invoked_callable", func(u *analysis.CandidateUse, other analysis.CandidateUse) {
			u.Completeness.Evidence["invoked_callable"] = other.Completeness.Evidence["invoked_callable"]
		}},
		{"other caller entry_registration", func(u *analysis.CandidateUse, other analysis.CandidateUse) {
			u.Completeness.Evidence["entry_registration"] = other.Completeness.Evidence["entry_registration"]
		}},
		{"other caller dispatch_binding", func(u *analysis.CandidateUse, other analysis.CandidateUse) {
			u.Completeness.Evidence["dispatch_binding"] = other.Completeness.Evidence["dispatch_binding"]
		}},
		{"other caller invocation_binding", func(u *analysis.CandidateUse, other analysis.CandidateUse) {
			u.Completeness.Evidence["invocation_binding"] = other.Completeness.Evidence["invocation_binding"]
		}},
		{"unrelated caller source", func(u *analysis.CandidateUse, other analysis.CandidateUse) {
			u.Dependencies = other.Dependencies
			u.Completeness.Evidence["input_source"] = other.Completeness.Evidence["input_source"]
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := analysis.DecodeRunFindings(findings)
			if err != nil {
				t.Fatal(err)
			}
			one := slices.IndexFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Check.ID == "one-policy" })
			two := slices.IndexFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Check.ID == "two-policy" })
			tc.edit(&r.Uses[one], r.Uses[two])
			rebindCoverageFindings(t, bundle, findings, manifest, r)
		})
	}
	t.Run("ordinary findings parity", func(t *testing.T) {
		output := t.TempDir()
		var stdout, stderr bytes.Buffer
		code := Run([]string{"--analyze", "--output-dir", output, "--checks", file, root}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("ordinary scan exit %d: %s", code, &stderr)
		}
		paths, err := filepath.Glob(filepath.Join(output, "*", "run-*", analysis.RunFindingsName))
		if err != nil || len(paths) != 1 {
			t.Fatalf("ordinary findings paths: %v, %v", paths, err)
		}
		b, err := os.ReadFile(paths[0])
		if err != nil || !bytes.Equal(b, findings) {
			t.Fatalf("ordinary findings bytes changed: %v", err)
		}
	})
	t.Run("same declarations narrowed route", func(t *testing.T) {
		b, _, run := buildCoverageTestRun(t, root, "--checks", file, "--route", "/one")
		var m analysis.RunManifest
		decodeCoverageFixture(t, b, &m)
		for _, tc := range []struct {
			check, state string
			complete     bool
		}{
			{"one-policy", "observed", true}, {"two-policy", "excluded", false},
		} {
			if !slices.ContainsFunc(m.Coverage.Rows, func(row analysis.CoverageRow) bool {
				return row.CheckID != nil && *row.CheckID == tc.check && row.State == tc.state && row.Complete == tc.complete
			}) {
				t.Errorf("narrowed result lost %s %s", tc.check, tc.state)
			}
		}
		validateCoveragePair(t, run, b, "")
	})
	t.Run("same operation unresolved operand", func(t *testing.T) {
		openCall := strings.Replace(source, `def two():
    return str(fetch(request.args["id"]))`, `def two():
    return str(fetch(runtime_value(request.args["id"])))`, 1)
		writeCoverageFixture(t, root, "app.py", openCall)
		b, f, run := buildCoverageTestRun(t, root, "--checks", file)
		var m analysis.RunManifest
		decodeCoverageFixture(t, b, &m)
		report, err := analysis.DecodeRunFindings(f)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(report.Uses, func(u analysis.CandidateUse) bool {
			return u.Check != nil && u.Check.ID == "two-policy" && slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "python_call_unresolved" })
		}) {
			t.Fatal("negative control lost its attached operation and unresolved typed operand")
		}
		if !slices.ContainsFunc(m.Coverage.Rows, func(row analysis.CoverageRow) bool {
			return row.CheckID != nil && *row.CheckID == "two-policy" && !row.Complete && row.State == "observed" && len(row.UseIDs) == 1
		}) {
			t.Fatal("operation with an unresolved operand falsely recorded completion")
		}
		validateCoveragePair(t, run, b, "")
		events := report.ObserveCoverageScope(nil)
		for _, match := range report.CheckMatches {
			if match.CheckID == "two-policy" {
				events = append(events, analysis.Observation{Surface: "http", EntryID: match.EntryID,
					InvocationContextID: match.InvocationContextID, CheckID: match.CheckID, State: "completed"})
			}
		}
		forged, err := analysis.BuildCoverage(report, events)
		if err != nil {
			t.Fatal(err)
		}
		forged.Counts.BlockedClaims = m.Coverage.Counts.BlockedClaims
		m.Coverage, m.Claims = &forged, analysis.DescribeClaims(report, forged.Rows)
		edited, err := analysis.RunCanonicalJSON(m)
		if err != nil {
			t.Fatal(err)
		}
		validateCoveragePair(t, run, edited, "invalid_reference")
	})
}

func rebindCoverageFindings(t *testing.T, bundle string, findings []byte, original analysis.RunManifest, r *analysis.AnalysisReport) {
	t.Helper()
	payload, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	payload = append(payload, '\n')
	m := original
	m.Artifact.Bytes = int64(len(payload))
	m.Artifact.SHA256 = fmt.Sprintf("%x", sha256.Sum256(payload))
	m.Claims = analysis.DescribeClaims(r, m.Coverage.Rows)
	receipt, err := analysis.RunCanonicalJSON(m)
	if err != nil {
		t.Fatal(err)
	}
	defer writeCoverageFixture(t, bundle, analysis.RunFindingsName, string(findings))
	writeCoverageFixture(t, bundle, analysis.RunFindingsName, string(payload))
	validateCoveragePair(t, bundle, receipt, "invalid_reference")
}

func TestCoverageDistinctPythonOperationWitnesses(t *testing.T) {
	root := t.TempDir()
	writeCoverageFixture(t, root, "app.py", `from flask import Flask, request
import sqlite3
app = Flask(__name__)
@app.get("/one")
def one():
    db = sqlite3.connect(":memory:")
    return str(db.execute("SELECT ?", (request.args["id"],)).fetchall())
@app.get("/two")
def two():
    db = sqlite3.connect(":memory:")
    return str(db.execute("SELECT ?", (request.args["id"],)).fetchall())
`)
	checks := t.TempDir()
	writeCoverageFixture(t, checks, "checks.json", `[{"id":"one-policy","method":"GET","path":"/one","kind":"sql_query","fields":["id"],"validation":"integer","protection":"bound"},{"id":"two-policy","method":"GET","path":"/two","kind":"sql_query","fields":["id"],"validation":"integer","protection":"bound"}]`)
	raw, findings, bundle := buildCoverageTestRun(t, root, "--checks", filepath.Join(checks, "checks.json"))
	var m analysis.RunManifest
	decodeCoverageFixture(t, raw, &m)
	for _, role := range []string{"sink_binding", "query_text", "bound_parameters", "control_flow", "invoked_callable", "input_source"} {
		t.Run(role, func(t *testing.T) {
			r, err := analysis.DecodeRunFindings(findings)
			if err != nil {
				t.Fatal(err)
			}
			if len(r.Uses) != 2 || r.Uses[0].Sink.Span == r.Uses[1].Sink.Span {
				t.Fatal("two distinct operations needed")
			}
			if !slices.ContainsFunc(m.Coverage.Rows, func(row analysis.CoverageRow) bool { return row.CheckID != nil && row.Complete }) || len(r.Uses[1].Completeness.Evidence[role]) == 0 {
				t.Fatalf("missing affirmative control for %s", role)
			}
			r.Uses[0].Completeness.Evidence[role] = r.Uses[1].Completeness.Evidence[role]
			rebindCoverageFindings(t, bundle, findings, m, r)
		})
	}
}
func TestCoverageEmptyCompletedCheckRejected(t *testing.T) {
	root := t.TempDir()
	writeCoverageFixture(t, root, "app.py", `from flask import Flask, request
import sqlite3
app = Flask(__name__)

@app.get("/value")
def value():
    db = sqlite3.connect(":memory:")
    return str(db.execute("SELECT ?", (request.args["id"],)).fetchall())
`)
	raw, findings, bundle := buildCoverageTestRun(t, root)
	var m analysis.RunManifest
	decodeCoverageFixture(t, raw, &m)
	saved, err := analysis.DecodeRunFindings(findings)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Uses) != 1 || len(saved.CheckMatches) != 0 {
		t.Fatal("fixture needs an unscoped SQLite use")
	}
	saved.Uses[0].Check = nil
	findings, err = json.MarshalIndent(saved, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	findings = append(findings, '\n')
	m.Artifact.Bytes = int64(len(findings))
	m.Artifact.SHA256 = fmt.Sprintf("%x", sha256.Sum256(findings))
	u := saved.Uses[0]
	empty := ""
	m.Coverage.Events = append([]analysis.CoverageEvent{{Surface: "http", EntryID: &u.EntryID,
		InvocationContextID: &u.InvocationContextID, CheckID: &empty, State: "completed"}}, m.Coverage.Events...)
	raw, err = analysis.RunCanonicalJSON(m)
	if err != nil {
		t.Fatal(err)
	}
	writeCoverageFixture(t, bundle, analysis.RunFindingsName, string(findings))
	validateCoveragePair(t, bundle, raw, "invalid_reference")
}

func TestSkippedJudgmentSummary(t *testing.T) {
	var uses []analysis.JudgmentUse
	for _, code := range []string{"request_preflight", "family_filter", "request_cap", "family_filter", "observation_only", "evidence_gate"} {
		uses = append(uses, analysis.JudgmentUse{UseID: "private", Outcome: "skipped", Reason: &code})
	}
	reason := "assessment_failed"
	uses = append(uses, analysis.JudgmentUse{Outcome: "failed", Reason: &reason})
	const want = " skipped_by_reason[evidence_gate=1,family_filter=2,observation_only=1,request_cap=1,request_preflight=1]"
	if got := skippedJudgmentSummary(uses); got != want {
		t.Fatalf("skip breakdown = %q, want %q", got, want)
	}
}

func TestPublishedJudgmentSummary(t *testing.T) {
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	stub := &coverageTestTransport{}
	http.DefaultTransport = stub
	t.Setenv("OPENAI_API_KEY", "synthetic-offline-key")
	t.Setenv("JUDGE_ONLY_FAMILY", "")
	t.Setenv("JUDGE_SKIP_FAMILY", "")
	root := t.TempDir()
	writeCoverageFixture(t, root, "server.js", `
const express = require('express');
const app = express();
app.post('/login/auth', (req, res) => {
  console.log('Login attempted');
  res.send('ok');
});`)
	for _, enabled := range []bool{false, true} {
		var out, stderr bytes.Buffer
		args := []string{"--analyze", "--run-manifest", "--json", "--output-dir", t.TempDir(), "--entry", "server.js"}
		if enabled {
			args = append(args, "--judge", "openai", "--only-family", "logging")
		}
		if code := Run(append(args, root), &out, &stderr); code != exitOK || len(stub.requests) != 0 || !json.Valid(out.Bytes()) {
			t.Fatalf("unexpected exit %d, requests %d, stderr %s", code, len(stub.requests), &stderr)
		}
		if strings.Contains(stderr.String(), "scan: judgment") != enabled {
			t.Errorf("judge enabled=%t, diagnostic %q", enabled, stderr.String())
		}
		if strings.Contains(stderr.String(), "skipped_by_reason") {
			t.Errorf("unexpected skip breakdown without skipped uses: %q", stderr.String())
		}
		if enabled && !strings.Contains(stderr.String(), "completed=0 reused=0 skipped=0 failed=0 not_run=0 transport_attempts=0") {
			t.Errorf("missing zero-use accounting in %q", stderr.String())
		}
	}
}

func TestPublishedSkippedJudgments(t *testing.T) {
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	stub := &coverageTestTransport{}
	http.DefaultTransport = stub
	t.Setenv("OPENAI_API_KEY", "synthetic-offline-key")
	t.Setenv("JUDGE_ONLY_FAMILY", "")
	t.Setenv("JUDGE_SKIP_FAMILY", "")
	var out, stderr bytes.Buffer
	args := []string{"--analyze", "--run-manifest", "--output-dir", t.TempDir(), "--entry", "server.js",
		"--judge", "openai", "--only-family", "logging", "../internal/langjs/testdata/javascript/path-traversal"}
	if code := Run(args, &out, &stderr); code != exitOK || len(stub.requests) != 0 {
		t.Fatalf("unexpected exit %d, requests %d, stderr %s", code, len(stub.requests), &stderr)
	}
	if !strings.Contains(stderr.String(), "completed=0 reused=0 skipped=") || strings.Contains(stderr.String(), "skipped=0") ||
		!strings.Contains(stderr.String(), "transport_attempts=0") || !strings.Contains(stderr.String(), "judgment.uses") {
		t.Fatalf("missing skipped judgment diagnostic in %q", stderr.String())
	}
	// This selection excludes every use by family. The reason counts partition
	// the skipped total, even when no model request was made.
	_, tail, found := strings.Cut(stderr.String(), " skipped=")
	total, _, _ := strings.Cut(tail, " ")
	if !found || !strings.Contains(stderr.String(), " skipped_by_reason[family_filter="+total+"]") {
		t.Fatalf("missing family filter count for skipped uses in %q", stderr.String())
	}
}
