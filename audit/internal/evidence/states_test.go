package evidence

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// npmProject is one npm project at the target root in the given status.
func npmProject(status, reason string, libraries ...model.Library) model.Project {
	return model.Project{Dir: ".", Ecosystem: "npm", Tool: model.Tool{Name: "npm", Version: "12.2.0"},
		Status: status, Reason: reason, Libraries: libraries}
}

// runInput is a run-mode bundle of the given projects and passes, scope all.
func runInput(projects []model.Project, passes ...[]Pass) Input {
	run := &Run{Mode: "run"}
	for i := range projects {
		var p []Pass
		if i < len(passes) {
			p = passes[i]
		}
		run.Projects = append(run.Projects, RunProject{Passes: p})
	}
	return Input{Findings: model.Findings{GeneratedAt: "2026-11-29T12:00:00Z", AuditVersion: "dev", Scope: "all",
		AdvisoryDetails: "offline", Projects: projects, Run: &model.RunRecord{Options: &model.RunOptions{
			AdvisoryOptions: model.AdvisoryOptions{Sources: []string{"osv"}}}}}, FindingsSHA256: "f", Run: run}
}

func TestEvidenceSourceStates(t *testing.T) {
	t.Run("failed detector is null not zero", func(t *testing.T) {
		in := runInput([]model.Project{npmProject("failed", "npm all audit exited with code 2")},
			[]Pass{{Scope: "all", Exit: 2, SHA256: "a"}, {Scope: "prod", Exit: 2, SHA256: "p"}})
		e, err := Build(in)
		if err != nil {
			t.Fatal(err)
		}
		if e.Complete {
			t.Error("complete with a failed detector")
		}
		for scope, counts := range map[string]ScopeCounts{"all": e.Exposure.Scopes.All, "prod": e.Exposure.Scopes.Prod,
			"dev": e.Exposure.Scopes.Dev, "unknown": e.Exposure.Scopes.Unknown} {
			for unit, c := range map[string]Count{"affected_copies": counts.AffectedCopies, "advisory_associations": counts.AdvisoryAssociations,
				"affected_records": counts.AffectedRecords, "distinct_advisories": counts.DistinctAdvisories} {
				if c.Value != nil || c.Reason == nil || c.ProjectsTotal != 1 || c.ProjectsCovered != 0 {
					t.Errorf("%s %s = %+v, want null with a reason over 0/1 projects", scope, unit, c)
				}
			}
		}
		detectors := 0
		for _, row := range e.Sources {
			if row.Role != "detector" {
				continue
			}
			detectors++
			if row.State != "failed" || deref(row.Reason) != "exit_code" || deref(row.NextStep) != "rerun_source" {
				t.Errorf("detector row %s = %s %s %s", row.Scope, row.State, deref(row.Reason), deref(row.NextStep))
			}
		}
		if detectors != 2 {
			t.Errorf("%d detector rows, want 2", detectors)
		}
	})
}

func deref(s *string) string {
	if s == nil {
		return "<nil>"
	}
	return *s
}

// TestEvidenceFailureText pins one row per failure-text prefix and the fallback.
func TestEvidenceFailureText(t *testing.T) {
	for _, tc := range []struct{ text, state, reason, next string }{
		{"canceled", "failed", "canceled", "rerun_source"},
		{"lockfile changed during audit", "stale", "lockfile_changed", "recapture"},
		{"tool is unavailable", "missing_input", "tool_unavailable", "install_tool"},
		{"npm was not found on a trusted absolute PATH; install npm", "missing_input", "tool_unavailable", "install_tool"},
		{"packageManager pins pnpm@11.25.0, which is not installed; run corepack install", "missing_input", "tool_unavailable", "install_tool"},
		{"unsupported audit tool", "failed", "unsupported_tool", "rerun_source"},
		{"unsupported packageManager pin", "failed", "unsupported_pin", "rerun_source"},
		{"unsupported audit invocation", "failed", "unsupported_invocation", "rerun_source"},
		{"pnpm version check failed; install pnpm", "failed", "version_check_failed", "rerun_source"},
		{"npm audit flag support is unverified; install npm", "failed", "flags_unverified", "rerun_source"},
		{"npm audit timed out after 5m0s", "failed", "timed_out", "rerun_source"},
		{"pnpm audit did not exit normally", "failed", "abnormal_exit", "rerun_source"},
		{"npm prod audit exited with code 2", "failed", "exit_code", "rerun_source"},
		{"tool exited 1 without valid findings", "failed", "parse_error", "rerun_source"},
		{"lockfile evidence missing", "failed", "lockfile_missing", "rerun_source"},
		{"expected lockfile could not be read", "failed", "lockfile_unreadable", "rerun_source"},
		{"lockfile generation failed; inspect the checkout for changes", "failed", "lockfile_generation_failed", "rerun_source"},
		{"lockfile generation unavailable; inspect the checkout for changes", "failed", "lockfile_generation_failed", "rerun_source"},
		{"workspace member has its own Node lockfile and the workspace root has none", "failed", "member_lockfile_only", "rerun_source"},
		{"competing Node lockfiles: package-lock.json, pnpm-lock.yaml", "failed", "competing_lockfiles", "rerun_source"},
		{"packageManager conflicts with pnpm-lock.yaml", "failed", "manager_conflict", "rerun_source"},
		{"package.json is unreadable or malformed", "failed", "manifest_unreadable", "rerun_source"},
		{"something no table names", "failed", "unclassified_failure", "rerun_source"},
		{"npm audit", "failed", "unclassified_failure", "rerun_source"},
	} {
		t.Run(tc.text, func(t *testing.T) {
			if got := classify(tc.text); got != (verdict{tc.state, tc.reason, tc.next}) {
				t.Errorf("classify = %+v, want %s %s %s", got, tc.state, tc.reason, tc.next)
			}
		})
	}
	if len(failureText) != 22 {
		t.Errorf("%d prefixes; give every new prefix a row above", len(failureText))
	}
}

