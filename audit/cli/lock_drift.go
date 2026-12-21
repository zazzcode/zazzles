package cli

import (
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// captureLockDrift records, from the target and only when present, each excluded member lock
// with its size, digest and the member declarations it lacks, and each audited npm or pnpm
// project's manifest declarations its saved lock lacks; a Yarn project's from its saved
// declarations. Files are read through the bounded,
// root-confined readers; only names and plain ranges are kept.
func (b *bundle) captureLockDrift(target string) {
	root, err := os.OpenRoot(target)
	if err != nil {
		return
	}
	defer root.Close()
	for _, lock := range b.memberLocks {
		entry := excludedLock{Owner: lock.Owner, Member: lock.Member, Path: lock.Path}
		if data, err := readBoundFile(root, lock.Path, copyByteLimit); err == nil {
			size := int64(len(data))
			entry.Size, entry.SHA256 = &size, digest(data)
			if declared, err := readBoundDeclaration(root, path.Join(lock.Member, "package.json")); err == nil {
				for _, d := range lockDrift(memberLockEcosystem(lock.Path), declared, data, ".") {
					entry.DeclaredNotLocked = append(entry.DeclaredNotLocked, d.Name)
				}
			}
		}
		b.Manifest.ExcludedLocks = append(b.Manifest.ExcludedLocks, entry)
	}
	for i := range b.Manifest.Projects {
		pr := &b.Manifest.Projects[i]
		if pr.Lock != nil && pr.YarnDeclarations != nil && pr.Project.Ecosystem == model.EcosystemYarn {
			// A Yarn project's drift comes from its saved declarations, as its limit does.
			lock, err := yarnlock.Read(b.Raw[pr.Lock.Path])
			declarations, declErr := yarnlock.ReadDeclarations(b.Raw[pr.YarnDeclarations.Path])
			if err == nil && declErr == nil {
				pr.ManifestDrift = yarnDrift(lock, declarations)
			}
			continue
		}
		if pr.Lock == nil || !nodeCopies(pr.Project.Ecosystem) {
			continue
		}
		for _, member := range pr.Project.Workspaces {
			declared, err := readBoundDeclaration(root, path.Join(pr.Project.Dir, member, "package.json"))
			if err == nil {
				pr.ManifestDrift = append(pr.ManifestDrift, lockDrift(pr.Project.Ecosystem, declared, b.Raw[pr.Lock.Path], member)...)
			}
		}
	}
}

// memberLockEcosystem names the package manager whose lock a member keeps, "" for one Audit
// does not read.
func memberLockEcosystem(lockPath string) string { return model.NodeLockEcosystem(path.Base(lockPath)) }

// lockDrift lists the declarations of one manifest (dependencies, devDependencies and
// optionalDependencies) that the lock's entry for that importer lacks, by name. A lock with no
// entry for the importer, or one Audit cannot read, reports nothing. A yarn.lock has no importer
// entries: a declaration is drift when no lockfile key resolves it, the manifest's own
// resolutions applied as a root's are (D-8).
func lockDrift(ecosystem string, declared, lock []byte, member string) []manifestDrift {
	if ecosystem == model.EcosystemYarn {
		l, err := yarnlock.Read(lock)
		m, memberErr := yarnlock.ReadMember(member, declared, keepYarnRange)
		if err != nil || memberErr != nil {
			return nil
		}
		d := yarnlock.Declarations{Members: []yarnlock.Member{m}}
		d.Resolutions, d.ResolutionsIncomplete, _ = yarnlock.ReadResolutions(declared, keepYarnRange)
		return yarnDrift(l, d)
	}
	var manifest struct {
		Dependencies map[string]json.RawMessage `json:"dependencies"`
		Development  map[string]json.RawMessage `json:"devDependencies"`
		Optional     map[string]json.RawMessage `json:"optionalDependencies"`
	}
	locked, ok := lockedNames(ecosystem, lock, member)
	if !ok || json.Unmarshal(declared, &manifest) != nil {
		return nil
	}
	specs := map[string]string{}
	for _, group := range []map[string]json.RawMessage{manifest.Development, manifest.Optional, manifest.Dependencies} {
		for name, raw := range group {
			var spec string
			_ = json.Unmarshal(raw, &spec)
			specs[name] = spec
		}
	}
	var out []manifestDrift
	for _, name := range slices.Sorted(maps.Keys(specs)) {
		if locked[name] || !model.IsNPMPackageName(name) {
			continue
		}
		out = append(out, manifestDrift{Manifest: path.Join(member, "package.json"), Name: name, Range: plainRange(specs[name])})
	}
	return out
}

// plainRange keeps a declared spec that is a plain range or tag; a path, URL, alias or
// repository spec, which can name a local path or carry credentials, is dropped.
func plainRange(spec string) string {
	if len(spec) > 256 || strings.ContainsAny(spec, "/\\@") || model.CleanText(spec) != spec || model.HasFilePath(spec) {
		return ""
	}
	return spec
}

// lockedNames is the set of names a lock's importer entry declares, false when the lock has no
// such entry: npm's packages[""] or packages[member], pnpm's importers[member] or, for a lock
// without importers, its top-level root importer.
func lockedNames(ecosystem string, lock []byte, member string) (map[string]bool, bool) {
	var specs map[string]string
	found := false
	switch ecosystem {
	case "npm":
		key := member
		if member == "." {
			key = ""
		}
		if locations, err := npm.LockDeclarations(lock); err == nil {
			var entry npm.Declaration
			entry, found = locations[key]
			specs = entry.Specs
		}
	case "pnpm":
		if declarations, err := pnpm.LockDeclarations(lock); err == nil {
			specs, found = declarations.Importers[member]
		}
	}
	if !found {
		return nil, false
	}
	names := make(map[string]bool, len(specs))
	for name := range specs {
		names[name] = true
	}
	return names, true
}

// readBoundFile reads a regular file under root of at most limit bytes, refusing one that
// changes between its check and its open.
func readBoundFile(root *os.Root, name string, limit int64) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("file unavailable")
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if actual, err := f.Stat(); err != nil || !os.SameFile(info, actual) {
		return nil, errors.New("file changed")
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err == nil && int64(len(data)) > limit {
		return nil, errors.New("file exceeds limit")
	}
	return data, err
}
