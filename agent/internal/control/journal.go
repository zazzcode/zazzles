package control

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"strings"
	"syscall"
	"time"
)

type event struct {
	Domain, Previous, UTC, Role string
	Sequence                    int
	Action                      Action
}
type signed struct {
	Event     event
	Signature []byte
}

// Journal exposes the exact replay head callers must retain outside the run.
type Journal struct {
	last     time.Time
	Head     string
	Sequence int
	State    *State
}

func role(kind string) string {
	switch kind {
	case "reopen", "review-design", "review", "reject", "review-packet":
		return "reviewer"
	case "approve", "grant-packet":
		return "owner"
	case "observe", "absent", "verify", "finish", "failed":
		return "verifier"
	default:
		return "lead"
	}
}
func (g Genesis) validate() error {
	if g.Version != 1 || !hash(g.ID) || !commit(g.Base) || !commit(g.Tree) || !hash(g.Policy) || !hash(g.Environment) || !hash(g.Framework) || len(g.Paths) == 0 ||
		!filepath.IsAbs(g.Repository) || len(g.Baseline) == 0 || g.ReviewLimit < 1 || (g.Approval != "all" && g.Approval != "consequential") {
		return errors.New("invalid run policy, pins or objective")
	}
	seen := map[string]bool{}
	for _, r := range []string{"lead", "reviewer", "owner", "verifier"} {
		key := g.Keys[r]
		if !hash(key) || seen[key] {
			return errors.New("four distinct Ed25519 public keys required")
		}
		seen[key] = true
	}
	if len(g.Keys) != 4 {
		return errors.New("unexpected role")
	}
	for id, files := range g.Paths {
		if !filled(id) || !set(files) {
			return errors.New("each finding needs a sorted path grant")
		}
		for _, file := range files {
			if !safe(file) {
				return errors.New("unsafe path grant")
			}
		}
	}
	visited := map[string]bool{}
	var visit func(string) bool
	visit = func(id string) bool {
		if done, ok := visited[id]; ok {
			return done
		}
		if g.Paths[id] == nil {
			return false
		}
		visited[id] = false
		for _, dep := range g.Requires[id] {
			if !visit(dep) {
				return false
			}
		}
		visited[id] = true
		return true
	}
	for id := range g.Requires {
		if !visit(id) {
			return errors.New("dependency cycle or unknown finding")
		}
	}
	return nil
}
func wire(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
func persist(dir string, n int, data []byte) error {
	f, err := os.CreateTemp(dir, ".pending-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if err = os.Link(f.Name(), filepath.Join(dir, fmt.Sprintf("%08d.json", n))); err != nil {
		return err
	}
	root, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	return root.Sync()
}

// Create installs an operator trust root in a new private directory.
func Create(dir string, g Genesis) (*Journal, error) {
	nonce := make([]byte, 32)
	rand.Read(nonce)
	g.ID = hex.EncodeToString(nonce)
	g.Version = 1
	if err := g.validate(); err != nil {
		return nil, err
	}
	if err := artifacts(g.Artifacts, g.Policy, g.Environment); err != nil {
		return nil, err
	}
	if err := g.checkBase(); err != nil {
		return nil, err
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		return nil, err
	}
	if err := persist(dir, 0, wire(g)); err != nil {
		return nil, err
	}
	return Read(dir, digest(g))
}

// Read checks every record. Empty expected is for read-only recovery inspection.
func Read(dir, expected string) (*Journal, error) {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("private run directory required")
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var j Journal
	n := 0
	for _, f := range files {
		if strings.HasPrefix(f.Name(), ".pending-") {
			continue
		}
		if f.Name() != fmt.Sprintf("%08d.json", n) || !f.Type().IsRegular() {
			return nil, errors.New("unexpected journal entry or missing sequence")
		}
		raw, err := os.ReadFile(filepath.Join(dir, f.Name()))
		if err != nil {
			return nil, err
		}
		if n == 0 {
			g, err := decodeGenesis(raw)
			if err != nil {
				return nil, err
			}
			j.State = start(g)
		} else if err := j.replay(raw); err != nil {
			return nil, fmt.Errorf("event %d: %w", n, err)
		}
		j.Sequence, j.Head = n, sum(raw)
		n++
	}
	if n == 0 || expected != "" && expected != j.Head {
		return nil, errors.New("missing or stale journal head")
	}
	return &j, nil
}
func (j *Journal) replay(raw []byte) error {
	var record signed
	if json.Unmarshal(raw, &record) != nil || !bytes.Equal(raw, wire(record)) {
		return errors.New("noncanonical event")
	}
	e := record.Event
	key, _ := hex.DecodeString(j.State.Genesis.Keys[role(e.Action.Kind)])
	if e.Domain != "zazzles.local/1" || e.Previous != j.Head || e.Sequence != j.Sequence+1 || e.Role != role(e.Action.Kind) || !ed25519.Verify(key, wire(e), record.Signature) {
		return errors.New("invalid chain or signature")
	}
	at, err := time.Parse(time.RFC3339Nano, e.UTC)
	if err != nil || at.Before(j.last) {
		return errors.New("invalid or decreasing event time")
	}
	if e.Action.Kind == "verify" || e.Action.Kind == "finish" {
		if err := validateSource(j.State.Genesis, e.Action, j.Head); err != nil {
			return err
		}
	}
	if e.Action.Kind == "finish" {
		captured := e.Action.Proof.CapturedAt
		if !captured.After(j.last) || captured.After(at) {
			return errors.New("fresh integrated capture required after latest journal event")
		}
	}
	if err := j.State.apply(e.Action); err != nil {
		return err
	}
	j.last = at
	return nil
}

func decodeGenesis(raw []byte) (Genesis, error) {
	var g Genesis
	if json.Unmarshal(raw, &g) != nil || !bytes.Equal(raw, wire(g)) || g.validate() != nil {
		return Genesis{}, errors.New("invalid genesis")
	}
	return g, nil
}

// Prepare against read-only operator configuration. Only the later signed
// replay under lock can authorize the action or permit a local write.
func prepareAction(dir, build string, prepare func(Genesis) (Action, error)) (Action, string, error) {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return Action{}, "", errors.New("private run directory required")
	}
	path := filepath.Join(dir, "00000000.json")
	info, err = os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return Action{}, "", errors.New("invalid genesis file")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Action{}, "", err
	}
	g, err := decodeGenesis(raw)
	if err != nil {
		return Action{}, "", err
	}
	if g.Framework != build {
		return Action{}, "", errors.New("framework changed, start a fresh run")
	}
	a, err := prepare(g)
	return a, sum(raw), err
}

