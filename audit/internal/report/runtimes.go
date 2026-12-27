package report

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// The report and summary.md render findings.runtimes as it is saved: every status, line, end,
// suggestion and limit shown is a field of the summary rows and declarations, the companion's
// runtime baselines or run.json's replay marker, formatted and never recomputed. The
// first-screen block is at most 4 lines; the runtime section holds the rows.

// Availability statements: what the lifecycle view lacks because it was not requested, failed,
// was skipped or predates lifecycle capture.
const (
	recommendationsNotRequested   = "recommendations not requested"
	recommendationProviderFailed  = "recommendation provider failed"
	recommendationProviderSkipped = "recommendation provider skipped"
	freshnessNotRequested         = "package freshness not requested"
	lifecycleNotRecorded          = "lifecycle not recorded (older bundle)"
)

// providerFailures are the candidate reasons a project records when the registry that serves
// the release metadata its recommendations need failed: it answered with an error or unreadable
// metadata, or it timed out.
var providerFailures = []string{"metadata_unavailable", "metadata_timeout"}

// providerSkips are the candidate reasons a project records when the registry was never asked
// for the release metadata: an offline run, or a replay whose saved inputs hold no answer
// (metadata_missing), and a lookup the run's limits stopped or a re-evaluation answered from
// inputs that lack the package (metadata_limit). A record the registry answered incompletely
// (metadata_incomplete) is neither a failure nor a skip.
var providerSkips = []string{"metadata_missing", "metadata_limit"}

// lifecycleMissing reports a bundle that recognizes a project but holds no findings.runtimes:
// one written before lifecycle capture.
func lifecycleMissing(f model.Findings) bool {
	return f.Runtimes == nil && slices.ContainsFunc(f.Projects, func(p model.Project) bool {
		return p.Status != "excluded" && runtimeRecorded(f, p.Ecosystem)
	})
}

// runtimeRecorded reports a project whose runtime the lifecycle of this bundle covers. Lifecycle
// capture began before Java was on the schedule, so a Java project counts only when it has a row.
func runtimeRecorded(f model.Findings, ecosystem string) bool {
	runtime := model.RuntimeOfEcosystem(ecosystem)
	return runtime != "" && (runtime != "java" || javaRecorded(f))
}

func javaRecorded(f model.Findings) bool {
	return f.Runtimes != nil && slices.ContainsFunc(f.Runtimes.Summary, func(row model.RuntimeRow) bool { return row.Runtime == "java" })
}

// RuntimeAvailability lists the availability statements that apply, in a fixed order: what the
// lifecycle view lacks because it was not requested, failed, was skipped or predates lifecycle
// capture. What Audit does not have yet for an ecosystem comes first.
func RuntimeAvailability(f model.Findings) []string {
	var out []string
	names, only := model.InventoryEcosystems(f.Projects)
	if len(names) > 0 {
		missing := "the support of the Java version and the age of the packages"
		if javaRecorded(f) {
			missing = "the vendor of the Java build and the age of the packages"
		}
		out = append(out, missing+" (not built yet for "+strings.Join(names, " and ")+")")
	}
	if only {
		return out // No option of the run adds anything.
	}
	if lifecycleMissing(f) {
		out = append(out, lifecycleNotRecorded)
	}
	if f.Run != nil {
		if enabled, _ := f.Run.CandidateOptions(); !enabled {
			out = append(out, recommendationsNotRequested)
		} else {
			if candidateReason(f, providerFailures) {
				out = append(out, recommendationProviderFailed)
			}
			if candidateReason(f, providerSkips) {
				out = append(out, recommendationProviderSkipped)
			}
		}
		if o := f.Run.Options; o != nil && !o.PackageFreshness {
			out = append(out, freshnessNotRequested)
		}
	}
	return out
}

