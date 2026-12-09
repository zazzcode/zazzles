package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func ageMinutes(n int) *int { return &n }

func agePolicy(declared model.ReleaseAgeValue, floor *int, effective model.ReleaseAgeValue) *model.ReleaseAgePolicy {
	return &model.ReleaseAgePolicy{Declared: declared, FloorMinutes: floor, Effective: effective}
}

// ageFixture is two node projects with invented libraries and advisories, and a Python
// project that has no release-age line.
func ageFixture(client, web *model.ReleaseAgePolicy) model.Findings {
	library := func(name, id string) model.Library {
		advisory := model.Advisory{Title: "Invented advisory", IDs: []string{id}, Source: "npm", Severity: "high"}
		return model.Library{Name: name, Version: "1.0.0", Scope: "prod", Advisories: []model.Advisory{advisory},
			Fix: model.Fix{Available: false}}
	}
	a, b := library("zz-age-lib-a", "ZZ-AGE-ADV-1"), library("zz-age-lib-b", "ZZ-AGE-ADV-2")
	return model.Findings{Schema: model.Schema, Target: "sample", GeneratedAt: "2026-12-08T12:00:00Z", Scope: "all", Layout: "monorepo",
		AuditVersion: "dev", Ecosystems: []string{"npm", "pnpm", "python"}, Limits: []string{},
		Projects: []model.Project{
			{Dir: "client", Name: "client", Language: "JavaScript", Ecosystem: "npm", Status: "audited", Tool: model.Tool{Name: "npm", Version: "12.2.0"},
				Workspaces: []string{"."}, Inputs: []model.Input{}, Libraries: []model.Library{a}, Counts: model.Count([]model.Library{a}), ReleaseAgePolicy: client},
			{Dir: "web", Name: "web", Language: "JavaScript", Ecosystem: "pnpm", Status: "audited", Tool: model.Tool{Name: "pnpm", Version: "11.25.0"},
				Workspaces: []string{"."}, Inputs: []model.Input{}, Libraries: []model.Library{b}, Counts: model.Count([]model.Library{b}), ReleaseAgePolicy: web},
			{Dir: "service", Name: "service", Language: "Python", Ecosystem: "python", Status: "unsupported", Reason: "tool unavailable",
				Workspaces: []string{"."}, Inputs: []model.Input{}, Libraries: []model.Library{}},
		}}
}

// digestConditions maps each project directory to the digest's release-age condition.
func digestConditions(t *testing.T, f model.Findings, candidates []facts.ProjectCandidates) map[string]string {
	t.Helper()
	res := digest.Build(digest.Input{Findings: f, Candidates: candidates, Projects: make([]digest.ProjectInput, len(f.Projects))})
	md, _ := digest.Render(res.Header, res.Records)
	out := map[string]string{}
	for _, line := range strings.Split(string(md), "\n") {
		rest, ok := strings.CutPrefix(line, "- Project `")
		if !ok {
			continue
		}
		dir, _, _ := strings.Cut(rest, "`")
		if _, condition, found := strings.Cut(line, " Release age: "); found {
			condition, _, _ = strings.Cut(condition, ". ")
			out[dir] = "Release age: " + strings.TrimSuffix(condition, ".") + "."
		}
	}
	return out
}

