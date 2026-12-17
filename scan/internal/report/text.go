package report

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Text renders entry coverage and the same contextual finding statuses as other exports.
func Text(w io.Writer, r *analysis.AnalysisReport) {
	Enrich(r)
	fmt.Fprintf(w, "entries: %d result records: %d\n", len(r.Entries), len(r.Uses))
	for _, line := range sensitiveFieldLines(r.SensitiveFields) {
		fmt.Fprintf(w, "sensitive fields: %s\n", line)
	}
	// Settings come first, with the full lines of their records.
	settings := textSettings(settingsWriter{
		printf: func(format string, args ...any) { fmt.Fprintf(w, format, args...) },
		record: func(i int) {
			if r.Findings[i].GroupedInto == "" {
				textRecord(w, r.Uses[i], r.Findings[i])
			}
		},
	}, r)
	entries := append([]analysis.EntryPoint(nil), r.Entries...)
	sort.Slice(entries, func(i, j int) bool {
		a, b := EntryLabel(entries[i]), EntryLabel(entries[j])
		if a != b {
			return a < b
		}
		return entries[i].ID < entries[j].ID
	})
	seen := map[string]bool{}
	for _, e := range entries {
		seen[e.ID] = true
		v := entryDetails(r, e)
		fmt.Fprintf(w, "entry %s %s [%s] %s:%d\n", e.ID, v.Label, e.Kind, e.Location.Span.File, e.Location.Span.StartLine)
		for _, d := range v.Details {
			fmt.Fprintf(w, "  %s: %s\n", d.Label, d.Value)
		}
		for _, g := range r.EntryGaps(e.ID) {
			fmt.Fprintf(w, "  gap %s: %s\n", g.Kind, g.Detail)
		}
	}
	for i, u := range r.Uses {
		if !seen[u.EntryID] {
			fmt.Fprintf(w, "entry %s: unresolved entry association\n", u.EntryID)
			seen[u.EntryID] = true
		}
		f := r.Findings[i]
		if f.GroupedInto != "" || settings[u.ID] {
			continue
		}
		textRecord(w, u, f)
	}
	for _, m := range r.CheckMatches {
		fmt.Fprintf(w, "check %s entry=%s context=%s uses=%d\n", m.CheckID, m.EntryID, m.InvocationContextID, m.UseCount)
	}
	for _, p := range r.Practice {
		at := ""
		if len(p.Evidence) > 0 {
			at = fmt.Sprintf("%s:%d", p.Evidence[0].Span.File, p.Evidence[0].Span.StartLine)
		}
		fmt.Fprintf(w, "practice %s [%s] %s %s: %s\n", p.Check, p.Status, at, p.Title, p.Detail)
	}
	for _, g := range r.Gaps {
		fmt.Fprintf(w, "gap %s %s:%d %s\n", g.Kind, g.At.File, g.At.StartLine, g.Detail)
	}
}

// textRecord writes the lines of one displayed record.
func textRecord(w io.Writer, u analysis.CandidateUse, f analysis.Finding) {
	fmt.Fprintf(w, "%s: %s [%s]\n%s\nentry=%s context=%s %s %s:%d sources=%d gaps=%d judge=%s\n", f.RecordType, f.Title, f.Status, f.Summary, u.EntryID, u.InvocationContextID, u.Kind, u.Sink.Span.File, u.Sink.Span.StartLine, len(u.Dependencies), len(u.Gaps), u.Assessment.Status)
	fmt.Fprintf(w, "assessment=%s (%s) blocking=%d linked=%d\n", f.AssessmentState, assessmentLabel(f.AssessmentState), len(f.BlockingEvidence), len(f.LinkedUseIDs))
	if len(u.SensitiveFieldEntries) > 0 {
		fmt.Fprintf(w, "sensitive-field-entries=%s\n", strings.Join(u.SensitiveFieldEntries, ","))
	}
	if m := f.ModelResolved; m != nil {
		fmt.Fprintf(w, "model-resolved=%s/%s versions=%s cited=%s\n", m.Provider, m.Model, strings.Join(m.QuestionVersions, ","), strings.Join(m.CitedIDs, "; "))
	}
	if u.Check != nil {
		fmt.Fprintf(w, "check=%s finding=%s protection=%s blockers=%d\n", u.Check.ID, u.Assessment.FindingStatus, u.Assessment.Protection, len(u.Assessment.BlockingGaps))
	}
}
