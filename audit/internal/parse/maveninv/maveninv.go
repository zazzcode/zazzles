// Package maveninv joins an inventory of Maven packages with OSV-Scanner's findings for it: scope,
// directness and paths come from the inventory, and every package of the inventory must be one that
// OSV-Scanner examined.
package maveninv

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/osvscanner"
)

// NotExamined is how many packages of the inventory OSV-Scanner did not list. The records that were
// found are returned with it.
type NotExamined int

func (n NotExamined) Error() string {
	return fmt.Sprintf("OSV-Scanner did not examine %d packages of the inventory", int(n))
}

// Libraries returns the vulnerable packages of an inventory. The policy decides which releases are too
// young to be a fix target; its zero value admits all.
func Libraries(raw []byte, i inventory.Inventory, scope string, policy facts.ReleaseAgePolicy) ([]model.Library, error) {
	rows, err := osvscanner.ReadMaven(raw)
	if err != nil {
		return nil, err
	}
	examined := map[string][]model.Advisory{}
	for _, row := range rows {
		examined[row.Name+"@"+row.Version] = row.Advisories
	}
	missing := 0
	known := map[string]bool{}
	for _, p := range Packages(i, "all") {
		id := p.Name + "@" + p.Version
		known[id] = true
		if _, ok := examined[id]; !ok {
			missing++
		}
	}
	for _, row := range rows {
		if len(row.Advisories) > 0 && !known[row.Name+"@"+row.Version] {
			return nil, fmt.Errorf("OSV-Scanner reported a vulnerable package that the inventory does not list: %s", model.CleanText(row.Name))
		}
	}
	walks := newWalks(i, scope)
	whole := walks
	if scope == "prod" {
		whole = newWalks(i, "all")
	}
	unreached := slices.ContainsFunc(i.Limits, func(l inventory.Limit) bool { return l.Kind == inventory.PathsUnknown })
	libraries := []model.Library{}
	var unlisted []string
	for _, p := range Packages(i, scope) {
		id := p.Name + "@" + p.Version
		if len(examined[id]) == 0 {
			continue
		}
		l := model.Library{Name: p.Name, Version: p.Version, Scope: p.Scope, Direct: p.Direct, Advisories: examined[id]}
		var paths []model.Path
		total := 0
		for n, w := range walks {
			if w.count[id] == 0 && w.names[id] != "" {
				w = whole[n] // Only a development package brings it in, so its path leads through that one.
			}
			paths = append(paths, w.paths(id)...)
			total = min(total+w.count[id], maxCount)
		}
		l.SetPaths(paths)
		l.PathCount = total
		l.DirectnessUnknown = unreached && total == 0
		n := slices.IndexFunc(i.Releases, func(r inventory.Releases) bool { return r.Name == l.Name })
		if n < 0 {
			unlisted = append(unlisted, model.CleanText(l.Name))
			continue
		}
		l.Fix, _ = agedFix(l, i.Releases[n], policy)
		libraries = append(libraries, l)
	}
	if len(unlisted) > 0 {
		return nil, fmt.Errorf("the saved inventory has no list of releases for %s, so no fix target can be given; audit the project again", strings.Join(slices.Compact(unlisted), ", "))
	}
	model.SortLibraries(libraries)
	if missing > 0 {
		return libraries, NotExamined(missing)
	}
	return libraries, nil
}

