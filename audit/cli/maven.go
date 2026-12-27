package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maven"
	"github.com/zazzcode/zazzles/audit/internal/parse/maveninv"
	"github.com/zazzcode/zazzles/audit/internal/parse/mavenproject"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

// inventoryConfigLimit names an osv-scanner.toml in the directory of a project with an inventory, as
// yarnConfigLimit does for yarn.lock.
func inventoryConfigLimit(manifest string) string {
	return "osv-scanner.toml beside " + manifest + model.LimitSuppressed
}

// buildFile names the file that declares the dependencies of the project in a directory.
func buildFile(dir, ecosystem string) string {
	row := model.EcosystemOf(ecosystem)
	if _, err := os.Lstat(filepath.Join(dir, row.Manifest)); err != nil && row.OtherManifest != "" {
		return row.OtherManifest
	}
	return row.Manifest
}

// runInventory audits one project whose evidence is an inventory: the packages are read from the one
// that its build wrote, when the owner supplied it, and else resolved from its files. The inventory is
// saved, and OSV-Scanner reads a document that is written from it. Nothing of the project is run. The
// scanner is checked first, because a resolution reads many documents.
func (b *bundle) runInventory(i int, target string, env Env, stderr io.Writer, timeout time.Duration) {
	p := &b.Manifest.Projects[i]
	fail := func(reason string) {
		p.Project.Status, p.Project.Reason = "failed", model.CleanTextUnbounded(reason)
	}
	if env.Context.Err() != nil {
		fail("canceled")
		return
	}
	dir := filepath.Join(target, p.Project.Dir)
	config, err := run.InventoryConfig(dir)
	if err != nil {
		fail(err.Error())
		return
	}
	tool := run.CheckInventoryTool(env.Context, env.vars, p.Project.Ecosystem, target, dir, timeout)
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
	packages, reason := b.projectPackages(env, p.Project.Dir)
	switch {
	case env.Context.Err() != nil:
		fail("canceled")
		return
	case reason != "":
		fail(reason)
		return
	}
	result := run.AuditInventory(env.Context, tool, mavenproject.ScannerInput(packages), config)
	toolDiagnostic(stderr, result.Stderr)
	var unread error
	if result.Reason == "" {
		packages.Releases, unread = mavenproject.Releases(env.Context, b.mavenRegistry, maveninv.Affected(result.Stdout))
		b.readReleaseAges(env.Context, &packages, result.Stdout)
	}
	data, err := inventory.Encode(packages)
	if err != nil {
		fail(err.Error())
		return
	}
	p.Inventory = b.addRaw(i, inventoryName, inventoryRole, data)
	if config != nil {
		p.Sources = []pythonSource{{Source: scannerConfig, Raw: *b.addRaw(i, scannerConfigRaw, "source", config)}}
		b.projectLimit(*p, inventoryConfigLimit(buildFile(dir, p.Project.Ecosystem)))
	}
	b.addPass(i, "all", result)
	switch {
	case result.Reason == "canceled" || env.Context.Err() != nil:
		fail("canceled")
	case unread != nil:
		fail(unread.Error())
	}
}

// folderTimeout bounds one read of the time of a release, with every retry and wait of the registry client.
const folderTimeout = 30 * time.Second

// readReleaseAges saves the times that tell whether a fix target has the minimum release age. A time that
// cannot be read is not known: the findings are complete without it, so it does not fail the project. After the
// first read that fails, the run asks for no other release, so that a registry that is down costs one timeout.
func (b *bundle) readReleaseAges(ctx context.Context, packages *inventory.Inventory, scan []byte) {
	if b.minReleaseAge <= 0 || len(packages.Releases) == 0 {
		return
	}
	packages.ReleasesAt = b.Manifest.GeneratedAt
	modified := func(ctx context.Context, path string) string {
		if path == "" {
			return ""
		}
		at, known, err := b.mavenRegistry.Modified(ctx, path)
		b.releaseTimesFailed = b.releaseTimesFailed || err != nil
		if err != nil || !known {
			return ""
		}
		return inventory.Time(at)
	}
	for n := range packages.Releases {
		packages.Releases[n].Changed = modified(ctx, maven.ReleaseList(packages.Releases[n].Name))
	}
	maveninv.ReadTimes(scan, packages.Releases, releaseAgePolicy(*packages, b.minReleaseAge), func(name, version string) string {
		if b.releaseTimesFailed {
			return ""
		}
		limited, cancel := context.WithTimeout(ctx, folderTimeout)
		defer cancel()
		return modified(limited, maven.ReleaseFolder(name, version))
	})
}

