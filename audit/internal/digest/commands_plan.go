package digest

import (
	"maps"
	"slices"
)

// placedMove is a location an earlier row moves, the row's position and the target.
type placedMove struct {
	position int
	to       string
}

// assignCommands decides each package and set row's commands once every row's position is
// known. An override member writes the installed versions into its keys when that
// template is confirmed; otherwise a flat key only when it is safe. A member command that
// would change a copy an earlier row moves to another version is withheld. A check follows npm's
// commands of a package, and the set leaves the checks to its packages.
func (b *projectBuilder) assignCommands() {
	cc := b.commandContext()
	moved := b.placedMoves()
	for _, set := range []string{setRefresh, setParent, setOverride} {
		s := b.sets[set]
		if s == nil {
			continue
		}
		var names []string
		var commands []string
		closing := ""
		guard := ""
		if set == setOverride {
			guard = cc.overrideGroupGuard(memberNames(s))
		}
		for _, m := range s.members {
			if set == setOverride {
				if guard != "" {
					m.commands, m.commandReason = nil, guard
					continue
				}
				m.commands, m.commandReason = b.overrideMember(cc, m, s.position, moved)
				if len(m.commands) > 0 {
					commands = append(commands, m.commands[:len(m.commands)-1]...)
					closing = m.commands[len(m.commands)-1]
				}
				if len(m.commands) > 0 && cc.tool == "npm" { // the check is npm's own
					m.commands = append(m.commands, b.overrideCheck(m, moved))
					doubt := Doubt{Package: m.name, Reason: reasonForcedCopy}
					doubt.Check = doubt.text(m.name)
					m.doubt(doubt)
					s.doubt(doubt)
				}
				continue
			}
			m.commands, m.commandReason = cc.refreshCommand([]string{m.name})
			if len(m.commands) > 0 {
				names = append(names, m.name)
			}
		}
		switch {
		case set == setOverride && len(commands) > 0:
			s.commands = append(commands, closing)
		case set != setOverride && len(names) > 0:
			s.commands, s.commandReason = cc.refreshCommand(names)
		default:
			s.commandReason = s.members[0].commandReason
		}
	}
}

func memberNames(s *row) []string {
	var out []string
	for _, m := range s.members {
		out = append(out, m.name)
	}
	return out
}

// placedMoves maps each location a row moves to the rows that move it.
func (b *projectBuilder) placedMoves() map[string][]placedMove {
	out := map[string][]placedMove{}
	for _, s := range b.sets {
		for _, m := range s.members {
			for location, mv := range m.moves {
				out[location] = append(out[location], placedMove{s.position, mv.to})
			}
		}
	}
	for _, r := range b.deps {
		if r.own != nil {
			out[r.subject.location] = append(out[r.subject.location], placedMove{r.position, r.own.target})
		}
	}
	return out
}

// installed maps each installed location of a package name to its version.
func (b *projectBuilder) installed(name string) map[string]string {
	out := map[string]string{}
	if b.graph != nil {
		for location, n := range b.graph.Nodes {
			if n.Name == name {
				out[location] = n.Version
			}
		}
	}
	if b.copies != nil {
		for _, c := range b.copies.Copies {
			if c.Name == name {
				out[c.Location] = c.Version
			}
		}
	}
	return out
}

func (b *projectBuilder) overrideMember(cc commandContext, m *row, position int, moved map[string][]placedMove) ([]string, string) {
	if !cc.implemented() {
		return nil, commandNotImpl
	}
	targets := map[string]string{}
	for _, mv := range m.moves {
		if to, seen := targets[mv.from]; seen && to != mv.to {
			return nil, commandUnverified
		}
		targets[mv.from] = mv.to
	}
	installed := b.installed(m.name)
	conflicts := func(version, to string) bool {
		for location, at := range installed {
			if version != "" && at != version {
				continue
			}
			for _, p := range moved[location] {
				if p.position < position && p.to != to {
					return true
				}
			}
		}
		return false
	}
	// Yarn matches a resolutions key against the declared range, not the installed version, so
	// it has no version-scoped key.
	if cc.tool != "yarn" && cc.confirmations.allows(cc.tool, cc.version, TemplateOverrideScoped) {
		var keys []OverrideMove
		for _, from := range slices.SortedFunc(maps.Keys(targets), b.compare) {
			if conflicts(from, targets[from]) {
				b.withheld++
				return nil, commandConflict
			}
			// One entry for all old versions with one target. A library's range can hold two of them, and only the first entry
			// that fits the range counts.
			if i := slices.IndexFunc(keys, func(k OverrideMove) bool { return k.To == targets[from] }); i >= 0 {
				keys[i].From += " || " + from
				continue
			}
			keys = append(keys, OverrideMove{Name: m.name, From: from, To: targets[from]})
		}
		commands, reason := cc.scopedOverrideCommands(keys)
		if reason != "" || cc.tool != "npm" || b.graph == nil {
			return commands, reason
		}
		if b.peerOverwrites() {
			return nil, commandUnverified
		}
		m.declaration = b.declarationInTheWay(m, targets, moved)
		switch {
		case m.declaration == nil:
			return commands, ""
		case m.declaration.After == "":
			return nil, CommandDeclared
		}
		return b.declareCommands(m, commands), ""
	}
	to := uniformTarget(m)
	if to == "" || !cc.confirmations.allows(cc.tool, cc.version, TemplateOverride) {
		return nil, commandUnverified
	}
	for location := range installed {
		if _, member := m.moves[location]; !member {
			return nil, commandUnverified
		}
	}
	for _, p := range b.packages {
		if p != m && p.name == m.name {
			return nil, commandUnverified
		}
	}
	for _, r := range b.deps {
		if r.own != nil && r.subject.name == m.name {
			return nil, commandUnverified
		}
	}
	if conflicts("", to) {
		b.withheld++
		return nil, commandConflict
	}
	return cc.overrideCommands([][2]string{{m.name, to}})
}
