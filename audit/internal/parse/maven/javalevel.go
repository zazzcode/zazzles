package maven

import (
	"bytes"
	"context"
	"path"
	"slices"
	"strings"

	"deps.dev/util/maven"
)

// JavaLevel is the Java level that the code of a POM file is built for, at the place that writes
// it. Text is the value after its properties are replaced, empty when the place is not a level: a
// parent that was not read, or a profile that takes the level away.
type JavaLevel struct {
	File  string // the file of the target that writes the value, or that names the parent which does
	Line  int
	Field string
	Text  string
	// FromRegistry says that a parent outside the target writes the value.
	FromRegistry bool
	// Open says why Text does not decide the level, "" when it does.
	Open string
}

const (
	parentNotRead     = "parent_not_read"    // a parent that was not read can set another level
	settingNotModeled = "unsupported_syntax" // see notModeled and levelReader.other
)

// maxUnjudged bounds the answers that one POM needs. keycloak-parent, a large public parent, has 16
// such profiles; this is twice that.
const maxUnjudged = 32

// alwaysMet is a condition that judge answers with met: a build is given no property of this name.
var alwaysMet = maven.Activation{Property: maven.ActivationProperty{Name: "!zazzles.off"}}

// Held answers from the documents that h has read. It sends no request, also when h is nil.
func (h *HTTPRegistry) Held() Registry { return heldRegistry{h} }

type heldRegistry struct{ from *HTTPRegistry }

func (h heldRegistry) Document(_ context.Context, path string) ([]byte, bool, error) {
	if h.from == nil {
		return nil, false, errNotSaved
	}
	h.from.mu.Lock()
	defer h.from.mu.Unlock()
	data, read := h.from.read[path]
	switch {
	case !read:
		return nil, false, errNotSaved
	case data == nil:
		return nil, false, nil
	}
	return *data, true, nil
}

// JavaLevelOf reads the Java level of a POM file with its parents: the release, target and source
// of the compiler plugin, each before the property that Maven reads for it. The first of them that
// is set decides. It reports false when nothing states a level, and for a POM with packaging pom,
// which compiles no code: a module that inherits its level names it.
func JavaLevelOf(ctx context.Context, registry Registry, file string, opts Options) (JavaLevel, bool) {
	r := newReader(newSource(registry, opts))
	// A parent that is a member is found by its path too, so an error here ends nothing.
	_ = r.findMembers(ctx, opts.Members)
	p, err := r.source.file(file)
	if err != nil || p.project.Packaging == "pom" {
		return JavaLevel{}, false
	}
	line, parentErr := r.line(ctx, p)
	if line == nil {
		line = []*pom{p}
	}
	l := newLevelReader(r, line)
	s, found, err := l.answer()
	if err != nil {
		return JavaLevel{}, false
	}
	if parentErr != nil {
		if last := l.line[len(l.line)-1]; !found {
			s = stated{pom: last, field: "parent", element: l.tree(last).child("parent")}
		}
		s.open, found = parentNotRead, true
	} else if s.open == "" {
		if other, differs := l.other(s, found); differs {
			s, found = other, true
			s.open = settingNotModeled
		}
	}
	if !found {
		return JavaLevel{}, false
	}
	return l.at(file, s), true
}

// stated is one place that states a level: the element, its text and the text's value.
type stated struct {
	pom                *pom
	element            *element
	field, text, value string
	open               string // why the value does not decide the level, "" when it does
}

type levelReader struct {
	reader    *reader
	line      []*pom // copies: other changes the conditions of their profiles
	trees     map[*pom]*element
	texts     map[*pom][]byte
	m         *model
	compilers []compiler
}

// newLevelReader copies a line of POMs without its dependencies, which decide no level.
func newLevelReader(r *reader, line []*pom) levelReader {
	l := levelReader{reader: r, trees: map[*pom]*element{}, texts: map[*pom][]byte{}}
	for _, p := range line {
		own := *p
		own.project.Dependencies, own.project.DependencyManagement = nil, maven.DependencyManagement{}
		own.project.Profiles = slices.Clone(p.project.Profiles)
		for i := range own.project.Profiles {
			profile := &own.project.Profiles[i]
			profile.Dependencies, profile.DependencyManagement = nil, maven.DependencyManagement{}
		}
		l.line = append(l.line, &own)
	}
	return l
}

