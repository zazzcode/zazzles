package digest

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// CopyState is one affected copy and its disposition in the digest, for readers such as
// `audit query` that answer per copy. It is not written to any file.
type CopyState struct {
	Dir, Ecosystem string
	ID, Location   string
	Name, Version  string
	Record         facts.RecordKey
	Scope, Band    string
	Members        []facts.MemberReach
	// Dependents are what the project and the installed packages require of the copy.
	Dependents []facts.Edge
	Step       bool
	Selection  *SelectedCopy
	// Advisories are the copy's primary advisory IDs.
	Advisories []string
	// Subjects are the dependency IDs whose declaration starts one of the copy's paths.
	Subjects []string
	// ClearedBy is the table row whose clears count the copy, in the canonical order; empty
	// when the copy is left.
	ClearedBy string
	// Target is the version the plan installs at the copy's location: the target of the move
	// that clears it, or the declared dependency's own target when the copy is that
	// dependency. Empty when the copy is left or its clearing row predicts no version.
	Target string
	// Reason, Line and Route describe a left copy: its reason code, the residual line that
	// counts it (a residual[] entry ID or a residual-group ID) and the route of that line's
	// copy.
	Reason, Line string
	Route        Route
}

// BandRank orders the five bands, worst first; an unknown value ranks as band unknown.
func BandRank(band string) int { return bandRank(band) }

// copyStates lists the project's affected copies in copy ID order with the row that clears
// each in the canonical order, or the residual line that leaves it.
func (b *projectBuilder) copyStates(records []Record) []CopyState {
	claimed := map[*copyInfo]*row{}
	for _, r := range b.rows {
		for _, c := range r.claimed {
			claimed[c] = r
		}
	}
	lines := map[string]bool{}
	for _, r := range records {
		for _, cause := range r.Residual {
			lines[cause.ID] = true
		}
	}
	out := make([]CopyState, 0, len(b.ordered))
	for _, c := range b.ordered {
		s := CopyState{Dir: b.dir(), Ecosystem: b.eco(), ID: c.id, Location: c.c.Location, Name: c.c.Name, Version: c.c.Version,
			Scope: c.scope, Band: c.band, Members: c.c.Members, Dependents: c.c.Dependents, Selection: c.selection, Advisories: slices.Clone(c.advisories), Subjects: slices.Clone(c.subjects)}
		s.Record = facts.RecordKey{Name: c.c.Name, Version: c.c.Version}
		if c.c.Record != nil {
			s.Record = *c.c.Record
		}
		if r := claimed[c]; r != nil {
			s.ClearedBy, s.Target = r.id, r.installs(c)
			s.Step = r.step || (r.own != nil && !r.own.fromPlan)
		}
		if s.ClearedBy == "" {
			s.Reason, s.Line, s.Route = c.reason, c.line, c.route
			// A dependency's residual entries beyond the cap are summed into its other entry.
			if c.group == "" && len(c.subjects) == 1 && !lines[c.line] {
				s.Line = c.subjects[0] + "#" + ReasonOther
			}
		}
		out = append(out, s)
	}
	return out
}

// installs is the version the row's own action installs at the copy's location: the move of
// the set member or package row that names the location, or the dependency's own target for
// its own copy; "" when the row predicts no version there.
func (r *row) installs(c *copyInfo) string {
	rows := []*row{r}
	if r.kind == KindSet {
		rows = r.members
	}
	for _, m := range rows {
		if mv, ok := m.moves[c.c.Location]; ok && mv.to != "" {
			return mv.to
		}
	}
	if r.subject != nil && r.own != nil && r.subject.location == c.c.Location {
		return r.own.target
	}
	return ""
}

// Totals are the copy counts the digest's verdict states: affected copies of the computed
// projects by scope and by band, copies of unknown status, and whether any project's copies
// are partial or not computed.
type Totals struct {
	ByScope       map[string]int
	ByBand        map[string]int
	UnknownStatus int
	Partial       bool
	NotComputed   int
	// Limits are the items of the run conditions' Limits line, run-level and project-level, as
	// digest.md prints them.
	Limits []string
}

