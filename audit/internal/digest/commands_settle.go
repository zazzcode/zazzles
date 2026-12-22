package digest

import (
	"maps"
	"slices"
)

// PrintableCommand reports whether digest.md and the HTML report print a command exactly as its
// record holds it: printable ASCII without a backtick, which codeText turns into a single quote,
// or a backslash, which the HTML report drops before a pipe.
func PrintableCommand(command string) bool {
	for i := range len(command) {
		if c := command[i]; c < ' ' || c > '~' || c == '`' || c == '\\' {
			return false
		}
	}
	return true
}

// settleCommands is the last step of every command, for every package manager and template,
// after the lists of each record are capped. It withholds an action's commands when one of them
// is not a PrintableCommand, and the commands of a record's action and fallback when the record
// does not fit with them; its lists are then cut only as far as the rest of the record needs.
// A set holds its members' text, so it loses its commands with any member. It returns a non-empty
// reason when a record does not fit even without its commands.
func settleCommands(records []Record) string {
	withheld := map[string]bool{}
	settle := func(r *Record) string {
		for _, a := range []*Action{r.Action, r.Fallback} {
			if a != nil && slices.ContainsFunc(a.Commands, func(c string) bool { return !PrintableCommand(c) }) {
				a.withholdCommands()
			}
		}
		if trial := trialRecord(*r); !fitRecord(&trial) {
			for _, a := range []*Action{r.Action, r.Fallback} {
				if a != nil && len(a.Commands)+a.CommandsMore > 0 {
					a.withholdCommands()
				}
			}
		}
		if !fitRecord(r) {
			return "record " + r.ID + " exceeds the dependency record size limits after every cap"
		}
		return ""
	}
	for i := range records {
		r := &records[i]
		if r.Kind == KindSet {
			continue
		}
		had := r.Action != nil && len(r.Action.Commands) > 0
		if failure := settle(r); failure != "" {
			return failure
		}
		if had && len(r.Action.Commands) == 0 && r.Package != nil {
			withheld[r.Package.SetID] = true
		}
	}
	for i := range records {
		r := &records[i]
		if r.Kind != KindSet {
			continue
		}
		if withheld[r.ID] && r.Action != nil {
			r.Action.withholdCommands()
		}
		if failure := settle(r); failure != "" {
			return failure
		}
	}
	return ""
}

func (a *Action) withholdCommands() {
	a.Commands, a.CommandsMore, a.CommandReason = nil, 0, commandUnverified
}

// trialRecord copies what fitRecord cuts, so a fit can be tried without cutting the record.
func trialRecord(r Record) Record {
	r.Residual = slices.Clone(r.Residual)
	r.EcosystemDetail = maps.Clone(r.EcosystemDetail)
	r.Clears, r.Leaves, r.JointClears = copied(r.Clears), copied(r.Leaves), copied(r.JointClears)
	r.Set, r.Package, r.Group, r.Runtime = copied(r.Set), copied(r.Package), copied(r.Group), copied(r.Runtime)
	if r.Usage = copied(r.Usage); r.Usage != nil {
		r.Usage.Surfaces = maps.Clone(r.Usage.Surfaces)
	}
	return r
}

func copied[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
