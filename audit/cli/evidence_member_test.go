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

	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// savedRun decodes a bundle's raw/run.json.
func savedRun(t *testing.T, out string) manifest {
	t.Helper()
	var m manifest
	if err := json.Unmarshal(get(t, filepath.Join(out, "raw", "run.json")), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// linkedEvidence prints the owner's evidence with linked bundles, checks it against the
// schema and decodes it strictly.
func linkedEvidence(t *testing.T, owner string, links ...string) evidence.Evidence {
	t.Helper()
	args := []string{"evidence", "--bundle", owner}
	for _, link := range links {
		args = append(args, "--link", link)
	}
	data := []byte(queryOK(t, args...))
	if err := schema.Validate(schema.Evidence, data, schema.Current); err != nil {
		t.Fatalf("linked evidence breaks its schema: %v", err)
	}
	var e evidence.Evidence
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&e); err != nil {
		t.Fatal(err)
	}
	return e
}

// TestEvidenceMemberLock checks that a workspace member that keeps its own lock, which predates
// a manifest addition, is shown beside the owner's totals and linked by digest only.
func TestEvidenceMemberLock(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	owner, _ := evidenceRun(t, "member-lock", "")
	lockBytes := get(t, "../testdata/evidence/member-lock/apps/legacy/package-lock.json")

	m := savedRun(t, owner)
	if len(m.ExcludedLocks) != 1 {
		t.Fatalf("run.json excluded_locks %+v", m.ExcludedLocks)
	}
	captured := m.ExcludedLocks[0]
	if captured.Owner != "." || captured.Member != "apps/legacy" || captured.Path != "apps/legacy/package-lock.json" ||
		captured.Size == nil || *captured.Size != int64(len(lockBytes)) || captured.SHA256 != digest(lockBytes) ||
		!slices.Equal(captured.DeclaredNotLocked, []string{"late"}) {
		t.Errorf("captured excluded lock %+v", captured)
	}
	if drift := m.Projects[0].ManifestDrift; drift != nil {
		t.Errorf("the root lock covers both manifests, drift %+v", drift)
	}
	replay := filepath.Join(t.TempDir(), "replay")
	invoke(ownEnv(t, testEnv()), "ingest", "--raw", filepath.Join(owner, "raw"), "--out", replay)
	if got := savedRun(t, replay).ExcludedLocks; !slices.EqualFunc(got, m.ExcludedLocks, func(a, b excludedLock) bool {
		return a.Path == b.Path && a.SHA256 == b.SHA256 && slices.Equal(a.DeclaredNotLocked, b.DeclaredNotLocked)
	}) {
		t.Errorf("replay excluded locks %+v, want the saved %+v", got, m.ExcludedLocks)
	}

	e := savedEvidence(t, owner)
	locks := e.Exposure.ExcludedLocks
	if len(locks) != 1 || locks[0].Owner != "." || locks[0].Member != "apps/legacy" || locks[0].Path != "apps/legacy/package-lock.json" ||
		deref(locks[0].SHA256) != digest(lockBytes) || locks[0].Size == nil || *locks[0].Size != int64(len(lockBytes)) ||
		!slices.Equal(locks[0].DeclaredNotLocked, []string{"late"}) || locks[0].DeploymentGap != "open" ||
		locks[0].Reason != "member_lock_not_audited" || locks[0].NextStep != "audit_member_separately" || locks[0].Links != nil {
		t.Fatalf("owner excluded locks %+v", locks)
	}
	if e.Complete || !slices.Contains(e.Limits, "excluded_lock:.:apps/legacy") {
		t.Errorf("complete %v, limits %v", e.Complete, e.Limits)
	}
	if !slices.ContainsFunc(e.Needs, func(n evidence.Need) bool { return n.Need == "deployment_context" }) {
		t.Errorf("needs %+v lack deployment_context", e.Needs)
	}
	ownerCounts := "2 (1/1) | 2 (1/1) | 2 (1/1) | 2 (1/1)"
	if got := scopeKey(e.Exposure.Scopes.All); got != ownerCounts || scopeKey(e.Exposure.Scopes.Prod) != ownerCounts {
		t.Errorf("owner all %s prod %s, want %s", got, scopeKey(e.Exposure.Scopes.Prod), ownerCounts)
	}

	// The report and summary.md show the lock beside the totals and in the first-screen block.
	section, block, summary := evidenceViews(t, owner)
	row := fmt.Sprintf(`<tr data-lock="apps/legacy/package-lock.json"><td><code>apps/legacy/package-lock.json</code></td><td><code>.</code></td>`+
		`<td><code>apps/legacy</code></td><td>%d bytes</td><td><code>%s</code></td><td>late</td><td><code>member_lock_not_audited</code></td>`+
		`<td>open</td><td><code>audit_member_separately</code></td></tr>`, len(lockBytes), digest(lockBytes))
	if at := strings.Index(section, row); at < strings.Index(section, `class="evidence-units"`) || at > strings.Index(section, "Association precision") {
		t.Errorf("the evidence section does not show the lock beside the totals:\n%s", section)
	}
	if !strings.Contains(block, "Excluded member locks: 1, not audited: <code>apps/legacy/package-lock.json</code> (owner <code>.</code>).") ||
		!strings.Contains(summary, "Excluded member locks: 1, not audited: `apps/legacy/package-lock.json` (owner `.`).") {
		t.Errorf("first-screen block or summary.md lacks the lock:\n%s\n%s", block, summary)
	}

	t.Run("owner counts do not depend on the member lock", func(t *testing.T) {
		dir := t.TempDir()
		target := cloneFixture(t, dir, "evidence/member-lock")
		if err := os.Remove(filepath.Join(target, "apps", "legacy", "package-lock.json")); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(dir, "bundle")
		invoke(ownEnv(t, testEnv()), "run", "--target", target, "--out", out, "--no-input")
		plain := savedEvidence(t, out)
		if scopesKey(plain.Exposure.Scopes) != scopesKey(e.Exposure.Scopes) || len(plain.Exposure.ExcludedLocks) != 0 {
			t.Errorf("owner counts changed with the member lock: %s vs %s", scopesKey(plain.Exposure.Scopes), scopesKey(e.Exposure.Scopes))
		}
		run := string(get(t, filepath.Join(out, "raw", "run.json")))
		if strings.Contains(run, `"excluded_locks"`) || strings.Contains(run, `"manifest_drift"`) {
			t.Error("a run without an excluded lock or drift writes the new keys")
		}
	})

	member, _ := evidenceRun(t, "member-lock/apps/legacy", "")
	t.Run("isolated member audit", func(t *testing.T) {
		m := savedRun(t, member)
		replay := filepath.Join(t.TempDir(), "replay")
		invoke(ownEnv(t, testEnv()), "ingest", "--raw", filepath.Join(member, "raw"), "--out", replay)
		if got := savedRun(t, replay).Projects[0].ManifestDrift; !slices.Equal(got, m.Projects[0].ManifestDrift) {
			t.Errorf("replay drift %+v", got)
		}
		if drift := m.Projects[0].ManifestDrift; len(drift) != 1 || drift[0] != (manifestDrift{Manifest: "package.json", Name: "late", Range: "^2.0.0"}) {
			t.Errorf("member manifest drift %+v", drift)
		}
		e := savedEvidence(t, member)
		if !slices.Contains(e.Graph.InconsistentEdges, evidence.InconsistentEdge{Project: ".", From: "package.json", Name: "late",
			Range: "^2.0.0", Reason: "declared_not_locked"}) {
			t.Errorf("member graph %+v lacks declared_not_locked late", e.Graph.InconsistentEdges)
		}
	})

	saved := get(t, filepath.Join(owner, evidenceName))
	side, err := loadSide(member)
	if err != nil {
		t.Fatal(err)
	}
	observation := func(t *testing.T, links ...string) evidence.LinkedObservation {
		t.Helper()
		got := linkedEvidence(t, owner, links...)
		if scopesKey(got.Exposure.Scopes) != scopesKey(e.Exposure.Scopes) || got.Complete {
			t.Errorf("linking changed the owner's counts")
		}
		lock := got.Exposure.ExcludedLocks[0]
		if len(lock.Links) != 1 || lock.DeploymentGap != "open" {
			t.Fatalf("links %+v", lock.Links)
		}
		o := lock.Links[0]
		if o.DeploymentGap != "open" || o.DeploymentGapReason != "context_unverified_by_audit" {
			t.Errorf("deployment gap %s %s", o.DeploymentGap, o.DeploymentGapReason)
		}
		return o
	}
	t.Run("linked without a context", func(t *testing.T) {
		o := observation(t, member)
		if o.Result != "linked" || deref(o.SideID) != side.ID || deref(o.Project) != "." || deref(o.LockSHA256) != digest(lockBytes) ||
			deref(o.ContextReason) != "context_not_captured" || o.InstallationContext != nil {
			t.Errorf("observation %+v", o)
		}
		if o.Scopes == nil || scopeKey(o.Scopes.All) != "1 (1/1) | 1 (1/1) | 1 (1/1) | 1 (1/1)" {
			t.Errorf("linked counts %+v", o.Scopes)
		}
		if o.LockConsistency == nil || !slices.ContainsFunc(o.LockConsistency.InconsistentEdges, func(edge evidence.InconsistentEdge) bool {
			return edge.Name == "late" && edge.Reason == "declared_not_locked"
		}) {
			t.Errorf("linked lock consistency %+v", o.LockConsistency)
		}
		if !bytes.Equal(get(t, filepath.Join(owner, evidenceName)), saved) || queryOK(t, "evidence", "--bundle", owner) != string(saved) {
			t.Error("--link wrote into the bundle or changed the plain rebuild")
		}
	})
	t.Run("linked with a captured context", func(t *testing.T) {
		dir := t.TempDir()
		target := cloneFixture(t, dir, "evidence/member-lock/apps/legacy")
		withContext := auditTargetCode(t, target, filepath.Join(dir, "bundle"), "npm")
		o := observation(t, withContext)
		c := o.InstallationContext
		if o.Result != "linked" || o.ContextReason != nil || c == nil || c.Resolver.Executable != "npm" || c.Resolver.Version != "12.2.0" ||
			len(c.Runtime) != 1 || c.Runtime[0] != (evidence.ContextTarget{Runtime: "node 24", Platform: "linux-x64"}) ||
			!slices.Equal(c.ProjectRoots, []string{"."}) {
			t.Errorf("observation %+v, context %+v", o, c)
		}
	})
	t.Run("a member bundle at another lock is stale", func(t *testing.T) {
		relocked, _ := evidenceRun(t, "member-lock/apps/legacy", "member-lock-relocked")
		o := observation(t, relocked)
		if o.Result != "stale_digest" || deref(o.Recovery) != "reaudit_member_at_this_lock" || o.Scopes != nil || o.SideID == nil {
			t.Errorf("observation %+v", o)
		}
	})
	t.Run("an unrelated bundle is unmatched", func(t *testing.T) {
		other, _ := evidenceRun(t, "units/npm", "")
		if o := observation(t, other); o.Result != "unmatched" || o.SideID != nil {
			t.Errorf("observation %+v", o)
		}
	})
	t.Run("a linked bundle that fails validation exits 3", func(t *testing.T) {
		dir := t.TempDir()
		copyTree(t, member, dir)
		lock := filepath.Join(dir, "raw", "projects", "1", "package-lock.json")
		put(t, lock, append(get(t, lock), ' '))
		r := queryRun(t, "evidence", "--bundle", owner, "--link", dir)
		if r.code != exitNotClean || r.stdout != "" {
			t.Errorf("tampered link: exit %d\nstdout %s\nstderr %s", r.code, r.stdout, r.stderr)
		}
	})
}

// scopesKey lists every scope's counts.
func scopesKey(s evidence.Scopes) string {
	return strings.Join([]string{scopeKey(s.All), scopeKey(s.Prod), scopeKey(s.Dev), scopeKey(s.Unknown)}, " / ")
}

// auditTargetCode audits a target with a comparison context, whatever its exit code, and
// returns the bundle.
func auditTargetCode(t *testing.T, target, out, context string) string {
	t.Helper()
	context = filepath.Join("../testdata/compare/contexts", context+".json")
	invoke(ownEnv(t, testEnv()), "run", "--target", target, "--out", out, "--no-input", "--comparison-context", context)
	if _, err := os.Stat(filepath.Join(out, "raw", "run.json")); err != nil {
		t.Fatal("no bundle written")
	}
	return out
}

// TestLockDrift pins the capture's importer rules: names only, plain ranges only, and an
// importer the lock has no entry for is not checked.
func TestLockDrift(t *testing.T) {
	manifest := []byte(`{"dependencies":{"kept":"^1.0.0","late":"^2.0.0","url":"git+https://user:secret@example.invalid/r.git"},` +
		`"devDependencies":{"tool":"workspace:*","abs":"file:/home/user/x"},"optionalDependencies":{"opt":"~1.0.0"}}`)
	npmLock := []byte(`{"lockfileVersion":3,"packages":{"":{"dependencies":{"kept":"^1.0.0"},"devDependencies":{"tool":"*"}},` +
		`"apps/a":{"optionalDependencies":{"opt":"~1.0.0"}}}}`)
	pnpmLock := []byte("lockfileVersion: '9.0'\nimporters:\n  .:\n    dependencies:\n      kept:\n        specifier: ^1.0.0\n        version: 1.0.0\n" +
		"  apps/a:\n    devDependencies:\n      tool:\n        specifier: workspace:*\n        version: link:../tool\n")
	pnpmSix := []byte("lockfileVersion: '6.0'\ndependencies:\n  kept:\n    specifier: ^1.0.0\n    version: 1.0.0\n")
	key := func(drift []manifestDrift) string {
		var out []string
		for _, d := range drift {
			out = append(out, d.Manifest+" "+d.Name+" "+d.Range)
		}
		return strings.Join(out, ", ")
	}
	for _, tc := range []struct {
		name, ecosystem, member string
		lock                    []byte
		want                    string
	}{
		{"npm root", "npm", ".", npmLock, "package.json abs , package.json late ^2.0.0, package.json opt ~1.0.0, package.json url "},
		{"npm member", "npm", "apps/a", npmLock,
			"apps/a/package.json abs , apps/a/package.json kept ^1.0.0, apps/a/package.json late ^2.0.0, apps/a/package.json tool workspace:*, apps/a/package.json url "},
		{"npm importer absent", "npm", "apps/b", npmLock, ""},
		{"npm v1 lock", "npm", ".", []byte(`{"lockfileVersion":1,"dependencies":{}}`), ""},
		{"pnpm root", "pnpm", ".", pnpmLock, "package.json abs , package.json late ^2.0.0, package.json opt ~1.0.0, package.json tool workspace:*, package.json url "},
		{"pnpm member", "pnpm", "apps/a", pnpmLock,
			"apps/a/package.json abs , apps/a/package.json kept ^1.0.0, apps/a/package.json late ^2.0.0, apps/a/package.json opt ~1.0.0, apps/a/package.json url "},
		{"pnpm v6 single importer", "pnpm", ".", pnpmSix, "package.json abs , package.json late ^2.0.0, package.json opt ~1.0.0, package.json tool workspace:*, package.json url "},
		{"yarn is not read", "yarn", ".", npmLock, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := lockDrift(tc.ecosystem, manifest, tc.lock, tc.member)
			if key(got) != tc.want {
				t.Errorf("drift %q, want %q", key(got), tc.want)
			}
			for _, d := range got {
				if strings.Contains(d.Range, "secret") || strings.Contains(d.Range, "/home") {
					t.Errorf("drift keeps a credential or local path: %+v", d)
				}
			}
		})
	}
}
