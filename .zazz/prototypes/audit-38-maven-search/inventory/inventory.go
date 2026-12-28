// Package inventory holds the document that lists the packages of each module of a project, who
// needs what, and what could not be read. It knows no build tool.
package inventory

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
)

// Schema marks the document.
const Schema = "zazzles.audit.inventory/v1"

// MaxSize bounds the document.
const MaxSize = 64 << 20

// The levels say where the packages come from.
const (
	Resolved = "resolved" // Audit resolved the manifests
	Locked   = "locked"   // a lockfile names them
	Built    = "built"    // a build wrote them down
	Shipped  = "shipped"  // they were found in what is shipped
)

// Inventory is the document.
type Inventory struct {
	Schema  string   `json:"schema"`
	Level   string   `json:"level"`
	Modules []Module `json:"modules"` // the root first, then sorted by path
	Limits  []Limit  `json:"limits"`
	// Files are the files of the target that decided the inventory and are no manifest of a module:
	// a parent that is reached by a path, for example. Sorted by path; absent when there is none.
	Files []File `json:"files,omitempty"`
}

// File is a file of the target with its digest. Path is relative to the target.
type File struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// Module is one member of the project. Path is relative to the project's directory and Manifest to
// the target. Manifest and its digest are absent for a level that reads no such file.
type Module struct {
	Path           string    `json:"path"`
	Manifest       string    `json:"manifest,omitempty"`
	ManifestSHA256 string    `json:"manifest_sha256,omitempty"`
	Name           string    `json:"name"`
	Version        string    `json:"version"`
	Packages       []Package `json:"packages"` // sorted by name, then version
	Edges          []Edge    `json:"edges"`
}

// Package is one package of a module. Scope is the build tool's own word, and Dev is Audit's
// reading of it.
type Package struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Scope   string `json:"scope"`
	Dev     bool   `json:"dev"`
	Direct  bool   `json:"direct"`
	// Missing names the document that the registry does not hold: the package's own, or a parent
	// or an imported BOM of it.
	Missing string `json:"missing,omitempty"`
}

// ID is how an edge names the package.
func (p Package) ID() string { return p.Name + "@" + p.Version }

// Edge says that one package needs another. Its ends are package IDs, or "" for the module itself.
type Edge struct {
	From        string `json:"from"`
	To          string `json:"to"`
	Requirement string `json:"requirement"`
	Scope       string `json:"scope"`
}

// Limit is one kind of thing that was not read or not applied, with what it concerns.
type Limit struct {
	Kind     string   `json:"kind"`
	Subjects []string `json:"subjects"`
}

// ErrInvalid is in every error of Encode and Decode.
var ErrInvalid = errors.New("the inventory is not valid")

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalid}, args...)...)
}

// Encode writes the document. The same inventory always gives the same bytes. It refuses what
// Decode would refuse.
func Encode(i Inventory) ([]byte, error) {
	if err := i.check(); err != nil {
		return nil, err
	}
	data, err := marshal(i)
	if err != nil {
		return nil, invalid("%w", err)
	}
	if len(data) > MaxSize {
		return nil, errTooLarge()
	}
	return data, nil
}

func marshal(i Inventory) ([]byte, error) {
	data, err := json.Marshal(i, jsontext.WithIndent("  "))
	return append(data, '\n'), err
}

// Decode reads a document that Encode wrote. It refuses an unknown or repeated field, a list that
// is absent, and everything that breaks a rule of the document.
func Decode(data []byte) (Inventory, error) {
	if len(data) > MaxSize {
		return Inventory{}, errTooLarge()
	}
	var i Inventory
	if err := json.Unmarshal(data, &i, json.RejectUnknownMembers(true)); err != nil {
		return Inventory{}, invalid("%w", err)
	}
	if err := i.checkLists(); err != nil {
		return Inventory{}, err
	}
	if err := i.check(); err != nil {
		return Inventory{}, err
	}
	return i, nil
}

