package workflow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/nativecandidate"
)

func TestNativeDispatchItemBinding(t *testing.T) {
	s := fixture(t)
	s.input.TargetRoot = t.TempDir()
	s = resetScenario(t, s)
	s.plan("parser", "upgrade")
	s.ok("verifier", "baseline", "parser", baseline())
	found := trial("upgrade")
	found.NativeItem = testDigest("item bytes")
	s.ok("verifier", "trial", "parser", found)
	s.artifact("parser", "spec", "upgrade")
	intent := Execution{Candidate: found.Candidate, Spec: testDigest("upgrade"), NativeItem: testDigest("item bytes")}
	bad := intent
	bad.NativeItem = testDigest("another independently reviewed item")
	s.deny("executor", "begin", "parser", bad, "exact trial")
	s.ok("executor", "begin", "parser", intent)
	item := nativecandidate.Item{Plan: nativecandidate.Receipt{SHA256: testDigest("parserplan")},
		Spec: nativecandidate.Receipt{SHA256: intent.Spec}, Changes: []nativecandidate.Change{{Path: "worker/lock"}}}
	if err := nativeItemMatches(s.state.Items["parser"], intent, item, intent.NativeItem); err != nil {
		t.Fatal(err)
	}
	item.Changes[0].Path = "app/lock"
	if err := nativeItemMatches(s.state.Items["parser"], intent, item, intent.NativeItem); err == nil || !strings.Contains(err.Error(), "scope") {
		t.Fatalf("out-of-scope change: %v", err)
	}
}

func resetScenario(t *testing.T, s *scenario) *scenario {
	t.Helper()
	state, err := Replay(s.input, nil)
	if err != nil {
		t.Fatal(err)
	}
	s.state, s.events = state, nil
	s.ok("verifier", "intake", "", intakeCoverage(s.input, "app", "worker"))
	return s
}

func TestNativeDispatchClaimIsSingleUse(t *testing.T) {
	if !nativeDispatchSupported {
		t.Skip("native dispatch is supported on darwin and linux")
	}
	s := fixture(t)
	s.input.TargetRoot = t.TempDir()
	s = resetScenario(t, s)
	s.plan("parser", "upgrade")
	s.ok("verifier", "baseline", "parser", baseline())
	found := trial("upgrade")
	found.NativeItem = testDigest("native item")
	s.ok("verifier", "trial", "parser", found)
	s.artifact("parser", "spec", "upgrade")
	intent := Execution{Candidate: found.Candidate, Spec: testDigest("upgrade"), NativeItem: testDigest("native item")}
	s.ok("executor", "begin", "parser", intent)
	dir := filepath.Join(t.TempDir(), "run")
	pin, err := Initialize(dir, s.input)
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range s.events {
		if _, err := Append(dir, pin, event); err != nil {
			t.Fatal(err)
		}
	}
	claim := s.event("executor", "dispatch", "parser", intent)
	if _, err := Append(dir, pin, claim); err == nil {
		t.Fatal("ordinary record accepted native dispatch")
	}
	if _, err := appendEvent(dir, pin, claim, true); err != nil {
		t.Fatal(err)
	}
	if _, err := appendEvent(dir, pin, claim, true); err == nil {
		t.Fatal("a recorded claim could dispatch a second time")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	unlock, err := lockNative(root, "parser")
	if err != nil {
		t.Fatal(err)
	}
	s.events = append(s.events, claim)
	s.state, err = Load(dir, pin)
	if err != nil {
		t.Fatal(err)
	}
	r := NativeApplyRequest{Run: dir, Pin: pin, Head: s.state.Head, Event: claim, Recover: true}
	if _, err := claimNative(s.state, r, s.state.Items["parser"]); err != nil {
		t.Fatal(err)
	}
	r.Event.ID = "substituted"
	if _, err := claimNative(s.state, r, s.state.Items["parser"]); err == nil {
		t.Fatal("recovery accepted a different claim")
	}

	resolved := s.event("verifier", "resolve", "parser", Resolve{Execution: intent, Outcome: "absent", ObservedTree: s.state.Base, Evidence: testDigest("observed unchanged after run stopped")})
	if _, err := Append(dir, pin, resolved); err == nil {
		t.Fatal("reconciled an effect during dispatch")
	}
	unlock()
	if state, err := Append(dir, pin, resolved); err != nil || state.Items["parser"].execution != nil {
		t.Fatalf("confirmed absent effect could not be reconciled: %v", err)
	}
}

func TestNativeDispatchRechecksCurrentScope(t *testing.T) {
	s := fixture(t)
	s.input.TargetRoot = t.TempDir()
	s = resetScenario(t, s)
	s.plan("parser", "upgrade")
	s.ok("verifier", "baseline", "parser", baseline())
	trial := trial("upgrade")
	trial.NativeItem = testDigest("native item")
	s.ok("verifier", "trial", "parser", trial)
	s.artifact("parser", "spec", "upgrade")
	intent := Execution{Candidate: trial.Candidate, Spec: testDigest("upgrade"), NativeItem: testDigest("native item")}
	s.ok("executor", "begin", "parser", intent)
	s.ok("verifier", "intake", "", intakeCoverage(s.input, "app"))
	s.deny("executor", "dispatch", "parser", intent, "scope evidence unavailable")
}

func TestNativeRecoveryRejectsEarlierClaimForSameIntent(t *testing.T) {
	s := fixture(t)
	s.input.TargetRoot = t.TempDir()
	s = resetScenario(t, s)
	s.plan("parser", "upgrade")
	s.ok("verifier", "baseline", "parser", baseline())
	trial := trial("upgrade")
	trial.NativeItem = testDigest("native")
	s.ok("verifier", "trial", "parser", trial)
	s.artifact("parser", "spec", "native")
	intent := Execution{Candidate: trial.Candidate, Spec: testDigest("native"), NativeItem: trial.NativeItem}
	s.ok("executor", "begin", "parser", intent)
	s.ok("executor", "dispatch", "parser", intent)
	prior := s.events[len(s.events)-1]
	s.ok("verifier", "resolve", "parser", Resolve{Execution: intent, Outcome: "absent", ObservedTree: s.input.Base, Evidence: testDigest("first never took effect")})
	s.ok("executor", "begin", "parser", intent)
	s.ok("executor", "dispatch", "parser", intent)
	r := NativeApplyRequest{Event: prior, Recover: true}
	if _, err := claimNative(s.state, r, s.state.Items["parser"]); err == nil {
		t.Fatal("recovery reused the earlier claim for the same item")
	}
	r.Event = s.events[len(s.events)-1]
	if _, err := claimNative(s.state, r, s.state.Items["parser"]); err != nil {
		t.Fatalf("active claim could not resume: %v", err)
	}
}
