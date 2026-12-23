//go:build pmintegration

package cli

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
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
	// age keeps pnpm's minimum release age on and uses the real clock, for releases published
	// some hours ago.
	age bool
	// mid are releases published after the first install, and steps the commands run then, so
	// that the lockfile has a history before the later releases appear.
	mid   map[string][]registrystub.Release
	steps []string
	// edit holds files written after the first install, by their path from the project folder.
	edit map[string]string
	// trial marks a shape read from a file: its rows are checked and logged, not compared with want.
	trial bool
}

// trialShapes reads more shapes from the JSON file ZAZZLES_PNPM_CHECK_SHAPES names, so that a
// reviewer can try a project shape without a change to this file:
//
//	[{"name": "...", "files": {"package.json": "..."}, "run": false, "pin": false, "age": false, "edit": {}, "mid": {}, "steps": [],
//	  "first": {"zz-a": [{"Version": "1.0.0", "Deps": {}, "Peers": {}, "Optional": {}, "OptionalPeers": [], "Scripts": {}, "Hours": 0}]},
//	  "later": {"zz-a": [{"Version": "1.0.1"}]}, "advise": {"zz-a": "<1.0.1"}}]
func trialShapes(t *testing.T) []pnpmShape {
	file := os.Getenv("ZAZZLES_PNPM_CHECK_SHAPES")
	if file == "" {
		return nil
	}
	var read []struct {
		Name          string
		Files         map[string]string
		First, Later  map[string][]registrystub.Release
		Advise        map[string]string
		Mid           map[string][]registrystub.Release
		Steps         []string
		Run, Pin, Age bool
		Edit          map[string]string
	}
	if err := json.Unmarshal(get(t, file), &read); err != nil {
		t.Fatal(err)
	}
	var out []pnpmShape
	for _, s := range read {
		out = append(out, pnpmShape{name: s.Name, files: s.Files, first: s.First, later: s.Later, advise: s.Advise, run: s.Run, pin: s.Pin, age: s.Age, edit: s.Edit, mid: s.Mid, steps: s.Steps, trial: true})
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

// pnpmShapes are the project shapes of the check. No pnpm command is confirmed today, so every
// row of every shape has a reason. The note of a shape says what the template's command did in
// it when a rule still printed one: right on both pnpm versions, or wrong on pnpm 11, on pnpm 12
// or on both. A rule that prints pnpm commands again has to get every one of these right, and
// the random shapes too.
func pnpmShapes() []pnpmShape {
	return []pnpmShape{
		{name: "single exact",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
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
				"dependency zz-a": "template_unverified",
			}},
		{name: "single tilde",
			files: files{"package.json": app(`"dependencies":{"zz-a":"~1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: with(zzALater, releases{"zz-a": {release("1.1.0")}}), advise: rows{"zz-a": "<1.1.0"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single dev",
			files: files{"package.json": app(`"devDependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single optional",
			files: files{"package.json": app(`"optionalDependencies":{"zz-a":"1.0.0"},"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// A range pnpm add does not write itself. The command was right on both versions.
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
				"dependency @zz-scope/dot.js": "template_unverified",
			}},
		{name: "parent replaces child",
			files:  files{"package.json": app(`"dependencies":{"zz-parent":"1.0.0","zz-keep":"^1.0.0"}`)},
			first:  releases{"zz-parent": {release("1.0.0", "zz-child", "1.0.0")}, "zz-child": {release("1.0.0")}, "zz-keep": {release("1.0.0")}},
			later:  releases{"zz-parent": {release("1.0.1", "zz-child", "1.0.1")}, "zz-child": {release("1.0.1")}, "zz-keep": {release("1.0.1")}},
			advise: rows{"zz-child": "<1.0.1"},
			want: rows{
				"dependency zz-parent": "template_unverified",
			}},
		// The parent's new release admits the locked child, so pnpm keeps it and the row does not count it.
		{name: "parent admits locked child",
			files:  files{"package.json": app(`"dependencies":{"zz-parent":"1.0.0","zz-keep":"^1.0.0"}`)},
			first:  releases{"zz-parent": {release("1.0.0", "zz-child", "1.0.0")}, "zz-child": {release("1.0.0")}, "zz-keep": {release("1.0.0")}},
			later:  releases{"zz-parent": {release("1.0.1", "zz-child", "^1.0.0")}, "zz-child": {release("1.0.1")}, "zz-keep": {release("1.0.1")}},
			advise: rows{"zz-child": "<1.0.1"},
			want: rows{
				"dependency zz-parent": "template_unverified",
				"package zz-child":     "template_unverified",
				"set refresh-in-range": "template_unverified",
			}},
		// Another package depends on the copy. Right on both versions in a single project, and
		// In a workspace the copy stayed on pnpm 11 (two shapes below).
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
				"dependency zz-a": "template_unverified",
			}},
		{name: "single peer of another dependency",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-plugin":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":      "template_unverified",
				"dependency zz-plugin": "no_command_for_class",
			}},
		// Declared as a peer only. pnpm 11 added a second declaration, pnpm 12 locked nothing.
		{name: "single peer only",
			files: files{"package.json": app(`"peerDependencies":{"zz-a":"1.0.0"},"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// A peer and a development dependency. The command was right on both versions.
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
				"dependency zz-a": "template_unverified",
			}},
		{name: "workspace member",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "workspace member dev major",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"devDependencies":{"zz-a":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<2.0.0"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "workspace two members one copy",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"devDependencies":{"zz-a":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<2.0.0"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
				"dependency zz-a in packages/two": "no_command_for_class",
			}},
		{name: "workspace root and member one copy",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":                 "template_unverified",
				"dependency zz-a in packages/one": "no_command_for_class",
			}},
		// The copy stayed on pnpm 11.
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
				"dependency zz-a in packages/one":   "template_unverified",
				"dependency zz-one in packages/two": "no_command_for_class",
			}},
		// The folder is not one word for a shell. The target was not locked.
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
		// Pnpm rewrote pnpm-workspace.yaml.
		{name: "workspace catalog mode strict",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml":       workspaceFile + "catalogMode: strict\ncatalog:\n  zz-keep: ^1.0.0\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		// The other member's catalog: declaration is opaque. The copy stayed.
		{name: "workspace catalog mode prefer",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml":       workspaceFile + "catalogMode: prefer\ncatalog:\n  zz-a: 1.0.0\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-a":"catalog:"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
				"dependency zz-a in packages/two": "no_command_for_class",
			}},
		{name: "workspace override of the name",
			files: files{"package.json": app(`"dependencies":{"zz-a":"^1.0.0","zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml": "overrides:\n  zz-a: 1.0.0\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<2.0.0"},
			want: rows{
				"dependency zz-a": "no_command_for_class",
			}},
		// A hook can change what any package requires.
		{name: "single pnpmfile",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`),
				".pnpmfile.cjs": "module.exports = { hooks: { readPackage(pkg) { return pkg } } }\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// A setting in .npmrc.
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
				"dependency zz-a": "template_unverified",
			}},
		{name: "single settings file only",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": "onlyBuiltDependencies:\n  - zz-keep\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single deep peer",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-host":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-host": {release("1.0.0", "zz-plugin", "1.0.0")}, "zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":    "template_unverified",
				"dependency zz-host": "no_command_for_class",
			}},
		// A member that does not declare the copy reaches the peer's owner. The copy stayed on pnpm 12.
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
				"dependency zz-a in packages/one":      "template_unverified",
				"dependency zz-plugin in packages/one": "no_command_for_class",
			}},
		// The command was right on both versions.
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
				"dependency zz-a in packages/one": "template_unverified",
				"dependency zz-a in packages/two": "no_command_for_class",
			}},
		// A catalog entry for the package that no member uses. The target was not locked on pnpm 11.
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
				"dependency zz-parent": "template_unverified",
			}},
		// The release of zz-host starts to depend on zz-a. Right on both versions in a single project.
		{name: "two rows the first installs a dependent of the second",
			files:  files{"package.json": app(`"dependencies":{"zz-host":"1.0.0","zz-a":"1.0.0"}`)},
			first:  with(zzAFirst, releases{"zz-host": {release("1.0.0")}}),
			later:  with(zzALater, releases{"zz-host": {release("1.0.1", "zz-a", "^1.0.0")}}),
			advise: rows{"zz-a": "<1.0.1", "zz-host": "<1.0.1"},
			want: rows{
				"dependency zz-a":    "template_unverified",
				"dependency zz-host": "template_unverified",
			}},
		// With zz-host applied first, the copy of zz-a stayed on pnpm 11.
		{name: "workspace two rows the first installs a dependent of the second",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-host":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-a":"1.0.0"}`)},
			first:  with(zzAFirst, releases{"zz-host": {release("1.0.0")}}),
			later:  with(zzALater, releases{"zz-host": {release("1.0.1", "zz-a", "^1.0.0")}}),
			advise: rows{"zz-a": "<1.0.1", "zz-host": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/two":    "template_unverified",
				"dependency zz-host in packages/one": "template_unverified",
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
				"dependency zz-a":    "template_unverified",
				"dependency zz-user": "no_command_for_class",
			}},
		{name: "single unused peer and dev", run: true,
			files: files{"package.json": app(`"peerDependencies":{"zz-a":"^1.0.0"},"devDependencies":{"zz-a":"1.0.0"},"dependencies":{"zz-keep":"^1.0.0"}`), "index.js": "require('zz-keep')\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "no_command_for_class",
			}},
		// Pnpm 12 writes a second lockfile document for its own pinned version.
		{name: "single pinned package manager", pin: true,
			files: files{"package.json": app(`"packageManager":"pnpm@{pnpm}","dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single allowed build script",
			files:  files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": "allowBuilds:\n  zz-a: true\n"},
			first:  releases{"zz-a": {scripted("1.0.0")}, "zz-keep": {release("1.0.0")}},
			later:  releases{"zz-a": {scripted("1.0.1")}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single unused beside an allowed build script", run: true,
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": "allowBuilds:\n  zz-keep: true\n",
				"index.js": "require('zz-keep')\n"},
			first:  releases{"zz-a": {release("1.0.0")}, "zz-keep": {scripted("1.0.0")}},
			later:  releases{"zz-a": {release("1.0.1")}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "workspace with every setting the check covers",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml":       workspaceFile + "overrides:\n  zz-keep: 1.0.0\nallowBuilds:\n  zz-keep: true\nminimumReleaseAge: 1440\nminimumReleaseAgeExclude:\n  - zz-keep\n",
				".npmrc":                    "# no setting\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "single older build settings",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml": "onlyBuiltDependencies:\n  - zz-keep\nignoredBuiltDependencies:\n  - zz-a\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "workspace two members declare and both have the peer owner",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0","zz-plugin":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-a":"^1.0.0","zz-plugin":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":      "template_unverified",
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
				"dependency zz-a":      "template_unverified",
				"dependency zz-plugin": "template_unverified",
			}},
		{name: "workspace two rows the release of one has the other as a peer in another member",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-plugin":"1.0.0"}`)},
			first:  with(zzAFirst, releases{"zz-plugin": {release("1.0.0")}}),
			later:  with(zzALater, releases{"zz-plugin": {release("1.0.1", "peer:zz-a", "^1.0.0")}}),
			advise: rows{"zz-a": "<1.0.1", "zz-plugin": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":      "template_unverified",
				"dependency zz-plugin in packages/two": "no_command_for_class",
			}},
		{name: "two rows apart",
			files:  files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-host":"1.0.0"},"devDependencies":{"zz-keep":"^1.0.0"}`)},
			first:  with(zzAFirst, releases{"zz-host": {release("1.0.0", "zz-keep", "^1.0.0")}}),
			later:  with(zzALater, releases{"zz-host": {release("1.0.1", "zz-keep", "^1.0.0", "zz-new", "^1.0.0")}, "zz-new": {release("1.0.0")}}),
			advise: rows{"zz-a": "<1.0.1", "zz-host": "<1.0.1"},
			want: rows{
				"dependency zz-a":    "template_unverified",
				"dependency zz-host": "template_unverified",
			}},
		// The lock graph has an edge Audit does not resolve, and what the folder requires is not in it.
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
				"dependency zz-a in packages/one": "template_unverified",
			}},
		// The shapes of review pass 1, each a form in which a printed command did something other than
		// Its row says, and shapes beside them that are right.
		{name: "target depends back on old copy",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-keep": "^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "2.0.0", Deps: map[string]string{"zz-compat": "^1.0.0"}}}, "zz-compat": {{Version: "1.0.0", Deps: map[string]string{"zz-a": "^1.0.0"}}}},
			advise: rows{"zz-a": "<2.0.0"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "target depends back in range patch",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-keep": "^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Deps: map[string]string{"zz-helper": "^1.0.0"}}}, "zz-helper": {{Version: "1.0.0", Deps: map[string]string{"zz-a": "^1.0.0"}}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "host takes locked middle",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-parent": "1.0.0", "zz-host": "1.0.0"}}`},
			first:  releases{"zz-child": {{Version: "1.0.0"}}, "zz-host": {{Version: "1.0.0"}}, "zz-mid": {{Version: "1.0.0", Deps: map[string]string{"zz-child": "1.0.0"}}}, "zz-parent": {{Version: "1.0.0", Deps: map[string]string{"zz-mid": "1.0.0"}}}},
			later:  releases{"zz-child": {{Version: "1.0.1"}}, "zz-host": {{Version: "1.0.1", Deps: map[string]string{"zz-mid": "^1.0.0"}}}, "zz-parent": {{Version: "1.0.1"}}},
			advise: rows{"zz-child": "<1.0.1", "zz-host": "<1.0.1"},
			want: rows{
				"dependency zz-host":   "template_unverified",
				"dependency zz-parent": "template_unverified",
			}},
		{name: "host takes locked middle workspace",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-parent": "1.0.0"}}`, "packages/two/package.json": `{"name": "zz-two", "version": "1.0.0", "private": true, "dependencies": {"zz-host": "1.0.0"}}`, "pnpm-workspace.yaml": "packages:\n  - 'packages/*'\n"},
			first:  releases{"zz-child": {{Version: "1.0.0"}}, "zz-host": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-mid": {{Version: "1.0.0", Deps: map[string]string{"zz-child": "1.0.0"}}}, "zz-parent": {{Version: "1.0.0", Deps: map[string]string{"zz-mid": "1.0.0"}}}},
			later:  releases{"zz-child": {{Version: "1.0.1"}}, "zz-host": {{Version: "1.0.1", Deps: map[string]string{"zz-mid": "^1.0.0"}}}, "zz-parent": {{Version: "1.0.1"}}},
			advise: rows{"zz-child": "<1.0.1", "zz-host": "<1.0.1"},
			want: rows{
				"dependency zz-host in packages/two":   "template_unverified",
				"dependency zz-parent in packages/one": "template_unverified",
			}},
		{name: "other copy in range single",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-user": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}, {Version: "1.1.0"}}, "zz-user": {{Version: "1.0.0", Deps: map[string]string{"zz-a": "^1.1.0"}}}},
			later:  releases{"zz-a": {{Version: "1.1.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "other copy in range workspace fixed",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-user": "1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "pnpm-workspace.yaml": "packages:\n  - 'packages/*'\n"},
			first:  releases{"zz-a": {{Version: "1.0.0"}, {Version: "1.1.0"}}, "zz-user": {{Version: "1.0.0", Deps: map[string]string{"zz-a": "^1.1.0"}}}},
			later:  releases{"zz-a": {{Version: "1.1.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "auto peer moved by target exact",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-o": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-o": {{Version: "1.0.0", Peers: map[string]string{"zz-p": "^1.0.0"}}}, "zz-p": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Deps: map[string]string{"zz-p": "1.0.1"}}}, "zz-p": {{Version: "1.0.1"}, {Version: "1.0.2"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "peer third party workspace",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-o": "1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "pnpm-workspace.yaml": "packages:\n  - 'packages/*'\n"},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-m": {{Version: "1.0.0", Deps: map[string]string{"zz-x": "^1.0.0"}}}, "zz-o": {{Version: "1.0.0", Peers: map[string]string{"zz-m": "^1.0.0"}}}, "zz-x": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Deps: map[string]string{"zz-m": "^1.0.0", "zz-x": "^1.0.1"}}}, "zz-x": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "override dollar reference",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-user": "1.0.0"}}`, "pnpm-workspace.yaml": "overrides:\n  zz-x: $zz-a\n"},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-user": {{Version: "1.0.0", Deps: map[string]string{"zz-x": "^1.0.0"}}}, "zz-x": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}, "zz-x": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "override brings later holder",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-host": "1.0.0"}}`, "packages/two/package.json": `{"name": "zz-two", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "pnpm-workspace.yaml": "packages:\n  - 'packages/*'\noverrides:\n  zz-mid: 2.0.0\n"},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-host": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}, "zz-host": {{Version: "1.0.1", Deps: map[string]string{"zz-mid": "^1.0.0"}}}, "zz-mid": {{Version: "1.0.0"}, {Version: "2.0.0", Deps: map[string]string{"zz-a": "^1.0.0"}}}},
			advise: rows{"zz-a": "<1.0.1", "zz-host": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/two":    "template_unverified",
				"dependency zz-host in packages/one": "template_unverified",
			}},
		{name: "both prod and dev",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-keep": "^1.0.0"}, "devDependencies": {"zz-a": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "both prod and optional",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-keep": "^1.0.0"}, "optionalDependencies": {"zz-a": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "folder with dots end",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "packages/one.../package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/two/package.json": `{"name": "zz-two", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "pnpm-workspace.yaml": "packages:\n  - 'packages/*'\n"},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one...": "template_unverified",
				"dependency zz-a in packages/two":    "no_command_for_class",
			}},
		{name: "two peer contexts",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-p": "1.0.0"}}`, "packages/two/package.json": `{"name": "zz-two", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-p": "2.0.0"}}`, "pnpm-workspace.yaml": "packages:\n  - 'packages/*'\n"},
			first:  releases{"zz-a": {{Version: "1.0.0", Peers: map[string]string{"zz-p": "*"}}}, "zz-keep": {{Version: "1.0.0"}}, "zz-p": {{Version: "1.0.0"}, {Version: "2.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Peers: map[string]string{"zz-p": "*"}}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
				"dependency zz-a in packages/two": "template_unverified",
			}},
		{name: "age plain target old", age: true,
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-keep": "^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "age locked other fresh", age: true,
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-keep": "^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0", Hours: 2}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "age target child fresh", age: true,
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-keep": "^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Deps: map[string]string{"zz-new": "^1.0.0"}}}, "zz-new": {{Version: "1.0.0", Hours: 2}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "age target child has fresh and old", age: true,
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-keep": "^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Deps: map[string]string{"zz-new": "^1.0.0"}}}, "zz-new": {{Version: "1.0.0"}, {Version: "1.0.1", Hours: 2}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "age target fresh", age: true,
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-keep": "^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Hours: 2}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "no_command_for_class",
			}},
		{name: "age target fresh excluded", age: true,
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-keep": "^1.0.0"}}`, "pnpm-workspace.yaml": "minimumReleaseAge: 1440\nminimumReleaseAgeExclude:\n  - zz-a\n"},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Hours: 2}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "no_command_for_class",
			}},
		{name: "age setting long", age: true,
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-keep": "^1.0.0"}}`, "pnpm-workspace.yaml": "minimumReleaseAge: 1440\nminimumReleaseAgeExclude:\n  - zz-b\n"},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Deps: map[string]string{"zz-new": "^1.0.0"}}}, "zz-new": {{Version: "1.0.0", Hours: 2}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "age unused other fresh", run: true, age: true,
			files:  files{"index.js": "require('zz-keep')\n", "package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-keep": "^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0", Hours: 2}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "both dev and optional",
			files:  files{"package.json": `{"name":"zz-app","version":"1.0.0","private":true,"devDependencies":{"zz-a":"1.0.0"},"optionalDependencies":{"zz-a":"1.0.0"},"dependencies":{"zz-keep":"^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "target requires its own name",
			files:  files{"package.json": `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "2.0.0", Deps: map[string]string{"zz-a": "^1.0.0"}}}},
			advise: rows{"zz-a": "<2.0.0"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "target depends back through an optional dependency",
			files:  files{"package.json": `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "2.0.0", Optional: map[string]string{"zz-compat": "^1.0.0"}}}, "zz-compat": {{Version: "1.0.0", Deps: map[string]string{"zz-a": "^1.0.0"}}}},
			advise: rows{"zz-a": "<2.0.0"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "manifest dropped the dependency after the install",
			files:  files{"package.json": `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}}`},
			edit:   files{"package.json": `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-keep":"^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "manifest changed another range after the install",
			files:  files{"package.json": `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-a":"1.0.0","zz-keep":"1.0.0"}}`},
			edit:   files{"package.json": `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "workspace file above the project",
			files:  files{"package.json": `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}}`},
			edit:   files{"../pnpm-workspace.yaml": "packages:\n  - 'zz-app'\n"},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "override with an alias brings a later holder",
			files:  files{"package.json": `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-a":"1.0.0","zz-host":"1.0.0"}}`, "pnpm-workspace.yaml": "overrides:\n  zz-x: npm:zz-a@^1.0.0\n"},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-host": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}, "zz-host": {{Version: "1.0.1", Deps: map[string]string{"zz-x": "^1.0.0"}}}, "zz-x": {{Version: "1.0.0"}}},
			advise: rows{"zz-a": "<1.0.1", "zz-host": "<1.0.1"},
			want: rows{
				"dependency zz-a":    "template_unverified",
				"dependency zz-host": "template_unverified",
			}},
		// Two peers ask for versions of zz-p that exclude each other, so one is locked
		// Outside its range. A random shape of this form moved zz-p for both on pnpm 11.
		{name: "peer locked outside its range",
			files:  files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-o":"1.0.0","zz-q":"1.0.0"}`)},
			first:  releases{"zz-a": {release("1.0.0")}, "zz-o": {release("1.0.0", "peer:zz-p", "~1.0.0")}, "zz-q": {release("1.0.0", "peer:zz-p", "1.1.0")}, "zz-p": {release("1.0.0"), release("1.1.0")}},
			later:  releases{"zz-a": {release("1.0.1")}, "zz-p": {release("1.0.1")}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// The shapes of review pass 2: peers that pnpm resolves again at any install, project files
		// That differ from the lockfile, and a workspace file with patterns and no member.
		{name: "packages peer higher copy elsewhere",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "packages/one/package.json": `{
  "name": "zz-one",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-o": "1.0.0"
  }
}
`, "packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-p": "1.1.0"
  }
}
`, "pnpm-lock.yaml": `lockfileVersion: '9.0'

settings:
  autoInstallPeers: true
  excludeLinksFromLockfile: false

importers:

  .:
    dependencies:
      zz-a:
        specifier: 1.0.0
        version: 1.0.0

  packages/one:
    dependencies:
      zz-o:
        specifier: 1.0.0
        version: 1.0.0(zz-p@1.0.0)

  packages/two:
    dependencies:
      zz-p:
        specifier: 1.1.0
        version: 1.1.0

packages:

  zz-a@1.0.0:
    resolution: {integrity: sha512-ottfoD6uKoelOT6aI3JgQZHFGqp78LQEzLcBoA9xM+o8tnJVqwfk7NEoB41CYdtd2PPE/9DIr/o7SsbZxn0lAA==}

  zz-o@1.0.0:
    resolution: {integrity: sha512-EPixl0vnUK+aDdNwiiUZZ2mbNT497O4yxZgkRoQItdl2kNMJV8AP9hFNTLyWwNHmWd1b/8sHza/Sf+o/aqJdLw==}
    peerDependencies:
      zz-p: ^1.0.0

  zz-p@1.0.0:
    resolution: {integrity: sha512-/FbGmbZ9EEKJIo+79Jmu0gNCsAqZ49N3tjEq6/xJIM4Y2XGgBz9/hH2Ao7b3yglZt1AGetwZaS9HxR2CFb33gA==}

  zz-p@1.1.0:
    resolution: {integrity: sha512-DiCRieEqRgt7xWUG2hUgDPx7Sq6NsdhTJgztKDI2RdLOk1TKuyQ/x+Y4+e3OtAyMbMbueWrDVJGJhz4EgxoqAA==}

snapshots:

  zz-a@1.0.0: {}

  zz-o@1.0.0(zz-p@1.0.0):
    dependencies:
      zz-p: 1.0.0

  zz-p@1.0.0: {}

  zz-p@1.1.0: {}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-o": {{Version: "1.0.0", Peers: map[string]string{"zz-p": "^1.0.0"}}}, "zz-p": {{Version: "1.0.0"}, {Version: "1.1.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "packages peer higher copy elsewhere removal", run: true,
			files: files{"index.js": `
`, "package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "packages/one/index.js": `require('zz-o')
`, "packages/one/package.json": `{
  "name": "zz-one",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-o": "1.0.0"
  }
}
`, "packages/two/index.js": `require('zz-p')
`, "packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-p": "1.1.0"
  }
}
`, "pnpm-lock.yaml": `lockfileVersion: '9.0'

settings:
  autoInstallPeers: true
  excludeLinksFromLockfile: false

importers:

  .:
    dependencies:
      zz-a:
        specifier: 1.0.0
        version: 1.0.0

  packages/one:
    dependencies:
      zz-o:
        specifier: 1.0.0
        version: 1.0.0(zz-p@1.0.0)

  packages/two:
    dependencies:
      zz-p:
        specifier: 1.1.0
        version: 1.1.0

packages:

  zz-a@1.0.0:
    resolution: {integrity: sha512-ottfoD6uKoelOT6aI3JgQZHFGqp78LQEzLcBoA9xM+o8tnJVqwfk7NEoB41CYdtd2PPE/9DIr/o7SsbZxn0lAA==}

  zz-o@1.0.0:
    resolution: {integrity: sha512-EPixl0vnUK+aDdNwiiUZZ2mbNT497O4yxZgkRoQItdl2kNMJV8AP9hFNTLyWwNHmWd1b/8sHza/Sf+o/aqJdLw==}
    peerDependencies:
      zz-p: ^1.0.0

  zz-p@1.0.0:
    resolution: {integrity: sha512-/FbGmbZ9EEKJIo+79Jmu0gNCsAqZ49N3tjEq6/xJIM4Y2XGgBz9/hH2Ao7b3yglZt1AGetwZaS9HxR2CFb33gA==}

  zz-p@1.1.0:
    resolution: {integrity: sha512-DiCRieEqRgt7xWUG2hUgDPx7Sq6NsdhTJgztKDI2RdLOk1TKuyQ/x+Y4+e3OtAyMbMbueWrDVJGJhz4EgxoqAA==}

snapshots:

  zz-a@1.0.0: {}

  zz-o@1.0.0(zz-p@1.0.0):
    dependencies:
      zz-p: 1.0.0

  zz-p@1.0.0: {}

  zz-p@1.1.0: {}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-o": {{Version: "1.0.0", Peers: map[string]string{"zz-p": "^1.0.0"}}}, "zz-p": {{Version: "1.0.0"}, {Version: "1.1.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "members own peer higher copy elsewhere",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "packages/one/package.json": `{
  "name": "zz-one",
  "version": "1.0.0",
  "private": true,
  "peerDependencies": {
    "zz-p": "*"
  }
}
`, "packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-p": "1.1.0"
  }
}
`, "pnpm-lock.yaml": `lockfileVersion: '9.0'

settings:
  autoInstallPeers: true
  excludeLinksFromLockfile: false

importers:

  .:
    dependencies:
      zz-a:
        specifier: 1.0.0
        version: 1.0.0

  packages/one:
    dependencies:
      zz-p:
        specifier: '*'
        version: 1.0.0

  packages/two:
    dependencies:
      zz-p:
        specifier: 1.1.0
        version: 1.1.0

packages:

  zz-a@1.0.0:
    resolution: {integrity: sha512-ottfoD6uKoelOT6aI3JgQZHFGqp78LQEzLcBoA9xM+o8tnJVqwfk7NEoB41CYdtd2PPE/9DIr/o7SsbZxn0lAA==}

  zz-p@1.0.0:
    resolution: {integrity: sha512-/FbGmbZ9EEKJIo+79Jmu0gNCsAqZ49N3tjEq6/xJIM4Y2XGgBz9/hH2Ao7b3yglZt1AGetwZaS9HxR2CFb33gA==}

  zz-p@1.1.0:
    resolution: {integrity: sha512-DiCRieEqRgt7xWUG2hUgDPx7Sq6NsdhTJgztKDI2RdLOk1TKuyQ/x+Y4+e3OtAyMbMbueWrDVJGJhz4EgxoqAA==}

snapshots:

  zz-a@1.0.0: {}

  zz-p@1.0.0: {}

  zz-p@1.1.0: {}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-p": {{Version: "1.0.0"}, {Version: "1.1.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "optpeer fresh of target",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0",
    "zz-o": "1.0.0"
  }
}
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-n": {{Version: "1.0.0"}}, "zz-o": {{Version: "1.0.0", Peers: map[string]string{"zz-n": "^1.0.0"}, OptionalPeers: []string{"zz-n"}}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Deps: map[string]string{"zz-n": "^1.0.0"}}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "optpeer fresh holder in another member",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-keep": "^1.0.0"
  }
}
`, "packages/one/package.json": `{
  "name": "zz-one",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-o": "1.0.0"
  }
}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-o": {{Version: "1.0.0", Peers: map[string]string{"zz-n": "^1.0.0"}, OptionalPeers: []string{"zz-n"}}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Deps: map[string]string{"zz-n": "^1.0.0"}}}, "zz-m": {{Version: "1.0.0"}}, "zz-n": {{Version: "1.0.0", Deps: map[string]string{"zz-m": "1.0.0"}}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "stale optional peer target drops child",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-keep": "^1.0.0"
  }
}
`, "packages/one/package.json": `{
  "name": "zz-one",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.1"
  }
}
`, "packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-o": "1.0.0"
  }
}
`, "pnpm-lock.yaml": `lockfileVersion: '9.0'

