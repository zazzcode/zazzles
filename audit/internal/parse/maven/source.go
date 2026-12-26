package maven

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	"deps.dev/util/maven"
)

const (
	maxDocuments = 5000
	maxParents   = 100
)

var errTooLarge = errors.New("the document is larger than 8 MiB")

// coordinates name one version of a package.
type coordinates struct{ group, artifact, version string }

func coordinatesOf(key maven.ProjectKey) coordinates {
	return coordinates{string(key.GroupID), string(key.ArtifactID), string(key.Version)}
}

func (c coordinates) name() string   { return c.group + ":" + c.artifact }
func (c coordinates) String() string { return c.name() + ":" + c.version }

// document is the path of the package's POM below the registry root, or "" when the coordinates
// cannot name a document. They come from files that Audit does not trust.
func (c coordinates) document() string {
	return registryPath(strings.ReplaceAll(c.group, ".", "/"), c.artifact, c.version, c.artifact+"-"+c.version+".pom")
}

// metadataPath is the path of the document that lists the versions of a package, or "".
func metadataPath(name string) string {
	group, artifact, _ := strings.Cut(name, ":")
	return registryPath(strings.ReplaceAll(group, ".", "/"), artifact, "maven-metadata.xml")
}

func registryPath(parts ...string) string {
	joined := strings.Join(parts, "/")
	for segment := range strings.SplitSeq(joined, "/") {
		if segment == "" || segment == "." || segment == ".." || strings.ContainsFunc(segment, unusableInPath) {
			return ""
		}
	}
	return joined
}

func unusableInPath(r rune) bool {
	return r <= ' ' || r > '~' || strings.ContainsRune(`\:*?"<>|#%${}[](),`, r)
}

// notHeld says that neither the project nor the registry has the POM of these coordinates.
type notHeld struct{ coordinates coordinates }

func (e *notHeld) Error() string { return e.coordinates.String() + " was not found" }

// pom is one parsed POM, before anything is merged into it. It is shared and never changed.
type pom struct {
	project maven.Project
	// path is the target-relative path of a file of the target. It is empty for a document of the
	// registry, which held names.
	path string
	held coordinates
	// parentPath is where a file of the target looks for its parent, or "" for the registry only.
	parentPath string
}

func (p *pom) inTarget() bool { return p.path != "" }

func (p *pom) String() string {
	if p.inTarget() {
		return p.path
	}
	return p.held.String()
}

// source hands out POMs: files of the target by their path, and members of the project and
// documents of the registry by their coordinates. It parses each once and keeps the bounds.
type source struct {
	registry  Registry
	files     map[string][]byte
	members   map[coordinates]string // the path of each member
	poms      map[string]*pom        // by document path
	fromFile  map[string]*pom        // by target path
	documents map[string][]byte      // every document that was asked for, nil when not held
	notFound  map[string]bool
}

func newSource(registry Registry, files map[string][]byte) *source {
	return &source{
		registry: registry, files: files, members: map[coordinates]string{}, poms: map[string]*pom{},
		fromFile: map[string]*pom{}, documents: map[string][]byte{}, notFound: map[string]bool{},
	}
}

// file returns a file of the target.
func (s *source) file(name string) (*pom, error) {
	if p := s.fromFile[name]; p != nil {
		return p, nil
	}
	data, ok := s.files[name]
	if !ok {
		return nil, fmt.Errorf("%s is not among the files of the target", name)
	}
	if len(data) > maxDocumentSize {
		return nil, &Unreadable{Path: name, Err: errTooLarge}
	}
	p := &pom{path: name}
	if err := decode(data, &p.project); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	var err error
	if p.parentPath, err = parentPath(data); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	s.fromFile[name] = p
	return p, nil
}

