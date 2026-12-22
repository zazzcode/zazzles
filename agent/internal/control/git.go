package control

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Only local plumbing is permitted. Disable hooks, replacement objects and user config.
func (g Genesis) git(args ...string) (string, error) {
	cmd := exec.Command("/usr/bin/git", append([]string{"--no-replace-objects", "-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false"}, args...)...)
	cmd.Dir = g.Repository
	cmd.Env = []string{"PATH=/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0", "GIT_NO_LAZY_FETCH=1"}
	b, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("local git %s: %w", args[0], err)
	}
	return string(bytes.TrimSuffix(b, []byte("\n"))), nil
}
func (g Genesis) checkBase() error {
	root, err := g.git("rev-parse", "--show-toplevel")
	real, e := filepath.EvalSymlinks(g.Repository)
	if err != nil || e != nil || root != g.Repository || real != root {
		return errors.New("physical repository root required")
	}
	tree, err := g.git("rev-parse", g.Base+"^{tree}")
	if err != nil || tree != g.Tree {
		return errors.New("wrong pinned base tree")
	}
	return nil
}
func (g Genesis) changes(head string) (map[string]change, error) {
	if !commit(head) || len(head) != len(g.Base) || head == g.Base {
		return nil, errors.New("exact different commit required")
	}
	if _, err := g.git("merge-base", "--is-ancestor", g.Base, head); err != nil {
		return nil, errors.New("candidate does not descend from base")
	}
	out, err := g.git("diff-tree", "-r", "--no-commit-id", "--no-renames", "--raw", "--no-abbrev", "-z", g.Base, head)
	if err != nil || out == "" {
		return nil, errors.New("no candidate changes")
	}
	return parseChanges(out)
}
func (g Genesis) checkPlan(p *Plan) error {
	seen := map[string]bool{}
	for i, t := range p.Trials {
		if t.Outcome != "pass" || seen[t.Commit] {
			continue
		}
		seen[t.Commit] = true
		parent, err := g.git("rev-list", "--parents", "-1", t.Commit)
		if err != nil || parent != t.Commit+" "+g.Base {
			return errors.New("trial must be one commit on the exact base")
		}
		files, err := g.changes(t.Commit)
		if err != nil {
			return fmt.Errorf("trial %d differs from reviewed file set", i)
		}
		if err := g.validateFiles(files, p.Paths, allowedUpgrade(p.Route)); err != nil {
			return err
		}
	}
	return nil
}
func (g Genesis) ref(w *Item) string { return "refs/zazzles/" + g.ID + "/" + w.Claim }
func (g Genesis) observed(w *Item) (string, error) {
	return g.git("for-each-ref", "--format=%(objectname) %(symref)", g.ref(w))
}
func (g Genesis) promote(w *Item) error {
	if err := g.checkBase(); err != nil {
		return err
	}
	// precheck validated immutable commit IDs. update-ref rechecks absence atomically.
	_, err := g.git("update-ref", "--no-deref", g.ref(w), w.Plan.Trials[w.Plan.Selected].Commit, strings.Repeat("0", len(g.Base)))
	return err
}
func (s *State) precheck(a Action, prior *Item) error {
	g := s.Genesis
	if err := g.checkBase(); err != nil {
		return err
	}
	if a.Kind == "verify" || a.Kind == "finish" {
		tree, err := g.git("rev-parse", a.Proof.Commit+"^{tree}")
		if err != nil || tree != a.Proof.Tree {
			return errors.New("proof tree does not match candidate")
		}
	}
	switch a.Kind {
	case "propose":
		if err := s.checkYarnLocks(a.IDs, a.Plan); err != nil {
			return err
		}
		return g.checkPlan(a.Plan)
	case "dispatch", "observe", "verify", "absent":
		w := s.Items[a.IDs[0]]
		if a.Kind == "absent" {
			w = prior
		}
		if a.Kind != "absent" {
			if err := s.checkYarnLocks(w.Group, w.Plan); err != nil {
				return err
			}
			if err := g.checkPlan(w.Plan); err != nil {
				return err
			}
		}
		observed, err := g.observed(w)
		if err != nil {
			return err
		}
		want := ""
		if a.Kind == "observe" || a.Kind == "verify" {
			want = w.Plan.Trials[w.Plan.Selected].Commit + " "
		}
		if observed != want {
			return errors.New("private candidate ref differs from expected state")
		}
	case "packet":
		files, err := g.changes(a.Packet.Head)
		if err != nil || !slices.Equal(slices.Sorted(maps.Keys(files)), a.Packet.Paths) {
			return errors.New("packet differs from final diff")
		}
	case "finish":
		return s.checkIntegration(a.Proof.Commit)
	}
	return nil
}

func (s *State) checkIntegration(head string) error {
	g := s.Genesis
	files, err := g.changes(head)
	if err != nil {
		return err
	}
	reviewed := map[string]map[string]change{head: files}
	expected := map[string]change{}
	seen := map[string]bool{}
	for _, w := range s.Items {
		if seen[w.Subject] {
			continue
		}
		seen[w.Subject] = true
		commit := w.Verified.Commit
		if reviewed[commit] == nil {
			reviewed[commit], err = g.changes(commit)
			if err != nil {
				return err
			}
		}
		for _, f := range w.Plan.Paths {
			approved, ok := reviewed[commit][f]
			if !ok || files[f] != approved {
				return fmt.Errorf("unreviewed integrated change to %s", f)
			}
			expected[f] = approved
		}
	}
	if len(files) != len(expected) {
		return errors.New("integrated file set differs from approved trials")
	}
	return nil
}
