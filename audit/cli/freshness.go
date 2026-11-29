package cli

import (
	"flag"
	"path/filepath"
	"slices"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
)

func bindFreshness(fs *flag.FlagSet) *bool {
	return fs.Bool("package-freshness", false, "check Node.js lifecycle and public npm metadata for direct dependencies")
}

func (b *bundle) checkMaintenance(f *model.Findings, target, out string, detail enrichmentFlags, env Env) error {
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
			Runtime: freshness.NodeEvidence(dir, now)}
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
		inventories[i] = slices.DeleteFunc(inventories[i], func(p model.LockedPackage) bool { return !p.Direct })
		if !freshness.PublicRegistryDefaults(dir) {
			m.Notice = "Public npm registry provenance could not be established."
			for j := range inventories[i] {
				inventories[i][j].Public = false
			}
		}
	}
	var err error
	b.PackageMetadata, err = freshness.Evaluate(env.Context, inventories, reports, out, now,
		detail.maxAge, detail.offline, env.packageTransport)
	return err
}
