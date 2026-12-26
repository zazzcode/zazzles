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
	// unread names what a file of the target holds that looks like a declaration and was not read
	// as one, each with its line.
	unread []string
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
	registry Registry
	files    map[string][]byte
	members  map[coordinates]string // the path of each member
	// unnamed holds, while the coordinates of the members are read, the paths of those that are
	// not read yet, by the artifactId that their file writes.
	unnamed   map[string][]string
	poms      map[string]*pom   // by document path
	fromFile  map[string]*pom   // by target path
	parsed    *Parsed           // the same for all resolutions of a project, or nil
	documents map[string][]byte // every document that was asked for, nil when not held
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
	text := decodedBytes(data)
	project, err := parseTree(text)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	p := &pom{path: name, parentPath: "../pom.xml", facts: factsOf(project), unread: unreadDeclarations(text, project)}
	if err := decode(forLibrary(text, project), &p.project); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	addPrefixedProperties(&p.project, project)
	// The library's model cannot tell no relativePath element, which means ../pom.xml, from an
	// empty one, which means the registry.
	if stated := project.all("parent", "relativePath"); len(stated) > 0 {
		// Maven reads a path with the separator of either system.
		p.parentPath = strings.ReplaceAll(stated[len(stated)-1].text, `\`, "/")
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

// packageDocument reads the POM of a package and refuses what Maven's reader of such a POM is
// known to refuse: a document that is not one well-formed element, and an element that the
// resolver reads with one of its parts twice. The root may have any name, as for Maven. What
// stands inside the other elements, such as build, is not checked.
func packageDocument(data []byte) (*element, error) {
	document, err := parseDocument(data)
	if err != nil {
		return nil, err
	}
	project := document.children[0]
	checks := []error{
		checkParts([]*element{project}, projectParts),
		checkParts(project.all("parent"), parentParts),
		checkParts(project.all("profiles", "profile"), profileParts),
		checkParts(project.all("profiles", "profile", "activation"), activationParts),
	}
	for _, section := range append([]*element{project}, project.all("profiles", "profile")...) {
		lists := append(section.all("dependencies"), section.all("dependencyManagement", "dependencies")...)
		checks = append(checks, checkParts(section.all("dependencyManagement"), []string{"dependencies"}), checkDependencies(lists))
	}
	for _, err := range checks {
		if err != nil {
			return nil, err
		}
	}
	return project, nil
}

func checkDependencies(lists []*element) error {
	for _, list := range lists {
		dependencies := list.all("dependency")
		if err := checkParts(dependencies, dependencyParts); err != nil {
			return err
		}
		for _, d := range dependencies {
			for _, x := range d.all("exclusions") {
				if err := checkParts(x.all("exclusion"), exclusionParts); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// checkParts refuses an element that holds one of these parts twice. The parts of a list, such as
// the dependencies of a list or the profiles of a POM, are not among them: they repeat.
func checkParts(elements []*element, parts []string) error {
	for _, e := range elements {
		seen := map[string]bool{}
		for _, child := range e.children {
			if seen[child.name] && slices.Contains(parts, child.name) {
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
	// Maven reads a path with the separator of either system.
	return strings.ReplaceAll(strings.TrimSpace(*file.RelativePath), `\`, "/"), nil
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
	text := decodedBytes(data)
	project, err := packageDocument(text)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	p := &pom{held: c, facts: factsOf(project)}
	if err := decode(forLibrary(text, project), &p.project); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	addPrefixedProperties(&p.project, project)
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
// that the registry lists. The registry is not asked for the list of a name of the project. It is
// asked for another version of such a name than the members have, by its exact coordinates: a
// library can need an older release of itself.
func (s *source) versions(ctx context.Context, name string) ([]string, error) {
	var found []string
	for member := range s.members {
		if member.name() == name {
			found = append(found, member.version)
		}
	}
	if found != nil {
		// Maven would also look at the registry's list. The list of a name of the project is not asked for.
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

// newDecoder reads a text that decodedBytes or forEditing returned. In a text that is UTF-8, a
// character that XML does not allow stands in a text that the resolver does not compare with
// anything else. It is replaced by one "?" for each of its bytes, so an offset of the decoder is
// an offset of the file.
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
	var result []byte
	for at := 0; at < len(data); {
		r, size := utf8.DecodeRune(data[at:])
		if r == utf8.RuneError && size == 1 || !xmlCharacter(r) {
			if result == nil {
				result = bytes.Clone(data)
			}
			for i := range size {
				result[at+i] = '?'
			}
		}
		at += size
	}
	if result == nil {
		return data
	}
	return result
}

// decodedBytes returns a document in UTF-8 for reading. A text that is UTF-8 is read as it is,
// whatever it declares, and one in UTF-16 is decoded. Any other text is read byte by byte: see
// fromBytes.
func decodedBytes(data []byte) []byte {
	if inUTF16(data) || utf8.Valid(data) {
		return readableBytes(data)
	}
	return fromBytes(data)
}

// standIn is the first of the 256 letters that stand for the bytes that are no letters.
const standIn = 0x4E00

// fromBytes reads a document that is neither UTF-8 nor UTF-16. Each byte is the character with
// its number, as in ISO-8859-1. A byte that is no letter there, so that no XML name can hold it,
// gets a letter of its own: the reader refuses a name with the sign that such a byte is in
// ISO-8859-1, and in windows-1252 or ISO-8859-15 the same byte is a letter. So two different
// bytes are never the same character, a name stays a name, and toBytes gives every byte back.
//
// No table of encodings is needed, and the encoding that the document declares is not read:
// ASCII is the same in all of them, and what a name or a value holds beside ASCII is only ever
// compared with another text of the project.
func fromBytes(data []byte) []byte {
	decoded := make([]byte, 0, len(data)+len(data)/8)
	for _, b := range data {
		r := rune(b)
		if !latinLetterOrASCII(b) {
			r += standIn
		}
		decoded = utf8.AppendRune(decoded, r)
	}
	return decoded
}

// latinLetterOrASCII reports whether a byte is read as the character with its number: a
// character of ASCII, or a letter of ISO-8859-1.
func latinLetterOrASCII(b byte) bool {
	return b < 0x80 || b >= 0xC0 && b != 0xD7 && b != 0xF7
}

// toBytes is the way back from fromBytes. A text that the editor wrote into the document is
// ASCII; a character that no byte stands for is an error.
func toBytes(text []byte) ([]byte, error) {
	data := make([]byte, 0, len(text))
	for _, r := range string(text) {
		switch {
		case r >= standIn && r < standIn+0x100 && !latinLetterOrASCII(byte(r-standIn)):
			data = append(data, byte(r-standIn))
		case r < 0x100 && latinLetterOrASCII(byte(r)):
			data = append(data, byte(r))
		default:
			return nil, fmt.Errorf("the character %q cannot be written in the encoding of the file", r)
		}
	}
	return data, nil
}

// forEditing returns the text of a file of the project as the editor reads it: the text that the
// resolver reads, so that both find the same names. For a file in UTF-8 it has the bytes of the
// file at their places. written gives the bytes of the file for a text that was changed.
func forEditing(data []byte) (text []byte, written func([]byte) ([]byte, error), err error) {
	switch {
	case inUTF16(data):
		return nil, nil, errors.New("the file is written in UTF-16, which Audit reads and does not change")
	case utf8.Valid(data):
		return data, func(text []byte) ([]byte, error) { return text, nil }, nil
	}
	return fromBytes(data), toBytes, nil
}

// xmlCharacter reports whether XML allows a character. Maven's reader takes the others as they
// are, and Go's refuses them; they stand in texts that nobody reads here.
func xmlCharacter(r rune) bool {
	return r == '\t' || r == '\n' || r == '\r' || r >= 0x20 && r <= 0xD7FF || r >= 0xE000 && r <= 0xFFFD || r >= 0x10000
}

// forLibrary returns the document as the library's model may read it. The library reads two
// things otherwise than Maven, and both are made empty here, at their own places, so that the
// offsets of the document stay:
//
//   - a yes-or-no text that the library refuses. Maven reads any text but "true" as false, and an
//     empty one is false for the library in the elements that the resolver reads;
//   - an element that is written with a prefix. The library takes <z:version> for <version>; for
//     Maven it is an element that it does not know, and it passes over it with all that it holds.
func forLibrary(data []byte, project *element) []byte {
	type span struct{ from, to int }
	var empty []span
	var find func(e *element)
	find = func(e *element) {
		if e.prefixed() && e != project {
			empty = append(empty, span{e.start, e.end})
			return
		}
		switch e.name {
		case "optional", "activeByDefault", "enabled", "inherited":
			if text := strings.ToLower(e.text); text != "" && text != "true" && text != "false" && !holdsProperty(text) && len(e.children) == 0 {
				empty = append(empty, span{e.inner, e.closing})
			}
		}
		for _, child := range e.children {
			find(child)
		}
	}
	find(project)
	if empty == nil {
		return data
	}
	plain := bytes.Clone(data)
	for _, s := range empty {
		for i := s.from; i < s.to; i++ {
			plain[i] = ' '
		}
	}
	return plain
}

// addPrefixedProperties gives the model the properties that are written with a prefix. Inside
// properties every element is a property, and Maven, which knows no name spaces, takes the name
// as it is written: <a:b>1</a:b> sets a:b.
func addPrefixedProperties(model *maven.Project, project *element) {
	add := func(into *maven.Properties, sections []*element) {
		for _, section := range sections {
			for _, e := range section.children {
				if e.prefixed() && len(e.children) == 0 {
					into.Properties = append(into.Properties, maven.Property{Name: e.name, Value: e.text})
				}
			}
		}
	}
	add(&model.Properties, project.all("properties"))
	for i, profile := range project.all("profiles", "profile") {
		if i < len(model.Profiles) {
			add(&model.Profiles[i].Properties, profile.all("properties"))
		}
	}
}

// unreadDeclarations names what a file of the project holds that looks like a declaration and
// that the reader did not read as one. Nothing disappears: a file that Maven would refuse is read
// on, and a dependency in a misspelt list, in a wrong place or inside another one must not make
// the project look smaller without a word. Two rules name them, by what the reader reads:
//
//   - an element called dependency or parent, in any case of its letters and with any prefix,
//     that the reader does not read: a dependency outside the lists of dependencies that the
//     reader reads, and a parent that is not the one of the project;
//   - an element in such a list that is no dependency, and a part that a dependency of such a
//     list writes twice: the reader takes the last one, and Maven refuses the file.
//
// Nothing is looked for where Maven's model has no declarations of the project: inside a plugin,
// whose dependencies are its own, inside the elements whose content the model keeps as it is
// written, and in a property, which is a name that somebody chose.
func unreadDeclarations(data []byte, project *element) []string {
	read := map[*element]bool{} // the lists that the reader reads
	for _, section := range append([]*element{project}, project.all("profiles", "profile")...) {
		for _, list := range append(section.all("dependencies"), section.all("dependencyManagement", "dependencies")...) {
			read[list] = true
		}
	}
	var found []string
	name := func(e *element, text string) {
		found = append(found, fmt.Sprintf("line %d: %s", 1+bytes.Count(data[:e.start], []byte("\n")), text))
	}
	var walk func(e, parent *element)
	walk = func(e, parent *element) {
		switch {
		case read[parent] && e.name != "dependency":
			name(e, fmt.Sprintf("<%s> stands in a list of dependencies and is no dependency", e.name))
		case read[parent]:
			seen := map[string]bool{}
			for _, part := range e.children {
				if seen[part.name] && slices.Contains(dependencyParts, part.name) {
					name(e, fmt.Sprintf("the dependency writes <%s> twice, and the last one is read", part.name))
				}
				seen[part.name] = true
			}
		case e.called("dependency") && parent != nil:
			name(e, fmt.Sprintf("<%s> in <%s> is no declaration that is read", e.name, parent.name))
		case e.called("parent") && parent != nil && e != project.child("parent"):
			name(e, fmt.Sprintf("<%s> in <%s> is no parent that is read", e.name, parent.name))
		}
		if e.name == "plugin" || slices.Contains(freeForm, e.name) {
			return
		}
		for _, child := range e.children {
			// In properties, an element with a text and no element is a property, whatever its name.
			if e.name != "properties" || len(child.children) > 0 {
				walk(child, e)
			}
		}
	}
	walk(project, nil)
	return found
}

// freeForm are the elements whose content Maven's model keeps as it is written, without a
// meaning of its own: the configuration of a plugin, of an execution, of a report or of a
// notifier, and the reports and the goals of the old model. An element in them is a name that
// somebody chose, and no declaration.
var freeForm = []string{"configuration", "reports", "goals"}

// called reports whether an element has a name in any case of its letters, with or without a
// prefix.
func (e *element) called(name string) bool {
	return strings.EqualFold(e.name[strings.LastIndex(e.name, ":")+1:], name)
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
