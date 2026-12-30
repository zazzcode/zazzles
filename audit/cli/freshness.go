package cli

import (
	"cmp"
	"errors"
	"flag"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/parse/yarn"
)

type freshnessFlags struct {
	enabled bool
	include map[string]bool
}

func (o *freshnessFlags) bind(fs *flag.FlagSet) {
	fs.BoolVar(&o.enabled, "package-freshness", false, "check Node.js lifecycle and public npm metadata for direct dependencies")
	o.include = make(map[string]bool)
	fs.Func("package-freshness-include", "also check a named transitive dependency (repeatable)", func(name string) error {
		if !model.IsNPMPackageName(name) {
			return errors.New("expected an npm package name")
		}
		o.include[name] = true
		return nil
	})
}

func (o freshnessFlags) validate() error {
	if !o.enabled && len(o.include) > 0 {
		return errors.New("--package-freshness-include requires --package-freshness")
	}
	return nil
}

// checkMaintenance adds the maintenance table of every recognized project at the assessment
// instant. npm and pnpm projects get package rows and Node rows read against the bundle's
// schedule snapshot; Python and PHP projects get runtime rows from their saved lifecycle
// declarations and no package rows, so they send no request; a Yarn project gets a notice
// that it is not evaluated yet. It runs after captureRuntimes.
func (b *bundle) checkMaintenance(f *model.Findings, target string, detail enrichmentFlags, packages freshnessFlags, env Env, rc *runContext, now time.Time) {
	start := rc.now()
	defer func() { rc.add("freshness", rc.now().Sub(start)) }()
	now = now.UTC()
	schedule := b.runtimeSnapshot()
	inventories := make([][]model.LockedPackage, len(f.Projects))
	reports := make([]*model.Maintenance, len(f.Projects))
	for i := range f.Projects {
		p := &f.Projects[i]
		if p.Status == "excluded" {
			continue
		}
		if p.Ecosystem == "python" || p.Ecosystem == "php" {
			p.Maintenance = &model.Maintenance{AsOf: now.Format(time.DateOnly), Packages: []model.PackageHealth{},
				Runtime: lifecycleMaintenanceRows(b.Manifest.RuntimeLifecycle, *p, schedule, now), Notice: "Package freshness covers npm, pnpm and Yarn."}
			continue
		}
		if !model.NodeEcosystem(p.Ecosystem) {
			continue
		}
		dir := filepath.Join(target, p.Dir)
		m := &model.Maintenance{AsOf: now.Format(time.DateOnly), Packages: []model.PackageHealth{},
			Runtime: freshness.NodeEvidence(dir, now, schedule)}
		p.Maintenance, reports[i] = m, m
		inventories[i], m.Notice = b.maintenanceInventory(i, *p, f.Scope, target, packages, env)
	}
	freshness.Evaluate(env.Context, inventories, reports, now, rc.packageRegistry(env, detail.offline))
}

// maintenanceInventory lists the packages of an npm, pnpm or Yarn project that the maintenance table
// holds, with a notice when they cannot be read or are not proven public. Only the public ones are
// looked up.
func (b *bundle) maintenanceInventory(i int, p model.Project, scope, target string, packages freshnessFlags, env Env) (rows []model.LockedPackage, notice string) {
	saved := b.Manifest.Projects[i].Lock
	if saved == nil {
		return nil, "No saved lockfile inventory."
	}
	lock := b.Raw[saved.Path]
	var err error
	switch p.Ecosystem {
	case "npm":
		rows, err = npm.Inventory(lock, p.Workspaces, scope)
	case "pnpm":
		rows, err = pnpm.Inventory(lock, p.Workspaces, scope)
	default:
		// Each Yarn copy is public only as its source and the saved registry settings say (D-9).
		rows, err = yarn.Inventory(lock, b.yarnDeclarationBytes(i), scope)
	}
	if err != nil {
		return rows, err.Error()
	}
	rows = slices.DeleteFunc(rows, func(p model.LockedPackage) bool { return !p.Direct && !packages.include[p.Name] })
	if !freshness.PublicRegistryFor(env.vars, filepath.Join(target, p.Dir), p.Ecosystem) {
		for j := range rows {
			rows[j].Public = false
		}
		notice = "Public npm registry provenance could not be established."
	}
	return rows, notice
}

