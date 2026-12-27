package maven

import (
	"bytes"
	"context"
	"path"
	"slices"
	"strings"
)

// JavaLevel is the Java level that the code of a POM file is built for, at the place that writes
// it. Text is the value after its properties are replaced, empty when only an unread parent can
// state one.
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
	settingNotModeled = "unsupported_syntax" // an execution of the plugin sets it, or a plugin is not inherited
)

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
	m, err := r.mergeLine(p, line, "")
	if err != nil {
		return JavaLevel{}, false
	}
	l := levelReader{m: m, trees: map[*pom]*element{}, texts: map[*pom][]byte{}, source: r.source}
	l.compilers = l.findCompilers()
	open := ""
	s, found := l.notModeled()
	if found {
		open, s.value = settingNotModeled, strings.TrimSpace(m.text(s.text))
	} else if s, found = l.first(); found {
		s = l.follow(s)
	}
	if parentErr != nil {
		open = parentNotRead
		if last := line[len(line)-1]; !found {
			s = stated{pom: last, field: "parent", element: l.tree(last).child("parent")}
		}
	} else if !found {
		return JavaLevel{}, false
	}
	level := l.at(file, s)
	level.Open = open
	return level, true
}

// stated is one place that states a level: the element, its text and the text's value.
type stated struct {
	pom                *pom
	element            *element
	field, text, value string
}

type levelReader struct {
	m         *model
	source    *source
	trees     map[*pom]*element
	texts     map[*pom][]byte
	compilers []compiler
}

// tree returns the elements of a POM of the line. It was parsed before, so it parses again.
func (l levelReader) tree(p *pom) *element {
	if tree := l.trees[p]; tree != nil {
		return tree
	}
	data := l.source.documents[p.held.document()]
	if p.inTarget() {
		data = l.source.files[p.path]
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

// findCompilers lists the places of the compiler plugin, the nearest POM first and an active profile
// before the main part. As in Maven, the plugins of every POM go before the plugin management of
// any.
func (l levelReader) findCompilers() []compiler {
	var found []compiler
	for _, list := range [][]string{{"build", "plugins", "plugin"}, {"build", "pluginManagement", "plugins", "plugin"}} {
		for _, layer := range l.m.layers {
			project := l.tree(layer.pom)
			var sections []*element
			for i, profile := range project.all("profiles", "profile") {
				if i < len(layer.profiles) && layer.profiles[i].active {
					sections = append(sections, profile)
				}
			}
			slices.Reverse(sections)
			for _, section := range append(sections, project) {
				for _, plugin := range section.all(list...) {
					if plugin.childText("artifactId") == compilerPlugin {
						found = append(found, compiler{layer.pom, plugin, strings.Join(list[:len(list)-1], ".") + "." + compilerPlugin})
					}
				}
			}
		}
	}
	return found
}

// notModeled finds a setting that can decide the level by rules of Maven that are not followed
// here: a level inside an execution, or a plugin that its modules may not inherit.
func (l levelReader) notModeled() (stated, bool) {
	for _, c := range l.compilers {
		if inherited := c.element.child("inherited"); inherited != nil && inherited.text != "" && inherited.text != "true" {
			return c.states(inherited, "inherited"), true
		}
		for _, part := range levelParts {
			for _, setting := range c.element.all("executions", "execution", "configuration", part) {
				if setting.text != "" {
					return c.states(setting, "executions."+part), true
				}
			}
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
	project := l.tree(defined.pom)
	sections := []*element{project}
	if defined.profile != "" {
		sections = slices.DeleteFunc(project.all("profiles", "profile"), func(p *element) bool {
			id := p.childText("id")
			return id != defined.profile && (id != "" || defined.profile != defaultProfile)
		})
	}
	s := stated{pom: defined.pom, field: "properties." + name, text: defined.text}
	for _, section := range sections {
		if places := section.all("properties", name); len(places) > 0 {
			s.element = places[len(places)-1]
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
	level := JavaLevel{File: file, Field: s.field, Text: s.value}
	from, place := s.pom, s.element
	if !from.inTarget() {
		level.FromRegistry = true
		level.Field += " of " + from.held.String()
		for _, layer := range l.m.layers {
			if layer.pom.inTarget() {
				from = layer.pom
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
