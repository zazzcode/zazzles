// Package maven resolves a pom.xml to the packages that Maven would install for it, by Maven's own
// two steps: collect every path, then settle one version and one scope for each artifact. It reads
// the POMs, says what it left out, and names what it could not know.
package maven

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"
)

// Options are the files around the one that is resolved.
type Options struct {
	Files   map[string][]byte // the POM files of the target, by target-relative path
	Members []string          // the files of this project: its root and the files it lists
	// Parsed is optional. With one value for all the resolutions of a project, each file of the
	// target is parsed once and not once for every module. See NewParsed.
	Parsed *Parsed
}

// Parsed keeps what the files of a target gave when they were read: each file as it was parsed,
// and the coordinates of the members of a set of files. It is for the resolutions of one project
// against one registry, and is safe for concurrent use.
//
// A file is found again by its path and by the place of its bytes in memory, not by their
// content. So a file that is replaced by other bytes is parsed anew, and the caller must not
// change the bytes of a file in place: Apply never does.
type Parsed struct {
	mu      sync.Mutex
	poms    map[parsedFile]*pom
	members map[[sha256.Size]byte]map[coordinates]string // by the files and the members of a resolution
}

// parsedFile names the bytes of a file: their place in memory and their number.
type parsedFile struct {
	path  string
	first *byte
	size  int
}

// NewParsed returns an empty store of parsed files.
func NewParsed() *Parsed {
	return &Parsed{poms: map[parsedFile]*pom{}, members: map[[sha256.Size]byte]map[coordinates]string{}}
}

// set names a set of files and the members among them, by the places of their bytes.
func (p *Parsed) set(files map[string][]byte, members []string) [sha256.Size]byte {
	named := sha256.New()
	for _, path := range slices.Sorted(maps.Keys(files)) {
		key := p.key(path, files[path])
		fmt.Fprintf(named, "%s\x00%p\x00%d\n", key.path, key.first, key.size)
	}
	for _, member := range members {
		fmt.Fprintf(named, "%s\n", member)
	}
	return [sha256.Size]byte(named.Sum(nil))
}

func (p *Parsed) key(path string, data []byte) parsedFile {
	key := parsedFile{path: path, size: len(data)}
	if len(data) > 0 {
		key.first = &data[0]
	}
	return key
}

func (p *Parsed) get(path string, data []byte) *pom {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.poms[p.key(path, data)]
}

func (p *Parsed) put(path string, data []byte, parsed *pom) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.poms[p.key(path, data)] = parsed
}

// Unreadable ends a resolution because a document could not be read or a bound was passed. The
// same resolution can succeed later.
type Unreadable struct {
	Path  string // the document, or empty
	Bound string // the bound that was passed, or empty
	Err   error  // the cause, for a document
}

func (e *Unreadable) Error() string {
	if e.Bound != "" {
		return e.Bound
	}
	return e.Path + ": " + e.Err.Error()
}

// Unwrap returns the cause.
func (e *Unreadable) Unwrap() error { return e.Err }

// Unresolvable ends a resolution because the project cannot be resolved as it is.
type Unresolvable struct {
	File   string
	Reason string
	// NotFound lists the paths of every document that the registry answered "not found" for.
	NotFound []string
}

func (e *Unresolvable) Error() string {
	text := e.File + ": " + e.Reason
	if len(e.NotFound) > 0 {
		text += " (not found: " + strings.Join(e.NotFound, ", ") + ")"
	}
	return text
}

// Resolve returns the packages that Maven would install for one POM file of the target, and what
// it did not read or apply. The error is an *Unreadable or an *Unresolvable, and then there is no
// graph. A package that the registry does not hold is no error: see Node.Missing.
func Resolve(ctx context.Context, registry Registry, file string, opts Options) (Graph, []Limit, error) {
	return resolveFile(ctx, newReader(newSource(registry, opts)), file, opts.Members)
}

func resolveFile(ctx context.Context, r *reader, file string, members []string) (Graph, []Limit, error) {
	found, err := resolveWith(ctx, r, file, members)
	if err != nil {
		return Graph{}, nil, r.typed(ctx, file, err)
	}
	return found.graph(), found.limits(), nil
}

// typed makes an error of a resolution one of the two that callers know.
func (r *reader) typed(ctx context.Context, file string, err error) error {
	var unreadable *Unreadable
	if errors.As(err, &unreadable) {
		return unreadable
	}
	if err := ctx.Err(); err != nil {
		return &Unreadable{Path: file, Err: err}
	}
	return &Unresolvable{File: file, Reason: err.Error(), NotFound: slices.Sorted(maps.Keys(r.source.notFound))}
}

