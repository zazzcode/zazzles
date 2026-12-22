package cli

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/composer"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

func (b *bundle) saveComposerInput(i int, snapshot run.ComposerSnapshot) {
	b.addLock(i, "composer.lock", snapshot.Lock())
	b.Manifest.Projects[i].Composer = b.addRaw(i, "composer.json", "manifest", snapshot.Manifest())
}

func (b *bundle) runComposer(i int, target string, env Env, stderr io.Writer, timeout time.Duration) {
	p := &b.Manifest.Projects[i].Project
	snapshot, err := run.SnapshotComposer(target, p.Dir)
	if err != nil {
		p.Status, p.Reason = "failed", err.Error()
		return
	}
	b.saveComposerInput(i, snapshot)
	tool := run.CheckTool(env.Context, env.vars, run.Composer, target, "", "", timeout)
	p.Tool.Version = tool.Version
	if !tool.Supports() {
		p.Status, p.Reason = "failed", tool.Reason
		toolDiagnostic(stderr, tool.Diagnostic)
		return
	}
	if !tool.Tested {
		p.Status, p.Reason = "failed", "Composer audit behavior is unverified for this version; tested with "+run.TestedComposer+" and "+run.PatchedComposer
		return
	}
	for _, scope := range scopes(b.Manifest.Scope) {
		b.addPass(i, scope, run.AuditComposer(env.Context, tool, snapshot, scope))
	}
}

func (b bundle) composerLibraries(p projectRun) ([]model.Library, []string, error) {
	if p.Lock == nil || p.Composer == nil {
		return nil, nil, errors.New("Composer audit input evidence is missing")
	}
	direct, err := composer.ReadManifest(b.Raw[p.Composer.Path])
	if err != nil {
		return nil, nil, err
	}
	versions, dev, err := composer.ReadLockfile(b.Raw[p.Lock.Path])
	if err != nil {
		return nil, nil, err
	}

	byScope := map[string]composer.Evidence{}
	var limits []string
	incomplete := false
	for _, pass := range p.Passes {
		empty := len(versions) == 0 || pass.Scope == "prod" && len(versions) == len(dev)
		e := b.composerPass(pass, empty, versions, dev, direct)
		for _, limit := range e.Limits {
			limits = append(limits, pass.Scope+" pass: "+limit)
		}
		byScope[pass.Scope] = e
		incomplete = incomplete || e.Partial
	}
	for _, scope := range scopes(b.Manifest.Scope) {
		if _, ok := byScope[scope]; !ok {
			limits = append(limits, scope+" pass: Composer audit evidence is missing")
			incomplete = true
		}
	}

	all, prod := byScope["all"], byScope["prod"]
	libraries, disagree := reconcileComposer(all, prod, b.Manifest.Scope)
	paired := all.Libraries != nil && prod.Libraries != nil && !all.Partial && !prod.Partial
	if disagree || paired && !sameComposerPolicy(all, prod, dev) {
		limits = append(limits, "Composer audit passes disagree with the lockfile or each other")
		incomplete = true
	}
	if incomplete {
		return libraries, dedupeComposerLimits(limits), errors.New("incomplete Composer audit coverage")
	}
	return libraries, dedupeComposerLimits(limits), nil
}

