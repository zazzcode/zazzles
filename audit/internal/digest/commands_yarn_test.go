package digest

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
)

// yarnContext is the command context of a Yarn project on a line (0 when not known).
func yarnContext(line int, workspace bool, declared ...string) commandContext {
	cc := commandContext{tool: "yarn", workspace: workspace, confirmations: confirmed, declared: map[string]bool{}}
	if line > 0 {
		cc.version = strconv.Itoa(line)
	}
	for _, name := range declared {
		cc.declared[name] = true
	}
	return cc
}

func readYarnRecords(t *testing.T) []yarnRecord {
	t.Helper()
	var c yarnConfirmations
	if err := json.Unmarshal(read(t, filepath.Join(yarnCommandsDir, "confirmations.json")), &c); err != nil {
		t.Fatal(err)
	}
	return c.Records
}

// yarnCaseCommands runs the digest's template for a recorded case on a line, with the subject,
// target and member the case names and the declarations of its fixture's manifests.
func yarnCaseCommands(t *testing.T, c yarnCase, line int) ([]string, string) {
	t.Helper()
	decls, err := readDecls(readFixtureManifests(t, yarnCommandsDir, c.fixture))
	if err != nil {
		t.Fatal(err)
	}
	var declared []string
	for _, m := range decls {
		for _, section := range edgeSections {
			declared = append(declared, slices.Collect(maps.Keys(m.sections[section]))...)
		}
	}
	cc := yarnContext(line, c.fixture == "workspaces", declared...)
	s := subject{name: c.named[0], section: c.section, manifest: c.subjectFile(),
		declared: decls[c.subjectFile()].sections[c.section][c.named[0]]}
	switch c.template {
	case TemplateInstall:
		return cc.installCommand(&s, c.target, ".")
	case TemplateRemove:
		return cc.removeCommand(&s, ".")
	case TemplateRefresh:
		return cc.refreshCommand(c.named)
	case TemplateOverride:
		var members [][2]string
		for _, name := range c.named {
			members = append(members, [2]string{name, c.target})
		}
		return cc.overrideCommands(members)
	}
	t.Fatalf("%s: template %s", c.name, c.template)
	return nil, ""
}

// AC7: every confirmed template case's command is printed byte for byte; a template with a
// failed case on a line has no command there, and a guard case gets the guard's reason.
func TestYarnCommandsMatchConfirmations(t *testing.T) {
	records := readYarnRecords(t)
	checked := map[string]int{}
	for _, r := range records {
		c, ok := yarnCaseNamed(r.Case)
		if !ok {
			t.Fatalf("%s: not in the case table", r.Case)
		}
		id := fmt.Sprintf("Yarn %d %s", r.Line, r.Case)
		switch r.Kind {
		case kindProcedure, kindWrongLine:
			continue
		case kindGuard:
			if got, reason := yarnCaseCommands(t, c, r.Line); got != nil || reason != commandUnverified {
				t.Errorf("%s: guard gives %q %q, want template_unverified", id, got, reason)
			}
		case kindTemplate:
			got, reason := yarnCaseCommands(t, c, r.Line)
			if !yarnTemplateConfirmed(records, r.Line, c.template) {
				if got != nil || reason != commandNotImpl {
					t.Errorf("%s: the %s template has a failed case on Yarn %d and gives %q %q", id, c.template, r.Line, got, reason)
				}
				break
			}
			if !slices.Equal(got, r.Commands) || reason != "" {
				t.Errorf("%s: %q %q, the record ran %q", id, got, reason, r.Commands)
			}
		}
		checked[r.Kind]++
	}
	if checked[kindTemplate] == 0 || checked[kindGuard] == 0 {
		t.Fatalf("checked %v", checked)
	}
}