// resolution is what one resolution found: the tree after both steps.
type resolution struct {
	own             coordinates
	reader          *reader
	top             *reading
	root            *node
	settled         *settlement
	collected       map[*reading]bool      // the POMs of every dependency that was collected
	invalid         map[coordinates]string // the collected packages whose documents cannot be used
	level, property string                 // the Java level and the property that states it
}

func resolveWith(ctx context.Context, r *reader, file string, members []string) (*resolution, error) {
	if err := r.findMembers(ctx, members); err != nil {
		return nil, err
	}
	p, err := r.source.file(file)
	if err != nil {
		return nil, err
	}
	before, err := r.merge(ctx, p, "")
	if err != nil {
		return nil, err
	}
	level, property := javaLevelOf(before)
	r.javaLevel = level
	top, err := r.read(ctx, p)
	if err != nil {
		return nil, err
	}
	own := top.model.coordinates()
	if err := own.check(p); err != nil {
		return nil, err
	}
	for _, declared := range top.requirements {
		if declared.artifact.name == own.name() && declared.version == own.version && declared.artifact.classifier == "" {
			return nil, fmt.Errorf("%s declares itself as a dependency", file) // Maven refuses the file.
		}
	}
	found := &resolution{own: own, reader: r, top: top, level: level, property: property, collected: map[*reading]bool{}, invalid: map[coordinates]string{}}
	if err := found.resolve(ctx, top.requirements); err != nil {
		return nil, err
	}
	// Maven resolves a project before every step of a build that needs its dependencies, and from
	// the second time on it asks for each declaration at the version that was settled for it. The
	// trees that Maven prints and the inventories that its plugins write are of such a later time.
	if again, changed := settledDeclarations(top.requirements, found.installed()); changed {
		if err := found.resolve(ctx, again); err != nil {
			return nil, err
		}
	}
	if r.replaced.full() {
		return nil, &Unreadable{Bound: errReplacedText.Error()}
	}
	return found, nil
}

// resolve runs the two steps for these declarations of the file.
func (r *resolution) resolve(ctx context.Context, declared []requirement) (err error) {
	if r.root, err = collect(ctx, r.reader, r.own, r.top, declared, r.collected, r.invalid); err != nil {
		return err
	}
	r.settled, err = settle(ctx, r.root)
	return err
}

// declaredFile names the file of a dependency as Maven's project model does: by its type, where
// the artifact has the extension that the type stands for.
type declaredFile struct{ name, kind, classifier string }

func (r requirement) file() declaredFile {
	return declaredFile{r.artifact.name, r.kind, r.artifact.classifier}
}

// settledDeclarations returns the declarations of a file as Maven asks for them after it has
// resolved the project once: each at the version that was settled for its file, and two equal ones
// once. It reports whether that differs from the declarations themselves.
func settledDeclarations(declared []requirement, installed []*node) ([]requirement, bool) {
	settled := map[declaredFile]string{}
	for _, n := range installed {
		settled[n.file()] = n.version
	}
	// Of two declarations of one file, Maven asks with the exclusions of the last.
	lastExclusions := map[declaredFile][]excludedName{}
	for _, r := range declared {
		lastExclusions[r.file()] = r.exclusions
	}
	type asked struct {
		file    declaredFile
		version string
	}
	seen := map[asked]bool{}
	var again []requirement
	changed := false
	for _, r := range declared {
		if seen[asked{r.file(), r.version}] {
			changed = true
			continue
		}
		seen[asked{r.file(), r.version}] = true
		if !slices.Equal(r.exclusions, lastExclusions[r.file()]) {
			r.exclusions, changed = lastExclusions[r.file()], true
		}
		if version, ok := settled[r.file()]; ok && version != r.version && !r.fromFileSystem() {
			r.written, r.version, changed = r.version, version, true
		}
		again = append(again, r)
	}
	return again, changed
}

// files returns the files of the target behind the file itself and behind everything that was
// collected, also what lost later: their parents in the target and the BOMs that they import from
// it. The paths are clean and sorted, so the same resolution gives the same list.
func (r *resolution) files() []string {
	files, seen := map[string]bool{}, map[*reading]bool{}
	var add func(*reading)
	add = func(read *reading) {
		if seen[read] {
			return
		}
		seen[read] = true
		for _, l := range read.model.layers {
			if l.pom.inTarget() {
				files[path.Clean(l.pom.path)] = true
			}
		}
		for _, bom := range read.imports {
			add(bom)
		}
	}
	add(r.top)
	for read := range r.collected {
		add(read)
	}
	return slices.Sorted(maps.Keys(files))
}