// answer works out the level with the conditions that the profiles of the line have now.
func (l levelReader) answer() (stated, bool, error) {
	m, err := l.reader.mergeLine(l.line[0], l.line, "")
	if err != nil {
		return stated{}, false, err
	}
	l.m = m
	l.compilers = l.findCompilers()
	if s, found := l.notModeled(); found {
		s.open, s.value = settingNotModeled, strings.TrimSpace(m.text(s.text))
		return s, true, nil
	}
	s, found := l.first()
	if found {
		s = l.follow(s)
	}
	return s, found, nil
}

// other works out the level once more for each profile whose condition the files do not answer, with
// that profile on, and returns the place of the first answer that is not the given one. An answer
// without a place, and a profile that is one too many, are named by the profile itself.
func (l levelReader) other(level stated, found bool) (stated, bool) {
	tried := 0
	for _, p := range l.line {
		for i, judged := range judgeProfiles(p.project.Profiles, "") {
			if judged.verdict != noJavaLevel && judged.verdict != notRead {
				continue
			}
			place := stated{pom: p, field: "profiles.profile"}
			if written := l.tree(p).all("profiles", "profile"); i < len(written) {
				place.element = written[i]
			}
			if tried++; tried > maxUnjudged {
				return place, true
			}
			profile := &p.project.Profiles[i]
			profile.Activation = alwaysMet
			s, ok, err := l.answer()
			profile.Activation = judged.profile.Activation
			switch {
			case err != nil, found && !ok:
				return place, true
			case ok && (s.open != "" || !sameLevel(s.value, level.value)):
				return s, true
			}
		}
	}
	return stated{}, false
}

// sameLevel reports whether two texts name one Java line, as 1.8 and 8 do. A text that names none is
// equal only to itself.
func sameLevel(a, b string) bool {
	line := javaFeature(a)
	return a == b || line != "" && line == javaFeature(b)
}

// tree returns the elements of a POM of the line. It was parsed before, so it parses again.
func (l levelReader) tree(p *pom) *element {
	if tree := l.trees[p]; tree != nil {
		return tree
	}
	data := l.reader.source.documents[p.held.document()]
	if p.inTarget() {
		data = l.reader.source.files[p.path]
	}
	text := decodedBytes(data)
	tree := &element{}
	if document, err := parseDocument(text); err == nil {
		tree = document.children[0]
	}
	l.trees[p], l.texts[p] = tree, text
	return tree
}

const compilerPlugin = "maven-compiler-plugin"

// first is the setting that decides the level.
func (l levelReader) first() (stated, bool) {
	for _, part := range levelParts {
		if s, ok := l.configured(part); ok {
			return s, true
		}
		if s, ok := l.property("maven.compiler." + part); ok {
			return s, true
		}
	}
	return stated{}, false
}

var levelParts = []string{"release", "target", "source"}

// compiler is one place that configures the compiler plugin.
type compiler struct {
	pom     *pom
	element *element
	field   string
}

func (c compiler) states(element *element, field string) stated {
	return stated{pom: c.pom, element: element, text: element.text, field: c.field + "." + field}
}

// level finds a level that the plugin states in its configuration.
func (c compiler) level() (stated, bool) { return c.levelAt("") }

// executionLevel finds a level that an execution of the plugin states.
func (c compiler) executionLevel() (stated, bool) {
	return c.levelAt("executions.", "executions", "execution")
}

func (c compiler) levelAt(field string, at ...string) (stated, bool) {
	for _, holder := range c.element.all(at...) {
		for _, part := range levelParts {
			for _, setting := range holder.all("configuration", part) {
				if setting.text != "" {
					return c.states(setting, field+part), true
				}
			}
		}
	}
	return stated{}, false
}

