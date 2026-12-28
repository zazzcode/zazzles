package maven

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"deps.dev/util/maven"

	"example.test/resolver/mavenorder"
)

// Origin says how the version of one package of a file's graph is set.
type Origin struct {
	Package string  // groupId:artifactId
	Raise   *Value  // the nearest value of the project on the way to where the version is written
	Pins    []Value // values the project could add to take the version over; the first is tried first
	Reason  string  // why Raise is nil
	// Managed is what the management of the resolved file sets for the package beside a version, or
	// nil. A managed version that is added takes the place of the entries that set it: see
	// Value.Keep, which is the same for the file of a pin.
	Managed *Managed
}

// Managed is what management sets for a package beside its version.
type Managed struct {
	Scope      string   // "" when it sets none
	Exclusions []string // groupId:artifactId, sorted; a part can be "*"
}

// Explanation says where the versions of a file's graph come from. Graph and Limits are what
// Resolve returns for the same file.
type Explanation struct {
	Origins []Origin // one for each package of the graph, sorted by name
	Reads   []string // the files of the target that the resolution read, sorted: Graph.Files
	Graph   Graph
	Limits  []Limit
}

// Explain resolves a file as Resolve does and says for each package where its version is written.
// The error is an *Unreadable or an *Unresolvable.
func Explain(ctx context.Context, registry Registry, file string, opts Options) (Explanation, error) {
	r := newReader(newSource(registry, opts))
	found, err := resolveWith(ctx, r, file, opts.Members)
	if err != nil {
		return Explanation{}, r.typed(ctx, file, err)
	}
	x := newExplainer(ctx, found, opts.Files)
	origins := map[string]Origin{}
	for _, n := range x.nearestFirst {
		// Two artifacts of one package can have two versions. The nearest one speaks for both.
		if _, ok := origins[n.artifact.name]; !ok && found.nodeKey(n) != "" {
			origins[n.artifact.name] = x.origin(n)
		}
	}
	result := Explanation{Graph: found.graph(), Limits: found.limits()}
	result.Reads = result.Graph.Files
	for _, name := range slices.Sorted(maps.Keys(origins)) {
		result.Origins = append(result.Origins, origins[name])
	}
	return result, nil
}

// explainer walks from the packages of one resolution back to the files of the project.
type explainer struct {
	ctx          context.Context
	files        map[string][]byte
	trees        map[string]parsed
	found        *resolution
	managed      managedValues            // what the file's management sets
	managedIn    map[string]managedValues // the same for the other files of a pin
	nearestFirst []*node                  // the installed nodes, those nearest to the file first
	packages     map[string]bool          // the names of the installed nodes
	above        map[*node]*node          // the node that brought each installed node into the graph
}

type parsed struct {
	text    []byte // the file as the editor reads it
	project *element
	err     error
}

func newExplainer(ctx context.Context, found *resolution, files map[string][]byte) *explainer {
	x := &explainer{ctx: ctx, files: files, trees: map[string]parsed{}, found: found, above: map[*node]*node{},
		managed: newManagement(found.top.managed.entries), managedIn: map[string]managedValues{}}
	seen := map[*node]bool{found.root: true}
	for level := []*node{found.root}; len(level) > 0; {
		var next []*node
		for _, parent := range level {
			for _, child := range *parent.children {
				if !seen[child] {
					seen[child] = true
					x.above[child] = parent
					next = append(next, child)
				}
			}
		}
		x.nearestFirst = append(x.nearestFirst, next...)
		level = next
	}
	x.packages = map[string]bool{}
	for _, n := range x.nearestFirst {
		x.packages[n.artifact.name] = true
	}
	return x
}

// module returns the reading of a node that is a file of the target, or nil.
func (x *explainer) module(n *node) *reading {
	if n == x.found.root {
		return x.found.top
	}
	if n.read == nil || !n.read.model.pom.inTarget() {
		return nil
	}
	return n.read
}

