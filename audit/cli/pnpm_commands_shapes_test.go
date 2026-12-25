//go:build pmintegration

package cli

import (
	"slices"
	"strings"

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
		if name, peer := strings.CutPrefix(deps[i], "peer:"); peer {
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
// row of every shape has a reason. Where a shape has a note, it says what the template's command
// did in it when a rule still printed one: right on both pnpm versions, or wrong on pnpm 11, on
// pnpm 12 or on both. The shapes of the three review passes have one note per group. A rule that
// prints pnpm commands again has to get every one of these right, and the random shapes too.
func pnpmShapes() []pnpmShape {
	return slices.Concat(
		pnpmDeclarationShapes(),
		pnpmParentAndPeerShapes(),
		pnpmWorkspaceShapes(),
		pnpmProjectSettingsShapes(),
		pnpmWorkspaceDependencyShapes(),
		pnpmUpgradeAndRemovalShapes(),
		pnpmPinnedVersionAndBuildShapes(),
		pnpmSharedDependencyShapes(),

		// The shapes of review pass 1, each a form in which a printed command did something other than
		// its row says, and shapes beside them that are right.
		pnpmReplacementShapes(),
		pnpmReleaseAgeShapes(),
		pnpmDeclarationAndLockfileShapes(),

		// The shapes of review pass 2: peers that pnpm resolves again at any install, project files
		// that differ from the lockfile, and a workspace file with patterns and no member.
		pnpmPeerResolutionShapes(),
		pnpmOptionalPeerShapes(),
		pnpmLockfileDriftShapes(),
		pnpmWorkspacePatternShapes(),

		// The shapes of review pass 3: a peer that a release names only in peerDependenciesMeta, project
		// files the capture did not compare with the lockfile, two rows that are each right alone, the
		// empty section pnpm 11 deletes, and an optional dependency that had no matching version when
		// the lockfile was written (on pnpm 11 a later command installs it and a counted copy can stay).
		pnpmPeerMetadataShapes(),
		pnpmProjectEditShapes(),
		pnpmRowInteractionAndRemovalShapes(),
	)
}