settings:
  autoInstallPeers: true
  excludeLinksFromLockfile: false

importers:

  .:
    dependencies:
      zz-keep:
        specifier: ^1.0.0
        version: 1.0.0

  packages/one:
    dependencies:
      zz-a:
        specifier: 1.0.1
        version: 1.0.1

  packages/two:
    dependencies:
      zz-o:
        specifier: 1.0.0
        version: 1.0.0

packages:

  zz-a@1.0.1:
    resolution: {integrity: sha512-tOOoXsyz9ukLK9wiVpy/FSiUo8hdk023+p/wtv8FqWpL8pB6BJc81mozPtLnM/jZqPJCXa2MydkE7Q24a/ifIw==}

  zz-keep@1.0.0:
    resolution: {integrity: sha512-gqnTAO9W1kwNPlBtC9ZGyEfsUzC9AOb1eKq/j+3UgjvoKmB13XQ/HE2X20lBt1wJPXojmG3Yem2bCLmRSYmznQ==}

  zz-m@1.0.0:
    resolution: {integrity: sha512-yCNp1K4hmzYgtwLxhc4QYtf07SidyIexoIUcMP0iGAmc5Znyim4+SLjx1ek6OeQ2JCHQZ6zsTWNCVQ47B2AtVw==}

  zz-n@1.0.0:
    resolution: {integrity: sha512-BiZ9wKzyNh0GdfC09/ldNlQJ8weypoYwFOuabA3p7ripJYkq8SrgvzJjF/3dvSWw/qXICohJFI5u1i0BU43SyA==}

  zz-o@1.0.0:
    resolution: {integrity: sha512-2DRuyZpRhJbNFTJblOyTUvcI11NTiASZdf3ThJT6U+6PLV9N0CaVnUCqVxqPc2lQOJ8l2BLtDqBEj4wwiyfrgA==}
    peerDependencies:
      zz-n: ^1.0.0
    peerDependenciesMeta:
      zz-n:
        optional: true

