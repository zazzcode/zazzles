package intake

import (
	"fmt"
	"maps"
	"path"
	"slices"
)

const (
	composerManifest = "composer.json"
	composerLock     = "composer.lock"
	symfonyLock      = "symfony.lock"
)

func (d *CoverageDiagnostic) reconcileComposer(snapshot *committedSnapshot, saved *capture) error {
	inputs := map[string]*diagnosticInput{}
	projects := map[string]bool{}
	for _, file := range slices.Sorted(maps.Keys(snapshot.objects)) {
		dir, name := path.Dir(file), path.Base(file)
		if inventoryExcluded(dir) {
			continue
		}
		id := "php:" + dir
		switch name {
		case composerManifest, composerLock:
			projects[id] = true
		case symfonyLock:
			if err := addDiagnosticInput(snapshot, inputs, id, file, "recipe_lock"); err != nil {
				return err
			}
			holdDiagnosticInput(inputs[file], "Symfony recipe lock is outside Composer Audit evidence; Flex policy and affected configuration are unverified")
		}
	}
	for id, report := range saved.reports {
		if _, known := projects[id]; report.Ecosystem == "php" && !known {
			projects[id] = false
		}
	}
	if len(projects) != 0 || len(inputs) != 0 {
		d.Reasons = append(d.Reasons, "Composer deployment root, PHP runtime and extensions, artifact provenance and lock content-hash freshness are unverified")
	}
	for _, id := range slices.Sorted(maps.Keys(projects)) {
		p, err := d.composerProjectDiagnostic(snapshot, inputs, id, projects[id], saved)
		if err != nil {
			return err
		}
		d.Projects = append(d.Projects, p)
	}
	d.Inputs = append(d.Inputs, orderedDiagnosticInputs(inputs)...)
	return nil
}

func (d *CoverageDiagnostic) composerProjectDiagnostic(snapshot *committedSnapshot, inputs map[string]*diagnosticInput, id string, expected bool, saved *capture) (diagnosticProject, error) {
	run, report := saved.projects[id], saved.reports[id]
	dir := id[len("php:"):]
	manifestName, lockName := path.Join(dir, composerManifest), path.Join(dir, composerLock)
	if err := addDiagnosticInput(snapshot, inputs, id, manifestName, "manifest"); err != nil {
		return diagnosticProject{}, err
	}
	if err := addDiagnosticInput(snapshot, inputs, id, lockName, "lock"); err != nil {
		return diagnosticProject{}, err
	}
	project := diagnosticProject{ID: id, Outcome: "missing", Reason: "project missing from manifest or findings", Observations: []diagnosticLibrary{}}
	manifest, lock := inputs[manifestName], inputs[lockName]
	bound := false
	if run != nil && report != nil {
		var err error
		project, err = diagnosticsForProject(report)
		if err != nil {
			return diagnosticProject{}, err
		}
		manifestBound := bindComposerSource(manifest, run.Composer, "manifest")
		lockBound := bindComposerSource(lock, run.Lock, "lockfile")
		if lockBound && (!matchesLock(run.Project.Lockfile, lockName, lock.SHA256) || !matchesLock(report.Lockfile, lockName, lock.SHA256)) {
			holdDiagnosticInput(lock, "Audit project lock identity differs from the committed path or SHA-256")
			lockBound = false
		}
		bound = manifestBound && lockBound
	}
	project.Expected = expected
	scopes := []string{"prod"}
	if d.Scope == "all" {
		scopes = []string{"all", "prod"}
	}
	project.Passes = make([]diagnosticPass, 0, len(scopes))
	for _, scope := range scopes {
		project.Passes = append(project.Passes, saved.passDiagnostic(id, lockName, scope, composerPass, bound))
	}
	if slices.ContainsFunc(project.Passes, func(pass diagnosticPass) bool { return pass.Status != "audited" }) {
		if len(manifest.Reasons) == 0 {
			holdDiagnosticInput(manifest, "expected Composer pass coverage remains held")
		}
		if len(lock.Reasons) == 0 {
			holdDiagnosticInput(lock, "expected Composer pass coverage remains held")
		}
	} else {
		manifest.Status, lock.Status = "bound", "bound"
	}
	return project, nil
}

func bindComposerSource(in *diagnosticInput, raw *evidence, role string) bool {
	if in.SHA256 == "" {
		return false
	}
	if raw == nil || raw.Scope != role || path.Base(raw.Path) != path.Base(in.Path) {
		holdDiagnosticInput(in, "matching raw Composer input is missing from this capture")
		return false
	}
	if raw.SHA256 != in.SHA256 {
		holdDiagnosticInput(in, "raw Audit source SHA-256 differs from the committed blob")
		return false
	}
	return true
}

// passWords are the words in which a pass of one tool is described.
type passWords struct{ tool, unbound string }

var composerPass = passWords{"Composer", "Composer manifest and lock could not both be bound to the committed revision"}

// passDiagnostic describes the one pass that a project has for a scope.
func (s *capture) passDiagnostic(id, source, scope string, words passWords, bound bool) diagnosticPass {
	run, report := s.projects[id], s.reports[id]
	out := diagnosticPass{Source: source, Scope: scope, Status: "missing", Reason: "expected " + words.tool + " pass is missing"}
	if run == nil || report == nil {
		return out
	}
	index := slices.IndexFunc(run.Passes, func(pass detector) bool { return pass.Scope == scope })
	if index < 0 {
		return out
	}
	pass := run.Passes[index]
	out.Exit, out.ResponseSHA256, out.SourcesBound = pass.Exit, pass.Input.SHA256, bound
	switch {
	case s.manifest.Mode != "run":
		out.Status, out.Reason = "held", "capture does not record native "+words.tool+" execution"
	case pass.Reason != "":
		out.Status, out.Reason = "failed", pass.Reason
	case pass.Exit == nil:
		out.Status, out.Reason = "failed", words.tool+" exit status is missing"
	case !s.finished(id, pass.Exit):
		out.Status, out.Reason = "failed", fmt.Sprintf("%s audit exited with code %d", words.tool, *pass.Exit)
	case pass.Input.Scope != scope || !slices.Contains(run.Project.Inputs, pass.Input) || !slices.Contains(report.Inputs, pass.Input):
		out.Status, out.Reason = "held", words.tool+" response evidence did not match the replayed project"
	case !bound:
		out.Status, out.Reason = "held", words.unbound
	case run.Outcome != "audited" || report.Status != "audited":
		out.Status, out.Reason = "observed", "Audit did not establish complete "+words.tool+" coverage for the project"
	default:
		out.Status, out.Reason = "audited", ""
	}
	return out
}
