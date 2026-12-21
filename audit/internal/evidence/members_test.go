package evidence

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

// memberLimit is the discovery limit text for an excluded member lock.
const memberLimit = ". (npm): workspace member apps/legacy keeps its own lockfile apps/legacy/package-lock.json; it is not audited"

func memberInput() Input {
	in := runInput([]model.Project{npmProject("audited", "")})
	in.Findings.Limits = []string{memberLimit}
	size := int64(42)
	in.Run.ExcludedLocks = []RunExcludedLock{{Owner: ".", Member: "apps/legacy", Path: "apps/legacy/package-lock.json",
		Size: &size, SHA256: "aaaa", DeclaredNotLocked: []string{"late"}}}
	return in
}

func TestEvidenceExcludedLocks(t *testing.T) {
	t.Run("captured", func(t *testing.T) {
		e, err := Build(memberInput())
		if err != nil {
			t.Fatal(err)
		}
		locks := e.Exposure.ExcludedLocks
		if len(locks) != 1 {
			t.Fatalf("excluded locks %+v", locks)
		}
		got := locks[0]
		if got.Owner != "." || got.Member != "apps/legacy" || got.Path != "apps/legacy/package-lock.json" || got.Size == nil ||
			*got.Size != 42 || deref(got.SHA256) != "aaaa" || got.Reason != "member_lock_not_audited" || got.DeploymentGap != "open" ||
			got.NextStep != "audit_member_separately" || !slices.Equal(got.DeclaredNotLocked, []string{"late"}) || got.Links != nil {
			t.Errorf("excluded lock %+v", got)
		}
		if e.Complete {
			t.Error("complete with an excluded lock")
		}
		if !slices.Contains(e.Limits, "excluded_lock:.:apps/legacy") || slices.ContainsFunc(e.Limits, isLegacy) {
			t.Errorf("limits %v", e.Limits)
		}
		checkNeeds(t, e, true)
	})
	t.Run("legacy bundle names the lock from its limit", func(t *testing.T) {
		in := memberInput()
		in.Run.ExcludedLocks = nil
		e, err := Build(in)
		if err != nil {
			t.Fatal(err)
		}
		locks := e.Exposure.ExcludedLocks
		if len(locks) != 1 || locks[0].Member != "apps/legacy" || locks[0].Path != "apps/legacy/package-lock.json" ||
			locks[0].Size != nil || locks[0].SHA256 != nil || locks[0].DeclaredNotLocked != nil {
			t.Fatalf("legacy excluded locks %+v", locks)
		}
		for _, limit := range []string{"excluded_lock:.:apps/legacy", "legacy_bundle:excluded_locks"} {
			if !slices.Contains(e.Limits, limit) {
				t.Errorf("limits %v lack %s", e.Limits, limit)
			}
		}
		checkNeeds(t, e, true)
	})
	t.Run("a nested owner keeps target-relative paths", func(t *testing.T) {
		in := runInput([]model.Project{npmProject("audited", "")})
		in.Findings.Limits = []string{"svc (pnpm): workspace member a keeps its own lockfile a/pnpm-lock.yaml; it is not audited"}
		e, _ := Build(in)
		if l := e.Exposure.ExcludedLocks; len(l) != 1 || l[0].Owner != "svc" || l[0].Member != "svc/a" || l[0].Path != "svc/a/pnpm-lock.yaml" {
			t.Errorf("excluded locks %+v", l)
		}
		in.Project = "."
		if e, _ := Build(in); len(e.Exposure.ExcludedLocks) != 0 {
			t.Errorf("--project . keeps another owner's lock: %+v", e.Exposure.ExcludedLocks)
		}
	})
}

func isLegacy(limit string) bool { return strings.HasPrefix(limit, "legacy_bundle:") }

// TestEvidenceManifestDrift reports captured manifest drift as declared_not_locked edges, once
// per name, beside the lock's own root check.
func TestEvidenceManifestDrift(t *testing.T) {
	lock := readFixture(t, "graph/npm/package-lock.json")
	in := runInput([]model.Project{npmProject("audited", "")})
	graph, err := npm.CopyGraph(lock, []string{"."})
	if err != nil {
		t.Fatal(err)
	}
	in.Graph = func(int) *facts.Graph { return &graph }
	in.RawLock = func(int) ([]byte, error) { return lock, nil }
	in.Policy = npmPolicy
	// "missing" is also found by the lock's root check: one row only.
	in.Run.Projects[0].Drift = []Drift{{Manifest: "package.json", Name: "late", Range: "^1.0.0"},
		{Manifest: "package.json", Name: "missing", Range: "^1.0.0"}, {Manifest: "apps/a/package.json", Name: "url"}}
	e, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	var unlocked []string
	for _, edge := range e.Graph.InconsistentEdges {
		if edge.Reason == "declared_not_locked" {
			unlocked = append(unlocked, strings.Join([]string{edge.Project, edge.From, edge.Name, edge.Range, deref(edge.ResolvedVersion)}, " "))
		}
	}
	want := []string{". apps/a/package.json url  <nil>", ". package.json late ^1.0.0 <nil>", ". package.json missing ^1.0.0 <nil>"}
	if !slices.Equal(unlocked, want) {
		t.Errorf("declared_not_locked:\n%s\nwant:\n%s", strings.Join(unlocked, "\n"), strings.Join(want, "\n"))
	}
}

