package control

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
)

func repo(t *testing.T) (Genesis, map[string]ed25519.PrivateKey, Action) {
	t.Helper()
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = []string{"PATH=/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "HOME=" + dir}
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		if len(out) > 0 {
			return string(out[:len(out)-1])
		}
		return ""
	}
	git("init", "-q")
	git("config", "user.name", "fixture")
	git("config", "user.email", "fixture@example.invalid")
	save := func(data string) string {
		if err := os.WriteFile(filepath.Join(dir, "package-lock.json"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		git("add", "package-lock.json")
		git("commit", "-q", "-m", "fixture")
		return git("rev-parse", "HEAD")
	}
	g := baseline()
	g.Repository, _ = filepath.EvalSymlinks(dir)
	g.Base = save("1")
	g.Tree = git("rev-parse", "HEAD^{tree}")
	g.Environment = h("2")
	g.Policy = h("3")
	g.Framework = h("4")
	g.Paths = map[string][]string{"a": {"package-lock.json"}}
	g.Baseline = json.RawMessage(`{"test":true}`)
	p := proposal("a")
	p.Plan.Paths = g.Paths["a"]
	p.Plan.Trials[0].Base = g.Base
	p.Plan.Trials[0].Commit = save("2")
	g.Keys = map[string]string{}
	priv := map[string]ed25519.PrivateKey{}
	for _, role := range []string{"lead", "reviewer", "owner", "verifier"} {
		pub, k, err := ed25519.GenerateKey(nil)
		if err != nil {
			t.Fatal(err)
		}
		priv[role] = k
		g.Keys[role] = hex.EncodeToString(pub)
	}
	g.Artifacts = t.TempDir()
	if err := os.Chmod(g.Artifacts, 0700); err != nil {
		t.Fatal(err)
	}
	keep := func(v any) string {
		id, err := Retain(g.Artifacts, bytes.NewReader(wire(v)))
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	g.Environment = keep("environment")
	g.Policy = keep("policy")
	trial := &p.Plan.Trials[0]
	trial.Runtime = keep("runtime")
	trial.Resolver = keep("resolver")
	trial.Evidence = ""
	trial.Evidence = keep(struct {
		Trial
		Exit int
		Log  string
	}{*trial, 0, keep("resolved")})
	p.Plan.Checks.Harness = keep("harness")
	p.Plan.Checks.Runner = keep("runner")
	return g, priv, p
}
func submitRecord(dir, head string, a Action, k ed25519.PrivateKey) (*Journal, error) {
	return Record(dir, head, h("4"), k, func(Genesis) (Action, error) { return a, nil })
}
func TestJournalDispatchRecovery(t *testing.T) {
	g, k, p := repo(t)
	dir := filepath.Join(t.TempDir(), "run")
	j, err := Create(dir, g)
	if err != nil {
		t.Fatal(err)
	}
	submit := func(a Action, role string) {
		t.Helper()
		j, err = submitRecord(dir, j.Head, a, k[role])
		if err != nil {
			t.Fatal(err)
		}
	}
	first := j.Head
	submit(p, "lead")
	subject := j.State.Items["a"].Subject
	dispatch := step("dispatch", "a", subject)
	if _, err := submitRecord(dir, j.Head, dispatch, k["lead"]); err == nil {
		t.Fatal("direct dispatch bypass")
	}
	review := step("review", "a", subject)
	if _, err := submitRecord(dir, j.Head, review, k["lead"]); err == nil {
		t.Fatal("self-review")
	}
	if _, err := submitRecord(dir, first, review, k["reviewer"]); err == nil {
		t.Fatal("stale head")
	}
	submit(review, "reviewer")
	head := j.Head
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() { _, _ = submitRecord(dir, head, dispatch, k["lead"]) })
	}
	wg.Wait()
	j, err = Read(dir, "")
	if err != nil || j.Sequence != 3 || j.State.Items["a"].Next != "observe" {
		t.Fatal(j, err)
	}
	if _, err := submitRecord(dir, j.Head, dispatch, k["lead"]); err == nil {
		t.Fatal("repeated dispatch")
	}
	denyAbsent := step("absent", "a", subject)
	denyAbsent.Reason = g.Environment
	if _, err := submitRecord(dir, j.Head, denyAbsent, k["verifier"]); err == nil {
		t.Fatal("lost existing claim")
	}
	submit(step("observe", "a", subject), "verifier")
	if j.State.Items["a"].Next != "verify" {
		t.Fatal("lost candidate")
	}
	if err := os.WriteFile(filepath.Join(dir, "00000002.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(dir, j.Head); err == nil {
		t.Fatal("accepted corrupt journal")
	}
}
func TestDisallowReusedKeys(t *testing.T) {
	g, _, _ := repo(t)
	g.Keys["lead"] = g.Keys["reviewer"]
	if _, err := Create(filepath.Join(t.TempDir(), "run"), g); err == nil {
		t.Fatal("reused key")
	}
}

func TestRejectModeOnlyTrial(t *testing.T) {
	g, _, p := repo(t)
	for _, args := range [][]string{{"reset", "--soft", g.Base}, {"update-index", "--chmod=+x", "package-lock.json"}, {"-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-qm", "mode"}} {
		cmd := exec.Command("/usr/bin/git", args...)
		cmd.Dir = g.Repository
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("/usr/bin/git", "rev-parse", "HEAD")
	cmd.Dir = g.Repository
	raw, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	p.Plan.Trials[0].Commit = string(raw[:len(raw)-1])
	if g.checkPlan(p.Plan) == nil {
		t.Fatal("accepted executable dependency file")
	}
}

func TestManifestPolicy(t *testing.T) {
	base := []byte(`{"name":"fixture","dependencies":{"lib":"1.0.0"},"scripts":{"test":"node test"}}`)
	for _, other := range []string{
		`{"name":"fixture","dependencies":{"lib":"1.1.0"},"scripts":{"postinstall":"node setup"}}`,
		`{"name":"fixture","dependencies":{"lib":"1.1.0"},"scripts":{"test":"node test"},"engines":{"node":"99"}}`,
		`{"name":"fixture","name":"fixture","scripts":{"test":"node test"}}`,
	} {
		if dependencyFieldsOnly(base, []byte(other)) {
			t.Fatalf("unreviewed caller change %s", other)
		}
	}
	if !dependencyFieldsOnly(base, []byte(`{"name":"fixture","dependencies":{"lib":"1.1.0"},"scripts":{"test":"node test"}}`)) {
		t.Fatal("ordinary release held")
	}
}

func TestReplayRejectsUnboundVerifierRecord(t *testing.T) {
	g, k, p := repo(t)
	j, err := Create(filepath.Join(t.TempDir(), "run"), g)
	if err != nil {
		t.Fatal(err)
	}
	accept(t, j.State, p)
	subject := j.State.Items["a"].Subject
	for _, kind := range []string{"review", "dispatch", "observe"} {
		accept(t, j.State, step(kind, "a", subject))
	}
	a := step("verify", "a", subject)
	a.Proof = proof("a")
	a.Proof.Commit = p.Plan.Trials[0].Commit
	a.Proof.Behavior["a"] = Pair{measured(g.Base, "200", "404"), measured(a.Proof.Commit, "200", "404")}
	e := event{"zazzles.local/1", j.Head, "2026-12-12T00:00:00Z", "verifier", 1, a}
	raw := wire(signed{e, ed25519.Sign(k["verifier"], wire(e))})
	if err := j.replay(raw); err == nil {
		t.Fatal("accepted verifier signature without bound source receipt")
	}
}

func TestProtectedManifestPrecision(t *testing.T) {
	if dependencyFieldsOnly([]byte(`{"config":{"id":9007199254740992}}`), []byte(`{"config":{"id":9007199254740993}}`)) {
		t.Fatal("lost precise protected value")
	}
}

func TestExactDiffRecords(t *testing.T) {
	old, new := oid("1"), oid("2")
	row := ":100644 100644 " + old + " " + new + " M\x00"
	raw := row + "b/space file\x00" + row + "a\x00"
	changed, err := parseChanges(raw)
	if err != nil || changed["b/space file"].before != old || changed["a"].after != new {
		t.Fatal(changed, err)
	}
	for _, malformed := range []string{"", raw + row, raw + row + "a\x00", row + ".env\x00", row + "a"} {
		if _, err := parseChanges(malformed); err == nil {
			t.Fatalf("accepted %q", malformed)
		}
	}
}

func TestPrepareWithoutWriteLock(t *testing.T) {
	g, keys, p := repo(t)
	dir := filepath.Join(t.TempDir(), "run")
	j, err := Create(dir, g)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Record(dir, j.Head, g.Framework, keys["lead"], func(Genesis) (Action, error) {
		independent, err := os.Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer independent.Close()
		if err := syscall.Flock(int(independent.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
			t.Fatal("writer blocked during preparation", err)
		}
		independent.Close()
		if _, err := submitRecord(dir, j.Head, p, keys["lead"]); err != nil {
			t.Fatal(err)
		}
		return p, nil
	})
	if err == nil {
		t.Fatal("appended after concurrent update")
	}
	if latest, err := Read(dir, ""); err != nil || latest.Sequence != 1 {
		t.Fatal("lost concurrent update", err)
	}
}
