package mavenplan

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"sync"

	"example.test/resolver/maven"
	"example.test/resolver/mavenproject"
	"example.test/resolver/mavenversion"
)

// live resolves the project after a change.
type live struct {
	registry *counted
	files    map[string][]byte
	members  []mavenproject.Member
	paths    []string // the files of the members
	facts    Facts
	start    map[string]*module // the modules without a change, by path
	parsed   *maven.Parsed      // the files that were parsed, for every trial
}

// module is one module as it was resolved.
type module struct {
	own     string // name@version of the module itself
	held    map[string]held
	gaps    []string
	limits  []maven.Limit
	misfits []Misfit // the edges that do not fit, without the module's path
	lost    []maven.Value
	reads   []string // only for a module without a change
	origins []maven.Origin
}

// held is what a module has of one package.
type held struct {
	versions []string // sorted by Maven's order
	scope    string
}

func newLive(registry maven.Registry, files map[string][]byte, project mavenproject.Project, facts Facts) *live {
	l := &live{registry: &counted{Registry: registry, asked: map[string]bool{}}, files: files, members: project.Members, facts: facts, parsed: maven.NewParsed()}
	for _, m := range project.Members {
		l.paths = append(l.paths, m.File)
	}
	return l
}

// look resolves the modules that the changes reach, or all. It returns the copies of the project
// without its own modules: their versions are the project's, and nobody is asked about them. gaps
// is what could not be read and could be before.
// looked is what a look at the project gives.
type looked struct {
	copies  map[Copy]held
	gaps    []string
	misfits []Misfit
	lost    []Lost
}

func (l *live) look(ctx context.Context, changes []Setting, whole bool) (looked, error) {
	modules, err := l.modules(ctx, changes, whole)
	if err != nil {
		return looked{}, err
	}
	before := l.start
	if before == nil {
		l.start = modules
	}
	own := map[string]bool{}
	for _, of := range []map[string]*module{l.start, modules} {
		for _, m := range of {
			own[m.own] = true
		}
	}
	copies, gaps := map[Copy]held{}, []string{}
	misfits := []Misfit{}
	var lost []Lost
	for _, member := range l.members {
		m := modules[member.Path]
		for _, v := range m.lost {
			lost = append(lost, Lost{member.Path, l.valueOf(v)})
		}
		for _, misfit := range m.misfits {
			misfit.Module = member.Path
			misfits = append(misfits, misfit)
		}
		for name, h := range m.held {
			h.versions = slices.DeleteFunc(slices.Clone(h.versions), func(v string) bool { return own[name+"@"+v] })
			if len(h.versions) > 0 {
				copies[Copy{member.Path, name}] = h
			}
		}
		for _, gap := range m.gaps {
			if before == nil || !slices.Contains(before[member.Path].gaps, gap) {
				gaps = append(gaps, member.Path+": "+gap)
			}
		}
	}
	sortMisfits(misfits)
	return looked{copies, gaps, misfits, lost}, nil
}

// failure says why a look gave nothing.
func failure(err error) (reason, detail string) {
	var unreadable *maven.Unreadable
	if errors.As(err, &unreadable) {
		return ReasonRegistryUnreadable, err.Error()
	}
	return ReasonFailed, err.Error()
}

// modules returns every module after the changes. A module that reads no changed file is the one
// of the start.
func (l *live) modules(ctx context.Context, changes []Setting, whole bool) (map[string]*module, error) {
	files, err := l.changed(changes)
	if err != nil {
		return nil, err
	}
	result := map[string]*module{}
	for _, member := range l.members {
		if len(changes) > 0 && !whole && !l.reaches(member, changes) {
			result[member.Path] = l.start[member.Path]
			continue
		}
		options := maven.Options{Files: files, Members: l.paths, Parsed: l.parsed}
		var m *module
		if len(changes) == 0 {
			// One resolution gives the graph and where its versions come from.
			found, err := maven.Explain(ctx, l.registry, member.File, options)
			if err != nil {
				return nil, err
			}
			m = newModule(found.Graph, found.Limits)
			m.reads, m.origins = found.Reads, found.Origins
		} else {
			graph, limits, err := maven.Resolve(ctx, l.registry, member.File, options)
			if err != nil {
				return nil, err
			}
			m = newModule(graph, limits)
		}
		result[member.Path] = m
	}
	return result, nil
}

func (l *live) changed(changes []Setting) (map[string][]byte, error) {
	files := l.files
	for _, c := range changes {
		var err error
		if files, err = maven.Apply(files, c.Value.asMaven(), c.To); err != nil {
			return nil, err
		}
	}
	return files, nil
}

