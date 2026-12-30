package digest

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

const (
	forceEntry   = "npm pkg set 'overrides[zz-x@1.1.2]=1.5.0'"
	writeLock    = "npm install --package-lock-only"
	raiseMessage = "The project's own declaration is raised too, `zz-x` to `^1.5.0`: the package manager refuses to force a version on copies that the declaration covers."
	leftMessage  = "No command for `zz-x` (`declaration_covers_override`): the package manager refuses to force a version on copies that the project's own declaration covers, and Audit does not write that declaration. Change it by hand, so that it no longer covers the old version."
)

// forcedBeside is a project that declares a package itself. A library asks for an older copy of it, which is forced.
func forcedBeside(t *testing.T, declared, kind, version string, change ...func(*fixture)) (Record, string) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-h", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-x", declared, kind, version)
	inside := loc("zz-h/node_modules/zz-x")
	f.affected(inside, "zz-x", "1.1.2", "prod", "high", "zz-h")
	f.rec("rec-h", "zz-h", "unknown")
	f.remain(inside, "range_excludes", step("override", "zz-x", inside, "1.1.2", "1.5.0", "minor"))
	for _, c := range change {
		c(f)
	}
	res := built(t, f.input())
	md, _ := Render(res.Header, res.Records)
	return byID(res.Records)["pkg:.:override:zz-x"], string(md)
}

// withoutCheck are the commands of a forced version before the check.
func withoutCheck(p Record) []string {
	work, _ := splitCheck(p.Action.Commands)
	return work
}

// npm refuses to force a version on copies that the project's own declaration covers. The declaration then begins at the
// version that the project has, in its own form, and stands in the commands before the entry.
func TestOverrideRaisesTheDeclaration(t *testing.T) {
	for _, tc := range []struct{ name, declared, kind, version, section, after string }{
		{"a caret", "^1.0.0", "prod", "1.5.0", "dependencies", "^1.5.0"},
		{"a caret of one number", "^1", "prod", "1.5.0", "dependencies", "^1.5.0"},
		{"a tilde", "~1.1.0", "prod", "1.1.9", "dependencies", "~1.1.9"},
		{"one that can be missing", "^1.0.0", "optional", "1.5.0", "optionalDependencies", "^1.5.0"},
		{"for development", "^1.0.0", "dev", "1.5.0", "devDependencies", "^1.5.0"},
	} {
		p, md := forcedBeside(t, tc.declared, tc.kind, tc.version)
		want := []string{"npm pkg set '" + tc.section + "[zz-x]=" + tc.after + "'", forceEntry, writeLock}
		if !slices.Equal(withoutCheck(p), want) || p.Action.Declaration == nil || !reflect.DeepEqual(*p.Action.Declaration, Declaration{tc.section, tc.declared, tc.after, []string{"1.1.2"}}) {
			t.Errorf("%s: %q with %+v", tc.name, p.Action.Commands, p.Action.Declaration)
		}
		if tc.after == "^1.5.0" && !strings.Contains(md, raiseMessage) {
			t.Errorf("%s: the digest does not say why", tc.name)
		}
	}
}

// Where the declaration is not in the way, the commands are those of any override.
func TestOverrideLeavesADeclaration(t *testing.T) {
	own := func(target string) func(*fixture) {
		return func(f *fixture) {
			f.affected(loc("zz-x"), "zz-x", "1.2.0", "prod", "high", "zz-x")
			f.rec("rec-x", "zz-x", "candidate-found", loc("zz-x"))
			f.action("direct-upgrade", "zz-x", loc("zz-x"), "1.2.0", target, "major", "rec-x")
			f.cover(loc("zz-x"))
		}
	}
	for _, tc := range []struct {
		name, declared, version string
		change                  func(*fixture)
	}{
		{"it begins above the copy", "^1.5.0", "1.5.0", nil},
		{"it is one other version", "1.5.0", "1.5.0", nil},
		{"another package under this name, in another range", "npm:zz-other@^3.0.0", "3.0.0", nil},
		{"a step before writes it", "^1.0.0", "1.2.0", own("2.0.0")},
		{"a workspace member declares it", "", "1.5.0", func(f *fixture) {
			f.project.Workspaces = []string{".", "packages/a"}
			f.graph.Edges = slices.Delete(f.graph.Edges, 1, 2)
			f.declareIn("packages/a/package.json", "zz-x", "^1.0.0", "prod", "1.5.0", loc("zz-x"))
		}},
	} {
		var change []func(*fixture)
		if tc.change != nil {
			change = append(change, tc.change)
		}
		p, md := forcedBeside(t, tc.declared, "prod", tc.version, change...)
		if !slices.Equal(withoutCheck(p), []string{forceEntry, writeLock}) || p.Action.Declaration != nil || strings.Contains(md, "own declaration") {
			t.Errorf("%s: %q with %+v", tc.name, p.Action.Commands, p.Action.Declaration)
		}
	}
}