// candidateReason reports a candidate assessment that recorded one of the reasons as an unknown,
// no-candidate or project reason.
func candidateReason(f model.Findings, reasons []string) bool {
	c := f.CandidateReport
	if c == nil {
		return false
	}
	return slices.ContainsFunc(reasons, func(reason string) bool {
		return c.UnknownReasons[reason] > 0 || c.NoCandidateReasons[reason] > 0 ||
			slices.ContainsFunc(c.Projects, func(p model.RemediationProject) bool { return slices.Contains(p.Reasons, reason) })
	})
}

// runtimeTallyLine is the worst status of each runtime with its row count by status.
func runtimeTallyLine(r *model.Runtimes) []segment {
	line := []segment{words("Runtime status: ")}
	for i, t := range r.Tallies() {
		if i > 0 {
			line = append(line, words("; "))
		}
		line = append(line, code(t.Runtime), words(" "), code(t.Worst), words(" ("))
		first := true
		for _, status := range model.RuntimeStatuses {
			if n := t.ByStatus[status]; n > 0 {
				if !first {
					line = append(line, words(", "))
				}
				first = false
				line = append(line, words(strconv.Itoa(n)+" "), code(status))
			}
		}
		line = append(line, words(" of "+quantity(t.Rows, "row")+")"))
		if t.Open > 0 {
			line = append(line, words(", with a level that is not known in "+quantity(t.Open, "row")))
		}
	}
	return append(line, words("."))
}

// shortDigest is a SHA-256 as `sha256:` and its first 8 hex digits.
func shortDigest(sha256 string) string {
	if len(sha256) > 8 {
		sha256 = sha256[:8]
	}
	return "sha256:" + sha256
}

// assessmentMarker states whether the lifecycle was assessed fresh or replayed, when, on which
// schedule and how old it was; with a candidate assessment, its time and schedule beside it.
func assessmentMarker(f model.Findings, full bool) []segment {
	r := f.Runtimes
	marker := []segment{words("Lifecycle assessed "), code(r.AssessedAt), words(", ")}
	state, by := f.RuntimeContext.Assessment()
	marker = append(marker, code(state))
	if by != "" {
		marker = append(marker, words(" by "), code(by))
	}
	marker = append(marker, words(", on schedule "))
	marker = append(marker, scheduleSegments(r.Schedule.ID, r.Schedule.SHA256, full)...)
	if r.Schedule.AgeDays != nil {
		marker = append(marker, words(", "+quantity(*r.Schedule.AgeDays, "day")+" old"))
	}
	if slices.ContainsFunc(r.Limits, func(l string) bool { return strings.HasPrefix(l, "schedule_stale:") }) {
		marker = append(marker, words(", stale (over 90 days)"))
	}
	if baseline := firstBaseline(f.CandidateReport); f.RuntimeContext != nil && f.RuntimeContext.CandidateAssessedAt != "" || baseline != nil {
		marker = append(marker, words("; recommendations assessed "))
		if ctx := f.RuntimeContext; ctx != nil && ctx.CandidateAssessedAt != "" {
			marker = append(marker, code(ctx.CandidateAssessedAt))
		} else {
			marker = append(marker, words("at an unrecorded time"))
		}
		if baseline != nil && baseline.ScheduleID != "" {
			marker = append(marker, words(" on schedule "))
			marker = append(marker, scheduleSegments(baseline.ScheduleID, baseline.ScheduleSHA256, full)...)
		}
	}
	return append(marker, words("."))
}

func scheduleSegments(id, sha256 string, full bool) []segment {
	out := []segment{code(id)}
	if sha256 == "" {
		return out
	}
	if full {
		return append(out, words(" "), code("sha256:"+sha256))
	}
	return append(out, words(" "), code(shortDigest(sha256)))
}

// firstBaseline is the first runtime baseline of the candidate assessment; every baseline of a
// bundle names the same saved schedule.
func firstBaseline(c *model.CandidateOverview) *model.CandidateRuntimeSummary {
	if c == nil || len(c.Runtimes) == 0 {
		return nil
	}
	return &c.Runtimes[0]
}