func (l *live) reaches(member mavenproject.Member, changes []Setting) bool {
	return slices.ContainsFunc(changes, func(c Setting) bool {
		return slices.Contains(l.start[member.Path].reads, c.Value.Manifest)
	})
}

func newModule(graph maven.Graph, limits []maven.Limit) *module {
	m := &module{own: graph.Name + "@" + graph.Version, held: map[string]held{}, limits: limits, misfits: misfitsOf(graph), lost: graph.Unversioned}
	for _, n := range graph.Nodes {
		h := m.held[n.Name]
		h.versions = append(h.versions, n.Version)
		slices.SortFunc(h.versions, mavenversion.Compare)
		if h.scope == "" || h.scope == n.Scope {
			h.scope = n.Scope
		} else {
			h.scope += " " + n.Scope
		}
		m.held[n.Name] = h
		if n.Missing != "" {
			m.gaps = append(m.gaps, "Maven Central does not hold "+n.Missing)
		}
	}
	for _, limit := range limits {
		if limit.Kind == maven.LimitDeclarationsNotRead {
			m.gaps = append(m.gaps, limit.Subjects...)
		}
	}
	return m
}

// sources returns the values behind the open copies of a look.
func (l *live) sources(ctx context.Context, changes []Setting, open []Copy) []Sources {
	files, err := l.changed(changes)
	found := map[string]*module{}
	explain := func(member mavenproject.Member) (*module, error) {
		if err != nil || !l.reaches(member, changes) {
			return l.start[member.Path], err
		}
		if m := found[member.Path]; m != nil {
			return m, nil
		}
		options := maven.Options{Files: files, Members: l.paths, Parsed: l.parsed}
		explanation, err := maven.Explain(ctx, l.registry, member.File, options)
		if err != nil {
			return nil, err
		}
		m := newModule(explanation.Graph, explanation.Limits)
		m.origins = explanation.Origins
		found[member.Path] = m
		return m, nil
	}
	result := []Sources{}
	for _, c := range open {
		member := l.members[slices.IndexFunc(l.members, func(m mavenproject.Member) bool { return m.Path == c.Module })]
		s := Sources{Copy: c}
		m, err := explain(member)
		if err != nil {
			s.Reason = err.Error()
			result = append(result, s)
			continue
		}
		i, ok := slices.BinarySearchFunc(m.origins, c.Package, func(o maven.Origin, name string) int { return cmp.Compare(o.Package, name) })
		if ok {
			s.Reason = m.origins[i].Reason
			if raise := m.origins[i].Raise; raise != nil {
				v := l.valueOf(*raise)
				s.Raise = &v
			}
			for _, pin := range m.origins[i].Pins {
				s.Pins = append(s.Pins, l.valueOf(pin))
			}
		}
		result = append(result, s)
	}
	return result
}

func (l *live) valueOf(v maven.Value) Value {
	value := Value{Manifest: v.File, Section: v.Section, Name: v.Name, Type: v.Type, Classifier: v.Classifier, Profile: v.Profile, Text: v.Text, Line: v.Line,
		Artifact: v.Artifact, Readers: v.Readers, Own: v.Own, InUse: v.InUse}
	if len(value.Readers) == 1 && value.Readers[0] == value.Artifact {
		value.Readers = nil // One reader is the artifact itself.
	}
	if v.Keep != nil {
		value.Keep = &Kept{Scope: v.Keep.Scope, Exclusions: v.Keep.Exclusions}
	}
	return value
}

func (v Value) asMaven() maven.Value {
	value := maven.Value{File: v.Manifest, Section: v.Section, Name: v.Name, Type: v.Type, Classifier: v.Classifier, Profile: v.Profile, Text: v.Text, Line: v.Line,
		Artifact: v.Artifact, Own: v.Own}
	if v.Keep != nil {
		value.Keep = &maven.Managed{Scope: v.Keep.Scope, Exclusions: v.Keep.Exclusions}
	}
	return value
}

// counted is a registry that counts the documents that were asked for.
type counted struct {
	maven.Registry
	mu    sync.Mutex
	asked map[string]bool
}

func (c *counted) Document(ctx context.Context, path string) ([]byte, bool, error) {
	c.mu.Lock()
	c.asked[path] = true
	c.mu.Unlock()
	return c.Registry.Document(ctx, path)
}

func (c *counted) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.asked)
}