func (x *explainer) origin(n *node) Origin {
	o := Origin{Package: n.artifact.name, Managed: x.managedFor(n)}
	if x.module(n) != nil {
		o.Reason = "it is a module of the project"
		return o
	}
	at, s, e := x.place(n)
	if e == nil {
		o.Reason = "no declaration of it was found"
		return o
	}
	raise, reason := x.raise(s, e)
	if raise != nil {
		// The old name of a relocated package has releases of its own.
		raise.Own = raise.Own && at == n && e.dependency.Name() == o.Package
	}
	o.Raise, o.Reason = raise, reason
	o.Pins = x.pins(n, o, s, e, at == n)
	return o
}

// managedFor returns what the management of the resolved file sets for the artifact of a node.
func (x *explainer) managedFor(n *node) *Managed { return managedBeside(x.managed, n) }

// managedBeside returns what management sets for the artifact of a node beside a version, also
// under the old name of a relocated one.
func managedBeside(in managedValues, n *node) *Managed {
	var found Managed
	for _, key := range append([]artifact{n.artifact}, n.aliases...) {
		found.Scope = cmp.Or(found.Scope, in.scopes[key])
		for _, excluded := range in.exclusions[key] {
			found.Exclusions = append(found.Exclusions, excluded.group+":"+excluded.artifact)
		}
	}
	if found.Scope == "" && found.Exclusions == nil {
		return nil
	}
	slices.Sort(found.Exclusions)
	found.Exclusions = slices.Compact(found.Exclusions)
	return &found
}

// keptIn returns what a managed version that is added to a file of the project has to state beside
// its version: what the management of that file sets for the package now. The file is the resolved
// one or a parent of it, and a parent can set less than the resolved file inherits and adds.
func (x *explainer) keptIn(file string, n *node) *Managed {
	if file == x.found.top.model.pom.path {
		return x.managedFor(n)
	}
	in, known := x.managedIn[file]
	if !known {
		in = x.managed // A parent that cannot be read alone keeps what the resolved file sees.
		if p, err := x.found.reader.source.file(file); err == nil {
			if read, err := x.found.reader.read(x.ctx, p); err == nil {
				in = newManagement(read.managed.entries)
			}
		}
		x.managedIn[file] = in
	}
	return managedBeside(in, n)
}

// scope is the POM in which a text stands, with its parents, and the import that led there.
type scope struct {
	read  *reading
	by    *entry // the import, a text of outer
	outer *scope
}

// place returns the entry that writes the version of a package. When no file of the project and no
// management sets it, the version follows from the package that brings it in, so that one is asked.
// at is the package whose version the entry writes.
func (x *explainer) place(n *node) (at *node, s *scope, e *entry) {
	for {
		parent := x.above[n]
		if parent == nil {
			return n, nil, nil
		}
		if parent != x.found.root && n.managedBy != nil {
			s, e := inForce(x.found.top, n.managedBy.dependency.Key())
			return n, s, e
		}
		if module := x.module(parent); module != nil {
			s, e := declaredIn(module, n)
			return n, s, e
		}
		n = parent
	}
}

// declaredIn returns the declaration of a node in the file of the project that brings it in, or
// the managed entry that gives the declaration its version.
func declaredIn(module *reading, n *node) (*scope, *entry) {
	e := n.entry
	switch {
	case e == nil:
		return nil, nil
	case e.writtenVersion != "":
		return &scope{read: module}, e
	}
	return inForce(module, e.dependency.Key())
}

// inForce returns the managed entry with a key, in the scope of the POM that holds it.
func inForce(read *reading, key maven.DependencyKey) (*scope, *entry) {
	s := &scope{read: read}
	for {
		through, ok := s.read.managed.through[key]
		if !ok {
			return s, s.read.managed.byKey[key]
		}
		s = &scope{read: through.bom, by: through.by, outer: s}
	}
}

// written is one text on the walk back to the project.
type written struct {
	in    *scope
	pom   *pom
	value Value
}

