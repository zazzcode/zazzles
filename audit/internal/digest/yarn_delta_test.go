package digest

import (
	"cmp"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// The delta rule of each Yarn template and the entry-delete rule (specification audit/22, D-4
// and D-13): both lockfiles read through internal/yarnlock and the manifests' declarations.

// edgeKey identifies an edge by its source and the dependency name (D-4): a manifest by its
// file, or a locked package by its name, whatever version it is locked at.
type edgeKey struct {
	manifest    bool
	source, dep string
}

func (k edgeKey) String() string { return k.source + " → " + k.dep }

// lockGraph is a lockfile read through the manifests: each edge's ranges and the pairs
// (name@version) each range resolves to, and the locked pairs.
type lockGraph struct {
	edges map[edgeKey]map[string][]string // range to sorted pairs; "" is a range that resolves to no entry
	pairs map[string]bool
}

func pairName(pair string) string { return pair[:strings.LastIndex(pair, "@")] }

func pairVersion(pair string) string { return pair[strings.LastIndex(pair, "@")+1:] }

// buildGraph resolves every manifest declaration and every locked package's dependency through
// the reader, so a resolution, Yarn's regrouping of descriptors and Berry's bound keys are
// followed as Audit follows them.
func buildGraph(lock yarnlock.Lock, decls declSet) lockGraph {
	g := lockGraph{edges: map[edgeKey]map[string][]string{}, pairs: map[string]bool{}}
	d := yarnlock.Declarations{}
	for _, file := range slices.Sorted(maps.Keys(decls)) {
		m := decls[file]
		d.Members = append(d.Members, yarnlock.Member{Dir: path.Dir(file), Name: m.name, Dependencies: m.sections["dependencies"],
			Optional: m.sections["optionalDependencies"], Development: m.sections["devDependencies"], Peers: m.sections["peerDependencies"]})
	}
	if resolutions := decls["package.json"].sections["resolutions"]; len(resolutions) > 0 {
		d.Resolutions = map[string]string{}
		for name, value := range resolutions {
			d.Resolutions[name] = strings.TrimPrefix(value, "npm:")
		}
	}
	target := func(from, name, rng string) string {
		t, gap := lock.Resolve(from, name, rng, d)
		switch {
		case gap != "":
			return ""
		case t.Entry < 0:
			return "workspace:" + t.Member
		}
		e := lock.Entries[t.Entry]
		if e.Kind == yarnlock.Workspace {
			return "workspace:" + e.Member
		}
		return e.Name + "@" + e.Version
	}
	add := func(key edgeKey, rng, pair string) {
		if g.edges[key] == nil {
			g.edges[key] = map[string][]string{}
		}
		if !slices.Contains(g.edges[key][rng], pair) {
			g.edges[key][rng] = append(g.edges[key][rng], pair)
			slices.Sort(g.edges[key][rng])
		}
	}
	for _, member := range d.Members {
		file := path.Join(member.Dir, "package.json")
		for _, section := range edgeSections {
			for name, rng := range decls[file].sections[section] {
				add(edgeKey{manifest: true, source: file, dep: name}, rng, target(member.Locator(), name, rng))
			}
		}
	}
	for _, e := range lock.Entries {
		if e.Kind != yarnlock.Registry {
			continue
		}
		g.pairs[e.Name+"@"+e.Version] = true
		for _, deps := range []map[string]string{e.Dependencies, e.Optional} {
			for name, rng := range deps {
				add(edgeKey{source: e.Name, dep: name}, rng, target(e.Resolution, name, rng))
			}
		}
	}
	return g
}

// reached reports whether any edge resolves to the pair.
func (g lockGraph) reached(pair string) bool {
	for _, ranges := range g.edges {
		for _, pairs := range ranges {
			if slices.Contains(pairs, pair) {
				return true
			}
		}
	}
	return false
}

// lockMoves is the lockfile delta: per package, the versions no longer locked and the versions
// newly locked, paired in version order.
func lockMoves(before, after lockGraph) []versionMove {
	removed, added := map[string][]string{}, map[string][]string{}
	for pair := range before.pairs {
		if !after.pairs[pair] {
			removed[pairName(pair)] = append(removed[pairName(pair)], pairVersion(pair))
		}
	}
	for pair := range after.pairs {
		if !before.pairs[pair] {
			added[pairName(pair)] = append(added[pairName(pair)], pairVersion(pair))
		}
	}
	names := slices.Sorted(maps.Keys(maps.Collect(func(yield func(string, bool) bool) {
		for n := range removed {
			yield(n, true)
		}
		for n := range added {
			yield(n, true)
		}
	})))
	out := []versionMove{}
	for _, name := range names {
		from, to := removed[name], added[name]
		slices.SortFunc(from, model.CompareVersions)
		slices.SortFunc(to, model.CompareVersions)
		for i := range max(len(from), len(to)) {
			m := versionMove{Name: name}
			if i < len(from) {
				m.From = from[i]
			}
			if i < len(to) {
				m.To = to[i]
			}
			out = append(out, m)
		}
	}
	return out
}

func describePairs(pairs []string) string {
	if len(pairs) == 1 && pairs[0] == "" {
		return "no entry"
	}
	return strings.Join(pairs, ", ")
}

// judgeCase applies the rule of the case's template (D-4) to the two lockfiles and the
// declarations before and after, and returns every broken rule in a fixed order. A procedure
// is judged as a refresh.
func judgeCase(c yarnCase, before, after lockGraph, beforeDecls, afterDecls declSet) []string {
	keys := slices.SortedFunc(maps.Keys(maps.Collect(func(yield func(edgeKey, bool) bool) {
		for k := range before.edges {
			yield(k, true)
		}
		for k := range after.edges {
			yield(k, true)
		}
	})), func(a, b edgeKey) int { return cmp.Compare(a.String(), b.String()) })
	failures := lockInvariants(keys, before, after)
	kept := keptVersions(before, after)
	for _, key := range keys {
		failures = append(failures, edgeRule(c, key, before, after, kept)...)
	}
	return append(failures, manifestRule(c, beforeDecls, afterDecls)...)
}

// lockInvariants are the rules every case keeps: every edge resolves to an entry, and a pair is
// locked only while an edge resolves to it (a pair that was already an orphan may stay one).
func lockInvariants(keys []edgeKey, before, after lockGraph) []string {
	var failures []string
	for _, key := range keys {
		for _, rng := range slices.Sorted(maps.Keys(after.edges[key])) {
			if slices.Contains(after.edges[key][rng], "") {
				failures = append(failures, fmt.Sprintf("edge %s (%s) resolves to no entry", key, rng))
			}
		}
	}
	for _, pair := range slices.Sorted(maps.Keys(after.pairs)) {
		if !after.reached(pair) && (!before.pairs[pair] || before.reached(pair)) {
			failures = append(failures, fmt.Sprintf("%s is locked but no edge resolves to it", pair))
		}
	}
	return failures
}

// keptVersions is the set of package names that are still locked at every version they were
// locked at before.
func keptVersions(before, after lockGraph) map[string]bool {
	kept := map[string]bool{}
	for pair := range before.pairs {
		kept[pairName(pair)] = true
	}
	for pair := range before.pairs {
		if !after.pairs[pair] {
			kept[pairName(pair)] = false
		}
	}
	return kept
}

// edgeRule judges one edge by the case's template: the subject's edge, the named packages'
// edges, and every other edge, which must not change.
func edgeRule(c yarnCase, key edgeKey, before, after lockGraph, kept map[string]bool) []string {
	subject := edgeKey{manifest: true, source: c.subjectFile()}
	if len(c.named) > 0 {
		subject.dep = c.named[0]
	}
	var failures []string
	switch named := slices.Contains(c.named, key.dep); {
	case c.template == TemplateInstall && key == subject:
		want := map[string][]string{c.installRange(): {c.named[0] + "@" + c.target}}
		if !maps.EqualFunc(after.edges[key], want, slices.Equal) {
			failures = append(failures, fmt.Sprintf("edge %s does not resolve to %s@%s through %s", key, c.named[0], c.target, c.installRange()))
		}
	case c.template == TemplateInstall && !key.manifest && key.source == c.named[0]:
		// The edges of the installed version: a range it shares with the versions locked before
		// keeps its pairs, and a new range resolves only to a pair locked before or added.
		failures = unchangedEdge(key, before, after, kept)
		for _, rng := range slices.Sorted(maps.Keys(after.edges[key])) {
			for _, pair := range after.edges[key][rng] {
				if before.edges[key][rng] == nil && pair != "" && !before.pairs[pair] && !after.pairs[pair] {
					failures = append(failures, fmt.Sprintf("edge %s (%s) of the installed version resolves to %s, which is not a locked pair", key, rng, pair))
				}
			}
		}
	case c.template == TemplateRemove && key == subject:
		if len(after.edges[key]) > 0 {
			failures = append(failures, fmt.Sprintf("edge %s is still declared", key))
		}
	case c.template == TemplateRefresh && named:
		for _, rng := range slices.Sorted(maps.Keys(after.edges[key])) {
			want := highestInRange(key.dep, rng)
			if got := after.edges[key][rng]; !slices.Equal(got, []string{key.dep + "@" + want}) {
				failures = append(failures, fmt.Sprintf("edge %s (%s) resolves to %s, not the highest version in range, %s", key, rng, describePairs(got), want))
			}
		}
	case c.template == TemplateOverride && named:
		for _, rng := range slices.Sorted(maps.Keys(after.edges[key])) {
			if got := after.edges[key][rng]; !slices.Equal(got, []string{key.dep + "@" + c.target}) {
				failures = append(failures, fmt.Sprintf("edge %s (%s) resolves to %s, not the target %s", key, rng, describePairs(got), c.target))
			}
		}
	default:
		failures = unchangedEdge(key, before, after, kept)
	}
	return failures
}

// unchangedEdge checks that every range of an edge keeps the pairs it resolved to. A range may
// vanish only with its source: a manifest declaration the manifest rule judges, or a locked
// package that lost a version.
func unchangedEdge(key edgeKey, before, after lockGraph, kept map[string]bool) []string {
	var failures []string
	for _, rng := range slices.Sorted(maps.Keys(before.edges[key])) {
		b, a := before.edges[key][rng], after.edges[key][rng]
		switch {
		case a == nil && !key.manifest && kept[key.source]:
			failures = append(failures, fmt.Sprintf("edge %s (%s) vanished though %s kept every locked version", key, rng, key.source))
		case a != nil && !slices.Equal(a, b):
			failures = append(failures, fmt.Sprintf("edge %s (%s) moved from %s to %s", key, rng, describePairs(b), describePairs(a)))
		}
	}
	return failures
}

// manifestRule checks that the manifests changed exactly in the declarations the template
// writes.
func manifestRule(c yarnCase, beforeDecls, afterDecls declSet) []string {
	var want []manifestMove
	switch c.template {
	case TemplateInstall:
		want = []manifestMove{{File: c.subjectFile(), Section: c.section, Name: c.named[0],
			From: beforeDecls[c.subjectFile()].sections[c.section][c.named[0]], To: c.installRange()}}
	case TemplateRemove:
		want = []manifestMove{{File: c.subjectFile(), Section: c.section, Name: c.named[0], From: beforeDecls[c.subjectFile()].sections[c.section][c.named[0]]}}
	case TemplateOverride:
		for _, name := range c.named {
			want = append(want, manifestMove{File: "package.json", Section: "resolutions", Name: name,
				From: beforeDecls["package.json"].sections["resolutions"][name], To: c.target})
		}
	}
	var failures []string
	got := diffDecls(beforeDecls, afterDecls)
	for _, m := range got {
		if !slices.Contains(want, m) {
			failures = append(failures, fmt.Sprintf("%s %s %s changed from %q to %q, which the template does not write", m.File, m.Section, m.Name, m.From, m.To))
		}
	}
	for _, m := range want {
		if !slices.Contains(got, m) {
			failures = append(failures, fmt.Sprintf("%s %s %s was not changed from %q to %q", m.File, m.Section, m.Name, m.From, m.To))
		}
	}
	return failures
}

// judgeLockfiles reads both lockfiles and judges the case. An unreadable after lockfile is a
// rule failure.
func judgeLockfiles(c yarnCase, beforeDecls, afterDecls declSet, beforeLock, afterLock []byte) ([]string, []versionMove, error) {
	before, err := yarnlock.Read(beforeLock)
	if err != nil {
		return nil, nil, fmt.Errorf("before lockfile: %v", err)
	}
	after, err := yarnlock.Read(afterLock)
	if err != nil {
		return []string{"the after lockfile is not a readable yarn.lock"}, []versionMove{}, nil
	}
	b, a := buildGraph(before, beforeDecls), buildGraph(after, afterDecls)
	if c.kinds != nil && slices.Contains(slices.Collect(maps.Values(c.kinds)), kindWrongLine) {
		return nil, lockMoves(b, a), nil
	}
	return judgeCase(c, b, a, beforeDecls, afterDecls), lockMoves(b, a), nil
}

// deleteEntries removes from a v1 lockfile each entry block whose descriptors all name one of
// the packages, with the blank line that follows it (D-13 step 3). A block with any alias
// descriptor is kept: its descriptor's name, the text before its last "@", is not the package's.
func deleteEntries(lock []byte, names ...string) []byte {
	lines := strings.SplitAfter(string(lock), "\n")
	var out strings.Builder
	for i := 0; i < len(lines); {
		header := strings.TrimRight(lines[i], "\n")
		if header == "" || strings.HasPrefix(header, " ") || strings.HasPrefix(header, "#") || !strings.HasSuffix(header, ":") {
			out.WriteString(lines[i])
			i++
			continue
		}
		end := i + 1
		for end < len(lines) && strings.HasPrefix(lines[end], " ") {
			end++
		}
		if !namesOnly(strings.TrimSuffix(header, ":"), names) {
			out.WriteString(strings.Join(lines[i:end], ""))
			i = end
			continue
		}
		if end < len(lines) && lines[end] == "\n" {
			end++
		}
		i = end
	}
	return []byte(out.String())
}

// namesOnly reports whether every descriptor of a v1 block header names the same one of the
// packages.
func namesOnly(header string, names []string) bool {
	first := ""
	for descriptor := range strings.SplitSeq(header, ", ") {
		descriptor = strings.Trim(descriptor, `"`)
		at := strings.LastIndex(descriptor, "@")
		if at <= 0 {
			return false
		}
		name := descriptor[:at]
		if !slices.Contains(names, name) || first != "" && name != first {
			return false
		}
		first = name
	}
	return first != ""
}

// v1Lock writes a v1 lockfile from blocks, each a header and its body lines.
func v1Lock(blocks ...string) []byte {
	return []byte("# yarn lockfile v1\n\n\n" + strings.Join(blocks, "\n"))
}

func berryLock(blocks ...string) []byte {
	return []byte("__metadata:\n  version: 10\n  cacheKey: 10c0\n\n" + strings.Join(blocks, "\n"))
}

// The hand-written lockfiles and manifests of the delta tests (AC4).
const (
	v1Child    = "zz-child@^1.0.0, zz-child@~1.0.0:\n  version \"1.0.0\"\n"
	v1ChildNew = "zz-child@^1.0.0, zz-child@~1.0.0:\n  version \"1.0.1\"\n"
	v1ChildOld = "zz-child@0.9.0:\n  version \"0.9.0\"\n"
	v1Other    = "zz-other@^1.0.0:\n  version \"1.0.0\"\n  dependencies:\n    zz-child \"~1.0.0\"\n"
	v1Parent   = "zz-parent@^1.0.0:\n  version \"1.0.0\"\n  dependencies:\n    zz-child \"^1.0.0\"\n"
	v1ParentUp = "zz-parent@^1.1.0:\n  version \"1.1.0\"\n  dependencies:\n    zz-child \"^1.0.0\"\n"
	v1ParentIn = "zz-parent@^1.0.0:\n  version \"1.1.0\"\n  dependencies:\n    zz-child \"^1.0.0\"\n"
	v1Second   = "zz-second@1.0.0:\n  version \"1.0.0\"\n  dependencies:\n    zz-child \"0.9.0\"\n"
	v1Tool     = "zz-tool@^1.0.0:\n  version \"1.0.0\"\n"
	// v1OtherP also depends on zz-parent, so an install of zz-parent 1.1.0 keeps 1.0.0 locked.
	v1OtherP = "zz-other@^1.0.0:\n  version \"1.0.0\"\n  dependencies:\n    zz-child \"~1.0.0\"\n    zz-parent \"^1.0.0\"\n"

	berryRoot   = "\"zz-app@workspace:.\":\n  version: 0.0.0-use.local\n  resolution: \"zz-app@workspace:.\"\n  languageName: unknown\n  linkType: soft\n"
	berryChild  = "\"zz-child@npm:^1.0.0, zz-child@npm:~1.0.0\":\n  version: 1.0.0\n  resolution: \"zz-child@npm:1.0.0\"\n  languageName: node\n  linkType: hard\n"
	berryChildU = "\"zz-child@npm:^1.0.0, zz-child@npm:~1.0.0\":\n  version: 1.0.1\n  resolution: \"zz-child@npm:1.0.1\"\n  languageName: node\n  linkType: hard\n"
	berryChildR = "\"zz-child@npm:1.0.1\":\n  version: 1.0.1\n  resolution: \"zz-child@npm:1.0.1\"\n  languageName: node\n  linkType: hard\n"
	berryChildO = "\"zz-child@npm:0.9.0\":\n  version: 0.9.0\n  resolution: \"zz-child@npm:0.9.0\"\n  languageName: node\n  linkType: hard\n"
	berryOther  = "\"zz-other@npm:^1.0.0\":\n  version: 1.0.0\n  resolution: \"zz-other@npm:1.0.0\"\n  dependencies:\n    zz-child: \"npm:~1.0.0\"\n  languageName: node\n  linkType: hard\n"
	berryParent = "\"zz-parent@npm:^1.0.0\":\n  version: 1.0.0\n  resolution: \"zz-parent@npm:1.0.0\"\n  dependencies:\n    zz-child: \"npm:^1.0.0\"\n  languageName: node\n  linkType: hard\n"
	berryParUp  = "\"zz-parent@npm:^1.1.0\":\n  version: 1.1.0\n  resolution: \"zz-parent@npm:1.1.0\"\n  dependencies:\n    zz-child: \"npm:^1.0.0\"\n  languageName: node\n  linkType: hard\n"
	berrySecond = "\"zz-second@npm:1.0.0\":\n  version: 1.0.0\n  resolution: \"zz-second@npm:1.0.0\"\n  dependencies:\n    zz-child: \"npm:0.9.0\"\n  languageName: node\n  linkType: hard\n"
	berryTool   = "\"zz-tool@npm:^1.0.0\":\n  version: 1.0.0\n  resolution: \"zz-tool@npm:1.0.0\"\n  languageName: node\n  linkType: hard\n"
	berryToolU  = "\"zz-tool@npm:^1.0.0\":\n  version: 1.1.0\n  resolution: \"zz-tool@npm:1.1.0\"\n  languageName: node\n  linkType: hard\n"

	deltaManifest   = `{"name": "zz-app", "dependencies": {"zz-other": "^1.0.0", "zz-parent": "^1.0.0", "zz-second": "1.0.0"}, "devDependencies": {"zz-tool": "^1.0.0"}}`
	deltaInstalled  = `{"name": "zz-app", "dependencies": {"zz-other": "^1.0.0", "zz-parent": "^1.1.0", "zz-second": "1.0.0"}, "devDependencies": {"zz-tool": "^1.0.0"}}`
	deltaRemoved    = `{"name": "zz-app", "dependencies": {"zz-other": "^1.0.0", "zz-parent": "^1.0.0", "zz-second": "1.0.0"}, "devDependencies": {}}`
	deltaOverridden = `{"name": "zz-app", "dependencies": {"zz-other": "^1.0.0", "zz-parent": "^1.0.0", "zz-second": "1.0.0"}, "devDependencies": {"zz-tool": "^1.0.0"}, "resolutions": {"zz-child": "1.0.1"}}`
	deltaBumped     = `{"name": "zz-app", "dependencies": {"zz-other": "^1.0.0", "zz-parent": "^1.1.0", "zz-second": "1.0.0"}, "devDependencies": {"zz-tool": "^1.1.0"}}`
)

// The cases of the delta tests.
var (
	deltaInstall       = yarnCase{template: TemplateInstall, named: []string{"zz-parent"}, target: "1.1.0", section: "dependencies"}
	deltaRefresh       = yarnCase{template: TemplateRefresh, named: []string{"zz-child"}}
	deltaRefreshParent = yarnCase{template: TemplateRefresh, named: []string{"zz-parent"}}
	deltaRemove        = yarnCase{template: TemplateRemove, named: []string{"zz-tool"}, section: "devDependencies"}
	deltaOverride      = yarnCase{template: TemplateOverride, named: []string{"zz-child"}, target: "1.0.1"}
)

// yarnDeltaRow is one delta test: the before lockfile and manifest, the after ones, and the
// failure expected ("" passes, otherwise a substring of a failure) and the delta, when set.
type yarnDeltaRow struct {
	name                string
	c                   yarnCase
	before, after       []byte
	manifestAfter, want string
	moves               []versionMove
}

// v1DeltaRows are the delta tests on v1 lockfiles.
func v1DeltaRows() []yarnDeltaRow {
	before := v1Lock(v1Child, v1ChildOld, v1Other, v1Parent, v1Second, v1Tool)
	twoParents := v1Lock(v1Child, v1ChildOld, v1OtherP, v1Parent, v1Second, v1Tool)
	return []yarnDeltaRow{
		{"v1 install", deltaInstall, before, v1Lock(v1Child, v1ChildOld, v1Other, v1ParentUp, v1Second, v1Tool), deltaInstalled, "",
			[]versionMove{{"zz-parent", "1.0.0", "1.1.0"}}},
		{"v1 install moved another package", deltaInstall, before, v1Lock(v1Child, v1ChildOld, v1Other, v1ParentUp, v1Second,
			"zz-tool@^1.0.0:\n  version \"1.1.0\"\n"), deltaInstalled, "edge package.json → zz-tool (^1.0.0) moved from zz-tool@1.0.0 to zz-tool@1.1.0", nil},
		{"v1 install missed the target", deltaInstall, before, v1Lock(v1Child, v1ChildOld, v1Other,
			"zz-parent@^1.1.0:\n  version \"1.0.0\"\n  dependencies:\n    zz-child \"^1.0.0\"\n", v1Second, v1Tool), deltaInstalled,
			"edge package.json → zz-parent does not resolve to zz-parent@1.1.0 through ^1.1.0", nil},
		{"v1 install changed another declaration", deltaInstall, before, v1Lock(v1Child, v1ChildOld, v1Other, v1ParentUp, v1Second,
			"zz-tool@^1.1.0:\n  version \"1.1.0\"\n"), deltaBumped, "package.json devDependencies zz-tool changed from \"^1.0.0\" to \"^1.1.0\"", nil},
		// The named package stays locked at its old version too: the old version's edges are judged.
		{"v1 install kept the old version", deltaInstall, twoParents, v1Lock(v1Child, v1ChildOld, v1OtherP, v1Parent, v1ParentUp, v1Second, v1Tool),
			deltaInstalled, "", []versionMove{{"zz-parent", "", "1.1.0"}}},
		{"v1 install moved an edge of the version it kept", deltaInstall, twoParents, v1Lock("zz-child@^1.0.0:\n  version \"1.0.1\"\n",
			"zz-child@~1.0.0:\n  version \"1.0.0\"\n", v1ChildOld, v1OtherP, v1Parent, v1ParentUp, v1Second, v1Tool), deltaInstalled,
			"edge zz-parent → zz-child (^1.0.0) moved from zz-child@1.0.0 to zz-child@1.0.1", nil},
		{"v1 install dropped an edge of the version it kept", deltaInstall, twoParents, v1Lock(v1Child, v1ChildOld, v1OtherP,
			"zz-parent@^1.0.0:\n  version \"1.0.0\"\n", "zz-parent@^1.1.0:\n  version \"1.1.0\"\n  dependencies:\n    zz-child \"~1.0.0\"\n", v1Second, v1Tool),
			deltaInstalled, "edge zz-parent → zz-child (^1.0.0) vanished though zz-parent kept every locked version", nil},
		{"v1 refresh", deltaRefresh, before, v1Lock(v1ChildNew, v1ChildOld, v1Other, v1Parent, v1Second, v1Tool), deltaManifest, "",
			[]versionMove{{"zz-child", "1.0.0", "1.0.1"}}},
		{"v1 refresh short of the highest version", deltaRefresh, before, before, deltaManifest,
			"edge zz-parent → zz-child (^1.0.0) resolves to zz-child@1.0.0, not the highest version in range, 1.0.1", nil},
		{"v1 refresh moved a dependency of the named package", deltaRefreshParent, before, v1Lock(
			"zz-child@^1.0.0:\n  version \"1.0.1\"\n", "zz-child@~1.0.0:\n  version \"1.0.0\"\n", v1ChildOld, v1Other, v1ParentIn, v1Second, v1Tool), deltaManifest,
			"edge zz-parent → zz-child (^1.0.0) moved from zz-child@1.0.0 to zz-child@1.0.1", nil},
		{"v1 refresh changed the manifest", deltaRefresh, before, v1Lock(v1ChildNew, v1ChildOld, v1Other, v1ParentUp, v1Second, v1Tool), deltaInstalled,
			"package.json dependencies zz-parent changed", nil},
		{"v1 remove", deltaRemove, before, v1Lock(v1Child, v1ChildOld, v1Other, v1Parent, v1Second), deltaRemoved, "", []versionMove{{"zz-tool", "1.0.0", ""}}},
		{"v1 remove left an orphan", deltaRemove, before, before, deltaRemoved, "zz-tool@1.0.0 is locked but no edge resolves to it", nil},
		{"v1 override", deltaOverride, before, v1Lock("zz-child@0.9.0, zz-child@1.0.1, zz-child@^1.0.0, zz-child@~1.0.0:\n  version \"1.0.1\"\n",
			v1Other, v1Parent, v1Second, v1Tool), deltaOverridden, "", []versionMove{{"zz-child", "0.9.0", "1.0.1"}, {"zz-child", "1.0.0", ""}}},
		{"v1 override missed the target", deltaOverride, before, v1Lock(v1Child, v1ChildOld, "zz-child@1.0.1:\n  version \"1.0.1\"\n", v1Other, v1Parent,
			v1Second, v1Tool), deltaOverridden, "edge zz-other → zz-child (~1.0.0) resolves to zz-child@1.0.0, not the target 1.0.1", nil},
	}
}

// berryDeltaRows are the delta tests on Berry lockfiles.
func berryDeltaRows() []yarnDeltaRow {
	before := berryLock(berryRoot, berryChildO, berryChild, berryOther, berryParent, berrySecond, berryTool)
	return []yarnDeltaRow{
		{"berry install", deltaInstall, before, berryLock(berryRoot, berryChildO, berryChild, berryOther, berryParUp, berrySecond, berryTool),
			deltaInstalled, "", []versionMove{{"zz-parent", "1.0.0", "1.1.0"}}},
		{"berry install moved another package", deltaInstall, before, berryLock(berryRoot, berryChildO, berryChild, berryOther, berryParUp,
			berrySecond, berryToolU), deltaInstalled, "edge package.json → zz-tool (^1.0.0) moved from zz-tool@1.0.0 to zz-tool@1.1.0", nil},
		{"berry refresh", deltaRefresh, before, berryLock(berryRoot, berryChildO, berryChildU, berryOther, berryParent, berrySecond, berryTool),
			deltaManifest, "", []versionMove{{"zz-child", "1.0.0", "1.0.1"}}},
		{"berry override", deltaOverride, before, berryLock(berryRoot, berryChildR, berryOther, berryParent, berrySecond, berryTool),
			deltaOverridden, "", []versionMove{{"zz-child", "0.9.0", "1.0.1"}, {"zz-child", "1.0.0", ""}}},
		{"berry remove", deltaRemove, before, berryLock(berryRoot, berryChildO, berryChild, berryOther, berryParent, berrySecond), deltaRemoved,
			"", []versionMove{{"zz-tool", "1.0.0", ""}}},
	}
}

// TestYarnLockDelta tests the delta rule of each template on small hand-written lockfiles of
// both formats (AC4).
func TestYarnLockDelta(t *testing.T) {
	for _, tc := range append(v1DeltaRows(), berryDeltaRows()...) {
		t.Run(tc.name, func(t *testing.T) {
			beforeDecls, err := readDecls(map[string][]byte{"package.json": []byte(deltaManifest)})
			if err != nil {
				t.Fatal(err)
			}
			afterDecls, err := readDecls(map[string][]byte{"package.json": []byte(tc.manifestAfter)})
			if err != nil {
				t.Fatal(err)
			}
			failures, moves, err := judgeLockfiles(tc.c, beforeDecls, afterDecls, tc.before, tc.after)
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case tc.want == "" && len(failures) > 0:
				t.Errorf("want no failure, got %q", failures)
			case tc.want != "" && !slices.ContainsFunc(failures, func(f string) bool { return strings.Contains(f, tc.want) }):
				t.Errorf("want a failure %q, got %q", tc.want, failures)
			}
			if tc.moves != nil && !slices.Equal(moves, tc.moves) {
				t.Errorf("delta %v, want %v", moves, tc.moves)
			}
			// The after declarations derived from the delta give the same judgment (AC3).
			derived := beforeDecls.apply(diffDecls(beforeDecls, afterDecls))
			again, _, _ := judgeLockfiles(tc.c, beforeDecls, derived, tc.before, tc.after)
			if !slices.Equal(again, failures) {
				t.Errorf("derived declarations give %q, the manifest %q", again, failures)
			}
		})
	}
}

