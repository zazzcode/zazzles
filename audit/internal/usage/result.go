package usage

import (
	"cmp"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
)

// location is one matched line.
type location struct {
	path string
	line int
}

func (l location) String() string { return l.path + ":" + strconv.Itoa(l.line) }

func compareLocation(a, b location) int {
	return cmp.Or(cmp.Compare(a.path, b.path), cmp.Compare(a.line, b.line))
}

// scanner holds one scan's state: limits, counters and every match, per dependency.
type scanner struct {
	req        Request
	root       string
	limits     Limits
	complete   bool
	limit      string
	considered int
	files      int
	skipped    int
	total      int64

	deps    []Dependency
	names   map[string]int   // dependency name to index
	aliases map[string][]int // a name a host writes for a dependency, to indexes
	bins    map[string][]int // command name to indexes

	// matches holds, per dependency, surface and location, the categories matched there.
	matches  []map[string]map[location]map[string]bool
	mentions []map[location]bool

	// Project-wide facts the guards read.
	dynamic     bool
	viewEngines []string
	declared    map[string]bool
	declaredIn  map[string]int
	localNames  map[string]bool
	opaque      map[string]bool
	unscanned   bool
	// undecodable is set by a text-extension file with a NUL byte that is not UTF-16.
	undecodable bool
}

func newScanner(req Request) *scanner {
	limits := req.Limits
	if limits.Files <= 0 {
		limits.Files = DefaultLimits.Files
	}
	if limits.FileBytes <= 0 {
		limits.FileBytes = DefaultLimits.FileBytes
	}
	if limits.TotalBytes <= 0 {
		limits.TotalBytes = DefaultLimits.TotalBytes
	}
	s := &scanner{req: req, limits: limits, complete: true, names: map[string]int{}, aliases: map[string][]int{},
		bins: map[string][]int{}, declared: map[string]bool{}, declaredIn: map[string]int{}, localNames: map[string]bool{},
		opaque: map[string]bool{}}
	for _, d := range req.Dependencies {
		if d.Name == "" {
			continue
		}
		if _, seen := s.names[d.Name]; seen {
			continue
		}
		i := len(s.deps)
		s.deps = append(s.deps, d)
		s.names[d.Name] = i
		s.matches = append(s.matches, map[string]map[location]map[string]bool{})
		s.mentions = append(s.mentions, map[location]bool{})
		for _, alias := range aliasesOf(d.Name) {
			s.aliases[alias] = append(s.aliases[alias], i)
		}
		for _, bin := range d.Bins {
			if bin != "" && !slices.Contains(s.bins[bin], i) {
				s.bins[bin] = append(s.bins[bin], i)
			}
		}
	}
	for _, name := range req.Declared {
		s.declared[name] = true
	}
	return s
}

// add records a category 1 to 6 match.
func (s *scanner) add(dep int, path string, line int, surface, category string) {
	bySurface := s.matches[dep][surface]
	if bySurface == nil {
		bySurface = map[location]map[string]bool{}
		s.matches[dep][surface] = bySurface
	}
	at := location{path, line}
	if bySurface[at] == nil {
		bySurface[at] = map[string]bool{}
	}
	bySurface[at][category] = true
}

func (s *scanner) mention(dep int, path string, line int) {
	s.mentions[dep][location{path, line}] = true
}

// dependency returns the index of the dependency a specifier names: the specifier itself, or
// the package name it starts with (N/sub).
func (s *scanner) dependency(spec string) (int, bool) {
	if i, ok := s.names[spec]; ok {
		return i, true
	}
	if name := packageName(spec); name != spec {
		i, ok := s.names[name]
		return i, ok
	}
	return 0, false
}

// packageName is the package a module specifier names: its first segment, or its first two
// for a scoped name; "" for a relative or absolute path.
func packageName(spec string) string {
	if spec == "" || strings.HasPrefix(spec, ".") || strings.HasPrefix(spec, "/") {
		return ""
	}
	parts := strings.SplitN(spec, "/", 3)
	if strings.HasPrefix(spec, "@") {
		if len(parts) < 2 {
			return spec
		}
		return parts[0] + "/" + parts[1]
	}
	return parts[0]
}

