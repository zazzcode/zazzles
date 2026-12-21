package digest

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// The recorded Yarn confirmations (specification audit/22, D-3 and D-4) and the rules that judge
// them. TestYarnHarness (yarn_harness_test.go, ZAZZLES_YARN_HARNESS=1) runs real Yarn and writes
// the records; TestYarnConfirmations checks the committed records on every run, with no Yarn and
// no network, by recomputing each record's result from its committed files.

// yarnCommandsDir holds the records, the fixture manifests and the lockfiles Yarn wrote.
const yarnCommandsDir = "../../testdata/yarn-commands"

// Record kinds and results (D-4).
const (
	kindTemplate    = "template"
	kindGuard       = "guard"
	kindProcedure   = "procedure"
	kindWrongLine   = "wrong-line"
	resultConfirmed = "confirmed"
	resultFailed    = "failed"
	resultObserved  = "observed"
)

// runFailure marks a failure the harness saw while running (an exit status, Yarn's error codes,
// a manifest change outside its declarations) and that the committed files cannot reproduce.
const runFailure = "run: "

// yarnLines are the Yarn majors the harness runs.
var yarnLines = []int{1, 4}

// yarnCommandLines are the Yarn majors with confirmed command templates. Slice 2 of the
// specification replaces it with yarnlock.CommandLines; until then no line has commands.
var yarnCommandLines []int

// yarnPackage is one release the stub publishes.
type yarnPackage struct {
	name, version string
	deps          map[string]string
}

// The two registry phases (D-3): the fixtures' before lockfiles are written in phase one, and
// the cases run after phase two is published.
var (
	yarnPhaseOne = []yarnPackage{
		{"zz-child", "0.9.0", nil},
		{"zz-child", "1.0.0", nil},
		{"zz-leaf", "1.0.0", nil},
		{"zz-dot.js", "1.0.0", nil},
		{"zz-parent", "1.0.0", map[string]string{"zz-child": "^1.0.0"}},
		{"zz-other", "1.0.0", map[string]string{"zz-child": "~1.0.0", "zz-leaf": "^1.0.0", "zz-dot.js": "^1.0.0"}},
		{"zz-second", "1.0.0", map[string]string{"zz-child": "0.9.0"}},
		{"@zz-scope/pkg", "1.0.0", nil},
		{"zz-opt", "1.0.0", nil},
		{"zz-tool", "1.0.0", nil},
	}
	yarnPhaseTwo = []yarnPackage{
		{"zz-child", "1.0.1", nil},
		{"zz-child", "2.0.0", nil},
		{"zz-leaf", "1.0.1", nil},
		{"zz-dot.js", "1.0.1", nil},
		{"zz-parent", "1.1.0", map[string]string{"zz-child": "^1.0.0"}},
		{"@zz-scope/pkg", "1.0.1", nil},
		{"zz-opt", "1.0.1", nil},
		{"zz-tool", "1.1.0", nil},
	}
)

// yarnPublished lists every version of a package the stub serves once phase two is published.
func yarnPublished(name string) []string {
	var out []string
	for _, p := range slices.Concat(yarnPhaseOne, yarnPhaseTwo) {
		if p.name == name {
			out = append(out, p.version)
		}
	}
	return out
}

// highestInRange is the highest published version a range admits, or "".
func highestInRange(name, rng string) string {
	rng = strings.TrimPrefix(rng, "npm:")
	best := ""
	for _, v := range yarnPublished(name) {
		if matched, understood := npm.MatchRange(v, rng); matched && understood && (best == "" || model.CompareVersions(v, best) > 0) {
			best = v
		}
	}
	return best
}

// yarnFixtures lists each fixture's manifests (D-3).
var yarnFixtures = map[string][]string{
	"app":        {"package.json"},
	"workspaces": {"package.json", "packages/a/package.json", "packages/b/package.json"},
	"journey":    {"package.json"},
}

// yarnCase is one row of the case table (specification audit/22 §7).
type yarnCase struct {
	name     string
	template Template
	fixture  string
	member   string // the subject manifest's directory, "" at the root
	named    []string
	target   string // the install or override target; "" for a refresh or a remove
	section  string // the install or remove subject's section
	exact    bool   // the install subject is pinned exactly
	kinds    map[int]string
	runsOn   int // a wrong-line case: the line whose phase-one project it runs on
	commands map[int][]string
}

func onBoth(kind string) map[int]string { return map[int]string{1: kind, 4: kind} }