var compilerPlaces = [][]string{{"build", "plugins", "plugin"}, {"build", "pluginManagement", "plugins", "plugin"}}

// compilersIn lists the compiler plugin of a POM or of a profile in one of the compilerPlaces.
func compilersIn(p *pom, section *element, place []string) []compiler {
	var found []compiler
	for _, plugin := range section.all(place...) {
		if plugin.childText("artifactId") == compilerPlugin {
			found = append(found, compiler{p, plugin, strings.Join(place[:len(place)-1], ".") + "." + compilerPlugin})
		}
	}
	return found
}

// findCompilers lists the places of the compiler plugin, the nearest POM first and an active profile
// before the main part. As in Maven, the plugins of every POM go before the plugin management of
// any.
func (l levelReader) findCompilers() []compiler {
	var found []compiler
	for _, place := range compilerPlaces {
		for _, layer := range l.m.layers {
			for _, section := range l.sections(layer) {
				found = append(found, compilersIn(layer.pom, section, place)...)
			}
		}
	}
	return found
}

// sections lists the parts of a POM that are in force: the last active profile first, the main part
// last.
func (l levelReader) sections(of layer) []*element {
	project := l.tree(of.pom)
	sections := []*element{project}
	for i, profile := range project.all("profiles", "profile") {
		if i < len(of.profiles) && of.profiles[i].active {
			sections = append(sections, profile)
		}
	}
	slices.Reverse(sections)
	return sections
}

// notModeled finds a setting that can decide the level by rules of Maven that are not followed
// here: a level inside an execution, or a level of a plugin that its modules may not inherit.
func (l levelReader) notModeled() (stated, bool) {
	for _, c := range l.compilers {
		if s, ok := c.executionLevel(); ok {
			return s, true
		}
		_, states := c.level()
		if inherited := c.element.child("inherited"); states && inherited != nil && inherited.text != "" && inherited.text != "true" {
			return c.states(inherited, "inherited"), true
		}
	}
	return stated{}, false
}

// configured finds a setting in the plugin's own configuration.
func (l levelReader) configured(part string) (stated, bool) {
	for _, c := range l.compilers {
		for _, setting := range slices.Backward(c.element.all("configuration", part)) {
			if setting.text != "" {
				return c.states(setting, part), true
			}
		}
	}
	return stated{}, false
}

func (l levelReader) property(name string) (stated, bool) {
	defined, ok := l.m.defines(name)
	if !ok || defined.text == "" {
		return stated{}, false
	}
	s := stated{pom: defined.pom, field: "properties." + name, text: defined.text}
	for _, layer := range l.m.layers {
		if layer.pom != defined.pom {
			continue
		}
		for _, section := range l.sections(layer) {
			if places := section.all("properties", name); len(places) > 0 {
				s.element = places[len(places)-1]
				break
			}
		}
	}
	return s, true
}

// follow goes from a text that is one property to the place that writes its value.
func (l levelReader) follow(s stated) stated {
	value := strings.TrimSpace(l.m.text(s.text))
	for seen := map[string]bool{}; ; {
		name, single := oneProperty(s.text)
		next, ok := l.property(name)
		if !single || seen[name] || !ok {
			s.value = value
			return s
		}
		seen[name] = true
		s = next
	}
}

// at names the place in the target: the element itself, or, for a document of the registry, the
// parent of the last file of the target before it.
func (l levelReader) at(file string, s stated) JavaLevel {
	level := JavaLevel{File: file, Field: s.field, Text: s.value, Open: s.open}
	from, place := s.pom, s.element
	if !from.inTarget() {
		level.FromRegistry = true
		level.Field += " of " + from.held.String()
		for _, p := range l.line {
			if p.inTarget() {
				from = p
			}
		}
		place = l.tree(from).child("parent")
	}
	if from.inTarget() {
		level.File = path.Clean(from.path)
	}
	if place != nil {
		level.Line = 1 + bytes.Count(l.texts[from][:place.start], []byte("\n"))
	}
	return level
}