// yarnBuilderInput is a one-project Yarn input from a fixture: the project's tool is the scanner
// that read it, and the saved lockfile gives the line.
func yarnBuilderInput(f *fixture, lock bool, line int) Input {
	f.project.Ecosystem, f.project.Tool = model.EcosystemYarn, model.Tool{Name: "osv-scanner", Version: "2.7.1"}
	f.project.Lockfile = &model.File{Path: "yarn.lock", SHA256: strings.Repeat("cd", 32)}
	f.copies.Ecosystem, f.cand.Ecosystem = model.EcosystemYarn, model.EcosystemYarn
	in := f.input()
	in.Findings.Ecosystems = []string{model.EcosystemYarn}
	in.Findings.Remediation.Projects[0].Ecosystem = model.EcosystemYarn
	in.Projects[0].YarnLock, in.Projects[0].YarnLine = lock, line
	return in
}

// overrideYarnFixture is an override of the transitive zz-c to 1.0.4 under the declared zz-d.
func overrideYarnFixture(t *testing.T) *fixture {
	f, child := subjectFixture(t, false)
	f.rec("rec-d", "zz-d", "unknown")
	f.remain(child, "range_excludes", step("override", "zz-c", child, "1.0.0", "1.0.4", "patch"))
	return f
}

// AC8 and AC9: the reasons of D-7 in its order, then the members, flags and quoting of D-8 and
// D-9.
func TestYarnCommandReasons(t *testing.T) {
	plain := subject{name: "zz-a", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}
	with := func(edit func(*subject)) *subject {
		s := plain
		edit(&s)
		return &s
	}
	install := func(cc commandContext, s *subject) func() ([]string, string) {
		return func() ([]string, string) { return cc.installCommand(s, "1.2.0", ".") }
	}
	remove := func(cc commandContext, s *subject) func() ([]string, string) {
		return func() ([]string, string) { return cc.removeCommand(s, ".") }
	}
	overrideSet := func(table *Confirmations, line int) func() ([]string, string) {
		return func() ([]string, string) {
			f := overrideYarnFixture(t)
			f.confirm = table
			set := byID(built(t, yarnBuilderInput(f, true, line)).Records)["set:.:override"]
			return set.Action.Commands, set.Action.CommandReason
		}
	}
	noLockfile := func() ([]string, string) {
		f := overrideYarnFixture(t)
		in := yarnBuilderInput(f, false, 4)
		res := built(t, in)
		md, _ := Render(res.Header, res.Records)
		if res.Header.Projects[0].Commands != "" || strings.Contains(string(md), "Commands:") {
			t.Errorf("a Yarn project without its lockfile has a Commands line")
		}
		b := newProjectBuilder(in, 0, in.Findings.Projects[0], nil, nil, false)
		return b.commandContext().installCommand(&plain, "1.2.0", ".")
	}
	failedInstall := Confirmations{"yarn": {TemplateRemove: {1, 4}}}
	scoped := Confirmations{"yarn": {TemplateOverride: {1, 4}, TemplateOverrideScoped: {1, 4}}}
	yarn1, yarn4 := yarnContext(1, false), yarnContext(4, false)
	for _, tc := range []struct {
		name   string
		run    func() ([]string, string)
		want   []string
		reason string
	}{
		{"no lockfile in the input", noLockfile, nil, commandNotImpl},
		{"patch: declaration", install(yarn4, with(func(s *subject) {
			s.declared = pnpm.CopySelector("patch:zz-a@npm%3A1.0.0#./zz-a.patch")
			s.opaque = &Opaque{Source: "path"}
		})), nil, commandOpaque},
		{"patch: declaration, remove", remove(yarn1, with(func(s *subject) { s.declared, s.opaque = "", &Opaque{Source: "path"} })), nil, commandOpaque},
		{"npm: alias declaration", install(yarn4, with(func(s *subject) { s.declared = pnpm.CopySelector("npm:zz-child@^1.0.0") })), nil, commandUnverified},
		{"npm: alias declaration, remove", remove(yarn1, with(func(s *subject) { s.declared = "npm:zz-child@^1.0.0" })), nil, commandUnverified},
		{"workspace: declaration", install(yarn1, with(func(s *subject) { s.declared = pnpm.CopySelector("workspace:^") })), nil, commandUnverified},
		{"peer subject", install(yarn4, with(func(s *subject) { s.section = "peerDependencies" })), nil, commandUnverified},
		{"line not known", install(yarnContext(0, false), &plain), nil, commandUnverified},
		{"Yarn 3", install(yarnContext(3, false), &plain), nil, commandUnverified},
		{"Yarn 5", remove(yarnContext(5, false), &plain), nil, commandUnverified},
		{"Yarn 3 refresh", func() ([]string, string) { return yarnContext(3, false).refreshCommand([]string{"zz-a"}) }, nil, commandUnverified},
		{"Yarn 1 refresh", func() ([]string, string) { return yarn1.refreshCommand([]string{"zz-a"}) }, nil, commandNotImpl},
		{"a template with a failed case", install(commandContext{tool: "yarn", version: "4", confirmations: failedInstall}, &plain), nil, commandNotImpl},
		{"Yarn 1 override of a group with a declared package", func() ([]string, string) {
			return yarnContext(1, false, "zz-b").overrideCommands([][2]string{{"zz-a", "1.0.1"}, {"zz-b", "1.0.1"}})
		}, nil, commandUnverified},
		{"Yarn 4 override of a group with a declared package", func() ([]string, string) {
			return yarnContext(4, false, "zz-b").overrideCommands([][2]string{{"zz-b", "1.0.1"}})
		}, []string{"npm pkg set 'resolutions[zz-b]=1.0.1'", "yarn install --mode=update-lockfile --no-immutable"}, ""},
		{"Yarn 1 override member, flat key", overrideSet(nil, 1), []string{"npm pkg set 'resolutions[zz-c]=1.0.4'", "yarn install --ignore-scripts"}, ""},
		{"Yarn 4 override member, flat key", overrideSet(nil, 4), []string{"npm pkg set 'resolutions[zz-c]=1.0.4'", "yarn install --mode=update-lockfile --no-immutable"}, ""},
		{"never the version-scoped key", overrideSet(&scoped, 4), []string{"npm pkg set 'resolutions[zz-c]=1.0.4'", "yarn install --mode=update-lockfile --no-immutable"}, ""},
		{"Yarn 3 override member", overrideSet(nil, 3), nil, commandUnverified},
		// AC9: members, flags and quoting.
		{"Yarn 1 member", install(yarn1, with(func(s *subject) { s.manifest = "packages/web/package.json" })), []string{"yarn --cwd packages/web add --ignore-scripts 'zz-a@^1.2.0'"}, ""},
		{"Yarn 4 member remove", remove(yarn4, with(func(s *subject) { s.manifest = "packages/web/package.json" })), []string{"yarn --cwd packages/web remove --mode=update-lockfile 'zz-a'"}, ""},
		{"Yarn 1 workspace root", install(yarnContext(1, true), &plain), []string{"yarn add --ignore-scripts -W 'zz-a@^1.2.0'"}, ""},
		{"Yarn 1 workspace root remove", remove(yarnContext(1, true), &plain), []string{"yarn remove --ignore-scripts -W 'zz-a'"}, ""},
		{"Yarn 4 workspace root", install(yarnContext(4, true), &plain), []string{"yarn add --mode=update-lockfile 'zz-a@^1.2.0'"}, ""},
		{"Yarn 1 development, exact", install(yarn1, with(func(s *subject) { s.section, s.declared = "devDependencies", "1.0.0" })), []string{"yarn add --ignore-scripts --dev --exact 'zz-a@1.2.0'"}, ""},
		{"Yarn 4 optional, scoped", install(yarn4, with(func(s *subject) { s.name, s.section = "@zz-scope/a", "optionalDependencies" })), []string{"yarn add --mode=update-lockfile -O '@zz-scope/a@^1.2.0'"}, ""},
		{"Yarn 4 development, exact", install(yarn4, with(func(s *subject) { s.section, s.declared = "devDependencies", "=1.0.0" })), []string{"yarn add --mode=update-lockfile -D -E 'zz-a@1.2.0'"}, ""},
		{"Yarn 4 refresh, each name once, sorted", func() ([]string, string) {
			return yarn4.refreshCommand([]string{"zz-b", "zz-a.js", "zz-b", "@zz-scope/c"})
		}, []string{"yarn up -R --mode=update-lockfile '@zz-scope/c' 'zz-a.js' 'zz-b'"}, ""},
		{"a member directory a shell would split", install(yarn4, with(func(s *subject) { s.manifest = "packages/a b/package.json" })), nil, commandUnverified},
		{"a member directory that reads as a flag", remove(yarn1, with(func(s *subject) { s.manifest = "-x/package.json" })), nil, commandUnverified},
		{"a name outside the grammar", install(yarn4, with(func(s *subject) { s.name = "zz-a';rm" })), nil, commandUnverified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, reason := tc.run()
			if !slices.Equal(got, tc.want) || reason != tc.reason {
				t.Errorf("%q %q, want %q %q", got, reason, tc.want, tc.reason)
			}
		})
	}
}

