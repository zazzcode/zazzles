package digest

import (
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Template names one row of the command template table.
type Template string

// The command templates per tool.
const (
	TemplateRemove   Template = "remove"
	TemplateInstall  Template = "install"
	TemplateRefresh  Template = "refresh"
	TemplateOverride Template = "override"
	// TemplateOverrideScoped writes one override key per name and installed version,
	// `overrides[<name>@<from>]=<to>`, so it forces only the copies at that version.
	TemplateOverrideScoped Template = "override-scoped"
)

// Confirmations records, per tool and template, the tool major versions the hand-run
// integration check (commands_integration_test.go, build tag pmintegration) passed on, and for
// Yarn the lines the Yarn harness confirmed. A template is emitted only for a confirmed major;
// an npm row on another major, and every pnpm row, has no command and command_reason
// template_unverified.
type Confirmations map[string]map[Template][]int

// confirmed is the table the integration check settled, run on 2026-12-08 with npm 12.2.0 and
// pnpm 12.23.0 (node 24.21.0):
//   - npm 12: install (bump, parent-led, major; --save-dev, --save-exact and a scoped name),
//     refresh (npm update rewrote no declared range, a declared dependency among the names
//     included) and override (the bracket form wrote flat keys for a dotted and a scoped name,
//     and the tree passes the configuration gate) all passed.
//   - npm 12, rerun on 2026-12-08: the version-scoped override key
//     `npm pkg set 'overrides[<name>@<from>]=<to>'` forced only the copies at that version and
//     left another installed version of the same name alone; the tree passes the gate.
//   - remove, run on 2026-12-08 (npm 12.2.0): npm uninstall dropped the declaration from the
//     manifest and its copy from the lockfile and left the other dependencies locked, with no
//     request beyond the local stub.
//   - npm 12, rerun on 2026-12-23 (npm 12.2.0) with --before: install, refresh and both override
//     templates brought in no release younger than the limit, also not for a package the target
//     newly needs, and kept a locked package that is younger.
//   - pnpm has no confirmed template on any version. TestPNPMCommandsIntegration in audit/cli
//     (build tag pmintegration) ran pnpm add and pnpm remove with the real pnpm 11.25.0 and
//     12.23.0 on 2026-12-22 and 23, on plans the real audit ingest and audit run made, over
//     some hundred fixed and several thousand random project shapes. Each command also brings
//     the whole project in line with its files and resolves peers again, so in many shapes it
//     moved a package the row does not name or left a copy the row counts as cleared, and the
//     two versions differ in where. Three reviews of a rule that printed a command only for
//     shapes it could prove each found further forms, the last ones in peers that only the
//     metadata of a release shows (planning.md, "pnpm commands"). The templates stay here, with
//     scripts off, for a rule that can prove them. refresh and override were never confirmed:
//     pnpm update moves every locked copy of the name, pnpm pkg set rejects the bracket form,
//     and pnpm 11 ignores overrides in package.json.
//
// The yarn row is keyed on the Yarn line, not the tool version, and follows the recorded runs of
// real Yarn 1.22.22 and Yarn 4.19.0 (audit/testdata/yarn-commands/confirmations.json, written by
// TestYarnHarness; TestYarnConfirmations checks this row against the records): every install,
// remove and override case was confirmed on both lines; refresh only on Yarn 4, because yarn
// upgrade of a transitive package changed nothing and of a declared one also moved its
// dependencies. Yarn has no version-scoped resolutions key.
var confirmed = Confirmations{
	"npm":  {TemplateInstall: {12}, TemplateRefresh: {12}, TemplateOverride: {12}, TemplateOverrideScoped: {12}, TemplateRemove: {12}},
	"yarn": {TemplateInstall: {1, 4}, TemplateRemove: {1, 4}, TemplateOverride: {1, 4}, TemplateRefresh: {4}},
}

func (c Confirmations) allows(tool, version string, t Template) bool {
	major, ok := toolMajor(version)
	return ok && slices.Contains(c[tool][t], major)
}

func toolMajor(version string) (int, bool) {
	head, _, _ := strings.Cut(strings.TrimPrefix(version, "v"), ".")
	n, err := strconv.Atoi(head)
	return n, err == nil && n > 0
}

// commandContext is what a template needs about the project.
type commandContext struct {
	tool, version string
	workspace     bool
	confirmations Confirmations
	// before is the publish time limit of an npm project's commands, "" without one.
	before string
	// declared holds the package names any manifest of a Yarn project declares.
	declared map[string]bool
}

// commandContext is the project's tool and version. A Yarn project's tool is the scanner that
// read it, so with its saved lockfile it gets the tool yarn and its Yarn line as the version
// ("" when the line is not known); without the lockfile it keeps the scanner, which has no
// template.
func (b *projectBuilder) commandContext() commandContext {
	table := confirmed
	if b.in.Commands != nil {
		table = *b.in.Commands
	}
	cc := commandContext{tool: b.project.Tool.Name, version: b.project.Tool.Version,
		workspace: len(b.project.Workspaces) > 1, confirmations: table}
	if cc.tool == "npm" && b.cand != nil && b.cand.ReleaseAge != nil {
		cc.before = publishLimit(b.in.AssessedAt, b.cand.ReleaseAge.Minutes)
	}
	if b.project.Ecosystem == model.EcosystemYarn && b.index < len(b.in.Projects) && b.in.Projects[b.index].YarnLock {
		cc.tool, cc.version, cc.declared = "yarn", "", map[string]bool{}
		if line := b.in.Projects[b.index].YarnLine; line > 0 {
			cc.version = strconv.Itoa(line)
		}
		for _, edges := range b.roots {
			for _, e := range edges {
				cc.declared[e.name] = true
			}
		}
	}
	return cc
}

// publishLimit is the time after which a release was too young at the assessment: npm takes it as
// --before. It is a fixed time of the saved run, so a replay writes the same command, and in
// milliseconds, as the registry's publish times are.
func publishLimit(assessed time.Time, minutes int) string {
	if assessed.IsZero() || minutes <= 0 {
		return ""
	}
	return assessed.Add(-time.Duration(minutes) * time.Minute).UTC().Format("2006-01-02T15:04:05.999Z07:00")
}

// npm is an npm command that chooses versions. It carries the release-age limit Audit applied, so
// that npm brings in no younger release, also for a package the target newly needs. npm lets it
// replace min-release-age of .npmrc, which is never longer.
func (cc commandContext) npm(args ...string) []string {
	args = append([]string{"npm"}, args...)
	if cc.before != "" {
		args = append(args, "--before="+cc.before)
	}
	return args
}

// implemented reports whether Audit has command templates for the project's tool.
func (cc commandContext) implemented() bool {
	return cc.tool == "npm" || cc.tool == "pnpm" || cc.tool == "yarn"
}

func validName(name string) bool { return model.IsNPMPackageName(name) }

func validVersion(version string) bool {
	return model.IsVersion(version) && !strings.ContainsAny(version, " '\"`")
}

// installCommand is the template for bump, parent-led and major on a declared dependency.
func (cc commandContext) installCommand(s *subject, target, projectDir string) ([]string, string) {
	if !cc.implemented() {
		return nil, commandNotImpl
	}
	if s.opaque != nil {
		return nil, commandOpaque
	}
	if cc.tool == "yarn" {
		return cc.yarnInstall(s, target, projectDir)
	}
	// A range with a protocol (an npm: alias, workspace:) is not one a template rewrites: an install
	// of the declared name would replace an alias by the unrelated package of that name.
	if !cc.confirmations.allows(cc.tool, cc.version, TemplateInstall) || !validName(s.name) || !validVersion(target) || declaredProtocol(s.declared) {
		return nil, commandUnverified
	}
	member := memberDir(projectDir, s.manifest)
	spec := s.name + "@" + target
	if cc.tool == "npm" {
		if member != "" {
			return nil, commandUnverified
		}
		args := cc.npm("install")
		switch s.section {
		case "devDependencies":
			args = append(args, "--save-dev")
		case "optionalDependencies":
			args = append(args, "--save-optional")
		}
		if exactPin(s.declared) {
			args = append(args, "--save-exact")
		}
		return []string{strings.Join(append(args, spec), " ")}, ""
	}
	// Scripts stay off: pnpm add runs the build script of a newly installed release that the
	// project allows to build.
	args := []string{"pnpm", "add", "--ignore-scripts"}
	if s.section == "devDependencies" {
		args = append(args, "-D")
	}
	switch {
	case member != "":
		args = append(args, "--filter", "./"+member)
	case cc.workspace:
		args = append(args, "-w")
	}
	return []string{strings.Join(append(args, spec), " ")}, ""
}

// removeCommand is the remove-unused template: npm uninstall <name>, or pnpm remove <name>
// with --filter for a workspace member. An npm workspace member gets no command, as for
// install.
func (cc commandContext) removeCommand(s *subject, projectDir string) ([]string, string) {
	if !cc.implemented() {
		return nil, commandNotImpl
	}
	if cc.tool == "yarn" {
		return cc.yarnRemove(s, projectDir)
	}
	if !cc.confirmations.allows(cc.tool, cc.version, TemplateRemove) || !validName(s.name) {
		return nil, commandUnverified
	}
	member := memberDir(projectDir, s.manifest)
	if cc.tool == "npm" {
		if member != "" {
			return nil, commandUnverified
		}
		return []string{"npm uninstall " + s.name}, ""
	}
	// pnpm 11 rejects --ignore-scripts on remove; both majors accept the --config form. Without
	// it pnpm builds what is not built yet.
	args := []string{"pnpm", "remove", "--config.ignore-scripts=true"}
	if member != "" {
		args = append(args, "--filter", "./"+member)
	}
	return []string{strings.Join(append(args, s.name), " ")}, ""
}

// refreshCommand is the refresh-set template: every member name once, sorted.
func (cc commandContext) refreshCommand(names []string) ([]string, string) {
	if !cc.implemented() {
		return nil, commandNotImpl
	}
	if cc.tool == "yarn" {
		return cc.yarnRefresh(names)
	}
	if !cc.confirmations.allows(cc.tool, cc.version, TemplateRefresh) {
		return nil, commandUnverified
	}
	var valid []string
	for _, name := range names {
		if validName(name) {
			valid = append(valid, name)
		}
	}
	if len(valid) == 0 {
		return nil, commandUnverified
	}
	slices.Sort(valid)
	valid = slices.Compact(valid)
	args := cc.npm("update")
	if cc.tool == "pnpm" {
		args = []string{"pnpm", "update"}
		if cc.workspace {
			args = append(args, "-r")
		}
	}
	return []string{strings.Join(append(args, valid...), " ")}, ""
}

// overrideCommands are the override-set template: one pkg set per member in the bracket form,
// then one lockfile-only install.
func (cc commandContext) overrideCommands(members [][2]string) ([]string, string) {
	if !cc.implemented() {
		return nil, commandNotImpl
	}
	if cc.tool == "yarn" {
		return cc.yarnOverride(members)
	}
	if !cc.confirmations.allows(cc.tool, cc.version, TemplateOverride) {
		return nil, commandUnverified
	}
	key, finish := "overrides", strings.Join(cc.npm("install", "--package-lock-only"), " ")
	if cc.tool == "pnpm" {
		key, finish = "pnpm.overrides", "pnpm install --lockfile-only"
	}
	var out []string
	for _, m := range members {
		if !validName(m[0]) || !validVersion(m[1]) {
			continue
		}
		out = append(out, cc.tool+" pkg set '"+key+"["+m[0]+"]="+m[1]+"'")
	}
	if len(out) == 0 {
		return nil, commandUnverified
	}
	return append(out, finish), ""
}

// OverrideMove is one override of a set member: the package, the installed version it
// replaces, or several with " || " between them, and the forced target.
type OverrideMove struct{ Name, From, To string }

// scopedOverrideCommands are the version-scoped override template: one pkg set per move with
// the exact versions in the key, then one lockfile-only install.
func (cc commandContext) scopedOverrideCommands(moves []OverrideMove) ([]string, string) {
	if !cc.implemented() {
		return nil, commandNotImpl
	}
	if !cc.confirmations.allows(cc.tool, cc.version, TemplateOverrideScoped) {
		return nil, commandUnverified
	}
	key, finish := "overrides", strings.Join(cc.npm("install", "--package-lock-only"), " ")
	if cc.tool == "pnpm" {
		key, finish = "pnpm.overrides", "pnpm install --lockfile-only"
	}
	var out []string
	for _, m := range moves {
		if !validName(m.Name) || !validVersion(m.To) || slices.ContainsFunc(strings.Split(m.From, " || "), func(from string) bool { return !validVersion(from) }) {
			continue
		}
		out = append(out, cc.tool+" pkg set '"+key+"["+m.Name+"@"+m.From+"]="+m.To+"'")
	}
	if len(out) == 0 {
		return nil, commandUnverified
	}
	return append(out, finish), ""
}

// memberDir is the workspace member directory of a manifest relative to the project, or ""
// for the project's own manifest.
func memberDir(projectDir, manifest string) string {
	dir := path.Dir(manifest)
	rel := strings.TrimPrefix(dir, strings.TrimSuffix(projectDir, "/")+"/")
	if dir == projectDir || projectDir == "." && dir == "." {
		return ""
	}
	if projectDir == "." {
		return dir
	}
	return rel
}

// exactPin reports whether a declared range is one exact version.
func exactPin(declared string) bool {
	return model.IsVersion(strings.TrimPrefix(strings.TrimSpace(declared), "="))
}
