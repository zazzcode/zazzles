package report

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestRuntimeChecks(t *testing.T) {
	for status, label := range map[string]string{"ending": "Support ending", "supported": "Supported", "eol": "End of life", "unknown": "Verification required"} {
		if runtimeStatus(status) != label {
			t.Errorf("wrong label for %s", status)
		}
	}
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}}}
	if p := newResults(f, nil, nil).Status; len(p.Badges) != 0 {
		t.Fatal("absent evidence became a runtime")
	}
	f.Runtimes = &model.Runtimes{Summary: []model.RuntimeRow{
		{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "development", Governing: "floor", Status: "ending"},
	}}
	p := newResults(f, nil, nil).Status
	if len(p.Badges) != 2 || p.Badges[1].Status != "unknown" {
		t.Fatal("a declared minimum cannot verify deployment")
	}
	f.Runtimes.Summary = append(f.Runtimes.Summary, model.RuntimeRow{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "observed:production", Status: "supported"})
	p = newResults(f, nil, nil).Status
	if len(p.Badges) != 2 || p.Badges[0].Status != "ending" || p.Badges[1].Status != "supported" {
		t.Fatal("a measured version and a declared minimum have a status each", p)
	}
	f.Runtimes.Summary[1].Status = "eol"
	p = newResults(f, nil, nil).Status
	if len(p.Badges) != 2 || p.Badges[0].Status != "eol" || len(p.Attention) != 2 {
		t.Fatal("missing independent deployment check", p)
	}
}

// Runtime status shows one badge per project, runtime and status, worst first, with its declaration
// count. Every row that is not supported is listed with where it was found; supported rows are
// only counted.
func TestRuntimeBadgesAggregate(t *testing.T) {
	line := func(v, status string) []model.RuntimeLine { return []model.RuntimeLine{{Line: v, Status: status}} }
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}, {Dir: "frontend", Ecosystem: "npm"}}}
	f.Runtimes = &model.Runtimes{Summary: []model.RuntimeRow{
		{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "ci", Context: ".github/workflows/ci.yml#test", Status: "supported", Lines: line("24", "supported")},
		{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "runtime", Context: "Dockerfile", Status: "eol", Lines: line("18", "eol")},
		{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "ci", Context: ".github/workflows/ci.yml#lint", Status: "supported", Lines: line("24", "supported")},
		{Project: "frontend", Ecosystem: "npm", Runtime: "node", Environment: "project", Status: "unknown", Reasons: []string{"no_declaration"}},
	}}
	p := newResults(f, nil, nil).Status
	var got []string
	for _, b := range p.Badges {
		got = append(got, b.Scope+"="+b.Status)
	}
	want := []string{"Root · Node.js · 1 place checked=eol", "Root · Node.js · 2 places checked=supported",
		"Frontend · Node.js · 1 place checked=unknown", "Frontend · deployed version=unknown"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("badges\n got %q\nwant %q", got, want)
	}
	if p.Supported != 2 || len(p.Attention) != 2 {
		t.Fatalf("supported %d, attention %d; want 2 and 2", p.Supported, len(p.Attention))
	}
	if a := p.Attention[0]; a.Project != "Root" || a.Where != "runtime image Dockerfile" || a.Lines == "" || a.Status != "eol" {
		t.Fatalf("attention row lost its place: %+v", a)
	}
	if a := p.Attention[1]; a.Project != "Frontend" || len(a.Reasons) != 1 || a.Reasons[0] != (runtimeReason{"no version declared", "no_declaration"}) {
		t.Fatalf("attention row lost its reason: %+v", a)
	}
	if projectLabel("packages/api") != "packages/api" || projectLabel(".") != "Root" {
		t.Fatal("project labels changed")
	}
}

