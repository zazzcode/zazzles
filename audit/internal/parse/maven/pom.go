package maven

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"deps.dev/util/maven"
)

// layer is one POM of a line of parents with the profiles that were judged for it.
type layer struct {
	pom      *pom
	profiles []judged
}

// model is a POM with its parents merged, its active profiles applied and its properties replaced.
type model struct {
	pom          *pom
	layers       []layer       // the POM itself first, then its parents
	project      maven.Project // coordinates and properties
	entries      []*entry      // every entry of the layers, also those that another one displaced
	declarations []*entry
	management   []*entry
	left         []*entry // everything that was left out
}

// newEntries makes the entries of one list of a POM and records them for the accounting.
func (m *model) newEntries(k kind, list []maven.Dependency, origin *pom) []*entry {
	entries := make([]*entry, len(list))
	for i, d := range list {
		entries[i] = newEntry(k, d, origin)
	}
	m.entries = append(m.entries, entries...)
	return entries
}

// reading is what the resolver needs from one POM.
type reading struct {
	model        *model
	requirements []maven.Dependency
	managed      managed
	imports      []*reading // the BOMs that the management imports
}

// managed is the management that is in force in one POM, with its imports.
type managed struct {
	entries []*entry
	byKey   map[maven.DependencyKey]*entry
}

func (m *managed) add(e *entry) {
	key := e.dependency.Key()
	if m.byKey[key] == nil {
		m.byKey[key] = e
		m.entries = append(m.entries, e)
	}
}

// reader is the one reader of a POM, for a file of the target and for a document of the registry.
type reader struct {
	source    *source
	javaLevel string // of the file that is resolved, for the profiles of every POM
	readings  map[*pom]*reading
	reading   map[*pom]bool // the POMs whose reading has begun, to find a cycle of imports
	names     map[*pom]coordinates
	naming    map[*pom]bool // the files whose coordinates are being read, to find a cycle of parents
	observe   func(*model)  // called after each reading; tests check the accounting with it
}

func newReader(s *source) *reader {
	return &reader{source: s, readings: map[*pom]*reading{}, reading: map[*pom]bool{},
		names: map[*pom]coordinates{}, naming: map[*pom]bool{}, observe: func(*model) {}}
}

var errImportCycle = errors.New("its imports form a cycle")

// read returns the requirements and the management of a POM and gives every entry its end.
func (r *reader) read(ctx context.Context, p *pom) (*reading, error) {
	if known := r.readings[p]; known != nil {
		return known, nil
	}
	if r.reading[p] {
		return nil, errImportCycle
	}
	r.reading[p] = true
	defer delete(r.reading, p)
	m, err := r.merge(ctx, p, r.javaLevel)
	if err != nil {
		return nil, err
	}
	result := &reading{model: m}
	declarations := m.firstOfEach(m.declarations)
	if err := r.manage(ctx, result); err != nil {
		return nil, err
	}
	for _, d := range declarations {
		if required, ok := m.require(d, result.managed); ok {
			result.requirements = append(result.requirements, required)
		}
	}
	r.observe(m)
	r.readings[p] = result
	return result, nil
}

// merge builds the model of a POM. Without a Java level, profiles with a JDK condition stay off.
func (r *reader) merge(ctx context.Context, p *pom, javaLevel string) (*model, error) {
	line, err := r.line(ctx, p)
	if err != nil {
		return nil, err
	}
	m := &model{pom: p}
	for i, current := range line {
		l := layer{pom: current, profiles: judgeProfiles(current.project.Profiles, javaLevel)}
		project := current.project
		properties := slices.Clone(project.Properties.Properties) // the parsed POM is shared
		declarations := lastOfEach(m.newEntries(declaration, project.Dependencies, current))
		managements := m.newEntries(management, project.DependencyManagement.Dependencies, current)
		for _, j := range l.profiles {
			if j.active {
				properties = append(properties, j.profile.Properties.Properties...)
				declarations = override(declarations, m.newEntries(declaration, j.profile.Dependencies, current))
				managements = override(managements, m.newEntries(management, j.profile.DependencyManagement.Dependencies, current))
			}
		}
		inherited := maven.Project{ProjectKey: project.ProjectKey, Parent: project.Parent,
			Properties: maven.Properties{Properties: slices.Clip(properties)}}
		if i == 0 {
			m.project = inherited
		} else {
			m.project.MergeParent(inherited)
		}
		m.layers = append(m.layers, l)
		m.declarations = append(m.declarations, declarations...)
		m.management = append(m.management, managements...)
	}
	if longestText(m.project) > maxTextSize {
		return nil, &Unreadable{Path: p.String(), Err: errTextTooLong}
	}
	m.interpolate()
	return m, nil
}