// Affected names the packages with an advisory in OSV-Scanner's output, sorted. It is empty for
// output that cannot be read.
func Affected(raw []byte) []string {
	rows, _ := osvscanner.ReadMaven(raw)
	var names []string
	for _, row := range rows {
		if len(row.Advisories) > 0 {
			names = append(names, row.Name)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// publishedFix gives a library the lowest release of the registry that may take the place of the
// installed version and lies outside the ranges of the advisories that decide. An advisory decides
// when it names a fixed version and some such release is outside its ranges. The others stay
// unresolved. Without a deciding advisory, or a release that clears them all, there is no target.
//
// rests names the releases that the answer rests on: the target, or, without one, the lowest release that clears
// each deciding advisory. Rule: without any of the other releases, the answer is the same.
func publishedFix(l model.Library, releases []string) (fix model.Fix, rests []string) {
	candidates := laterReleases(l.Version, releases)
	deciding := slices.DeleteFunc(slices.Clone(l.Advisories), func(a model.Advisory) bool {
		return !slices.ContainsFunc(candidates, func(r string) bool { return resolves(l.Version, a, r) })
	})
	n := slices.IndexFunc(candidates, func(r string) bool {
		return !slices.ContainsFunc(deciding, func(a model.Advisory) bool { return !LeavesOut(a, r) })
	})
	fix = model.Fix{Source: "tool", Change: "unknown", Unresolved: []string{}}
	switch {
	case len(deciding) > 0 && n >= 0:
		fix.Available, fix.Package, fix.Target = true, l.Name, candidates[n]
		fix.Change = model.MavenVersions.Change(l.Version, fix.Target)
		rests = []string{fix.Target}
	default:
		for _, a := range deciding {
			rests = append(rests, candidates[slices.IndexFunc(candidates, func(r string) bool { return LeavesOut(a, r) })])
		}
	}
	for _, a := range l.Advisories {
		if fix.Target == "" || !clears(a, fix.Target) {
			fix.Unresolved = append(fix.Unresolved, a.IDs[0])
		}
	}
	return fix, rests
}

// laterReleases are the releases that may take the place of the installed version, the lowest first.
func laterReleases(installed string, releases []string) []string {
	later := slices.DeleteFunc(slices.Clone(releases), func(r string) bool {
		return !model.MavenEligible(installed, r) || model.MavenCompare(r, installed) <= 0
	})
	slices.SortStableFunc(later, model.MavenCompare)
	return later
}

// resolves reports whether an advisory that names a fixed version for the installed one leaves a release out. It
// makes the advisory decide. It asks less than clears: another range that holds the installed version can end in no fixed version.
func resolves(installed string, a model.Advisory, version string) bool {
	return namesFix(installed, a) && LeavesOut(a, version)
}

// clears reports whether a release clears an advisory of the installed version. Patched is empty when a
// range that holds the installed version ends in no fixed version.
func clears(a model.Advisory, version string) bool { return a.Patched != "" && LeavesOut(a, version) }

// LeavesOut reports whether the ranges of the advisory could be read and none holds the version.
func LeavesOut(a model.Advisory, version string) bool {
	inside, understood := model.MavenMatchRange(version, a.Affected)
	return understood && !inside
}

// Facts is what the saved evidence says about the advisories of a package that stay open, and about one
// later release. It has no words, and a report prints it without a conclusion of its own.
type Facts struct {
	// Each unresolved advisory is in one of these counts. "Here" is the fix target, or the installed
	// version when there is none.
	Unread       int // no range that Audit can read
	Outside      int // its ranges do not hold the version here
	Named        int // it names a fixed version for the installed version, and still holds the version here
	Untold       int // as Named, but no release list is there and a release was left out as too new, so what clears it is not known
	Later        int // it names a fixed version above the version here, only for another range
	NoEnd        int // a range has no end, and none that ends above the version here has a fixed version
	LastAffected int // its last range ends in a last affected version
	// LastVersions has the last affected versions of LastAffected, each once, in order.
	LastVersions []string
	// Cleared counts the advisories of Named that a later release of the list clears, young or old. Together is
	// set when one such release clears all of Named.
	Cleared  int
	Together bool
	// Clear is set when no range of any advisory of the installed version holds the version here.
	Clear bool
	// Listed is set when the release list of the package was there to read. Without it, nothing below is known.
	Listed bool
	// Next is the newest release that may follow the installed one, of the lowest major line above the version
	// here whose newest such release no range of any advisory of the installed version holds. It is "" for
	// none, and when Clear is set.
	Next string
	// Line is the major number of Next.
	Line string
	// Change is the step from the installed version to Next.
	Change string
	// Newest is the newest release that may follow the installed version, when there is no Next. Then a range
	// holds it, and the newest release of every lower line. Without Next and Newest, there is no later release of the kind.
	Newest string
	// OtherKind is set when there is no Next, and the newest later stable release that may not follow the
	// installed version, because of its kind, is outside every range.
	OtherKind bool
}

// FactsOf reads the advisories of a package against its saved releases, which it finds by name.
// Rule: Next is tested against every advisory of the installed version, so that it never brings back what the
// target cleared. The run did not ask for the advisories of Next itself, so nothing here says that it has none.
// Rule: what the releases clear is asked of the list and the ranges, never of Fix.TooNew, which does not hold every young release.
func FactsOf(l model.Library, releases map[string][]string) Facts {
	here := cmp.Or(l.Fix.Target, l.Version)
	outside := func(version string) bool {
		return !slices.ContainsFunc(l.Advisories, func(a model.Advisory) bool { return !LeavesOut(a, version) })
	}
	f := Facts{Clear: outside(here)}
	versions, listed := releases[l.Name]
	var named []model.Advisory
	for _, a := range l.Advisories {
		if before := f.Named; l.Fix.Target == "" || slices.Contains(l.Fix.Unresolved, a.IDs[0]) {
			if f.count(l.Version, here, a); f.Named > before {
				named = append(named, a)
			}
		}
	}
	if !listed && len(l.Fix.TooNew) > 0 {
		f.Named, f.Untold = 0, f.Named
	}
	candidates := laterReleases(l.Version, versions)
	for _, a := range named {
		if slices.ContainsFunc(candidates, func(r string) bool { return LeavesOut(a, r) }) {
			f.Cleared++
		}
	}
	f.Together = len(named) > 0 && slices.ContainsFunc(candidates, func(r string) bool {
		return !slices.ContainsFunc(named, func(a model.Advisory) bool { return !LeavesOut(a, r) })
	})
	slices.SortFunc(f.LastVersions, model.MavenCompare)
	f.LastVersions = slices.Compact(f.LastVersions)
	if f.Listed = listed; f.Clear {
		return f
	}
	var later, others []string
	for _, r := range versions {
		switch {
		case !model.MavenIsVersion(r) || model.MavenPreRelease(r) || model.MavenCompare(r, here) <= 0:
		case model.MavenEligible(l.Version, r):
			later = append(later, r)
		default:
			others = append(others, r)
		}
	}
	slices.SortStableFunc(later, model.MavenCompare)
	for n, r := range later {
		newest := n+1 == len(later) || model.MavenChange(r, later[n+1]) == "major" // of its line
		if newest && outside(r) {
			f.Next = r
			break
		}
	}
	switch {
	case f.Next != "":
		f.Line = f.Next[:len(f.Next)-len(strings.TrimLeft(f.Next, "0123456789"))]
		f.Change = model.MavenVersions.Change(l.Version, f.Next)
		return f
	case len(later) > 0:
		f.Newest = later[len(later)-1]
	}
	f.OtherKind = len(others) > 0 && outside(slices.MaxFunc(others, model.MavenCompare))
	return f
}

// count puts one advisory in its case.
func (f *Facts) count(installed, here string, a model.Advisory) {
	if _, understood := model.MavenMatchRange(here, a.Affected); !understood {
		f.Unread++
		return
	}
	if LeavesOut(a, here) {
		f.Outside++
		return
	}
	if namesFix(installed, a) {
		f.Named++
		return
	}
	last, open := "", false
	for part := range strings.SplitSeq(a.Affected, "||") {
		end, fixed := rangeEnd(part)
		switch {
		case end == "":
			open = true
		case model.MavenCompare(end, here) < 0 || fixed && model.MavenCompare(end, here) == 0:
		case fixed:
			f.Later++
			return
		case last == "" || model.MavenCompare(end, last) > 0:
			last = end
		}
	}
	if open {
		f.NoEnd++
		return
	}
	f.LastAffected++
	f.LastVersions = append(f.LastVersions, last)
}

// rangeEnd is the version that ends a range, and whether it is the fixed one, which the reader writes as
// "<X", or the last affected one, "<=X". It is "" for a range without an end.
func rangeEnd(part string) (end string, fixed bool) {
	_, end, _ = strings.Cut(part, "<")
	end, last := strings.CutPrefix(end, "=")
	end = strings.TrimSpace(end)
	return end, end != "" && !last
}

// NamesFix reports whether an advisory of the library names a fixed version for it.
func NamesFix(l model.Library) bool {
	return slices.ContainsFunc(l.Advisories, func(a model.Advisory) bool { return namesFix(l.Version, a) })
}

// namesFix reports whether a range of the advisory that holds the installed version ends in a
// fixed version.
func namesFix(installed string, a model.Advisory) bool {
	for part := range strings.SplitSeq(a.Affected, "||") {
		if inside, _ := model.MavenMatchRange(installed, part); inside {
			if _, fixed := rangeEnd(part); fixed {
				return true
			}
		}
	}
	return false
}

// Provided names the packages, by name and version, that a module needs with a scope that expects the
// server to supply them. The text is the build tool's own scope, with "in part" when another module needs
// the package with another scope.
func Provided(i inventory.Inventory) map[string]string {
	scopes := map[string][]string{}
	for _, m := range i.Modules {
		for _, p := range m.Packages {
			if !slices.Contains(scopes[p.ID()], p.Scope) {
				scopes[p.ID()] = append(scopes[p.ID()], p.Scope)
			}
		}
	}
	marks := map[string]string{}
	for id, all := range scopes {
		for _, scope := range all {
			if scope == "provided" || scope == "system" {
				marks[id] = scope
				if len(all) > 1 {
					marks[id] += " in part"
				}
			}
		}
	}
	return marks
}

// Packages lists every package of the requested scope once, by name and version. A package is
// development when it is in every module that holds it, and direct when a module declares it.
func Packages(i inventory.Inventory, scope string) []model.LockedPackage {
	found := map[string]*model.LockedPackage{}
	for _, m := range i.Modules {
		for _, p := range m.Packages {
			row := found[p.ID()]
			if row == nil {
				row = &model.LockedPackage{Name: p.Name, Version: p.Version, Scope: "dev"}
				found[p.ID()] = row
			}
			if !p.Dev {
				row.Scope = "prod"
			}
			row.Direct = row.Direct || p.Direct && inScope(p, scope)
		}
	}
	rows := []model.LockedPackage{}
	for _, row := range found {
		if scope == "all" || row.Scope == scope {
			rows = append(rows, *row)
		}
	}
	slices.SortFunc(rows, func(a, b model.LockedPackage) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Version, b.Version))
	})
	return rows
}

