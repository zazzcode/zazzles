// Package yarn joins OSV-Scanner's findings for a yarn.lock with the lockfile's own graph: scope,
// paths and directness come from the member manifests' roots and the lockfile's edges (D-7), and
// every registry copy the reader finds must be a row OSV-Scanner examined (D-6).
package yarn

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/osvscanner"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// ScopeRule is the project's scope_rule for a Yarn project.
const ScopeRule = "manifest roots and lockfile graph"

// NotExamined is the cross-check failure: registry copies the reader found that OSV-Scanner did
// not list. The records that were found are returned with it.
type NotExamined struct {
	Count int
	// Renamed counts the missing copies whose lockfile key names another package than the one
	// they resolve to: OSV-Scanner names a row by the key, the reader by the resolved package.
	Renamed int
}

func (e NotExamined) Error() string {
	msg := fmt.Sprintf("OSV-Scanner did not examine %d locked packages", e.Count)
	if e.Renamed > 0 {
		msg += fmt.Sprintf("; %d of them resolve to a package other than the name in yarn.lock", e.Renamed)
	}
	return msg
}

// memberPrefix marks a workspace member's node. It is the prefix pnpm's importer nodes use, so
// the copy graph's readers name a member's manifest the same way for both.
const memberPrefix = pnpm.ImporterPrefix

// node is one installed copy, keyed by name and version, or one workspace member.
type node struct {
	key, name, version       string
	member                   bool
	local, link              bool   // a followed file:, portal: or link: package (Audit 23 D-5)
	source                   bool   // a git or URL package: reached for its scope, never a copy
	origin, commit, id       string // a source's kind, commit and entry digest
	public                   bool
	patched                  bool // a project patch: advisories are matched on the unpatched version
	platforms, architectures []string
	edges                    []edge
}

type edge struct{ name, to string }

type root struct {
	member, name, rng, to string
	dev                   bool
}

// link is one declaration, of a member's package.json (from "") or of a lockfile entry, and
// what it resolves to: a node key, or the reason it is a gap (D-5). The scope and path walk
// reads the resolved ones; the copy graph keeps them all.
type link struct {
	from, member, name, rng, kind, to, reason string
}

// Link kinds, as the copy graph names them.
const (
	kindProd     = "prod"
	kindOptional = "optional"
	kindDev      = "dev"
)

type graph struct {
	lock    yarnlock.Lock
	decl    yarnlock.Declarations
	nodes   map[string]*node
	copies  []string        // registry copy keys, sorted
	renamed map[string]bool // copies whose lockfile key names another package
	roots   []root
	links   []link
	locals  []string // local package keys, sorted
	sources []string // git and URL package keys, in lockfile order
	// unlisted counts entries that are not read: exec:, a file: tarball, a local path that is
	// not followed, another protocol and a patch whose base entry is absent (Audit 23 D-8).
	unlisted int
	// entryNode is the node key of each lockfile entry, "" for an entry with no node.
	entryNode []string
}

// copy reports a registry copy: a node that is no member, local package or source.
func (n *node) copy() bool { return !n.member && !n.local && !n.source }

