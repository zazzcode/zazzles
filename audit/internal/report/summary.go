package report

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// WriteSummary renders a CI-friendly overview using the same saved findings as HTML.
func WriteSummary(w io.Writer, f model.Findings) error {
	var b strings.Builder
	totals := repositoryTotals(f)
	fmt.Fprintf(&b, "# Dependency audit · %s\n\n## Repository overview\n\nLayout: %s · Scope: %s · %s\n\n",
		markdown(f.Target), markdown(f.Layout), markdown(f.Scope), markdown(f.GeneratedAt))
	if notice := runOptionsNotice(f); notice != "" {
		b.WriteString(notice + "\n\n")
	}
	fmt.Fprintln(&b, "| Directory | Project | Language | Tool | Status | Advisories | Fixes |")
	fmt.Fprintln(&b, "| --- | --- | --- | --- | --- | --- | --- |")
	for _, p := range f.Projects {
		counts, fixes := "—", "—"
		if p.Status == "audited" || len(p.Libraries) > 0 {
			c := projectCounts(p)
			counts = countText(c.Critical, c.High, c.Moderate, c.Low, c.Info, c.Unknown)
			fixes = fmt.Sprint(fixCount(p.Libraries))
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s |\n", markdown(p.Dir),
			markdown(p.Name), markdown(p.Language), markdown(strings.TrimSpace(p.Tool.Name+" "+p.Tool.Version)), markdown(p.Status), counts, fixes)
	}
	summarizeRunConditions(&b, f.Projects, f.CandidateReport)
	summarizeMaintenance(&b, f)
	summarizePlatform(&b, f.Platform)
	a := totals.Advisories
	fmt.Fprintf(&b, "\n## Findings\n\n%s · %s.\n\n%s · %s.\n",
		quantity(a.Total(), "distinct advisory ID"), countText(a.Critical, a.High, a.Moderate, a.Low, a.Info, a.Unknown),
		quantity(totals.Records, "affected package-version record"), quantity(totals.Occurrences.Total(), "advisory occurrence"))
	if totals.Copies != nil {
		fmt.Fprintf(&b, "\n%d affected installed copies.\n", *totals.Copies)
	}
	if f.CopyDetailsUnavailable {
		b.WriteString("\nInstalled copy details are unavailable.\n")
	} else if f.Remediation != nil && f.Remediation.Path == "remediation.json" {
		b.WriteString("\n[Installed copy evidence](remediation.json)\n")
	}
	fmt.Fprintf(&b, "\nProduction records: %d (%s). Development-only records: %d (%s).\n",
		totals.RecordsProd, quantity(totals.AdvisoriesProd, "distinct advisory ID"), totals.RecordsDev, quantity(totals.AdvisoriesDev, "distinct advisory ID"))
	fmt.Fprintf(&b, "\nRecords with a fix: %d. Records without a fix: %d.\n", totals.RecordsWithFix, totals.RecordsWithoutFix)
	if f.AdvisoryDetails == "offline" {
		b.WriteString("\nAdvisory detail was not fetched (offline).\n")
	}
	if model.EnrichedDetails(f.AdvisoryDetails) {
		summarizeAdvisories(&b, f)
	} else {
		summarizeToolLibraries(&b, f)
	}
	summarizeAbandoned(&b, f)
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
	if candidates := f.CandidateReport; candidates != nil {
		summarizeCandidates(&b, candidates)
	}
	fmt.Fprintf(&b, "\nSee [report.html](report.html) for details and [Dependency Audit rules](%s) for how to read the results.\n", rulesURL)
	_, err := io.WriteString(w, b.String())
	return err
}