// releaseAgePolicy measures the age of the releases of an inventory against the time that it holds. An
// inventory without that time is of a run that asked for no publish times, and every release passes.
func releaseAgePolicy(packages inventory.Inventory, minimum time.Duration) facts.ReleaseAgePolicy {
	at, err := time.Parse(time.RFC3339Nano, packages.ReleasesAt)
	if err != nil {
		return facts.ReleaseAgePolicy{}
	}
	minutes := int(minimum / time.Minute)
	return facts.ReleaseAgePolicy{Minutes: minutes, FloorMinutes: minutes, AssessedAt: at}
}

// inventoryAgePolicy is the policy of the saved run. Rule: a later enrich step does not change it, because the
// times were read for the minimum of the run.
func (b bundle) inventoryAgePolicy(packages inventory.Inventory) facts.ReleaseAgePolicy {
	return releaseAgePolicy(packages, b.savedMinimumAge())
}

// savedMinimumAge is the minimum release age in the options of the saved run, zero without one.
func (b bundle) savedMinimumAge() time.Duration {
	var minimum time.Duration
	if r := b.Manifest.Run; r != nil && r.Options != nil {
		minimum, _ = time.ParseDuration(r.Options.MinReleaseAge)
	}
	return minimum
}

// inventoryAgeCondition is the release-age policy of a project with an inventory, for a comparison, "" when the
// run had none for it. A project without a vulnerable package, or one that failed before its inventory was saved, has no
// release and no time, and the minimum of the run holds for it as well. Releases without a time are of an earlier build, which applied no minimum to them.
func (b bundle) inventoryAgeCondition(packages inventory.Inventory) string {
	minimum := b.savedMinimumAge()
	if minimum <= 0 || packages.ReleasesAt == "" && len(packages.Releases) > 0 {
		return ""
	}
	return model.FloorCondition(int(minimum/time.Minute), strconv.Quote)
}

// projectPackages returns the packages of a project, or the reason why there are none.
func (b *bundle) projectPackages(env Env, dir string) (inventory.Inventory, string) {
	if file := b.suppliedInventories[dir]; file != "" {
		return readSuppliedInventory(file)
	}
	input := b.maven[dir]
	packages, outcome := mavenproject.Resolve(env.Context, b.mavenRegistry, input.Files, input.Project)
	if !outcome.KeepsLibraries() {
		return inventory.Inventory{}, outcome.Reason
	}
	return packages, ""
}

// inventoryLibraries reads a project from its saved inventory and OSV-Scanner pass. The records
// are kept when a dependency could not be read or the check of what was examined fails. What the
// inventory lacks is asked last, so no way through the scanner's output leads past it.
func (b bundle) inventoryLibraries(p projectRun) ([]model.Library, []string, error) {
	if p.Inventory == nil {
		return nil, nil, errors.New("inventory evidence missing")
	}
	packages, err := inventory.Decode(b.Raw[p.Inventory.Path])
	if err != nil {
		return nil, nil, err
	}
	libraries, err := b.inventoryScan(p, packages)
	if gaps := mavenproject.Gaps(packages); gaps != "" {
		reason := model.CleanTextUnbounded(gaps)
		if err != nil {
			reason += " " + err.Error()
		}
		err = errors.New(reason)
	}
	var limits []string
	add := func(kind string, subjects []string) {
		if text := model.InventoryLimit(kind, subjects); text != "" {
			limits = append(limits, text)
		}
	}
	for _, l := range packages.Limits {
		add(l.Kind, l.Subjects)
	}
	// Every vulnerable package is in one of the four.
	var targets, tooNew, notProvided, notNamed []string
	for _, l := range libraries {
		switch id := l.Name + "@" + l.Version; {
		case l.Fix.Target != "":
			targets = append(targets, id)
		case len(l.Fix.TooNew) > 0:
			tooNew = append(tooNew, id)
		case maveninv.NamesFix(l):
			notProvided = append(notProvided, id)
		default:
			notNamed = append(notNamed, id)
		}
	}
	add(model.LimitFixesNotProvided, notProvided)
	add(model.LimitFixesNotNamed, notNamed)
	add(model.LimitFixesTooNew, tooNew)
	add(model.LimitTargetsNotAudited, targets)
	slices.Sort(limits)
	return libraries, limits, err
}

// inventoryScan joins the one OSV-Scanner pass of a project with its packages.
func (b bundle) inventoryScan(p projectRun, packages inventory.Inventory) ([]model.Library, error) {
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
	libraries, err := maveninv.Libraries(raw, packages, b.Manifest.Scope, b.inventoryAgePolicy(packages))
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