// Record is the sole dispatch boundary. A persisted claim is never executed on replay.
func Record(dir, expected, build string, key ed25519.PrivateKey, prepare func(Genesis) (Action, error)) (*Journal, error) {
	if !hash(expected) || len(key) != ed25519.PrivateKeySize {
		return nil, errors.New("head and signing key required")
	}
	a, pin, err := prepareAction(dir, build, prepare)
	if err != nil {
		return nil, err
	}
	root, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if err = syscall.Flock(int(root.Fd()), syscall.LOCK_EX); err != nil {
		return nil, err
	}
	defer syscall.Flock(int(root.Fd()), syscall.LOCK_UN)
	j, err := Read(dir, expected)
	if err != nil {
		return nil, err
	}
	g := j.State.Genesis
	if digest(g) != pin {
		return nil, errors.New("run changed during preparation")
	}
	e := event{"zazzles.local/1", expected, time.Now().UTC().Format(time.RFC3339Nano), role(a.Kind), j.Sequence + 1, a}
	if hex.EncodeToString(key.Public().(ed25519.PublicKey)) != g.Keys[e.Role] {
		return nil, fmt.Errorf("%s signature required", e.Role)
	}
	raw := wire(signed{e, ed25519.Sign(key, wire(e))})
	var prior *Item
	if len(a.IDs) > 0 {
		prior = j.State.Items[a.IDs[0]]
	}
	if err = j.replay(raw); err != nil {
		return nil, err
	}
	if err = j.State.checkArtifacts(a); err != nil {
		return nil, err
	}
	if err = j.State.precheck(a, prior); err != nil {
		return nil, err
	}
	if err = persist(dir, e.Sequence, raw); err != nil {
		return nil, err
	}
	j.Sequence, j.Head = e.Sequence, sum(raw)
	if a.Kind == "dispatch" {
		w := j.State.Items[a.IDs[0]]
		if err = g.promote(w); err != nil {
			return j, fmt.Errorf("claim recorded at %s, reconcile before retry: %w", j.Head, err)
		}
	}
	return j, nil
}
