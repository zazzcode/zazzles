package cli

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	usagescan "github.com/zazzcode/zazzles/audit/internal/usage"
)

// yarnCopies runs a Yarn fixture with saved remediation facts and returns its one copy
// assessment from remediation.json.
func yarnCopies(t *testing.T, target, name string, code int) (facts.ProjectCopies, string) {
	t.Helper()
	yarnScanner(t, fixture(t, filepath.Join("yarn", name), "all.json"), 1, "")
	out := filepath.Join(t.TempDir(), "out")
	expect(t, code, testEnv(), "run", "--target", target, "--out", out, "--remediation-facts", "--offline", "--no-cache")
	var c copyCompanion
	if err := json.Unmarshal(get(t, filepath.Join(out, companionName)), &c); err != nil {
		t.Fatal(err)
	}
	if len(c.Projects) != 1 {
		t.Fatalf("companion projects %+v", c.Projects)
	}
	return c.Projects[0], out
}

func affectedCopies(p facts.ProjectCopies) []string {
	var out []string
	for _, c := range p.Copies {
		if c.Status == "affected" {
			out = append(out, c.Location)
		}
	}
	slices.Sort(out)
	return out
}

// AC14, AC15: a run computes one copy per locked resolution, named name@version, for every
// fixture; a gap makes the assessment partial and names its reason; members are attributed.
// Candidates are not evaluated for Yarn yet (slice 4) and the coverage says so.
func TestYarnCopies(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name     string
		code     int
		status   string
		reasons  []string
		affected []string
	}{
		{"v1-basic", 0, "computed", nil, []string{"minimist@0.0.8", "minimist@1.2.5"}},
		{"v1-npm-written", 0, "computed", nil, []string{"minimist@0.0.8", "minimist@1.2.5"}},
		{"berry-basic", 0, "computed", nil, []string{"minimist@0.0.8", "minimist@1.2.5"}},
		{"v1-sources", 0, "partial", []string{"unsupported_resolution"}, []string{"minimist@0.0.8", "minimist@1.2.5"}},
		{"berry-protocols", 0, "partial", []string{"unsupported_resolution"}, []string{"minimist@1.2.5"}},
		{"v1-workspaces", 3, "computed", nil, []string{"lodash@4.17.20", "minimist@1.2.5"}},
		{"berry-workspaces", 0, "computed", nil, []string{"lodash@4.17.20", "minimist@1.2.5", "node-fetch@2.6.0"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, out := yarnCopies(t, yarnTarget(t, tc.name), tc.name, tc.code)
			if p.Status != tc.status || !slices.Equal(p.Reasons, tc.reasons) || p.MemberReason != "" {
				t.Fatalf("assessment %s %q %q", p.Status, p.Reasons, p.MemberReason)
			}
			if got := affectedCopies(p); !slices.Equal(got, tc.affected) {
				t.Errorf("affected copies %q, want %q", got, tc.affected)
			}
			for _, c := range p.Copies {
				if c.Location != c.Name+"@"+c.Version || len(c.Members) == 0 {
					t.Errorf("copy %+v", c)
				}
			}
			if strings.HasSuffix(tc.name, "-workspaces") {
				i := slices.IndexFunc(p.Copies, func(c facts.Copy) bool { return c.Location == "lodash@4.17.20" })
				if i < 0 || !slices.ContainsFunc(p.Copies[i].Members, func(m facts.MemberReach) bool { return m.Dir == "packages/b" && m.Scope == "prod" }) {
					t.Errorf("lodash members %+v", p.Copies)
				}
			}
			f := findings(t, out)
			// Candidates are evaluated (slice 4); offline, the releases are missing.
			if r := f.Remediation; r == nil || r.Projects[0].Copies != tc.status || r.Projects[0].Candidates != "partial" {
				t.Errorf("remediation %+v", f.Remediation)
			}
			cands := companionCandidates(t, out)
			if len(cands) != 1 || cands[0].Status != "partial" || slices.Contains(cands[0].Reasons, "ecosystem") {
				t.Errorf("candidates %+v", cands)
			}
			if digest := string(get(t, filepath.Join(out, "digest.md"))); !strings.Contains(digest, "Candidate evaluation: on.") {
				t.Errorf("digest.md does not state candidate coverage")
			}
			// The queries read the same graph from the saved lockfile and declarations.
			if rebuilt := queryOK(t, "evidence", "--bundle", out); rebuilt != string(get(t, filepath.Join(out, "evidence.json"))) {
				t.Errorf("query evidence differs from evidence.json")
			}
			if copy := queryOK(t, "copy", tc.affected[0], "--bundle", out); !strings.Contains(copy, `"locator":"`+tc.affected[0]+`"`) {
				t.Errorf("query copy: %s", copy)
			}
			if why := queryOK(t, "why", strings.Split(tc.affected[0], "@")[0], "--bundle", out); !strings.Contains(why, "package.json") {
				t.Errorf("query why: %s", why)
			}
		})
	}
}