// yarnCases is the case table. The commands are the recorded text that runs, verbatim (D-1,
// D-6): Yarn 1 keeps scripts off with --ignore-scripts, Yarn 4 with --mode=update-lockfile,
// which links nothing; every package spec is single-quoted.
var yarnCases = []yarnCase{
	{name: "install", template: TemplateInstall, fixture: "app", named: []string{"zz-parent"}, target: "1.1.0", section: "dependencies",
		kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"yarn add --ignore-scripts 'zz-parent@^1.1.0'"},
			4: {"yarn add --mode=update-lockfile 'zz-parent@^1.1.0'"}}},
	{name: "install-dev", template: TemplateInstall, fixture: "app", named: []string{"zz-tool"}, target: "1.1.0", section: "devDependencies",
		kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"yarn add --ignore-scripts --dev 'zz-tool@^1.1.0'"},
			4: {"yarn add --mode=update-lockfile -D 'zz-tool@^1.1.0'"}}},
	{name: "install-optional", template: TemplateInstall, fixture: "app", named: []string{"zz-opt"}, target: "1.0.1", section: "optionalDependencies",
		kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"yarn add --ignore-scripts --optional 'zz-opt@^1.0.1'"},
			4: {"yarn add --mode=update-lockfile -O 'zz-opt@^1.0.1'"}}},
	{name: "install-exact-scoped", template: TemplateInstall, fixture: "app", named: []string{"@zz-scope/pkg"}, target: "1.0.1",
		section: "dependencies", exact: true, kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"yarn add --ignore-scripts --exact '@zz-scope/pkg@1.0.1'"},
			4: {"yarn add --mode=update-lockfile -E '@zz-scope/pkg@1.0.1'"}}},
	{name: "install-member", template: TemplateInstall, fixture: "workspaces", member: "packages/a", named: []string{"zz-parent"}, target: "1.1.0",
		section: "dependencies", kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"yarn --cwd packages/a add --ignore-scripts 'zz-parent@^1.1.0'"},
			4: {"yarn --cwd packages/a add --mode=update-lockfile 'zz-parent@^1.1.0'"}}},
	{name: "install-workspace-root", template: TemplateInstall, fixture: "workspaces", named: []string{"zz-leaf"}, target: "1.0.1",
		section: "dependencies", kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"yarn add --ignore-scripts -W 'zz-leaf@^1.0.1'"},
			4: {"yarn add --mode=update-lockfile 'zz-leaf@^1.0.1'"}}},
	{name: "refresh-transitive", template: TemplateRefresh, fixture: "app", named: []string{"zz-child"},
		kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"yarn upgrade --ignore-scripts 'zz-child'"},
			4: {"yarn up -R --mode=update-lockfile 'zz-child'"}}},
	{name: "refresh-declared", template: TemplateRefresh, fixture: "app", named: []string{"zz-parent"},
		kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"yarn upgrade --ignore-scripts 'zz-parent'"},
			4: {"yarn up -R --mode=update-lockfile 'zz-parent'"}}},
	{name: "refresh-workspaces", template: TemplateRefresh, fixture: "workspaces", named: []string{"zz-child"},
		kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"yarn upgrade --ignore-scripts 'zz-child'"},
			4: {"yarn up -R --mode=update-lockfile 'zz-child'"}}},
	{name: "refresh-entry-delete", template: TemplateRefresh, fixture: "app", named: []string{"zz-child"},
		kinds: map[int]string{1: kindProcedure}, commands: map[int][]string{
			1: {"yarn install --ignore-scripts --non-interactive"}}},
	{name: "remove", template: TemplateRemove, fixture: "app", named: []string{"zz-tool"}, section: "devDependencies",
		kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"yarn remove --ignore-scripts 'zz-tool'"},
			4: {"yarn remove --mode=update-lockfile 'zz-tool'"}}},
	{name: "remove-member", template: TemplateRemove, fixture: "workspaces", member: "packages/b", named: []string{"zz-tool"},
		section: "devDependencies", kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"yarn --cwd packages/b remove --ignore-scripts 'zz-tool'"},
			4: {"yarn --cwd packages/b remove --mode=update-lockfile 'zz-tool'"}}},
	{name: "remove-workspace-root", template: TemplateRemove, fixture: "workspaces", named: []string{"zz-tool"}, section: "devDependencies",
		kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"yarn remove --ignore-scripts -W 'zz-tool'"},
			4: {"yarn remove --mode=update-lockfile 'zz-tool'"}}},
	{name: "override", template: TemplateOverride, fixture: "app", named: []string{"zz-dot.js", "zz-leaf"}, target: "1.0.1",
		kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"npm pkg set 'resolutions[zz-dot.js]=1.0.1'", "npm pkg set 'resolutions[zz-leaf]=1.0.1'", "yarn install --ignore-scripts"},
			4: {"npm pkg set 'resolutions[zz-dot.js]=1.0.1'", "npm pkg set 'resolutions[zz-leaf]=1.0.1'",
				"yarn install --mode=update-lockfile --no-immutable"}}},
	{name: "override-workspaces", template: TemplateOverride, fixture: "workspaces", named: []string{"zz-child"}, target: "1.0.1",
		kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"npm pkg set 'resolutions[zz-child]=1.0.1'", "yarn install --ignore-scripts"},
			4: {"npm pkg set 'resolutions[zz-child]=1.0.1'", "yarn install --mode=update-lockfile --no-immutable"}}},
	{name: "override-declared", template: TemplateOverride, fixture: "app", named: []string{"@zz-scope/pkg"}, target: "1.0.1",
		kinds: map[int]string{1: kindGuard, 4: kindTemplate}, commands: map[int][]string{
			1: {"npm pkg set 'resolutions[@zz-scope/pkg]=1.0.1'", "yarn install --ignore-scripts"},
			4: {"npm pkg set 'resolutions[@zz-scope/pkg]=1.0.1'", "yarn install --mode=update-lockfile --no-immutable"}}},
	{name: "wrong-line-1-on-berry", template: TemplateInstall, fixture: "app", named: []string{"zz-parent"}, target: "1.1.0",
		section: "dependencies", kinds: map[int]string{1: kindWrongLine}, runsOn: 4, commands: map[int][]string{
			1: {"yarn add --mode=update-lockfile 'zz-parent@^1.1.0'"}}},
	{name: "wrong-line-4-on-v1", template: TemplateInstall, fixture: "app", named: []string{"zz-parent"}, target: "1.1.0",
		section: "dependencies", kinds: map[int]string{4: kindWrongLine}, runsOn: 1, commands: map[int][]string{
			4: {"yarn add --ignore-scripts 'zz-parent@^1.1.0'"}}},
	{name: "journey-refresh", template: TemplateRefresh, fixture: "journey", named: []string{"zz-child"},
		kinds: map[int]string{4: kindTemplate}, commands: map[int][]string{
			4: {"yarn up -R --mode=update-lockfile 'zz-child'"}}},
	{name: "journey-refresh-entry-delete", template: TemplateRefresh, fixture: "journey", named: []string{"zz-child"},
		kinds: map[int]string{1: kindProcedure}, commands: map[int][]string{
			1: {"yarn install --ignore-scripts --non-interactive"}}},
	{name: "journey-install", template: TemplateInstall, fixture: "journey", named: []string{"zz-tool"}, target: "1.1.0", section: "dependencies",
		kinds: onBoth(kindTemplate), commands: map[int][]string{
			1: {"yarn add --ignore-scripts 'zz-tool@^1.1.0'"},
			4: {"yarn add --mode=update-lockfile 'zz-tool@^1.1.0'"}}},
}

func yarnCaseNamed(name string) (yarnCase, bool) {
	i := slices.IndexFunc(yarnCases, func(c yarnCase) bool { return c.name == name })
	if i < 0 {
		return yarnCase{}, false
	}
	return yarnCases[i], true
}

// subjectFile is the case's subject manifest.
func (c yarnCase) subjectFile() string {
	if c.member == "" {
		return "package.json"
	}
	return c.member + "/package.json"
}

// lockLine is the line whose before lockfile the case runs on.
func (c yarnCase) lockLine(line int) int {
	if c.runsOn != 0 {
		return c.runsOn
	}
	return line
}