// TestReleaseAgeReportOverview is Audit 12 AC3: the run-conditions section of the HTML report
// and summary.md holds each node project's release-age line before any library or advisory,
// in the digest's words with sources as code.
func TestReleaseAgeReportOverview(t *testing.T) {
	floor := ageMinutes(1440)
	none := agePolicy(model.ReleaseAgeValue{State: "none"}, floor, model.ReleaseAgeValue{Minutes: ageMinutes(1440), Source: "zazzles-floor"})
	below := agePolicy(model.ReleaseAgeValue{Minutes: ageMinutes(60), Source: "pnpm-workspace.yaml"}, floor,
		model.ReleaseAgeValue{Minutes: ageMinutes(1440), Source: "zazzles-floor"})
	for _, tc := range []struct {
		name        string
		client, web *model.ReleaseAgePolicy
		want        map[string]string
		shared      bool
		// applied is the companion's candidates[].release_age minutes (zazzles-floor) for web.
		applied int
	}{
		{name: "two different policies", client: none, web: below, want: map[string]string{
			"client": "Release age: declared none; effective 1440 minutes (`zazzles-floor`).",
			"web":    "Release age: declared 60 minutes (`pnpm-workspace.yaml`); effective 1440 minutes (`zazzles-floor`).",
		}},
		{name: "same policy", client: none, web: none, shared: true, want: map[string]string{
			"client": "Release age: declared none; effective 1440 minutes (`zazzles-floor`).",
			"web":    "Release age: declared none; effective 1440 minutes (`zazzles-floor`).",
		}},
		{name: "disabled and stricter declaration", client: agePolicy(model.ReleaseAgeValue{State: "disabled", Source: ".npmrc"}, ageMinutes(0),
			model.ReleaseAgeValue{Minutes: ageMinutes(0), Source: "zazzles-floor"}),
			web: agePolicy(model.ReleaseAgeValue{Minutes: ageMinutes(4320), Source: "pnpm-workspace.yaml"}, floor,
				model.ReleaseAgeValue{Minutes: ageMinutes(4320), Source: "pnpm-workspace.yaml"}), want: map[string]string{
				"client": "Release age: declared disabled (`.npmrc`); effective 0 minutes (`zazzles-floor`).",
				"web":    "Release age: declared 4320 minutes (`pnpm-workspace.yaml`); effective 4320 minutes (`pnpm-workspace.yaml`).",
			}},
		{name: "no candidate evaluation and not captured", client: agePolicy(model.ReleaseAgeValue{Minutes: ageMinutes(1440), Source: ".npmrc"}, nil,
			model.ReleaseAgeValue{State: "not_applied"}), web: nil, want: map[string]string{
			"client": "Release age: declared 1440 minutes (`.npmrc`); effective: not applied (candidate evaluation off).",
			"web":    "Release age: not captured.",
		}},
		{name: "not captured, applied minimum in the companion", client: none, web: nil, applied: 1440, want: map[string]string{
			"client": "Release age: declared none; effective 1440 minutes (`zazzles-floor`).",
			"web":    "Release age: declared not captured; effective 1440 minutes (`zazzles-floor`).",
		}},
		{name: "pnpm version unknown", client: none, web: agePolicy(model.ReleaseAgeValue{State: "unknown"}, floor,
			model.ReleaseAgeValue{Minutes: ageMinutes(1440), Source: "zazzles-floor"}), want: map[string]string{
			"client": "Release age: declared none; effective 1440 minutes (`zazzles-floor`).",
			"web":    "Release age: declared unknown; effective 1440 minutes (`zazzles-floor`).",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := ageFixture(tc.client, tc.web)
			var candidates []facts.ProjectCandidates
			if tc.applied > 0 {
				web := facts.ProjectCandidates{Dir: "web", Ecosystem: "pnpm", Tool: "pnpm audit", ReleaseAge: &facts.ReleaseAgeRecord{Minutes: tc.applied, Source: "zazzles-floor"}}
				candidates = append(candidates, web)
				f.CandidateReport = &model.CandidateOverview{Sources: []model.CandidateProjectSources{{Project: "web", Ecosystem: "pnpm",
					Tool: "pnpm audit", ReleaseAgeMinutes: tc.applied, ReleaseAgeSource: "zazzles-floor"}}}
			}
			conditions := digestConditions(t, f, candidates)
			for dir, want := range tc.want {
				if conditions[dir] != want {
					t.Fatalf("digest condition for %s = %q, want %q", dir, conditions[dir], want)
				}
			}
			if _, ok := conditions["service"]; ok {
				t.Fatal("the digest wrote a release-age condition for a Python project")
			}
			doc := htmlOutput(t, f)
			var summary bytes.Buffer
			if err := WriteSummary(&summary, f); err != nil {
				t.Fatal(err)
			}
			start := strings.Index(doc, `data-section="run-conditions"`)
			if start < 0 {
				t.Fatal("report lacks the run-conditions section")
			}
			end := start + strings.Index(doc[start:], "</section>")
			section := doc[start:end]
			_, md, ok := strings.Cut(summary.String(), "\n## Run conditions\n")
			mdSection, _, _ := strings.Cut(md, "\n## ")
			if !ok {
				t.Fatalf("summary lacks ## Run conditions:\n%s", summary.String())
			}
			for dir, want := range tc.want {
				code := strings.NewReplacer("(`", "(<code>", "`)", "</code>)").Replace(want)
				if !strings.Contains(section, code) || !strings.Contains(mdSection, want) {
					t.Fatalf("%s: %q missing from\n%s\n%s", dir, want, section, mdSection)
				}
				label := "<code>" + dir + "</code> (" + map[string]string{"client": "npm", "web": "pnpm"}[dir] + ")"
				if !strings.Contains(section, label) {
					t.Fatalf("%s label missing: %s", dir, section)
				}
			}
			lines := strings.Count(section, "Release age: ")
			if tc.shared && (lines != 1 || strings.Count(mdSection, "Release age: ") != 1) || !tc.shared && lines != 2 {
				t.Fatalf("%d release-age lines:\n%s\n%s", lines, section, mdSection)
			}
			mdStart := strings.Index(summary.String(), "\n## Run conditions\n")
			mdEnd := mdStart + len("\n## Run conditions\n") + len(mdSection)
			for _, word := range []string{"zz-age-lib-a", "zz-age-lib-b", "ZZ-AGE-ADV-1", "ZZ-AGE-ADV-2"} {
				if i := strings.Index(doc, word); i >= 0 && i < end {
					t.Errorf("report names %s before the run conditions end", word)
				}
				if i := strings.Index(summary.String(), word); i >= 0 && i < mdEnd {
					t.Errorf("summary names %s before the run conditions end", word)
				}
			}
			if strings.Contains(section, "service") {
				t.Error("a Python project has a release-age line")
			}
		})
	}
}
