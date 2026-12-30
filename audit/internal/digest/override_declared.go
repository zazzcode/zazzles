package digest

import (
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// Declaration is the project's own declaration of a package that a row forces. The package manager refuses to force a
// version on copies that the declaration covers, so the row's commands raise it. Covers lists the versions that are forced
// and that it covers. After is empty when no command writes it, for example because
// Audit has no text that covers none of them.
type Declaration struct {
	Section string   `json:"section"`
	Before  string   `json:"before,omitempty"`
	After   string   `json:"after,omitempty"`
	Covers  []string `json:"covers"`
}

// Version is the one that the declaration then begins at.
func (d Declaration) Version() string { return strings.TrimLeft(d.After, "^~") }

// OwnMove is a move of a copy that a manifest of the project declares, so of a dependency of the project itself.
type OwnMove struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Change string `json:"change"`
}

// ownMoves lists the moves of an override that are also moves of the project's own dependency.
func (b *projectBuilder) ownMoves(m *row) []OwnMove {
	if m.set != setOverride {
		return nil
	}
	var out []OwnMove
	for location, mv := range m.moves {
		if own := (OwnMove{mv.from, mv.to, b.changeSize(mv.from, mv.to)}); b.declared(location) && !slices.Contains(out, own) {
			out = append(out, own)
		}
	}
	slices.SortFunc(out, func(x, y OwnMove) int { return b.compare(x.From, y.From) })
	return out
}

// declarationInTheWay gives the declaration that an override has to write too, nil when none is in its way.
//
// Only npm refuses. pnpm and Yarn apply the entry to the declaration as well. npm asks the project's own manifest and none
// of a workspace member.
func (b *projectBuilder) declarationInTheWay(m *row, targets map[string]string, moved map[string][]placedMove) *Declaration {
	edges := slices.Concat(b.graph.Followed, b.graph.Edges) // for a name in several sections, npm asks the line that it follows
	i := slices.IndexFunc(edges, func(e facts.Edge) bool { return e.Name == m.name && b.ofRoot(e) })
	if i < 0 {
		return nil
	}
	e := edges[i]
	// The row of the dependency writes the line that the edges keep, which is not the one that npm follows for a name in
	// several sections.
	if r := b.deps[DependencyID(b.eco(), ManifestPath(b.eco(), b.dir(), e.Manifest), e.Name)]; r != nil && (r.removed || r.own != nil) && i >= len(b.graph.Followed) {
		return nil
	}
	covered := func(declared string) (out []string) {
		for _, from := range slices.SortedFunc(maps.Keys(targets), b.compare) {
			if b.covers(e.Name, declared, from) {
				out = append(out, from)
			}
		}
		return out
	}
	d := &Declaration{Section: sectionOf(b.eco(), e.Kind), Before: e.Range, Covers: covered(e.Range)}
	if len(d.Covers) == 0 {
		return nil
	}
	version := b.versionAt(e.To)
	for _, p := range moved[e.To] {
		version = b.higherOf(version, p.to)
	}
	// Users of the package install beside its peer range, so Audit does not narrow one.
	if after := raised(e.Range, version); after != "" && e.Kind != "peer" && validVersion(version) && len(covered(after)) == 0 {
		d.After = after
	}
	return d
}

// ofRoot says whether an edge is a declaration of the project's own manifest and not of a workspace member.
func (b *projectBuilder) ofRoot(e facts.Edge) bool {
	return e.From == "" && memberDir(b.dir(), ManifestPath(b.eco(), b.dir(), e.Manifest)) == ""
}

// covers says whether a declaration holds a version. A text that is no range, such as a tag or an address, counts as one
// that holds every version, as it does for npm.
func (b *projectBuilder) covers(name, declared, version string) bool {
	_, constraint := facts.SelectorRange(name, declared)
	if constraint == "" || b.policy.Match == nil {
		return true
	}
	matches, understood := b.policy.Match(version, constraint)
	return matches || !understood
}

// raised writes a declaration anew so that it begins at a version, in the form that it has: one version, a caret or a tilde.
// It is empty for any other form. With an open upper end, npm moves the project's own copy to the forced version too, also
// across a major version.
func raised(declared, version string) string {
	declared = strings.TrimSpace(declared)
	if exactPin(declared) {
		return version
	}
	for _, operator := range []string{"^", "~"} {
		if from, found := strings.CutPrefix(declared, operator); found && !strings.ContainsAny(strings.TrimSpace(from), " <>=|") {
			return operator + version
		}
	}
	return ""
}

// declareCommands adds the declaration to the commands of an override. It comes before the entry that forces the version,
// and the install follows both. Where the row also moves the project's own copy, npm would take the newest release that the
// new range holds. So the declaration first names the one version, and its range follows the install. The entry is there
// at that install, so that a library which shared the copy does not get another release.
func (b *projectBuilder) declareCommands(m *row, commands []string) []string {
	write := func(text string) string {
		return "npm pkg set '" + m.declaration.Section + "[" + m.name + "]=" + text + "'"
	}
	after, version := m.declaration.After, m.declaration.Version()
	if len(b.ownMoves(m)) == 0 || after == version {
		return slices.Insert(commands, 0, write(after))
	}
	return slices.Concat([]string{write(version)}, commands, []string{write(after), commands[len(commands)-1]})
}