// Where Audit cannot raise a declaration that is in the way, there is no command, and the digest gives the reason.
func TestOverrideWithoutACommand(t *testing.T) {
	for _, tc := range []struct{ name, declared, kind, version string }{
		{"a tag", "latest", "prod", "2.0.0"},
		{"an alias", "npm:zz-x@^1.0.0", "prod", "1.5.0"},
		{"an address or any version", "", "prod", "1.5.0"},
		{"two ranges", "^1.0.0 || ^2.0.0", "prod", "1.5.0"},
		{"no upper end", ">=1.0.0", "prod", "1.5.0"},
		{"two ends", ">=1.0.0 <3.0.0", "prod", "1.5.0"},
		{"an open number", "1.x", "prod", "1.5.0"},
		{"the project has an older version", "^1.0.0", "prod", "1.0.4"},
		{"for users of the package", "^1.0.0", "peer", "1.5.0"},
	} {
		p, md := forcedBeside(t, tc.declared, tc.kind, tc.version)
		if len(p.Action.Commands) > 0 || p.Action.CommandReason != CommandDeclared || p.Action.Declaration.After != "" || !strings.Contains(md, leftMessage) {
			t.Errorf("%s: %q, %q", tc.name, p.Action.Commands, p.Action.CommandReason)
		}
	}
}

// A copy that the project declares can be one of the forced ones, for a library that shares it. Then the declaration goes to
// the forced version, and the digest says that the project's own dependency moves.
func TestOverrideOfTheProjectsOwnCopy(t *testing.T) {
	for _, tc := range []struct {
		declared, target, change, after string
		ranged                          bool
	}{
		{"^1.0.0", "2.0.0", "major", "^2.0.0", true},
		{"~1.1.0", "1.5.0", "minor", "~1.5.0", true},
		{"1.1.2", "2.0.0", "major", "2.0.0", false},
		{"latest", "2.0.0", "major", "", false},
	} {
		f := newFixture(t)
		f.confirm = &allConfirmed
		f.declare("zz-h", "^1.0.0", "prod", "1.0.0")
		f.declare("zz-x", tc.declared, "prod", "1.1.2")
		f.affected(loc("zz-x"), "zz-x", "1.1.2", "prod", "high", "zz-h", "zz-x")
		f.rec("rec-h", "zz-h", "unknown")
		f.remain(loc("zz-x"), "range_excludes", step("override", "zz-x", loc("zz-x"), "1.1.2", tc.target, tc.change))
		res := built(t, f.input())
		md, _ := Render(res.Header, res.Records)
		p := byID(res.Records)["pkg:.:override:zz-x"]
		// The one version and the entry stand at the first install. The range follows, else npm takes a newer release.
		write := func(text string) string { return "npm pkg set 'dependencies[zz-x]=" + text + "'" }
		var want []string
		if tc.after != "" {
			want = []string{write(tc.target), "npm pkg set 'overrides[zz-x@1.1.2]=" + tc.target + "'", writeLock}
		}
		if tc.ranged {
			want = append(want, write(tc.after), writeLock)
		}
		if !slices.Equal(p.Package.OwnMoves, []OwnMove{{"1.1.2", tc.target, tc.change}}) || p.Action.Declaration.After != tc.after || !slices.Equal(withoutCheck(p), want) {
			t.Errorf("%s: %+v, %+v, %q", tc.declared, p.Package.OwnMoves, p.Action.Declaration, p.Action.Commands)
		}
		if says := "This also upgrades the project's own dependency: `zz-x` from `1.1.2` to `" + tc.target + "` (" + tc.change + ")."; !strings.Contains(string(md), says) {
			t.Errorf("%s: the digest does not say %q", tc.declared, says)
		}
	}
	if p, md := forcedBeside(t, "^1.0.0", "prod", "1.5.0"); p.Package.OwnMoves != nil || strings.Contains(md, "own dependency") {
		t.Errorf("the project's own copy stays: %+v", p.Package.OwnMoves)
	}
}

