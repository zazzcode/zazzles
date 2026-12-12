package control

import (
	"bytes"
	"errors"
	"fmt"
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
func (g Genesis) changes(head string) ([]string, error) {
	if !commit(head) || len(head) != len(g.Base) || head == g.Base {
		return nil, errors.New("exact different commit required")
	}
	if _, err := g.git("merge-base", "--is-ancestor", g.Base, head); err != nil {
		return nil, errors.New("candidate does not descend from base")
	}
	out, err := g.git("diff-tree", "-r", "--no-commit-id", "--no-renames", "--name-only", "-z", g.Base, head)
	if err != nil || out == "" {
		return nil, errors.New("no candidate changes")
	}
	files := strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
	slices.Sort(files)
	for _, f := range files {
		if !safe(f) {
			return nil, errors.New("protected path")
		}
	}
	return files, nil
}
func (g Genesis) checkPlan(p *Plan) error {
	for i, t := range p.Trials {
		if t.Outcome != "pass" {
			continue
		}
		parent, err := g.git("rev-list", "--parents", "-1", t.Commit)
		if err != nil || parent != t.Commit+" "+g.Base {
			return errors.New("trial must be one commit on the exact base")
		}
		files, err := g.changes(t.Commit)
		if err != nil || !slices.Equal(files, p.Paths) {
			return fmt.Errorf("trial %d differs from reviewed file set", i)
		}
		if err := g.validateFiles(t.Commit, files, allowedUpgrade(p.Route)); err != nil {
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
	if err := g.checkPlan(w.Plan); err != nil {
		return err
	}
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
		return g.checkPlan(a.Plan)
	case "dispatch", "observe", "verify", "absent":
		w := s.Items[a.IDs[0]]
		if a.Kind == "absent" {
			w = prior
		}
		if a.Kind != "absent" {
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
		if err != nil || !slices.Equal(files, a.Packet.Paths) {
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
	expected := map[string]string{}
	seen := map[string]bool{}
	for _, w := range s.Items {
		if seen[w.Subject] {
			continue
		}
		seen[w.Subject] = true
		for _, f := range w.Plan.Paths {
			blob, err := g.git("ls-tree", w.Verified.Commit, "--", ":(literal)"+f)
			if err != nil {
				return err
			}
			if prev, ok := expected[f]; ok && prev != blob {
				return fmt.Errorf("conflicting trials for %s require a grouped candidate", f)
			}
			expected[f] = blob
		}
	}
	if len(files) != len(expected) {
		return errors.New("integrated file set differs from approved trials")
	}
	for _, f := range files {
		v, ok := expected[f]
		got, err := g.git("ls-tree", head, "--", ":(literal)"+f)
		if !ok || err != nil || v != got {
			return fmt.Errorf("unreviewed integrated change to %s", f)
		}
	}
	return nil
}