snapshots:

  zz-a@1.0.1:
    dependencies:
      zz-n: 1.0.0

  zz-keep@1.0.0: {}

  zz-m@1.0.0: {}

  zz-n@1.0.0:
    dependencies:
      zz-m: 1.0.0

  zz-o@1.0.0: {}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}, {Version: "1.0.1", Deps: map[string]string{"zz-n": "^1.0.0"}}}, "zz-keep": {{Version: "1.0.0"}}, "zz-m": {{Version: "1.0.0"}}, "zz-n": {{Version: "1.0.0", Deps: map[string]string{"zz-m": "1.0.0"}}}, "zz-o": {{Version: "1.0.0", Peers: map[string]string{"zz-n": "^1.0.0"}, OptionalPeers: []string{"zz-n"}}}},
			later:  releases{"zz-a": {{Version: "1.0.2"}}, "zz-n": {{Version: "1.0.1", Deps: map[string]string{"zz-m": "1.0.0"}}}},
			advise: rows{"zz-n": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "stale optional peer unrelated row",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "packages/one/package.json": `{
  "name": "zz-one",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.1"
  }
}
`, "packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-o": "1.0.0"
  }
}
`, "pnpm-lock.yaml": `lockfileVersion: '9.0'

settings:
  autoInstallPeers: true
  excludeLinksFromLockfile: false