func read(lockData, declData []byte) (*graph, error) {
	lock, err := yarnlock.Read(lockData)
	if err != nil {
		return nil, fmt.Errorf("yarn.lock could not be read: %v", err)
	}
	decl, err := yarnlock.ReadDeclarations(declData)
	if err != nil {
		return nil, err
	}
	g := &graph{lock: lock, decl: decl, nodes: map[string]*node{}, renamed: map[string]bool{}}
	nodeOf := g.addCopies()
	g.entryNode = nodeOf
	g.addLocals(nodeOf)
	for _, m := range decl.Members {
		key := memberPrefix + m.Dir
		g.nodes[key] = &node{key: key, name: m.Name, member: true}
	}
	for i, e := range lock.Entries {
		if e.Kind == yarnlock.Workspace {
			if n := g.nodes[memberPrefix+e.Member]; n != nil {
				nodeOf[i] = n.key
			}
		}
	}
	// A member's declarations resolve from its locator and directory, an entry's dependencies
	// from its resolution, which picks the key Yarn bound a relative range to.
	resolve := func(target yarnlock.Target, gap string) (string, string) {
		switch {
		case gap != "":
			return "", gap
		case target.Entry < 0 && g.nodes[memberPrefix+target.Member] != nil:
			return memberPrefix + target.Member, ""
		case target.Entry < 0 || lock.Entries[target.Entry].Kind == yarnlock.Workspace && nodeOf[target.Entry] == "":
			return "", "unsupported_workspace_link"
		case nodeOf[target.Entry] == "":
			// An entry that is not read: no node.
			return "", "unsupported_resolution"
		}
		return nodeOf[target.Entry], ""
	}
	declare := func(from, member, kind string, deps map[string]string, lookup func(name, rng string) (yarnlock.Target, string)) {
		for _, name := range slices.Sorted(maps.Keys(deps)) {
			to, reason := resolve(lookup(name, deps[name]))
			g.links = append(g.links, link{from: from, member: member, name: name, rng: deps[name], kind: kind, to: to, reason: reason})
		}
	}
	for _, m := range decl.Members {
		lookup := func(name, rng string) (yarnlock.Target, string) { return lock.ResolveMember(m, name, rng, decl) }
		declare("", m.Dir, kindProd, m.Dependencies, lookup)
		declare("", m.Dir, kindOptional, m.Optional, lookup)
		declare("", m.Dir, kindDev, m.Development, lookup)
	}
	for i, e := range lock.Entries {
		// A link: package's dependencies are not installed and a source's are not walked.
		if n := g.nodes[nodeOf[i]]; n != nil && !n.member && !n.link && !n.source {
			lookup := func(name, rng string) (yarnlock.Target, string) {
				return lock.ResolveDependency(e.Resolution, name, rng, decl)
			}
			declare(n.key, "", kindProd, e.Dependencies, lookup)
			declare(n.key, "", kindOptional, e.Optional, lookup)
		}
	}
	for _, l := range g.links {
		switch {
		case l.to == "":
		case l.from != "":
			g.nodes[l.from].edges = append(g.nodes[l.from].edges, edge{l.name, l.to})
		default:
			// A member reached through a workspace link follows its own production roots.
			if l.kind != kindDev {
				member := g.nodes[memberPrefix+l.member]
				member.edges = append(member.edges, edge{l.name, l.to})
			}
			g.roots = append(g.roots, root{member: l.member, name: l.name, rng: l.rng, to: l.to, dev: l.kind == kindDev})
		}
	}
	for _, n := range g.nodes {
		slices.SortFunc(n.edges, func(a, b edge) int { return cmp.Or(strings.Compare(a.name, b.name), strings.Compare(a.to, b.to)) })
		n.edges = slices.Compact(n.edges)
	}
	slices.SortFunc(g.roots, func(a, b root) int {
		return cmp.Or(strings.Compare(a.member, b.member), strings.Compare(a.name, b.name), strings.Compare(a.to, b.to),
			cmp.Compare(boolInt(a.dev), boolInt(b.dev)), strings.Compare(a.rng, b.rng))
	})
	slices.Sort(g.copies)
	slices.Sort(g.locals)
	return g, nil
}

