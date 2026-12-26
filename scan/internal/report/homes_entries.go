package report

import (
	"fmt"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// recordAt returns an entry's best record of a problem: the first record
// with the entry's worst outcome.
func (w *homeWords) recordAt(p *analysis.Problem, entry string) int {
	c, ok := p.CallerOf(entry)
	if !ok {
		return -1
	}
	for _, i := range c.Records {
		if analysis.OutcomeOf(w.r.Findings[i]) == c.Worst {
			return i
		}
	}
	return c.Records[0]
}

// elsewhereResult is an entry's own result for a problem shown elsewhere: its
// caller result, or for a setting that holds for it, the setting's result.
func elsewhereResult(p *analysis.Problem, entry string) analysis.Outcome {
	if c, ok := p.CallerOf(entry); ok {
		return c.Worst
	}
	return p.Worst
}

// elsewhereHead names the home of a link from an entry.
func (w *homeWords) elsewhereHead(l analysis.ElsewhereLink) string {
	switch l.Home.Kind {
	case analysis.HomeCard:
		c := w.h.CardOf(l.Home.ID)
		return w.cardPlace(c)
	case analysis.HomePage:
		return "included by " + w.label(l.Home.ID)
	case analysis.HomeSetting:
		return w.settingGroupWords(w.h.SettingOf(l.Home.ID))
	}
	return l.Home.ID
}

func (b *reviewBuilder) entryLink(id string) reviewLink {
	if row := b.rows[id]; row != nil {
		return reviewLink{Anchor: row.Anchor, Label: row.EntryLabel.Text}
	}
	return reviewLink{Anchor: reviewAnchor("entry", id), Label: boundedReviewText(id)}
}

// entryLinks sets each entry row's own counts, its links to problems shown
// elsewhere, and on a page's row the notes of its included files.
func (b *reviewBuilder) entryLinks() {
	h, w := b.homes, b.words
	for id, e := range h.Entries {
		row := ensureReviewEntry(b.rows, id, b.labels)
		row.OutcomeCounts = e.Counts
		row.Mixed = mixedMarks(h, e.Problems)
		row.Elsewhere = e.ElsewhereCount
		// Shared findings are the problems elsewhere where this entry's own
		// result asks for a repair, each once (a problem has one home, so it
		// is one item of one line); the other links keep their own result
		// apart, outside that count.
		for _, l := range e.Elsewhere {
			line := htmlElsewhere{Head: w.elsewhereHead(l)}
			switch l.Home.Kind {
			case analysis.HomeCard:
				line.Anchor = callerAnchor(l.Home.ID, id)
			case analysis.HomePage:
				line.Anchor = pageAnchor(l.Home.ID, id)
			case analysis.HomeSetting:
				line.Anchor = settingGroupAnchor(h.SettingOf(l.Home.ID))
			}
			for _, p := range l.Problems {
				pr := &h.Problems[p]
				o := elsewhereResult(pr, id)
				item := htmlElsewhereItem{Words: w.problemWords(pr), Result: o.Words(), Status: outcomeStatus(o)}
				switch l.Home.Kind {
				case analysis.HomeSetting:
					item.Anchor = b.settingRow[p]
				case analysis.HomePage:
					item.Anchor = b.callers[w.recordAt(pr, id)].Anchor
				case analysis.HomeCard:
					item.Anchor = problemAnchor(pr, p)
				}
				if o.Repair() {
					line.Items = append(line.Items, item)
					row.Shared++
				} else {
					line.Others = append(line.Others, item)
				}
			}
			if len(line.Items) > 0 {
				row.ElsewhereLinks = append(row.ElsewhereLinks, htmlElsewhere{Anchor: line.Anchor, Head: line.Head, Items: line.Items})
			}
			if len(line.Others) > 0 {
				row.OtherLinks = append(row.OtherLinks, htmlElsewhere{Anchor: line.Anchor, Head: line.Head, Items: line.Others})
			}
		}
	}
	// A page's row says which of its included files another entry opens
	// directly, with that entry's own results.
	type pair struct{ owner, direct string }
	notes := map[pair]*htmlPageNote{}
	var order []pair
	for _, pg := range h.Pages {
		k := pair{pg.Owner, pg.Direct}
		note := notes[k]
		if note == nil {
			direct := b.entryLink(pg.Direct)
			note = &htmlPageNote{Anchor: pageAnchor(pg.Owner, pg.Direct), DirectLabel: direct.Label, DirectAnchor: direct.Anchor}
			notes[k] = note
			order = append(order, k)
		}
		note.Places = append(note.Places, fmt.Sprintf("%s:%d", pg.Operation.File, pg.Operation.StartLine))
		for _, p := range pg.Problems {
			pr := &h.Problems[p]
			if c, ok := pr.CallerOf(pg.Direct); ok {
				note.Results = append(note.Results, htmlElsewhereItem{Words: w.problemWords(pr), Result: c.Worst.Words(), Status: outcomeStatus(c.Worst),
					Anchor: b.callers[w.recordAt(pr, pg.Direct)].Anchor})
			}
		}
	}
	for _, k := range order {
		row := ensureReviewEntry(b.rows, k.owner, b.labels)
		row.Pages = append(row.Pages, notes[k])
	}
}

type htmlElsewhere struct {
	Anchor, Head string
	Items        []htmlElsewhereItem
	// Others are, while a line is built, its items whose result asks for
	// no repair; they move to a line of their own.
	Others []htmlElsewhereItem
}

type htmlElsewhereItem struct {
	Words, Result, Status, Anchor string
}

type htmlPageNote struct {
	Anchor, DirectLabel, DirectAnchor string
	Places                            []string
	Results                           []htmlElsewhereItem
}