// installed returns the nodes that are left in the tree, in the order of a walk from the file.
func (r *resolution) installed() []*node {
	var found []*node
	seen := map[*node]bool{r.root: true}
	var walk func(n *node)
	walk = func(n *node) {
		for _, child := range *n.children {
			if !seen[child] {
				seen[child] = true
				found = append(found, child)
				walk(child)
			}
		}
	}
	walk(r.root)
	return found
}

func (r *resolution) limits() []Limit {
	found := limits{}
	found.addFiles(r.top.model, r.level, r.property)
	for _, e := range r.top.model.left {
		found.addEntry(e)
	}
	found.addImported(r.top, map[*reading]bool{})
	unjudged := unjudgedProfiles{limits: found, named: map[*pom]bool{}, javaLevel: r.top.model.pom.path + ": " + r.level + " from " + r.property}
	for _, current := range r.top.model.layers {
		unjudged.named[current.pom] = current.pom.inTarget() // addFiles names the profiles of these.
	}
	unjudged.addReading(r.top, map[*reading]bool{}, false)
	for _, n := range r.installed() {
		found.addNode(n, r.top, unjudged)
	}
	for name := range r.reader.source.ownRanges {
		found.add(LimitRegistryNotAskedForOwnName, name)
	}
	for at, reason := range r.invalid {
		found.add(LimitRegistryDocumentsNotRead, at.String()+": "+reason)
	}
	return found.sorted()
}

// addNode adds what the resolution did not read or could not know of one package of the graph.
func (l limits) addNode(n *node, top *reading, unjudged unjudgedProfiles) {
	for _, hop := range n.hops {
		l.add(LimitRelocated, hop)
	}
	if n.read == nil || n.read == top || n.closed {
		return
	}
	for _, e := range n.read.model.left {
		if e.followed {
			l.addEntry(e)
		}
	}
	unjudged.addReading(n.read, map[*reading]bool{}, true)
}

// unjudgedProfiles names the profiles in the POMs of others that the files of the project cannot
// judge: Maven decides about them on the computer that builds, by its Java version, its operating
// system and its properties.
type unjudgedProfiles struct {
	limits    limits
	named     map[*pom]bool // the POMs whose profiles other limits name
	javaLevel string        // the subject that says which Java level was assumed
}

// addReading looks at a POM, its parents and the BOMs that it imports. ofPackage says that the POM
// is the one of a package of the graph and not the file's own.
func (u unjudgedProfiles) addReading(read *reading, seen map[*reading]bool, ofPackage bool) {
	if seen[read] {
		return
	}
	seen[read] = true
	for _, current := range read.model.layers {
		if !u.named[current.pom] {
			u.addLayer(current, read.model, ofPackage)
		}
	}
	for _, bom := range read.imports {
		u.addReading(bom, seen, ofPackage)
	}
}

// addLayer names the profiles of one POM of a model's line that would change what the model
// requires.
func (u unjudgedProfiles) addLayer(current layer, m *model, ofPackage bool) {
	// A profile that is active by default gives way to any other active profile of its POM, so
	// then every profile counts, whatever it holds.
	givesWay := slices.ContainsFunc(current.profiles, func(j judged) bool {
		return j.profile.Activation.ActiveByDefault.Boolean() && changesRequirements(j.profile, m, ofPackage)
	})
	for _, j := range current.profiles {
		if !givesWay && !changesRequirements(j.profile, m, ofPackage) {
			continue
		}
		reason := ""
		switch activation := j.profile.Activation; {
		case j.verdict == notRead:
			reason = "its condition is about the computer that builds"
		case j.verdict == noJavaLevel:
			reason = "the project states no Java level"
		case activation.JDK != "":
			u.limits.add(LimitJavaLevel, u.javaLevel)
		case !j.active && activation.Property.Name != "":
			reason = "its property counts as not set"
		}
		if reason != "" {
			u.limits.add(LimitRegistryProfilesNotJudged, fmt.Sprintf("%s: %s: %s", current.pom, profileName(j.profile), reason))
		}
	}
}