func entryText(s *scope, e *entry) written {
	section := SectionManagement
	if e.kind == declaration {
		section = SectionDependencies
	}
	kind := string(e.key.Type)
	if kind == "jar" {
		kind = ""
	}
	return written{s, e.origin, Value{Section: section, Name: e.writtenName, Type: kind, Classifier: string(e.key.Classifier),
		Profile: e.profile, Text: e.writtenVersion, Artifact: e.dependency.Name(), Own: true}}
}

// raise walks from an entry back to the nearest value that a file of the project writes, or gives
// the reason why there is none.
func (x *explainer) raise(s *scope, e *entry) (*Value, string) {
	at := entryText(s, e)
	seen := map[definition]bool{}
	for {
		model := at.in.read.model
		name, single := oneProperty(at.value.Text)
		defined, ok := definition{}, false
		if single {
			defined, ok = model.defines(name)
		}
		switch {
		case ok && defined.pom.inTarget():
			if seen[defined] {
				return nil, fmt.Sprintf("the property %s in %s refers to itself", name, defined.pom)
			}
			seen[defined] = true
			at.pom = defined.pom
			readers := x.readersOf(model, at.value)
			at.value = Value{Section: SectionProperties, Name: name, Profile: defined.profile, Text: defined.text,
				Artifact: readers[0], Readers: readers, Own: at.value.Own}
		case !at.pom.inTarget():
			var left bool
			if at, left = at.leave(); !left {
				return nil, fmt.Sprintf("no file of the project leads to %s", at.pom)
			}
		case holdsProperty(at.value.Text) && !ok:
			return nil, unusableText(at, name, single)
		default:
			return x.located(at)
		}
	}
}

// definition is where the value of a property in use stands.
type definition struct {
	pom     *pom
	profile string
	text    string
}

// defines returns the definition of a property that a properties section sets: that of the nearest
// POM, and in it that of the last active profile before that of the main part.
func (m *model) defines(name string) (definition, bool) {
	if ofProject(name) {
		return definition{}, false
	}
	last := func(p maven.Properties) (string, bool) {
		for _, property := range slices.Backward(p.Properties) {
			if property.Name == name {
				return property.Value, true
			}
		}
		return "", false
	}
	for _, l := range m.layers {
		for _, j := range slices.Backward(l.profiles) {
			if text, ok := last(j.profile.Properties); ok && j.active {
				return definition{l.pom, profileName(j.profile), text}, true
			}
		}
		if text, ok := last(l.pom.project.Properties); ok {
			return definition{l.pom, "", text}, true
		}
	}
	return definition{}, false
}

// ofProject reports whether a property is a coordinate of the project or its parent. Maven lets no
// properties section change it.
func ofProject(name string) bool {
	short, ok := strings.CutPrefix(name, "project.")
	if !ok {
		short, ok = strings.CutPrefix(name, "pom.")
	}
	switch strings.TrimPrefix(short, "parent.") {
	case "groupId", "artifactId", "version":
		return ok
	}
	return false
}

func unusableText(at written, name string, single bool) string {
	text := fmt.Sprintf("its version is %s in %s", at.value.Text, at.pom)
	switch {
	case !single:
		return text + ", which is more than one property"
	case ofProject(name):
		return text + ", which is the project's own"
	}
	return text + ", and no file of the project writes that property"
}

// oneProperty returns the property that a text reads when it holds nothing else.
func oneProperty(text string) (string, bool) {
	match := propertyReference.FindStringSubmatch(text)
	if match == nil || match[0] != text {
		return "", false
	}
	return match[1], true
}

// readersOf returns the packages of the graph whose version is written with the text of a value,
// sorted. When the graph holds none of them, it is the first entry of the model with that text,
// or the package that the value named before.
func (x *explainer) readersOf(m *model, from Value) []string {
	var held, written []string
	for _, e := range m.entries {
		if e.writtenVersion != from.Text {
			continue
		}
		name := e.dependency.Name()
		written = append(written, name)
		if x.packages[name] {
			held = append(held, name)
		}
	}
	slices.Sort(held)
	slices.Sort(written)
	switch {
	case len(held) > 0:
		return slices.Compact(held)
	case len(written) > 0:
		return written[:1]
	}
	return []string{from.Artifact}
}