// maxTextSize bounds a property after the properties in it are replaced. A few lines that each
// name the line before twice would otherwise grow without end.
const maxTextSize = 1 << 20

var errTextTooLong = errors.New("a property is longer than 1 MiB after its properties are replaced")

var propertyReference = regexp.MustCompile(`\$\{([^}]*)\}`)

// longestText returns the length of the longest property after replacement, or a little more than
// maxTextSize. It adds lengths and builds no text.
func longestText(p maven.Project) int {
	texts := map[string]string{}
	for _, property := range p.Properties.Properties {
		texts[property.Name] = property.Value
	}
	// The coordinates are properties too, in the library's order of precedence.
	for name, value := range map[string]maven.String{"groupId": p.GroupID, "version": p.Version,
		"parent.groupId": p.Parent.GroupID, "parent.version": p.Parent.Version} {
		if _, set := texts[name]; !set {
			texts[name] = string(value)
		}
		texts["pom."+name], texts["project."+name] = string(value), string(value)
	}
	lengths := map[string]int{}
	var length func(name string) int
	length = func(name string) int {
		if known, ok := lengths[name]; ok {
			return known
		}
		text := texts[name]
		lengths[name] = len(name) // what a cycle leaves in the text
		total := len(text)
		for _, reference := range propertyReference.FindAllStringSubmatch(text, -1) {
			total = min(total+length(reference[1]), maxTextSize+1)
		}
		lengths[name] = total
		return total
	}
	longest := 0
	for name := range texts {
		longest = max(longest, length(name))
	}
	return longest
}

// line returns a POM and its parents, the nearest first.
func (r *reader) line(ctx context.Context, p *pom) ([]*pom, error) {
	line := []*pom{p}
	for {
		next, err := r.parent(ctx, line[len(line)-1])
		if err != nil || next == nil {
			return line, err
		}
		if slices.Contains(line, next) {
			return nil, fmt.Errorf("the parents of %s form a cycle", p)
		}
		if len(line) > maxParents {
			return nil, &Unreadable{Bound: fmt.Sprintf("a resolution follows at most %d parents", maxParents)}
		}
		line = append(line, next)
	}
}

// parent returns the parent of a POM, or nil when it names none. A file of the target finds it at
// its relativePath when the coordinates there are the ones it names.
func (r *reader) parent(ctx context.Context, child *pom) (*pom, error) {
	named := coordinatesOf(child.project.Parent.ProjectKey)
	if named == (coordinates{}) {
		return nil, nil
	}
	if child.inTarget() {
		candidate, err := r.source.fileAt(child)
		if err != nil {
			return nil, err
		}
		if candidate != nil && string(candidate.project.ArtifactID) == named.artifact {
			found, err := r.coordinates(ctx, candidate)
			if err != nil {
				return nil, err
			}
			if found.group == named.group && (found.version == named.version || holdsProperty(named.version)) {
				return candidate, nil
			}
		}
	}
	return r.source.at(ctx, named)
}

// coordinates returns the coordinates of a file after its parents are merged and its properties
// are replaced. The parents are read only when the file's own text does not answer.
func (r *reader) coordinates(ctx context.Context, p *pom) (coordinates, error) {
	if known, ok := r.names[p]; ok {
		return known, nil
	}
	own, parent := p.project.ProjectKey, p.project.Parent.ProjectKey
	if own.GroupID == "" {
		own.GroupID = parent.GroupID
	}
	if own.Version == "" {
		own.Version = parent.Version
	}
	c := coordinatesOf(own)
	if holdsProperty(c.String()) {
		if r.naming[p] {
			return c, fmt.Errorf("the parents of %s form a cycle", p)
		}
		r.naming[p] = true
		defer delete(r.naming, p)
		m, err := r.merge(ctx, p, "")
		if err != nil {
			return c, err
		}
		c = m.coordinates()
	}
	if err := c.check(p); err != nil {
		return c, err
	}
	r.names[p] = c
	return c, nil
}