func advisory(id string, e *model.Enrichment) model.Advisory {
	return model.Advisory{IDs: []string{id}, Severity: "high", Source: "npm", Enrichment: e}
}

func library(name, scope string, advisories ...model.Advisory) model.Library {
	return model.Library{Name: name, Version: "1.0.0", Scope: scope, Advisories: advisories}
}

func status(osv string) *model.Enrichment {
	return &model.Enrichment{Status: model.SourceStatus{OSV: osv, NVD: "not_applicable", KEV: "not_applicable", EPSS: "not_applicable"}}
}

// row returns the source row of one project, scope and source.
func row(t *testing.T, e Evidence, project, scope, source string) SourceRow {
	t.Helper()
	for _, r := range e.Sources {
		if r.Project == project && r.Scope == scope && r.Source == source {
			return r
		}
	}
	t.Fatalf("no %s %s %s row in %+v", project, scope, source, e.Sources)
	return SourceRow{}
}

func TestEvidenceSourceStateTable(t *testing.T) {
	accepted := []Pass{{Scope: "all", Exit: 1, SHA256: "a"}, {Scope: "prod", Exit: 1, SHA256: "p"}}
	enriched := func(in Input) Input { in.Findings.AdvisoryDetails = "enabled"; return in }
	unstable := func(in Input) Input { in.Run.Capture = &Capture{InputsStable: false}; return in }
	// Normalization marks the project failed when one input fails and keeps the others' records.
	python := npmProject("failed", "b.txt: canceled", library("x", "prod", advisory("GHSA-1", nil)))
	python.Ecosystem, python.Tool.Name = "python", "pip-audit"
	python.PythonInputs = []model.PythonInput{{Source: "a.txt", Status: "audited"}, {Source: "b.txt", Status: "failed", Reason: "canceled"}}
	for _, tc := range []struct {
		name          string
		in            Input
		scope, source string
		state, reason string
		next          string
		nullCounts    bool
	}{
		{"matches", runInput([]model.Project{npmProject("audited", "", library("x", "prod", advisory("GHSA-1", nil)))}, accepted),
			"all", "detector", "matches", "<nil>", "<nil>", false},
		{"no matches", runInput([]model.Project{npmProject("audited", "")}, accepted), "prod", "detector", "no_matches", "<nil>", "<nil>", false},
		{"no lockfile", runInput([]model.Project{npmProject("no_lockfile", "missing package-lock.json")}), "all", "detector",
			"missing_input", "no_lockfile", "provide_input", true},
		{"unsupported", runInput([]model.Project{npmProject("unsupported", "Yarn")}), "all", "detector", "missing_input", "unsupported", "provide_input", true},
		{"tool unavailable", runInput([]model.Project{npmProject("failed", "npm was not found on a trusted absolute PATH; x")}), "all", "detector",
			"missing_input", "tool_unavailable", "install_tool", true},
		{"rejected pass", runInput([]model.Project{npmProject("failed", "npm all audit exited with code 2")},
			[]Pass{{Scope: "all", Exit: 2}, {Scope: "prod", Exit: 2}}), "prod", "detector", "failed", "exit_code", "rerun_source", true},
		{"timeout", runInput([]model.Project{npmProject("failed", "npm audit timed out after 1s")},
			[]Pass{{Scope: "all", Exit: -1, Reason: "npm audit timed out after 1s"}}), "all", "detector", "failed", "timed_out", "rerun_source", true},
		{"lockfile changed", runInput([]model.Project{npmProject("failed", "lockfile changed during audit")}, accepted), "all", "detector",
			"stale", "lockfile_changed", "recapture", true},
		{"unstable capture", unstable(runInput([]model.Project{npmProject("audited", "")}, accepted)), "all", "detector",
			"stale", "inputs_unstable", "recapture", true},
		{"production pass rejected", runInput([]model.Project{npmProject("failed", "npm prod audit exited with code 2")},
			[]Pass{{Scope: "all", Exit: 1}, {Scope: "prod", Exit: 2}}), "all", "detector", "partial", "production_pass_not_accepted", "rerun_source", true},
		{"production pass rejected, its own row", runInput([]model.Project{npmProject("failed", "npm prod audit exited with code 2")},
			[]Pass{{Scope: "all", Exit: 1}, {Scope: "prod", Exit: 2}}), "prod", "detector", "failed", "exit_code", "rerun_source", true},
		{"python input failed", runInput([]model.Project{python}), "all", "detector", "partial", "python_input_failed", "rerun_source", false},
		{"unclassified", runInput([]model.Project{npmProject("failed", "a parser said no")}, accepted), "all", "detector",
			"failed", "unclassified_failure", "rerun_source", true},
		{"enrichment fetched", enriched(runInput([]model.Project{npmProject("audited", "", library("x", "prod", advisory("GHSA-1", status("fetched"))))}, accepted)),
			"all", "osv", "matches", "<nil>", "<nil>", false},
		{"enrichment cached", enriched(runInput([]model.Project{npmProject("audited", "", library("x", "prod", advisory("GHSA-1", status("cached"))))}, accepted)),
			"all", "osv", "matches", "<nil>", "<nil>", false},
		{"enrichment not found", enriched(runInput([]model.Project{npmProject("audited", "", library("x", "prod", advisory("GHSA-1", status("not_found"))))}, accepted)),
			"all", "osv", "no_matches", "<nil>", "<nil>", false},
		{"enrichment failed", enriched(runInput([]model.Project{npmProject("audited", "", library("x", "prod", advisory("GHSA-1", status("failed"))))}, accepted)),
			"all", "osv", "failed", "lookup_failed", "rerun_source", false},
		{"enrichment partial", enriched(runInput([]model.Project{npmProject("audited", "", library("x", "prod", advisory("GHSA-1", status("cached")),
			advisory("GHSA-2", status("skipped"))))}, accepted)), "all", "osv", "partial", "lookups_partial", "rerun_source", false},
		{"enrichment skipped offline", runInput([]model.Project{npmProject("audited", "", library("x", "prod", advisory("GHSA-1", nil)))}, accepted),
			"all", "osv", "missing_input", "skipped_offline", "enable_source", false},
		{"enrichment behind a failed detector", enriched(runInput([]model.Project{npmProject("failed", "canceled")}, accepted)),
			"all", "osv", "missing_input", "detector_not_complete", "provide_input", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, err := Build(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			r := row(t, e, ".", tc.scope, tc.source)
			if r.State != tc.state || deref(r.Reason) != tc.reason || deref(r.NextStep) != tc.next {
				t.Errorf("row = %s %s %s, want %s %s %s", r.State, deref(r.Reason), deref(r.NextStep), tc.state, tc.reason, tc.next)
			}
			if records := e.Exposure.Scopes.All.AffectedRecords; (records.Value == nil) != tc.nullCounts {
				t.Errorf("records = %+v, null %v wanted", records, tc.nullCounts)
			}
			if tc.nullCounts && e.Complete {
				t.Error("complete with null counts")
			}
		})
	}
}

// Identical all and production responses keep two receipts.
func TestEvidenceSeparateReceipts(t *testing.T) {
	in := runInput([]model.Project{npmProject("audited", "", library("x", "prod", advisory("GHSA-1", nil)))},
		[]Pass{{Scope: "all", Exit: 1, SHA256: "same"}, {Scope: "prod", Exit: 1, SHA256: "same"}})
	e, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	all, prod := row(t, e, ".", "all", "detector"), row(t, e, ".", "prod", "detector")
	if deref(all.ResponseSHA256) != "same" || deref(prod.ResponseSHA256) != "same" || deref(all.ResponseGranularity) != "pass" {
		t.Errorf("receipts %+v %+v", all, prod)
	}
}

// A reason that names the cause has the verdict of the same reason in an earlier run, which did not.
func TestCauseKeepsTheVerdict(t *testing.T) {
	for _, cause := range []string{"it could not be started (text file busy)", "it was ended by a signal (killed)", "its output stayed open after it ended"} {
		if got, want := classify("osv-scanner scan did not exit normally: "+cause), classify("osv-scanner scan did not exit normally"); got != want || got.reason != "abnormal_exit" {
			t.Errorf("%s: %+v, want %+v", cause, got, want)
		}
	}
}
