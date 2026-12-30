package digest

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// capDoubts bounds the packages a record names to check.
const capDoubts = 3

// placeDoubts gives each entry of plan.unconfirmed to the row whose count it concerns: the row
// that counts the copy, or, when Audit could not follow a release, the row that installs it. It
// runs once the order decided which row counts each copy.
func (b *projectBuilder) placeDoubts() {
	for i, r := range b.upgradeRows {
		u := b.cand.Plan.Unconfirmed[i]
		if !b.applied(u.Recommendations) {
			continue
		}
		doubt := Doubt{Package: u.Package, Reason: code(u.Reason)}
		doubt.Check = doubt.text(doubt.Package)
		if u.Copy == "" {
			r.doubt(doubt)
			continue
		}
		for _, r := range b.rows {
			if slices.ContainsFunc(r.claimed, func(c *copyInfo) bool { return c.c.Location == u.Copy }) {
				r.doubt(doubt)
				for _, m := range r.members {
					if m.clearSet[u.Copy] {
						m.doubt(doubt)
					}
				}
			}
		}
	}
}

func (r *row) doubt(d Doubt) {
	if r != nil && !slices.Contains(r.doubts, d) {
		r.doubts = append(r.doubts, d)
	}
}

// text says in words what to check, with the package name as the caller writes it.
func (d Doubt) text(name string) string {
	switch d.Reason {
	case facts.ReasonReleasesRefuse:
		return fmt.Sprintf("The planned release does not go with the planned release of %s: the package manager can refuse the two together, so choose other releases if it does.", name)
	case facts.ReasonAffectedMayRemain:
		return fmt.Sprintf("%s can still be at an affected version, by the order of the upgrades or the releases the package manager picks: check this copy after the step and after the last step, and update it if it is affected.", name)
	}
	if d.Reason == reasonForcedCopy {
		return fmt.Sprintf("The package manager can leave an old copy of %s and report success, so the count holds only when the check after the install lists none.", name)
	}
	return fmt.Sprintf("Audit could not follow what %s installs (%s): check the lockfile for affected versions after the step.", name, d.Reason)
}

// addDoubts adds the doubts of a record's rows to its cleared count, with the note.
func addDoubts(rec *Record, rows ...*row) {
	var doubts []Doubt
	for _, r := range rows {
		for _, d := range r.doubts {
			if !slices.Contains(doubts, d) {
				doubts = append(doubts, d)
			}
		}
	}
	if len(doubts) == 0 || rec.Clears == nil {
		return
	}
	rec.Notes = appendUnique(rec.Notes, NoteClearsUnconfirmed)
	rec.Clears.Unconfirmed, rec.Clears.UnconfirmedMore = capList(doubts, capDoubts)
}

// CountText is a cleared count as every table shows it: with a question mark when it must be
// checked.
func CountText(c *Cleared) string {
	count := strconv.Itoa(c.Copies)
	if len(c.Unconfirmed) > 0 {
		count += "?"
	}
	return count
}

// doubtText is what digest.md says beside a row whose count is not confirmed. One sentence stands for all forced versions.
func doubtText(c *Cleared) string {
	var parts, forced []string
	for _, d := range c.Unconfirmed {
		if d.Reason == reasonForcedCopy {
			forced = append(forced, span(d.Package))
			continue
		}
		parts = append(parts, d.text(span(d.Package)))
	}
	names, more := strings.Join(forced, ", "), c.UnconfirmedMore
	if more > 0 && names != "" {
		names, more = fmt.Sprintf("%s and %d more", names, more), 0
	}
	if more > 0 {
		parts = append(parts, fmt.Sprintf("%d more to check are in %s of the plan.", more, span("unconfirmed")))
	}
	if names != "" {
		parts = append(parts, Doubt{Reason: reasonForcedCopy}.text(names))
	}
	return fmt.Sprintf("Clears %d is not confirmed. %s", c.Copies, strings.Join(parts, " "))
}