// runtimeBlock is the first-screen block's lines, without the closing pointer each view adds:
// the worst status per runtime, the assessment marker and the availability statements. It is
// empty for a bundle without lifecycle evidence and without a recognized project.
func runtimeBlock(f model.Findings) [][]segment {
	var lines [][]segment
	if f.Runtimes != nil {
		lines = append(lines, runtimeTallyLine(f.Runtimes), assessmentMarker(f, false))
	}
	if statements := RuntimeAvailability(f); len(statements) > 0 {
		lines = append(lines, []segment{words("Not available: " + strings.Join(statements, "; ") + ".")})
	}
	if f.Runtimes == nil && !lifecycleMissing(f) {
		return nil
	}
	return lines
}

// summaryRuntime is summary.md's runtime block, full or collapsed to one line.
func summaryRuntime(f model.Findings, collapsed bool) string {
	lines := runtimeBlock(f)
	if len(lines) == 0 {
		return ""
	}
	pointer := "Full lifecycle: `report.html` (Runtime lifecycle) and `audit query runtime --bundle <this folder>`."
	if collapsed {
		parts := make([]string, 0, len(lines))
		for _, line := range lines {
			parts = append(parts, strings.TrimSuffix(markdownSegments(line), "."))
		}
		if warnings := summaryFallbackWarnings(f.CandidateReport, true); warnings != "" {
			parts = append(parts, warnings)
		}
		return "Runtime lifecycle, collapsed to fit 60,000 bytes: " + strings.Join(parts, "; ") + ". " + pointer + "\n\n"
	}
	var b strings.Builder
	b.WriteString("## Runtime lifecycle\n\n")
	for _, line := range lines {
		b.WriteString("- " + markdownSegments(line) + "\n")
	}
	b.WriteString("- " + pointer + "\n\n")
	b.WriteString(summaryFallbackWarnings(f.CandidateReport, false))
	b.WriteString(summaryAttentionRows(f))
	return b.String()
}

// summaryRowsShown is how many rows needing attention summary.md lists below its runtime block.
const summaryRowsShown = 10

// summaryFallbackWarnings lists fallback evidence once per project regardless of its row status.
func summaryFallbackWarnings(report *model.CandidateOverview, collapsed bool) string {
	if report == nil {
		return ""
	}
	var lines []string
	count := 0
	for _, b := range report.Runtimes {
		if warning := fallbackProjectionWarning(b.FallbackProjection); warning != "" {
			count++
			if !collapsed && len(lines) < summaryRowsShown {
				line := []segment{code(b.Project), words(" Python fallback "), code(b.Fallback), words(" · " + warning + ".")}
				lines = append(lines, "- "+markdownSegments(line))
			}
		}
	}
	if count == 0 {
		return ""
	}
	if collapsed {
		return quantity(count, "Python fallback projection warning")
	}
	if rest := count - len(lines); rest > 0 {
		lines = append(lines, "- "+quantity(rest, "more fallback warning")+".")
	}
	return strings.Join(lines, "\n") + "\n\n"
}

// needsAttention reports a summary row whose status is not supported: eol, ending or unknown.
func needsAttention(row model.RuntimeRow) bool { return row.Status != "supported" }

