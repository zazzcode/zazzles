package report

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// SummaryLimit is the hard cap of summary.md in bytes, below the 65,536-character limit of a
// pull-request comment.
const SummaryLimit = 60_000

// WriteSummary renders summary.md for a bundle without a digest.
func WriteSummary(w io.Writer, f model.Findings) error { return WriteSummaryEvidence(w, f, nil, nil) }

// WriteSummaryEvidence renders summary.md, the report's first screen in Markdown: the digest's
// verdict, run conditions, its action tables and Left open, written by the digest's own functions,
// with the threshold result, the coverage lines the digest does not carry, the evidence block
// and the runtime block; e is nil when no evidence was built, or a stand-in naming why evidence.json was not
// written.
func WriteSummaryEvidence(w io.Writer, f model.Findings, d *Digest, e *evidence.Evidence) error {
	if d == nil {
		_, err := io.WriteString(w, summaryWithoutDigest(f, e))
		return err
	}
	_, err := io.WriteString(w, fittedSummary(f, d, e))
	return err
}

// Rule: when the summary exceeds its cap, development rows collapse by the digest's overflow
// rules 1 and 2, then development rows with commands collapse, then the evidence, support,
// Python pin and runtime blocks each collapse to one line. Workspace member rows are cut before action rows in digest order, then
// Left open lines from the end.
func fittedSummary(f model.Findings, d *Digest, e *evidence.Evidence) string {
	f = runtimesThatStay(f, d)
	none := digest.Cut{KeepRows: -1, KeepLines: -1}
	for level := digest.CollapseDigest; level <= digest.CollapseCommands; level++ {
		cut := none
		cut.Level = level
		if text := summaryText(f, d, cut, summaryEvidence(f, e, false)+summarySupport(f, false)+summaryNeeds(f, false)+summaryRuntime(f, false)); len(text) <= SummaryLimit {
			return text
		}
	}
	block := summaryEvidence(f, e, true) + summarySupport(f, true) + summaryNeeds(f, true) + summaryRuntime(f, true)
	members := d.Header.MemberRows()
	cut := digest.Cut{Level: digest.CollapseCommands, KeepRows: -1, KeepLines: -1, OmitMembers: members}
	fits := func(c digest.Cut) bool { return len(summaryText(f, d, c, block)) <= SummaryLimit }
	if !fits(cut) {
		sections := digest.RenderSectionsCut(d.Header, d.Records, cut)
		rows := 0
		for _, p := range sections.Projects {
			rows += len(p.Rows)
		}
		cut.KeepRows = largest(rows, func(n int) bool { c := cut; c.KeepRows = n; return fits(c) })
		if !fits(cut) {
			cut.KeepLines = largest(len(sections.Left), func(n int) bool { c := cut; c.KeepLines = n; return fits(c) })
		}
	}
	keptMembers := largest(members, func(n int) bool { c := cut; c.OmitMembers = members - n; return fits(c) })
	cut.OmitMembers = members - keptMembers
	return summaryText(f, d, cut, block)
}

// largest is the largest n in [0, limit] for which ok holds, ok being monotone; 0 when none.
func largest(limit int, ok func(int) bool) int {
	low, high := 0, limit
	for low < high {
		mid := (low + high + 1) / 2
		if ok(mid) {
			low = mid
		} else {
			high = mid - 1
		}
	}
	return low
}

func summaryTitle(b *strings.Builder, f model.Findings) {
	b.WriteString("# Dependency audit summary\n\n")
	line := digest.CodeSpan(f.Target)
	if f.TargetRevision != "" {
		line += " · revision " + digest.CodeSpan(f.TargetRevision)
	}
	b.WriteString(line + " · generated " + digest.CodeSpan(f.GeneratedAt) + "\n\n")
}