func errTooLarge() error { return invalid("it is larger than %d MiB", MaxSize>>20) }

// checkLists tells an absent list from an empty one. An absent list would read as "nothing found".
func (i Inventory) checkLists() error {
	if i.Limits == nil {
		return invalid("limits are absent")
	}
	for _, m := range i.Modules {
		if m.Packages == nil || m.Edges == nil {
			return invalid("module %q has no list of packages or of edges", m.Path)
		}
	}
	for _, l := range i.Limits {
		if l.Subjects == nil {
			return invalid("limit %q has no subjects", l.Kind)
		}
	}
	return nil
}

var limitKind = regexp.MustCompile(`^[a-z]+(_[a-z]+)*$`)

func (i Inventory) check() error {
	if i.Schema != Schema {
		return invalid("schema %q is not %s", i.Schema, Schema)
	}
	switch i.Level {
	case Resolved, Locked, Built, Shipped:
	default:
		return invalid("unknown level %q", i.Level)
	}
	if len(i.Modules) == 0 || i.Modules[0].Path != "." {
		return invalid(`the first module is not the root "."`)
	}
	for n, m := range i.Modules {
		if n > 0 && (m.Path == "." || n > 1 && m.Path <= i.Modules[n-1].Path) {
			return invalid("module %q is out of order or repeated", m.Path)
		}
		if err := m.check(); err != nil {
			return err
		}
	}
	for _, l := range i.Limits {
		if !limitKind.MatchString(l.Kind) {
			return invalid("limit %q is not made of lower-case words joined by _", l.Kind)
		}
	}
	return i.checkFiles()
}

// checkFiles holds the list of files to one form: absent or not empty, sorted, each path once.
func (i Inventory) checkFiles() error {
	if i.Files != nil && len(i.Files) == 0 {
		return invalid("the list of files is empty; it is absent when there is none")
	}
	for n, f := range i.Files {
		switch {
		case !inTarget(f.Path) || f.Path == ".":
			return invalid("file %q is not a clean path of a file inside the target", f.Path)
		case n > 0 && f.Path <= i.Files[n-1].Path:
			return invalid("file %q is out of order or repeated", f.Path)
		case !sha256Text.MatchString(f.SHA256):
			return invalid("the digest of file %q is not a SHA-256 in lower case", f.Path)
		}
	}
	return nil
}

func (m Module) check() error {
	if !inTarget(m.Path) {
		return invalid("module path %q is not a clean path inside the target", m.Path)
	}
	if err := m.checkManifest(); err != nil {
		return err
	}
	ends := map[string]bool{"": true}
	for n, p := range m.Packages {
		if p.Name == "" || p.Version == "" {
			return invalid("a package of module %q has no name or no version", m.Path)
		}
		if n > 0 && order(m.Packages[n-1], p) >= 0 {
			return invalid("package %s of module %q is out of order or repeated", p.ID(), m.Path)
		}
		ends[p.ID()] = true
	}
	for _, e := range m.Edges {
		if !ends[e.From] || !ends[e.To] {
			return invalid("an edge of module %q from %q to %q names a package that is not listed", m.Path, e.From, e.To)
		}
	}
	return nil
}

var sha256Text = regexp.MustCompile(`^[0-9a-f]{64}$`)

func (m Module) checkManifest() error {
	if m.Manifest == "" && m.ManifestSHA256 == "" {
		return nil
	}
	if !inTarget(m.Manifest) || m.Manifest == "." {
		return invalid("manifest %q of module %q is not a clean path of a file inside the target", m.Manifest, m.Path)
	}
	if !sha256Text.MatchString(m.ManifestSHA256) {
		return invalid("the digest of manifest %q is not a SHA-256 in lower case", m.Manifest)
	}
	return nil
}

// inTarget reports whether a path is relative, clean and does not leave its directory. A backslash
// would be a separator on Windows.
func inTarget(path string) bool { return fs.ValidPath(path) && !strings.Contains(path, `\`) }

func order(a, b Package) int {
	return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Version, b.Version))
}