// addCopies adds one node per registry name and version, and maps each registry entry, and each
// patch whose base is present, to its copy. It returns the node key of each entry.
func (g *graph) addCopies() []string {
	nodeOf := make([]string, len(g.lock.Entries))
	for i, e := range g.lock.Entries {
		if e.Kind != yarnlock.Registry {
			continue
		}
		key := e.Name + "@" + e.Version
		if name, _ := yarnlock.SplitSpecifier(e.Descriptors[0]); g.lock.Format == yarnlock.V1 && name != e.Name && !aliased(e.Descriptors[0]) {
			g.renamed[key] = true
		}
		public := g.decl.RegistryPublic && (e.Source == yarnlock.Public || g.lock.Format == yarnlock.Berry && e.Source == yarnlock.Unknown)
		n := g.nodes[key]
		if n == nil {
			n = &node{key: key, name: e.Name, version: e.Version, public: public, platforms: e.Platforms, architectures: e.Architectures}
			g.nodes[key] = n
			g.copies = append(g.copies, key)
		}
		n.public = n.public && public
		nodeOf[i] = key
	}
	// A patch is the same copy as the entry it patches; a project patch makes it not public.
	for i, e := range g.lock.Entries {
		if e.Kind != yarnlock.Patch {
			continue
		}
		name, ref := yarnlock.SplitSpecifier(e.Base)
		version, ok := strings.CutPrefix(ref, "npm:")
		if n := g.nodes[name+"@"+version]; ok && n != nil && !n.member {
			nodeOf[i] = n.key
			if !e.BuiltinPatch {
				n.patched, n.public = true, false
			}
		}
	}
	return nodeOf
}

