package digest

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// Selection is the requested decision view saved in raw/run.json.
type Selection struct {
	Projects []ProjectSelection `json:"projects"`
}

// ProjectSelection describes a project's selected members and the computed view.
type ProjectSelection struct {
	Dir       string        `json:"dir"`
	Ecosystem string        `json:"ecosystem"`
	Members   []string      `json:"members"`
	Closure   []string      `json:"closure"`
	Counts    *MemberTotals `json:"counts,omitempty"`
	Outside   int           `json:"affected_outside"`
}

// For returns the selection of this project, or nil when its decision view remains whole.
func (s *Selection) For(dir, ecosystem string) *ProjectSelection {
	if s != nil {
		for i := range s.Projects {
			if p := &s.Projects[i]; p.Dir == dir && p.Ecosystem == ecosystem {
				return p
			}
		}
	}
	return nil
}

func (s *Selection) clone() *Selection {
	if s == nil {
		return nil
	}
	return &Selection{Projects: slices.Clone(s.Projects)}
}

// SelectedCopy gives the member-relative disposition of a copy shown in a selection.
type SelectedCopy struct {
	ID, Name, Version, Scope string
	Disposition              string
	OtherMembers             []string
}

func (b *projectBuilder) selectMembers(selection *ProjectSelection) []SelectedCopy {
	closure := map[string]bool{}
	for _, member := range b.copies.MemberClosures {
		if slices.Contains(selection.Members, member.Dir) {
			for _, dir := range member.Closure {
				closure[dir] = true
			}
		}
	}
	selection.Closure = slices.Sorted(maps.Keys(closure))
	selected := map[string]bool{}
	outside := b.rowOutsideMembers(selection)
	counts := newMemberTotals("")
	selection.Counts = &counts
	selection.Outside = len(b.ordered)
	var copies []SelectedCopy
	b.ordered = slices.DeleteFunc(b.ordered, func(c *copyInfo) bool {
		scope := facts.MemberScope(c.c.Members, selection.Members)
		if scope == "" {
			delete(b.affected, c.c.Location)
			return true
		}
		selected[c.c.Location] = true
		c.scope = scope
		selection.Outside--
		exclusive := facts.ExclusiveTo(c.c.Members, closure)
		counts.count(scope, c.band, exclusive)
		label := "shared"
		if exclusive {
			label = "exclusive"
		}
		c.selection = &SelectedCopy{ID: c.id, Name: c.c.Name, Version: c.c.Version, Scope: scope,
			Disposition: label, OtherMembers: otherMemberDirs(c.c.Members, selection.Members)}
		copies = append(copies, *c.selection)
		return false
	})

	kept := map[*row]bool{}
	var pending []*row
	keep := func(r *row) {
		if r != nil && !kept[r] {
			kept[r] = true
			pending = append(pending, r)
		}
	}
	for _, r := range b.rows {
		if slices.ContainsFunc(r.claimed, func(c *copyInfo) bool { return selected[c.c.Location] }) {
			keep(r)
		}
	}
	for i := 0; i < len(pending); i++ {
		r := pending[i]
		if r.joint != nil {
			for _, other := range r.joint.members {
				keep(other)
			}
		}
		if r.subject != nil && r.own != nil && b.runtime != nil && b.targetFacts(r).RuntimeStatus == runtimeNeeds {
			keep(b.runtime)
		}
	}
	for _, r := range pending {
		if !r.removed {
			continue
		}
		predecessors := map[*row]bool{}
		for _, c := range r.claimed {
			if !c.removal || !selected[c.c.Location] {
				continue
			}
			for _, id := range c.subjects {
				if earlier := b.deps[id]; earlier != nil && earlier.removed && earlier.position < r.position {
					predecessors[earlier] = true
					keep(earlier)
				}
			}
		}
		for _, earlier := range slices.SortedFunc(maps.Keys(predecessors), func(a, b *row) int { return a.position - b.position }) {
			r.orderRequires = append(r.orderRequires, earlier.id)
		}
	}
	b.rows = slices.DeleteFunc(b.rows, func(r *row) bool { return !kept[r] })
	for id, p := range b.packages {
		if !kept[b.sets[p.set]] {
			delete(b.packages, id)
			continue
		}
		p.outsideMembers = outside[p]
		filterRowCopies(p, selected, b.affected)
	}
	open := len(b.ordered)
	for _, r := range b.rows {
		r.outsideMembers = outside[r]
		filterRowCopies(r, selected, b.affected)
		open -= len(r.claimed)
		r.openAfter = open
		if copies := b.subjectCopies(r); len(copies) > 0 {
			r.scope = scopeOf(copies)
		}
	}
	for id, g := range b.groups {
		g.copies = slices.DeleteFunc(g.copies, func(c *copyInfo) bool { return !selected[c.c.Location] })
		if len(g.copies) == 0 {
			delete(b.groups, id)
		}
	}
	for _, c := range b.ordered {
		if c.cleared == nil && c.group == "" && len(c.subjects) == 1 && !kept[b.deps[c.subjects[0]]] {
			b.addToGroup(c, selectionGroupID(b.dir(), c.c.Name), groupSelection, "", "")
		}
	}
	return copies
}

