package digest

// placedMove is a location an earlier row moves, the row's position and the target.
type placedMove struct {
	position int
	to       string
}

// assignCommands decides each package and set row's commands once every row's position is
// known. An override member writes a flat key, and only when it is safe (overrideMember). A
// member command that would change a copy an earlier row moves to another version is withheld.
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
				continue
			}
			m.commands, m.commandReason = cc.refreshCommand([]string{m.name})
			if len(m.commands) > 0 {
				names = append(names, m.name)
			}
		}
		switch {
		case set == setOverride && len(commands) > 0 && cc.tool == "pnpm":
			// The pnpm template writes the whole overrides map: one line for every member.
			if line, ok := mergePnpmOverrides(commands); ok {
				s.commands = []string{line, closing}
			} else {
				s.commandReason = commandUnverified
			}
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

// overrideMember is one override member's commands: a flat key, which forces every installed copy
// of the name, so it is written only when every copy is a member copy with one target and no other
// row moves the name. There is no version-scoped key: npm, pnpm and Yarn match one against the
// range a dependent asks for, not the installed version, so it can move copies the record does
// not cover.
func (b *projectBuilder) overrideMember(cc commandContext, m *row, position int, moved map[string][]placedMove) ([]string, string) {
	if !cc.implemented() {
		return nil, commandNotImpl
	}
	to := uniformTarget(m)
	if to == "" || !cc.confirmations.allows(cc.tool, cc.version, TemplateOverride) {
		return nil, commandUnverified
	}
	installed := b.installed(m.name)
	for location := range installed {
		for _, p := range moved[location] {
			if p.position < position && p.to != to {
				b.withheld++
				return nil, commandConflict
			}
		}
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
	return cc.overrideCommands([][2]string{{m.name, to}})
}