// inScope reports whether a module's package counts in an audit of the scope.
func inScope(p inventory.Package, scope string) bool { return scope != "prod" || !p.Dev }

const (
	maxPaths = 5
	maxCount = 1 << 30
)

// walk holds the shortest routes from the declarations of one module. A module's edges are walked
// alone, because Maven chooses the versions of each module alone.
type walk struct {
	module string
	names  map[string]string   // the name of each package in scope
	next   map[string][]string // sorted, "" for the module itself
	before map[string][]string // the packages one step before, on a shortest route
	length map[string]int      // the steps of the shortest route
	count  map[string]int      // the number of shortest routes
}

func newWalks(i inventory.Inventory, scope string) []*walk {
	var walks []*walk
	for _, m := range i.Modules {
		walks = append(walks, newWalk(m, scope))
	}
	return walks
}

func newWalk(m inventory.Module, scope string) *walk {
	w := &walk{module: m.Path, names: map[string]string{}, next: map[string][]string{}, before: map[string][]string{},
		length: map[string]int{"": 0}, count: map[string]int{"": 1}}
	for _, p := range m.Packages {
		if inScope(p, scope) {
			w.names[p.ID()] = p.Name
		}
	}
	for _, e := range m.Edges {
		// An edge back to the module itself is on no route to a package.
		if w.names[e.To] != "" && (e.From == "" || w.names[e.From] != "") {
			w.next[e.From] = append(w.next[e.From], e.To)
		}
	}
	for from := range w.next {
		slices.Sort(w.next[from])
		w.next[from] = slices.Compact(w.next[from])
	}
	for queue := []string{""}; len(queue) > 0; queue = queue[1:] {
		from := queue[0]
		for _, to := range w.next[from] {
			if _, seen := w.length[to]; !seen {
				w.length[to] = w.length[from] + 1
				queue = append(queue, to)
			}
			if w.length[to] == w.length[from]+1 {
				w.before[to] = append(w.before[to], from)
				w.count[to] = min(w.count[to]+w.count[from], maxCount)
			}
		}
	}
	return w
}

// paths returns the first shortest routes to a package, as names in the order of the route.
func (w *walk) paths(target string) []model.Path {
	if w.count[target] == 0 {
		return nil
	}
	// The packages on some shortest route. Every step of the walk below stays on them, so it never
	// has to turn back.
	on := map[string]bool{target: true}
	for level := []string{target}; len(level) > 0; {
		above := map[string]bool{}
		for _, id := range level {
			for _, from := range w.before[id] {
				on[from], above[from] = true, true
			}
		}
		level = slices.Collect(maps.Keys(above))
	}
	var out []model.Path
	var step func(id string, chain []string)
	step = func(id string, chain []string) {
		if id == target {
			out = append(out, model.Path{Workspace: w.module, Chain: slices.Clone(chain)})
			return
		}
		for _, to := range w.next[id] {
			if len(out) < maxPaths && on[to] && w.length[to] == w.length[id]+1 {
				step(to, append(chain, w.names[to]))
			}
		}
	}
	step("", nil)
	return out
}
