package digest

import (
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// The Yarn templates write only the text the recorded runs of real Yarn confirmed, byte for
// byte: Yarn 1 keeps scripts off with --ignore-scripts and Yarn 4 with --mode=update-lockfile,
// which links nothing; every package spec is single-quoted. A declaration, section or line the
// runs did not cover gets no command.

// yarnGate is why a Yarn template gives no command on the project's line, or "": the line is
// not known or was never run (template_unverified), or a case of the template failed there
// (template_not_implemented).
func (cc commandContext) yarnGate(t Template) string {
	major, ok := toolMajor(cc.version)
	if !ok || !slices.Contains(yarnlock.CommandLines, major) {
		return commandUnverified
	}
	if !cc.confirmations.allows(cc.tool, cc.version, t) {
		return commandNotImpl
	}
	return ""
}

// yarnClassic reports whether the project's line is Yarn 1.
func (cc commandContext) yarnClassic() bool { return cc.version == "1" }

// declaredProtocol reports a declared range with a protocol the copy selectors keep (npm: with
// or without an alias name, workspace:): a template would replace it with a plain range, and for
// an alias would install the unrelated package that has the alias's name.
func declaredProtocol(declared string) bool { return strings.Contains(declared, ":") }

// commandDir is a member directory a command may name unquoted.
var commandDir = regexp.MustCompile(`^[A-Za-z0-9_.@][A-Za-z0-9_.@+/-]*$`)

// yarnVerb starts a Yarn command for a member directory ("" at the project root): the verb and
// the flag that keeps scripts off on the line.
func (cc commandContext) yarnVerb(member, verb string) ([]string, bool) {
	args := []string{"yarn"}
	if member != "" {
		if !commandDir.MatchString(member) {
			return nil, false
		}
		args = append(args, "--cwd", member)
	}
	if cc.yarnClassic() {
		return append(args, verb, "--ignore-scripts"), true
	}
	return append(args, verb, "--mode=update-lockfile"), true
}

// yarnPick is the Yarn 1 or the Yarn 4 spelling of a flag.
func (cc commandContext) yarnPick(classic, berry string) string {
	if cc.yarnClassic() {
		return classic
	}
	return berry
}

// yarnInstall is the install template: yarn add with the section's flag, the exact flag for a
// declared exact pin, a caret range otherwise, and -W at the root of a Yarn 1 workspace project.
func (cc commandContext) yarnInstall(s *subject, target, projectDir string) ([]string, string) {
	if declaredProtocol(s.declared) || s.section == "peerDependencies" {
		return nil, commandUnverified
	}
	if reason := cc.yarnGate(TemplateInstall); reason != "" {
		return nil, reason
	}
	member := memberDir(projectDir, s.manifest)
	args, ok := cc.yarnVerb(member, "add")
	if !ok || !validName(s.name) || !validVersion(target) {
		return nil, commandUnverified
	}
	switch s.section {
	case "dependencies":
	case "devDependencies":
		args = append(args, cc.yarnPick("--dev", "-D"))
	case "optionalDependencies":
		args = append(args, cc.yarnPick("--optional", "-O"))
	default:
		return nil, commandUnverified
	}
	spec := s.name + "@^" + target
	if exactPin(s.declared) {
		args = append(args, cc.yarnPick("--exact", "-E"))
		spec = s.name + "@" + target
	}
	if member == "" && cc.workspace && cc.yarnClassic() {
		args = append(args, "-W")
	}
	return []string{strings.Join(append(args, "'"+spec+"'"), " ")}, ""
}

// yarnRemove is the remove template: yarn remove, with -W at the root of a Yarn 1 workspace
// project.
func (cc commandContext) yarnRemove(s *subject, projectDir string) ([]string, string) {
	if s.opaque != nil {
		return nil, commandOpaque
	}
	if declaredProtocol(s.declared) {
		return nil, commandUnverified
	}
	if reason := cc.yarnGate(TemplateRemove); reason != "" {
		return nil, reason
	}
	member := memberDir(projectDir, s.manifest)
	args, ok := cc.yarnVerb(member, "remove")
	if !ok || !validName(s.name) {
		return nil, commandUnverified
	}
	if member == "" && cc.workspace && cc.yarnClassic() {
		args = append(args, "-W")
	}
	return []string{strings.Join(append(args, "'"+s.name+"'"), " ")}, ""
}

// yarnRefresh is the Yarn 4 refresh template, project-wide: yarn up -R with every name once,
// sorted. Yarn 1 has no command that refreshes one package inside its range.
func (cc commandContext) yarnRefresh(names []string) ([]string, string) {
	if reason := cc.yarnGate(TemplateRefresh); reason != "" {
		return nil, reason
	}
	if cc.yarnClassic() {
		return nil, commandNotImpl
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
	args := []string{"yarn", "up", "-R", "--mode=update-lockfile"}
	for _, name := range slices.Compact(valid) {
		args = append(args, "'"+name+"'")
	}
	return []string{strings.Join(args, " ")}, ""
}

// overrideGroupGuard is why an override group gets no command, or "". For Yarn it is the line's
// gate, and on Yarn 1 a group naming a package any manifest declares, whose entry a resolution
// leaves where it was. Other tools have no group guard.
func (cc commandContext) overrideGroupGuard(names []string) string {
	if cc.tool != "yarn" {
		return ""
	}
	if reason := cc.yarnGate(TemplateOverride); reason != "" {
		return reason
	}
	if cc.yarnClassic() && slices.ContainsFunc(names, func(name string) bool { return cc.declared[name] }) {
		return commandUnverified
	}
	return ""
}

// yarnOverride is the override template: one npm pkg set of a root resolutions key per member,
// then Yarn's lockfile install with scripts off.
func (cc commandContext) yarnOverride(members [][2]string) ([]string, string) {
	var names []string
	for _, m := range members {
		names = append(names, m[0])
	}
	if reason := cc.overrideGroupGuard(names); reason != "" {
		return nil, reason
	}
	var out []string
	for _, m := range members {
		if !validName(m[0]) || !validVersion(m[1]) {
			continue
		}
		out = append(out, "npm pkg set 'resolutions["+m[0]+"]="+m[1]+"'")
	}
	if len(out) == 0 {
		return nil, commandUnverified
	}
	return append(out, cc.yarnPick("yarn install --ignore-scripts", "yarn install --mode=update-lockfile --no-immutable")), ""
}
