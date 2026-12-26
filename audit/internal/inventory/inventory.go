// Package inventory holds the document that lists the packages of each module of a project, who
// needs what, and what could not be read. It knows no build tool.
package inventory

import (
	"bytes"
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Schema marks the document.
const Schema = "zazzles.audit.inventory/v1"

// MaxSize bounds the document.
const MaxSize = 64 << 20

// MaxReleases bounds the versions listed for one package name.
const MaxReleases = 20000

// MaxReason bounds the reason of a passed place, in characters.
const MaxReason = 200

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
	// Files are the files of the target that decided the inventory and are no manifest of a module: a
	// parent or an imported BOM. They are sorted by path, and nil when there is none.
	Files []File `json:"files,omitzero"`
	// Passed are the places of the target where a file looked for its parent and took none. They
	// decided the inventory too: with another file there, the parent can be another one. They are
	// sorted by path, and nil when there is none.
	Passed []Passed `json:"passed,omitzero"`
	// Releases is nil when no registry was asked. It is sorted by name.
	Releases []Releases `json:"releases,omitzero"`
}

// File is a file of the target with its digest. Path is relative to the target.
type File struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// Passed is a place of the target that was looked at and not used. Path is relative to the target,
// and SHA256 is absent when no file is there.
type Passed struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256,omitempty"`
	Reason string `json:"reason"`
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

// Edge says that one package needs another. Its ends are package IDs, or "" for the module itself: an
// empty From is what the module needs, and an empty To a package that needs the module's own coordinates.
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

// DeclarationsNotRead is the kind of limit that names declarations that were left out.
const DeclarationsNotRead = "declarations_not_read"

// PathsUnknown is the kind of limit that names the packages of a supplied inventory that no path from
// the project reaches. Whether one of them is direct is then not known.
const PathsUnknown = "paths_unknown"

// Supplied is the kind of limit of an inventory that Audit read from a document of the owner. Its
// subjects are the name of that file and its SHA-256.
const Supplied = "supplied"

// SuppliedFile returns the name and the SHA-256 of the document that the inventory was read from, or
// empty texts when Audit resolved the packages itself.
func (i Inventory) SuppliedFile() (name, sha256 string) {
	for _, l := range i.Limits {
		if l.Kind == Supplied && len(l.Subjects) == 2 {
			return l.Subjects[0], l.Subjects[1]
		}
	}
	return "", ""
}

// Incomplete reports whether packages can be missing because a declaration was left out or the
// registry does not hold a document.
func (i Inventory) Incomplete() bool {
	return slices.ContainsFunc(i.Limits, func(l Limit) bool { return l.Kind == DeclarationsNotRead && len(l.Subjects) > 0 }) ||
		slices.ContainsFunc(i.Modules, func(m Module) bool {
			return slices.ContainsFunc(m.Packages, func(p Package) bool { return p.Missing != "" })
		})
}

// Releases are the versions that the registry listed for a package when Audit asked, in its order.
type Releases struct {
	Name     string   `json:"name"`
	Versions []string `json:"versions"`
}

// ErrInvalid is in every error of Encode and Decode.
var ErrInvalid = errors.New("the inventory is not valid")

// ErrTooLarge is in the error for a document above MaxSize, beside ErrInvalid.
var ErrTooLarge = fmt.Errorf("it is larger than %d MiB", MaxSize>>20)

// invalid bounds every text that it quotes, because the document can hold a long one.
func invalid(format string, args ...any) error {
	for n, arg := range args {
		switch a := arg.(type) {
		case string:
			args[n] = short(a, 80)
		case error:
			args[n] = short(a.Error(), 240)
		}
	}
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalid}, args...)...)
}

func short(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	for limit > 0 && !utf8.RuneStart(text[limit]) {
		limit--
	}
	return text[:limit] + "…"
}