// summaryText is summary.md for one cut; block is the evidence, support and runtime blocks as the cut
// shows them.
func summaryText(f model.Findings, d *Digest, cut digest.Cut, block string) string {
	s := digest.RenderSectionsCut(d.Header, d.Records, cut)
	var b strings.Builder
	summaryTitle(&b, f)
	b.WriteString(s.Verdict)
	b.WriteString(s.Conditions)
	summaryThreshold(&b, f, d)
	b.WriteString(s.MemberTables)
	if s.Order != "" {
		b.WriteString(s.Order + "\n")
	}
	for _, p := range s.Projects {
		b.WriteString(p.Table)
	}
	b.WriteString(s.LeftOpen)
	b.WriteString(s.Publisher)
	summaryCoverage(&b, f)
	b.WriteString(block)
	var omitted []string
	for _, part := range []struct {
		n    int
		noun string
	}{{s.OmittedDev, "development row"}, {s.OmittedProd, "production row"}, {s.OmittedUnknown, "row of unknown scope"},
		{s.OmittedLines, "Left open line"}, {cut.OmitMembers, "workspace member row"}} {
		if part.n > 0 {
			omitted = append(omitted, digest.Quantity(part.n, part.noun))
		}
	}
	b.WriteString("Detail: `digest.md`")
	if s.OwnPlan {
		b.WriteString(" (commands and notes)")
	}
	b.WriteString(", `report.html` (evidence) and `audit query <subcommand> --bundle <this folder>`. ")
	if len(omitted) == 0 && s.PublisherCollapsed {
		b.WriteString("Omitted to fit 60,000 bytes: no row or line.")
	} else if len(omitted) == 0 {
		b.WriteString("Omitted to fit 60,000 bytes: none.")
	} else {
		b.WriteString("Omitted to fit 60,000 bytes: " + strings.Join(omitted, ", ") + "; they are in `digest.md`.")
	}
	if s.PublisherCollapsed {
		b.WriteString(" The packages under Publisher advisories are left out for size; they are in `report.html`.")
	}
	if cut.OmitMembers > 0 {
		b.WriteString(" Full member tables are in `digest.md` and `report.html`.")
	}
	if s.DigestHidden > 0 {
		b.WriteString(" The digest's overflow rules hid " + digest.Quantity(s.DigestHidden, "more row or line") + "; its `## Not shown` names the query that lists them.")
	}
	b.WriteString("\n")
	return b.String()
}

// summaryWithoutDigest is summary.md for a bundle whose digest was not written: the run
// conditions held in findings.json, the threshold and the coverage lines.
func summaryWithoutDigest(f model.Findings, e *evidence.Evidence) string {
	var b strings.Builder
	summaryTitle(&b, f)
	b.WriteString("## Verdict\n\nNo digest for this bundle, so affected copies and actions are not stated. `report.html` lists the findings.\n\n")
	publishers := digest.NewPublisherText(f)
	b.WriteString(publishers.Verdict + "\n\n")
	b.WriteString("## Run conditions\n\n")
	if notice := runOptionsNotice(f); notice != "" {
		b.WriteString("- " + notice + "\n")
	}
	for _, line := range releaseAgeLines(f.Projects, f.CandidateReport) {
		labels := make([]string, 0, len(line.Labels))
		for _, label := range line.Labels {
			labels = append(labels, digest.CodeSpan(label.Dir)+" ("+digest.CodeText(label.Ecosystem)+")")
		}
		b.WriteString("- " + strings.Join(labels, ", ") + ": " + line.Markdown + "\n")
	}
	if f.AdvisoryDetails == "offline" {
		b.WriteString("- Advisory detail: not fetched (offline).\n")
	}
	b.WriteString("- " + digest.PublisherTerm + ": " + publishers.Condition + "\n")
	b.WriteString("- Limits: " + limitsText(f.Limits) + ".\n\n")
	summaryThreshold(&b, f, nil)
	b.WriteString(publishers.Section())
	summaryCoverage(&b, f)
	b.WriteString(summaryEvidence(f, e, false))
	b.WriteString(summarySupport(f, false))
	b.WriteString(summaryNeeds(f, false))
	b.WriteString(summaryRuntime(f, false))
	b.WriteString("Detail: `report.html` (evidence), `findings.json` and `audit query <subcommand> --bundle <this folder>`. Omitted to fit 60,000 bytes: none.\n")
	return b.String()
}