func (c coordinates) check(p *pom) error {
	if c.group == "" || c.artifact == "" || c.version == "" || holdsProperty(c.String()) {
		return fmt.Errorf("the coordinates of %s cannot be read: %s", p, c)
	}
	return nil
}

func holdsProperty(text string) bool { return strings.Contains(text, "${") }

// lastOfEach applies Maven's rule for one POM that declares a dependency twice: the last
// declaration counts, at the place of the first.
func lastOfEach(entries []*entry) []*entry { return override(nil, entries) }

// override puts entries over a list. An entry with the key of an earlier one takes its place, as
// the entries of an active profile do in Maven.
func override(list, over []*entry) []*entry {
	at := make(map[maven.DependencyKey]int, len(list)+len(over))
	for i, e := range list {
		at[e.dependency.Key()] = i
	}
	for _, e := range over {
		key := e.dependency.Key()
		if i, ok := at[key]; ok {
			list[i].settle(merged)
			list[i] = e
			continue
		}
		at[key] = len(list)
		list = append(list, e)
	}
	return list
}

// interpolate replaces the properties in every entry. The library's own step for a whole project
// drops an entry that still holds one, and never reads exclusions.
func (m *model) interpolate() {
	// The library's property map has no artifact ids.
	names := []maven.Property{{Name: "project.artifactId", Value: string(m.project.ArtifactID)}, {Name: "pom.artifactId", Value: string(m.project.ArtifactID)},
		{Name: "project.parent.artifactId", Value: string(m.project.Parent.ArtifactID)}}
	m.project.Properties.Properties = append(m.project.Properties.Properties, names...)

	var all []*entry
	for _, e := range m.entries {
		all = append(append(all, e), e.exclusions...)
	}
	texts := make([]maven.Dependency, len(all))
	for i, e := range all {
		texts[i] = e.dependency
	}
	for i, d := range m.replaced(texts) {
		all[i].dependency = d
	}
}

// replaced returns the dependencies with every property replaced that the model sets. Others stay
// as they are written.
func (m *model) replaced(dependencies []maven.Dependency) []maven.Dependency {
	scratch := m.project
	scratch.Dependencies = dependencies
	// The library's signature has an error; it returns none for a parsed project.
	_ = scratch.InterpolateDependencies()
	return scratch.Dependencies
}

// text replaces the properties in any text of the POM.
func (m *model) text(s string) string {
	return string(m.replaced([]maven.Dependency{{Version: maven.String(s)}})[0].Version)
}

func (m *model) coordinates() coordinates {
	c := coordinatesOf(m.project.ProjectKey)
	return coordinates{m.text(c.group), m.text(c.artifact), m.text(c.version)}
}

// leave records an entry as left out. Its exclusions go with it and are not named again.
func (m *model) leave(e *entry, reason string, followed bool) {
	e.settle(leftOut)
	e.reason, e.followed = reason, followed
	m.left = append(m.left, e)
}

// firstOfEach keeps the first entry of each artifact, so a child wins over its parent. An entry
// whose group or artifact cannot be read has no key and is left out.
func (m *model) firstOfEach(entries []*entry) []*entry {
	var kept []*entry
	seen := map[maven.DependencyKey]bool{}
	for _, e := range entries {
		d := e.dependency
		if reason := unreadableName(d); reason != "" {
			m.leave(e, reason, followed(d))
			continue
		}
		if key := d.Key(); seen[key] {
			e.settle(merged)
		} else {
			seen[key] = true
			kept = append(kept, e)
		}
	}
	return kept
}

func unreadableName(d maven.Dependency) string {
	switch {
	case d.GroupID == "" || d.ArtifactID == "":
		return "it has no group or no artifact"
	case holdsProperty(d.Name()):
		return "a property in its name is not set"
	}
	return ""
}

