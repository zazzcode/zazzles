package workflow

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestStoreReplay(t *testing.T) {
	s := fixture(t)
	dir := filepath.Join(t.TempDir(), "run")
	pin, err := Initialize(dir, s.input)
	if err != nil || pin != s.state.Pin {
		t.Fatalf("initialize: %s %v", pin, err)
	}
	if _, err := Load(dir, testDigest("other run")); err == nil {
		t.Fatal("unpinned genesis accepted")
	}
	if _, err := Append(dir, pin, s.events[0]); err != nil {
		t.Fatal(err)
	}
	a := s.event("lead", "plan", "templates", Plan{Digest: testDigest("plan"), Route: "replace"})
	b := s.event("lead", "plan", "parser", Plan{Digest: testDigest("other plan"), Route: "upgrade"})
	var wg sync.WaitGroup
	outcomes := make(chan Event, 2)
	for _, event := range []Event{a, b} {
		wg.Go(func() {
			if _, err := Append(dir, pin, event); err == nil {
				outcomes <- event
			}
		})
	}
	wg.Wait()
	close(outcomes)
	winner, ok := <-outcomes
	if !ok || len(outcomes) != 0 {
		t.Fatal("exactly one concurrent append must win")
	}
	if _, err := Append(dir, pin, winner); err != nil {
		t.Fatalf("exact retry: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".pending-fixture"), []byte("interrupted bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	state, err := Load(dir, pin)
	if err != nil || state.Sequence != 2 {
		t.Fatalf("restart: %+v %v", state, err)
	}
	data, _ := json.Marshal(winner)
	if err := os.WriteFile(filepath.Join(dir, "00000004.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir, pin); err == nil {
		t.Fatal("accepted lost event")
	}
}

func TestPinnedEventAuthority(t *testing.T) {
	s := fixture(t)
	e := s.event("lead", "plan", "parser", Plan{Digest: testDigest("truth"), Route: "upgrade"})
	e.Finding = "templates"
	if _, err := Replay(s.input, append(s.events, e)); err == nil {
		t.Fatal("accepted altered signature")
	}
	e = s.event("lead", "intake", "", coverage(s.input.Base, "app"))
	if _, err := Replay(s.input, append(s.events, e)); err == nil {
		t.Fatal("accepted false role")
	}
}