func limitsText(limits []string) string {
	if len(limits) == 0 {
		return "none"
	}
	spans := make([]string, len(limits))
	for i, l := range limits {
		spans[i] = digest.CodeSpan(l)
	}
	return strings.Join(spans, "; ")
}

// summaryThreshold states the --fail-on result: whether the advisory-severity comparison that
// sets the exit code was reached, and by scope the affected copies whose band is at or above
// the threshold.
func summaryThreshold(b *strings.Builder, f model.Findings, d *Digest) {
	if f.FailOn == "" {
		return
	}
	b.WriteString("## Failure threshold\n\n")
	result := "not reached"
	if len(f.GateHits()) > 0 {
		result = fmt.Sprintf("reached (exit code %d)", f.ExitCode())
	}
	fmt.Fprintf(b, "Threshold %s: %s.\n", digest.CodeSpan(f.FailOn), result)
	scopes := map[string]int{}
	// Rule: a zero is a count when a project without affected copies had its copies computed.
	available := d != nil && (len(d.Copies) > 0 ||
		slices.ContainsFunc(d.Header.Projects, func(p digest.ProjectHeader) bool { return p.CopiesComputed && !p.LeftOut() }))
	label := "Affected copies at or above it"
	if d != nil && d.Header.Selection != nil {
		label = "Whole-project affected copies at or above it"
		for _, project := range d.Header.Projects {
			for scope, bands := range project.Table {
				for band, count := range bands {
					if model.SeverityRank(band) >= model.SeverityRank(f.FailOn) {
						scopes[scope] += count
					}
				}
			}
		}
	} else if d != nil {
		for _, copy := range d.Copies {
			if model.SeverityRank(copy.Band) >= model.SeverityRank(f.FailOn) {
				scopes[copy.Scope]++
			}
		}
	}
	if !available {
		b.WriteString(label + ": copies not counted.\n\n")
		return
	}
	// Rule: copies of unknown band meet every threshold, as the gate counts them.
	b.WriteString(label + ": " + digest.ScopeSplit(f.Scope, scopes) + ", unknown band included.")
	var out []digest.ProjectHeader
	for _, p := range d.Header.Projects {
		if p.LeftOut() {
			out = append(out, p)
		}
	}
	if len(out) > 0 {
		b.WriteString(" Copies not counted for " + digest.ProjectNames(out) + ".")
	}
	b.WriteString("\n\n")
}

// summaryCoverage lists the projects that were not audited and those whose candidate coverage
// is incomplete.
func summaryCoverage(b *strings.Builder, f model.Findings) {
	var lines []string
	for _, p := range f.Projects {
		if p.Status != "audited" {
			line := "- " + digest.CodeSpan(p.Dir) + " (" + digest.CodeText(p.Ecosystem) + "): " + digest.CodeText(p.Status)
			if reason := model.ReaderReason(p); reason != "" {
				if model.EcosystemOf(p.Ecosystem).NeedsInventory() {
					// These reasons are whole sentences, and the line ends with a period of its own.
					reason = strings.TrimSuffix(reason, ".")
				}
				line += ", " + digest.CodeSpan(reason)
			}
			lines = append(lines, line+".")
		}
	}
	if c := f.CandidateReport; c != nil {
		for _, p := range c.Projects {
			if p.Candidates == "computed" {
				continue
			}
			line := "- " + digest.CodeSpan(p.Dir) + " (" + digest.CodeText(p.Ecosystem) + "): candidate coverage " + digest.CodeText(candidateCoverage(f.Projects, p))
			lines = append(lines, line+".")
		}
	}
	if len(lines) == 0 {
		return
	}
	b.WriteString("## Coverage\n\n" + strings.Join(lines, "\n") + "\n\n")
}

func quantity(n int, unit string) string {
	if n != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s", n, unit)
}

// pluralize picks the singular or plural phrase for n.
func pluralize(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}
