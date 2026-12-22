package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// evidenceRun audits a fixture under testdata/evidence, with overlay files copied over it,
// against the fake tools and returns the bundle directory and the run's exit code.
func evidenceRun(t *testing.T, fixture, overlay string, flags ...string) (string, int) {
	t.Helper()
	dir := t.TempDir()
	target := cloneFixture(t, dir, filepath.Join("evidence", fixture))
	if overlay != "" {
		copyTree(t, filepath.Join("../testdata/evidence", overlay), target)
	}
	out := filepath.Join(dir, "bundle")
	r := invoke(ownEnv(t, testEnv()), append([]string{"run", "--target", target, "--out", out, "--no-input"}, flags...)...)
	if _, err := os.Stat(filepath.Join(out, "findings.json")); err != nil {
		t.Fatalf("audit run wrote no bundle: exit %d\n%s", r.code, r.stderr)
	}
	return out, r.code
}

// savedEvidence reads a bundle's evidence.json, checks it against the published schema and
// against the rebuild audit query evidence prints, and decodes it strictly.
func savedEvidence(t *testing.T, out string) evidence.Evidence {
	t.Helper()
	data := get(t, filepath.Join(out, evidenceName))
	if err := schema.Validate(schema.Evidence, data, schema.Current); err != nil {
		t.Fatalf("evidence.json breaks its schema: %v", err)
	}
	if rebuilt := queryOK(t, "evidence", "--bundle", out); rebuilt != string(data) {
		t.Fatalf("audit query evidence differs from the saved evidence.json")
	}
	var e evidence.Evidence
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&e); err != nil {
		t.Fatal(err)
	}
	return e
}

// countKey writes a count as the README keys do: `value (covered/total)` or
// `null:reason (covered/total)`.
func countKey(c evidence.Count) string {
	if c.Value == nil {
		return fmt.Sprintf("null:%s (%d/%d)", deref(c.Reason), c.ProjectsCovered, c.ProjectsTotal)
	}
	return fmt.Sprintf("%d (%d/%d)", *c.Value, c.ProjectsCovered, c.ProjectsTotal)
}

func deref(s *string) string {
	if s == nil {
		return "<nil>"
	}
	return *s
}

// scopeKey lists one scope's four counts in unit order.
func scopeKey(s evidence.ScopeCounts) string {
	return strings.Join([]string{countKey(s.AffectedCopies), countKey(s.AdvisoryAssociations), countKey(s.AffectedRecords),
		countKey(s.DistinctAdvisories)}, " | ")
}