// parentPath reads what the library's model cannot tell apart: no relativePath element, which
// means ../pom.xml, and an empty one, which means the registry.
func parentPath(data []byte) (string, error) {
	var file struct {
		RelativePath *string `xml:"parent>relativePath"`
	}
	if err := decode(data, &file); err != nil {
		return "", err
	}
	if file.RelativePath == nil {
		return "../pom.xml", nil
	}
	return strings.TrimSpace(*file.RelativePath), nil
}

// fileAt returns the file that a parent's path names, seen from the child. A path that names a
// directory means the pom.xml in it. It returns nil when the target has no such file.
func (s *source) fileAt(child *pom) (*pom, error) {
	if child.parentPath == "" {
		return nil, nil
	}
	named := path.Join(path.Dir(child.path), child.parentPath)
	for _, candidate := range []string{named, path.Join(named, "pom.xml")} {
		if _, ok := s.files[candidate]; ok {
			return s.file(candidate)
		}
	}
	return nil, nil
}

// at returns the POM of these coordinates: a member of the project first, as Maven does, then a
// document of the registry. The error is a *notHeld when there is none.
func (s *source) at(ctx context.Context, c coordinates) (*pom, error) {
	if member, ok := s.members[c]; ok {
		return s.file(member)
	}
	name := c.document()
	if name == "" {
		return nil, &notHeld{c}
	}
	if p := s.poms[name]; p != nil {
		return p, nil
	}
	data, err := s.document(ctx, name)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, &notHeld{c}
	}
	p := &pom{held: c}
	if err := decode(data, &p.project); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	s.poms[name] = p
	return p, nil
}

// known returns a POM that at has returned before, or nil.
func (s *source) known(c coordinates) *pom {
	if member, ok := s.members[c]; ok {
		return s.fromFile[member]
	}
	return s.poms[c.document()]
}

// versions returns the versions of a package: those of the members that have its name, or those
// that the registry lists.
func (s *source) versions(ctx context.Context, name string) ([]string, error) {
	var found []string
	for member := range s.members {
		if member.name() == name {
			found = append(found, member.version)
		}
	}
	if found != nil {
		return found, nil
	}
	list := metadataPath(name)
	var data []byte
	if list != "" {
		var err error
		if data, err = s.document(ctx, list); err != nil {
			return nil, err
		}
	}
	if data == nil {
		return nil, fmt.Errorf("the versions of %s were not found", name)
	}
	var metadata maven.Metadata
	if err := decode(data, &metadata); err != nil {
		return nil, fmt.Errorf("%s: %w", list, err)
	}
	for _, version := range metadata.Versioning.Versions {
		found = append(found, string(version))
	}
	return found, nil
}

// document asks the registry once for a document. It returns nil for one that is not held.
func (s *source) document(ctx context.Context, name string) ([]byte, error) {
	if data, asked := s.documents[name]; asked {
		return data, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, &Unreadable{Path: name, Err: err}
	}
	if len(s.documents) >= maxDocuments {
		return nil, &Unreadable{Bound: fmt.Sprintf("a resolution reads at most %d documents", maxDocuments)}
	}
	data, found, err := s.registry.Document(ctx, name)
	switch {
	case err != nil:
		return nil, &Unreadable{Path: name, Err: err}
	case len(data) > maxDocumentSize:
		return nil, &Unreadable{Path: name, Err: errTooLarge}
	case !found:
		data = nil
		s.notFound[name] = true
	case data == nil:
		data = []byte{}
	}
	s.documents[name] = data
	return data, nil
}

// decode reads XML as leniently as Maven reads the POMs of others. Coordinates and versions are
// ASCII, so a byte that is not UTF-8 stands in a text that nobody reads here, such as a person's
// name in a Latin-1 file. It is replaced, whatever character set the file declares.
func decode(data []byte, into any) error {
	decoder := xml.NewDecoder(bytes.NewReader(bytes.ToValidUTF8(data, []byte("?"))))
	decoder.Strict = false
	decoder.Entity = xml.HTMLEntity
	decoder.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	return decoder.Decode(into)
}
