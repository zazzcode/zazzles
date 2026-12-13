package cli

import (
	"errors"
	"flag"
	"path/filepath"
	"slices"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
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

func (b *bundle) checkMaintenance(f *model.Findings, target string, detail enrichmentFlags, packages freshnessFlags, env Env, rc *runContext) {
	start := rc.now()
	defer func() { rc.add("freshness", rc.now().Sub(start)) }()
	now := env.Now().UTC()
	inventories := make([][]model.LockedPackage, len(f.Projects))
	reports := make([]*model.Maintenance, len(f.Projects))
	for i := range f.Projects {
		p := &f.Projects[i]
		if p.Ecosystem != "npm" && p.Ecosystem != "pnpm" || p.Status == "excluded" {
			continue
		}
		dir := filepath.Join(target, p.Dir)
		m := &model.Maintenance{AsOf: now.Format(time.DateOnly), Packages: []model.PackageHealth{},
			Runtime: freshness.NodeEvidence(dir, now, freshness.Legacy())}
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