// The Yarn project's line reaches the templates and the run conditions; a Yarn project's
// declarations feed the override group guard.
func TestYarnCommandContext(t *testing.T) {
	for _, tc := range []struct {
		lock          bool
		line          int
		tool, version string
		condition     string
	}{
		{true, 1, "yarn", "1", "Commands: Yarn 1."},
		{true, 4, "yarn", "4", "Commands: Yarn 4."},
		{true, 0, "yarn", "", "Commands: none; the Yarn version is not known."},
		{true, 3, "yarn", "3", "Commands: none; Yarn 3 is not confirmed."},
		{false, 4, "osv-scanner", "2.7.1", ""},
	} {
		t.Run(fmt.Sprint(tc.lock, tc.line), func(t *testing.T) {
			f := overrideYarnFixture(t)
			in := yarnBuilderInput(f, tc.lock, tc.line)
			b := newProjectBuilder(in, 0, in.Findings.Projects[0], nil, nil, false)
			b.indexRoots()
			cc := b.commandContext()
			if cc.tool != tc.tool || cc.version != tc.version || tc.lock && !cc.declared["zz-d"] {
				t.Errorf("context %+v", cc)
			}
			res := built(t, in)
			md, _ := Render(res.Header, res.Records)
			line := ""
			for l := range strings.SplitSeq(string(md), "\n") {
				if strings.HasPrefix(l, "- Project `.` (yarn)") {
					line = l
				}
			}
			if line == "" || tc.condition != "" && !strings.Contains(line, " Candidate evaluation: on. "+tc.condition) ||
				tc.condition == "" && strings.Contains(line, "Commands:") {
				t.Errorf("project condition %q", line)
			}
		})
	}
	// A Yarn project whose copies were not computed has no rows, so it states no Commands.
	f := overrideYarnFixture(t)
	f.copies.Status, f.copies.Reasons = "partial", []string{"lockfile_graph_unavailable"}
	in := yarnBuilderInput(f, true, 4)
	in.Findings.Remediation.Projects[0].Copies, in.Findings.Remediation.Projects[0].Reasons = "partial", []string{"lockfile_graph_unavailable"}
	res := Build(in)
	md, _ := Render(res.Header, res.Records)
	if res.Header.Projects[0].State != stateNoCopies || res.Header.Projects[0].Commands != "Yarn 4" ||
		!strings.Contains(string(md), "copies not computed (lockfile_graph_unavailable).") || strings.Contains(string(md), "Commands:") {
		t.Errorf("a project without copies: state %d, commands %q\n%s", res.Header.Projects[0].State, res.Header.Projects[0].Commands, md)
	}
	npm := newFixture(t).input()
	b := newProjectBuilder(npm, 0, npm.Findings.Projects[0], nil, nil, false)
	if cc := b.commandContext(); cc.tool != "npm" || cc.declared != nil {
		t.Errorf("npm context %+v", cc)
	}
}
