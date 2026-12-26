package report

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// The report and summary.md render the run evidence as evidence.json holds it: every value
// shown is a field of the evidence struct, formatted and never recomputed. The first-screen
// block is at most 8 lines; the report's evidence section holds the rest.

// segment is a piece of an evidence line: fixed wording, or a value shown as code.
type segment struct {
	Text string
	Code bool
}

func words(s string) segment { return segment{Text: s} }
func code(s string) segment  { return segment{Text: s, Code: true} }

// blockShown is how many excluded locks or non-final sources a first-screen line names.
const blockShown = 3

// notFinal lists the source rows whose state is not final, in evidence order.
func notFinal(e *evidence.Evidence) []evidence.SourceRow {
	var out []evidence.SourceRow
	for _, row := range e.Sources {
		if !row.Final() {
			out = append(out, row)
		}
	}
	return out
}

// evidenceBlock is the first-screen block's lines, without the closing pointer each view adds:
// exposure by scope in affected copies with the projects covered, excluded member locks,
// sources that are not final, open disagreements, inconsistent lock edges and completeness.
func evidenceBlock(f model.Findings, e *evidence.Evidence) [][]segment {
	s := e.Exposure.Scopes
	exposure := []segment{words("Affected copies by scope: ")}
	for i, scope := range []struct {
		name  string
		count evidence.Count
	}{{"all", s.All.AffectedCopies}, {"prod", s.Prod.AffectedCopies}, {"dev", s.Dev.AffectedCopies}, {"unknown", s.Unknown.AffectedCopies}} {
		if i > 0 {
			exposure = append(exposure, words(" · "))
		}
		exposure = append(exposure, words(scope.name+" "))
		exposure = append(exposure, countSegments(scope.count)...)
	}
	exposure = append(exposure, words("."))

	locks := []segment{words("Excluded member locks: ")}
	if len(e.Exposure.ExcludedLocks) == 0 {
		locks = append(locks, words("none."))
	} else {
		locks = append(locks, words(strconv.Itoa(len(e.Exposure.ExcludedLocks))+", not audited: "))
		for i, l := range e.Exposure.ExcludedLocks[:min(blockShown, len(e.Exposure.ExcludedLocks))] {
			if i > 0 {
				locks = append(locks, words("; "))
			}
			locks = append(locks, code(l.Path), words(" (owner "), code(l.Owner), words(")"))
		}
		locks = append(locks, moreSegment(len(e.Exposure.ExcludedLocks)), words("."))
	}

	pending := notFinal(e)
	sources := []segment{words("Sources not final: ")}
	if len(pending) == 0 {
		sources = append(sources, words("none."))
	} else {
		sources = append(sources, words(strconv.Itoa(len(pending))+": "))
		for i, row := range pending[:min(blockShown, len(pending))] {
			if i > 0 {
				sources = append(sources, words("; "))
			}
			sources = append(sources, code(row.Project), words(" "+row.Source+", "+row.Scope+" pass: "), code(row.State))
			if row.Reason != nil {
				sources = append(sources, words(" ("), code(*row.Reason), words(")"))
			}
		}
		sources = append(sources, moreSegment(len(pending)), words("."))
		if text := publishersNotAsked(f); text != "" {
			sources = append(sources, words(" "+text))
		}
	}
	return [][]segment{
		exposure,
		locks,
		sources,
		{words("Open disagreements: " + strconv.Itoa(len(e.Disagreements)) + cutNote(e.DisagreementsCut) + ".")},
		{words("Inconsistent lock edges: " + strconv.Itoa(len(e.Graph.InconsistentEdges)) + cutNote(e.Graph.Cut) + ".")},
		{words("Evidence complete: " + completeText(e) + ", " + quantity(len(e.Limits), "limit") + ".")},
	}
}

