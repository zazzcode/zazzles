//go:build pmintegration

package cli

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/registrystub"
)

// pnpmShape is one project shape of the pnpm command check.
type pnpmShape struct {
	name string
	// files are the project's files before the first install.
	files map[string]string
	// first are the releases the first install sees, later the ones published after it.
	first, later map[string][]registrystub.Release
	// advise gives packages an advisory for a version range.
	advise map[string]string
	// want maps each action row to its commands or, without one, its reason. It is the same for
	// pnpm 11 and 12.
	want map[string]string
	// run plans with audit run, which scans usage, in place of audit ingest.
	run bool
	// pin lets pnpm manage its own version: the stub then serves the running pnpm, which the
	// project pins as {pnpm}, and pnpm 12 writes a second lockfile document for it.
	pin bool
	// trial marks a shape read from a file: its rows are checked and logged, not compared with want.
	trial bool
}

// trialShapes reads more shapes from the JSON file ZAZZLES_PNPM_CHECK_SHAPES names, so that a
// reviewer can try a project shape without a change to this file:
//
//	[{"name": "...", "files": {"package.json": "..."}, "run": false, "pin": false,
//	  "first": {"zz-a": [{"Version": "1.0.0", "Deps": {}, "Peers": {}, "Scripts": {}}]},
//	  "later": {"zz-a": [{"Version": "1.0.1"}]}, "advise": {"zz-a": "<1.0.1"}}]
func trialShapes(t *testing.T) []pnpmShape {
	file := os.Getenv("ZAZZLES_PNPM_CHECK_SHAPES")
	if file == "" {
		return nil
	}
	var read []struct {
		Name         string
		Files        map[string]string
		First, Later map[string][]registrystub.Release
		Advise       map[string]string
		Run, Pin     bool
	}
	if err := json.Unmarshal(get(t, file), &read); err != nil {
		t.Fatal(err)
	}
	var out []pnpmShape
	for _, s := range read {
		out = append(out, pnpmShape{name: s.Name, files: s.Files, first: s.First, later: s.Later, advise: s.Advise, run: s.Run, pin: s.Pin, trial: true})
	}
	return out
}

type (
	releases = map[string][]registrystub.Release
	files    = map[string]string
	rows     = map[string]string
)

// release is a release with its dependencies as name and range pairs; a name that starts with
// "peer:" is a peer dependency.
func release(version string, deps ...string) registrystub.Release {
	r := registrystub.Release{Version: version}
	for i := 0; i+1 < len(deps); i += 2 {
		if name, peer := cutPrefix(deps[i], "peer:"); peer {
			if r.Peers == nil {
				r.Peers = map[string]string{}
			}
			r.Peers[name] = deps[i+1]
			continue
		}
		if r.Deps == nil {
			r.Deps = map[string]string{}
		}
		r.Deps[deps[i]] = deps[i+1]
	}
	return r
}

// scripted is a release whose install script leaves a mark in the folder pnpm was started in.
func scripted(version string) registrystub.Release {
	r := release(version)
	r.Scripts = map[string]string{"postinstall": `touch "$INIT_CWD/zz-script-ran"`}
	return r
}

func cutPrefix(s, prefix string) (string, bool) {
	if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
		return s[len(prefix):], true
	}
	return s, false
}

// app is a root manifest with the given body after its name.
func app(body string) string {
	return `{"name":"zz-app","version":"1.0.0","private":true,` + body + `}`
}

func member(name, body string) string {
	return `{"name":"` + name + `","version":"1.0.0","private":true,` + body + `}`
}

const workspaceFile = "packages:\n  - 'packages/*'\n"

// zzA is the package most shapes fix: 1.0.0 is affected, 1.0.1 and 2.0.0 are not.
var (
	zzAFirst = releases{"zz-a": {release("1.0.0")}, "zz-keep": {release("1.0.0")}}
	zzALater = releases{"zz-a": {release("1.0.1"), release("2.0.0")}, "zz-keep": {release("1.0.1")}}
)

func with(base releases, more releases) releases {
	out := releases{}
	for name, list := range base {
		out[name] = list
	}
	for name, list := range more {
		out[name] = append(append([]registrystub.Release{}, out[name]...), list...)
	}
	return out
}

