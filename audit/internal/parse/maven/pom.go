package maven

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"

	"deps.dev/util/maven"

	"github.com/zazzcode/zazzles/audit/internal/mavenorder"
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
	properties   *replacer
}

// newEntries makes the entries of one list of a POM and records them for the accounting.
func (m *model) newEntries(k kind, list []maven.Dependency, origin *pom, profile string, from listOf) []*entry {
	entries := make([]*entry, len(list))
	writes := origin.facts.entries[from]
	for i, d := range list {
		entries[i] = newEntry(k, d, origin, profile)
		if i < len(writes) {
			entries[i].facts = writes[i]
		}
	}
	m.entries = append(m.entries, entries...)
	return entries
}

// reading is what the resolver needs from one POM.
type reading struct {
	model        *model
	requirements []requirement
	managed      managed
	imports      []*reading // the BOMs that the management imports
}

// managed is the management that is in force in one POM, with its imports.
type managed struct {
	entries []*entry
	byKey   map[maven.DependencyKey]*entry   // the first entry of each key
	later   map[maven.DependencyKey][]*entry // more entries of the POM itself with a key
	through map[maven.DependencyKey]imported // for the entries that an import brought
}

// imported is an import with the reading of the BOM that it names.
type imported struct {
	by  *entry
	bom *reading
}

// add takes an entry of an import, which counts when no earlier entry has its key.
func (m *managed) add(e *entry) bool {
	if m.byKey[e.dependency.Key()] != nil {
		return false
	}
	m.set(e)
	return true
}

// set takes an entry of the POM itself. Two entries with one key can both stay, see lastOfEach;
// each value is then set by the first that states it.
func (m *managed) set(e *entry) {
	key := e.dependency.Key()
	if m.byKey[key] == nil {
		m.byKey[key] = e
	} else {
		m.later[key] = append(m.later[key], e)
	}
	m.entries = append(m.entries, e)
}

// forKey returns the entries with a key in their order.
func (m *managed) forKey(key maven.DependencyKey) []*entry {
	first := m.byKey[key]
	if first == nil {
		return nil
	}
	return append([]*entry{first}, m.later[key]...)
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
	// descriptions are the packages that were described, by the coordinates that were asked for.
	descriptions map[coordinates]described
	replaced     *textBudget // what replacing properties has produced in this resolution
	// passed holds, for a file of the target, the place where it looked for its parent in vain.
	passed map[*pom]Passed
}

func newReader(s *source) *reader {
	return &reader{source: s, readings: map[*pom]*reading{}, reading: map[*pom]bool{},
		names: map[*pom]coordinates{}, naming: map[*pom]bool{}, observe: func(*model) {}, descriptions: map[coordinates]described{},
		replaced: &textBudget{}, passed: map[*pom]Passed{}}
}

var errImportCycle = errors.New("its imports form a cycle")

