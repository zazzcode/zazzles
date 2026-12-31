package digest

import (
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// reasonForcedCopy is the reason of the doubt that every version forced with npm has. npm's result depends on its whole
// tree: it can leave an old copy where it stands and report success.
const reasonForcedCopy = "forced_copy_can_stay"

const checkCommand = "npm query "

// splitCheck parts the commands of a forced version from the check behind them, "" when there is none.
func splitCheck(commands []string) (work []string, check string) {
	if last := len(commands) - 1; last >= 0 && strings.HasPrefix(commands[last], checkCommand) {
		return commands[:last], commands[last]
	}
	return commands, ""
}

// checksText gives the checks of all packages of a set, which stand in no command list of the set itself.
func checksText(r Record, v view) string {
	var checks []string
	for _, m := range commandedMembers(r, v) {
		if _, check := splitCheck(m.Action.Commands); check != "" {
			checks = append(checks, span(check))
		}
	}
	if len(checks) == 0 {
		return ""
	}
	return "Check after the install: " + strings.Join(checks, ", ") + ". A check lists every copy at a version that Audit does not know to be good. " +
		"Such a copy can also be a newer one that no advisory names. Remove the entry of a listed copy from the lockfile, run the install again and repeat the check. " +
		"A copy that is still listed counts as open until the next audit."
}

// overrideCheck is the command that follows a forced version. It reads the lockfile alone, lists each copy of the package
// at a version that Audit does not know to be good, and fails when there is one. Good are the versions that a row moves a
// copy to, and those of today that Audit found clear and that this row does not replace. The ranges of the libraries are no
// measure: a new release of a library can ask for another affected version, and then every range fits.
func (b *projectBuilder) overrideCheck(m *row, moved map[string][]placedMove) string {
	good := map[string]bool{}
	for _, c := range b.copies.Copies {
		if c.Name == m.name && c.Status == "clear" {
			good[c.Version] = true
		}
	}
	for location := range b.installed(m.name) {
		for _, p := range moved[location] {
			good[p.to] = true
		}
	}
	for _, mv := range m.moves {
		delete(good, mv.from)
	}
	selector := `[name="` + m.name + `"]`
	for _, version := range slices.SortedFunc(maps.Keys(good), b.compare) {
		if validVersion(version) {
			selector += `:not([version="` + version + `"])`
		}
	}
	return checkCommand + "'" + selector + "' --package-lock-only --expect-results=false"
}

// peerOverwrites says whether the project's own manifest has a name in dependencies and with another range in
// peerDependencies. Any npm pkg set writes the peer range over the other, which can move a package that no row names.
func (b *projectBuilder) peerOverwrites() bool {
	return slices.ContainsFunc(b.graph.Followed, func(f facts.Edge) bool {
		return f.Kind == "peer" && b.ofRoot(f) && slices.ContainsFunc(b.graph.Edges, func(e facts.Edge) bool {
			return e.From == "" && e.Manifest == f.Manifest && e.Name == f.Name && e.Range != f.Range
		})
	})
}