// pnpmShapes are the project shapes of the check. A shape whose row has a command is a form the
// rule accepts, proven here on both pnpm versions. A shape whose row has a reason is a form a
// condition turns away; most of them are forms where the command of the template did something
// other than its row says on pnpm 11, on pnpm 12 or on both (the note of each says which, from
// the run of 2026-12-22 that still printed the template's command for every row).
func pnpmShapes() []pnpmShape {
	return []pnpmShape{
		{name: "single exact",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "pnpm add --ignore-scripts zz-a@1.0.1",
			}},
		// A fix inside the declared range is a refresh set, which has no pnpm command.
		{name: "single caret in range",
			files: files{"package.json": app(`"dependencies":{"zz-a":"^1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":      "no_command_for_class",
				"package zz-a":         "template_unverified",
				"set refresh-in-range": "template_unverified",
			}},
		{name: "single caret major",
			files: files{"package.json": app(`"dependencies":{"zz-a":"^1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<2.0.0"},
			want: rows{
				"dependency zz-a": "pnpm add --ignore-scripts zz-a@2.0.0",
			}},
		{name: "single tilde",
			files: files{"package.json": app(`"dependencies":{"zz-a":"~1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: with(zzALater, releases{"zz-a": {release("1.1.0")}}), advise: rows{"zz-a": "<1.1.0"},
			want: rows{
				"dependency zz-a": "pnpm add --ignore-scripts zz-a@1.1.0",
			}},
		{name: "single dev",
			files: files{"package.json": app(`"devDependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "pnpm add --ignore-scripts -D zz-a@1.0.1",
			}},
		{name: "single optional",
			files: files{"package.json": app(`"optionalDependencies":{"zz-a":"1.0.0"},"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "pnpm add --ignore-scripts zz-a@1.0.1",
			}},
		// Condition 2: a range pnpm add does not write itself. The command was right on both versions.
		{name: "single open range",
			files: files{"package.json": app(`"dependencies":{"zz-a":">=1.0.0 <1.0.1","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single scoped and dotted",
			files:  files{"package.json": app(`"dependencies":{"@zz-scope/dot.js":"1.0.0","zz-keep":"^1.0.0"}`)},
			first:  releases{"@zz-scope/dot.js": {release("1.0.0")}, "zz-keep": {release("1.0.0")}},
			later:  releases{"@zz-scope/dot.js": {release("1.0.1")}, "zz-keep": {release("1.0.1")}},
			advise: rows{"@zz-scope/dot.js": "<1.0.1"},
			want: rows{
				"dependency @zz-scope/dot.js": "pnpm add --ignore-scripts @zz-scope/dot.js@1.0.1",
			}},
		{name: "parent replaces child",
			files:  files{"package.json": app(`"dependencies":{"zz-parent":"1.0.0","zz-keep":"^1.0.0"}`)},
			first:  releases{"zz-parent": {release("1.0.0", "zz-child", "1.0.0")}, "zz-child": {release("1.0.0")}, "zz-keep": {release("1.0.0")}},
			later:  releases{"zz-parent": {release("1.0.1", "zz-child", "1.0.1")}, "zz-child": {release("1.0.1")}, "zz-keep": {release("1.0.1")}},
			advise: rows{"zz-child": "<1.0.1"},
			want: rows{
				"dependency zz-parent": "pnpm add --ignore-scripts zz-parent@1.0.1",
			}},
		// The parent's new release admits the locked child, so pnpm keeps it and the row does not count it.
		{name: "parent admits locked child",
			files:  files{"package.json": app(`"dependencies":{"zz-parent":"1.0.0","zz-keep":"^1.0.0"}`)},
			first:  releases{"zz-parent": {release("1.0.0", "zz-child", "1.0.0")}, "zz-child": {release("1.0.0")}, "zz-keep": {release("1.0.0")}},
			later:  releases{"zz-parent": {release("1.0.1", "zz-child", "^1.0.0")}, "zz-child": {release("1.0.1")}, "zz-keep": {release("1.0.1")}},
			advise: rows{"zz-child": "<1.0.1"},
			want: rows{
				"dependency zz-parent": "pnpm add --ignore-scripts zz-parent@1.0.1",
				"package zz-child":     "template_unverified",
				"set refresh-in-range": "template_unverified",
			}},
		// Condition 3: another package depends on the copy. Right on both versions in a single project, and
		// in a workspace the copy stayed on pnpm 11 (two shapes below).
		{name: "single with a dependent of the copy",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-user":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-user": {release("1.0.0", "zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":    "template_unverified",
				"dependency zz-user": "no_command_for_class",
			}},
		{name: "single with another version of the name",
			files:  files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-user":"1.0.0"}`)},
			first:  releases{"zz-a": {release("0.9.0"), release("1.0.0")}, "zz-user": {release("1.0.0", "zz-a", "^0.9.0")}},
			later:  releases{"zz-a": {release("0.9.1"), release("1.0.1")}},
			advise: rows{"zz-a": ">=1.0.0 <1.0.1"},
			want: rows{
				"dependency zz-a": "pnpm add --ignore-scripts zz-a@1.0.1",
			}},
		{name: "single peer of another dependency",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-plugin":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":      "pnpm add --ignore-scripts zz-a@1.0.1",
				"dependency zz-plugin": "no_command_for_class",
			}},
		// Condition 2: declared as a peer only. pnpm 11 added a second declaration, pnpm 12 locked nothing.
		{name: "single peer only",
			files: files{"package.json": app(`"peerDependencies":{"zz-a":"1.0.0"},"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// Condition 2: a peer and a development dependency. The command was right on both versions.
		{name: "single peer and dev",
			files: files{"package.json": app(`"peerDependencies":{"zz-a":"^1.0.0"},"devDependencies":{"zz-a":"1.0.0"},"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// An npm: alias. The command installed the unrelated package that has the alias's name.
		{name: "single alias",
			files: files{"package.json": app(`"dependencies":{"zz-alias":"npm:zz-a@1.0.0","zz-keep":"^1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-alias": {release("1.0.0")}}),
			later: with(zzALater, releases{"zz-alias": {release("1.0.1")}}), advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-alias": "template_unverified",
			}},
		{name: "workspace root",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "pnpm add --ignore-scripts -w zz-a@1.0.1",
			}},
		{name: "workspace member",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "pnpm add --ignore-scripts --filter ./packages/one zz-a@1.0.1",
			}},
		{name: "workspace member dev major",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"devDependencies":{"zz-a":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<2.0.0"},
			want: rows{
				"dependency zz-a in packages/one": "pnpm add --ignore-scripts -D --filter ./packages/one zz-a@2.0.0",
			}},
		{name: "workspace two members one copy",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"devDependencies":{"zz-a":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<2.0.0"},
			want: rows{
				"dependency zz-a in packages/one": "pnpm add --ignore-scripts --filter ./packages/one zz-a@2.0.0 && pnpm add --ignore-scripts -D --filter ./packages/two zz-a@2.0.0",
				"dependency zz-a in packages/two": "no_command_for_class",
			}},
		{name: "workspace root and member one copy",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":                 "pnpm add --ignore-scripts -w zz-a@1.0.1 && pnpm add --ignore-scripts --filter ./packages/one zz-a@1.0.1",
				"dependency zz-a in packages/one": "no_command_for_class",
			}},
		// Condition 3. The copy stayed on pnpm 11.
		{name: "workspace dependent in another member",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-user":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-user": {release("1.0.0", "zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":    "template_unverified",
				"dependency zz-user in packages/two": "no_command_for_class",
			}},
		{name: "workspace member links a member",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-one":"workspace:*"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":   "pnpm add --ignore-scripts --filter ./packages/one zz-a@1.0.1",
				"dependency zz-one in packages/two": "no_command_for_class",
			}},
		// Condition 2: the folder is not one word for a shell. The target was not locked.
		{name: "workspace member folder with a space",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one two/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one two": "template_unverified",
			}},
		{name: "workspace catalog",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml":       workspaceFile + "catalog:\n  zz-a: 1.0.0\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"catalog:"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "opaque_declaration",
			}},
		// Condition 1. pnpm rewrote pnpm-workspace.yaml.
		{name: "workspace catalog mode strict",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml":       workspaceFile + "catalogMode: strict\ncatalog:\n  zz-keep: ^1.0.0\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		// Condition 1, and the other member's catalog: declaration is opaque. The copy stayed.
		{name: "workspace catalog mode prefer",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml":       workspaceFile + "catalogMode: prefer\ncatalog:\n  zz-a: 1.0.0\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-a":"catalog:"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "opaque_declaration",
				"dependency zz-a in packages/two": "no_command_for_class",
			}},
		{name: "workspace override of the name",
			files: files{"package.json": app(`"dependencies":{"zz-a":"^1.0.0","zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml": "overrides:\n  zz-a: 1.0.0\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<2.0.0"},
			want: rows{
				"dependency zz-a": "no_command_for_class",
			}},
		// Condition 1: a hook can change what any package requires.
		{name: "single pnpmfile",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`),
				".pnpmfile.cjs": "module.exports = { hooks: { readPackage(pkg) { return pkg } } }\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// Condition 1: a setting in .npmrc.
		{name: "single npmrc save prefix",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), ".npmrc": "save-prefix=~\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// No script of the project or of a package runs (also the two shapes with an allowed build script).
		{name: "single root script",
			files: files{"package.json": app(`"scripts":{"preinstall":"touch zz-script-ran","postinstall":"touch zz-script-ran","prepare":"touch zz-script-ran"},"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "pnpm add --ignore-scripts zz-a@1.0.1",
			}},
		{name: "single settings file only",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": "onlyBuiltDependencies:\n  - zz-keep\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "pnpm add --ignore-scripts zz-a@1.0.1",
			}},
		{name: "single deep peer",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-host":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-host": {release("1.0.0", "zz-plugin", "1.0.0")}, "zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":    "pnpm add --ignore-scripts zz-a@1.0.1",
				"dependency zz-host": "no_command_for_class",
			}},
		// Condition 3: a member that does not declare the copy reaches the peer's owner. The copy stayed on pnpm 12.
		{name: "workspace peer dependent in a member without the declaration",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-plugin":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":      "template_unverified",
				"dependency zz-plugin in packages/two": "no_command_for_class",
			}},
		{name: "workspace peer dependent in the same member",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0","zz-plugin":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":      "pnpm add --ignore-scripts --filter ./packages/one zz-a@1.0.1",
				"dependency zz-plugin in packages/one": "no_command_for_class",
			}},
		// Condition 3. The command was right on both versions.
		{name: "workspace dependent in the same member",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0","zz-user":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-user": {release("1.0.0", "zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":    "template_unverified",
				"dependency zz-user in packages/one": "no_command_for_class",
			}},
		// The other member's range admits the target, and pnpm keeps its copy unless it is edited too.
		{name: "workspace two members other range admits",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-a":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "pnpm add --ignore-scripts --filter ./packages/one zz-a@1.0.1 && pnpm add --ignore-scripts --filter ./packages/two zz-a@1.0.1",
				"dependency zz-a in packages/two": "no_command_for_class",
			}},
		// Condition 1: a catalog entry for the package that no member uses. The target was not locked on pnpm 11.
		{name: "workspace catalog entry for another package",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"catalog:"}`),
				"pnpm-workspace.yaml":       workspaceFile + "catalog:\n  zz-keep: ^1.0.0\n  zz-a: 1.0.0\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "workspace override of another package",
			files: files{"package.json": app(`"dependencies":{"zz-parent":"1.0.0","zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml": "overrides:\n  zz-keep: 1.0.0\n"},
			first:  releases{"zz-parent": {release("1.0.0", "zz-child", "1.0.0")}, "zz-child": {release("1.0.0")}, "zz-keep": {release("1.0.0")}},
			later:  releases{"zz-parent": {release("1.0.1", "zz-child", "1.0.1", "zz-keep", "^1.0.0")}, "zz-child": {release("1.0.1")}, "zz-keep": {release("1.0.1")}},
			advise: rows{"zz-child": "<1.0.1"},
			want: rows{
				"dependency zz-parent": "pnpm add --ignore-scripts zz-parent@1.0.1",
			}},
		// Condition 4: the release of zz-host starts to depend on zz-a. Right on both versions in a single project.
		{name: "two rows the first installs a dependent of the second",
			files:  files{"package.json": app(`"dependencies":{"zz-host":"1.0.0","zz-a":"1.0.0"}`)},
			first:  with(zzAFirst, releases{"zz-host": {release("1.0.0")}}),
			later:  with(zzALater, releases{"zz-host": {release("1.0.1", "zz-a", "^1.0.0")}}),
			advise: rows{"zz-a": "<1.0.1", "zz-host": "<1.0.1"},
			want: rows{
				"dependency zz-a":    "template_unverified",
				"dependency zz-host": "pnpm add --ignore-scripts zz-host@1.0.1",
			}},
		// Condition 4. With zz-host applied first, the copy of zz-a stayed on pnpm 11.
		{name: "workspace two rows the first installs a dependent of the second",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-host":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-a":"1.0.0"}`)},
			first:  with(zzAFirst, releases{"zz-host": {release("1.0.0")}}),
			later:  with(zzALater, releases{"zz-host": {release("1.0.1", "zz-a", "^1.0.0")}}),
			advise: rows{"zz-a": "<1.0.1", "zz-host": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/two":    "template_unverified",
				"dependency zz-host in packages/one": "pnpm add --ignore-scripts --filter ./packages/one zz-host@1.0.1",
			}},
		{name: "parent shares a child with another dependency",
			files:  files{"package.json": app(`"dependencies":{"zz-parent":"1.0.0","zz-other":"1.0.0"}`)},
			first:  releases{"zz-parent": {release("1.0.0", "zz-child", "^1.0.0")}, "zz-other": {release("1.0.0", "zz-child", "^1.0.0")}, "zz-child": {release("1.0.0")}},
			later:  releases{"zz-parent": {release("1.0.1", "zz-child", "^1.0.1")}, "zz-child": {release("1.0.1")}},
			advise: rows{"zz-child": "<1.0.1"},
			want: rows{
				"dependency zz-other":  "no_command_for_class",
				"dependency zz-parent": "no_command_for_class",
				"package zz-child":     "template_unverified",
				"set refresh-in-range": "template_unverified",
			}},
		{name: "workspace unused in two members", run: true,
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile, "index.js": "require('zz-keep')\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"devDependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "no_command_for_class",
				"dependency zz-a in packages/two": "no_command_for_class",
			}},
		{name: "single unused with a dependent", run: true,
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-user":"1.0.0"}`), "index.js": "require('zz-user')\n"},
			first: with(zzAFirst, releases{"zz-user": {release("1.0.0", "zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":    "pnpm remove --config.ignore-scripts=true zz-a",
				"dependency zz-user": "no_command_for_class",
			}},
		{name: "single unused peer and dev", run: true,
			files: files{"package.json": app(`"peerDependencies":{"zz-a":"^1.0.0"},"devDependencies":{"zz-a":"1.0.0"},"dependencies":{"zz-keep":"^1.0.0"}`), "index.js": "require('zz-keep')\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "no_command_for_class",
			}},
		// pnpm 12 writes a second lockfile document for its own pinned version.
		{name: "single pinned package manager", pin: true,
			files: files{"package.json": app(`"packageManager":"pnpm@{pnpm}","dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "pnpm add --ignore-scripts zz-a@1.0.1",
			}},
		{name: "single allowed build script",
			files:  files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": "allowBuilds:\n  zz-a: true\n"},
			first:  releases{"zz-a": {scripted("1.0.0")}, "zz-keep": {release("1.0.0")}},
			later:  releases{"zz-a": {scripted("1.0.1")}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "pnpm add --ignore-scripts zz-a@1.0.1",
			}},
		{name: "single unused beside an allowed build script", run: true,
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": "allowBuilds:\n  zz-keep: true\n",
				"index.js": "require('zz-keep')\n"},
			first:  releases{"zz-a": {release("1.0.0")}, "zz-keep": {scripted("1.0.0")}},
			later:  releases{"zz-a": {release("1.0.1")}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "pnpm remove --config.ignore-scripts=true zz-a",
			}},
		{name: "workspace with every setting the check covers",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml":       workspaceFile + "overrides:\n  zz-keep: 1.0.0\nallowBuilds:\n  zz-keep: true\nminimumReleaseAge: 1440\nminimumReleaseAgeExclude:\n  - zz-keep\n",
				".npmrc":                    "# no setting\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "pnpm add --ignore-scripts --filter ./packages/one zz-a@1.0.1",
			}},
		{name: "single older build settings",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml": "onlyBuiltDependencies:\n  - zz-keep\nignoredBuiltDependencies:\n  - zz-a\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "pnpm add --ignore-scripts zz-a@1.0.1",
			}},
		{name: "workspace two members declare and both have the peer owner",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0","zz-plugin":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-a":"^1.0.0","zz-plugin":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":      "pnpm add --ignore-scripts --filter ./packages/one zz-a@1.0.1 && pnpm add --ignore-scripts --filter ./packages/two zz-a@1.0.1",
				"dependency zz-a in packages/two":      "no_command_for_class",
				"dependency zz-plugin in packages/one": "no_command_for_class",
				"dependency zz-plugin in packages/two": "no_command_for_class",
			}},
		{name: "two rows the release of one has the other as a peer",
			files:  files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-plugin":"1.0.0"}`)},
			first:  with(zzAFirst, releases{"zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later:  with(zzALater, releases{"zz-plugin": {release("1.0.1", "peer:zz-a", "^1.0.0")}}),
			advise: rows{"zz-a": "<1.0.1", "zz-plugin": "<1.0.1"},
			want: rows{
				"dependency zz-a":      "pnpm add --ignore-scripts zz-a@1.0.1",
				"dependency zz-plugin": "pnpm add --ignore-scripts zz-plugin@1.0.1",
			}},
		{name: "workspace two rows the release of one has the other as a peer in another member",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-plugin":"1.0.0"}`)},
			first:  with(zzAFirst, releases{"zz-plugin": {release("1.0.0")}}),
			later:  with(zzALater, releases{"zz-plugin": {release("1.0.1", "peer:zz-a", "^1.0.0")}}),
			advise: rows{"zz-a": "<1.0.1", "zz-plugin": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":      "pnpm add --ignore-scripts --filter ./packages/one zz-a@1.0.1",
				"dependency zz-plugin in packages/two": "no_command_for_class",
			}},
		{name: "two rows apart",
			files:  files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-host":"1.0.0"},"devDependencies":{"zz-keep":"^1.0.0"}`)},
			first:  with(zzAFirst, releases{"zz-host": {release("1.0.0", "zz-keep", "^1.0.0")}}),
			later:  with(zzALater, releases{"zz-host": {release("1.0.1", "zz-keep", "^1.0.0", "zz-new", "^1.0.0")}, "zz-new": {release("1.0.0")}}),
			advise: rows{"zz-a": "<1.0.1", "zz-host": "<1.0.1"},
			want: rows{
				"dependency zz-a":    "pnpm add --ignore-scripts zz-a@1.0.1",
				"dependency zz-host": "pnpm add --ignore-scripts zz-host@1.0.1",
			}},
		// Condition 1: the lock graph has an edge Audit does not resolve, and what the folder requires is not in it.
		{name: "single with a folder dependency",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-local":"file:./local"}`),
				"local/package.json": member("zz-local", `"dependencies":{"zz-a":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single unused peer and production", run: true,
			files: files{"package.json": app(`"peerDependencies":{"zz-a":"^1.0.0"},"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), "index.js": "require('zz-keep')\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "no_command_for_class",
			}},
		{name: "workspace unused in a member", run: true,
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile, "index.js": "require('zz-keep')\n",
				"packages/one/package.json": member("zz-one", `"devDependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "pnpm remove --config.ignore-scripts=true --filter ./packages/one zz-a",
			}},
		{name: "single unused", run: true,
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), "index.js": "require('zz-keep')\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "pnpm remove --config.ignore-scripts=true zz-a",
			}},
	}
}