// AC15: a project patch is one copy, not public; a copy that is not public is still affected.
func TestYarnProtocolCopies(t *testing.T) {
	parallel(t)
	p, out := yarnCopies(t, yarnTarget(t, "berry-protocols"), "berry-protocols", 0)
	i := slices.IndexFunc(p.Copies, func(c facts.Copy) bool { return c.Location == "minimist@1.2.5" })
	if i < 0 || p.Copies[i].Public || p.Copies[i].Status != "affected" {
		t.Fatalf("patched copy %+v", p.Copies)
	}
	limits := projectLimits(findings(t, out), yarnProject(t, findings(t, out)))
	if !slices.Contains(limits, "1 patched copies: advisories are matched on the unpatched version") {
		t.Errorf("limits %q", limits)
	}
}

// AC31: the declaration the lockfile lacks makes the assessment partial. The fixture also holds
// a parent-path resolution the audit does not understand, so by D-5 the unresolved edges are
// named overrides_incompletely_captured rather than missing_snapshot.
func TestYarnDriftCopies(t *testing.T) {
	parallel(t)
	for _, name := range []string{"v1-resolutions", "berry-resolutions"} {
		t.Run(name, func(t *testing.T) {
			p, _ := yarnCopies(t, yarnTarget(t, name), name, 0)
			if p.Status != "partial" || !slices.Equal(p.Reasons, []string{"overrides_incompletely_captured"}) {
				t.Fatalf("assessment %s %q", p.Status, p.Reasons)
			}
		})
	}
}

// Review r1: two members declaring one link: and one relative patch: range each get their own
// key from Yarn, bound by the member's locator. Each edge resolves to its member's key, so
// nothing is drift, the link is one followed local package (Audit 23 D-3) and the patched copy
// is attributed to both members.
func TestYarnTwoParents(t *testing.T) {
	parallel(t)
	p, out := yarnCopies(t, yarnTarget(t, "berry-two-parents"), "berry-two-parents", 0)
	if p.Status != "computed" || len(p.Reasons) != 0 {
		t.Fatalf("assessment %s %q", p.Status, p.Reasons)
	}
	i := slices.IndexFunc(p.Copies, func(c facts.Copy) bool { return c.Location == "minimist@1.2.5" })
	if i < 0 || p.Copies[i].Status != "affected" || len(p.Copies[i].Members) != 2 {
		t.Fatalf("copies %+v", p.Copies)
	}
	if drift := runManifest(t, out).Projects[0].ManifestDrift; len(drift) != 0 {
		t.Fatalf("manifest_drift %+v", drift)
	}
	f := findings(t, out)
	if limits := projectLimits(f, yarnProject(t, f)); slices.ContainsFunc(limits, func(l string) bool {
		return strings.Contains(l, "not in yarn.lock") || strings.Contains(l, "reached from no declared root")
	}) {
		t.Fatalf("limits %q", limits)
	}
}

// Review r1: the usage scan reads a Yarn dependency's install script from the installed
// package.json it reads bin names from, so has_install_script applies to Yarn as to npm.
func TestYarnUsageInstallScript(t *testing.T) {
	parallel(t)
	target := yarnTarget(t, "berry-workspaces")
	put(t, filepath.Join(target, "node_modules", "minimist", "package.json"), []byte(`{"name":"minimist","scripts":{"postinstall":"node x.js"}}`))
	_, out := yarnCopies(t, target, "berry-workspaces", 0)
	ref := runManifest(t, out).Projects[0].UsageEvidence
	if ref == nil {
		t.Fatal("no usage evidence")
	}
	var result usagescan.Result
	if err := json.Unmarshal(get(t, filepath.Join(out, filepath.FromSlash(ref.Path))), &result); err != nil {
		t.Fatal(err)
	}
	if d := result.Dependencies["minimist"]; !slices.Contains(d.Guards, usagescan.GuardInstallScript) || slices.Contains(d.Guards, usagescan.GuardBinUnknown) {
		t.Fatalf("minimist %+v", d)
	}
	// lodash is not installed. The Yarn 4 lockfile has no bin block for it, so it has no command;
	// its install script stays unknown, and the result says so.
	if d := result.Dependencies["lodash"]; d.Status != usagescan.StatusNotFound || !d.InstallScriptUnknown || slices.Contains(d.Guards, usagescan.GuardInstallScript) {
		t.Fatalf("lodash %+v", d)
	}
}

