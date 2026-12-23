package installed

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/zazzcode/zazzles/agent/internal/intake"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

const (
	manifestLimit = 1 << 20
	fileLimit     = 256 << 20
	entryLimit    = 200_000
	visitLimit    = 2_000_000
	linkLimit     = 255
)

var (
	errOutside  = errors.New("link leaves the checkout")
	errTooLarge = errors.New("file is too large")
)

// tree walks an installed checkout. Its paths are relative to the checkout and hold no link.
type tree struct {
	root      *os.Root
	committed intake.Committed
	members   map[string]bool
	found     map[string]Package
	own       map[string][]Package // packages in a folder of their own, by name
	reasons   []string
	seen      map[string]bool
	pending   []string
	visits    int
}

func newTree(root *os.Root, committed intake.Committed) *tree {
	t := &tree{root: root, committed: committed, members: map[string]bool{}, found: map[string]Package{}, own: map[string][]Package{}, seen: map[string]bool{}}
	for _, member := range committed.Project.Members {
		t.members[path.Join(committed.Project.Dir, member)] = true
	}
	return t
}

// bindInputs requires the files that an Audit capture binds to be the committed ones.
func (t *tree) bindInputs() error {
	for _, name := range slices.Sorted(maps.Keys(t.committed.Inputs)) {
		want := t.committed.Inputs[name]
		data, err := t.read(name, fileLimit)
		if errors.Is(err, fs.ErrNotExist) && want == "" {
			continue
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%s: %w", clean(name), err)
		}
		if sum := sha256.Sum256(data); err != nil || hex.EncodeToString(sum[:]) != want {
			return fmt.Errorf("%s in the checkout is not the committed one", clean(name))
		}
	}
	return nil
}

// bindCopies binds the local folders that the package manager copies instead of linking.
func (t *tree) bindCopies(entries []lockEntry) error {
	for _, e := range entries {
		if e.folder != "" {
			if err := t.bindFolder(path.Join(t.committed.Project.Dir, e.folder)); err != nil {
				return err
			}
		}
	}
	return nil
}

// bindFolder requires every committed file of an installed local folder to be unchanged.
func (t *tree) bindFolder(dir string) error {
	files := t.committed.Folder(dir)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		info, err := t.root.Lstat(name)
		var data []byte
		if err == nil && info.Mode()&fs.ModeSymlink != 0 {
			var link string
			link, err = t.root.Readlink(name)
			data = []byte(link)
		} else if err == nil {
			data, err = t.read(name, fileLimit)
		}
		if err != nil || !gitObject(data, files[name]) {
			return fmt.Errorf("%s in the checkout is not the committed one", clean(name))
		}
	}
	return nil
}

func gitObject(data []byte, id string) bool {
	content := append(fmt.Appendf(nil, "blob %d\x00", len(data)), data...)
	if len(id) == sha256.Size*2 {
		sum := sha256.Sum256(content)
		return hex.EncodeToString(sum[:]) == id
	}
	sum := sha1.Sum(content)
	return hex.EncodeToString(sum[:]) == id
}

// read opens regular files only: opening a named pipe would wait for ever.
func (t *tree) read(name string, limit int64) ([]byte, error) {
	info, err := t.root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	if info.Size() > limit {
		return nil, errTooLarge
	}
	f, err := t.root.OpenFile(name, os.O_RDONLY|nonblock, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if info, err = f.Stat(); err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(data)) > limit {
		return nil, errTooLarge
	}
	return data, err
}

// walk reads node_modules of the project and its members, and everything these lead to.
func (t *tree) walk() error {
	modules := 0
	for _, member := range slices.Sorted(maps.Keys(t.members)) {
		if member != t.committed.Project.Dir {
			if err := t.add(member, Own); err != nil {
				return err
			}
		}
		dir := path.Join(member, "node_modules")
		switch info, err := t.root.Lstat(dir); {
		case errors.Is(err, fs.ErrNotExist):
			continue
		case err != nil:
			return fmt.Errorf("%s: %w", clean(dir), err)
		case !info.IsDir():
			t.reasons = append(t.reasons, clean(dir)+" is not a folder")
		default:
			modules++
			t.visit(dir)
		}
	}
	if modules == 0 {
		return errors.New("the checkout has no node_modules folder")
	}
	for len(t.pending) != 0 {
		dir := t.pending[len(t.pending)-1]
		t.pending = t.pending[:len(t.pending)-1]
		if err := t.folder(dir); err != nil {
			return err
		}
	}
	return nil
}