// leave goes from a document of the registry to the reference by which the project left its own
// files: the parent of a file, or an import. It reports false when there is none.
func (w written) leave() (written, bool) {
	layers := w.in.read.model.layers
	i := slices.IndexFunc(layers, func(l layer) bool { return l.pom == w.pom })
	for _, l := range slices.Backward(layers[:max(i, 0)]) {
		if !l.pom.inTarget() {
			continue
		}
		parent := l.pom.project.Parent
		return written{w.in, l.pom, Value{Section: SectionParent, Name: coordinatesOf(parent.ProjectKey).name(), Text: string(parent.Version),
			Artifact: w.in.read.model.text(string(parent.GroupID)) + ":" + w.in.read.model.text(string(parent.ArtifactID))}}, true
	}
	if w.in.outer == nil {
		return w, false
	}
	next := entryText(w.in.outer, w.in.by)
	next.value.Own = false
	return next, true
}

// located adds the file and the line to a value. A value that Apply would refuse is no value.
func (x *explainer) located(at written) (*Value, string) {
	v := at.value
	v.File = at.pom.path
	v.InUse = oneVersion(at.in.read.model.text(v.Text))
	if v.Text == "" {
		return nil, (&NotApplied{v, "its text is empty"}).Error()
	}
	tree := x.tree(v.File)
	if tree.err != nil {
		return nil, fmt.Sprintf("%s cannot be changed: %v", v.File, tree.err)
	}
	found, err := find(tree.project, v)
	if err != nil {
		return nil, (&NotApplied{v, err.Error()}).Error()
	}
	start, _ := found.textAt(tree.text)
	v.Line = 1 + bytes.Count(tree.text[:start], []byte("\n"))
	if v.Readers == nil {
		v.Readers = []string{v.Artifact}
	}
	return &v, ""
}

// pins returns what the project can add to take the version of a package over. own says that the
// entry writes the version of the package itself and not of one that brings it in.
func (x *explainer) pins(n *node, o Origin, s *scope, e *entry, own bool) []Value {
	var pins []Value
	add := func(v Value, of *node) {
		for _, v.File = range x.pinFiles() {
			if v.Section == SectionManagement {
				v.Keep = x.keptIn(v.File, of)
			}
			// A value that Apply would refuse is none, and neither is one that would change nothing.
			if x.addable(v) && !x.overridden(v) {
				if v.Readers == nil {
					v.Readers = []string{v.Artifact}
				}
				pins = append(pins, v)
			}
		}
	}
	if v, ok := x.property(s, e); ok {
		v.Own = v.Own && e.dependency.Name() == o.Package
		add(v, n)
	}
	// A managed version does not win over a declaration's own version, and where a file of the
	// project writes the version already, that is raised.
	if !own || e.kind != declaration && !e.origin.inTarget() && (o.Raise == nil || !o.Raise.Own) {
		add(managedPin(n), n)
	}
	// Another file of the package that others bring in, such as the JAR for one operating system,
	// has a managed version of its own.
	for _, other := range x.nearestFirst {
		if other != n && other.artifact.name == n.artifact.name && x.above[other] != x.found.root && other.file() != n.file() {
			add(managedPin(other), other)
		}
	}
	return pins
}

