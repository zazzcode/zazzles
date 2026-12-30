package digest

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Result is what Build produces: the records in file order, the facts digest.md needs beyond
// the records, and, when a copy could not be placed, why neither file may be written.
type Result struct {
	Records []Record
	Header  Header
	// Unbalanced is set when a covered location or remaining entry could not be placed in any
	// row, or a record still exceeds its cap after every cut; then neither file is written and
	// Limit names the run.json limit code.
	Unbalanced string
	Limit      string
	// Copies holds every affected copy of the computed projects with its disposition, in
	// file order of the projects and copy ID order within each.
	Copies []CopyState
}

// Limit codes run.json records when the digest is not written.
const (
	LimitUnbalanced = "digest_unbalanced"
	LimitOverCap    = "digest_record_over_cap"
)

// Companion states of a project.
const (
	stateCandidates = 1
	stateCopies     = 2
	stateNoCopies   = 3
)

// Build computes the records and the digest header from the bundle.
func Build(in Input) Result {
	header := newHeader(in)
	var records []Record
	var states []CopyState
	order := projectOrder(in.Findings.Projects)
	for _, i := range order {
		p := in.Findings.Projects[i]
		ph := &header.Projects[slices.IndexFunc(header.Projects, func(h ProjectHeader) bool { return h.index == i })]
		copies, candidates := companionFor(in, p)
		if copies != nil {
			ph.MemberReason = copies.MemberReason
		}
		state, reason := projectState(in, p, copies, candidates)
		ph.State, ph.Reason = state, reason
		if ph.Selection != nil {
			ph.Selection.Counts, ph.Selection.Outside = nil, 0
		}
		if state == stateNoCopies {
			ph.Affected, ph.AffectedKnown = libraryCopies(p)
			// A project without copies still states its runtime baseline, or without one (or
			// with one the digest leaves out) its lifecycle condition.
			ph.Runtime, ph.RuntimeStays = runtimeCondition(in, p, digestCandidates(candidates))
			continue
		}
		b := newProjectBuilder(in, i, p, copies, candidates, state == stateCandidates)
		if failure := b.build(); failure != "" {
			return Result{Header: header, Unbalanced: failure, Limit: LimitUnbalanced}
		}
		b.fillHeader(ph)
		if ph.Selection != nil {
			if len(copies.MemberClosures) == 0 {
				return Result{Header: header, Unbalanced: "member attribution unavailable for " + p.Dir, Limit: LimitUnbalanced}
			}
			ph.SelectedCopies = b.selectMembers(ph.Selection)
		}
		built, failure := b.records()
		if failure != "" {
			return Result{Header: header, Unbalanced: failure, Limit: LimitOverCap}
		}
		records = append(records, built...)
		states = append(states, b.copyStates(built)...)
	}
	header.finish(records)
	return Result{Records: records, Header: header, Copies: states}
}

// projectOrder lists the findings projects in directory byte order, then ecosystem.
func projectOrder(projects []model.Project) []int {
	order := make([]int, len(projects))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Or(cmp.Compare(projects[a].Dir, projects[b].Dir), cmp.Compare(projects[a].Ecosystem, projects[b].Ecosystem))
	})
	return order
}

func companionFor(in Input, p model.Project) (*facts.ProjectCopies, *facts.ProjectCandidates) {
	var copies *facts.ProjectCopies
	for i := range in.Copies {
		if in.Copies[i].Dir == p.Dir && in.Copies[i].Ecosystem == p.Ecosystem {
			copies = &in.Copies[i]
			break
		}
	}
	var candidates *facts.ProjectCandidates
	for i := range in.Candidates {
		if in.Candidates[i].Dir == p.Dir && in.Candidates[i].Ecosystem == p.Ecosystem {
			candidates = &in.Candidates[i]
			break
		}
	}
	return copies, candidates
}