// result decides each dependency's status from its matches and the guards.
func (s *scanner) result() Result {
	categories := slices.Clone(Categories)
	if s.unscanned {
		categories = slices.DeleteFunc(categories, func(c string) bool { return c == CategoryConfigKey })
	}
	out := Result{Schema: Schema, Confidence: Confidence, Complete: s.complete, Files: s.files, Skipped: s.skipped,
		Categories: categories, Dependencies: map[string]DependencyResult{}}
	if !s.complete {
		out.Limit = s.limit
	}
	for i, d := range s.deps {
		r := DependencyResult{}
		for _, surface := range SurfaceOrder {
			found := s.matches[i][surface]
			if len(found) == 0 {
				continue
			}
			if r.Surfaces == nil {
				r.Surfaces = map[string]Surface{}
			}
			r.Surfaces[surface] = summarize(found)
		}
		if len(r.Surfaces) > 0 {
			r.Members = s.memberSamples(d, i)
			r.Status = StatusReferenced
			out.Dependencies[d.Name] = r
			continue
		}
		r.Guards = s.guards(d, i, len(categories) == len(Categories) && !s.undecodable)
		if len(r.Guards) == 0 {
			r.Status, r.InstallScriptUnknown = StatusNotFound, d.InstallScriptUnknown
		} else {
			r.Status = StatusInconclusive
		}
		if slices.Contains(r.Guards, GuardMentionOnly) {
			r.Mentions = firstLocations(slices.Collect(maps.Keys(s.mentions[i])))
		}
		out.Dependencies[d.Name] = r
	}
	return out
}

// memberSamples lists, for each manifest that declares the dependency, the samples of each
// surface in that member's order when it differs from the project's: a nested manifest's own
// directory first, and for the root manifest, when a nested one declares the dependency too,
// the locations outside every nested declaring directory first. Each group keeps path order.
func (s *scanner) memberSamples(d Dependency, index int) map[string]map[string][]string {
	dirOf := func(member string) string { return path.Join(s.req.Root, member) }
	rootDir := path.Clean(s.req.Root)
	var nested []string
	for _, member := range d.Members {
		if dir := dirOf(member); dir != rootDir {
			nested = append(nested, dir)
		}
	}
	if len(nested) == 0 {
		return nil
	}
	under := func(dir, file string) bool { return dir == "." || strings.HasPrefix(file, dir+"/") }
	out := map[string]map[string][]string{}
	for _, member := range d.Members {
		dir := dirOf(member)
		first := func(file string) bool { return under(dir, file) }
		if dir == rootDir {
			first = func(file string) bool {
				return !slices.ContainsFunc(nested, func(n string) bool { return under(n, file) })
			}
		}
		for _, surface := range SurfaceOrder {
			found := s.matches[index][surface]
			if len(found) == 0 {
				continue
			}
			at := slices.Collect(maps.Keys(found))
			slices.SortFunc(at, compareLocation)
			sample := head(append(slices.DeleteFunc(slices.Clone(at), func(l location) bool { return !first(l.path) }),
				slices.DeleteFunc(slices.Clone(at), func(l location) bool { return first(l.path) })...))
			if slices.Equal(sample, head(at)) {
				continue
			}
			if out[dir] == nil {
				out[dir] = map[string][]string{}
			}
			out[dir][surface] = sample
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func summarize(found map[location]map[string]bool) Surface {
	at := slices.Collect(maps.Keys(found))
	files := map[string]bool{}
	seen := map[string]bool{}
	for _, l := range at {
		files[l.path] = true
		for c := range found[l] {
			seen[c] = true
		}
	}
	var categories []string
	for _, c := range Categories {
		if seen[c] {
			categories = append(categories, c)
		}
	}
	return Surface{Count: len(at), Files: len(files), Where: firstLocations(at), Categories: categories}
}

// firstLocations is the first three locations in path order, as path:line strings.
func firstLocations(at []location) []string {
	slices.SortFunc(at, compareLocation)
	return head(at)
}

// head is the first three locations of a list already in the order to show.
func head(at []location) []string {
	var out []string
	for i, l := range at {
		if i == MaxLocations {
			break
		}
		out = append(out, l.String())
	}
	return out
}
