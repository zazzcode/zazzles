package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
)

const (
	runsDir       = ".zazzles/runs"
	ephemeralDir  = ".zazzles/ephemeral"
	ignore        = ".zazzles/.gitignore"
	legacyIgnores = "/bin/\n/install-state/\n/runs/\n"
	ignores       = legacyIgnores + "/ephemeral/\n"
)

var (
	workDirs      = []string{runsDir, ephemeralDir}
	currentIgnore = fingerprint{Digest: digest([]byte(ignores)), Mode: 0o644}
	legacyIgnore  = fingerprint{Digest: digest([]byte(legacyIgnores)), Mode: 0o644}
)

type targetLayoutPlan struct {
	dirs          []string
	starters      starterPlan
	agentFiles    agentFilesPlan
	replaceIgnore bool
	ignoreBefore  *fingerprint
}

func (t target) planLayout(action string) (targetLayoutPlan, error) {
	var plan targetLayoutPlan
	if action == "install" || action == "remove" {
		plan.agentFiles = t.planAgentFiles(action == "remove")
	}
	if action != "install" && action != "rollback" {
		return plan, nil
	}
	found, err := t.fingerprint(ignore)
	if err != nil {
		return plan, err
	}
	switch {
	case found == nil || equalFile(found, &legacyIgnore):
		plan.replaceIgnore, plan.ignoreBefore = true, found
	case !equalFile(found, &currentIgnore):
		if found.Digest == currentIgnore.Digest || found.Digest == legacyIgnore.Digest {
			mode := fmt.Sprintf("%04o", found.Mode.Perm())
			if found.Mode != found.Mode.Perm() {
				mode += " (" + found.Mode.String() + ")"
			}
			return plan, fmt.Errorf("%s has mode %s, expected %04o for managed ignore rules", ignore, mode, currentIgnore.Mode)
		}
		return plan, fmt.Errorf("%s conflicts with managed ignore rules", ignore)
	}
	if action == "install" {
		for _, path := range workDirs {
			err := t.checkDirectories(path)
			switch {
			case errors.Is(err, fs.ErrNotExist):
				plan.dirs = append(plan.dirs, path)
			case err != nil:
				return plan, err
			}
		}
		plan.starters, err = t.planStarters()
	}
	return plan, err
}

func (p targetLayoutPlan) changed() bool {
	return p.replaceIgnore || len(p.dirs) != 0 || len(p.starters.files) != 0 || len(p.starters.updates) != 0 || len(p.agentFiles.changes) != 0
}

func (p targetLayoutPlan) say(out io.Writer, prefix string) {
	if p.replaceIgnore {
		action := "add"
		if p.ignoreBefore != nil {
			action = "update"
		}
		fmt.Fprintf(out, "%s%s %s\n", prefix, action, ignore)
	}
	for _, dir := range p.dirs {
		fmt.Fprintf(out, "%screate %s/\n", prefix, dir)
	}
	p.starters.say(out, prefix)
}

func (p targetLayoutPlan) apply(t target) error {
	if p.replaceIgnore {
		if err := t.replace(ignore, p.ignoreBefore, []byte(ignores), currentIgnore.Mode); err != nil {
			return err
		}
	}
	for _, dir := range p.dirs {
		if err := t.makeDirectories(dir); err != nil {
			return err
		}
	}
	return p.starters.seed(t)
}

func (t target) verifyLayout() error {
	if err := t.require(ignore, &currentIgnore); err != nil {
		return err
	}
	for _, dir := range workDirs {
		if err := t.checkDirectories(dir); err != nil {
			return err
		}
	}
	return nil
}