// summaryAttentionRows lists, below summary.md's runtime block, the first rows needing attention
// in summary order, in the terms of the report's runtime section: affected root, runtime,
// environment and context, status with its reasons and the conflict mark, the governing lines'
// ends with their precision, the suggested line, the first declaration source, the evaluation
// runtime with the first blocker, and the missing evidence. A declaration is named by its
// location alone: its text, which may be hostile markup, stays in the report and the query. The rest are counted with a pointer
// to the query. It is empty when no row needs attention.
func summaryAttentionRows(f model.Findings) string {
	r := f.Runtimes
	if r == nil {
		return ""
	}
	var rows []model.RuntimeRow
	for _, row := range r.Summary {
		if needsAttention(row) {
			rows = append(rows, row)
		}
	}
	if len(rows) == 0 {
		return ""
	}
	declarations := r.DeclarationsByID()
	var b strings.Builder
	b.WriteString("Rows needing attention (`eol`, `ending` or `unknown`): " + strconv.Itoa(len(rows)) + " of " +
		quantity(len(r.Summary), "row") + ".\n\n")
	for _, row := range rows[:min(len(rows), summaryRowsShown)] {
		b.WriteString("- " + markdownSegments(attentionRow(row, declarations, f.CandidateReport.RuntimeBaseline(row.Project, row.Runtime))) + "\n")
	}
	if rest := len(rows) - summaryRowsShown; rest > 0 {
		b.WriteString("- " + strconv.Itoa(rest) + " more: `audit query runtime --bundle <this folder>`.\n")
	}
	b.WriteString("\n")
	return b.String()
}

// attentionRow is one summary row as summary.md lists it. A field the row lacks is left out,
// except the evaluation runtime, which reads "not evaluated" without a baseline, and the
// blockers, which read "no blockers" beside one.
func attentionRow(row model.RuntimeRow, declarations map[string]model.RuntimeDeclaration, baseline *model.CandidateRuntimeSummary) []segment {
	line := []segment{code(row.Project), words(" "), code(row.Runtime), words(" "), code(row.Environment)}
	if row.Context != "" {
		line = append(line, words(" "), code(row.Context))
	}
	line = append(line, words(": "), code(row.Status))
	if len(row.Reasons) > 0 {
		line = append(line, words(" ("), code(strings.Join(row.Reasons, ", ")), words(")"))
	}
	if row.Conflict {
		line = append(line, words(", conflict"))
	}
	line = append(line, words("; end "))
	if len(row.Lines) == 0 {
		line = append(line, words("not listed"))
	}
	for i, l := range row.Lines {
		if i > 0 {
			line = append(line, words(", "))
		}
		line = append(line, code(lineEnd(l.Line, l.End, l.Precision, l.Provisional)))
	}
	if row.Suggested == "" {
		line = append(line, words("; no suggested line"))
	} else {
		line = append(line, words("; suggested "), code(row.Suggested))
		if row.SuggestedEnd != "" {
			line = append(line, words(" until "), code(row.SuggestedEnd))
		}
		if row.SuggestedReason != "" {
			line = append(line, words(" ("), code(row.SuggestedReason), words(")"))
		}
	}
	if row.Fallback != "" {
		line = append(line, words("; fallback "), code(row.Fallback))
		if row.FallbackEnd != "" {
			line = append(line, words(" until "), code(row.FallbackEnd))
		}
	}
	if row.Vendor != "" {
		line = append(line, words("; vendor "+vendorText(row.Vendor)))
	}
	for _, page := range row.Sources {
		line = append(line, words("; status from "+page.URL+", read "), code(page.Retrieved))
	}
	var sources []string
	for _, id := range row.Declarations {
		if d, ok := declarations[id]; ok {
			sources = append(sources, sourceLocation(d))
		}
	}
	line = append(line, firstOf("; source ", sources)...)
	if baseline == nil {
		line = append(line, words("; not evaluated"))
	} else {
		line = append(line, words("; evaluated "), code(evaluationRuntime(baseline)))
		line = append(line, words("; target "))
		if baseline.Recommended == "" {
			line = append(line, words("none"))
		} else {
			line = append(line, code(baseline.Recommended))
			if baseline.RecommendedReason != "" {
				line = append(line, words(" ("), code(baseline.RecommendedReason), words(")"))
			}
		}
		if baseline.Fallback != "" {
			line = append(line, words(", fallback "), code(baseline.Fallback))
		}
		var blockers []string
		for _, b := range baseline.Blockers {
			blockers = append(blockers, blockerText(b))
		}
		if len(blockers) == 0 {
			line = append(line, words("; no blockers"))
		}
		line = append(line, firstOf("; blockers ", blockers)...)
	}
	if len(row.Limits) > 0 {
		line = append(line, words("; missing "), code(strings.Join(row.Limits, ", ")))
	}
	return append(line, words("."))
}