// TestYarnRemoveSharedEntry checks that a remove keeps an entry another manifest still declares.
func TestYarnRemoveSharedEntry(t *testing.T) {
	before := map[string][]byte{"package.json": []byte(`{"name": "zz-root", "devDependencies": {"zz-tool": "^1.0.0"}}`),
		"packages/b/package.json": []byte(`{"name": "zz-b", "devDependencies": {"zz-tool": "^1.0.0"}}`)}
	after := maps.Clone(before)
	after["package.json"] = []byte(`{"name": "zz-root", "devDependencies": {}}`)
	beforeDecls, _ := readDecls(before)
	afterDecls, _ := readDecls(after)
	failures, _, err := judgeLockfiles(deltaRemove, beforeDecls, afterDecls, v1Lock(v1Tool), v1Lock())
	if err != nil || !slices.Contains(failures, "edge packages/b/package.json → zz-tool (^1.0.0) resolves to no entry") {
		t.Errorf("failures %q, %v", failures, err)
	}
	failures, _, _ = judgeLockfiles(deltaRemove, beforeDecls, afterDecls, v1Lock(v1Tool), v1Lock(v1Tool))
	if len(failures) > 0 {
		t.Errorf("a remove that keeps a shared entry: %q", failures)
	}
}

// TestYarnEntryDelete tests the entry-delete rule (D-13 step 3).
func TestYarnEntryDelete(t *testing.T) {
	alias := "\"zz-alias@npm:zz-child@^1.0.0\":\n  version \"1.0.0\"\n"
	mixed := "\"zz-alias@npm:zz-child@~1.0.0\", zz-child@^2.0.0:\n  version \"2.0.0\"\n"
	scoped := "\"@zz-scope/pkg@1.0.0\":\n  version \"1.0.0\"\n"
	lock := v1Lock(alias, v1Child, v1ChildOld, mixed, v1Parent, scoped)
	if got, want := string(deleteEntries(lock, "zz-child")), string(v1Lock(alias, mixed, v1Parent, scoped)); got != want {
		t.Errorf("delete zz-child:\n%s\nwant\n%s", got, want)
	}
	if got, want := string(deleteEntries(lock, "@zz-scope/pkg")), string(v1Lock(alias, v1Child, v1ChildOld, mixed, v1Parent))+"\n"; got != want {
		t.Errorf("delete @zz-scope/pkg:\n%q\nwant\n%q", got, want)
	}
	if _, err := yarnlock.Read(deleteEntries(lock, "zz-child")); err != nil {
		t.Error(err)
	}
}
