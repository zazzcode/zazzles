package digest

import (
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

// The Yarn harness's cases (specification audit/22, D-3 and §7): the two registry phases, the
// fixtures and the case table, shared by the harness and the offline checks.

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

// installRange is the range the install template writes for the target: a caret range, or the
// exact version.
func (c yarnCase) installRange() string {
	if c.exact {
		return c.target
	}
	return "^" + c.target
}

// lockLine is the line whose before lockfile the case runs on.
func (c yarnCase) lockLine(line int) int {
	if c.runsOn != 0 {
		return c.runsOn
	}
	return line
}