// vendorText is a row's vendor code in words.
func vendorText(vendor string) string { return strings.ReplaceAll(vendor, "_", " ") }

// firstOf is a label, the first item and a count of the rest, or nothing for no item.
func firstOf(label string, items []string) []segment {
	if len(items) == 0 {
		return nil
	}
	out := []segment{words(label), code(items[0])}
	if len(items) > 1 {
		out = append(out, words(" and "+strconv.Itoa(len(items)-1)+" more"))
	}
	return out
}

// runtimeSection is the report's runtime lifecycle section.
type runtimeSection struct {
	Recorded     bool
	Marker       []segment
	Availability []string
	Rows         capped[runtimeRowView]
	Limits       []string
}

// runtimeRowView is one summary row as the section shows it: the key, the status with its
// reasons, the governing lines' ends, the suggested line with its reason and the fallback, the
// declarations collapsed to the first, the project's evaluation runtime with the baseline's
// target and fallback, its blockers, and the row's limits. A Java row also has its vendor and
// the pages that its status rests on.
type runtimeRowView struct {
	Project, Runtime, Environment, Context, Status string
	Conflict                                       bool
	Reasons, Ends, Limits                          []string
	Suggested, SuggestedReason, Fallback           string
	Vendor                                         string
	Pages                                          []model.RuntimeSource
	Sources                                        capped[string]
	Evaluation                                     string
	Blockers                                       capped[string]
}

// blockersShown is how many blockers a row names before collapsing the rest.
const blockersShown = 3

func newRuntimeSection(f model.Findings) runtimeSection {
	s := runtimeSection{Availability: RuntimeAvailability(f)}
	r := f.Runtimes
	if r == nil {
		return s
	}
	s.Recorded, s.Marker, s.Limits = true, assessmentMarker(f, true), r.Limits
	declarations := r.DeclarationsByID()
	rows := make([]runtimeRowView, 0, len(r.Summary))
	for _, row := range r.Summary {
		view := runtimeRowView{Project: row.Project, Runtime: row.Runtime, Environment: row.Environment, Context: row.Context,
			Status: row.Status, Conflict: row.Conflict, Reasons: row.Reasons, Limits: row.Limits,
			Vendor: vendorText(row.Vendor), Pages: row.Sources}
		for _, line := range row.Lines {
			view.Ends = append(view.Ends, lineEnd(line.Line, line.End, line.Precision, line.Provisional))
		}
		view.Suggested, view.SuggestedReason = lineUntil(row.Suggested, row.SuggestedEnd), row.SuggestedReason
		view.Fallback = lineUntil(row.Fallback, row.FallbackEnd)
		var sources []string
		for _, id := range row.Declarations {
			if d, ok := declarations[id]; ok {
				sources = append(sources, declarationSource(d))
			}
		}
		view.Sources = capFirst(sources)
		view.Evaluation = "not evaluated"
		if baseline := f.CandidateReport.RuntimeBaseline(row.Project, row.Runtime); baseline != nil {
			view.Evaluation = evaluationRuntime(baseline) + "; " + targetText(baseline)
			var blockers []string
			for _, b := range baseline.Blockers {
				blockers = append(blockers, blockerText(b))
			}
			view.Blockers = capShown(blockers, blockersShown)
		}
		rows = append(rows, view)
	}
	s.Rows = capList(rows)
	return s
}

// lineEnd is a governing line and its end with the end's precision when it is not a day.
func lineEnd(line, end, precision string, provisional bool) string {
	if end == "" {
		return line + ": end not listed"
	}
	out := line + ": " + end
	if precision != "" && precision != "day" {
		out += " (" + precision + ")"
	}
	if provisional {
		out += ", provisional"
	}
	return out
}