// projectState decides the companion state and, for state 3, the reason copies were not
// computed.
func projectState(in Input, p model.Project, copies *facts.ProjectCopies, candidates *facts.ProjectCandidates) (int, string) {
	status := remediationStatus(in.Findings, p)
	switch {
	case p.Status == "excluded":
		return stateNoCopies, "not_requested"
	case copies == nil && status == nil:
		return stateNoCopies, "no companion"
	case status != nil && slices.Contains(status.Reasons, "companion_limit"):
		return stateNoCopies, "companion_limit"
	case copies == nil:
		return stateNoCopies, "no companion"
	case copies.Status == "unsupported":
		return stateNoCopies, "unsupported: " + strings.Join(copies.Reasons, ", ")
	case copies.Status == "not_requested":
		return stateNoCopies, "not_requested"
	case slices.Contains(copies.Reasons, "lockfile_unavailable"):
		return stateNoCopies, "lockfile_unavailable"
	case slices.Contains(copies.Reasons, "lockfile_graph_unavailable"):
		return stateNoCopies, "lockfile_graph_unavailable"
	}
	if candidates != nil && candidates.Recommendations != nil {
		return stateCandidates, ""
	}
	return stateCopies, ""
}

// AffectedCopies is the number of affected copies of a project, and whether its copies were
// computed. It has the same two facts as the project's header, but it reads them from the saved
// copies, so it also has them for a project that Build did not balance or did not reach. Without
// computed copies the number is the header's too: what the findings record, which can be 0
// although packages are affected.
func AffectedCopies(in Input, p model.Project) (int, bool) {
	copies, candidates := companionFor(in, p)
	if state, _ := projectState(in, p, copies, candidates); state == stateNoCopies {
		n, _ := libraryCopies(p)
		return n, false
	}
	n := 0
	for _, c := range copies.Copies {
		if c.Status == "affected" {
			n++
		}
	}
	return n, true
}

func remediationStatus(f model.Findings, p model.Project) *model.RemediationProject {
	if f.Remediation == nil {
		return nil
	}
	for i := range f.Remediation.Projects {
		r := &f.Remediation.Projects[i]
		if r.Dir == p.Dir && r.Ecosystem == p.Ecosystem {
			return r
		}
	}
	return nil
}

// libraryCopies is a state-3 project's affected count: the sum of affected_copies when every
// library with advisories carries it.
func libraryCopies(p model.Project) (int, bool) {
	total, known := 0, true
	for _, l := range p.Libraries {
		if len(l.Advisories) == 0 {
			continue
		}
		if l.AffectedCopies == nil {
			known = false
			continue
		}
		total += *l.AffectedCopies
	}
	return total, known
}

// ConsoleLine is the verdict line finish prints after the existing lines, or "" when no digest
// was written.
func (r Result) ConsoleLine(path string) string {
	if r.Unbalanced != "" {
		return ""
	}
	return r.Header.ConsoleLine(r.Records, path)
}

// ConsoleLine states the affected total, planned and left copies and the digest path. Where Audit
// counted no copies, it states the outcome of the projects instead of a zero.
func (h Header) ConsoleLine(records []Record, path string) string {
	affected, prod, counted := 0, 0, false
	for _, p := range h.Projects {
		if p.notCounted() {
			continue
		}
		counted = true
		count, scopes, _ := p.decisionCounts()
		affected += count
		prod += scopes["prod"]
	}
	if !counted {
		return h.uncountedLine() + " See " + path
	}
	planned, rows := 0, 0
	for _, r := range records {
		if r.Order != nil && r.Clears != nil && r.Clears.Copies > 0 {
			planned += r.Clears.Copies
			rows++
		}
	}
	line := fmt.Sprintf("%s (%d prod): %d planned in %s, %d left.", quantity(affected, "affected copy"), prod, planned, quantity(rows, "row"), affected-planned)
	if clauses := h.uncountedClauses(); clauses != "" {
		line = fmt.Sprintf("%s in computed projects (%d prod): %d planned in %s, %d left; %s.",
			quantity(affected, "affected copy"), prod, planned, quantity(rows, "row"), affected-planned, clauses) + scopeNote(h.Scope)
	}
	// With nothing left, the line would read as complete.
	if note := h.Publisher.Note(); affected == planned && note != "" {
		line += " " + note
	}
	return line + " See " + path
}