func linkedProject(dir, sha string) LinkedProject {
	one := 1
	counts := ScopeCounts{AffectedCopies: Count{Value: &one, ProjectsCovered: 1, ProjectsTotal: 1}}
	return LinkedProject{Dir: dir, Ecosystem: "npm", LockSHA256: sha, Scopes: Scopes{All: counts},
		Consistency: Graph{InconsistentEdges: []InconsistentEdge{{Project: dir, From: "package.json", Name: "late", Reason: "declared_not_locked"}},
			UncheckedEdges: map[string]int{}, Gaps: map[string]int{}}}
}

func TestEvidenceLink(t *testing.T) {
	base, err := Build(memberInput())
	if err != nil {
		t.Fatal(err)
	}
	owner := base.Exposure.Scopes
	context := &InstallationContext{Resolver: ContextResolver{Executable: "npm", Version: "12.2.0"},
		Runtime: []ContextTarget{{Runtime: "node@22", Platform: "linux/amd64"}}, ProjectRoots: []string{"."}}
	for _, tc := range []struct {
		name    string
		linked  []LinkedBundle
		results []string
	}{
		{"linked without context", []LinkedBundle{{SideID: "s-1", Target: "legacy", Projects: []LinkedProject{linkedProject(".", "aaaa")}}},
			[]string{"linked s-1 . context_not_captured"}},
		{"linked with context", []LinkedBundle{{SideID: "s-2", Target: "legacy", Context: context, Projects: []LinkedProject{linkedProject(".", "aaaa")}}},
			[]string{"linked s-2 . captured"}},
		{"another lock", []LinkedBundle{{SideID: "s-3", Target: "legacy", Projects: []LinkedProject{linkedProject(".", "bbbb")}}},
			[]string{"stale_digest s-3 . reaudit_member_at_this_lock"}},
		{"same target, member directory", []LinkedBundle{{SideID: "s-4", Target: "repo", Projects: []LinkedProject{linkedProject("apps/legacy", "aaaa")}}},
			[]string{"linked s-4 apps/legacy context_not_captured"}},
		{"another directory", []LinkedBundle{{SideID: "s-5", Target: "other", Projects: []LinkedProject{linkedProject(".", "aaaa")}}},
			[]string{"unmatched"}},
		{"another ecosystem", []LinkedBundle{{SideID: "s-6", Target: "legacy", Projects: []LinkedProject{{Dir: ".", Ecosystem: "pnpm", LockSHA256: "aaaa"}}}},
			[]string{"unmatched"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := Link(base, tc.linked)
			if base.Exposure.ExcludedLocks[0].Links != nil {
				t.Fatal("Link changed its input")
			}
			lock := e.Exposure.ExcludedLocks[0]
			var got []string
			for _, o := range lock.Links {
				if o.DeploymentGap != "open" || o.DeploymentGapReason != "context_unverified_by_audit" {
					t.Errorf("deployment gap %+v", o)
				}
				row := []string{o.Result}
				switch o.Result {
				case "linked":
					row = append(row, deref(o.SideID), deref(o.Project))
					if o.InstallationContext != nil {
						row = append(row, "captured")
					} else {
						row = append(row, deref(o.ContextReason))
					}
					if o.Scopes == nil || o.Scopes.All.AffectedCopies.Value == nil || *o.Scopes.All.AffectedCopies.Value != 1 ||
						o.LockConsistency == nil || len(o.LockConsistency.InconsistentEdges) != 1 {
						t.Errorf("linked counts or consistency %+v", o)
					}
				case "stale_digest":
					row = append(row, deref(o.SideID), deref(o.Project), deref(o.Recovery))
					if o.Scopes != nil {
						t.Errorf("stale observation carries counts %+v", o.Scopes)
					}
				}
				got = append(got, strings.Join(row, " "))
			}
			if !slices.Equal(got, tc.results) {
				t.Errorf("links %q, want %q", got, tc.results)
			}
			if lock.DeploymentGap != "open" || e.Exposure.Scopes != owner || e.Complete {
				t.Errorf("link changed the owner: gap %s, complete %v", lock.DeploymentGap, e.Complete)
			}
		})
	}
}

// A member's Bun lockfile, text or binary, names the bun ecosystem a linked Bun project matches.
func TestLockEcosystem(t *testing.T) {
	for lock, want := range map[string]string{"apps/a/package-lock.json": "npm", "apps/a/pnpm-lock.yaml": "pnpm",
		"apps/a/yarn.lock": "yarn", "apps/a/bun.lock": "bun", "apps/a/bun.lockb": "bun", "apps/a/lock": ""} {
		if got := lockEcosystem(lock); got != want {
			t.Errorf("lockEcosystem(%q) = %q, want %q", lock, got, want)
		}
	}
}
