package digest

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// capDoubts bounds the packages a record names to check.
const capDoubts = 3

// placeDoubts gives each entry of plan.unconfirmed to the row whose count it concerns: the row
// that clears the copy, or, when Audit could not follow a release, the row that installs it.
func (b *projectBuilder) placeDoubts() {
	for i, r := range b.upgradeRows {
		u := b.cand.Plan.Unconfirmed[i]
		if u.Copy != "" {
			r = nil
			if c := b.affected[u.Copy]; c != nil {
				r = c.cleared
			}
		}
		if r == nil || !b.applied(u.Recommendations) {
			continue
		}
		doubt := Doubt{Package: u.Package, Reason: code(u.Reason)}
		doubt.Check = doubt.text(doubt.Package)
		if !slices.Contains(r.doubts, doubt) {
			r.doubts = append(r.doubts, doubt)
		}
	}
}

// text says in words what to check, with the package name as the caller writes it.
func (d Doubt) text(name string) string {
	if d.Reason == facts.ReasonOldVersionMayStay {
		return fmt.Sprintf("%s can stay at its affected version, by the order of the upgrades: check this copy after the step and after the last step, and update it if it stayed.", name)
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

// doubtText is what digest.md says beside a row whose count is not confirmed.
func doubtText(c *Cleared) string {
	var parts []string
	for _, d := range c.Unconfirmed {
		parts = append(parts, d.text(span(d.Package)))
	}
	if c.UnconfirmedMore > 0 {
		parts = append(parts, fmt.Sprintf("%d more to check are in %s of the plan.", c.UnconfirmedMore, span("unconfirmed")))
	}
	return fmt.Sprintf("Clears %d is not confirmed. %s", c.Copies, strings.Join(parts, " "))
}