// A package Audit could not decide keeps the audit tool's own fix and the advisories that fix
// leaves open. An enrichment fix or a fix of another package is not the tool's.
func TestToolFixNote(t *testing.T) {
	tool := func(target string, open ...string) model.Fix {
		return model.Fix{Target: target, Source: "tool", Unresolved: open}
	}
	enriched := model.Fix{Target: "9.9.9", Source: "osv"}
	original := tool("2.15.0", "CVE-2025-45768")
	settled := tool("2.15.0")
	settled.AboveLastAffected = []model.LastAffected{{ID: "CVE-2025-45768", Version: "2.10.1"}}
	p := model.Project{Libraries: []model.Library{
		{Name: "settled", Version: "1.0.0", Fix: settled, ToolFix: &original},
		{Name: "pyjwt", Version: "2.8.0", Fix: tool("2.15.0", "CVE-2025-45768")},
		{Name: "requests", Version: "2.32.3", Fix: tool("2.33.0")},
		{Name: "jinja2", Version: "3.0.0"},
		{Name: "many", Version: "1.0.0", Fix: tool("2.0.0", "CVE-1", "CVE-2")},
		{Name: "nofix", Version: "1.0.0", Fix: tool("", "CVE-3", "CVE-4")},
		{Name: "enriched", Version: "1.0.0", Fix: enriched},
		{Name: "restored", Version: "1.0.0", Fix: enriched, ToolFix: &original},
		{Name: "child", Version: "1.0.0", Fix: model.Fix{Target: "3.0.0", Source: "tool", Package: "parent"}},
		{Name: "uncertain", Version: "1.0.0", Fix: model.Fix{Available: true, Source: "tool", Unresolved: []string{"GHSA-1"}}},
	}}
	for _, tc := range []struct{ name, version, want string }{
		{"settled", "1.0.0", "The audit tool names 2.15.0 as its fix. It is above the last affected version 2.10.1 of CVE-2025-45768."},
		{"pyjwt", "2.8.0", "The audit tool names 2.15.0 as its fix. That release leaves CVE-2025-45768 open."},
		{"requests", "2.32.3", "The audit tool names 2.33.0 as its fix."},
		{"jinja2", "3.0.0", ""},
		{"many", "1.0.0", "The audit tool names 2.0.0 as its fix. That release leaves CVE-1, CVE-2 open."},
		{"nofix", "1.0.0", "The audit tool lists no fixed release for CVE-3, CVE-4."},
		{"enriched", "1.0.0", ""},
		{"restored", "1.0.0", "The audit tool names 2.15.0 as its fix. That release leaves CVE-2025-45768 open."},
		{"child", "1.0.0", ""},
		{"uncertain", "1.0.0", "The audit tool reports a fix but names no release."},
		{"pyjwt", "2.9.0", ""},
	} {
		if got := toolFixNote(p, tc.name, tc.version); got != tc.want {
			t.Errorf("%s %s: got %q, want %q", tc.name, tc.version, got, tc.want)
		}
	}
}

// A runtime image or any measured environment counts as a deployment, as lifecycle's
// deployment_unobserved does; an end-of-life measurement keeps its place.
func TestMeasuredEnvironmentObserved(t *testing.T) {
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}}}
	f.Runtimes = &model.Runtimes{Summary: []model.RuntimeRow{
		{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "observed:staging", Status: "eol"},
	}}
	p := newResults(f, nil, nil).Status
	for _, b := range p.Badges {
		if strings.Contains(strings.ToLower(b.Scope), "deployed version") {
			t.Fatal("a staging measurement left the deployment unobserved")
		}
	}
	if len(p.Attention) != 1 || !strings.Contains(p.Attention[0].Where, "measured staging") || p.Attention[0].Status != "eol" {
		t.Fatalf("attention %+v", p.Attention)
	}
}

// A project whose only deployment evidence is its runtime image is not left unobserved.
func TestRuntimeImageObserved(t *testing.T) {
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}}}
	f.Runtimes = &model.Runtimes{Summary: []model.RuntimeRow{
		{Project: ".", Ecosystem: "npm", Runtime: "node", Environment: "runtime", Context: "Dockerfile", Status: "supported"},
	}}
	badges := newResults(f, nil, nil).Status.Badges
	if len(badges) == 0 {
		t.Fatal("no runtime badges")
	}
	for _, b := range badges {
		if strings.Contains(strings.ToLower(b.Scope), "deployed version") {
			t.Fatal("a runtime image left the deployment unobserved")
		}
	}
}