func TestEvidenceUnits(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	scopeNull := "null:scope_not_audited (0/1)"
	unknownRecords := "null:record_scope_not_tracked (0/1)"
	noCopies := "null:copies_not_computed (0/1)"
	for _, tc := range []struct {
		name                 string
		bundle               func(t *testing.T) string
		all, prod, dev, unkn string
		precision            string
		overlap              string
		limits               []string
	}{
		{name: "npm all", bundle: func(t *testing.T) string { out, _ := evidenceRun(t, "units/npm", ""); return out },
			all: "5 (1/1) | 6 (1/1) | 4 (1/1) | 5 (1/1)", prod: "3 (1/1) | 4 (1/1) | 3 (1/1) | 4 (1/1)",
			dev: "1 (1/1) | 1 (1/1) | 1 (1/1) | 1 (1/1)", unkn: "1 (1/1) | 1 (1/1) | " + unknownRecords + " | " + unknownRecords,
			precision: "copy", overlap: "0 1 1 0"},
		{name: "npm prod", bundle: func(t *testing.T) string { out, _ := evidenceRun(t, "units/npm", "", "--scope", "prod"); return out },
			all:  strings.Repeat(scopeNull+" | ", 3) + scopeNull,
			prod: "3 (1/1) | 4 (1/1) | 3 (1/1) | 4 (1/1)", dev: strings.Repeat(scopeNull+" | ", 3) + scopeNull,
			unkn: strings.Repeat(scopeNull+" | ", 3) + scopeNull, precision: "copy", overlap: "null:scope_not_audited 1 1 0",
			limits: []string{"scope_not_audited:all", "scope_not_audited:dev", "scope_not_audited:unknown"}},
		{name: "pnpm all", bundle: func(t *testing.T) string { out, _ := evidenceRun(t, "units/pnpm", ""); return out },
			all: "2 (1/1) | 2 (1/1) | 2 (1/1) | 2 (1/1)", prod: "1 (1/1) | 1 (1/1) | 1 (1/1) | 1 (1/1)",
			dev: "1 (1/1) | 1 (1/1) | 1 (1/1) | 1 (1/1)", unkn: "0 (1/1) | 0 (1/1) | " + unknownRecords + " | " + unknownRecords,
			precision: "copy", overlap: "0 0 0 1"},
		{name: "composer record precision", bundle: func(t *testing.T) string { return composerBundle(t, "before", 1, 1, true) },
			all: noCopies + " | 2 (1/1) | 2 (1/1) | 2 (1/1)", prod: noCopies + " | 1 (1/1) | 1 (1/1) | 1 (1/1)",
			dev: noCopies + " | 1 (1/1) | 1 (1/1) | 1 (1/1)", unkn: noCopies + " | " + unknownRecords + " | " + unknownRecords + " | " + unknownRecords,
			precision: "record", overlap: "0 null:copies_not_computed null:copies_not_computed null:copies_not_computed",
			limits: []string{"locations_record_precision:."}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := savedEvidence(t, tc.bundle(t))
			s := e.Exposure.Scopes
			for scope, got := range map[string][2]string{"all": {scopeKey(s.All), tc.all}, "prod": {scopeKey(s.Prod), tc.prod},
				"dev": {scopeKey(s.Dev), tc.dev}, "unknown": {scopeKey(s.Unknown), tc.unkn}} {
				if got[0] != got[1] {
					t.Errorf("%s:\n got %s\nwant %s", scope, got[0], got[1])
				}
			}
			if p := e.Exposure.AssociationPrecision; len(p) != 1 || p[0].Precision != tc.precision {
				t.Errorf("association precision %+v, want %s", p, tc.precision)
			}
			var overlap []string
			for _, o := range e.Exposure.Overlap {
				if o.Value != nil {
					overlap = append(overlap, fmt.Sprint(*o.Value))
				} else {
					overlap = append(overlap, "null:"+deref(o.Reason))
				}
			}
			if got := strings.Join(overlap, " "); got != tc.overlap {
				t.Errorf("overlap %s, want %s", got, tc.overlap)
			}
			for _, limit := range tc.limits {
				if !slices.Contains(e.Limits, limit) {
					t.Errorf("limits %v lack %s", e.Limits, limit)
				}
			}
			checkNoUnitSum(t, s)
		})
	}
}

// checkNoUnitSum fails when a scope's value equals the sum of two different units of the same
// scope, other than a zero sum.
func checkNoUnitSum(t *testing.T, s evidence.Scopes) {
	t.Helper()
	for _, counts := range []evidence.ScopeCounts{s.All, s.Prod, s.Dev, s.Unknown} {
		values := []*int{counts.AffectedCopies.Value, counts.AdvisoryAssociations.Value, counts.AffectedRecords.Value, counts.DistinctAdvisories.Value}
		for i, a := range values {
			for j, b := range values {
				for k, c := range values {
					if i < j && k != i && k != j && a != nil && b != nil && c != nil && *a+*b == *c && *c != 0 && *a != 0 && *b != 0 {
						t.Errorf("unit %d equals the sum of units %d and %d", k, i, j)
					}
				}
			}
		}
	}
}