importers:

  .:
    dependencies:
      zz-keep:
        specifier: ^1.0.0
        version: 1.0.0

  packages/one:
    dependencies:
      zz-a:
        specifier: 1.0.1
        version: 1.0.1

  packages/two:
    dependencies:
      zz-o:
        specifier: 1.0.0
        version: 1.0.0

packages:

  zz-a@1.0.1:
    resolution: {integrity: sha512-tOOoXsyz9ukLK9wiVpy/FSiUo8hdk023+p/wtv8FqWpL8pB6BJc81mozPtLnM/jZqPJCXa2MydkE7Q24a/ifIw==}

  zz-keep@1.0.0:
    resolution: {integrity: sha512-gqnTAO9W1kwNPlBtC9ZGyEfsUzC9AOb1eKq/j+3UgjvoKmB13XQ/HE2X20lBt1wJPXojmG3Yem2bCLmRSYmznQ==}

  zz-m@1.0.0:
    resolution: {integrity: sha512-yCNp1K4hmzYgtwLxhc4QYtf07SidyIexoIUcMP0iGAmc5Znyim4+SLjx1ek6OeQ2JCHQZ6zsTWNCVQ47B2AtVw==}

  zz-n@1.0.0:
    resolution: {integrity: sha512-BiZ9wKzyNh0GdfC09/ldNlQJ8weypoYwFOuabA3p7ripJYkq8SrgvzJjF/3dvSWw/qXICohJFI5u1i0BU43SyA==}

  zz-o@1.0.0:
    resolution: {integrity: sha512-2DRuyZpRhJbNFTJblOyTUvcI11NTiASZdf3ThJT6U+6PLV9N0CaVnUCqVxqPc2lQOJ8l2BLtDqBEj4wwiyfrgA==}
    peerDependencies:
      zz-n: ^1.0.0
    peerDependenciesMeta:
      zz-n:
        optional: true

