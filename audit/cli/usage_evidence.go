package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/parse/yarn"
	usagescan "github.com/zazzcode/zazzles/audit/internal/usage"
)

const (
	usageSource    = "usage.json"
	usageRole      = "usage"
	usageFileLimit = 1 << 20
)

// usageLimits bounds the usage scan; tests lower it.
var usageLimits = usagescan.DefaultLimits

// usageScanMode validates --usage-scan.
func usageScanMode(value string) error {
	if value != "auto" && value != "off" {
		return errors.New("--usage-scan must be auto or off")
	}
	return nil
}

// enableUsageScan makes publish scan the target's files for usage, excluding the output
// directory when it lies inside the target.
func (b *bundle) enableUsageScan(target, out string) {
	b.usageTarget = target
	if rel, err := filepath.Rel(target, out); err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		b.usageExclude = []string{filepath.ToSlash(rel)}
	}
}

// scanUsage scans the target once per Node project with affected copies, for the
// declared dependencies whose declarations start an affected copy's path (the digest's
// dependency rows), and captures each result as raw/projects/<n>/usage.json. The scan reads
// files inside the target only, through an os.Root that follows no link out of it.
func (b *bundle) scanUsage(companion []byte) {
	if b.usageTarget == "" || companion == nil {
		return
	}
	var c copyCompanion
	if json.Unmarshal(companion, &c) != nil {
		return
	}
	root, err := os.OpenRoot(b.usageTarget)
	if err != nil {
		return
	}
	defer root.Close()
	fsys := root.FS()
	for i := range b.Manifest.Projects {
		pr := &b.Manifest.Projects[i]
		p := pr.Project
		pr.UsageEvidence = nil
		if pr.Lock == nil || !model.NodeEcosystem(p.Ecosystem) {
			continue
		}
		names := affectedRoots(c.Projects, p)
		if len(names) == 0 {
			continue
		}
		lock := lockUsageFacts(fsys, p, b.Raw[pr.Lock.Path], b.yarnDeclarationBytes(i))
		var deps []usagescan.Dependency
		for _, name := range names {
			d, ok := lock.Dependencies[name]
			if !ok {
				d = usagescan.Dependency{Name: name, HasBin: true}
			}
			deps = append(deps, d)
		}
		result := usagescan.Scan(fsys, usagescan.Request{Root: p.Dir, Exclude: b.usageExclude,
			Dependencies: deps, Declared: lock.Declared(), Limits: usageLimits})
		data, err := json.Marshal(result)
		if err != nil {
			continue
		}
		pr.UsageEvidence = b.addRaw(i, usageSource, usageRole, data)
	}
}

// affectedRoots lists the declared names that start a path of an affected copy of the
// project.
func affectedRoots(projects []facts.ProjectCopies, p model.Project) []string {
	var names []string
	for _, pc := range projects {
		if pc.Dir != p.Dir || pc.Ecosystem != p.Ecosystem {
			continue
		}
		for _, copy := range pc.Copies {
			if copy.Status != "affected" {
				continue
			}
			for _, route := range copy.Paths {
				if route.Name != "" && !slices.Contains(names, route.Name) {
					names = append(names, route.Name)
				}
			}
		}
	}
	slices.Sort(names)
	return names
}

// lockUsageFacts reads bin names, install scripts and peer declarations from the saved
// lockfile; for pnpm and Yarn, bin names come from the installed package.json of a member,
// else of the project root, and for Yarn its install script too, with the declared names from
// its saved declarations.
func lockUsageFacts(fsys fs.FS, p model.Project, lockData, yarnDeclarations []byte) usagescan.LockFacts {
	var lock usagescan.LockFacts
	var err error
	installed := func(member, name string) (usagescan.Installed, bool) {
		if found, ok := usagescan.InstalledPackage(fsys, path.Join(p.Dir, member), name); ok {
			return found, true
		}
		return usagescan.InstalledPackage(fsys, p.Dir, name)
	}
	switch p.Ecosystem {
	case model.EcosystemPNPM:
		lock, err = pnpm.UsageFacts(lockData, p.Workspaces, func(member, name string) ([]string, bool) {
			found, ok := installed(member, name)
			return found.Bins, ok
		})
	case model.EcosystemYarn:
		lock, err = yarn.UsageFacts(lockData, yarnDeclarations, installed)
	default:
		lock, err = npm.UsageFacts(lockData, p.Workspaces)
	}
	if err != nil {
		return usagescan.LockFacts{}
	}
	return lock
}