// read returns the requirements and the management of a POM and gives every entry its end.
func (r *reader) read(ctx context.Context, p *pom) (*reading, error) {
	if known := r.readings[p]; known != nil {
		return known, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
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
	// Of two declarations that a property makes equal, Maven fills only the last from management.
	last := map[maven.DependencyKey]*entry{}
	for _, d := range declarations {
		last[d.dependency.Key()] = d
	}
	for _, d := range declarations {
		held := result.managed
		if last[d.dependency.Key()] != d {
			held = managed{}
		}
		if required, ok := m.require(d, held); ok {
			result.requirements = append(result.requirements, newRequirement(required, d))
		}
	}
	for _, e := range m.entries {
		e.inModel = !slices.Contains(e.ends, merged)
	}
	if reason := r.problem(result); reason != "" {
		return nil, &invalidModel{p, reason}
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
	var managementOf [][]*entry // of each POM of the line
	for i, current := range line {
		l := layer{pom: current, profiles: judgeProfiles(current.project.Profiles, javaLevel)}
		project := current.project
		properties := slices.Clone(project.Properties.Properties) // the parsed POM is shared
		declarations := mergeEntries(nil, m.newEntries(declaration, project.Dependencies, current, "", listOf{-1, false}), true)
		managements := m.newEntries(management, project.DependencyManagement.Dependencies, current, "", listOf{-1, true})
		for at, j := range l.profiles {
			if j.active {
				id := profileName(j.profile)
				properties = append(properties, j.profile.Properties.Properties...)
				declarations = mergeEntries(declarations, m.newEntries(declaration, j.profile.Dependencies, current, id, listOf{at, false}), true)
				managements = mergeEntries(managements, m.newEntries(management, j.profile.DependencyManagement.Dependencies, current, id, listOf{at, true}), true)
			}
		}
		inherited := maven.Project{ProjectKey: project.ProjectKey, Parent: project.Parent, Packaging: project.Packaging,
			Properties: maven.Properties{Properties: slices.Clip(properties)}}
		if i == 0 {
			m.project = inherited
		} else {
			m.project.MergeParent(inherited)
		}
		m.layers = append(m.layers, l)
		m.declarations = append(m.declarations, declarations...)
		managementOf = append(managementOf, managements)
	}
	for _, own := range slices.Backward(managementOf) {
		m.management = mergeEntries(own, m.management, false)
	}
	m.properties = newReplacer(m.project, r.replaced)
	m.interpolate()
	m.properties.all()
	if err := m.properties.failure(p); err != nil {
		return nil, err
	}
	return m, nil
}

// mergeEntries is Maven's merge of one section of two models: a POM and a profile of it, or a POM
// and its parent. The entries of the target keep their places, and a later one with the key of an
// earlier one takes its place. An entry of the source with a key of the target replaces that one
// when the source wins, and gives way otherwise. As in Maven, a target is left as it is, also with
// two entries of one key, when the source holds nothing.
func mergeEntries(target, source []*entry, sourceWins bool) []*entry {
	if len(source) == 0 {
		return target
	}
	at := make(map[maven.DependencyKey]int, len(target)+len(source))
	var list []*entry
	put := func(e *entry, wins bool) {
		i, held := at[e.key]
		switch {
		case !held:
			at[e.key] = len(list)
			list = append(list, e)
		case wins:
			list[i].settle(merged)
			list[i] = e
		default:
			e.settle(merged)
		}
	}
	for _, e := range target {
		put(e, true)
	}
	for _, e := range source {
		put(e, sourceWins)
	}
	return list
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
	asked, err := mavenorder.ParseConstraint(named.version)
	if err != nil {
		return nil, fmt.Errorf("the parent of %s: %w", child, err)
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
			sameVersion := found.version == named.version || holdsProperty(named.version) || asked.Hard() && asked.Contains(mavenorder.Parse(found.version))
			if found.group == named.group && sameVersion {
				return candidate, nil
			}
		}
		r.pass(child, candidate, named)
	}
	if asked.Hard() {
		if named.version, err = r.highestParent(ctx, child, named.name(), asked); err != nil {
			return nil, err
		}
	}
	// A parent can be named with one of Maven's words for "the newest".
	if named.version, err = r.source.concreteVersion(ctx, named); err != nil {
		return nil, err
	}
	return r.source.at(ctx, named)
}

// pass notes that a file of the target looked for its parent at a place of the target and did not
// take what is there. A place outside the target is none.
func (r *reader) pass(child, candidate *pom, named coordinates) {
	place := Passed{Path: r.source.parentPlace(child), Reason: "no file is there"}
	if candidate != nil {
		digest := sha256.Sum256(r.source.files[candidate.path])
		place = Passed{Path: candidate.path, SHA256: hex.EncodeToString(digest[:])}
		place.Reason = fmt.Sprintf("it is not the parent %s that %s names", named, child)
	}
	if place.Path != "" {
		r.passed[child] = place
	}
}

// highestParent returns the version that Maven takes for a parent that is named with a range: the
// highest one that is listed. Maven refuses a range without an upper end.
func (r *reader) highestParent(ctx context.Context, child *pom, name string, asked mavenorder.Constraint) (string, error) {
	if asked.Open() {
		return "", fmt.Errorf("the parent of %s is named with the range %s, which has no upper end", child, asked)
	}
	versions, err := r.versionsFor(ctx, name, asked)
	if err != nil {
		return "", err
	}
	return versions[len(versions)-1], nil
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

// interpolate replaces the properties in every text of every entry, also in exclusions.
func (m *model) interpolate() {
	for _, e := range m.entries {
		m.replaceIn(&e.dependency)
		e.systemPath, e.settled = m.text(e.facts.systemPath), e.dependency
		for _, x := range e.exclusions {
			m.replaceIn(&x.dependency)
		}
	}
}

func (m *model) replaceIn(d *maven.Dependency) {
	for _, field := range []*maven.String{&d.GroupID, &d.ArtifactID, &d.Version, &d.Type, &d.Classifier, &d.Scope} {
		*field = maven.String(m.text(string(*field)))
	}
	d.Optional = maven.FalsyBool(m.text(string(d.Optional)))
}

// text replaces the properties in any text of the POM. What the model does not set stays as it is
// written.
func (m *model) text(s string) string { return m.properties.text(s) }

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

// firstOfEach keeps the first entry of each key, so a child wins over its parent. The key is the
// one that the POMs write: Maven merges a child and its parents before it replaces properties, so
// two entries that only a property makes equal both stay.
func (m *model) firstOfEach(entries []*entry) []*entry {
	var kept []*entry
	seen := map[maven.DependencyKey]bool{}
	for _, e := range m.named(entries) {
		if seen[e.key] {
			e.settle(merged)
		} else {
			seen[e.key] = true
			kept = append(kept, e)
		}
	}
	return kept
}

// named returns the entries whose group and artifact can be read, and leaves the others out.
func (m *model) named(entries []*entry) []*entry {
	var kept []*entry
	for _, e := range entries {
		if reason := unreadableName(e.dependency); reason != "" {
			m.leave(e, reason, followed(e.dependency))
			continue
		}
		kept = append(kept, e)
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

// manage collects the management in force: the entries of the POM and its parents, then those of
// its imports in their order. An entry whose version cannot be read keeps its key, so that no
// later entry silently gives another version than Maven would use.
func (r *reader) manage(ctx context.Context, into *reading) error {
	m := into.model
	into.managed = managed{byKey: map[maven.DependencyKey]*entry{}, later: map[maven.DependencyKey][]*entry{}, through: map[maven.DependencyKey]imported{}}
	var own, imports []*entry
	for _, e := range m.named(m.management) {
		if e.dependency.Scope == "import" && e.dependency.Type == "pom" {
			e.kind = bomImport
			imports = append(imports, e)
		} else {
			own = append(own, e)
		}
	}
	if len(imports) > 0 {
		own = lastOfEach(own)
	}
	for _, e := range own {
		into.managed.set(e)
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
			if into.managed.add(held) {
				into.managed.through[held.dependency.Key()] = imported{by: e, bom: bom}
			}
		}
	}
	return nil
}

// lastOfEach keeps the last entry of each artifact at the place of the first. Maven does this to
// the entries of a POM when it adds those of imports. Without an import two entries of one
// artifact both stay, and each value is set by the first of them that states it.
func lastOfEach(entries []*entry) []*entry {
	at := map[maven.DependencyKey]int{}
	var kept []*entry
	for _, e := range entries {
		key := e.dependency.Key()
		if i, held := at[key]; held {
			kept[i].settle(merged)
			kept[i] = e
			continue
		}
		at[key] = len(kept)
		kept = append(kept, e)
	}
	return kept
}

func (r *reader) importOf(ctx context.Context, d maven.Dependency) (*reading, error) {
	named := coordinates{string(d.GroupID), string(d.ArtifactID), string(d.Version)}
	var err error
	if named.version, err = r.source.concreteVersion(ctx, named); err != nil {
		return nil, err
	}
	bom, err := r.source.at(ctx, named)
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
	// An element that is written and empty is not filled, as in Maven: only an absent one is.
	for _, held := range in.forKey(d.Key()) {
		if d.Version == "" && !e.facts.emptyVersion {
			d.Version = held.dependency.Version
		}
		if d.Scope == "" && !e.facts.emptyScope {
			d.Scope = held.dependency.Scope
		}
		if e.systemPath == "" {
			e.systemPath = held.systemPath
		}
		if len(exclusions) == 0 {
			exclusions = managedExclusions(e, held)
		}
	}
	if d.Scope == "" {
		d.Scope = "compile"
	}
	e.settled = d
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
	if holdsProperty(d.Name()) {
		return "a property in its name is not set"
	}
	return ""
}

// knownScope reads a scope that Maven does not define as compile, the widest one. Maven itself
// keeps such a text and treats the dependency as a compile one.
func knownScope(scope string) string {
	switch scope {
	case "compile", "runtime", "provided", "test", "system":
		return scope
	}
	return "compile"
}
