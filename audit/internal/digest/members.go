package digest

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// MemberTotals counts affected copies from the perspective of a workspace member.
type MemberTotals struct {
	Dir       string         `json:"dir,omitempty"`
	Prod      map[string]int `json:"prod"`
	Dev       map[string]int `json:"dev"`
	Exclusive int            `json:"exclusive"`
}

func newMemberTotals(dir string) MemberTotals {
	return MemberTotals{Dir: dir, Prod: map[string]int{}, Dev: map[string]int{}}
}

func (m *MemberTotals) count(scope, band string, exclusive bool) {
	if scope == "prod" {
		m.Prod[band]++
	} else {
		m.Dev[band]++
	}
	if exclusive {
		m.Exclusive++
	}
}

func (b *projectBuilder) memberTotals() []MemberTotals {
	if len(b.copies.MemberClosures) < 2 {
		return nil
	}
	byDir := make(map[string]int)
	closures := make([]map[string]bool, 0, len(b.copies.MemberClosures))
	var out []MemberTotals
	for _, member := range b.copies.MemberClosures {
		byDir[member.Dir] = len(out)
		out = append(out, newMemberTotals(member.Dir))
		closures = append(closures, memberSet(member.Closure))
	}
	for _, copy := range b.ordered {
		for _, reach := range copy.c.Members {
			if i, known := byDir[reach.Dir]; known {
				out[i].count(reach.Scope, copy.band, facts.ExclusiveTo(copy.c.Members, closures[i]))
			}
		}
	}
	return out
}

// MemberSummary counts one requested member view from the complete copy dispositions.
func MemberSummary(copies []CopyState, dirs, closure []string) (MemberTotals, int, int) {
	total := newMemberTotals(strings.Join(dirs, ", "))
	idx := memberSet(closure)
	planned, onSteps := 0, 0
	for _, c := range copies {
		scope := facts.MemberScope(c.Members, dirs)
		if scope == "" {
			continue
		}
		total.count(scope, c.Band, facts.ExclusiveTo(c.Members, idx))
		if c.ClearedBy != "" {
			planned++
			if c.Step {
				onSteps++
			}
		}
	}
	return total, planned, onSteps
}

func memberSet(dirs []string) map[string]bool {
	out := make(map[string]bool, len(dirs))
	for _, dir := range dirs {
		out[dir] = true
	}
	return out
}

func copyMembers(copies []*copyInfo) []string {
	members := make(map[string]bool)
	for _, c := range copies {
		for _, m := range c.c.Members {
			members[m.Dir] = true
		}
	}
	return slices.Sorted(maps.Keys(members))
}

// MemberRows is the total number of rows in the workspace member tables.
func (h Header) MemberRows() int {
	total := 0
	for _, p := range h.Projects {
		total += len(p.Members)
	}
	return total
}

func writeMemberTables(b *strings.Builder, h Header, keep int) {
	for _, p := range h.Projects {
		if len(p.Members) == 0 {
			continue
		}
		if keep == 0 {
			return
		}
		members := p.Members
		if keep > 0 {
			members = members[:min(len(members), keep)]
			keep -= len(members)
		}
		fmt.Fprintf(b, "## Workspace members of %s (%s)\n\n", span(p.Dir), codeText(p.Ecosystem))
		b.WriteString("| Member | Prod C/H/M/L/U | Dev C/H/M/L/U | Exclusive |\n| --- | --- | --- | ---: |\n")
		for _, member := range members {
			fmt.Fprintf(b, "| %s | %s | %s | %d |\n", cell(member.Dir), bandCell(member.Prod), bandCell(member.Dev), member.Exclusive)
		}
		b.WriteString("\n")
		if note := MemberScopeNote(h.Scope); note != "" {
			b.WriteString(note + "\n\n")
		}
	}
}

// MemberScopeNote says what the column of the scope that was not requested counts: a production
// package can be a development need of one member, and nothing else of that scope was requested.
func MemberScopeNote(scope string) string {
	switch scope {
	case "prod":
		return "The Dev column counts only production packages that the member needs for development." + scopeNote(scope)
	case "dev":
		return "The Prod column has no counts." + scopeNote(scope)
	}
	return ""
}

// MemberBandCell is the common display of the copy severity counts.
func MemberBandCell(bands map[string]int) string { return bandCell(bands) }