// unreadableVersion gives the reason why a version text names no version, or "".
func unreadableVersion(version string) string {
	switch {
	case version == "":
		return "it has no version"
	case holdsProperty(version):
		return fmt.Sprintf("its version is %s, and a property is not set", version)
	}
	return ""
}

// followed reports whether Maven follows a dependency of a package that another one brings in.
func followed(d maven.Dependency) bool {
	return d.Scope != "test" && d.Scope != "provided" && !d.Optional.Boolean()
}

// manage collects the management in force: the POM's own entries first, then its imports in their
// order. An entry whose version cannot be read keeps its key, so that no later entry silently
// gives another version than Maven would use.
func (r *reader) manage(ctx context.Context, into *reading) error {
	m := into.model
	into.managed = managed{byKey: map[maven.DependencyKey]*entry{}}
	var imports []*entry
	for _, e := range m.management {
		if e.dependency.Scope == "import" && e.dependency.Type == "pom" {
			e.kind = bomImport
		}
	}
	for _, e := range m.firstOfEach(m.management) {
		if e.kind == bomImport {
			imports = append(imports, e)
			continue
		}
		into.managed.add(e)
		if holdsProperty(string(e.dependency.Version)) {
			m.leave(e, unreadableVersion(string(e.dependency.Version)), false)
		} else {
			e.settle(inUse)
		}
	}
	for _, e := range imports {
		if reason := unreadableVersion(string(e.dependency.Version)); reason != "" {
			m.leave(e, reason, false)
			continue
		}
		bom, err := r.importOf(ctx, e.dependency)
		if errors.Is(err, errImportCycle) {
			m.leave(e, err.Error(), false)
			continue
		}
		if err != nil {
			return err
		}
		e.settle(inUse)
		into.imports = append(into.imports, bom)
		for _, held := range bom.managed.entries {
			into.managed.add(held)
		}
	}
	return nil
}

func (r *reader) importOf(ctx context.Context, d maven.Dependency) (*reading, error) {
	bom, err := r.source.at(ctx, coordinates{string(d.GroupID), string(d.ArtifactID), string(d.Version)})
	if err != nil {
		return nil, err
	}
	return r.read(ctx, bom)
}

// require turns a declaration into a requirement. Management fills what the declaration leaves
// open. A classifier or a type that still holds a property leaves nothing out: Maven keeps such a
// declaration, and the package and its version are known.
func (m *model) require(e *entry, in managed) (maven.Dependency, bool) {
	d := e.dependency
	exclusions := e.exclusions
	if held := in.byKey[d.Key()]; held != nil {
		if d.Version == "" {
			d.Version = held.dependency.Version
		}
		if d.Scope == "" {
			d.Scope = held.dependency.Scope
		}
		if len(exclusions) == 0 {
			exclusions = managedExclusions(e, held)
		}
	}
	d.Scope = knownScope(d.Scope)
	if reason := unreadableVersion(string(d.Version)); reason != "" {
		m.leave(e, reason, followed(d))
		return d, false
	}
	e.ends = append(e.ends, applied)
	for _, x := range exclusions {
		if reason := unreadableExclusion(x.dependency); reason != "" {
			m.leave(x, reason, followed(d))
			continue
		}
		x.settle(applied)
		d.Exclusions = append(d.Exclusions, maven.Exclusion{GroupID: x.dependency.GroupID, ArtifactID: x.dependency.ArtifactID})
	}
	return d, true
}

// managedExclusions gives a declaration its own copies of the exclusions that management sets,
// because one management entry can serve several POMs.
func managedExclusions(e, held *entry) []*entry {
	copies := make([]*entry, len(held.exclusions))
	for i, x := range held.exclusions {
		copies[i] = &entry{kind: exclusion, dependency: x.dependency, of: e, origin: x.origin}
	}
	return copies
}

func unreadableExclusion(d maven.Dependency) string {
	switch {
	case holdsProperty(d.Name()):
		return "a property in its name is not set"
	case strings.ContainsAny(d.Name(), "|,"):
		return "its name holds a separator" // The library would read it as two names, or drop it.
	}
	return ""
}

// knownScope reads a scope that Maven does not define as compile, the widest one.
func knownScope(scope maven.String) maven.String {
	switch scope {
	case "compile", "runtime", "provided", "test", "system":
		return scope
	}
	return "compile"
}
