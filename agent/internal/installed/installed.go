// Package installed lists the packages that an install put on disk. It reads files only: it runs
// no project code and no package manager, and never leaves the checkout.
package installed

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/intake"
)

const (
	schema = "zazzles.remediate.installed/v1"
	// Limit is the largest list that outcome reads back.
	Limit = 32 << 20
	// Own is a package in its own folder, Inside a manifest anywhere else in a package.
	Own    = "installed"
	Inside = "inside"
)

// Statement says about an install what its files cannot show.
type Statement struct {
	Project  string `json:"project"`
	Platform string `json:"platform"`
	Runtime  string `json:"runtime"`
	Command  string `json:"command"`
	Scripts  string `json:"scripts"`
}

// Package is one package on disk. Version is empty when no valid version could be read.
type Package struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Path     string `json:"path"`
	Position string `json:"position"`
}

// Missing is a lockfile entry that is not on disk. Bundles names what it says it carries, "*"
// when it does not name them.
type Missing struct {
	Name     string   `json:"name"`
	Version  string   `json:"version"`
	Optional bool     `json:"optional"`
	Bundles  []string `json:"bundles,omitempty"`
}

// Difference is a copy that the lockfile shows with another name or version than the disk.
type Difference struct {
	Path   string `json:"path"`
	Locked string `json:"locked"`
	Disk   string `json:"disk"`
}

// List is what one install of one project contains.
type List struct {
	Schema       string       `json:"schema"`
	Revision     string       `json:"revision"`
	Project      string       `json:"project"`
	LockSHA256   string       `json:"lock_sha256"`
	Declared     Statement    `json:"declared"`
	Complete     bool         `json:"complete"`
	Reasons      []string     `json:"reasons"`
	Packages     []Package    `json:"packages"`
	NotInstalled []Missing    `json:"not_installed"`
	LockDiffers  []Difference `json:"lock_differs"`
	NotCovered   []string     `json:"not_covered"`
}

var notCovered = []string{
	"other platforms and runtimes than the declared one, and the contents of packages that were not installed",
	"code copied into a package without a manifest that names it, or inside an archive or another file",
	"copies in the source of the application or its workspace members",
	"files that install scripts would download, when scripts were off",
	"advisories that Audit did not save, for other packages or for versions that the lockfile does not have",
	"an old install from an archive that changed but kept its name and version",
	"whether the declared values are true, and whether the application loads a copy",
}

// Read lists the packages in checkout, an installed clean checkout of the revision.
func Read(repository, revision, checkout string, statement Statement) (List, error) {
	if statement.Platform == "" || statement.Runtime == "" || statement.Command == "" ||
		statement.Scripts != "on" && statement.Scripts != "off" {
		return List{}, errors.New("the install statement needs project, platform, runtime, command and scripts (on or off)")
	}
	committed, err := intake.ReadCommitted(repository, revision, statement.Project)
	if err != nil {
		return List{}, err
	}
	p := committed.Project
	entries, err := readLock(p.Ecosystem, committed.Lock)
	if err != nil {
		return List{}, err
	}
	root, err := os.OpenRoot(checkout)
	if err != nil {
		return List{}, err
	}
	defer root.Close()
	t := newTree(root, committed)
	err = t.bindInputs()
	if err == nil {
		err = t.bindCopies(entries)
	}
	if err == nil {
		err = t.walk()
	}
	if err != nil {
		return List{}, errors.New(clean(err.Error()))
	}
	list := List{
		Schema: schema, Revision: revision, Project: p.ID, LockSHA256: p.ExpectedLockSHA256, Declared: statement,
		Reasons: t.reasons, Packages: t.packages(), NotInstalled: []Missing{}, LockDiffers: []Difference{},
		NotCovered: slices.Clone(notCovered),
	}
	list.compare(t, entries)
	list.Complete = len(list.Reasons) == 0
	if data, err := json.Marshal(list); err != nil || len(data) >= Limit {
		return List{}, fmt.Errorf("the list is larger than %d bytes", Limit)
	}
	return list, nil
}

// compare holds the lockfile against the disk.
func (l *List) compare(t *tree, entries []lockEntry) {
	missing := map[string]bool{}
	for _, e := range entries {
		disk, found := t.find(e)
		switch locked := e.name + "@" + e.version; {
		case !found && e.bundler != "" && !missing[e.bundler]:
			l.LockDiffers = append(l.LockDiffers, Difference{Path: clean(e.location), Locked: locked})
		case !found:
			missing[e.location] = true
			l.NotInstalled = append(l.NotInstalled, Missing{e.name, e.version, e.optional, e.bundles})
			if !e.optional {
				l.Reasons = append(l.Reasons, locked+" is in the lockfile, is not optional and is not installed")
			} else if len(e.bundles) != 0 {
				l.NotCovered = append(l.NotCovered, "what "+locked+" carries: it declares bundled dependencies and is not installed")
			}
		case disk.Name != e.name || !e.sameVersion(disk):
			d := Difference{disk.Path, locked, disk.Name + "@" + disk.Version}
			l.LockDiffers = append(l.LockDiffers, d)
			if e.bundler == "" && (disk.Name != e.name || !t.atTarget(e, disk)) {
				l.Reasons = append(l.Reasons, fmt.Sprintf("%s holds %s, but the lockfile says %s", d.Path, d.Disk, locked))
			}
		}
	}
	if l.Reasons == nil {
		l.Reasons = []string{}
	}
}

// packages returns the entries in a fixed order.
func (t *tree) packages() []Package {
	out := make([]Package, 0, len(t.found))
	for _, p := range t.found {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b Package) int { return cmp.Compare(a.Path, b.Path) })
	return out
}

// sameVersion compares without build metadata: the registry drops it, so a lockfile does not have
// it, but the manifest in the archive keeps it.
func (e lockEntry) sameVersion(p Package) bool {
	locked, _, _ := strings.Cut(e.version, "+")
	disk, _, _ := strings.Cut(p.Version, "+")
	return e.version == "" || locked == disk
}

// atTarget tells that a link leads to the committed folder that the lockfile names. The commit
// says what is in it, so another version only means that the lockfile was not refreshed.
func (t *tree) atTarget(e lockEntry, disk Package) bool {
	if e.target == "" {
		return false
	}
	dir := path.Join(t.committed.Project.Dir, e.target)
	_, committed := t.committed.Folder(dir)[path.Join(dir, "package.json")]
	return committed && disk.Path == clean(dir)
}

// find returns the package on disk that a lockfile entry stands for. An npm entry has one place.
// A pnpm entry has a folder of its own: no other entry can have it, and a copy inside another
// package does not count.
func (t *tree) find(e lockEntry) (Package, bool) {
	if e.location != "" {
		real, err := t.resolve(path.Join(t.committed.Project.Dir, e.location))
		if err != nil {
			return Package{}, false
		}
		p, ok := t.found[real]
		return p, ok
	}
	for i, p := range t.own[e.name] {
		if e.sameVersion(p) {
			t.own[e.name] = slices.Delete(t.own[e.name], i, i+1)
			return p, true
		}
	}
	return Package{}, false
}