func filterRowCopies(r *row, selected map[string]bool, copies map[string]*copyInfo) {
	r.claimed = slices.DeleteFunc(r.claimed, func(c *copyInfo) bool { return !selected[c.c.Location] })
	r.standalone = 0
	for loc := range r.clearSet {
		if !selected[loc] {
			delete(r.clearSet, loc)
			continue
		}
		if !copies[loc].chained {
			r.standalone++
		}
	}
}

func selectionGroupID(dir, name string) string { return "res:" + dir + ":selection:" + name }

func otherMemberDirs(reach []facts.MemberReach, closure []string) []string {
	var dirs []string
	for _, member := range reach {
		if !slices.Contains(closure, member.Dir) {
			dirs = append(dirs, member.Dir)
		}
	}
	return dirs
}

func (b *projectBuilder) rowOutsideMembers(selection *ProjectSelection) map[*row][]string {
	locations := map[*row]map[string]bool{}
	interests := map[string]bool{}
	var rows []*row
	rows = append(rows, b.rows...)
	for _, r := range b.packages {
		rows = append(rows, r)
	}
	for _, r := range rows {
		moves := make(map[string]bool)
		maps.Copy(moves, r.clearSet)
		for _, c := range r.claimed {
			moves[c.c.Location] = true
		}
		for loc := range r.moves {
			moves[loc] = true
		}
		if r.subject != nil && (r.own != nil || r.removed) {
			moves[r.subject.location] = true
		}
		for _, p := range r.members {
			for loc := range p.moves {
				moves[loc] = true
			}
		}
		locations[r] = moves
		maps.Copy(interests, moves)
	}
	reach := map[string][]facts.MemberReach{}
	if b.graph != nil && len(interests) > 0 {
		reach = facts.WorkspaceReach(*b.graph, interests)
	}
	out := map[*row][]string{}
	for _, r := range rows {
		dirs := map[string]bool{}
		add := func(dir string) {
			if !slices.Contains(selection.Closure, dir) {
				dirs[dir] = true
			}
		}
		for loc := range locations[r] {
			members := reach[loc]
			if c := b.affected[loc]; c != nil {
				members = c.c.Members
			}
			for _, m := range members {
				add(m.Dir)
			}
		}
		if r.subject != nil && (r.own != nil || r.removed) {
			add(path.Dir(r.subject.manifest))
		}
		if r.kind == KindRuntime {
			for _, member := range b.copies.MemberClosures {
				add(member.Dir)
			}
		}
		out[r] = slices.Sorted(maps.Keys(dirs))
	}
	return out
}

func (p ProjectHeader) decisionCounts() (int, map[string]int, map[string]map[string]int) {
	if p.Selection == nil || p.Selection.Counts == nil {
		return p.Affected, p.ByScope, p.Table
	}
	counts := p.Selection.Counts
	sum := func(bands map[string]int) int {
		n := 0
		for _, count := range bands {
			n += count
		}
		return n
	}
	prod, dev := sum(counts.Prod), sum(counts.Dev)
	return prod + dev, map[string]int{"prod": prod, "dev": dev}, map[string]map[string]int{"prod": counts.Prod, "dev": counts.Dev}
}

func writeSelectionCopies(b *strings.Builder, h Header, limit int) {
	for _, p := range h.Projects {
		if len(p.SelectedCopies) == 0 {
			continue
		}
		fmt.Fprintf(b, "## Selected copies of %s (%s)\n\n", span(p.Dir), codeText(p.Ecosystem))
		b.WriteString("| Copy | Package | Scope | Reach | Other members |\n| --- | --- | --- | --- | --- |\n")
		for _, c := range p.SelectedCopies[:min(len(p.SelectedCopies), limit)] {
			var others []string
			for _, member := range c.OtherMembers {
				others = append(others, cell(member))
			}
			fmt.Fprintf(b, "| %s | %s | %s | %s | %s |\n", cell(c.ID), cell(c.Name+" "+c.Version), c.Scope, c.Disposition, strings.Join(others, ", "))
		}
		if remaining := len(p.SelectedCopies) - limit; remaining > 0 {
			fmt.Fprintf(b, "\n%s available through `audit query`.\n", pluralWas(remaining, "additional copy is", "additional copies are"))
		}
		b.WriteString("\n")
	}
}