// Only the versions that the declaration holds are in its way.
func TestTheDeclarationNamesWhatItCovers(t *testing.T) {
	second := loc("zz-k/node_modules/zz-x")
	p, _ := forcedBeside(t, "^1.0.0", "prod", "1.5.0", func(f *fixture) {
		f.declare("zz-k", "^1.0.0", "prod", "1.0.0")
		f.affected(second, "zz-x", "2.0.1", "prod", "high", "zz-k")
		f.rec("rec-k", "zz-k", "unknown")
		f.remain(second, "range_excludes", step("override", "zz-x", second, "2.0.1", "2.0.5", "patch"))
	})
	if d := p.Action.Declaration; len(p.Package.From) != 2 || d == nil || !slices.Equal(d.Covers, []string{"1.1.2"}) || !slices.Equal(withoutCheck(p), []string{"npm pkg set 'dependencies[zz-x]=^1.5.0'", forceEntry, "npm pkg set 'overrides[zz-x@2.0.1]=2.0.5'", writeLock}) {
		t.Errorf("%+v, %q", d, p.Action.Commands)
	}
}

// npm follows the line for development where a manifest has the package in another section too.
func TestTheDeclarationThatNpmFollows(t *testing.T) {
	followed := func(declared string) func(*fixture) {
		return func(f *fixture) {
			f.graph.Followed = []facts.Edge{{Manifest: "package.json", Name: "zz-x", Range: declared, Kind: "dev", To: loc("zz-x")}}
		}
	}
	for _, kind := range []string{"peer", "prod"} {
		p, _ := forcedBeside(t, ">=1.0.0", kind, "1.5.0", followed("^1.5.0"))
		if !slices.Equal(withoutCheck(p), []string{forceEntry, writeLock}) || p.Action.Declaration != nil {
			t.Errorf("%s: %q with %+v", kind, p.Action.Commands, p.Action.Declaration)
		}
		p, _ = forcedBeside(t, "^1.5.0", kind, "1.5.0", followed("^1.0.0"))
		if !slices.Equal(withoutCheck(p), []string{"npm pkg set 'devDependencies[zz-x]=^1.5.0'", forceEntry, writeLock}) {
			t.Errorf("%s: %q", kind, p.Action.Commands)
		}
	}
}

// The step for the project's own dependency writes its line in optionalDependencies. npm follows the one for development,
// which still covers the old version, so the entry's commands raise that one.
func TestAStepThatWritesTheOtherLine(t *testing.T) {
	p, _ := forcedBeside(t, "^1.0.0", "optional", "1.2.0", func(f *fixture) {
		f.graph.Followed = []facts.Edge{{Manifest: "package.json", Name: "zz-x", Range: "^1.0.0", Kind: "dev", To: loc("zz-x")}}
		f.affected(loc("zz-x"), "zz-x", "1.2.0", "prod", "high", "zz-x")
		f.rec("rec-x", "zz-x", "candidate-found", loc("zz-x"))
		f.action("direct-upgrade", "zz-x", loc("zz-x"), "1.2.0", "2.0.0", "major", "rec-x")
		f.cover(loc("zz-x"))
	})
	if d := p.Action.Declaration; d == nil || d.Section != "devDependencies" || len(p.Action.Commands) == 0 {
		t.Errorf("%+v, %q", p.Action.Declaration, p.Action.Commands)
	}
}

// pnpm and Yarn do not refuse, so nothing changes there.
func TestOnlyNpmRefusesAnOverride(t *testing.T) {
	p, _ := forcedBeside(t, "latest", "prod", "2.0.0", func(f *fixture) { f.project.Tool.Name = "pnpm" })
	if p.Action.CommandReason == CommandDeclared || p.Action.Declaration != nil {
		t.Errorf("%q with %+v", p.Action.CommandReason, p.Action.Declaration)
	}
}
