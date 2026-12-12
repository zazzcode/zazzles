package control

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"

	"github.com/zazzcode/zazzles/agent/internal/input"
)

const artifactLimit = 64 << 20

func private(dir string) error {
	info, err := os.Lstat(dir)
	if !filepath.IsAbs(dir) || err != nil || !info.IsDir() || info.Mode().Perm() != 0700 {
		return errors.New("absolute private evidence directory with mode 0700 required")
	}
	return nil
}

// Retain stores one bounded, sanitized evidence file without replacing existing content.
func Retain(dir string, r io.Reader) (string, error) {
	if err := private(dir); err != nil {
		return "", err
	}
	data, err := io.ReadAll(io.LimitReader(r, artifactLimit+1))
	if err != nil || len(data) == 0 || len(data) > artifactLimit {
		return "", errors.New("missing, empty or oversized evidence")
	}
	id := sum(data)
	f, err := os.CreateTemp(dir, ".capture-")
	if err != nil {
		return "", err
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
		return "", err
	}
	if err := os.Link(f.Name(), filepath.Join(dir, id)); err != nil && !os.IsExist(err) {
		return "", err
	}
	if _, err := artifact(dir, id); err != nil {
		return "", err
	}
	return id, nil
}

func artifact(dir, id string) ([]byte, error) {
	if err := private(dir); err != nil {
		return nil, err
	}
	if !hash(id) {
		return nil, errors.New("invalid artifact digest")
	}
	name := filepath.Join(dir, id)
	info, err := os.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || info.Size() < 1 || info.Size() > artifactLimit {
		return nil, fmt.Errorf("missing or unsafe artifact %s", id)
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		return nil, errors.New("artifact changed while opening")
	}
	data, err := io.ReadAll(io.LimitReader(f, artifactLimit+1))
	if err != nil || sum(data) != id {
		return nil, fmt.Errorf("artifact %s no longer matches its digest", id)
	}
	return data, nil
}
func artifacts(dir string, ids ...string) error {
	for _, id := range ids {
		if _, err := artifact(dir, id); err != nil {
			return err
		}
	}
	return nil
}
func observation(dir, id string, v any) error {
	raw, err := artifact(dir, id)
	if err != nil {
		return err
	}
	if err := input.Unique(json.NewDecoder(bytes.NewReader(raw)), 0); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("trailing observation data")
	}
	return nil
}

func checkTrial(dir string, t Trial) error {
	var captured struct {
		Trial
		Exit *int
		Log  string
	}
	if err := observation(dir, t.Evidence, &captured); err != nil {
		return err
	}
	t.Evidence = ""
	if t != captured.Trial || captured.Exit == nil || (*captured.Exit == 0) != (t.Outcome == "pass") {
		return errors.New("resolver observation differs from selected trial")
	}
	return artifacts(dir, t.Resolver, t.Runtime, captured.Log)
}
func checkRun(dir string, r Run) error {
	var observed Run
	if err := observation(dir, r.Log, &observed); err != nil {
		return err
	}
	r.Log = ""
	if !reflect.DeepEqual(r, observed) {
		return errors.New("test log disagrees with attested run")
	}
	return artifacts(dir, r.Setup, r.Teardown, r.Harness, r.Runner)
}
func (s *State) checkArtifacts(a Action) error {
	dir := s.Genesis.Artifacts
	if err := artifacts(dir, s.Genesis.Environment, s.Genesis.Policy); err != nil {
		return err
	}
	if a.Kind == "failed" || a.Kind == "absent" || a.Kind == "resume" {
		return artifacts(dir, a.Reason)
	}
	if a.Kind == "block" {
		for _, t := range a.Blocker.Attempts {
			if err := checkTrial(dir, t); err != nil {
				return err
			}
		}
	}
	if a.Kind == "tests" {
		return artifacts(dir, a.Checks.Harness, a.Checks.Runner)
	}
	seen := map[string]bool{}
	for _, id := range a.IDs {
		w := s.Items[id]
		if w.Plan != nil && !seen[w.Subject] {
			seen[w.Subject] = true
			if err := artifacts(dir, w.Plan.Checks.Harness, w.Plan.Checks.Runner); err != nil {
				return err
			}
			for _, t := range w.Plan.Trials {
				if err := checkTrial(dir, t); err != nil {
					return err
				}
			}
		}
	}
	if a.Proof != nil {
		for _, b := range a.Proof.Behavior {
			for _, r := range []Run{b.Baseline, b.Candidate} {
				if err := checkRun(dir, r); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