func summarizeCandidates(b *strings.Builder, candidates *model.CandidateOverview) {
	fmt.Fprintf(b, "\n## Remediation candidates\n\nCopies without an available candidate: %d. Copies with unknown candidate coverage: %d.\n",
		candidates.NoneAvailable, candidates.Unknown)
	for _, p := range candidates.Projects {
		if p.Candidates != "computed" {
			fmt.Fprintf(b, "\n- %s (%s) · Candidate coverage %s", markdown(p.Dir), markdown(p.Ecosystem), markdown(statusLabel(p.Candidates)))
			if len(p.Reasons) != 0 {
				fmt.Fprintf(b, " · %s", markdown(strings.Join(candidateReasonLabels(p.Reasons), ", ")))
			}
			b.WriteString("\n")
		}
	}
	for _, reasons := range []map[string]int{candidates.UnknownReasons, candidates.NoCandidateReasons} {
		for _, reason := range slices.Sorted(maps.Keys(reasons)) {
			fmt.Fprintf(b, "\n- %s · %d", markdown(candidateReasonLabel(reason)), reasons[reason])
		}
		if len(reasons) > 0 {
			b.WriteString("\n")
		}
	}
	for _, group := range candidates.Groups {
		declared := ""
		if group.Action == "published-fix" {
			declared = " · Parent and directness unknown"
		} else if group.Declared {
			declared = " · Application-declared package"
		}
		fmt.Fprintf(b, "\n- %s · %s · %s %s → %s · %s · %d covered · %d uncovered%s",
			markdown(group.Project), markdown(group.Action), markdown(group.Package), markdown(group.Current),
			markdown(group.Target), markdown(group.ChangeSize), group.Covered, group.Uncovered, declared)
	}
	if len(candidates.Groups) > 0 {
		b.WriteString("\n")
	}
	summarizeRecommendations(b, candidates)
}

func summarizeAbandoned(b *strings.Builder, f model.Findings) {
	heading := false
	for _, p := range f.Projects {
		for _, l := range abandonedPackages(p.Libraries) {
			if !heading {
				b.WriteString("\n## Abandoned packages\n")
				heading = true
			}
			fmt.Fprintf(b, "\n- %s · %s %s · %s · Publisher status: Abandoned",
				markdown(p.Dir), markdown(l.Name), markdown(l.Version), markdown(l.Scope))
			if name := l.Abandoned.Replacement; name != "" {
				fmt.Fprintf(b, " · Replacement: %s", markdown(name))
			}
			b.WriteString("\n")
		}
	}
}

func summarizeToolLibraries(b *strings.Builder, f model.Findings) {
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
			if l.PlanTarget != "" {
				fix += " · plan " + markdown(l.PlanTarget)
			}
			fmt.Fprintf(b, "\n- %s · %s %s · %s · %s\n", markdown(p.Dir), markdown(model.CleanText(l.Name)),
				markdown(l.Version), markdown(severity), fix)
		}
	}
}

func countText(critical, high, moderate, low, info, unknown int) string {
	return fmt.Sprintf("%d critical · %d high · %d moderate · %d low · %d info · %d unknown",
		critical, high, moderate, low, info, unknown)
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

func summarizeAdvisories(b *strings.Builder, f model.Findings) {
	b.WriteString("\n### Critical and high advisories\n")
	for _, p := range f.Projects {
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				band := model.AdvisoryBand(a)
				if band != "critical" && band != "high" {
					continue
				}
				fix := "no exact target"
				if l.Fix.Target != "" {
					fix = markdown(l.Fix.Package + " " + l.Fix.Target + " (" + l.Fix.Change + ", " + l.Fix.Source + ")")
				}
				score := ""
				if a.Ordering != nil && a.Ordering.Score != nil {
					score = fmt.Sprintf(" · CVSS %g (%s)", *a.Ordering.Score, markdown(statusLabel(a.Ordering.Source)))
				}
				fmt.Fprintf(b, "\n- %s · %s %s · %s · %s%s · %s\n", markdown(p.Dir),
					markdown(l.Name), markdown(l.Version), markdown(a.IDs[0]), markdown(band), score, fix)
			}
		}
	}
	b.WriteString("\n### Known exploited and EPSS\n")
	seen := map[string]bool{}
	for _, p := range f.Projects {
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				if a.Enrichment == nil {
					continue
				}
				for _, e := range a.Enrichment.KEV {
					if e.Listed && !seen["kev:"+e.CVE] {
						fmt.Fprintf(b, "\n- %s · Known exploited · Added %s · Due %s · Ransomware use %s\n",
							markdown(e.CVE), markdown(e.DateAdded), markdown(e.DueDate), markdown(e.RansomwareUse))
						seen["kev:"+e.CVE] = true
					}
				}
				for _, e := range a.Enrichment.EPSS {
					if !seen["epss:"+e.CVE] {
						fmt.Fprintf(b, "\n- %s · EPSS %s probability · %s percentile · %s\n",
							markdown(e.CVE), percent(e.Score), percent(e.Percentile), markdown(e.Date))
						seen["epss:"+e.CVE] = true
					}
				}
			}
		}
	}
}