// versionMove is one entry of lockfile_delta: a locked version of a package removed, added, or
// both.
type versionMove struct {
	Name string `json:"name"`
	From string `json:"from"`
	To   string `json:"to"`
}

// manifestMove is one entry of manifest_delta: a changed declaration, or a file whose layout
// Yarn rewrote beyond its declarations.
type manifestMove struct {
	File, Section, Name, From, To string
	Reformatted                   bool
}

func (m manifestMove) MarshalJSON() ([]byte, error) {
	if m.Reformatted {
		return json.Marshal(struct {
			File        string `json:"file"`
			Reformatted bool   `json:"reformatted"`
		}{m.File, true})
	}
	return json.Marshal(struct {
		File    string `json:"file"`
		Section string `json:"section"`
		Name    string `json:"name"`
		From    string `json:"from"`
		To      string `json:"to"`
	}{m.File, m.Section, m.Name, m.From, m.To})
}

func (m *manifestMove) UnmarshalJSON(data []byte) error {
	var raw struct {
		File        string `json:"file"`
		Section     string `json:"section"`
		Name        string `json:"name"`
		From        string `json:"from"`
		To          string `json:"to"`
		Reformatted bool   `json:"reformatted"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&raw); err != nil {
		return err
	}
	*m = manifestMove{File: raw.File, Section: raw.Section, Name: raw.Name, From: raw.From, To: raw.To, Reformatted: raw.Reformatted}
	return nil
}

// yarnRecord is one entry of confirmations.json (D-4).
type yarnRecord struct {
	Tool          string         `json:"tool"`
	Line          int            `json:"line"`
	YarnVersion   string         `json:"yarn_version"`
	NodeVersion   string         `json:"node_version"`
	NPMVersion    string         `json:"npm_version"`
	Kind          string         `json:"kind"`
	Template      string         `json:"template"`
	Case          string         `json:"case"`
	Fixture       string         `json:"fixture"`
	Member        string         `json:"member"`
	Commands      []string       `json:"commands"`
	Named         []string       `json:"named"`
	Target        string         `json:"target"`
	Result        string         `json:"result"`
	Failures      []string       `json:"failures"`
	LockfileDelta []versionMove  `json:"lockfile_delta"`
	ManifestDelta []manifestMove `json:"manifest_delta"`
	Date          string         `json:"date"`
}

// yarnRecordFields are the fields every record must carry.
var yarnRecordFields = []string{"tool", "line", "yarn_version", "node_version", "npm_version", "kind", "template", "case", "fixture",
	"member", "commands", "named", "target", "result", "failures", "lockfile_delta", "manifest_delta", "date"}

type yarnConfirmations struct {
	Schema  int          `json:"schema"`
	Records []yarnRecord `json:"records"`
}

func sortYarnRecords(records []yarnRecord) {
	slices.SortFunc(records, func(a, b yarnRecord) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Template, b.Template), cmp.Compare(a.Case, b.Case))
	})
}

// encodeYarnConfirmations is the canonical form: two-space indentation, records sorted by line,
// template and case, no HTML escaping, a final newline.
func encodeYarnConfirmations(records []yarnRecord) ([]byte, error) {
	sorted := slices.Clone(records)
	sortYarnRecords(sorted)
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(yarnConfirmations{Schema: 1, Records: sorted}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// beforeLockPath and afterLockPath are where a fixture's lockfiles are recorded, relative to
// yarnCommandsDir.
func beforeLockPath(fixture string, line int) string {
	return path.Join(fixture, fmt.Sprint(line), "yarn.lock")
}

func afterLockPath(fixture string, line int, name string) string {
	return path.Join(fixture, fmt.Sprint(line), name, "yarn.lock")
}

// declarationSections are the manifest fields a template may change; edgeSections are those
// that declare a dependency edge.
var (
	declarationSections = []string{"dependencies", "devDependencies", "optionalDependencies", "peerDependencies", "resolutions"}
	edgeSections        = []string{"dependencies", "devDependencies", "optionalDependencies"}
)

// manifestDecl is what one package.json declares.
type manifestDecl struct {
	name     string
	sections map[string]map[string]string
}

// declSet is the declarations of a project's manifests, by file path.
type declSet map[string]manifestDecl

func readDecls(files map[string][]byte) (declSet, error) {
	out := declSet{}
	for file, data := range files {
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, fmt.Errorf("%s: %v", file, err)
		}
		m := manifestDecl{sections: map[string]map[string]string{}}
		if raw["name"] != nil {
			_ = json.Unmarshal(raw["name"], &m.name)
		}
		for _, section := range declarationSections {
			if raw[section] == nil {
				continue
			}
			var values map[string]string
			if err := json.Unmarshal(raw[section], &values); err != nil {
				return nil, fmt.Errorf("%s: %s: %v", file, section, err)
			}
			if len(values) > 0 {
				m.sections[section] = values
			}
		}
		out[file] = m
	}
	return out, nil
}

// apply derives the after declarations from the before ones and a record's manifest_delta.
func (d declSet) apply(moves []manifestMove) declSet {
	out := declSet{}
	for file, m := range d {
		c := manifestDecl{name: m.name, sections: map[string]map[string]string{}}
		for section, values := range m.sections {
			c.sections[section] = maps.Clone(values)
		}
		out[file] = c
	}
	for _, move := range moves {
		if move.Reformatted {
			continue
		}
		m, ok := out[move.File]
		if !ok {
			m = manifestDecl{sections: map[string]map[string]string{}}
			out[move.File] = m
		}
		if move.To == "" {
			delete(m.sections[move.Section], move.Name)
			if len(m.sections[move.Section]) == 0 {
				delete(m.sections, move.Section)
			}
			continue
		}
		if m.sections[move.Section] == nil {
			m.sections[move.Section] = map[string]string{}
		}
		m.sections[move.Section][move.Name] = move.To
	}
	return out
}

// diffDecls lists every declaration that differs, in file, section and name order.
func diffDecls(before, after declSet) []manifestMove {
	var out []manifestMove
	files := slices.Sorted(maps.Keys(maps.Collect(func(yield func(string, bool) bool) {
		for f := range before {
			yield(f, true)
		}
		for f := range after {
			yield(f, true)
		}
	})))
	for _, file := range files {
		for _, section := range declarationSections {
			b, a := before[file].sections[section], after[file].sections[section]
			names := slices.Sorted(maps.Keys(maps.Collect(func(yield func(string, bool) bool) {
				for n := range b {
					yield(n, true)
				}
				for n := range a {
					yield(n, true)
				}
			})))
			for _, name := range names {
				if b[name] != a[name] {
					out = append(out, manifestMove{File: file, Section: section, Name: name, From: b[name], To: a[name]})
				}
			}
		}
	}
	return out
}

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
	var failures []string
	keys := slices.SortedFunc(maps.Keys(maps.Collect(func(yield func(edgeKey, bool) bool) {
		for k := range before.edges {
			yield(k, true)
		}
		for k := range after.edges {
			yield(k, true)
		}
	})), func(a, b edgeKey) int { return cmp.Compare(a.String(), b.String()) })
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
	subject := edgeKey{manifest: true, source: c.subjectFile()}
	if len(c.named) > 0 {
		subject.dep = c.named[0]
	}
	wantRange := "^" + c.target
	if c.exact {
		wantRange = c.target
	}
	for _, key := range keys {
		named := slices.Contains(c.named, key.dep)
		switch {
		case c.template == TemplateInstall && key == subject:
			want := map[string][]string{wantRange: {c.named[0] + "@" + c.target}}
			if !maps.EqualFunc(after.edges[key], want, slices.Equal) {
				failures = append(failures, fmt.Sprintf("edge %s does not resolve to %s@%s through %s", key, c.named[0], c.target, wantRange))
			}
			continue
		case c.template == TemplateInstall && !key.manifest && key.source == c.named[0]:
			continue // the edges of the installed version
		case c.template == TemplateRemove && key == subject:
			if len(after.edges[key]) > 0 {
				failures = append(failures, fmt.Sprintf("edge %s is still declared", key))
			}
			continue
		case c.template == TemplateRefresh && named:
			for _, rng := range slices.Sorted(maps.Keys(after.edges[key])) {
				want := highestInRange(key.dep, rng)
				if got := after.edges[key][rng]; !slices.Equal(got, []string{key.dep + "@" + want}) {
					failures = append(failures, fmt.Sprintf("edge %s (%s) resolves to %s, not the highest version in range, %s", key, rng,
						describePairs(got), want))
				}
			}
			continue
		case c.template == TemplateOverride && named:
			for _, rng := range slices.Sorted(maps.Keys(after.edges[key])) {
				if got := after.edges[key][rng]; !slices.Equal(got, []string{key.dep + "@" + c.target}) {
					failures = append(failures, fmt.Sprintf("edge %s (%s) resolves to %s, not the target %s", key, rng, describePairs(got), c.target))
				}
			}
			continue
		}
		for _, rng := range slices.Sorted(maps.Keys(before.edges[key])) {
			b, a := before.edges[key][rng], after.edges[key][rng]
			if a != nil && !slices.Equal(a, b) {
				failures = append(failures, fmt.Sprintf("edge %s (%s) moved from %s to %s", key, rng, describePairs(b), describePairs(a)))
			}
		}
	}
	var want []manifestMove
	switch c.template {
	case TemplateInstall:
		want = []manifestMove{{File: c.subjectFile(), Section: c.section, Name: c.named[0],
			From: beforeDecls[c.subjectFile()].sections[c.section][c.named[0]], To: wantRange}}
	case TemplateRemove:
		want = []manifestMove{{File: c.subjectFile(), Section: c.section, Name: c.named[0], From: beforeDecls[c.subjectFile()].sections[c.section][c.named[0]]}}
	case TemplateOverride:
		for _, name := range c.named {
			want = append(want, manifestMove{File: "package.json", Section: "resolutions", Name: name,
				From: beforeDecls["package.json"].sections["resolutions"][name], To: c.target})
		}
	}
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

// rewriteOrigin replaces the stub's origin in a v1 lockfile with the public registry's, in
// plain and in URL-encoded form, for every lockfile written to or compared with the records
// (D-3). No Yarn ever runs on a rewritten file.
func rewriteOrigin(lock []byte, origin string) []byte {
	lock = bytes.ReplaceAll(lock, []byte(origin), []byte("https://registry.yarnpkg.com"))
	encoded := strings.NewReplacer(":", "%3A", "/", "%2F").Replace(origin)
	return bytes.ReplaceAll(lock, []byte(encoded), []byte("https%3A%2F%2Fregistry.yarnpkg.com"))
}

// recomputeCase judges a recorded case from committed files only: its fixture's before
// manifests and before lockfile, its recorded after lockfile and the after declarations derived
// from its manifest_delta. It returns the rule failures and the lockfile delta.
func recomputeCase(c yarnCase, r yarnRecord, beforeManifests map[string][]byte, beforeLock, afterLock []byte) ([]string, []versionMove, error) {
	beforeDecls, err := readDecls(beforeManifests)
	if err != nil {
		return nil, nil, err
	}
	afterDecls := beforeDecls.apply(r.ManifestDelta)
	return judgeLockfiles(c, beforeDecls, afterDecls, beforeLock, afterLock)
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

func readFixtureManifests(t *testing.T, root, fixture string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	for _, file := range yarnFixtures[fixture] {
		out[file] = read(t, filepath.Join(root, fixture, filepath.FromSlash(file)))
	}
	return out
}

func invented(name string) bool {
	return strings.HasPrefix(name, "zz-") || strings.HasPrefix(name, "@zz-scope/")
}

var (
	stubOrigin   = regexp.MustCompile(`127\.0\.0\.1|localhost|\[::1\]`)
	absolutePath = regexp.MustCompile(`(?:^|[\s"'=(:])(?:/(?:Users|home|var|private|tmp|etc|opt|usr|root)\b|[A-Za-z]:\\)`)
	recordDate   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// TestYarnConfirmations checks the committed records with no Yarn and no network (AC3).
func TestYarnConfirmations(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(yarnCommandsDir, "confirmations.json"))
	if err != nil {
		t.Fatal("run the Yarn harness to record confirmations.json:", err)
	}
	checkYarnConfirmations(t, yarnCommandsDir, data)
}

func checkYarnConfirmations(t *testing.T, root string, data []byte) {
	t.Helper()
	var raw struct {
		Schema  int               `json:"schema"`
		Records []json.RawMessage `json:"records"`
	}
	if err := json.Unmarshal(data, &raw); err != nil || raw.Schema != 1 {
		t.Fatalf("confirmations.json: schema %d, %v", raw.Schema, err)
	}
	var records []yarnRecord
	for i, message := range raw.Records {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(message, &fields); err != nil {
			t.Fatal(err)
		}
		for _, field := range yarnRecordFields {
			if _, ok := fields[field]; !ok {
				t.Errorf("record %d has no %s", i, field)
			}
		}
		var r yarnRecord
		decoder := json.NewDecoder(bytes.NewReader(message))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&r); err != nil {
			t.Fatalf("record %d: %v", i, err)
		}
		records = append(records, r)
	}
	if canonical, err := encodeYarnConfirmations(records); err != nil || !bytes.Equal(canonical, data) {
		t.Error("confirmations.json is not in canonical form (sorted by line, template and case; two-space indentation)")
	}
	if stubOrigin.Match(data) || absolutePath.Match(data) {
		t.Error("confirmations.json names the stub's origin or an absolute path")
	}
	seen := map[string]bool{}
	for _, r := range records {
		id := fmt.Sprintf("Yarn %d %s", r.Line, r.Case)
		if seen[id] {
			t.Errorf("%s: recorded twice", id)
		}
		seen[id] = true
		checkYarnRecord(t, root, r)
	}
	for _, c := range yarnCases {
		for _, line := range yarnLines {
			if _, ok := c.kinds[line]; ok && !seen[fmt.Sprintf("Yarn %d %s", line, c.name)] {
				t.Errorf("Yarn %d %s: no record", line, c.name)
			}
		}
	}
	for _, line := range yarnCommandLines {
		if !yarnTemplateConfirmed(records, line, TemplateInstall) {
			t.Errorf("Yarn %d has commands but no confirmed install", line)
		}
	}
	for template, lines := range confirmed["yarn"] {
		for _, line := range lines {
			if !yarnTemplateConfirmed(records, line, template) {
				t.Errorf("the digest writes the %s template for Yarn %d, which has a failed case there", template, line)
			}
		}
	}
	checkYarnLockfiles(t, root, records)
}

// yarnTemplateConfirmed reports whether every template case of a template on a line is
// confirmed, and there is at least one.
func yarnTemplateConfirmed(records []yarnRecord, line int, template Template) bool {
	n := 0
	for _, r := range records {
		if r.Line == line && r.Kind == kindTemplate && r.Template == string(template) {
			if r.Result != resultConfirmed {
				return false
			}
			n++
		}
	}
	return n > 0
}

func checkYarnRecord(t *testing.T, root string, r yarnRecord) {
	t.Helper()
	id := fmt.Sprintf("Yarn %d %s", r.Line, r.Case)
	c, ok := yarnCaseNamed(r.Case)
	if !ok {
		t.Errorf("%s: not a case of the case table", id)
		return
	}
	if kind, ok := c.kinds[r.Line]; !ok || kind != r.Kind {
		t.Errorf("%s: kind %q, the case table says %q", id, r.Kind, kind)
	}
	if r.Tool != "yarn" || r.Template != string(c.template) || r.Fixture != c.fixture || r.Member != c.member || r.Target != c.target ||
		!slices.Equal(r.Named, c.named) || !slices.Equal(r.Commands, c.commands[r.Line]) {
		t.Errorf("%s: the record's tool, template, fixture, member, target, named or commands differ from the case table", id)
	}
	if r.YarnVersion == "" || !strings.HasPrefix(r.YarnVersion, fmt.Sprint(r.Line)+".") || r.NodeVersion == "" {
		t.Errorf("%s: Yarn version %q or Node version %q", id, r.YarnVersion, r.NodeVersion)
	}
	runsNPM := slices.ContainsFunc(r.Commands, func(s string) bool { return strings.HasPrefix(s, "npm ") })
	if runsNPM != (r.NPMVersion != "") {
		t.Errorf("%s: npm_version %q is set only on a case that runs npm", id, r.NPMVersion)
	}
	if _, err := time.Parse(time.DateOnly, r.Date); err != nil || !recordDate.MatchString(r.Date) {
		t.Errorf("%s: date %q is not YYYY-MM-DD", id, r.Date)
	}
	switch {
	case !slices.Contains([]string{resultConfirmed, resultFailed, resultObserved}, r.Result):
		t.Errorf("%s: result %q", id, r.Result)
	case (r.Result == resultObserved) != (r.Kind == kindWrongLine):
		t.Errorf("%s: result %q on a %s record; observed is the result of a wrong-line record only", id, r.Result, r.Kind)
	case r.Result != resultObserved && (r.Result == resultConfirmed) != (len(r.Failures) == 0):
		t.Errorf("%s: result %q with failures %q", id, r.Result, r.Failures)
	}
	for _, name := range r.Named {
		if !invented(name) {
			t.Errorf("%s: %q is not an invented name", id, name)
		}
	}
	for _, m := range r.LockfileDelta {
		if !invented(m.Name) {
			t.Errorf("%s: %q is not an invented name", id, m.Name)
		}
	}
	for _, m := range r.ManifestDelta {
		if m.Reformatted && m.Name != "" || !m.Reformatted && !invented(m.Name) || filepath.IsAbs(m.File) || path.Base(m.File) != "package.json" {
			t.Errorf("%s: manifest_delta entry %+v", id, m)
		}
	}
	if filepath.IsAbs(r.Fixture) || filepath.IsAbs(r.Member) {
		t.Errorf("%s: an absolute path", id)
	}
	beforeLock, err1 := os.ReadFile(filepath.Join(root, filepath.FromSlash(beforeLockPath(c.fixture, c.lockLine(r.Line)))))
	afterLock, err2 := os.ReadFile(filepath.Join(root, filepath.FromSlash(afterLockPath(c.fixture, r.Line, c.name))))
	if err1 != nil || err2 != nil {
		t.Errorf("%s: recorded lockfiles: %v, %v", id, err1, err2)
		return
	}
	rules, moves, err := recomputeCase(c, r, readFixtureManifests(t, root, c.fixture), beforeLock, afterLock)
	if err != nil {
		t.Errorf("%s: %v", id, err)
		return
	}
	if !slices.Equal(moves, r.LockfileDelta) {
		t.Errorf("%s: lockfile_delta %v, the recorded lockfiles give %v", id, r.LockfileDelta, moves)
	}
	if r.Kind == kindWrongLine {
		return
	}
	recorded := slices.DeleteFunc(slices.Clone(r.Failures), func(f string) bool { return strings.HasPrefix(f, runFailure) })
	if !slices.Equal(recorded, rules) {
		t.Errorf("%s: recorded rule failures %q, the committed files give %q", id, recorded, rules)
	}
}

// checkYarnLockfiles checks every recorded lockfile: each belongs to a record or is a before
// lockfile, names only invented packages and no stub origin.
func checkYarnLockfiles(t *testing.T, root string, records []yarnRecord) {
	t.Helper()
	known := map[string]bool{}
	for _, r := range records {
		c, _ := yarnCaseNamed(r.Case)
		known[beforeLockPath(r.Fixture, c.lockLine(r.Line))] = true
		known[afterLockPath(r.Fixture, r.Line, r.Case)] = true
	}
	err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || entry.Name() != "yarn.lock" {
			return err
		}
		rel, _ := filepath.Rel(root, file)
		rel = filepath.ToSlash(rel)
		if !known[rel] {
			t.Errorf("%s belongs to no record", rel)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if stubOrigin.Match(data) || absolutePath.Match(data) {
			t.Errorf("%s names the stub's origin or an absolute path", rel)
		}
		lock, err := yarnlock.Read(data)
		if err != nil {
			return nil // an unreadable after lockfile is the case's own failure
		}
		for _, e := range lock.Entries {
			if !invented(e.Name) {
				t.Errorf("%s locks %q, which is not an invented name", rel, e.Name)
			}
		}
		return nil
	})
	if err != nil {
		t.Error(err)
	}
}

// manifestLayout compares a manifest before and after a case beyond its declarations: other
// reports a change to any field that is not a declaration section, reformatted a layout rewritten
// beyond the declarations (indentation, spacing or the order of fields). The fixtures are written
// with two-space indentation, as Yarn and npm write a manifest.
func manifestLayout(before, after []byte) (other, reformatted bool, err error) {
	if bytes.Equal(before, after) {
		return false, false, nil
	}
	beforeKeys, beforeFields, err := orderedFields(before)
	if err != nil {
		return false, false, err
	}
	afterKeys, afterFields, err := orderedFields(after)
	if err != nil {
		return false, false, err
	}
	rest := func(keys []string) []string {
		return slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return slices.Contains(declarationSections, k) })
	}
	b, a := rest(beforeKeys), rest(afterKeys)
	if !slices.Equal(slices.Sorted(slices.Values(b)), slices.Sorted(slices.Values(a))) {
		other = true
	}
	for _, key := range b {
		var x, y any
		if afterFields[key] == nil || json.Unmarshal(beforeFields[key], &x) != nil || json.Unmarshal(afterFields[key], &y) != nil {
			continue
		}
		xs, _ := json.Marshal(x)
		ys, _ := json.Marshal(y)
		if !bytes.Equal(xs, ys) {
			other = true
		}
	}
	common := func(keys []string, in map[string]json.RawMessage) []string {
		return slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return in[k] == nil })
	}
	if !slices.Equal(common(beforeKeys, afterFields), common(afterKeys, beforeFields)) {
		reformatted = true
	}
	var compact, indented bytes.Buffer
	if err := json.Compact(&compact, after); err != nil {
		return false, false, err
	}
	_ = json.Indent(&indented, compact.Bytes(), "", "  ")
	indented.WriteByte('\n')
	if !bytes.Equal(indented.Bytes(), after) {
		reformatted = true
	}
	return other, reformatted, nil
}

