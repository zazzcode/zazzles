package digest

import (
	"bytes"
	"encoding/json"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/run"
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
	// `overrides[<name>@<from>]=<to>`. npm and pnpm match the key against the range a dependent
	// asks for, so it also forces a copy at another version whose dependent's range admits
	// <from>; it is confirmed nowhere (the table below).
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
//   - remove, run on 2026-12-08 (npm 12.2.0, pnpm 12.23.0): npm uninstall and pnpm remove each
//     dropped the declaration from the manifest and its copy from the lockfile and left the
//     other dependencies locked, with no request beyond the local stub. pnpm's workspace forms
//     were run on 2026-12-22 (below).
//   - npm 12, rerun on 2026-12-22 (npm 12.2.0, node 24.21.0): the version-scoped override key
//     `npm pkg set 'overrides[<name>@<from>]=<to>'` also moved a copy at another version whose
//     dependent asks for a range that admits <from> (a ^1.0.0 dependent installed at 1.0.1, for
//     the key <name>@1.0.0): npm matches the key against the range a dependent asks for, not the
//     installed version. It passed on 2026-12-08 only because the other copy was pinned exactly.
//     It is no longer confirmed; an npm member gets the flat key under its guards.
//
// The pnpm row follows the runs of 2026-12-22 with pnpm 11.25.0 and pnpm 12.23.0 (node 24.21.0),
// each on a single project and on a workspace whose pnpm-workspace.yaml has comments and an
// override (.zazz/specifications/audit/25-pnpm-commands.md):
//   - install (pnpm add writes the exact target as the declared range) and remove passed on
//     both majors, on the single project and in the workspace: pnpm add -w on the root,
//     pnpm add --filter ./<member> and pnpm remove --filter ./<member> on a member, and
//     pnpm remove with no filter on the root each changed only the manifest the row names.
//   - refresh passed on both majors for names no manifest declares: pnpm update, with -r in the
//     workspace, moved them in pnpm-lock.yaml and changed no manifest. With a declared name
//     among them it rewrote that name's range in package.json, so a declared name gets no
//     command (refreshCommand).
//   - override passed on both majors: `pnpm config set --location=project --json overrides
//     '<map>'` wrote the whole map at the top level of pnpm-workspace.yaml (creating the file in
//     a single project), kept its comments and other keys, changed no package.json, and
//     `pnpm install --lockfile-only` moved the overridden copies and recorded the map in the
//     lock; the tree passes the configuration gate and discovery finds the same project.
//     `pnpm pkg set` of pnpm.overrides fails there, and pnpm 11 reads no pnpm.overrides from
//     package.json.
//   - override-scoped failed on both majors, as on npm: the `<name>@<from>` key also moved the
//     copy at another version whose dependent's range admits <from>.
//
// The yarn row is keyed on the Yarn line, not the tool version, and follows the recorded runs of
// real Yarn 1.22.22 and Yarn 4.19.0 (audit/testdata/yarn-commands/confirmations.json, written by
// TestYarnHarness; TestYarnConfirmations checks this row against the records): every install,
// remove and override case was confirmed on both lines; refresh only on Yarn 4, because yarn
// upgrade of a transitive package changed nothing and of a declared one also moved its
// dependencies. Yarn has no version-scoped resolutions key.
var confirmed = Confirmations{
	"npm":  {TemplateInstall: {12}, TemplateRefresh: {12}, TemplateOverride: {12}, TemplateRemove: {12}},
	"pnpm": {TemplateInstall: {11, 12}, TemplateRemove: {11, 12}, TemplateRefresh: {11, 12}, TemplateOverride: {11, 12}},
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
	// declared holds the package names any manifest of a Yarn or pnpm project declares; nil for
	// a pnpm project whose lockfile graph was not read.
	declared map[string]bool
	// overrides are a pnpm project's overrides as its saved lockfile records them, keys and
	// values; nil when they are not known or pnpm-workspace.yaml's are not the same.
	overrides map[string]string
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
	if cc.tool == "pnpm" {
		if b.graph != nil {
			cc.declared = b.declaredNames()
		}
		if b.index < len(b.in.Projects) {
			cc.overrides = b.in.Projects[b.index].PNPMOverrides
		}
	}
	return cc
}

// declaredNames are the names any manifest of the project declares: its root edges, and every
// edge of the lockfile graph from a manifest or a workspace member, installed or not. It needs
// the graph: without it a name only a member or an uninstalled declaration holds is missing,
// so a pnpm project without one has no declared names and no refresh command.
func (b *projectBuilder) declaredNames() map[string]bool {
	out := map[string]bool{}
	for _, edges := range b.roots {
		for _, e := range edges {
			out[e.name] = true
		}
	}
	for _, e := range b.graph.Edges {
		if e.Name != "" && (e.From == "" && e.Manifest != "" || e.From != "" && b.graph.Nodes[e.From].Member != "") {
			out[e.Name] = true
		}
	}
	return out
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
	if !cc.confirmations.allows(cc.tool, cc.version, TemplateInstall) || !validName(s.name) || !validVersion(target) {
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
	args := []string{"pnpm", "remove"}
	if member != "" {
		args = append(args, "--filter", "./"+member)
	}
	return []string{strings.Join(append(args, s.name), " ")}, ""
}

// refreshCommand is the refresh-set template: every member name once, sorted. pnpm update
// rewrites the range of a name a manifest declares, so for pnpm a name any manifest of the
// project declares gives no command.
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
	if len(valid) == 0 || cc.tool == "pnpm" && (cc.declared == nil || slices.ContainsFunc(valid, func(name string) bool { return cc.declared[name] })) {
		return nil, commandUnverified
	}
	slices.Sort(valid)
	valid = slices.Compact(valid)
	args := []string{cc.tool, "update"}
	if cc.tool == "pnpm" && cc.workspace {
		args = append(args, "-r")
	}
	return []string{strings.Join(append(args, valid...), " ")}, ""
}

// overrideCommands are the override-set template: for npm one pkg set per member in the
// bracket form, then one lockfile-only install; for pnpm the pnpm override template.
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
	if cc.tool == "pnpm" {
		keys := map[string]string{}
		for _, m := range members {
			if validName(m[0]) && validVersion(m[1]) {
				keys[m[0]] = m[1]
			}
		}
		return cc.pnpmOverride(keys)
	}
	key, finish := "overrides", "npm install --package-lock-only"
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
	if cc.tool == "pnpm" {
		keys := map[string]string{}
		for _, m := range moves {
			if validName(m.Name) && validVersion(m.From) && validVersion(m.To) {
				keys[m.Name+"@"+m.From] = m.To
			}
		}
		return cc.pnpmOverride(keys)
	}
	key, finish := "overrides", "npm install --package-lock-only"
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

// pnpmOverridePrefix starts the pnpm override template. pnpm config set writes the whole
// overrides map at the top level of the project's pnpm-workspace.yaml, creating the file when
// there is none, and keeps the file's comments and other keys.
const pnpmOverridePrefix = "pnpm config set --location=project --json overrides "

// pnpmOverride is the pnpm override template for new keys: one config set of the project's
// existing overrides, from its saved lockfile, with the new keys added, then one lockfile-only
// install. The set replaces the whole map, so the existing overrides must be known and each
// one a plain selector and value the configuration gate accepts; an existing key that names
// the package of a new key gives no command unless it is the same key with the same value.
func (cc commandContext) pnpmOverride(keys map[string]string) ([]string, string) {
	if len(keys) == 0 || cc.overrides == nil {
		return nil, commandUnverified
	}
	merged := map[string]string{}
	for selector, value := range cc.overrides {
		if !run.SafeOverride(selector, value) || !quotable(selector) || !quotable(value) {
			return nil, commandUnverified
		}
		merged[selector] = value
	}
	for key, value := range keys {
		for selector, existing := range cc.overrides {
			if overriddenName(selector) == overriddenName(key) && (selector != key || existing != value) {
				return nil, commandUnverified
			}
		}
		merged[key] = value
	}
	line, ok := pnpmOverrideLine(merged)
	if !ok {
		return nil, commandUnverified
	}
	return []string{line, "pnpm install --lockfile-only"}, ""
}

// pnpmOverrideLine is the config set line for a whole map: JSON with sorted keys, single-quoted.
func pnpmOverrideLine(overrides map[string]string) (string, bool) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if enc.Encode(overrides) != nil {
		return "", false
	}
	text := strings.TrimSuffix(buf.String(), "\n")
	return pnpmOverridePrefix + "'" + text + "'", quotable(text)
}