func TestEvidenceLocations(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	out, _ := evidenceRun(t, "units/npm", "")
	e := savedEvidence(t, out)
	want := []string{
		"node_modules/a/node_modules/vuln prod affected roots[package.json a 1.0.0] parents[a 1.0.0 ^1.0.0] [GHSA-ev01-aaaa-aaaa] lockfile",
		"node_modules/b/node_modules/vuln prod affected roots[package.json b 1.0.0] parents[b 1.0.0 1.0.0] [GHSA-ev01-aaaa-aaaa] lockfile",
		"node_modules/devonly dev affected roots[package.json d 1.0.0] parents[d 1.0.0 ^1.0.0] [GHSA-ev04-aaaa-aaaa] lockfile",
		"node_modules/shared prod affected roots[package.json a 1.0.0, package.json b 1.0.0] parents[a 1.0.0 ^1.0.0, b 1.0.0 ~1.0.0] [GHSA-ev02-aaaa-aaaa GHSA-ev03-aaaa-aaaa] lockfile",
		"node_modules/uk unknown affected roots[package.json u 1.0.0] parents[u 1.0.0 ^1.0.0] [GHSA-ev05-aaaa-aaaa] lockfile",
	}
	var got []string
	for _, row := range e.Locations.Rows {
		var roots, parents []string
		for _, r := range row.Roots {
			roots = append(roots, r.Manifest+" "+r.Name+" "+deref(r.Range))
		}
		for _, p := range row.Parents {
			parents = append(parents, p.Name+" "+deref(p.Version)+" "+deref(p.Range))
		}
		if row.RootsTotal != len(row.Roots) || row.ParentsTotal != len(row.Parents) || row.Project != "." || deref(row.Version) != "1.0.0" {
			t.Errorf("row %+v: totals, project or version", row)
		}
		got = append(got, fmt.Sprintf("%s %s %s roots[%s] parents[%s] %v %s", locationOf(t, out, deref(row.Copy)), row.Scope, row.Status,
			strings.Join(roots, ", "), strings.Join(parents, ", "), row.Advisories, row.Origin))
	}
	if !slices.Equal(got, want) {
		t.Errorf("rows:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if e.Locations.Omitted != 0 || e.Locations.Cut != 0 {
		t.Errorf("omitted %d cut %d", e.Locations.Omitted, e.Locations.Cut)
	}
}

// locationOf resolves a copy ID to its locator through audit query copy.
func locationOf(t *testing.T, out, id string) string {
	t.Helper()
	var line struct {
		Locator string `json:"locator"`
	}
	if err := json.Unmarshal([]byte(queryOK(t, "copy", id, "--bundle", out)), &line); err != nil {
		t.Fatal(err)
	}
	return line.Locator
}

// detectorRows lists a bundle's detector rows as `scope state reason next`.
func detectorRows(e evidence.Evidence) []string {
	var rows []string
	for _, r := range e.Sources {
		if r.Role == "detector" {
			rows = append(rows, strings.Join([]string{r.Project, r.Scope, r.State, deref(r.Reason), deref(r.NextStep)}, " "))
		}
	}
	return rows
}

func TestEvidenceSourceStates(t *testing.T) {
	parallel(t)
	nullAll := "null:detector_not_complete (0/1)"
	for _, tc := range []struct {
		name      string
		tools     []string
		fixture   string
		overlay   string
		rows      []string
		nullCount bool
	}{
		{"accepted passes", []string{"npm"}, "units/npm", "", []string{". all matches <nil> <nil>", ". prod matches <nil> <nil>"}, false},
		{"failed detector is null not zero", []string{"npm"}, "units/npm", "sources/failed",
			[]string{". all failed exit_code rerun_source", ". prod failed exit_code rerun_source"}, true},
		{"production pass rejected", []string{"npm"}, "units/npm", "sources/prod-rejected",
			[]string{". all partial production_pass_not_accepted rerun_source", ". prod failed exit_code rerun_source"}, true},
		{"tool not on PATH", []string{"pnpm"}, "units/npm", "",
			[]string{". all missing_input tool_unavailable install_tool", ". prod missing_input tool_unavailable install_tool"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeTools(t, tc.tools...)
			out, _ := evidenceRun(t, tc.fixture, tc.overlay)
			e := savedEvidence(t, out)
			if got := detectorRows(e); !slices.Equal(got, tc.rows) {
				t.Errorf("detector rows %q, want %q", got, tc.rows)
			}
			for _, r := range e.Sources {
				if r.Role == "enrichment" && (r.State != "missing_input" || r.NextStep == nil) {
					t.Errorf("offline enrichment row %+v", r)
				}
			}
			if e.Complete {
				t.Error("an offline run is complete")
			}
			all := e.Exposure.Scopes.All
			for _, c := range []evidence.Count{all.AffectedCopies, all.AdvisoryAssociations, all.AffectedRecords, all.DistinctAdvisories} {
				if got := countKey(c); tc.nullCount && got != nullAll || !tc.nullCount && c.Value == nil {
					t.Errorf("count %s", got)
				}
			}
		})
	}
	// Normalization marks a Python project failed when one of its inputs fails and keeps the
	// other inputs' records; the detector is partial and its counts stand.
	t.Run("one of several Python inputs failed", func(t *testing.T) {
		setenv(t, "PATH", t.TempDir())
		root := t.TempDir()
		target := filepath.Join(root, "target")
		put(t, filepath.Join(target, "app", "uv.lock"), fixture(t, "osv-scanner/uv", "uv.lock"))
		put(t, filepath.Join(target, "app", "poetry.lock"), fixture(t, "osv-scanner/poetry", "poetry.lock"))
		put(t, filepath.Join(root, "uv.json"), fixture(t, "osv-scanner/uv", "audit.json"))
		put(t, filepath.Join(root, "bad.json"), []byte("{bad"))
		out := filepath.Join(root, "out")
		expect(t, 3, testEnv(), "ingest", "--target", target, "--out", out,
			"--osv-python", "app::uv.lock="+filepath.Join(root, "uv.json"), "--osv-python", "app::poetry.lock="+filepath.Join(root, "bad.json"))
		if p := findings(t, out).Projects[0]; p.Status != "failed" || p.PythonInputs[0].Status == p.PythonInputs[1].Status {
			t.Fatalf("fixture lost its mixed inputs: %+v", p)
		}
		e := savedEvidence(t, out)
		want := []string{"app all partial python_input_failed rerun_source", "app prod partial python_input_failed rerun_source"}
		if got := detectorRows(e); !slices.Equal(got, want) {
			t.Errorf("detector rows %q, want %q", got, want)
		}
		all := e.Exposure.Scopes.All
		if all.AffectedRecords.Value == nil || *all.AffectedRecords.Value == 0 || all.AffectedRecords.ProjectsCovered != 1 {
			t.Errorf("records %s, want the audited input's records", countKey(all.AffectedRecords))
		}
		if e.Complete {
			t.Error("complete with a partial detector")
		}
	})
	t.Run("identical responses keep two receipts", func(t *testing.T) {
		fakeTools(t, "npm", "pnpm")
		e := savedEvidence(t, auditFixture(t, "npm/base", ""))
		var digests []string
		for _, r := range e.Sources {
			if r.Role == "detector" {
				digests = append(digests, r.Scope+" "+deref(r.ResponseSHA256))
			}
		}
		if len(digests) != 2 || strings.Fields(digests[0])[1] != strings.Fields(digests[1])[1] {
			t.Errorf("receipts %v, want two rows with one digest", digests)
		}
	})
}

func TestEvidenceFeedIdentity(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	out, _ := evidenceRun(t, "units/npm", "")
	e := savedEvidence(t, out)
	run := struct {
		Projects []struct {
			Passes []struct {
				Scope string `json:"scope"`
				Input struct {
					SHA256 string `json:"sha256"`
				} `json:"input"`
			} `json:"passes"`
		} `json:"projects"`
	}{}
	if err := json.Unmarshal(get(t, filepath.Join(out, "raw", "run.json")), &run); err != nil {
		t.Fatal(err)
	}
	for _, r := range e.Sources {
		switch r.Role {
		case "detector":
			want := ""
			for _, pass := range run.Projects[0].Passes {
				if pass.Scope == r.Scope {
					want = pass.Input.SHA256
				}
			}
			if r.Feed.Identity != "npm-registry-advisories" || r.Feed.Snapshot != nil || deref(r.Feed.SnapshotReason) != "live_source" ||
				deref(r.ResponseSHA256) != want || deref(r.ResponseGranularity) != "pass" || deref(r.ToolVersion) != "12.2.0" {
				t.Errorf("detector row %+v", r)
			}
			if r.Acquired == nil || r.Acquired.To != "2026-11-29T12:00:00Z" || r.Acquired.Basis != "upper_bound_bundle_written" {
				t.Errorf("detector acquired %+v", r.Acquired)
			}
		case "enrichment":
			if r.ResponseSHA256 != nil || !slices.Equal(r.Gaps, []string{"response_not_captured"}) ||
				!slices.Contains(e.Limits, "response_not_captured:"+r.Source) {
				t.Errorf("enrichment row %+v", r)
			}
		}
	}
	t.Run("frozen fixture", func(t *testing.T) {
		dir := t.TempDir()
		context := frozenContext(t, dir, "npm", "frozen", nil,
			"../testdata/compare/npm/base/all.json", "../testdata/compare/npm/base/prod.json")
		e := savedEvidence(t, auditFixture(t, "npm/base", context))
		for _, r := range e.Sources {
			if r.Role == "detector" && (deref(r.Feed.Snapshot) != digest([]byte(fixtureContent)) || r.Feed.SnapshotReason != nil) {
				t.Errorf("frozen detector feed %+v", r.Feed)
			}
		}
	})
}

// TestEvidenceCompleteRun audits against the fixture advisory services: every source answers,
// so only informational limits remain and the evidence is complete. The offline run of the
// same fixture stays incomplete (TestEvidenceSourceStates).
func TestEvidenceCompleteRun(t *testing.T) {
	parallel(t)
	setenv(t, cachedir.EnvVar, t.TempDir())
	setenv(t, "NVD_API_KEY", "test-capture-key")
	fakeTools(t, "npm", "pnpm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, filepath.Join("evidence", "units", "npm"))
	out := filepath.Join(dir, "bundle")
	expect(t, 0, newAuditStubs(t).env(), "run", "--target", target, "--out", out, "--no-input")
	e := savedEvidence(t, out)
	want := []string{"response_not_captured:epss", "response_not_captured:kev", "response_not_captured:nvd", "response_not_captured:osv", "single_detector"}
	if !e.Complete || !slices.Equal(e.Limits, want) {
		t.Fatalf("complete %v, limits %v; want complete with %v", e.Complete, e.Limits, want)
	}
	if summary := string(get(t, filepath.Join(out, "summary.md"))); !strings.Contains(summary, "Evidence complete: yes, 5 limits.") {
		t.Error("summary.md does not state the complete evidence")
	}
}

// TestEvidenceLimit lowers the file cap below the sections that are never cut: the run writes
// no evidence.json and says so in both views, the query fails with evidence_limit, and the
// bundle validates as one without the file.
func TestEvidenceLimit(t *testing.T) {
	fakeTools(t, "npm", "pnpm")
	serial(t)
	defer func(limit int) { evidence.FileLimit = limit }(evidence.FileLimit)
	evidence.FileLimit = 512
	out, code := evidenceRun(t, "units/npm", "")
	if code != 0 {
		t.Fatalf("run exit %d", code)
	}
	if _, err := os.Stat(filepath.Join(out, evidenceName)); !os.IsNotExist(err) {
		t.Fatalf("evidence.json written over its cap: %v", err)
	}
	for _, file := range []string{"summary.md", "report.html"} {
		if text := string(get(t, filepath.Join(out, file))); !strings.Contains(text, "Evidence not written: ") ||
			!strings.Contains(text, "evidence_limit") {
			t.Errorf("%s does not state that the evidence was not written", file)
		}
	}
	r := queryRun(t, "evidence", "--bundle", out)
	if r.code != exitNotClean || r.stdout != "" || !strings.Contains(r.stderr, `"error":"evidence_limit"`) {
		t.Errorf("audit query evidence: exit %d\nstdout: %s\nstderr: %s", r.code, r.stdout, r.stderr)
	}
	if r := queryRun(t, "validate", "--bundle", out); r.code != 0 || strings.Contains(r.stdout, evidenceName) {
		t.Errorf("validate: exit %d\n%s%s", r.code, r.stdout, r.stderr)
	}
}

func TestEvidenceValidate(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	out, _ := evidenceRun(t, "units/npm", "")
	saved := get(t, filepath.Join(out, evidenceName))
	// An absent or current file prints no line, so other bundles' validation keeps its bytes.
	evidenceLine := func(t *testing.T, stdout string) map[string]any {
		t.Helper()
		for _, line := range jsonLines(t, stdout) {
			if line["file"] == evidenceName {
				return line
			}
		}
		return map[string]any{"result": "quiet"}
	}
	edit := func(t *testing.T, change func(map[string]any)) {
		t.Helper()
		var doc map[string]any
		if err := json.Unmarshal(saved, &doc); err != nil {
			t.Fatal(err)
		}
		change(doc)
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(out, evidenceName), append(data, '\n'))
	}
	for _, tc := range []struct {
		name   string
		change func(map[string]any)
		result string
		notice any
		exit   int
	}{
		{"current", nil, "quiet", nil, 0},
		{"absent", nil, "quiet", nil, 0},
		{"another algorithm", func(d map[string]any) { d["algorithm"] = "audit-evidence-0"; d["complete"] = true }, "valid", "evidence_algorithm_differs", 0},
		{"other findings", func(d map[string]any) {
			d["bundle"].(map[string]any)["findings_sha256"] = strings.Repeat("0", 64)
			d["complete"] = true
		}, "valid", "evidence_stale", 0},
		{"tampered", func(d map[string]any) { d["complete"] = true }, "invalid", nil, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			put(t, filepath.Join(out, evidenceName), saved)
			switch {
			case tc.name == "absent":
				if err := os.Remove(filepath.Join(out, evidenceName)); err != nil {
					t.Fatal(err)
				}
			case tc.change != nil:
				edit(t, tc.change)
			}
			r := queryRun(t, "validate", "--bundle", out)
			stream := r.stdout
			if tc.exit != 0 {
				stream = r.stderr
			}
			if r.code != tc.exit {
				t.Fatalf("exit %d, want %d\n%s%s", r.code, tc.exit, r.stdout, r.stderr)
			}
			line := evidenceLine(t, stream)
			if line["result"] != tc.result || line["notice"] != tc.notice {
				t.Errorf("evidence line %v, want %s %v", line, tc.result, tc.notice)
			}
			if tc.exit != 0 && line["reason"] != "evidence_mismatch" {
				t.Errorf("tampered line %v lacks evidence_mismatch", line)
			}
		})
	}
	t.Run("replace removes a stale file", func(t *testing.T) {
		edit(t, func(d map[string]any) { d["complete"] = true })
		target := filepath.Join(filepath.Dir(out), "npm")
		expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--no-input", "--replace")
		if !bytes.Equal(get(t, filepath.Join(out, evidenceName)), saved) {
			t.Error("--replace kept the tampered evidence.json")
		}
	})
	t.Run("relocated rebuild", func(t *testing.T) {
		moved := filepath.Join(t.TempDir(), "elsewhere", "bundle")
		copyTree(t, out, moved)
		if got := queryOK(t, "evidence", "--bundle", moved); got != string(saved) {
			t.Error("a relocated bundle rebuilds other bytes")
		}
	})
	t.Run("query options", func(t *testing.T) {
		section := queryOK(t, "evidence", "--bundle", out, "--section", "sources", "--format", "json")
		if !strings.HasPrefix(section, `[{"project":".","scope":"all","source":"detector"`) {
			t.Errorf("sources section %.80s", section)
		}
		for _, args := range [][]string{{"--format", "jsonl"}, {"--section", "nothing"}} {
			if r := queryRun(t, append([]string{"evidence", "--bundle", out}, args...)...); r.code != exitUsage {
				t.Errorf("%v: exit %d", args, r.code)
			}
		}
		if got := queryOK(t, "schema", "evidence"); !strings.Contains(got, `"zazzles.audit.evidence/v1"`) {
			t.Error("audit query schema evidence does not print the schema")
		}
		if got := queryOK(t, "schema", "comparison-evidence"); !strings.Contains(got, `"zazzles.audit.comparison-evidence/v1"`) {
			t.Error("audit query schema comparison-evidence does not print the schema")
		}
	})
}