// orderedFields returns a JSON object's top-level keys in their written order, and its fields.
func orderedFields(data []byte) ([]string, map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if _, err := decoder.Token(); err != nil {
		return nil, nil, err
	}
	var keys []string
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, nil, err
		}
		keys = append(keys, token.(string))
		var skip json.RawMessage
		if err := decoder.Decode(&skip); err != nil {
			return nil, nil, err
		}
	}
	return keys, fields, nil
}

// v1Lock writes a v1 lockfile from blocks, each a header and its body lines.
func v1Lock(blocks ...string) []byte {
	return []byte("# yarn lockfile v1\n\n\n" + strings.Join(blocks, "\n"))
}

func berryLock(blocks ...string) []byte {
	return []byte("__metadata:\n  version: 10\n  cacheKey: 10c0\n\n" + strings.Join(blocks, "\n"))
}

// TestYarnLockDelta tests the delta rule of each template and the entry-delete rule on small
// hand-written lockfiles of both formats (AC4).
func TestYarnLockDelta(t *testing.T) {
	const (
		child      = "zz-child@^1.0.0, zz-child@~1.0.0:\n  version \"1.0.0\"\n"
		childNew   = "zz-child@^1.0.0, zz-child@~1.0.0:\n  version \"1.0.1\"\n"
		childOld   = "zz-child@0.9.0:\n  version \"0.9.0\"\n"
		other      = "zz-other@^1.0.0:\n  version \"1.0.0\"\n  dependencies:\n    zz-child \"~1.0.0\"\n"
		parent     = "zz-parent@^1.0.0:\n  version \"1.0.0\"\n  dependencies:\n    zz-child \"^1.0.0\"\n"
		parentUp   = "zz-parent@^1.1.0:\n  version \"1.1.0\"\n  dependencies:\n    zz-child \"^1.0.0\"\n"
		parentIn   = "zz-parent@^1.0.0:\n  version \"1.1.0\"\n  dependencies:\n    zz-child \"^1.0.0\"\n"
		second     = "zz-second@1.0.0:\n  version \"1.0.0\"\n  dependencies:\n    zz-child \"0.9.0\"\n"
		tool       = "zz-tool@^1.0.0:\n  version \"1.0.0\"\n"
		manifest   = `{"name": "zz-app", "dependencies": {"zz-other": "^1.0.0", "zz-parent": "^1.0.0", "zz-second": "1.0.0"}, "devDependencies": {"zz-tool": "^1.0.0"}}`
		installed  = `{"name": "zz-app", "dependencies": {"zz-other": "^1.0.0", "zz-parent": "^1.1.0", "zz-second": "1.0.0"}, "devDependencies": {"zz-tool": "^1.0.0"}}`
		removed    = `{"name": "zz-app", "dependencies": {"zz-other": "^1.0.0", "zz-parent": "^1.0.0", "zz-second": "1.0.0"}, "devDependencies": {}}`
		overridden = `{"name": "zz-app", "dependencies": {"zz-other": "^1.0.0", "zz-parent": "^1.0.0", "zz-second": "1.0.0"}, "devDependencies": {"zz-tool": "^1.0.0"}, "resolutions": {"zz-child": "1.0.1"}}`
		bumped     = `{"name": "zz-app", "dependencies": {"zz-other": "^1.0.0", "zz-parent": "^1.1.0", "zz-second": "1.0.0"}, "devDependencies": {"zz-tool": "^1.1.0"}}`
	)
	beforeV1 := v1Lock(child, childOld, other, parent, second, tool)
	install := yarnCase{template: TemplateInstall, named: []string{"zz-parent"}, target: "1.1.0", section: "dependencies"}
	refresh := yarnCase{template: TemplateRefresh, named: []string{"zz-child"}}
	refreshParent := yarnCase{template: TemplateRefresh, named: []string{"zz-parent"}}
	remove := yarnCase{template: TemplateRemove, named: []string{"zz-tool"}, section: "devDependencies"}
	override := yarnCase{template: TemplateOverride, named: []string{"zz-child"}, target: "1.0.1"}

	const (
		bRoot   = "\"zz-app@workspace:.\":\n  version: 0.0.0-use.local\n  resolution: \"zz-app@workspace:.\"\n  languageName: unknown\n  linkType: soft\n"
		bChild  = "\"zz-child@npm:^1.0.0, zz-child@npm:~1.0.0\":\n  version: 1.0.0\n  resolution: \"zz-child@npm:1.0.0\"\n  languageName: node\n  linkType: hard\n"
		bChildU = "\"zz-child@npm:^1.0.0, zz-child@npm:~1.0.0\":\n  version: 1.0.1\n  resolution: \"zz-child@npm:1.0.1\"\n  languageName: node\n  linkType: hard\n"
		bChildR = "\"zz-child@npm:1.0.1\":\n  version: 1.0.1\n  resolution: \"zz-child@npm:1.0.1\"\n  languageName: node\n  linkType: hard\n"
		bChildO = "\"zz-child@npm:0.9.0\":\n  version: 0.9.0\n  resolution: \"zz-child@npm:0.9.0\"\n  languageName: node\n  linkType: hard\n"
		bOther  = "\"zz-other@npm:^1.0.0\":\n  version: 1.0.0\n  resolution: \"zz-other@npm:1.0.0\"\n  dependencies:\n    zz-child: \"npm:~1.0.0\"\n  languageName: node\n  linkType: hard\n"
		bParent = "\"zz-parent@npm:^1.0.0\":\n  version: 1.0.0\n  resolution: \"zz-parent@npm:1.0.0\"\n  dependencies:\n    zz-child: \"npm:^1.0.0\"\n  languageName: node\n  linkType: hard\n"
		bParUp  = "\"zz-parent@npm:^1.1.0\":\n  version: 1.1.0\n  resolution: \"zz-parent@npm:1.1.0\"\n  dependencies:\n    zz-child: \"npm:^1.0.0\"\n  languageName: node\n  linkType: hard\n"
		bSecond = "\"zz-second@npm:1.0.0\":\n  version: 1.0.0\n  resolution: \"zz-second@npm:1.0.0\"\n  dependencies:\n    zz-child: \"npm:0.9.0\"\n  languageName: node\n  linkType: hard\n"
		bTool   = "\"zz-tool@npm:^1.0.0\":\n  version: 1.0.0\n  resolution: \"zz-tool@npm:1.0.0\"\n  languageName: node\n  linkType: hard\n"
		bToolU  = "\"zz-tool@npm:^1.0.0\":\n  version: 1.1.0\n  resolution: \"zz-tool@npm:1.1.0\"\n  languageName: node\n  linkType: hard\n"
	)
	beforeBerry := berryLock(bRoot, bChildO, bChild, bOther, bParent, bSecond, bTool)

	for _, tc := range []struct {
		name                string
		c                   yarnCase
		before, after       []byte
		manifestAfter, want string // want: "" passes, otherwise a substring of a failure
		moves               []versionMove
	}{
		{"v1 install", install, beforeV1, v1Lock(child, childOld, other, parentUp, second, tool), installed, "",
			[]versionMove{{"zz-parent", "1.0.0", "1.1.0"}}},
		{"v1 install moved another package", install, beforeV1, v1Lock(child, childOld, other, parentUp, second,
			"zz-tool@^1.0.0:\n  version \"1.1.0\"\n"), installed, "edge package.json → zz-tool (^1.0.0) moved from zz-tool@1.0.0 to zz-tool@1.1.0", nil},
		{"v1 install missed the target", install, beforeV1, v1Lock(child, childOld, other,
			"zz-parent@^1.1.0:\n  version \"1.0.0\"\n  dependencies:\n    zz-child \"^1.0.0\"\n", second, tool), installed,
			"edge package.json → zz-parent does not resolve to zz-parent@1.1.0 through ^1.1.0", nil},
		{"v1 install changed another declaration", install, beforeV1, v1Lock(child, childOld, other, parentUp, second,
			"zz-tool@^1.1.0:\n  version \"1.1.0\"\n"), bumped, "package.json devDependencies zz-tool changed from \"^1.0.0\" to \"^1.1.0\"", nil},
		{"v1 refresh", refresh, beforeV1, v1Lock(childNew, childOld, other, parent, second, tool), manifest, "",
			[]versionMove{{"zz-child", "1.0.0", "1.0.1"}}},
		{"v1 refresh short of the highest version", refresh, beforeV1, beforeV1, manifest,
			"edge zz-parent → zz-child (^1.0.0) resolves to zz-child@1.0.0, not the highest version in range, 1.0.1", nil},
		{"v1 refresh moved a dependency of the named package", refreshParent, beforeV1, v1Lock(
			"zz-child@^1.0.0:\n  version \"1.0.1\"\n", "zz-child@~1.0.0:\n  version \"1.0.0\"\n", childOld, other, parentIn, second, tool), manifest,
			"edge zz-parent → zz-child (^1.0.0) moved from zz-child@1.0.0 to zz-child@1.0.1", nil},
		{"v1 refresh changed the manifest", refresh, beforeV1, v1Lock(childNew, childOld, other, parentUp, second, tool), installed,
			"package.json dependencies zz-parent changed", nil},
		{"v1 remove", remove, beforeV1, v1Lock(child, childOld, other, parent, second), removed, "", []versionMove{{"zz-tool", "1.0.0", ""}}},
		{"v1 remove left an orphan", remove, beforeV1, beforeV1, removed, "zz-tool@1.0.0 is locked but no edge resolves to it", nil},
		{"v1 override", override, beforeV1, v1Lock("zz-child@0.9.0, zz-child@1.0.1, zz-child@^1.0.0, zz-child@~1.0.0:\n  version \"1.0.1\"\n",
			other, parent, second, tool), overridden, "", []versionMove{{"zz-child", "0.9.0", "1.0.1"}, {"zz-child", "1.0.0", ""}}},
		{"v1 override missed the target", override, beforeV1, v1Lock(child, childOld, "zz-child@1.0.1:\n  version \"1.0.1\"\n", other, parent,
			second, tool), overridden, "edge zz-other → zz-child (~1.0.0) resolves to zz-child@1.0.0, not the target 1.0.1", nil},
		{"berry install", install, beforeBerry, berryLock(bRoot, bChildO, bChild, bOther, bParUp, bSecond, bTool), installed, "",
			[]versionMove{{"zz-parent", "1.0.0", "1.1.0"}}},
		{"berry install moved another package", install, beforeBerry, berryLock(bRoot, bChildO, bChild, bOther, bParUp, bSecond, bToolU),
			installed, "edge package.json → zz-tool (^1.0.0) moved from zz-tool@1.0.0 to zz-tool@1.1.0", nil},
		{"berry refresh", refresh, beforeBerry, berryLock(bRoot, bChildO, bChildU, bOther, bParent, bSecond, bTool), manifest, "",
			[]versionMove{{"zz-child", "1.0.0", "1.0.1"}}},
		{"berry override", override, beforeBerry, berryLock(bRoot, bChildR, bOther, bParent, bSecond, bTool), overridden, "",
			[]versionMove{{"zz-child", "0.9.0", "1.0.1"}, {"zz-child", "1.0.0", ""}}},
		{"berry remove", remove, beforeBerry, berryLock(bRoot, bChildO, bChild, bOther, bParent, bSecond), removed, "",
			[]versionMove{{"zz-tool", "1.0.0", ""}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			beforeDecls, err := readDecls(map[string][]byte{"package.json": []byte(manifest)})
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

	t.Run("remove dropped a shared entry", func(t *testing.T) {
		before := map[string][]byte{"package.json": []byte(`{"name": "zz-root", "devDependencies": {"zz-tool": "^1.0.0"}}`),
			"packages/b/package.json": []byte(`{"name": "zz-b", "devDependencies": {"zz-tool": "^1.0.0"}}`)}
		after := maps.Clone(before)
		after["package.json"] = []byte(`{"name": "zz-root", "devDependencies": {}}`)
		beforeDecls, _ := readDecls(before)
		afterDecls, _ := readDecls(after)
		failures, _, err := judgeLockfiles(remove, beforeDecls, afterDecls, v1Lock(tool), v1Lock())
		if err != nil || !slices.Contains(failures, "edge packages/b/package.json → zz-tool (^1.0.0) resolves to no entry") {
			t.Errorf("failures %q, %v", failures, err)
		}
		failures, _, _ = judgeLockfiles(remove, beforeDecls, afterDecls, v1Lock(tool), v1Lock(tool))
		if len(failures) > 0 {
			t.Errorf("a remove that keeps a shared entry: %q", failures)
		}
	})

	t.Run("manifest layout", func(t *testing.T) {
		base := "{\n  \"name\": \"zz-app\",\n  \"version\": \"1.0.0\",\n  \"workspaces\": [\n    \"packages/*\"\n  ],\n  \"dependencies\": {\n    \"zz-leaf\": \"^1.0.0\"\n  }\n}\n"
		for _, lc := range []struct {
			name, after        string
			other, reformatted bool
		}{
			{"unchanged", base, false, false},
			{"a declaration", strings.Replace(base, "^1.0.0", "^1.0.1", 1), false, false},
			{"an empty section left", strings.Replace(base, "{\n    \"zz-leaf\": \"^1.0.0\"\n  }", "{}", 1), false, false},
			{"another field", strings.Replace(base, "\"1.0.0\"", "\"2.0.0\"", 1), true, false},
			{"reformatted", strings.Replace(base, "[\n    \"packages/*\"\n  ]", "[\"packages/*\"]", 1), false, true},
			{"reordered", "{\n  \"version\": \"1.0.0\",\n  \"name\": \"zz-app\",\n  \"workspaces\": [\n    \"packages/*\"\n  ],\n  \"dependencies\": {\n    \"zz-leaf\": \"^1.0.0\"\n  }\n}\n", false, true},
		} {
			other, reformatted, err := manifestLayout([]byte(base), []byte(lc.after))
			if err != nil || other != lc.other || reformatted != lc.reformatted {
				t.Errorf("%s: other %v, reformatted %v, %v", lc.name, other, reformatted, err)
			}
		}
	})

	t.Run("entry delete", func(t *testing.T) {
		alias := "\"zz-alias@npm:zz-child@^1.0.0\":\n  version \"1.0.0\"\n"
		mixed := "\"zz-alias@npm:zz-child@~1.0.0\", zz-child@^2.0.0:\n  version \"2.0.0\"\n"
		scoped := "\"@zz-scope/pkg@1.0.0\":\n  version \"1.0.0\"\n"
		lock := v1Lock(alias, child, childOld, mixed, parent, scoped)
		if got, want := string(deleteEntries(lock, "zz-child")), string(v1Lock(alias, mixed, parent, scoped)); got != want {
			t.Errorf("delete zz-child:\n%s\nwant\n%s", got, want)
		}
		if got, want := string(deleteEntries(lock, "@zz-scope/pkg")), string(v1Lock(alias, child, childOld, mixed, parent))+"\n"; got != want {
			t.Errorf("delete @zz-scope/pkg:\n%q\nwant\n%q", got, want)
		}
		if _, err := yarnlock.Read(deleteEntries(lock, "zz-child")); err != nil {
			t.Error(err)
		}
	})
}
