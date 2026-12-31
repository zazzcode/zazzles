package report

import (
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func candidateGapCounts(gaps []model.CandidateGapSummary) map[string]int {
	counts := make(map[string]int)
	for _, gap := range gaps {
		counts[gap.Reason]++
	}
	return counts
}

func candidateReasonLabels(reasons []string) []string {
	labels := make([]string, len(reasons))
	for i, reason := range reasons {
		labels[i] = candidateReasonLabel(reason)
	}
	return labels
}

func candidateReasonLabel(reason string) string { return model.ReasonText(reason) }

// runtimeLines say what a project runs on today, and which schedule has the dates.
func runtimeLines(rt model.CandidateRuntimeSummary) []string {
	var lines []string
	current := "Current runtime: " + strings.TrimSpace(rt.Runtime+" "+rt.Current)
	if rt.Current == "" {
		current += " unbound"
	}
	if rt.CurrentSource != "" {
		current += " · source " + rt.CurrentSource
	}
	if rt.CurrentStatus != "" {
		current += " · " + statusLabel(rt.CurrentStatus)
	}
	if rt.CurrentEOL != "" {
		current += " · support ends " + rt.CurrentEOL
	}
	lines = append(lines, current)
	if rt.Schedule != "" {
		lines = append(lines, "Release schedule: "+rt.Schedule)
	}
	return lines
}

// shortLocation drops a trailing pnpm peer suffix: next@15.0.4(react@19) shows as next@15.0.4.
func shortLocation(location string) string {
	open := strings.Index(location, "(")
	if open <= 0 {
		return location
	}
	head := location[:open]
	if strings.ContainsAny(head, " /") && !strings.HasPrefix(head, "@") || strings.LastIndex(head, "@") <= 0 || strings.HasSuffix(head, "@") {
		return location
	}
	return head
}

// shortSelector shortens the location before the arrow of "from → name range".
func shortSelector(selector string) string {
	from, rest, ok := strings.Cut(selector, " → ")
	if !ok {
		return selector
	}
	return shortLocation(from) + " → " + rest
}
