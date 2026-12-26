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
	"github.com/zazzcode/zazzles/audit/internal/parse/osvscanner"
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
	if config != nil {
		b.projectLimit(*p, mavenConfigLimit)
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
	data, err := inventory.Encode(resolved)
	if err != nil {
		fail(err.Error())
		return
	}
	p.Inventory = b.addRaw(i, inventoryName, inventoryRole, data)
	result := run.AuditMaven(env.Context, tool, mavenproject.ScannerInput(resolved), config)
	toolDiagnostic(stderr, result.Stderr)
	b.addPass(i, "all", result)
	if result.Reason == "canceled" {
		fail("canceled")
	}
}

// mavenLibraries reads a Maven project from its saved inventory and OSV-Scanner pass. The records
// are kept when a dependency could not be read or the check of what was examined fails.
func (b bundle) mavenLibraries(p projectRun) ([]model.Library, []string, error) {
	if p.Inventory == nil {
		return nil, nil, errors.New("inventory evidence missing")
	}
	packages, err := inventory.Decode(b.Raw[p.Inventory.Path])
	if err != nil {
		return nil, nil, err
	}
	var limits []string
	for _, l := range packages.Limits {
		if text := model.InventoryLimit(l.Kind, l.Subjects); text != "" {
			limits = append(limits, text)
		}
	}
	slices.Sort(limits)
	if len(p.Passes) != 1 {
		return nil, limits, errors.New("OSV-Scanner evidence missing")
	}
	pass := p.Passes[0]
	raw := b.Raw[pass.Input.Path]
	switch {
	case pass.Reason != "":
		return nil, limits, errors.New(pass.Reason)
	case pass.Exit == 128:
		// OSV-Scanner found no package in the document: clean only when there is none.
		if len(maveninv.Packages(packages, "all")) > 0 {
			return nil, limits, errors.New("OSV-Scanner exited 128: no packages were extracted")
		}
		return []model.Library{}, limits, nil
	case pass.Exit != 0 && pass.Exit != 1 && pass.Exit != externalExit:
		return nil, limits, fmt.Errorf("%s exited with code %d", run.OSVScanner, pass.Exit)
	}
	libraries, err := maveninv.Libraries(raw, packages, b.Manifest.Scope)
	var missing maveninv.NotExamined
	switch {
	case errors.As(err, &missing):
		if b.hasProjectLimit(p, mavenConfigLimit) {
			err = errors.New(err.Error() + yarnConfigExcludes)
		}
	case err != nil:
		return nil, limits, err
	default:
		rows, _ := osvscanner.ReadMaven(raw)
		vulnerable := slices.ContainsFunc(rows, func(r osvscanner.MavenPackage) bool { return len(r.Advisories) > 0 })
		if pass.Exit == 1 && !vulnerable || pass.Exit == 0 && vulnerable {
			err = errors.New("tool exit code disagrees with its JSON findings")
		}
	}
	if gaps := mavenproject.Gaps(packages); gaps != "" {
		reason := model.CleanTextUnbounded(gaps)
		if err != nil {
			reason += " " + err.Error()
		}
		err = errors.New(reason)
	}
	return libraries, limits, err
}
