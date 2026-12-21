package platform

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/parse/yarn"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

const driverInputLimit = 64 << 20

// Inventory identifies locked database drivers independently of advisory results.
// It reports supported portions of a project even when its audit tool could not run. A Yarn
// project's lockfile is read with its saved declarations, keyed by project directory.
func Inventory(target string, projects []model.Project, yarnDeclarations map[string][]byte) ([]model.PlatformDriver, []string) {
	root, err := os.OpenRoot(target)
	if err != nil {
		return nil, []string{"driver_inventory_target_unavailable"}
	}
	defer root.Close()

	var rows []model.PlatformDriver
	var limits []string
	var pythonPlans map[string]run.PythonPlan
	for _, p := range projects {
		if !model.NodeEcosystem(p.Ecosystem) && p.Ecosystem != "python" && p.Ecosystem != "php" || p.Status == "excluded" {
			continue
		}
		if !driverSafePath(p.Dir) || driverCheckPath(root, p.Dir, true) != nil {
			limits = append(limits, "driver_inventory_unsafe_project")
			continue
		}
		var drivers []model.PlatformDriver
		var partial bool
		switch p.Ecosystem {
		case "npm", "pnpm", model.EcosystemYarn:
			drivers, partial = lockedNodeDrivers(root, p, yarnDeclarations[p.Dir])
		case "php":
			drivers, partial = lockedComposerDrivers(root, p)
		case "python":
			var files []string
			if len(p.PythonInputs) == 0 {
				if pythonPlans == nil {
					pythonPlans = run.Detect(target, "").Python
				}
				files = pythonPlans[p.Dir].Files
			} else {
				for _, input := range p.PythonInputs {
					files = append(files, input.Source)
				}
			}
			drivers, partial = lockedPythonDrivers(root, target, p, files)
		}
		if partial {
			limits = append(limits, "driver_inventory_incomplete: "+p.Dir+" ("+p.Ecosystem+")")
		}
		rows = append(rows, drivers...)
	}
	slices.SortFunc(rows, compareDriverEvidence)
	rows = slices.CompactFunc(rows, func(a, b model.PlatformDriver) bool { return a == b })
	slices.Sort(limits)
	return rows, slices.Compact(limits)
}

func compareDriverEvidence(a, b model.PlatformDriver) int {
	return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.Ecosystem, b.Ecosystem),
		cmp.Compare(a.Package, b.Package), cmp.Compare(a.Input, b.Input), cmp.Compare(a.Version, b.Version),
		cmp.Compare(a.Scope, b.Scope), cmp.Compare(a.Marker, b.Marker), cmp.Compare(a.Reason, b.Reason))
}

func newDriverEvidence(p model.Project, input, pkg, role, runtime string) model.PlatformDriver {
	return model.PlatformDriver{
		Project: p.Dir, Ecosystem: p.Ecosystem, Product: "mongodb", Package: pkg,
		Input: input, Role: role, Runtime: runtime,
	}
}

func lockedNodeDrivers(root *os.Root, p model.Project, yarnDeclarations []byte) ([]model.PlatformDriver, bool) {
	read := npm.Inventory
	switch p.Ecosystem {
	case "pnpm":
		read = pnpm.Inventory
	case model.EcosystemYarn:
		read = func(data []byte, _ []string, scope string) ([]model.LockedPackage, error) {
			return yarn.Inventory(data, yarnDeclarations, scope)
		}
	}
	file := path.Join(p.Dir, model.NodeLockName(p.Ecosystem))
	data, err := readDriverInput(root, file, driverInputLimit)
	if err != nil || !driverLockMatches(p, data) {
		return nil, true
	}
	members := p.Workspaces
	if len(members) == 0 {
		members = []string{"."}
	}
	locked, err := read(data, members, "all")
	if err != nil && p.Ecosystem == "npm" {
		locked, err = legacyNodeDriverInventory(data)
	}
	if err != nil {
		return nil, true
	}
	runtime, runtimeInput := driverRuntimeDeclaration(root, p.Dir, ".node-version", ".nvmrc")
	var rows []model.PlatformDriver
	for _, pkg := range locked {
		if pkg.Name != "mongodb" {
			continue
		}
		d := newDriverEvidence(p, file, pkg.Name, "driver", "node")
		d.Version, d.Scope, d.RuntimeVersion = pkg.Version, pkg.Scope, runtime
		d.RuntimeInput = runtimeInput
		d.Published = safeDriverDate(pkg.Published)
		if p.Maintenance != nil {
			for _, health := range p.Maintenance.Packages {
				if health.Name == pkg.Name && health.Version == pkg.Version && health.Scope == pkg.Scope {
					if health.Deprecated != "" {
						d.PublisherStatus = "deprecated"
					}
					if date := safeDriverDate(health.Published); date != "" {
						d.Published = date
					}
					break
				}
			}
		}
		rows = append(rows, d)
	}
	return rows, false
}

type legacyNodeEntry struct {
	Version      string                     `json:"version"`
	Dev          bool                       `json:"dev"`
	Dependencies map[string]legacyNodeEntry `json:"dependencies"`
}

func legacyNodeDriverInventory(data []byte) ([]model.LockedPackage, error) {
	var lock struct {
		Version      int                        `json:"lockfileVersion"`
		Dependencies map[string]legacyNodeEntry `json:"dependencies"`
	}
	if json.Unmarshal(data, &lock) != nil || lock.Version != 1 || lock.Dependencies == nil {
		return nil, errors.New("unsupported npm driver lock")
	}
	type branch struct {
		packages map[string]legacyNodeEntry
		dev      bool
	}
	pending := []branch{{packages: lock.Dependencies}}
	var rows []model.LockedPackage
	for len(pending) > 0 {
		last := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		for name, pkg := range last.packages {
			dev := last.dev || pkg.Dev
			if name == "mongodb" && model.IsVersion(pkg.Version) {
				scope := "prod"
				if dev {
					scope = "dev"
				}
				rows = append(rows, model.LockedPackage{Name: name, Version: pkg.Version, Scope: scope})
			}
			if len(pkg.Dependencies) > 0 {
				pending = append(pending, branch{pkg.Dependencies, dev})
			}
		}
	}
	return rows, nil
}