snapshots:

  zz-a@1.0.1:
    dependencies:
      zz-n: 1.0.0

  zz-keep@1.0.0: {}

  zz-m@1.0.0: {}

  zz-n@1.0.0:
    dependencies:
      zz-m: 1.0.0

  zz-o@1.0.0: {}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}, {Version: "1.0.1", Deps: map[string]string{"zz-n": "^1.0.0"}}}, "zz-keep": {{Version: "1.0.0"}}, "zz-m": {{Version: "1.0.0"}}, "zz-n": {{Version: "1.0.0", Deps: map[string]string{"zz-m": "1.0.0"}}}, "zz-o": {{Version: "1.0.0", Peers: map[string]string{"zz-n": "^1.0.0"}, OptionalPeers: []string{"zz-n"}}}},
			later:  releases{"zz-keep": {{Version: "2.0.0"}}},
			advise: rows{"zz-keep": "<2.0.0"},
			want: rows{
				"dependency zz-keep": "template_unverified",
			}},
		{name: "drift override added",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0",
    "zz-u": "1.0.0"
  }
}
`},
			edit: files{"pnpm-workspace.yaml": `overrides:
  zz-x: 1.0.1
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-u": {{Version: "1.0.0", Deps: map[string]string{"zz-x": "^1.0.0"}}}, "zz-x": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}, "zz-x": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "drift override dropped",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0",
    "zz-u": "1.0.0"
  }
}
`, "pnpm-workspace.yaml": `overrides:
  zz-x: 1.0.0