func (b bundle) composerPass(pass passRun, empty bool, versions map[string]string, dev, direct map[string]bool) composer.Evidence {
	stdout := b.Raw[pass.Input.Path]
	var stderr []byte
	if pass.Stderr != nil {
		stderr = b.Raw[pass.Stderr.Path]
	}
	if pass.Reason != "" {
		return composer.Evidence{Partial: true, Limits: []string{pass.Reason}}
	}
	if pass.Exit != 0 && pass.Exit != 1 && pass.Exit != externalExit {
		return composer.Evidence{Partial: true, Limits: []string{"Composer audit exited with code " + strconv.Itoa(pass.Exit) + "; see raw diagnostics"}}
	}
	if empty && pass.Exit == 0 && len(bytes.TrimSpace(stdout)) == 0 &&
		strings.TrimSpace(string(stderr)) == "No packages - skipping audit." {
		return composer.Evidence{Libraries: []model.Library{}}
	}
	e := composer.Read(stdout, versions, dev, direct)
	if len(bytes.TrimSpace(stderr)) > 0 {
		e.Partial = true
		e.Limits = append(e.Limits, "Composer audit emitted diagnostics; see raw stderr")
	}
	for name, version := range versions {
		// Composer omits unversioned branches from advisory queries.
		if (pass.Scope != "prod" || !dev[name]) &&
			(strings.HasPrefix(strings.ToLower(version), "dev-") || version == "9999999-dev") {
			e.Partial = true
			e.Limits = append(e.Limits, "Composer omits unversioned branches from advisory checks")
			break
		}
	}
	if pass.Scope == "prod" && slices.ContainsFunc(e.PolicyPackages, func(name string) bool { return dev[name] }) {
		e.Partial = true
		e.Limits = append(e.Limits, "Composer production pass returned policy findings for development packages")
	}
	if pass.Exit == 1 && len(e.Libraries) == 0 && len(e.PolicyPackages) == 0 ||
		pass.Exit == 0 && (len(e.Libraries) > 0 || len(e.PolicyPackages) > 0) {
		e.Partial = true
		e.Limits = append(e.Limits, "Composer audit exit did not match the findings")
	}
	return e
}

func dedupeComposerLimits(limits []string) []string {
	slices.Sort(limits)
	return slices.Compact(limits)
}

func reconcileComposer(all, prod composer.Evidence, scope string) ([]model.Library, bool) {
	selected := map[string]model.Library{}
	expectedProd := map[string]model.Library{}
	for _, l := range all.Libraries {
		selected[l.Name] = l
		if l.Scope == "prod" {
			expectedProd[l.Name] = l
		}
	}
	disagree := false
	for _, l := range prod.Libraries {
		prior, exists := expectedProd[l.Name]
		if l.Scope == "dev" || scope != "prod" && all.Libraries != nil && !all.Partial && (!exists || !sameComposerRecord(prior, l)) {
			disagree = true
		}
		delete(expectedProd, l.Name)
		if first, ok := selected[l.Name]; ok {
			l = mergeComposer(first, l)
		}
		selected[l.Name] = l
	}
	if prod.Libraries != nil && !prod.Partial && len(expectedProd) > 0 {
		disagree = true
	}
	rows := make([]model.Library, 0, len(selected))
	for _, l := range selected {
		if scope == "all" || scope == l.Scope {
			rows = append(rows, l)
		}
	}
	model.SortLibraries(rows)
	return rows, disagree
}

func sameComposerPolicy(all, prod composer.Evidence, dev map[string]bool) bool {
	var production []string
	for _, name := range all.PolicyPackages {
		if !dev[name] {
			production = append(production, name)
		}
	}
	return slices.Equal(production, prod.PolicyPackages)
}

func sameComposerRecord(a, b model.Library) bool {
	if a.Abandoned == nil && b.Abandoned != nil || a.Abandoned != nil && (b.Abandoned == nil || *a.Abandoned != *b.Abandoned) {
		return false
	}
	return slices.EqualFunc(a.Advisories, b.Advisories, func(x, y model.Advisory) bool {
		return slices.Equal(x.IDs, y.IDs)
	})
}

func mergeComposer(all, prod model.Library) model.Library {
	for _, a := range prod.Advisories {
		if !slices.Contains(all.Fix.Unresolved, a.IDs[0]) {
			all.Advisories = append(all.Advisories, a)
			all.Fix.Unresolved = append(all.Fix.Unresolved, a.IDs[0])
		}
	}
	slices.Sort(all.Fix.Unresolved)
	if all.Abandoned == nil || all.Abandoned.Replacement == "" {
		if prod.Abandoned != nil {
			all.Abandoned = prod.Abandoned
		}
	}
	return all
}