func lockedComposerDrivers(root *os.Root, p model.Project) ([]model.PlatformDriver, bool) {
	type packageEntry struct {
		Name      string            `json:"name"`
		Version   string            `json:"version"`
		Require   map[string]string `json:"require"`
		Abandoned json.RawMessage   `json:"abandoned"`
	}
	file := path.Join(p.Dir, "composer.lock")
	data, err := readDriverInput(root, file, driverInputLimit)
	var lock struct {
		Prod      []packageEntry    `json:"packages"`
		Dev       []packageEntry    `json:"packages-dev"`
		Overrides map[string]string `json:"platform-overrides"`
	}
	if err != nil || !driverLockMatches(p, data) || json.Unmarshal(data, &lock) != nil || lock.Prod == nil || lock.Dev == nil {
		return nil, true
	}
	overrides := composerPlatformOverrides(root, p.Dir, lock.Overrides)
	var rows []model.PlatformDriver
	for i, group := range [][]packageEntry{lock.Prod, lock.Dev} {
		for _, pkg := range group {
			name := strings.ToLower(pkg.Name)
			var role string
			switch name {
			case "mongodb/mongodb":
				role = "library"
			case "doctrine/mongodb-odm", "doctrine/mongodb-odm-bundle":
				role = "wrapper"
			default:
				continue
			}
			d := newDriverEvidence(p, file, name, role, "php")
			d.Scope = []string{"prod", "dev"}[i]
			if driverExactVersion.MatchString(pkg.Version) {
				d.Version = pkg.Version
			} else {
				d.Reason = "locked_version_unresolved"
			}
			d.RuntimeConstraint = safeDriverConstraint(pkg.Require["php"])
			d.ExtensionConstraint = safeDriverConstraint(pkg.Require["ext-mongodb"])
			d.RuntimeOverride, d.ExtensionOverride = overrides[0], overrides[1]
			var replacement string
			if string(pkg.Abandoned) == "true" || json.Unmarshal(pkg.Abandoned, &replacement) == nil && replacement != "" {
				d.PublisherStatus = "abandoned"
			}
			rows = append(rows, d)
		}
	}
	return rows, false
}

func composerPlatformOverrides(root *os.Root, dir string, locked map[string]string) [2]string {
	var manifest struct {
		Config struct {
			Platform map[string]json.RawMessage `json:"platform"`
		} `json:"config"`
	}
	if data, err := readDriverInput(root, path.Join(dir, "composer.json"), driverInputLimit); err == nil {
		_ = json.Unmarshal(data, &manifest)
	}
	var choices [2]string
	for i, name := range []string{"php", "ext-mongodb"} {
		value := locked[name]
		if value == "" {
			_ = json.Unmarshal(manifest.Config.Platform[name], &value)
		}
		choices[i] = safeDriverConstraint(value)
	}
	return choices
}

var (
	driverExactVersion = regexp.MustCompile(`^v?[0-9]{1,9}(?:\.[0-9]{1,9}){1,3}(?:[-+][a-zA-Z0-9][a-zA-Z0-9.+-]{0,39})?$`)
	driverConstraint   = regexp.MustCompile(`^[<>=!~^ ]*(?:v?[0-9]|\*)[a-zA-Z0-9 <>=!~^*,.|+()_-]*$`)
)

func safeDriverConstraint(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 128 && driverConstraint.MatchString(value) {
		return value
	}
	return ""
}

func safeDriverDate(value string) string {
	for _, layout := range []string{time.DateOnly, time.RFC3339Nano} {
		if date, err := time.Parse(layout, value); err == nil {
			return date.UTC().Format(time.DateOnly)
		}
	}
	return ""
}

func driverLockMatches(project model.Project, data []byte) bool {
	if project.Lockfile == nil || project.Lockfile.SHA256 == "" {
		return true
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]) == project.Lockfile.SHA256
}

func driverRuntimeDeclaration(root *os.Root, dir string, files ...string) (string, string) {
	for _, name := range files {
		file := path.Join(dir, name)
		if data, err := readDriverInput(root, file, 1024); err == nil {
			value := strings.TrimSpace(string(data))
			if driverExactVersion.MatchString(value) {
				return strings.TrimPrefix(value, "v"), file
			}
		}
	}
	return "", ""
}

func driverSafePath(name string) bool {
	return len(name) <= 1024 && fs.ValidPath(name) && !strings.ContainsAny(name, "\\:\x00\r\n\t")
}

func driverCheckPath(root *os.Root, name string, directory bool) error {
	if !driverSafePath(name) {
		return errors.New("invalid driver evidence path")
	}
	for current := name; current != "."; current = path.Dir(current) {
		info, err := root.Lstat(current)
		if err != nil {
			return err
		}
		dir := directory || current != name
		if dir && !info.IsDir() || !dir && !info.Mode().IsRegular() {
			return errors.New("unsafe driver evidence path")
		}
	}
	return nil
}

func readDriverInput(root *os.Root, name string, limit int64) ([]byte, error) {
	if name == "." {
		return nil, errors.New("missing driver evidence name")
	}
	if err := driverCheckPath(root, name, false); err != nil {
		return nil, err
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("driver input is not a regular file within the size limit")
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(data)) > limit {
		return nil, errors.New("driver input exceeds size limit")
	}
	return data, err
}