// declarationSource names a declaration's file and line, field and text, or the measured
// release and the option that supplied it.
func declarationSource(d model.RuntimeDeclaration) string {
	if d.File == "" {
		return fmt.Sprintf("%s %s (%s)", d.Source, d.Declaration, d.Binding)
	}
	at := d.File
	if d.Line > 0 {
		at += ":" + strconv.Itoa(d.Line)
	}
	out := strings.Join(slices.DeleteFunc([]string{at, d.Field, d.Declaration}, func(s string) bool { return s == "" }), " ") +
		" (" + d.Source + ", " + d.Binding + ")"
	if len(d.Limits) > 0 {
		out += " · " + strings.Join(d.Limits, ", ")
	}
	return out
}

// sourceLocation names where a declaration is, its file and line and field, or the option that
// supplied a measured release, with its source and binding, without the declared text, which
// the report's section and audit query runtime --declarations carry.
func sourceLocation(d model.RuntimeDeclaration) string {
	if d.File == "" {
		return fmt.Sprintf("%s (%s)", d.Source, d.Binding)
	}
	at := d.File
	if d.Line > 0 {
		at += ":" + strconv.Itoa(d.Line)
	}
	return strings.Join(slices.DeleteFunc([]string{at, d.Field}, func(s string) bool { return s == "" }), " ") +
		" (" + d.Source + ", " + d.Binding + ")"
}

// evaluationRuntime is the runtime a project's recommendations were evaluated on and the
// current release with its basis.
func evaluationRuntime(b *model.CandidateRuntimeSummary) string {
	evaluated := b.Evaluated
	if evaluated == "" {
		evaluated = "none"
	}
	current := b.Current
	if current == "" {
		current = "unbound"
	}
	out := b.Runtime + " " + evaluated + " (current " + current
	if b.CurrentBasis != "" {
		out += ", " + b.CurrentBasis
	}
	return out + ")"
}

// lineUntil is a line and its end, "" for no line.
func lineUntil(line, end string) string {
	if line == "" || end == "" {
		return line
	}
	return line + " until " + end
}

// targetText is a baseline's target line with its reason and its fallback line, in the
// companion's terms.
func targetText(b *model.CandidateRuntimeSummary) string {
	out := "no target"
	if b.Recommended != "" {
		out = "target " + b.Recommended
		if b.RecommendedReason != "" {
			out += " (" + b.RecommendedReason + ")"
		}
	}
	if b.Fallback != "" {
		out += ", fallback " + b.Fallback
		if warning := fallbackProjectionWarning(b.FallbackProjection); warning != "" {
			out += " · " + warning
		}
	}
	return out
}

// fallbackProjectionWarning describes blocker and uncertainty evidence separately from evaluation.
func fallbackProjectionWarning(p *model.CandidateRuntimeProjection) string {
	if p == nil {
		return ""
	}
	uncertain := p.Status == "unknown" || len(p.Limits) > 0
	if p.BlockerCount > 0 {
		warning := "fallback projection has " + quantity(p.BlockerCount, "blocker")
		if uncertain {
			warning += " and uncertain evidence"
		}
		return warning
	}
	if uncertain {
		return "fallback projection uncertain"
	}
	return ""
}

func blockerText(b model.CandidateRuntimeImpact) string {
	subject := strings.TrimSpace(b.Package + " " + b.Version)
	if subject == "" {
		subject = b.Location
	}
	out := subject + " requires " + b.Requires
	if b.ProjectionLine != "" {
		out = "projected Python " + b.ProjectionLine + ", " + out
	}
	if b.Reason != "" {
		out += " (" + b.Reason + ")"
	}
	return out
}

// capFirst keeps the first item shown and collapses the rest.
func capFirst(items []string) capped[string] { return capShown(items, 1) }

func capShown(items []string, n int) capped[string] {
	if len(items) <= n {
		return capped[string]{Shown: items}
	}
	return capped[string]{Shown: items[:n], Rest: items[n:]}
}