// findMembers records the coordinates of the project's files, so that a dependency on one is
// found before the registry is asked.
func (r *reader) findMembers(ctx context.Context, members []string) error {
	members = slices.Sorted(slices.Values(members))
	// The coordinates of a member can need its parents merged, when a property such as revision
	// stands in them. All resolutions of the same files share the answer.
	shared := r.source.parsed
	var set [sha256.Size]byte
	if shared != nil {
		set = shared.set(r.source.files, members)
		shared.mu.Lock()
		known := shared.members[set]
		shared.mu.Unlock()
		if known != nil {
			r.source.members = known
			return nil
		}
	}
	// The coordinates of one member can need another member: its parent, which does not have to
	// lie at its relativePath. So the members are known from the start by the artifactId that
	// their file writes, and the map of their coordinates fills while it is read: see nameCalled.
	found := map[coordinates]string{}
	r.source.members, r.source.unnamed = found, map[string][]string{}
	defer func() { r.source.unnamed = nil }()
	for _, member := range members {
		p, err := r.source.file(member)
		if err != nil {
			return err
		}
		artifact := string(p.project.ArtifactID)
		r.source.unnamed[artifact] = append(r.source.unnamed[artifact], member)
	}
	for _, member := range members {
		p, err := r.source.file(member)
		if err != nil {
			return err
		}
		c, err := r.coordinates(ctx, p)
		if err != nil {
			return fmt.Errorf("%s: %w", member, err)
		}
		if other, taken := found[c]; taken && other != member {
			return fmt.Errorf("%s and %s have the same coordinates %s", other, member, c)
		}
		found[c] = member
	}
	if shared != nil {
		shared.mu.Lock()
		shared.members[set] = found
		shared.mu.Unlock()
	}
	return nil
}

// nameCalled reads the coordinates of the members that write an artifactId and whose
// coordinates are not read yet. It is called before the registry is asked for a parent of that
// artifactId: a parent that is a file of the project is taken from the project, wherever it lies,
// and the registry is not asked for it. A member whose coordinates cannot be read is no such
// parent; its own turn says why.
func (r *reader) nameCalled(ctx context.Context, artifact string) {
	for _, member := range slices.Clone(r.source.unnamed[artifact]) {
		p, err := r.source.file(member)
		if err != nil {
			continue
		}
		c, err := r.coordinates(ctx, p)
		if err != nil {
			continue // also the member that is asking: it is not its own parent
		}
		if _, taken := r.source.members[c]; !taken {
			r.source.members[c] = member
		}
		r.source.unnamed[artifact] = slices.DeleteFunc(r.source.unnamed[artifact], func(other string) bool { return other == member })
	}
}

// addFiles adds the limits of the resolved file and of the files of the target that it inherits
// from.
func (l limits) addFiles(m *model, level, property string) {
	for _, current := range m.layers {
		if !current.pom.inTarget() {
			continue
		}
		prefix := current.pom.path + ": "
		for _, unread := range current.pom.unread {
			l.add(LimitDeclarationsNotRead, prefix+unread)
		}
		repositories := slices.Clone(current.pom.project.Repositories)
		for _, j := range current.profiles {
			subject := prefix + profileName(j.profile)
			switch {
			case j.verdict == notRead:
				l.add(LimitProfileConditionsNotRead, subject)
				continue
			case j.verdict == noJavaLevel:
				l.add(LimitJavaLevelUnknown, subject)
				continue
			case j.active:
				repositories = append(repositories, j.profile.Repositories...)
			case changesModel(j.profile):
				l.add(LimitProfilesNotActive, subject)
			}
			if j.profile.Activation.JDK != "" {
				l.add(LimitJavaLevel, m.pom.path+": "+level+" from "+property)
			}
		}
		for _, repository := range repositories {
			if address := publicAddress(m.text(string(repository.URL))); strings.TrimSuffix(address, "/")+"/" != Central {
				l.add(LimitRepositoriesNotContacted, prefix+address)
			}
		}
	}
}

// publicAddress removes what can hold a credential from a repository's address: everything
// before the last "@", then the query and the fragment. A password can hold any character, so the
// last "@" is the only safe end of it; an address with an "@" in its path loses its host instead.
func publicAddress(address string) string {
	scheme, rest, ok := strings.Cut(address, "://")
	if !ok {
		scheme, rest = "", address
	} else {
		scheme += "://"
	}
	rest = rest[strings.LastIndex(rest, "@")+1:]
	if end := strings.IndexAny(rest, "?#"); end >= 0 {
		rest = rest[:end]
	}
	return scheme + rest
}

// addImported names what was left out of the management of every BOM below a reading. A BOM's own
// declarations do not count: an import takes the management only.
func (l limits) addImported(from *reading, seen map[*reading]bool) {
	for _, bom := range from.imports {
		if seen[bom] {
			continue
		}
		seen[bom] = true
		for _, e := range bom.model.left {
			if e.kind == management || e.kind == bomImport {
				l.addEntry(e)
			}
		}
		l.addImported(bom, seen)
	}
}

// addEntry names an entry that was left out by the POM that holds it. Only what a file of the
// target holds is the project's own fault. An unset property in a public parent or BOM is not.
func (l limits) addEntry(e *entry) {
	kind := LimitRegistryDeclarationsNotRead
	if e.origin.inTarget() {
		kind = LimitDeclarationsNotRead
	}
	l.add(kind, fmt.Sprintf("%s: %s: %s", e.origin, e, e.reason))
}