// evidenceCollapsed is the block as one line: the exposure line and the other facts as counts.
func evidenceCollapsed(f model.Findings, e *evidence.Evidence) []segment {
	exposure := evidenceBlock(f, e)[0]
	line := append([]segment{words("Run evidence, collapsed to fit 60,000 bytes: ")}, exposure[:len(exposure)-1]...)
	return append(line, words(fmt.Sprintf("; %s; %s not final; %s; %s; complete: %s.",
		quantity(len(e.Exposure.ExcludedLocks), "excluded member lock"), quantity(len(notFinal(e)), "source"),
		quantity(len(e.Disagreements), "open disagreement"), quantity(len(e.Graph.InconsistentEdges), "inconsistent lock edge"),
		completeText(e))))
}

func completeText(e *evidence.Evidence) string {
	if e.Complete {
		return "yes"
	}
	return "no"
}

// countSegments is a count as value and projects covered, or null with its reason.
func countSegments(c evidence.Count) []segment {
	covered := fmt.Sprintf(" (%d/%d projects)", c.ProjectsCovered, c.ProjectsTotal)
	if c.Value != nil {
		return []segment{words(strconv.Itoa(*c.Value) + covered)}
	}
	out := []segment{words("null")}
	if c.Reason != nil {
		out = append(out, words(" "), code(*c.Reason))
	}
	return append(out, words(covered))
}

func moreSegment(n int) segment {
	if n <= blockShown {
		return words("")
	}
	return words(fmt.Sprintf("; and %d more", n-blockShown))
}

func cutNote(n int) string {
	if n == 0 {
		return ""
	}
	return fmt.Sprintf(" listed, %d more cut to fit evidence.json", n)
}

// markdownSegments writes segments as Markdown, values as code spans.
func markdownSegments(line []segment) string {
	var b strings.Builder
	for _, s := range line {
		if s.Code {
			b.WriteString(digest.CodeSpan(s.Text))
		} else {
			b.WriteString(s.Text)
		}
	}
	return b.String()
}

// summaryEvidence is summary.md's evidence block, full or collapsed to one line.
func summaryEvidence(f model.Findings, e *evidence.Evidence, collapsed bool) string {
	if e == nil {
		return ""
	}
	if e.Unwritten != "" {
		line := "Evidence not written: " + digest.CodeSpan(e.Unwritten) + "."
		if collapsed {
			return line + "\n\n"
		}
		return "## Run evidence\n\n- " + line + "\n\n"
	}
	pointer := "Full evidence: `report.html` (Run evidence) and `audit query evidence --bundle <this folder>`."
	if collapsed {
		return markdownSegments(evidenceCollapsed(f, e)) + " " + pointer + "\n\n"
	}
	var b strings.Builder
	b.WriteString("## Run evidence\n\n")
	for _, line := range evidenceBlock(f, e) {
		b.WriteString("- " + markdownSegments(line) + "\n")
	}
	b.WriteString("- " + pointer + "\n\n")
	return b.String()
}

// unitRow is one unit of the evidence section's units table with its counts by scope; the
// native unit has no scope counts.
type unitRow struct {
	Unit, Definition string
	Cells            []unitCell
}

type unitCell struct {
	Key   string
	Count evidence.Count
}

func evidenceUnits(e *evidence.Evidence) []unitRow {
	var rows []unitRow
	s := e.Exposure.Scopes
	scopes := []struct {
		name   string
		counts evidence.ScopeCounts
	}{{"all", s.All}, {"prod", s.Prod}, {"dev", s.Dev}, {"unknown", s.Unknown}}
	for _, u := range e.Exposure.Units {
		row := unitRow{Unit: u.Unit, Definition: u.Definition}
		for _, scope := range scopes {
			var c *evidence.Count
			switch u.Unit {
			case "affected_copies":
				c = &scope.counts.AffectedCopies
			case "advisory_associations":
				c = &scope.counts.AdvisoryAssociations
			case "affected_records":
				c = &scope.counts.AffectedRecords
			case "distinct_advisories":
				c = &scope.counts.DistinctAdvisories
			}
			if c != nil {
				row.Cells = append(row.Cells, unitCell{Key: scope.name + "." + u.Unit, Count: *c})
			}
		}
		rows = append(rows, row)
	}
	return rows
}

