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
	var out []MemberTotals
	for _, member := range b.copies.MemberClosures {
		byDir[member.Dir] = len(out)
		out = append(out, newMemberTotals(member.Dir))
	}
	for _, copy := range b.ordered {
		for _, reach := range copy.c.Members {
			if i, known := byDir[reach.Dir]; known {
				closure := b.copies.MemberClosures[i].Closure
				out[i].count(reach.Scope, copy.band, len(facts.OutsideMembers(copy.c.Members, closure)) == 0)
			}
		}
	}
	return out
}

// MemberSummary counts one requested member view from the complete copy dispositions.
func MemberSummary(copies []CopyState, dirs, closure []string) (MemberTotals, int, int) {
	total := newMemberTotals(strings.Join(dirs, ", "))
	planned, onSteps := 0, 0
	for _, c := range copies {
		scope := facts.MemberScope(c.Members, dirs)
		if scope == "" {
			continue
		}
		total.count(scope, c.Band, len(facts.OutsideMembers(c.Members, closure)) == 0)
		if c.ClearedBy != "" {
			planned++
			if c.Step {
				onSteps++
			}
		}
	}
	return total, planned, onSteps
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

func writeMemberTables(b *strings.Builder, h Header) {
	for _, p := range h.Projects {
		if len(p.Members) == 0 {
			continue
		}
		fmt.Fprintf(b, "## Workspace members of %s (%s)\n\n", span(p.Dir), codeText(p.Ecosystem))
		b.WriteString("| Member | Prod C/H/M/L/U | Dev C/H/M/L/U | Exclusive |\n| --- | --- | --- | ---: |\n")
		for _, member := range p.Members {
			fmt.Fprintf(b, "| %s | %s | %s | %d |\n", cell(member.Dir), bandCell(member.Prod), bandCell(member.Dev), member.Exclusive)
		}
		b.WriteString("\n")
	}
}

// MemberBandCell is the common display of the copy severity counts.
func MemberBandCell(bands map[string]int) string { return bandCell(bands) }
