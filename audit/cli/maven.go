package cli

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maven"
	"github.com/zazzcode/zazzles/audit/internal/parse/maveninv"
	"github.com/zazzcode/zazzles/audit/internal/parse/mavenproject"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

// mavenConfigLimit names an osv-scanner.toml beside pom.xml, as yarnConfigLimit does for yarn.lock.
const mavenConfigLimit = "osv-scanner.toml beside pom.xml" + model.LimitSuppressed

// runMaven audits one Maven project: the packages are resolved from its pom.xml files, the
// inventory is saved, and OSV-Scanner reads a document that is written from it. Nothing of the
// project is run. The scanner is checked first, because a resolution reads many documents.
func (b *bundle) runMaven(i int, target string, env Env, stderr io.Writer, timeout time.Duration) {
	p := &b.Manifest.Projects[i]
	fail := func(reason string) {
		p.Project.Status, p.Project.Reason = "failed", model.CleanTextUnbounded(reason)
	}
	if env.Context.Err() != nil {
		fail("canceled")
		return
	}
	dir := filepath.Join(target, p.Project.Dir)
	config, err := run.MavenConfig(dir)
	if err != nil {
		fail(err.Error())
		return
	}
	tool := run.CheckMavenTool(env.Context, env.vars, target, dir, timeout)
	if !tool.Supports() {
		toolDiagnostic(stderr, tool.Diagnostic)
		fail(tool.Reason)
		return
	}
	p.Project.Tool.Version = tool.Version
	if !tool.Tested {
		b.projectLimit(*p, run.OSVScanner+" "+tool.Version+" is untested")
	}
	if b.mavenRegistry == nil {
		b.mavenRegistry = maven.NewHTTPRegistry("zazzles-audit/"+version, env.packageTransport)
	}
	input := b.maven[p.Project.Dir]
	resolved, outcome := mavenproject.Resolve(env.Context, b.mavenRegistry, input.Files, input.Project)
	switch {
	case env.Context.Err() != nil:
		fail("canceled")
		return
	case !outcome.KeepsLibraries():
		fail(outcome.Reason)
		return
	}
	result := run.AuditMaven(env.Context, tool, mavenproject.ScannerInput(resolved), config)
	toolDiagnostic(stderr, result.Stderr)
	var unread error
	if result.Reason == "" {
		resolved.Releases, unread = mavenproject.Releases(env.Context, b.mavenRegistry, maveninv.Affected(result.Stdout))
	}
	data, err := inventory.Encode(resolved)
	if err != nil {
		fail(err.Error())
		return
	}
	p.Inventory = b.addRaw(i, inventoryName, inventoryRole, data)
	if config != nil {
		p.Sources = []pythonSource{{Source: scannerConfig, Raw: *b.addRaw(i, scannerConfigRaw, "source", config)}}
	}
	b.addPass(i, "all", result)
	switch {
	case result.Reason == "canceled" || env.Context.Err() != nil:
		fail("canceled")
	case unread != nil:
		fail(unread.Error())
	}
}

// mavenLibraries reads a Maven project from its saved inventory and OSV-Scanner pass. The records
// are kept when a dependency could not be read or the check of what was examined fails. What the
// inventory lacks is asked last, so no way through the scanner's output leads past it.
func (b bundle) mavenLibraries(p projectRun) ([]model.Library, []string, error) {
	if p.Inventory == nil {
		return nil, nil, errors.New("inventory evidence missing")
	}
	packages, err := inventory.Decode(b.Raw[p.Inventory.Path])
	if err != nil {
		return nil, nil, err
	}
	libraries, err := b.mavenScan(p, packages)
	if gaps := mavenproject.Gaps(packages); gaps != "" {
		reason := model.CleanTextUnbounded(gaps)
		if err != nil {
			reason += " " + err.Error()
		}
		err = errors.New(reason)
	}
	var limits []string
	if len(p.Sources) != 0 {
		limits = append(limits, mavenConfigLimit)
	}
	add := func(kind string, subjects []string) {
		if text := model.InventoryLimit(kind, subjects); text != "" && len(subjects) > 0 {
			limits = append(limits, text)
		}
	}
	for _, l := range packages.Limits {
		add(l.Kind, l.Subjects)
	}
	// Every vulnerable package is in one of the three.
	var targets, notProvided, notNamed []string
	for _, l := range libraries {
		switch id := l.Name + "@" + l.Version; {
		case l.Fix.Target != "":
			targets = append(targets, id)
		case maveninv.NamesFix(l):
			notProvided = append(notProvided, id)
		default:
			notNamed = append(notNamed, id)
		}
	}
	add(model.LimitFixesNotProvided, notProvided)
	add(model.LimitFixesNotNamed, notNamed)
	add(model.LimitTargetsNotAudited, targets)
	slices.Sort(limits)
	return libraries, limits, err
}

// mavenScan joins the one OSV-Scanner pass of a project with its packages.
func (b bundle) mavenScan(p projectRun, packages inventory.Inventory) ([]model.Library, error) {
	if len(p.Passes) != 1 {
		return nil, errors.New("OSV-Scanner evidence missing")
	}
	pass := p.Passes[0]
	raw := b.Raw[pass.Input.Path]
	switch {
	case pass.Reason != "":
		return nil, errors.New(pass.Reason)
	case pass.Exit == 128:
		// OSV-Scanner found no package in the document: clean only when there is none.
		if len(maveninv.Packages(packages, "all")) > 0 {
			return nil, errors.New("OSV-Scanner exited 128: no packages were extracted")
		}
		return []model.Library{}, nil
	case pass.Exit != 0 && pass.Exit != 1 && pass.Exit != externalExit:
		return nil, fmt.Errorf("%s exited with code %d", run.OSVScanner, pass.Exit)
	}
	libraries, err := maveninv.Libraries(raw, packages, b.Manifest.Scope)
	var missing maveninv.NotExamined
	switch vulnerable := len(maveninv.Affected(raw)) > 0; {
	case errors.As(err, &missing):
		if len(p.Sources) != 0 {
			err = errors.New(err.Error() + yarnConfigExcludes)
		}
	case err != nil:
		return nil, err
	case pass.Exit == 1 && !vulnerable || pass.Exit == 0 && vulnerable:
		err = errors.New("tool exit code disagrees with its JSON findings")
	}
	return libraries, err
}