// AC20: two saved runs of a Yarn fixture, before and after one version change, compare with
// copy precision: the cleared copy is cleared and the untouched one remains.
func TestCompareYarn(t *testing.T) {
	parallel(t)
	_, before := yarnCopies(t, yarnTarget(t, "berry-basic"), "berry-basic", 0)
	target := yarnTarget(t, "berry-basic")
	edit := func(name string, replace ...string) {
		path := filepath.Join(target, name)
		text := string(get(t, path))
		for i := 0; i < len(replace); i += 2 {
			if !strings.Contains(text, replace[i]) {
				t.Fatalf("%s lacks %q", name, replace[i])
			}
			text = strings.ReplaceAll(text, replace[i], replace[i+1])
		}
		put(t, path, []byte(text))
	}
	edit("package.json", `"minimist": "1.2.5"`, `"minimist": "1.2.6"`)
	edit("yarn.lock", `minimist: "npm:1.2.5"`, `minimist: "npm:1.2.6"`, `"minimist@npm:1.2.5":
  version: 1.2.5
  resolution: "minimist@npm:1.2.5"`, `"minimist@npm:1.2.6":
  version: 1.2.6
  resolution: "minimist@npm:1.2.6"`)
	// The scanner's answer after the change: minimist 1.2.6 with no advisory.
	var raw map[string]any
	if err := json.Unmarshal(fixture(t, "yarn/berry-basic", "all.json"), &raw); err != nil {
		t.Fatal(err)
	}
	for _, result := range raw["results"].([]any) {
		for _, entry := range result.(map[string]any)["packages"].([]any) {
			e := entry.(map[string]any)
			if pkg := e["package"].(map[string]any); pkg["name"] == "minimist" && pkg["version"] == "1.2.5" {
				pkg["version"], pkg["purl"] = "1.2.6", "pkg:npm/minimist@1.2.6"
				e["vulnerabilities"], e["groups"] = []any{}, []any{}
			}
		}
	}
	data, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	yarnScanner(t, data, 1, "")
	after := filepath.Join(t.TempDir(), "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", after, "--remediation-facts", "--offline", "--no-cache")

	s, rows, _ := compareStream(t, before, after)
	if s.Counts.Record.Whole != nil || s.Counts.Record.WholeReason != "no_record_precision_project" {
		t.Errorf("a Yarn project produced record totals: %+v", s.Counts.Record)
	}
	checkTally(t, "copy whole", s.Counts.Copy.Whole, compare.Tally{BeforeAffected: 2, AfterAffected: 1, Cleared: 1, Remaining: 1, Survivors: 1})
	for _, c := range s.Coverage {
		// Both sides capture the Yarn release age (slice 4), so release evidence is complete.
		if c.Dimension == "graph" && c.Status != "complete" || c.Dimension == "release_evidence" && c.Status != "complete" {
			t.Errorf("coverage %+v", c)
		}
	}
	cleared, remaining := 0, 0
	for _, r := range rows {
		if r.Kind != compare.KindAdvisory {
			continue
		}
		switch r.Outcome {
		case compare.OutcomeCleared:
			cleared++
			if r.Before.Units[0].Location != "minimist@1.2.5" || len(r.After.Units) != 1 || r.After.Units[0].Version != "1.2.6" {
				t.Errorf("cleared the wrong copy: %+v -> %+v", r.Before.Units, r.After.Units)
			}
		case compare.OutcomeRemaining:
			remaining++
			if r.Before.Units[0].Location != "minimist@0.0.8" {
				t.Errorf("remaining copy %+v", r.Before.Units)
			}
		default:
			t.Errorf("advisory row %s %s", r.Outcome, r.Subject)
		}
	}
	if cleared != 1 || remaining != 2 {
		t.Errorf("cleared %d remaining %d", cleared, remaining)
	}
}

// Members are attributed for a Yarn workspace: `--member` selects one, its closure follows the
// member links (sub needs a, a needs b) and the digest counts the copies it reaches.
func TestYarnMemberSelection(t *testing.T) {
	parallel(t)
	target := yarnTarget(t, "berry-workspaces")
	yarnScanner(t, fixture(t, "yarn/berry-workspaces", "all.json"), 1, "")
	out := filepath.Join(t.TempDir(), "out")
	expect(t, 0, testEnv(), "run", "--target", target, "--out", out, "--member", "packages/a/sub")
	p := runManifest(t, out).Selection.For(".", "yarn")
	if p == nil || p.Counts == nil || !slices.Equal(p.Closure, []string{"packages/a", "packages/a/sub", "packages/b"}) || p.Outside != 0 {
		t.Fatalf("selection %+v", p)
	}
	if digest := string(get(t, filepath.Join(out, "digest.md"))); !strings.Contains(digest, "node-fetch") {
		t.Errorf("digest.md lacks the member's copy")
	}
}