// lifecycleMaintenanceRows lists a Python or PHP project's maintenance runtime rows: the
// lifecycle declarations of files in the project's own directory and its .github/workflows, in
// the Node row order (manifest, version files, Dockerfile, workflows). Inherited, lock, measured
// and detector declarations are not maintenance rows; findings.runtimes holds them.
func lifecycleMaintenanceRows(raw *lifecycle.Raw, p model.Project, schedule *freshness.Snapshot, at time.Time) []model.RuntimeHealth {
	rows := []model.RuntimeHealth{}
	if raw == nil {
		return rows
	}
	runtime := model.RuntimeOfEcosystem(p.Ecosystem)
	own := func(file string) (string, bool) {
		if p.Dir == "." {
			return file, true
		}
		return strings.CutPrefix(file, p.Dir+"/")
	}
	type ranked struct {
		group int
		file  string
		d     model.RuntimeDeclaration
	}
	var selected []ranked
	for _, d := range raw.Declarations {
		if d.Project != p.Dir || d.Runtime != runtime || d.File == "" {
			continue
		}
		rel, ok := own(d.File)
		if !ok {
			continue
		}
		group := -1
		switch d.Source {
		case "requires_python", "poetry_python", "composer_require", "composer_platform":
			group = 0
		case "python_version_file", "php_version_file":
			if d.Binding == "direct" {
				group = 1
			}
		case "container_stage":
			if rel == "Dockerfile" {
				group = 2
			}
		case "setup_python", "setup_php":
			if path.Dir(rel) == ".github/workflows" {
				group = 3
			}
		}
		if group >= 0 {
			selected = append(selected, ranked{group, rel, d})
		}
	}
	slices.SortStableFunc(selected, func(a, b ranked) int {
		return cmp.Or(cmp.Compare(a.group, b.group), cmp.Compare(a.file, b.file), cmp.Compare(a.d.Line, b.d.Line))
	})
	source := schedule.SourceURL(runtime)
	for _, s := range selected {
		rows = append(rows, maintenanceRows(s.file, s.d, runtime, source, schedule, at)...)
	}
	return slices.Compact(rows)
}

// plainVersion is a declaration that is a version and nothing else, such as 3.9.18 or 8.1.
var plainVersion = regexp.MustCompile(`^v?[0-9]+(?:\.[0-9]+){0,2}$`)

// maintenanceRows is one row per line a declaration names, with the line's status at the
// instant; a declaration that names no line is one unknown row, or missing_minimum.
func maintenanceRows(file string, d model.RuntimeDeclaration, runtime, source string, schedule *freshness.Snapshot, at time.Time) []model.RuntimeHealth {
	base := model.RuntimeHealth{File: file, Declaration: d.Declaration, Status: "unknown", Source: source}
	if d.Kind == "missing_minimum" {
		base.Status = "missing_minimum"
	}
	if len(d.Normalized) == 0 {
		return []model.RuntimeHealth{base}
	}
	var rows []model.RuntimeHealth
	for _, line := range d.Normalized {
		row := base
		row.Version = line
		if len(d.Normalized) > 1 {
			row.Declaration = line
		} else if plainVersion.MatchString(d.Declaration) {
			row.Version = strings.TrimPrefix(d.Declaration, "v")
		}
		if base.Status != "missing_minimum" {
			status := schedule.Status(runtime, line, at)
			row.Status, row.EOL = status.Status, status.End
		}
		rows = append(rows, row)
	}
	return rows
}