// Encode writes the document. The same inventory always gives the same bytes. It refuses what
// Decode would refuse.
func Encode(i Inventory) ([]byte, error) {
	if err := i.check(); err != nil {
		return nil, err
	}
	data, err := marshal(i)
	if err != nil {
		return nil, invalid("%v", err)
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

// Decode reads a document that Encode wrote. It refuses an unknown or repeated field, a required
// field that is absent or null, and everything that breaks a rule of the document.
func Decode(data []byte) (Inventory, error) {
	if len(data) > MaxSize {
		return Inventory{}, errTooLarge()
	}
	var i Inventory
	if err := json.Unmarshal(data, &i, json.RejectUnknownMembers(true)); err != nil {
		return Inventory{}, invalid("%v", err)
	}
	if err := i.check(); err != nil {
		return Inventory{}, err
	}
	if err := i.checkPresence(data); err != nil {
		return Inventory{}, err
	}
	return i, nil
}

func errTooLarge() error { return fmt.Errorf("%w: %w", ErrInvalid, ErrTooLarge) }

// checkPresence refuses a required field that is absent or null, which decoding would read as an empty
// text, false or an empty list. Such a document differs from what its inventory is written as.
func (i Inventory) checkPresence(data []byte) error {
	written, err := marshal(i)
	if err != nil {
		return invalid("%v", err)
	}
	read, again := jsontext.Value(data), jsontext.Value(written)
	read = read.Clone()
	if err := errors.Join(read.Canonicalize(), again.Canonicalize()); err != nil {
		return invalid("%v", err)
	}
	if !bytes.Equal(read, again) {
		return invalid("a required field is absent, or a field is null or is an optional text without content")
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
		if slices.ContainsFunc(l.Subjects, model.HasFilePath) {
			return invalid("a subject of limit %q holds a path of the machine", l.Kind)
		}
	}
	if err := errors.Join(i.checkFiles(), i.checkPassed()); err != nil {
		return err
	}
	for n, r := range i.Releases {
		if r.Name == "" || n > 0 && r.Name <= i.Releases[n-1].Name {
			return invalid("the releases of %q are without a name, out of order or repeated", r.Name)
		}
		if len(r.Versions) > MaxReleases {
			return invalid("the releases of %q are more than %d", r.Name, MaxReleases)
		}
		if slices.ContainsFunc(r.Versions, func(v string) bool { return v == "" || strings.ContainsFunc(v, unicode.IsSpace) }) {
			return invalid("a release of %q is empty or holds a space", r.Name)
		}
	}
	return nil
}

// checkFiles holds the list of files to one form: absent or not empty, sorted, each path once.
func (i Inventory) checkFiles() error {
	if i.Files != nil && len(i.Files) == 0 {
		return invalid("the list of files is empty; it is absent when there is none")
	}
	for n, f := range i.Files {
		switch {
		case !model.SafeRelative(f.Path) || f.Path == ".":
			return invalid("file %q is not a clean path of a file inside the target", f.Path)
		case n > 0 && f.Path <= i.Files[n-1].Path:
			return invalid("file %q is out of order or repeated", f.Path)
		case !sha256Text.MatchString(f.SHA256):
			return invalid("the digest of file %q is not a SHA-256 in lower case", f.Path)
		}
	}
	return nil
}

// checkPassed holds the list of passed places to the form of the files. A place that was used is
// named by the list of files or by its module, and never here.
func (i Inventory) checkPassed() error {
	if i.Passed != nil && len(i.Passed) == 0 {
		return invalid("the list of passed places is empty; it is absent when there is none")
	}
	used := map[string]bool{}
	for _, m := range i.Modules {
		used[m.Manifest] = true
	}
	for _, f := range i.Files {
		used[f.Path] = true
	}
	for n, p := range i.Passed {
		switch {
		case !model.SafeRelative(p.Path) || p.Path == ".":
			return invalid("passed place %q is not a clean path of a file inside the target", p.Path)
		case n > 0 && p.Path <= i.Passed[n-1].Path:
			return invalid("passed place %q is out of order or repeated", p.Path)
		case used[p.Path]:
			return invalid("passed place %q is also a file that was used", p.Path)
		case p.SHA256 != "" && !sha256Text.MatchString(p.SHA256):
			return invalid("the digest of passed place %q is not a SHA-256 in lower case", p.Path)
		case p.Reason == "" || utf8.RuneCountInString(p.Reason) > MaxReason:
			return invalid("the reason of passed place %q is empty or longer than %d characters", p.Path, MaxReason)
		case model.HasFilePath(p.Reason):
			return invalid("the reason of passed place %q holds a path of the machine", p.Path)
		}
	}
	return nil
}

func (m Module) check() error {
	if !model.SafeRelative(m.Path) {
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
		if model.HasFilePath(p.Missing) {
			return invalid("the missing document of package %s holds a path of the machine", p.ID())
		}
		ends[p.ID()] = true
	}
	for _, e := range m.Edges {
		if e.From == "" && e.To == "" {
			return invalid("an edge of module %q has two empty ends", m.Path)
		}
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
	if !model.SafeRelative(m.Manifest) || m.Manifest == "." {
		return invalid("manifest %q of module %q is not a clean path of a file inside the target", m.Manifest, m.Path)
	}
	if !sha256Text.MatchString(m.ManifestSHA256) {
		return invalid("the digest of manifest %q is not a SHA-256 in lower case", m.Manifest)
	}
	return nil
}

func order(a, b Package) int {
	return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Version, b.Version))
}