// Totals sums the computed projects' figures, as the verdict does.
func (h Header) Totals() Totals {
	t := Totals{ByScope: map[string]int{}, ByBand: map[string]int{}, Limits: []string{}}
	for _, l := range h.Limits {
		t.Limits = append(t.Limits, codeText(l))
	}
	for _, p := range h.Projects {
		if p.State == stateNoCopies {
			if p.Reason != "not_requested" {
				t.NotComputed++
				if ofInventory(p.Ecosystem) {
					t.Limits = append(t.Limits, leftOutLimit(codeText(p.Dir)+" ("+codeText(p.Ecosystem)+")", p.noCopies()))
				}
			}
			continue
		}
		_, scopes, table := p.decisionCounts()
		for scope, n := range scopes {
			t.ByScope[scope] += n
		}
		for _, bands := range table {
			for band, n := range bands {
				t.ByBand[band] += n
			}
		}
		t.UnknownStatus += p.Unknown
		t.Partial = t.Partial || len(p.Partial) > 0
	}
	return t
}

// ParseTotals reads the totals back from a digest.md that Render wrote: the verdict table and
// the project lines of the run conditions. A digest without affected copies has no table.
func ParseTotals(markdown []byte) (Totals, error) {
	t := Totals{ByScope: map[string]int{}, ByBand: map[string]int{}, Limits: []string{}}
	var notCounted []string // after the limits, as in Header.Totals
	text := string(markdown)
	if !strings.HasPrefix(text, "# Dependency audit digest\n") {
		return t, errors.New("digest.md does not start with its title line")
	}
	section, columns, table, verdict := "", []string(nil), false, false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "## ") {
			section, table = line, false
			verdict = verdict || line == "## Verdict"
			continue
		}
		switch {
		case section == "## Verdict" && strings.HasPrefix(line, "| Scope |"):
			columns, table = cells(line), true
		case section == "## Verdict" && table && strings.HasPrefix(line, "| ---"):
		case section == "## Verdict" && table && strings.HasPrefix(line, "| "):
			values := cells(line)
			if len(values) != len(columns) || len(columns) < 3 {
				return t, errors.New("digest.md verdict table row does not match its header")
			}
			scope := values[0]
			for i := 1; i < len(values); i++ {
				n, err := strconv.Atoi(values[i])
				if err != nil {
					return t, errors.New("digest.md verdict table holds a non-integer count")
				}
				band := strings.ToLower(columns[i])
				if band == "total" {
					t.ByScope[scope] += n
				} else if n > 0 {
					t.ByBand[band] += n
				}
			}
		case section == "## Run conditions" && strings.HasPrefix(line, "- Limits: "):
			for _, item := range limitItem.FindAllStringSubmatch(line, -1) {
				t.Limits = append(t.Limits, item[1])
			}
		case section == "## Run conditions" && strings.HasPrefix(line, "- Project "):
			if strings.Contains(line, "; copies not computed (") && !strings.Contains(line, "; copies not computed (not_requested).") {
				t.NotComputed++
			}
			if m := leftOutProject.FindStringSubmatch(line); m != nil {
				notCounted = append(notCounted, leftOutLimit(m[1]+" "+m[2], m[3]))
			}
			t.Partial = t.Partial || strings.Contains(line, " Copies: partial (")
			if _, rest, found := strings.Cut(line, " Copies of unknown status: "); found {
				digits, _, _ := strings.Cut(rest, ".")
				n, err := strconv.Atoi(digits)
				if err != nil {
					return t, errors.New("digest.md states an unreadable count of unknown-status copies")
				}
				t.UnknownStatus += n
			}
		}
	}
	if !verdict {
		return t, errors.New("digest.md has no verdict")
	}
	t.Limits = append(t.Limits, notCounted...)
	for scope, n := range t.ByScope {
		if n == 0 {
			delete(t.ByScope, scope)
		}
	}
	return t, nil
}

var limitItem = regexp.MustCompile("`([^`]*)`")

func cells(line string) []string {
	parts := strings.Split(strings.Trim(line, "|"), "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// NormalBand maps an ordering band or tool severity to one of the five bands.
func NormalBand(value string) string { return normalBand(value) }
