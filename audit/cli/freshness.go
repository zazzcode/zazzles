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
				Runtime: lifecycleMaintenanceRows(b.Manifest.RuntimeLifecycle, *p, schedule, now), Notice: "Package freshness covers npm and pnpm."}
			continue
		}
		if p.Ecosystem == model.EcosystemYarn {
			// Stated beside the project limit until Yarn freshness is evaluated (Audit 06 slice 4).
			p.Maintenance = &model.Maintenance{AsOf: now.Format(time.DateOnly), Packages: []model.PackageHealth{},
				Runtime: []model.RuntimeHealth{}, Notice: "Package freshness is not evaluated for Yarn projects yet."}
			continue
		}
		if p.Ecosystem != "npm" && p.Ecosystem != "pnpm" {
			continue
		}
		dir := filepath.Join(target, p.Dir)
		m := &model.Maintenance{AsOf: now.Format(time.DateOnly), Packages: []model.PackageHealth{},
			Runtime: freshness.NodeEvidence(dir, now, schedule)}
		p.Maintenance, reports[i] = m, m
		e := b.Manifest.Projects[i].Lock
		if e == nil {
			m.Notice = "No saved lockfile inventory."
			continue
		}
		var err error
		if p.Ecosystem == "npm" {
			inventories[i], err = npm.Inventory(b.Raw[e.Path], p.Workspaces, f.Scope)
		} else {
			inventories[i], err = pnpm.Inventory(b.Raw[e.Path], p.Workspaces, f.Scope)
		}
		if err != nil {
			m.Notice = err.Error()
			continue
		}
		inventories[i] = slices.DeleteFunc(inventories[i], func(p model.LockedPackage) bool {
			return !p.Direct && !packages.include[p.Name]
		})
		if !freshness.PublicRegistryDefaults(dir) {
			m.Notice = "Public npm registry provenance could not be established."
			for j := range inventories[i] {
				inventories[i][j].Public = false
			}
		}
	}
	freshness.Evaluate(env.Context, inventories, reports, now, rc.packageRegistry(env, detail.offline))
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