func (t *tree) visit(dir string) {
	if !t.seen[dir] {
		t.seen[dir] = true
		t.pending = append(t.pending, dir)
	}
}

func (t *tree) folder(dir string) error {
	f, err := t.root.OpenFile(dir, os.O_RDONLY|nonblock, 0)
	if err != nil {
		return fmt.Errorf("%s: %w", clean(dir), err)
	}
	entries, err := f.ReadDir(visitLimit - t.visits + 1)
	f.Close()
	if err != nil && err != io.EOF {
		return fmt.Errorf("%s: %w", clean(dir), err)
	}
	err = nil // ReadDir reports an empty folder as io.EOF
	if t.visits += len(entries); t.visits > visitLimit {
		return fmt.Errorf("the install has more than %d files", visitLimit)
	}
	manifest := slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return e.Name() == "package.json" })
	if _, own := installedName(dir); own {
		err = t.add(dir, Own)
	} else if manifest {
		err = t.add(dir, Inside)
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := path.Join(dir, entry.Name())
		if entry.IsDir() {
			t.visit(name)
		} else if entry.Type()&fs.ModeSymlink != 0 {
			if err := t.link(name); err != nil {
				return err
			}
		}
	}
	return nil
}

// link follows a link to a folder inside the checkout.
func (t *tree) link(name string) error {
	target, err := t.resolve(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.reasons = append(t.reasons, clean(name+": "+err.Error()))
		return nil
	}
	info, err := t.root.Lstat(target)
	if err != nil || !info.IsDir() {
		return err
	}
	if holdsPackages(name) && !holdsPackages(target) {
		t.reasons = append(t.reasons, clean(name)+" links to a folder that is no node_modules")
	}
	if err := t.nameless(name, target); err != nil {
		return err
	}
	if t.members[target] {
		return nil
	}
	if !slices.Contains(strings.Split(target, "/"), "node_modules") && t.found[target].Position != Own {
		if target == "." || strings.HasPrefix(t.committed.Project.Dir+"/", target+"/") {
			t.reasons = append(t.reasons, clean(name)+" links to a folder that holds the project")
			return nil
		}
		if err := t.bindFolder(target); err != nil {
			return err
		}
		if err := t.add(target, Own); err != nil {
			return err
		}
	}
	t.visit(target)
	return nil
}

// resolve returns the path without links. Every step is read below the checkout.
func (t *tree) resolve(name string) (string, error) {
	rest, done := strings.Split(name, "/"), "."
	for links := 0; len(rest) != 0; {
		part := rest[0]
		rest = rest[1:]
		if part == "" || part == "." {
			continue
		}
		if part == ".." {
			if done == "." {
				return "", errOutside
			}
			done = path.Dir(done)
			continue
		}
		next := path.Join(done, part)
		info, err := t.root.Lstat(next)
		if err != nil {
			return "", err
		}
		if info.Mode()&fs.ModeSymlink == 0 {
			done = next
			continue
		}
		target, err := t.root.Readlink(next)
		if err != nil {
			return "", err
		}
		if links++; links > linkLimit {
			return "", errors.New("too many links")
		}
		if path.IsAbs(target) {
			return "", errOutside
		}
		rest = append(strings.Split(target, "/"), rest...)
	}
	return done, nil
}

// installedName is the package folder's name in node_modules, scope included.
func installedName(dir string) (string, bool) {
	parent, name := path.Split(dir)
	parent = path.Clean(parent)
	if scope := path.Base(parent); strings.HasPrefix(scope, "@") {
		parent, name = path.Dir(parent), scope+"/"+name
	}
	return name, path.Base(parent) == "node_modules" && !strings.HasPrefix(name, ".") && (name[0] != '@' || strings.Contains(name, "/"))
}

