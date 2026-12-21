package intake

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

func (s *capture) coverage(scope string, want Project, global []string) Coverage {
	coverage := Coverage{
		ProjectID: want.ID, Scope: scope, Reasons: append([]string{}, global...),
		ManifestSHA256: s.bundle.ManifestSHA256, FindingsSHA256: s.bundle.FindingsSHA256,
		CaptureMode: s.manifest.Mode,
		Limits:      slices.Compact(slices.Sorted(slices.Values(append(slices.Clone(s.manifest.Limits), s.findings.Limits...)))),
	}
	p, f := s.projects[want.ID], s.reports[want.ID]
	if p == nil || f == nil {
		coverage.Reasons = append(coverage.Reasons, "project missing from manifest or findings")
		return coverage
	}
	coverage.Members = slices.Clone(f.Workspaces)
	coverage.DetectorVersion = f.Tool.Version
	if p.Outcome != "audited" || f.Status != "audited" {
		coverage.Reasons = append(coverage.Reasons, fmt.Sprintf("Audit project outcome %q and findings status %q: %s", p.Outcome, f.Status, strings.TrimSpace(p.Reason+" "+f.Reason)))
	}
	if !sameSet(p.Project.Workspaces, want.Members) || !sameSet(f.Workspaces, want.Members) {
		coverage.Reasons = append(coverage.Reasons, fmt.Sprintf("workspace members differ from inventory %v; manifest %v, findings %v", want.Members, p.Project.Workspaces, f.Workspaces))
	}
	manager, known := nodeManagers[want.Ecosystem]
	if !known {
		coverage.Reasons = append(coverage.Reasons, fmt.Sprintf("ecosystem %q has no qualified installed-copy intake", want.Ecosystem))
		return coverage
	}
	lockName := manager.lock
	// The native detector, target lock and saved lock must all describe this project.
	if p.Project.Tool != f.Tool || f.Tool.Name != manager.tool || f.Tool.Version == "" {
		coverage.Reasons = append(coverage.Reasons, "native detector identity/version is missing or inconsistent")
	}
	if p.Lock != nil {
		coverage.LockSHA256 = p.Lock.SHA256
	}
	lockPath := path.Join(want.Dir, lockName)
	if p.Lock == nil || p.Lock.Scope != "lockfile" || p.Lock.SHA256 != want.ExpectedLockSHA256 ||
		!matchesLock(p.Project.Lockfile, lockPath, want.ExpectedLockSHA256) ||
		!matchesLock(f.Lockfile, lockPath, want.ExpectedLockSHA256) {
		coverage.Reasons = append(coverage.Reasons, "saved lock evidence differs from the expected lock path or digest")
	}
	nativeScope := scope
	if nativeScope == "production" {
		nativeScope = "prod"
	}
	if manager.onePass != "" {
		// A detector with no production mode saves one pass that serves every scope.
		nativeScope = manager.onePass
	}
	var passes []detector
	for _, pass := range p.Passes {
		if pass.Scope == nativeScope {
			passes = append(passes, pass)
		}
	}
	if len(passes) != 1 {
		coverage.Reasons = append(coverage.Reasons, fmt.Sprintf("expected one native %s pass, observed %d", nativeScope, len(passes)))
		return coverage
	}
	pass := passes[0]
	coverage.DetectorSHA256 = pass.Input.SHA256
	if pass.Exit == nil {
		coverage.Reasons = append(coverage.Reasons, fmt.Sprintf("native %s pass has no recorded exit status", nativeScope))
		return coverage
	}
	exited := *pass.Exit == 0 || *pass.Exit == 1
	if *pass.Exit == 128 && manager.onePass != "" {
		// OSV-Scanner extracted no package: a pass only when the lockfile has no registry copy
		// and Audit recorded the project audited with no library, as Audit reads that exit.
		exited = s.noRegistryCopy[want.ID] && f.Status == "audited" && len(f.Libraries) == 0
	}
	if !exited || pass.Reason != "" || pass.Input.Scope != nativeScope ||
		!slices.Contains(p.Project.Inputs, pass.Input) || !slices.Contains(f.Inputs, pass.Input) {
		coverage.Reasons = append(coverage.Reasons, fmt.Sprintf("native %s pass failed or lacked matching input; exit %d %s", nativeScope, *pass.Exit, pass.Reason))
	}
	return coverage
}

func matchesLock(lock *evidence, name, sum string) bool {
	return lock != nil && lock.Path == name && lock.SHA256 == sum
}

func sameSet(a, b []string) bool {
	return slices.Equal(slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b)))
}