// countText is a count as the evidence section's cells show it.
func countText(c evidence.Count) string {
	covered := fmt.Sprintf(" (%d/%d projects)", c.ProjectsCovered, c.ProjectsTotal)
	if c.Value != nil {
		return strconv.Itoa(*c.Value) + covered
	}
	return "null: " + optional(c.Reason) + covered
}

// optional is a nullable text, or a dash.
func optional(s *string) string {
	if s == nil {
		return "—"
	}
	return *s
}

func optionalInt(n *int) string {
	if n == nil {
		return "null"
	}
	return strconv.Itoa(*n)
}

func optionalSize(n *int64) string {
	if n == nil {
		return "—"
	}
	return strconv.FormatInt(*n, 10) + " bytes"
}

// declaredText lists a member's declarations its lock lacks: none, or not captured for a
// bundle that predates the capture.
func declaredText(names []string) string {
	switch {
	case names == nil:
		return "not captured"
	case len(names) == 0:
		return "none"
	}
	return strings.Join(names, ", ")
}

// nativeLine is one project's native tool total in that tool's unit, with npm's reconciliation.
func nativeLine(n evidence.Native) string {
	tool := n.Tool
	if n.ToolVersion != nil {
		tool += " " + *n.ToolVersion
	}
	if n.PassScope != nil {
		tool += ", " + *n.PassScope + " pass"
	}
	line := "(" + tool + ") · "
	if n.Value != nil {
		line += strconv.Itoa(*n.Value) + " " + optional(n.Unit)
	} else {
		line += "null, " + optional(n.Reason)
		if n.Unit != nil {
			line += " (unit " + *n.Unit + ")"
		}
	}
	if n.Value != nil && n.Reason != nil {
		line += " · " + *n.Reason
	}
	if r := n.Reconciliation; r != nil {
		line += " · reconciliation: " + pluralize(r.AdvisoryEntries, "advisory entry", "advisory entries") + ", " +
			pluralize(r.DerivedEntries, "derived entry", "derived entries")
	}
	return line
}

// claimText is one source's claim on a disagreement row.
func claimText(c evidence.Claim) string {
	text := c.Source + " " + c.Advisory
	if c.Range != nil {
		text += " " + *c.Range
	}
	return text + " (" + c.RangeState + ") " + c.Claim
}

// feedText names a source's feed and its snapshot, or why it has none.
func feedText(f evidence.Feed) string {
	if f.Snapshot != nil {
		return f.Identity + " @ " + *f.Snapshot
	}
	return f.Identity + " · " + optional(f.SnapshotReason)
}

func acquiredText(a *evidence.Acquired) string {
	if a == nil {
		return "null (supplied_output)"
	}
	if a.From != nil {
		return *a.From + " to " + a.To + " (" + a.Basis + ")"
	}
	return "by " + a.To + " (" + a.Basis + ")"
}

// countEntry is one reason of a count map, in key order.
type countEntry struct {
	Reason string
	Count  int
}

func countEntries(m map[string]int) []countEntry {
	var out []countEntry
	for _, k := range slices.Sorted(maps.Keys(m)) {
		out = append(out, countEntry{k, m[k]})
	}
	return out
}

var evidenceFuncs = map[string]any{
	"evidenceBlock":    evidenceBlock,
	"evidenceUnits":    evidenceUnits,
	"countText":        countText,
	"optional":         optional,
	"optionalInt":      optionalInt,
	"optionalSize":     optionalSize,
	"nativeLine":       nativeLine,
	"declaredText":     declaredText,
	"claimText":        claimText,
	"feedText":         feedText,
	"acquiredText":     acquiredText,
	"countEntries":     countEntries,
	"capSources":       capList[evidence.SourceRow],
	"capDisagreements": capList[evidence.Disagreement],
	"capEdges":         capList[evidence.InconsistentEdge],
	"capLocks":         capList[evidence.ExcludedLock],
	"capNative":        capList[evidence.Native],
	"capNeeds":         capList[evidence.Need],
	"capOverlap":       capList[evidence.Overlap],
	"capNotCovered":    capList[evidence.NotCovered],
	"capPrecision":     capList[evidence.Precision],
	"capCounts":        capList[countEntry],
}
