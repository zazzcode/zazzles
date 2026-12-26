package maven

import (
	"bytes"
	"cmp"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"deps.dev/util/maven"

	"github.com/zazzcode/zazzles/audit/internal/mavenorder"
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
	facts      documentFacts // what the library's model does not keep of the document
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
	parsed    *Parsed                // the same for all resolutions of a project, or nil
	documents map[string][]byte      // every document that was asked for, nil when not held
	notFound  map[string]bool
	ownRanges map[string]bool // the names of the project for which a range was answered by its modules alone
}

func newSource(registry Registry, opts Options) *source {
	return &source{
		registry: registry, files: opts.Files, parsed: opts.Parsed, members: map[coordinates]string{}, poms: map[string]*pom{},
		fromFile: map[string]*pom{}, documents: map[string][]byte{}, notFound: map[string]bool{}, ownRanges: map[string]bool{},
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
	if p := s.parsed.get(name, data); p != nil {
		s.fromFile[name] = p
		return p, nil
	}
	text := readableBytes(data)
	project, err := checkDocument(text, true)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	p := &pom{path: name, parentPath: "../pom.xml", facts: factsOf(project)}
	if err := decode(plainBooleans(text, project), &p.project); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	// The library's model cannot tell no relativePath element, which means ../pom.xml, from an
	// empty one, which means the registry.
	if stated := project.all("parent", "relativePath"); len(stated) > 0 {
		p.parentPath = stated[0].text
	}
	s.parsed.put(name, data, p)
	s.fromFile[name] = p
	return p, nil
}

// The parts of the elements that the resolver reads, as Maven's model of a POM defines them.
var (
	projectParts = []string{"modelVersion", "parent", "groupId", "artifactId", "version", "packaging", "name", "description", "url",
		"inceptionYear", "organization", "licenses", "developers", "contributors", "mailingLists", "prerequisites", "modules", "scm",
		"issueManagement", "ciManagement", "distributionManagement", "properties", "dependencyManagement", "dependencies",
		"repositories", "pluginRepositories", "build", "reports", "reporting", "profiles"}
	profileParts = []string{"id", "activation", "build", "modules", "distributionManagement", "properties", "dependencyManagement",
		"dependencies", "repositories", "pluginRepositories", "reports", "reporting"}
	activationParts = []string{"activeByDefault", "jdk", "os", "property", "file"}
	dependencyParts = []string{"groupId", "artifactId", "version", "type", "classifier", "scope", "systemPath", "exclusions", "optional"}
	exclusionParts  = []string{"groupId", "artifactId"}
	parentParts     = []string{"groupId", "artifactId", "version", "relativePath"}
)

// checkDocument reads a POM as Maven's own reader does, and refuses what that reader refuses. The
// document must be one well-formed project to its end, and no element that the resolver reads may
// hold one of its parts twice. A file of the project is read strictly, as Maven reads it: such an
// element must then hold nothing that Maven's model does not know, so a dependency inside a
// dependency, as a missing end tag leaves it, or a misspelt element is refused and not passed over.
// What stands inside the other elements, such as build, is not checked.
func checkDocument(data []byte, own bool) (*element, error) {
	project, err := parseTree(data)
	if err != nil {
		return nil, err
	}
	checks := []error{
		checkParts(own, []*element{project}, projectParts),
		checkParts(own, project.all("parent"), parentParts),
		checkParts(own, project.all("profiles"), []string{"profile"}, "profile"),
		checkParts(own, project.all("profiles", "profile"), profileParts),
		checkParts(own, project.all("profiles", "profile", "activation"), activationParts),
	}
	for _, section := range append([]*element{project}, project.all("profiles", "profile")...) {
		lists := append(section.all("dependencies"), section.all("dependencyManagement", "dependencies")...)
		checks = append(checks, checkParts(own, section.all("dependencyManagement"), []string{"dependencies"}), checkDependencies(own, lists))
	}
	for _, err := range checks {
		if err != nil {
			return nil, err
		}
	}
	return project, nil
}

func checkDependencies(own bool, lists []*element) error {
	for _, list := range lists {
		if err := checkParts(own, []*element{list}, []string{"dependency"}, "dependency"); err != nil {
			return err
		}
		dependencies := list.all("dependency")
		if err := checkParts(own, dependencies, dependencyParts); err != nil {
			return err
		}
		for _, d := range dependencies {
			exclusions := d.all("exclusions")
			if err := checkParts(own, exclusions, []string{"exclusion"}, "exclusion"); err != nil {
				return err
			}
			for _, x := range exclusions {
				if err := checkParts(own, x.all("exclusion"), exclusionParts); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// checkParts refuses an element that holds one of these parts twice, unless it may repeat, and in
// a file of the project also one that holds anything else.
func checkParts(own bool, elements []*element, parts []string, repeating ...string) error {
	for _, e := range elements {
		if own && e.text != "" && len(e.children) > 0 {
			return fmt.Errorf("text stands between the elements of <%s>", e.name)
		}
		seen := map[string]bool{}
		for _, child := range e.children {
			known := slices.Contains(parts, child.name)
			switch {
			case !known && own:
				return fmt.Errorf("<%s> does not belong in <%s>", child.name, e.name)
			case own && child.attribute != "":
				return fmt.Errorf("<%s> has the attribute %s, which Maven does not know", child.name, child.attribute)
			case known && seen[child.name] && !slices.Contains(repeating, child.name):
				return fmt.Errorf("<%s> stands twice in one <%s>", child.name, e.name)
			}
			seen[child.name] = true
		}
	}
	return nil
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

// parentPlace returns the place of the target where a file looks for its parent, or "" when it
// names the registry or a place outside the target.
func (s *source) parentPlace(child *pom) string {
	if child.parentPath == "" {
		return ""
	}
	place := path.Join(path.Dir(child.path), child.parentPath)
	if place == ".." || strings.HasPrefix(place, "../") || path.IsAbs(place) {
		return ""
	}
	return place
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
	text := readableBytes(data)
	project, err := checkDocument(text, false)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	p := &pom{held: c, facts: factsOf(project)}
	if err := decode(plainBooleans(text, project), &p.project); err != nil {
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

// isMember reports whether a file of the project has these coordinates.
func (s *source) isMember(c coordinates) bool {
	_, ok := s.members[c]
	return ok
}

// versions returns the versions of a package: those of the members that have its name, or those
// that the registry lists. The registry is not asked for a name of the project.
func (s *source) versions(ctx context.Context, name string) ([]string, error) {
	var found []string
	for member := range s.members {
		if member.name() == name {
			found = append(found, member.version)
		}
	}
	if found != nil {
		// Maven would also look at the registry's list. A name of the project is never asked for.
		s.ownRanges[name] = true
		slices.Sort(found)
		return found, nil
	}
	listing, err := s.listing(ctx, name)
	if err != nil {
		return nil, err
	}
	for _, version := range listing.Versions {
		found = append(found, string(version))
	}
	return found, nil
}

// listing returns what the registry lists for a package.
func (s *source) listing(ctx context.Context, name string) (maven.Versioning, error) {
	list := metadataPath(name)
	var data []byte
	if list != "" {
		var err error
		if data, err = s.document(ctx, list); err != nil {
			return maven.Versioning{}, err
		}
	}
	if data == nil {
		return maven.Versioning{}, fmt.Errorf("the versions of %s were not found", name)
	}
	var metadata maven.Metadata
	if err := decode(data, &metadata); err != nil {
		return maven.Versioning{}, fmt.Errorf("%s: %w", list, err)
	}
	return metadata.Versioning, nil
}

// The words that Maven takes for "the newest version" and "the newest release" of a package.
const (
	latestVersion  = "LATEST"
	releaseVersion = "RELEASE"
)

// concreteVersion returns the version that coordinates name. For the two words above it is the one
// that the registry's list names, as Maven reads it; for a name of the project, the highest member.
func (s *source) concreteVersion(ctx context.Context, c coordinates) (string, error) {
	if c.version != latestVersion && c.version != releaseVersion {
		return c.version, nil
	}
	if s.hasMemberNamed(c.name()) {
		versions, _ := s.versions(ctx, c.name())
		return slices.MaxFunc(versions, mavenorder.Compare), nil
	}
	listing, err := s.listing(ctx, c.name())
	if err != nil {
		return "", err
	}
	named := string(listing.Release)
	if c.version == latestVersion {
		named = cmp.Or(string(listing.Latest), named)
	}
	if named == "" {
		return "", fmt.Errorf("the registry names no %s version of %s", c.version, c.name())
	}
	return named, nil
}

func (s *source) hasMemberNamed(name string) bool {
	for member := range s.members {
		if member.name() == name {
			return true
		}
	}
	return false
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

// decode reads XML as leniently as Maven reads the POMs of others.
func decode(data []byte, into any) error {
	decoder := newDecoder(data)
	decoder.Strict = false
	return decoder.Decode(into)
}

// newDecoder reads any character set. Coordinates and versions are ASCII, so a byte that is not
// UTF-8 stands in a text that nobody reads here, such as a person's name in a Latin-1 file. It is
// replaced by one other byte, so an offset of the decoder is an offset of the file.
func newDecoder(data []byte) *xml.Decoder {
	decoder := xml.NewDecoder(bytes.NewReader(readableBytes(data)))
	decoder.Entity = xml.HTMLEntity
	decoder.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	return decoder
}

func readableBytes(data []byte) []byte {
	if inUTF16(data) {
		return fromUTF16(data)
	}
	if utf8.Valid(data) {
		return data
	}
	result := bytes.Clone(data)
	for at := 0; at < len(result); {
		r, size := utf8.DecodeRune(result[at:])
		if r == utf8.RuneError && size == 1 {
			result[at] = '?'
		}
		at += size
	}
	return result
}

// plainBooleans returns the document with every yes-or-no text that the library's model refuses
// made empty. Maven reads any text but "true" as false, and an empty one is false for the library
// in the elements that the resolver reads.
func plainBooleans(data []byte, project *element) []byte {
	var refused []*element
	var find func(e *element)
	find = func(e *element) {
		switch e.name {
		case "optional", "activeByDefault", "enabled", "inherited":
			if text := strings.ToLower(e.text); text != "" && text != "true" && text != "false" && !holdsProperty(text) && len(e.children) == 0 {
				refused = append(refused, e)
			}
		}
		for _, child := range e.children {
			find(child)
		}
	}
	find(project)
	if refused == nil {
		return data
	}
	plain := bytes.Clone(data)
	for _, e := range refused {
		for i := e.inner; i < e.closing; i++ {
			plain[i] = ' '
		}
	}
	return plain
}

// utf8Mark is the byte order mark that some editors write before a UTF-8 text. Maven passes over it.
var utf8Mark = []byte{0xEF, 0xBB, 0xBF}

// inUTF16 reports whether a document is written in UTF-16: by its byte order mark, or by a first
// "<" of two bytes.
func inUTF16(data []byte) bool {
	return bytes.HasPrefix(data, []byte{0xFF, 0xFE}) || bytes.HasPrefix(data, []byte{0xFE, 0xFF}) ||
		bytes.HasPrefix(data, []byte{'<', 0}) || bytes.HasPrefix(data, []byte{0, '<'})
}

// fromUTF16 returns a UTF-16 document in UTF-8, without its mark. The places of its bytes change,
// so such a file is read and never changed.
func fromUTF16(data []byte) []byte {
	bigEnd := data[0] == 0xFE || data[0] == 0
	units := make([]uint16, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		first, second := uint16(data[i]), uint16(data[i+1])
		if bigEnd {
			first, second = second, first
		}
		units = append(units, second<<8|first)
	}
	if len(units) > 0 && units[0] == 0xFEFF {
		units = units[1:]
	}
	return []byte(string(utf16.Decode(units)))
}