// mergePnpmOverrides joins the config set lines of several override members into one line of
// the union of their maps; false when a line is not the template's or two lines give one key
// different values.
func mergePnpmOverrides(lines []string) (string, bool) {
	merged := map[string]string{}
	for _, line := range lines {
		quoted, ok := strings.CutPrefix(line, pnpmOverridePrefix)
		var overrides map[string]string
		if !ok || len(quoted) < 2 || quoted[0] != '\'' || quoted[len(quoted)-1] != '\'' ||
			json.Unmarshal([]byte(quoted[1:len(quoted)-1]), &overrides) != nil {
			return "", false
		}
		for key, value := range overrides {
			if seen, again := merged[key]; again && seen != value {
				return "", false
			}
			merged[key] = value
		}
	}
	return pnpmOverrideLine(merged)
}

// overriddenName is the package an override selector forces: the last name of a parent>name
// chain, without a @range.
func overriddenName(selector string) string {
	if i := strings.LastIndexByte(selector, '>'); i >= 0 {
		selector = selector[i+1:]
	}
	if at := strings.LastIndexByte(selector, '@'); at > 0 {
		return selector[:at]
	}
	return selector
}

// quotable reports whether a text can stand inside a single-quoted shell word on one line.
func quotable(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return r == '\'' || r < ' ' || r == 0x7f })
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