// overridden reports whether a managed version that is added to the main part of a file would
// change nothing, because the model of the resolved file already holds an entry that wins:
//
//   - an entry with the same group, artifact, type and classifier in a file nearer to the resolved
//     file, or in an active profile of the file itself. Maven puts it in the place of the whole new
//     entry, also when it states no version;
//   - an entry for the same file of the package, written with another type, that states a version
//     and stands before the new one: in a nearer file, or in the main part of the file itself.
//     Maven applies the first version that the management states for a file of a package.
func (x *explainer) overridden(v Value) bool {
	if v.Section != SectionManagement {
		return false
	}
	layers := x.found.top.model.layers
	layerOf := func(file string) int {
		return slices.IndexFunc(layers, func(l layer) bool { return l.pom.path == file && l.pom.inTarget() })
	}
	group, name, _ := strings.Cut(v.Name, ":")
	added := maven.Dependency{GroupID: maven.String(group), ArtifactID: maven.String(name), Type: maven.String(v.Type), Classifier: maven.String(v.Classifier)}
	at := layerOf(v.File)
	for _, e := range x.found.top.model.management {
		if !e.origin.inTarget() {
			continue
		}
		i := layerOf(e.origin.path)
		switch {
		case i < 0 || i > at:
		case e.dependency.Key() == added.Key():
			if i < at || e.profile != "" {
				return true
			}
		case artifactOf(e.dependency) == artifactOf(added):
			if version := string(e.dependency.Version); version != "" && !holdsProperty(version) && (i < at || e.profile == "") {
				return true
			}
		}
	}
	return false
}

// managedPin is the managed version that Maven applies to a node: an entry for its package with
// the type that its declaration states, and with its classifier when the type does not give it.
func managedPin(n *node) Value {
	v := Value{Section: SectionManagement, Name: n.artifact.name, Artifact: n.artifact.name, Own: true}
	if n.kind != "jar" {
		v.Type = n.kind
	}
	if n.artifact.classifier != fileTypeOf(n.kind).classifier {
		v.Classifier = n.artifact.classifier
	}
	return v
}

// addable reports whether Apply can add a value to its file.
func (x *explainer) addable(v Value) bool {
	tree := x.tree(v.File)
	if tree.err != nil {
		return false
	}
	_, err := added(tree.text, tree.project, v, "0")
	return err == nil
}

// tree returns the elements of a file of the project, parsed once.
func (x *explainer) tree(file string) parsed {
	tree, ok := x.trees[file]
	if !ok {
		if tree.text, _, tree.err = forEditing(x.files[file]); tree.err == nil {
			tree.project, tree.err = parseTree(tree.text)
		} else if inUTF16(x.files[file]) {
			tree.err = errors.New("it is written in UTF-16")
		}
		x.trees[file] = tree
	}
	return tree
}

// property returns the property that the deciding version text reads, when the project can set it.
// The deciding text is the last one on the way to the entry that stands in the resolved file or in
// a parent of it: the entry's own text, or that of the import through which it came. Maven replaces
// the properties of that text with the values of the resolved file. It replaces those inside an
// imported BOM before, so a property there is out of reach. Own is true for the entry's own text.
func (x *explainer) property(s *scope, e *entry) (Value, bool) {
	text := entryText(s, e).value
	for ; s.outer != nil; s = s.outer {
		text = entryText(s.outer, s.by).value
		text.Own = false
	}
	name, single := oneProperty(text.Text)
	if !single || s.read != x.found.top {
		return Value{}, false
	}
	defined, ok := s.read.model.defines(name)
	if !ok || defined.pom.inTarget() { // Nothing sets it, or a file of the project does.
		return Value{}, false
	}
	readers := x.readersOf(s.read.model, text)
	return Value{Section: SectionProperties, Name: name, Artifact: readers[0], Readers: readers, Own: text.Own,
		InUse: oneVersion(s.read.model.text("${" + name + "}"))}, true
}

// oneVersion returns a text that is one version, and "" for a range and for a text in which a
// property is left.
func oneVersion(text string) string {
	if asked, err := mavenorder.ParseConstraint(text); err != nil || asked.Hard() || text == "" || holdsProperty(text) {
		return ""
	}
	return text
}

// pinFiles returns the file of the target that is highest on the file's own line of parents, and
// the file itself.
func (x *explainer) pinFiles() []string {
	layers := x.found.top.model.layers
	highest := layers[0].pom.path
	for _, l := range layers {
		if !l.pom.inTarget() {
			break
		}
		highest = l.pom.path
	}
	return slices.Compact([]string{highest, layers[0].pom.path})
}