// TestEvidenceLegacyBundles builds evidence from the saved legacy bundles: each builds and
// keeps its schema, and a bundle without an input the builder uses names it in a
// legacy_bundle limit.
func TestEvidenceLegacyBundles(t *testing.T) {
	parallel(t)
	fakeTools(t)
	findingsOnly := oldLayoutBundle(t, t.TempDir())
	if err := os.RemoveAll(filepath.Join(findingsOnly, "raw")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, bundle string
		legacy       []string
		graph        bool
	}{
		{"legacy08", filepath.Join("..", "testdata", "recommendations", "legacy08"), nil, true},
		{"evaluator 4", evaluatorFourBundle(t, t.TempDir()), nil, true},
		{"findings only", findingsOnly, []string{"legacy_bundle:raw/run.json"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := []byte(queryOK(t, "evidence", "--bundle", tc.bundle) + "\n")
			if err := schema.Validate(schema.Evidence, data, schema.Current); err != nil {
				t.Fatalf("evidence breaks its schema: %v", err)
			}
			var e evidence.Evidence
			if err := json.Unmarshal(data, &e); err != nil {
				t.Fatal(err)
			}
			var legacy []string
			for _, limit := range e.Limits {
				if strings.HasPrefix(limit, "legacy_bundle:") {
					legacy = append(legacy, limit)
				}
			}
			if !slices.Equal(legacy, tc.legacy) {
				t.Errorf("legacy limits %v, want %v", legacy, tc.legacy)
			}
			if checked := len(e.Graph.Gaps)+len(e.Graph.UncheckedEdges)+len(e.Graph.InconsistentEdges) > 0; checked != tc.graph {
				t.Errorf("graph %+v, checked %v", e.Graph, tc.graph)
			}
			if len(e.Needs) != 5 {
				t.Errorf("needs %+v, want the five that need no excluded lock", e.Needs)
			}
		})
	}
}