// aliased reports whether a v1 specifier is an npm: alias, whose key names the alias.
func aliased(spec string) bool {
	_, selector := yarnlock.SplitSpecifier(spec)
	rest, ok := strings.CutPrefix(selector, "npm:")
	return ok && len(rest) > 1 && strings.Contains(rest[1:], "@")
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// reach returns the nodes reached from the given roots.
func (g *graph) reach(roots []root) map[string]bool {
	seen := map[string]bool{}
	var queue []string
	for _, r := range roots {
		if !seen[r.to] {
			seen[r.to] = true
			queue = append(queue, r.to)
		}
	}
	for len(queue) > 0 {
		n := g.nodes[queue[0]]
		queue = queue[1:]
		for _, e := range n.edges {
			if !seen[e.to] {
				seen[e.to] = true
				queue = append(queue, e.to)
			}
		}
	}
	return seen
}

// scopes classifies every node but the members: prod when a production or optional root reaches
// it, dev when only development roots do, and prod when no root reaches it (recall first, D-7).
// It counts the copies no root reaches.
func (g *graph) scopes() (map[string]string, int) {
	var prodRoots, devRoots []root
	for _, r := range g.roots {
		if r.dev {
			devRoots = append(devRoots, r)
		} else {
			prodRoots = append(prodRoots, r)
		}
	}
	prod, dev := g.reach(prodRoots), g.reach(devRoots)
	scope := map[string]string{}
	unreached := 0
	for key, n := range g.nodes {
		switch {
		case n.member:
		case prod[key]:
			scope[key] = "prod"
		case dev[key]:
			scope[key] = "dev"
		default:
			scope[key] = "prod"
			if n.copy() {
				unreached++
			}
		}
	}
	return scope, unreached
}

// inScope returns the roots whose scope the requested scope includes.
func (g *graph) inScope(scope string) []root {
	return slices.DeleteFunc(slices.Clone(g.roots), func(r root) bool { return scope == "prod" && r.dev })
}

const maxPaths = 5

// paths returns, for each member, the shortest routes from its roots to a copy, at most five per
// member in chain order, and the number of shortest routes of all members.
func (g *graph) paths(roots []root, target string) ([]model.Path, int) {
	var out []model.Path
	total := 0
	for start := 0; start < len(roots); {
		end := start
		for end < len(roots) && roots[end].member == roots[start].member {
			end++
		}
		found, count := g.memberPaths(roots[start:end], target)
		out = append(out, found...)
		total = min(total+count, 1<<30)
		start = end
	}
	return out, total
}

func (g *graph) memberPaths(roots []root, target string) ([]model.Path, int) {
	dist := map[string]int{}
	count := map[string]int{}
	var queue []string
	// A name declared twice by one member (in dependencies and devDependencies, say) is one route.
	roots = slices.CompactFunc(slices.Clone(roots), func(a, b root) bool { return a.name == b.name && a.to == b.to })
	for _, r := range roots {
		if _, ok := dist[r.to]; !ok {
			dist[r.to] = 1
			queue = append(queue, r.to)
		}
		count[r.to]++
	}
	for i := 0; i < len(queue); i++ {
		n := g.nodes[queue[i]]
		for _, e := range n.edges {
			d, seen := dist[e.to]
			switch {
			case !seen:
				dist[e.to] = dist[n.key] + 1
				queue = append(queue, e.to)
				fallthrough
			case d == dist[n.key]+1:
				count[e.to] = min(count[e.to]+count[n.key], 1<<30)
			}
		}
	}
	length, ok := dist[target]
	if !ok {
		return nil, 0
	}
	// onPath holds the nodes that lie on some shortest route to the target.
	onPath := map[string]bool{target: true}
	for d := length - 1; d >= 1; d-- {
		for key, dk := range dist {
			if dk != d {
				continue
			}
			for _, e := range g.nodes[key].edges {
				if onPath[e.to] && dist[e.to] == d+1 {
					onPath[key] = true
				}
			}
		}
	}
	var out []model.Path
	var walk func(key string, chain []string)
	walk = func(key string, chain []string) {
		if len(out) == maxPaths {
			return
		}
		if key == target && len(chain) == length {
			out = append(out, model.Path{Workspace: roots[0].member, Chain: slices.Clone(chain)})
			return
		}
		for _, e := range g.nodes[key].edges {
			if onPath[e.to] && dist[e.to] == len(chain)+1 {
				walk(e.to, append(chain, e.name))
			}
		}
	}
	for _, r := range roots {
		if onPath[r.to] && dist[r.to] == 1 {
			walk(r.to, []string{r.name})
		}
	}
	return out, count[target]
}

// Libraries joins OSV-Scanner's records with the lockfile graph and cross-checks them. When the
// cross-check fails, the records found are returned with a NotExamined error.
func Libraries(raw, lockData, declData []byte, scope string) ([]model.Library, []string, error) {
	g, err := read(lockData, declData)
	if err != nil {
		return nil, nil, err
	}
	rows, err := osvscanner.ReadNPM(raw)
	if err != nil {
		return nil, nil, err
	}
	examined := map[string]bool{}
	for _, row := range rows {
		if row.Ecosystem == "npm" {
			examined[row.Name+"@"+row.Version] = true
		}
	}
	missing := NotExamined{}
	for _, key := range g.copies {
		if !examined[key] {
			missing.Count++
			if g.renamed[key] {
				missing.Renamed++
			}
		}
	}
	scopes, unreached := g.scopes()
	roots := g.inScope(scope)
	direct := map[string]bool{}
	for _, r := range roots {
		direct[r.to] = true
	}
	limits := slices.Clone(g.lock.Limits)
	if unreached > 0 {
		limits = append(limits, fmt.Sprintf("%d locked packages are reached from no declared root, likely installed peers; their scope is not known and they are reported as production", unreached))
	}
	if g.unlisted > 0 {
		limits = append(limits, fmt.Sprintf("%d locked packages are not read (exec:, a file: tarball, a local path Audit does not follow, another protocol or a patch without its base); they are not in the inventory", g.unlisted))
	}
	if len(g.sources) > 0 {
		limits = append(limits, fmt.Sprintf("%d locked packages come from git or a URL; their own dependencies are not followed", len(g.sources)))
	}
	if patched := len(slices.DeleteFunc(slices.Clone(g.copies), func(k string) bool { return !g.nodes[k].patched })); patched > 0 {
		limits = append(limits, fmt.Sprintf("%d patched copies: advisories are matched on the unpatched version", patched))
	}
	libraries := []model.Library{}
	other := 0
	reached := g.reach(g.roots)
	for _, row := range rows {
		if len(row.Advisories) == 0 {
			continue
		}
		key := row.Name + "@" + row.Version
		if n := g.nodes[key]; row.Ecosystem == "npm" && n != nil && n.copy() {
			l := model.Library{Name: n.name, Version: n.version, Scope: scopes[key], Direct: direct[key], Advisories: row.Advisories}
			p, count := g.paths(roots, key)
			l.SetPaths(p)
			l.PathCount = count
			libraries = append(libraries, l)
			continue
		}
		i, ok := g.otherEntry(row)
		if !ok {
			return nil, nil, fmt.Errorf("OSV-Scanner reported a vulnerable package that yarn.lock does not lock: %s", model.CleanText(row.Name))
		}
		e := g.lock.Entries[i]
		l := model.Library{Name: e.Name, Version: e.Version, Scope: "prod", Paths: []model.Path{}, DirectnessUnknown: true, Advisories: row.Advisories}
		// A git, URL or followed local package a declared root reaches is placed by the walk.
		if key := g.entryNode[i]; key != "" && reached[key] && !g.nodes[key].member {
			p, count := g.paths(roots, key)
			l.Scope, l.Direct, l.DirectnessUnknown, l.PathCount = scopes[key], direct[key], false, count
			l.SetPaths(p)
		} else {
			other++
		}
		libraries = append(libraries, l)
	}
	if other > 0 {
		limits = append(limits, fmt.Sprintf("%d vulnerable packages are not registry copies; their scope and paths are not known", other))
	}
	libraries = slices.DeleteFunc(libraries, func(l model.Library) bool { return scope != "all" && l.Scope != scope })
	model.SortLibraries(libraries)
	slices.Sort(limits)
	if missing.Count > 0 {
		return libraries, limits, missing
	}
	return libraries, limits, nil
}

// otherEntry finds the lockfile entry of a vulnerable row that is not a registry copy: a git row
// by its commit, an npm row by name and version.
func (g *graph) otherEntry(row osvscanner.NPMPackage) (int, bool) {
	for i, e := range g.lock.Entries {
		if e.Kind == yarnlock.Registry {
			continue
		}
		if row.Ecosystem == "GIT" && e.Commit != "" && e.Commit == row.Commit ||
			row.Ecosystem == "npm" && e.Name == row.Name && e.Version == row.Version && model.IsVersion(e.Version) {
			return i, true
		}
	}
	return 0, false
}

// Inventory lists every registry copy with its scope, for the SBOM, freshness and drivers.
func Inventory(lockData, declData []byte, scope string) ([]model.LockedPackage, error) {
	g, err := read(lockData, declData)
	if err != nil {
		return nil, err
	}
	scopes, _ := g.scopes()
	ranges := map[string][]string{}
	for _, r := range g.inScope(scope) {
		if !strings.HasPrefix(r.rng, yarnlock.DigestPrefix) {
			ranges[r.to] = append(ranges[r.to], r.rng)
		} else if ranges[r.to] == nil {
			ranges[r.to] = []string{}
		}
	}
	rows := []model.LockedPackage{}
	for _, key := range g.copies {
		n := g.nodes[key]
		if scope != "all" && scopes[key] != scope {
			continue
		}
		_, direct := ranges[key]
		rows = append(rows, model.LockedPackage{Name: n.name, Version: n.version, Scope: scopes[key], Public: n.public,
			Direct: direct, Ranges: ranges[key]})
	}
	model.SortInventory(rows)
	return rows, nil
}

// LockedEntries lists every entry with the registry copy it installs.
func LockedEntries(lockData, declData []byte) ([]model.LockedEntry, error) {
	g, err := read(lockData, declData)
	if err != nil {
		return nil, err
	}
	var entries []model.LockedEntry
	for i, e := range g.lock.Entries {
		entry := model.LockedEntry{Own: e.Kind == yarnlock.Workspace}
		if n := g.nodes[g.entryNode[i]]; n != nil && n.copy() {
			entry.Name, entry.Version = n.name, n.version
		}
		entries = append(entries, entry)
	}
	return entries, nil
}