// loadUsage decodes a captured usage file, rejecting unknown fields and values outside the
// closed lists.
func loadUsage(data []byte) (*usagescan.Result, bool) {
	var r usagescan.Result
	reader := json.NewDecoder(bytes.NewReader(data))
	reader.DisallowUnknownFields()
	if len(data) > usageFileLimit || reader.Decode(&r) != nil || reader.Decode(new(any)) != io.EOF ||
		r.Schema != usagescan.Schema || r.Confidence != usagescan.Confidence || r.Dependencies == nil || r.Files < 0 || r.Skipped < 0 ||
		r.Complete != (r.Limit == "") || r.Limit != "" && !slices.Contains(usagescan.LimitCodes, r.Limit) {
		return nil, false
	}
	for _, c := range r.Categories {
		if !slices.Contains(usagescan.Categories, c) {
			return nil, false
		}
	}
	for name, d := range r.Dependencies {
		if !model.IsNPMPackageName(name) || !slices.Contains([]string{usagescan.StatusReferenced, usagescan.StatusNotFound, usagescan.StatusInconclusive, usagescan.StatusNotAssessed}, d.Status) ||
			len(d.Mentions) > usagescan.MaxLocations || (d.Status == usagescan.StatusReferenced) != (len(d.Surfaces) > 0) {
			return nil, false
		}
		for dir, surfaces := range d.Members {
			if dir != "." && !safeRelative(dir) || len(surfaces) == 0 {
				return nil, false
			}
			for surface, where := range surfaces {
				if !slices.Contains(usagescan.SurfaceOrder, surface) || len(where) == 0 || len(where) > usagescan.MaxLocations {
					return nil, false
				}
			}
		}
		for _, g := range d.Guards {
			if !slices.Contains(usagescan.Guards, g) {
				return nil, false
			}
		}
		for surface, s := range d.Surfaces {
			if !slices.Contains(usagescan.SurfaceOrder, surface) || len(s.Where) > usagescan.MaxLocations || s.Files > s.Count || s.Files < 0 {
				return nil, false
			}
			for _, c := range s.Categories {
				if !slices.Contains(usagescan.Categories, c) || c == usagescan.CategoryMention {
					return nil, false
				}
			}
		}
	}
	downgradeNotFound(&r)
	return &r, true
}

// downgradeNotFound keeps a stored not-found only where it can hold: a complete scan that
// evaluated all seven categories and a dependency with no guard. Any other stored not-found
// becomes inconclusive with scan_incomplete, or category_unscanned for a complete scan.
func downgradeNotFound(r *usagescan.Result) {
	all := !slices.ContainsFunc(usagescan.Categories, func(c string) bool { return !slices.Contains(r.Categories, c) })
	for name, d := range r.Dependencies {
		if d.Status != usagescan.StatusNotFound || r.Complete && all && len(d.Guards) == 0 {
			continue
		}
		guard := usagescan.GuardCategoryUnscanned
		if !r.Complete {
			guard = usagescan.GuardScanIncomplete
		}
		d.Status = usagescan.StatusInconclusive
		if !slices.Contains(d.Guards, guard) {
			d.Guards = append(d.Guards, guard)
		}
		r.Dependencies[name] = d
	}
}

// usageResult is a project's captured usage scan, nil when none was captured.
func (b bundle) usageResult(i int) *usagescan.Result {
	if i >= len(b.Manifest.Projects) || b.Manifest.Projects[i].UsageEvidence == nil {
		return nil
	}
	r, ok := loadUsage(b.Raw[b.Manifest.Projects[i].UsageEvidence.Path])
	if !ok {
		return nil
	}
	return r
}

// readUsageEvidence restores a project's captured usage file on replay.
func readUsageEvidence(p projectRun, read func(path, sha256 string, limit int64) error, raw map[string][]byte) error {
	input := p.UsageEvidence
	if input == nil {
		return nil
	}
	if err := read(input.Path, input.SHA256, usageFileLimit); err != nil {
		return err
	}
	if _, valid := loadUsage(raw[input.Path]); !valid {
		return errors.New("invalid saved usage scan")
	}
	return nil
}

// validUsageEvidence checks a project's usage reference: only a Node project with a lockfile
// and a companion has one, at its fixed path.
func validUsageEvidence(i int, entry projectRun, m manifest) bool {
	input := entry.UsageEvidence
	return input == nil || m.Remediation != nil && entry.Lock != nil && model.NodeEcosystem(entry.Project.Ecosystem) &&
		validEvidence(i, *input, usageSource, usageRole)
}