// holdsPackages tells a node_modules folder, or a scope in one, by its path.
func holdsPackages(dir string) bool {
	_, ok := installedName(path.Join(dir, "x"))
	return ok
}

// folderName is the last part of a path, with the scope when it has one.
func folderName(dir string) string {
	if scope := path.Base(path.Dir(dir)); strings.HasPrefix(scope, "@") {
		return scope + "/" + path.Base(dir)
	}
	return path.Base(dir)
}

// add records the package in dir. A folder of its own is a package even without a manifest.
func (t *tree) add(dir, position string) error {
	if p, ok := t.found[dir]; ok && (p.Position == Own || position == Inside) {
		return nil
	}
	folder, inModules := installedName(dir)
	if !inModules {
		folder = folderName(dir)
	}
	p := Package{Path: clean(dir), Position: position}
	name, version, err := readManifest(t.read(path.Join(dir, "package.json"), manifestLimit))
	switch {
	case errors.Is(err, errTooLarge):
		return fmt.Errorf("%s is larger than %d bytes", clean(path.Join(dir, "package.json")), manifestLimit)
	case err == nil && name == "" && position == Inside:
		return nil
	case err != nil || !yarnlock.ValidName(name):
		if yarnlock.ValidName(folder) {
			p.Name = folder
		}
	default:
		p.Name, p.Version = name, version
	}
	if err := t.record(dir, p); err != nil {
		return err
	}
	if position == Own && t.ownFolder(dir) {
		t.own[p.Name] = append(t.own[p.Name], p)
	}
	return nil
}

func (t *tree) record(at string, p Package) error {
	if len(t.found) >= entryLimit {
		return fmt.Errorf("the install has more than %d packages", entryLimit)
	}
	t.found[at] = p
	return nil
}

// nameless records a link in node_modules to a folder elsewhere that does not say its name: the
// application loads it under the link's name.
func (t *tree) nameless(link, target string) error {
	folder, own := installedName(link)
	if _, named := installedName(target); !own || named || !yarnlock.ValidName(folder) {
		return nil
	}
	if name, _, err := readManifest(t.read(path.Join(target, "package.json"), manifestLimit)); err == nil && yarnlock.ValidName(name) {
		return nil
	}
	return t.record(link, Package{Name: folder, Path: clean(link), Position: Own})
}

// ownFolder tells a package's own folder from a copy inside another package: its node_modules is
// the project's, a member's or one in the project's virtual store of pnpm. A local folder or a
// member is no lockfile package of pnpm.
func (t *tree) ownFolder(dir string) bool {
	index := strings.LastIndex("/"+dir, "/node_modules/")
	if index < 0 {
		return false
	}
	holder := path.Clean(strings.TrimPrefix(("/" + dir)[:index], "/"))
	return t.members[holder] || path.Dir(holder) == path.Join(t.committed.Project.Dir, "node_modules/.pnpm")
}

var versionText = regexp.MustCompile(`^[0-9][0-9A-Za-z.+-]{0,255}$`)

// readManifest reads name and version as npm does: a byte order mark is skipped, keys are
// matched exactly and the last of two equal keys counts.
func readManifest(data []byte, err error) (name, version string, _ error) {
	if err != nil {
		return "", "", err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte("\ufeff")), &fields); err != nil {
		return "", "", err
	}
	if raw, ok := fields["name"]; ok && json.Unmarshal(raw, &name) != nil {
		return "", "", errors.New("name is no text")
	}
	if json.Unmarshal(fields["version"], &version) != nil {
		version = ""
	}
	version = strings.TrimLeft(strings.TrimSpace(version), "=v")
	if !versionText.MatchString(version) {
		version = ""
	}
	return strings.TrimSpace(name), version, nil
}

// clean makes text from the install safe for people and terminals.
func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || !unicode.IsPrint(r) {
			return '\uFFFD'
		}
		return r
	}, s)
	if len(s) > 1024 {
		s = strings.ToValidUTF8(s[:1024], "") + "..."
	}
	return s
}
