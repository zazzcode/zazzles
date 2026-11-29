package report

import (
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// WriteSummary renders a CI-friendly overview using the same saved findings as HTML.
func WriteSummary(w io.Writer, f model.Findings) error {
	var b strings.Builder
	v := summarize(f)
	fmt.Fprintf(&b, "# Dependency audit · %s\n\n## Repository overview\n\nLayout: %s · Scope: %s · %s\n\n",
		markdown(f.Target), markdown(f.Layout), markdown(f.Scope), markdown(f.GeneratedAt))
	fmt.Fprintln(&b, "| Directory | Project | Language | Tool | Status | Advisories | Fixes |")
	fmt.Fprintln(&b, "| --- | --- | --- | --- | --- | --- | --- |")
	for _, p := range f.Projects {
		counts, fixes := "—", "—"
		if p.Status == "audited" {
			counts = countText(p.Counts)
			fixes = fmt.Sprint(fixCount(p.Libraries))
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s |\n", markdown(p.Dir),
			markdown(p.Name), markdown(p.Language), markdown(strings.TrimSpace(p.Tool.Name+" "+p.Tool.Version)), markdown(p.Status), counts, fixes)
	}
	fmt.Fprintf(&b, "\n## Findings\n\n%s. Production records: %d. Development-only records: %d.\n",
		countText(v.Counts), v.Prod, v.Dev)
	b.WriteString("\n### Critical and high libraries\n")
	for _, p := range f.Projects {
		for _, l := range p.Libraries {
			severity := ""
			for _, advisory := range l.Advisories {
				if advisory.Severity == "critical" || advisory.Severity == "high" && severity == "" {
					severity = advisory.Severity
				}
			}
			if severity != "high" && severity != "critical" {
				continue
			}
			fix := "no exact target"
			if l.Fix.Target != "" {
				fix = markdown(l.Fix.Package + " " + l.Fix.Target + " (" + l.Fix.Change + ")")
			}
			fmt.Fprintf(&b, "\n- %s · %s %s · %s · %s\n", markdown(p.Dir), markdown(model.CleanText(l.Name)),
				markdown(l.Version), markdown(severity), fix)
		}
	}
	b.WriteString("\n## Project status\n")
	for _, p := range f.Projects {
		if p.Status != "audited" {
			fmt.Fprintf(&b, "\n- %s · %s · %s · %s\n", markdown(p.Dir), markdown(p.Ecosystem), markdown(p.Status), markdown(p.Reason))
		}
	}
	if len(f.Limits) > 0 {
		b.WriteString("\n## Limits\n")
		for _, limit := range f.Limits {
			fmt.Fprintf(&b, "\n- %s\n", markdown(limit))
		}
	}
	if f.FailOn != "" {
		fmt.Fprintf(&b, "\n## Failure threshold · %s\n", markdown(f.FailOn))
		hits := f.GateHits()
		if len(hits) == 0 {
			b.WriteString("\nNo advisory met the threshold.\n")
		}
		for _, hit := range hits {
			note := ""
			if hit.Severity == "unknown" {
				note = " (unknown severity meets every threshold)"
			}
			fmt.Fprintf(&b, "\n- %s · %s · %s %s · %s · %s%s\n", markdown(hit.Dir), markdown(hit.Ecosystem),
				markdown(hit.Package), markdown(hit.Version), markdown(hit.ID), markdown(hit.Severity), note)
		}
	}
	fmt.Fprintf(&b, "\nSee [report.html](report.html) for details and [Dependency Audit rules](%s) for how to read the results.\n", rulesURL)
	_, err := io.WriteString(w, b.String())
	return err
}

func countText(c model.Counts) string {
	return fmt.Sprintf("%d critical · %d high · %d moderate · %d low · %d info · %d unknown",
		c.Critical, c.High, c.Moderate, c.Low, c.Info, c.Unknown)
}

func markdown(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r), r == ' ', r == '-', r == '.':
			b.WriteRune(r)
		case !unicode.IsPrint(r):
			continue
		default:
			fmt.Fprintf(&b, "&#%d;", r)
		}
	}
	return b.String()
}