`},
			edit: files{"pnpm-workspace.yaml": `allowBuilds:
  zz-x: true
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-u": {{Version: "1.0.0", Deps: map[string]string{"zz-x": "^1.1.0"}}}, "zz-x": {{Version: "1.0.0"}, {Version: "1.1.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "drift member added",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-keep": "^1.0.0"
  }
}
`, "packages/one/package.json": `{
  "name": "zz-one",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit: files{"packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-x": "^1.0.0"
  }
}
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}, "zz-x": {{Version: "1.0.0"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "drift member added root row",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "packages/one/package.json": `{
  "name": "zz-one",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-keep": "1.0.0"
  }
}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit: files{"packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-x": "^1.0.0",
    "zz-a": "1.0.0"
  }
}
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}, "zz-x": {{Version: "1.0.0"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "drift peer added",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`},
			edit: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  },
  "peerDependencies": {
    "zz-x": "^1.0.0"
  }
}
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}, "zz-x": {{Version: "1.0.0"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "drift peer range changed",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  },
  "peerDependencies": {
    "zz-x": "^1.0.0"
  }
}
`},
			edit: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  },
  "peerDependencies": {
    "zz-x": "^2.0.0"
  }
}
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-x": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}, "zz-x": {{Version: "2.0.0"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "drift member no longer matched",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-keep": "^1.0.0"
  }
}
`, "packages/one/package.json": `{
  "name": "zz-one",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit: files{"pnpm-workspace.yaml": `packages:
  - 'apps/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "drift scoped override added",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0",
    "zz-u": "1.0.0"
  }
}
`},
			edit: files{"pnpm-workspace.yaml": `overrides:
  zz-u>zz-x: 1.0.1
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-u": {{Version: "1.0.0", Deps: map[string]string{"zz-x": "^1.0.0"}}}, "zz-x": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}, "zz-x": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "workspace file two patterns no members",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
  - 'apps/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "two patterns with dot",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "pnpm-workspace.yaml": `packages:
  - '.'
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "workspace file one pattern no members",
			files: files{"package.json": `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-a":"1.0.0"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// The shapes of review pass 3: a peer that a release names only in peerDependenciesMeta, project
		// Files the capture did not compare with the lockfile, two rows that are each right alone, the
		// Empty section pnpm 11 deletes, and an optional dependency that had no matching version when
		// The lockfile was written (on pnpm 11 a later command installs it and a counted copy can stay).
		{name: "target has a peer only in peerDependenciesMeta",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-h": "1.0.0", "zz-keep": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-c": {{Version: "1.0.0"}}, "zz-h": {{Version: "1.0.0", Deps: map[string]string{"zz-c": "1.0.0"}}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-h": {{Version: "1.0.1", OptionalPeers: []string{"zz-c"}}}},
			advise: rows{"zz-c": "<9.0.0"},
			want: rows{
				"dependency zz-h": "template_unverified",
			}},
		{name: "new child has such a peer",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-h": "1.0.0", "zz-keep": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-c": {{Version: "1.0.0"}}, "zz-h": {{Version: "1.0.0", Deps: map[string]string{"zz-c": "1.0.0"}}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-h": {{Version: "1.0.1", Deps: map[string]string{"zz-n": "1.0.0"}}}, "zz-n": {{Version: "1.0.0", OptionalPeers: []string{"zz-c"}}}},
			advise: rows{"zz-c": "<9.0.0"},
			want: rows{
				"dependency zz-h": "template_unverified",
			}},
		{name: "another row in another member has such a peer",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-h": "1.0.0"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-c": {{Version: "1.0.0"}}, "zz-h": {{Version: "1.0.0", Deps: map[string]string{"zz-c": "1.0.0"}}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", OptionalPeers: []string{"zz-c"}}}, "zz-h": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1", "zz-c": "<9.0.0"},
			want: rows{
				"dependency zz-a":                 "template_unverified",
				"dependency zz-h in packages/one": "template_unverified",
			}},
		{name: "member with package.yaml declares the copy",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit: files{"packages/two/package.yaml": `name: zz-two
version: 1.0.0
dependencies:
  zz-a: ^1.0.0
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "member with package.json5",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit:   files{"packages/two/package.json5": `{name:'zz-two',version:'1.0.0',dependencies:{'zz-keep':'^1.0.0'}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "injected added",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/two/package.json": `{"name": "zz-two", "version": "1.0.0", "private": true, "dependencies": {"zz-one": "workspace:*"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit:   files{"packages/two/package.json": `{"name": "zz-two", "version": "1.0.0", "private": true, "dependencies": {"zz-one": "workspace:*"}, "dependenciesMeta": {"zz-one": {"injected": true}}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":   "template_unverified",
				"dependency zz-one in packages/two": "no_command_for_class",
			}},
		{name: "publish directory added",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/two/package.json": `{"name": "zz-two", "version": "1.0.0", "private": true, "dependencies": {"zz-one": "workspace:*"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit:   files{"packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}, "publishConfig": {"directory": "dist", "linkDirectory": true}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":   "template_unverified",
				"dependency zz-one in packages/two": "no_command_for_class",
			}},
		{name: "member renamed",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/two/package.json": `{"name": "zz-two", "version": "1.0.0", "private": true, "dependencies": {"zz-one": "workspace:*"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit:   files{"packages/one/package.json": `{"name": "zz-uno", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":   "template_unverified",
				"dependency zz-one in packages/two": "no_command_for_class",
			}},
		{name: "member version raised",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/two/package.json": `{"name": "zz-two", "version": "1.0.0", "private": true, "dependencies": {"zz-one": "workspace:^1.0.0"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit:   files{"packages/one/package.json": `{"name": "zz-one", "version": "2.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":   "template_unverified",
				"dependency zz-one in packages/two": "no_command_for_class",
			}},
		{name: "lockfile range under an override pnpm 11",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-ab": "~1.0.0", "@zz-a/b": "1.0.0"}}`, "pnpm-workspace.yaml": `overrides:
  'zz1': ^1.0.0
`},
			first:  releases{"@zz-a/b": {{Version: "1.0.0"}}, "@zz/a": {{Version: "1.0.0"}}, "zz-a": {{Version: "1.0.0"}, {Version: "1.2.0-rc.1"}}, "zz-a_b": {{Version: "1.0.0", Deps: map[string]string{"@zz/a": "^1.0.0", "zz-a": "^1.0.0", "zz-ab": "*", "zz.a": "~1.0.0"}}}, "zz-ab": {{Version: "1.0.0"}}, "zz.a": {{Version: "1.0.0", Deps: map[string]string{"@zz/a": "~1.0.0", "zz-ab": "~1.0.0"}}}, "zz1": {{Version: "1.0.0", Deps: map[string]string{"@zz/a": "^1.0.0"}}}},
			mid:    releases{"zz-ab": {{Version: "1.1.1", Deps: map[string]string{"zz-new-x": "^1.0.0"}, Deprecated: "old"}}, "zz-n": {{Version: "1.0.1"}}, "zz-new-x": {{Version: "1.0.0", Scripts: map[string]string{"postinstall": "touch \"$INIT_CWD/zz-script-ran\""}}}, "zz.a": {{Version: "1.0.1", Deps: map[string]string{"@zz-a/b": "1.0.0"}, Optional: map[string]string{"zz-n": "^1.0.1"}}}, "zz1": {{Version: "1.1.1", Optional: map[string]string{"zz-new-x": "~1.0.0"}}}},
			steps:  []string{"pnpm add --ignore-scripts 'zz1@1.1.1'"},
			later:  releases{"@zz-a/b": {{Version: "1.0.1"}, {Version: "1.1.1"}, {Version: "2.0.0", Deps: map[string]string{"zz-n": "1.x", "zz-new-x": "1.0.0"}}, {Version: "2.0.1", Deps: map[string]string{"zz-new-x": "^1.0.0"}, Optional: map[string]string{"zz-a": "2.0.1"}, Deprecated: "old"}}, "@zz/a": {{Version: "1.3.0-rc.1", Deps: map[string]string{"zz-new-x": "^1.0.0"}}, {Version: "2.0.0", Deps: map[string]string{"zz-new-x": "^1.0.0 || ^9.0.0", "zz1": "2.0.0"}, Optional: map[string]string{"zz-a": "^1.2.0-rc.1"}}, {Version: "2.0.1", Deps: map[string]string{"zz-new-x": "~1.0.0"}, Optional: map[string]string{"zz-a": "1.2.0-rc.1"}}}, "zz-a": {{Version: "2.0.1"}}, "zz-a_b": {{Version: "1.0.1", Deps: map[string]string{"@zz-a/b": "~1.1.1", "@zz/a": "^1.3.0-rc.1", "zz-a": "1.2.0-rc.1", "zz-new-x": "^1.0.0", "zz1": "^1.0.0"}}, {Version: "1.1.1", Deps: map[string]string{"zz-ab": "^1.0.0", "zz-n": "~1.0.1", "zz-new-x": "1.0.0", "zz1": "1.x"}, Optional: map[string]string{"@zz-a/b": "~1.1.1"}}, {Version: "2.0.1", Deps: map[string]string{"zz-new-x": "*", "zz.a": ">=1.1.1"}, Optional: map[string]string{"zz1": "2.0.1"}}}, "zz-ab": {}, "zz.a": {{Version: "1.1.1", Deps: map[string]string{"zz-n": "1.x", "zz1": "~1.0.0"}}, {Version: "2.0.0", Deps: map[string]string{"zz-a": "1.2.0-rc.1", "zz-n": "~1.0.1"}, Optional: map[string]string{"zz-ab": "^1.1.1"}}}, "zz1": {{Version: "2.0.0", Deps: map[string]string{"zz-new-x": "1.0.0"}}, {Version: "2.0.1", Deps: map[string]string{"zz-a": "1.2.0-rc.1", "zz-new-x": "~1.0.0"}}}},
			advise: rows{"@zz-a/b": "<1.0.1"},
			want: rows{
				"dependency @zz-a/b": "template_unverified",
			}},
		{name: "release age policy raised", age: true,
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0", "zz-a": "1.0.0", "zz-y": "^1.0.0"}}`, "pnpm-workspace.yaml": `minimumReleaseAge: 0
`},
			edit: files{"pnpm-workspace.yaml": `minimumReleaseAge: 1440
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-y": {{Version: "1.0.0", Hours: 2}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "two rows move a peer",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-b": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-b": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Deps: map[string]string{"zz-m": "1.0.0"}}}, "zz-b": {{Version: "1.0.1", Deps: map[string]string{"zz-n": "1.0.0"}}}, "zz-m": {{Version: "1.0.0", Peers: map[string]string{"zz-n": "^1.0.0"}}}, "zz-n": {{Version: "1.0.0"}, {Version: "1.1.0"}}},
			advise: rows{"zz-a": "<1.0.1", "zz-b": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
				"dependency zz-b": "template_unverified",
			}},
		{name: "two rows move a peer up",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-b": "1.0.0", "zz-keep": "^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-b": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Deps: map[string]string{"zz-m": "1.0.0"}}}, "zz-b": {{Version: "1.0.1", Deps: map[string]string{"zz-n": "1.1.0"}}}, "zz-m": {{Version: "1.0.0", Peers: map[string]string{"zz-n": "^1.0.0"}}}, "zz-n": {{Version: "1.0.0"}, {Version: "1.1.0", Deprecated: "x"}}},
			advise: rows{"zz-a": "<1.0.1", "zz-b": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
				"dependency zz-b": "template_unverified",
			}},
		{name: "two rows link an optional peer",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-b": "1.0.0", "zz-keep": "^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-b": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Peers: map[string]string{"zz-n": "^1.0.0"}, OptionalPeers: []string{"zz-n"}}}, "zz-b": {{Version: "1.0.1", Deps: map[string]string{"zz-n": "1.0.0"}}}, "zz-n": {{Version: "1.0.0"}, {Version: "1.1.0"}}},
			advise: rows{"zz-a": "<1.0.1", "zz-b": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
				"dependency zz-b": "template_unverified",
			}},
		{name: "empty section",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0", "zz-a": "1.0.0"}, "devDependencies": {}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "the counted copy stays on pnpm 11",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-u": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-u": {{Version: "1.0.0", Optional: map[string]string{"zz-o": "^2.0.0"}}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}, "zz-o": {{Version: "2.0.0", Deps: map[string]string{"zz-a": "1.0.0"}}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "correct command the check rejects", run: true,
			files: files{"index.js": `require('@zz/a-b')
require('zz1')
require('zz-a_b')
require('zz-ab')
1
`, "package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"@zz/a-b": "~1.0.0", "zz1": "1.0.0"}, "optionalDependencies": {"zz-a_b": "~1.0.0", "zz-ab": "^1.0.0"}}`},
			first:  releases{"@zz/a-b": {{Version: "1.0.0"}}, "zz-a_b": {{Version: "1.0.0"}}, "zz-ab": {{Version: "1.0.0"}}, "zz1": {{Version: "1.0.0"}}},
			later:  releases{"@zz/a-b": {{Version: "1.0.1", Deps: map[string]string{"zz-new-x": "~2.0.0"}}, {Version: "1.0.2", Deps: map[string]string{"zz-n": "^1.0.0"}, Optional: map[string]string{"zz-new": "^1.0.1"}}, {Version: "1.1.1", Deps: map[string]string{"zz-ab": "1.0.0", "zz-n": "2.0.0", "zz-new-x": "^2.0.0"}}}, "zz-a_b": {}, "zz-ab": {{Version: "1.0.1", Deps: map[string]string{"zz-new-x": "^1.0.1"}, Optional: map[string]string{"zz-n": "^1.0.0 || ^9.0.0"}}, {Version: "1.1.1", Deps: map[string]string{"zz-n": "2.x", "zz1": "^1.0.0"}, Optional: map[string]string{"zz-new": "1.0.1", "zz-new-x": "2.0.0"}}, {Version: "2.0.0", Deps: map[string]string{"zz-new": "^2.0.0"}}}, "zz-n": {{Version: "1.0.0", Deps: map[string]string{"zz-a_b": "*"}}, {Version: "1.1.0"}, {Version: "2.0.0", Deps: map[string]string{"zz1": "2.0.1"}}}, "zz-new": {{Version: "1.0.0"}, {Version: "1.0.1", Deps: map[string]string{"zz-new-x": "^2.0.0"}}, {Version: "2.0.0", Optional: map[string]string{"zz-n": "~2.0.0"}}}, "zz-new-x": {{Version: "1.0.1", Deps: map[string]string{"@zz/a-b": "*"}}, {Version: "2.0.0"}}, "zz1": {{Version: "1.0.1", Deps: map[string]string{"zz-n": ">=1.0.0", "zz-new-x": "1.0.1"}}, {Version: "2.0.0", Deps: map[string]string{"@zz/a-b": "^1.0.0 || ^9.0.0", "zz-new": "2.x"}, Optional: map[string]string{"zz-ab": "^1.0.0"}}, {Version: "2.0.1", Deps: map[string]string{"@zz/a-b": "1.x", "zz-n": "1.0.0", "zz-new-x": "^1.0.1"}}}},
			advise: rows{"@zz/a-b": "<1.0.2", "zz-a_b": "<2.0.0", "zz-ab": "<2.0.0", "zz1": "<1.0.2"},
			want: rows{
				"dependency @zz/a-b": "no_command_for_class",
				"dependency zz-a_b":  "no_command_for_class",
				"dependency zz-ab":   "no_command_for_class",
				"dependency zz1":     "no_command_for_class",
			}},
		{name: "single unused", run: true,
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), "index.js": "require('zz-keep')\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
	}
}

// randomShapes makes project shapes from a seed, when ZAZZLES_PNPM_CHECK_RANDOM is "seed:count":
// seven packages in layers that depend, optionally depend and peer on one another with exact,
// caret and tilde ranges, newer releases with other requirements, one to three manifests that
// declare some of them in any section, three advisories, in some projects an override, and for
// some a lockfile with a history: an add or update between two waves of releases. Some optional
// peers are named only in peerDependenciesMeta, and some later releases require a package that
// did not exist at the first install. Their rows are checked and logged like a trial
// shape's. A review of this check found most of its cases this way.
func randomShapes(t *testing.T) []pnpmShape {
	var seed uint64
	var count int
	if n, _ := fmt.Sscanf(os.Getenv("ZAZZLES_PNPM_CHECK_RANDOM"), "%d:%d", &seed, &count); n != 2 {
		return nil
	}
	random := rand.New(rand.NewPCG(seed, seed))
	pick := func(list []string) string { return list[random.IntN(len(list))] }
	ranged := func(version string) string {
		return pick([]string{version, "^" + version, "~" + version, "^" + version[:1] + ".0.0"})
	}
	var out []pnpmShape
	for i := range count {
		const packages = 7
		names := make([]string, packages)
		for k := range names {
			names[k] = fmt.Sprintf("zz-p%d", k)
		}
		versions := map[string][]string{}
		// A release requires only packages of a later layer, so nothing is circular.
		build := func(k int, version string, pool map[string][]string, last int) registrystub.Release {
			r := registrystub.Release{Version: version}
			for j := k + 1; j < packages; j++ {
				if random.Float64() >= 0.28 {
					continue
				}
				known := pool[names[j]]
				if len(known) > last {
					known = known[len(known)-last:]
				}
				into := &r.Deps
				switch at := random.Float64(); {
				case at < 0.22:
					into = &r.Peers
				case at < 0.3:
					into = &r.Optional
				}
				if *into == nil {
					*into = map[string]string{}
				}
				(*into)[names[j]] = ranged(pick(known))
				if into == &r.Peers && random.Float64() < 0.4 {
					r.OptionalPeers = append(r.OptionalPeers, names[j])
					// Some optional peers are named only in peerDependenciesMeta.
					if random.Float64() < 0.3 {
						delete(r.Peers, names[j])
					}
				}
			}
			return r
		}
		first, later := releases{}, releases{}
		for k := packages - 1; k >= 0; k-- {
			list := []string{"1.0.0"}
			if random.Float64() < 0.4 {
				list = append(list, "1.1.0")
			}
			versions[names[k]] = list
			for _, version := range list {
				first[names[k]] = append(first[names[k]], build(k, version, versions, packages))
			}
		}
		all := map[string][]string{}
		for name, list := range versions {
			all[name] = slices.Clone(list)
		}
		for k := packages - 1; k >= 0; k-- {
			for _, version := range []string{"1.0.1", "1.1.1", "2.0.0"} {
				if random.Float64() < 0.6 {
					all[names[k]] = append(all[names[k]], version)
					r := build(k, version, all, 3)
					// Some later releases require a package that did not exist at the first install.
					if random.Float64() < 0.12 {
						if r.Deps == nil {
							r.Deps = map[string]string{}
						}
						r.Deps["zz-late"] = "^1.0.0"
					}
					later[names[k]] = append(later[names[k]], r)
				}
			}
		}
		later["zz-late"] = []registrystub.Release{{Version: "1.0.0"}, {Version: "1.0.1"}}
		manifest := func(name, link string) string {
			sections := map[string]map[string]string{}
			for _, at := range random.Perm(packages)[:1+random.IntN(3)] {
				section := pick([]string{"dependencies", "dependencies", "devDependencies", "optionalDependencies"})
				if sections[section] == nil {
					sections[section] = map[string]string{}
				}
				sections[section][names[at]] = ranged(pick(versions[names[at]]))
			}
			if link != "" {
				if sections["dependencies"] == nil {
					sections["dependencies"] = map[string]string{}
				}
				sections["dependencies"][link] = "workspace:*"
			}
			fields := map[string]any{"name": name, "version": "1.0.0", "private": true}
			for section, entries := range sections {
				fields[section] = entries
			}
			data, _ := json.Marshal(fields)
			return string(data)
		}
		shape := pnpmShape{name: fmt.Sprintf("random %d %d", seed, i), files: files{"package.json": manifest("zz-app", "")}, first: first, later: later,
			advise: rows{}, trial: true}
		if random.Float64() < 0.6 {
			shape.files["pnpm-workspace.yaml"] = workspaceFile
			shape.files["packages/one/package.json"] = manifest("zz-one", "")
			if random.Float64() < 0.7 {
				link := ""
				if random.Float64() < 0.4 {
					link = "zz-one"
				}
				shape.files["packages/two/package.json"] = manifest("zz-two", link)
			}
		}
		for _, at := range random.Perm(packages)[:3] {
			shape.advise[names[at]] = pick([]string{"<1.0.1", "<1.1.1", "<2.0.0", "<1.1.0"})
		}
		// Some lockfiles have a history: part of the newer releases appear first, and the project
		// Adds or updates a package before the rest appear.
		if random.Float64() < 0.4 {
			shape.mid = releases{}
			for _, name := range names {
				if list := later[name]; len(list) > 0 && random.Float64() < 0.5 {
					shape.mid[name], later[name] = list[:1], list[1:]
				}
			}
			workspace := shape.files["pnpm-workspace.yaml"] != ""
			for range 1 + random.IntN(2) {
				name := pick(names)
				known := slices.Clone(versions[name])
				for _, r := range shape.mid[name] {
					known = append(known, r.Version)
				}
				switch {
				case random.Float64() < 0.3 && workspace:
					shape.steps = append(shape.steps, "pnpm update --ignore-scripts -r "+name)
				case random.Float64() < 0.3:
					shape.steps = append(shape.steps, "pnpm update --ignore-scripts "+name)
				case workspace:
					shape.steps = append(shape.steps, "pnpm add --ignore-scripts -w '"+name+"@"+pick([]string{"", "^"})+pick(known)+"'")
				default:
					shape.steps = append(shape.steps, "pnpm add --ignore-scripts '"+name+"@"+pick([]string{"", "^"})+pick(known)+"'")
				}
			}
		}
		// Some projects override one package to a version that exists from the start.
		if random.Float64() < 0.15 {
			name := pick(names)
			shape.files["pnpm-workspace.yaml"] += "overrides:\n  " + name + ": " + pick(versions[name]) + "\n"
		}
		out = append(out, shape)
	}
	return out
}
