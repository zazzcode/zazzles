package digest

import (
	"path"
	"slices"
	"strconv"
	"strings"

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
// an npm or pnpm row on another major has no command and command_reason template_unverified.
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
//   - remove, run on 2026-12-08 (npm 12.2.0, pnpm 12.23.0): npm uninstall and pnpm remove each
//     dropped the declaration from the manifest and its copy from the lockfile and left the
//     other dependencies locked, with no request beyond the local stub.
//   - pnpm 11 and 12, run on 2026-12-22 (pnpm 11.25.0 and 12.23.0): install, remove and
//     refresh passed, in a single project and in a workspace: the root (-w), one member
//     (--filter) and a refresh of every member (-r). Refresh needs --no-save: without it pnpm
//     update rewrote a declared dependency's range in package.json. pnpm add writes the exact
//     target as the declared range on pnpm 12 and keeps a declared caret on pnpm 11. An add in
//     one manifest leaves the copy another manifest declares, so a row edits each of them.
//     override is unverified on both: pnpm pkg set rejected the bracket form
//     (ERR_PNPM_PKG_INVALID_PROPERTY_PATH), and pnpm 11 ignores overrides in package.json.
//
// The yarn row is keyed on the Yarn line, not the tool version, and follows the recorded runs of
// real Yarn 1.22.22 and Yarn 4.19.0 (audit/testdata/yarn-commands/confirmations.json, written by
// TestYarnHarness; TestYarnConfirmations checks this row against the records): every install,
// remove and override case was confirmed on both lines; refresh only on Yarn 4, because yarn
// upgrade of a transitive package changed nothing and of a declared one also moved its
// dependencies. Yarn has no version-scoped resolutions key.
var confirmed = Confirmations{
	"npm":  {TemplateInstall: {12}, TemplateRefresh: {12}, TemplateOverride: {12}, TemplateOverrideScoped: {12}, TemplateRemove: {12}},
	"pnpm": {TemplateInstall: {11, 12}, TemplateRefresh: {11, 12}, TemplateRemove: {11, 12}},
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
	// declared holds the package names any manifest of a Yarn project declares.
	declared map[string]bool
	// peers holds a pnpm project's declared peers by member directory ("" is the root).
	peers *PeerDeclarations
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
	if b.project.Ecosystem == model.EcosystemPNPM && b.index < len(b.in.Projects) {
		cc.peers = b.in.Projects[b.index].Peers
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
	if !cc.confirmations.allows(cc.tool, cc.version, TemplateInstall) || !validName(s.name) || !validVersion(target) || declaredProtocol(s.declared) {
		return nil, commandUnverified
	}
	member := memberDir(projectDir, s.manifest)
	spec := s.name + "@" + target
	if cc.tool == "npm" {
		if member != "" {
			return nil, commandUnverified
		}
		args := []string{"npm", "install"}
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
	if member != "" && !commandDir.MatchString(member) || cc.peers.only(member, s.name) {
		return nil, commandUnverified
	}
	args := []string{"pnpm", "add"}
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
	// pnpm remove drops the name from every section, a published peer declaration too.
	if member != "" && !commandDir.MatchString(member) || cc.peers.declares(member, s.name) {
		return nil, commandUnverified
	}
	args := []string{"pnpm", "remove"}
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
	args := []string{cc.tool, "update"}
	if cc.tool == "pnpm" {
		if cc.workspace {
			args = append(args, "-r")
		}
		args = append(args, "--no-save")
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
	key, finish := "overrides", "npm install --package-lock-only"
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
// replaces and the forced target.
type OverrideMove struct{ Name, From, To string }

// scopedOverrideCommands are the version-scoped override template: one pkg set per (name,
// installed version) with the exact version in the key, then one lockfile-only install.
func (cc commandContext) scopedOverrideCommands(moves []OverrideMove) ([]string, string) {
	if !cc.implemented() {
		return nil, commandNotImpl
	}
	if !cc.confirmations.allows(cc.tool, cc.version, TemplateOverrideScoped) {
		return nil, commandUnverified
	}
	key, finish := "overrides", "npm install --package-lock-only"
	if cc.tool == "pnpm" {
		key, finish = "pnpm.overrides", "pnpm install --lockfile-only"
	}
	var out []string
	for _, m := range moves {
		if !validName(m.Name) || !validVersion(m.From) || !validVersion(m.To) {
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
