package report

import (
	"fmt"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Package plans and published fixes have no incremental digest credit. Keep the
// recorded order, remaining assessments and units separate from installation counts.
type packagePlan struct {
	Projects                 []packageProject
	Actions, Reviews         []*proposal
	Coordinated, Independent bool
	// listed holds the projects the plan has a row for.
	listed map[projectKey]bool
}

type packageProject struct {
	Label, Source, Summary, First string
	YarnScope                     bool
}

type proposal struct {
	Anchor, Label, Package, Current, Target, Scope, Library string
	Kind, Detail, Location, Reason, Source                  string
	Phase                                                   int
	Refactor                                                bool
	Next                                                    []string
	// Count is how many copies the row stands for, 0 for one package. Way is what would go on with a
	// package that the plan leaves open, in the words of its record.
	Count     int
	Way       string
	Publisher []*advisoryBlock
}

func (p *resultsPage) packageRecommendations(f model.Findings, x resultIndex) {
	c := f.CandidateReport
	labels := recommendationLabels(c)
	out := &packagePlan{listed: map[projectKey]bool{}}
	var ecosystem string
	for i, project := range f.Projects {
		key := projectKey{project.Dir, project.Ecosystem}
		pr := x.projects[key]
		if pr.Planned || pr.OnPage {
			continue
		}
		var plan *model.CandidatePlanSummary
		for j := range c.Plans {
			v := &c.Plans[j]
			if v.Project == key.dir && v.Ecosystem == key.eco {
				plan = v
				break
			}
		}
		start, pending := len(out.Actions), len(out.Reviews)
		summary := packageProject{Label: pr.Label, Source: key.eco, YarnScope: pr.YarnScope}
		if project.Lockfile != nil {
			summary.Source = project.Lockfile.Path
		}
		if len(project.PythonInputs) == 1 {
			summary.Source = project.PythonInputs[0].Source
		}
		add := func(row proposal, review bool) {
			row.of(project, x)
			row.Label = pr.Label
			if review {
				row.Anchor = fmt.Sprintf("review-%d-%d", i, len(out.Reviews)-pending+1)
				out.Reviews = append(out.Reviews, &row)
				return
			}
			number := len(out.Actions) - start + 1
			row.Label = fmt.Sprintf("%s step %d", pr.Label, number)
			// The page says that single assessments have no order, so beside it they are no steps.
			unordered := plan == nil && p.HasPage
			if unordered {
				row.Label = fmt.Sprintf("%s recommendation %d", pr.Label, number)
			}
			row.Anchor = fmt.Sprintf("proposal-%d-%d", i, number)
			if number == 1 {
				summary.First = row.Anchor
			}
			out.Actions = append(out.Actions, &row)
			if row.Phase > 0 && !unordered {
				phase := &p.Phases[row.Phase-1]
				phase.Proposals = append(phase.Proposals, &row)
				if row.Refactor {
					phase.Flagged++
					p.Refactors++
				}
			}
		}
		if plan != nil {
			summary.Summary = planSummaryLine(plan)
			source := shortAnchor("plan-", key.eco+"\x00"+key.dir)
			for _, a := range plan.Actions {
				add(proposal{Package: a.Package, Current: a.Current, Target: a.Target, Phase: packagePhase(a.Action), Location: a.Location,
					Refactor: a.RefactorRequired, Kind: strings.ReplaceAll(actionLabel(a.Action), "-", " "), Source: source,
					Detail: planActionLine(c.RuntimeBaseline(key.dir, a.Package), labels, a)}, false)
			}
			for _, r := range plan.Remaining {
				add(proposal{Package: r.Package, Current: r.Version, Location: r.Location, Kind: "Still affected", Source: source,
					Reason: candidateReasonLabel(r.Reason), Next: r.NextSteps, Detail: "The proposed changes leave this package affected. Review the recorded constraints before choosing another release."}, true)
			}
		} else {
			for _, g := range c.Groups {
				if g.Project != key.dir || g.Ecosystem != key.eco {
					continue
				}

				detail := actionLabel(g.Action)
				if g.Action == "published-fix" {
					detail = "Published fix. The parent and directness are unknown. Check the requirements and test compatibility before changing the pin."
				}
				add(proposal{Package: g.Package, Current: g.Current, Target: g.Target, Kind: g.ChangeSize, Location: g.Location,
					Scope: g.Scope, Phase: packagePhase(g.Action), Source: "candidate-groups", Detail: detail}, false)
			}
			for _, r := range c.Unresolved {
				if r.Project != key.dir || r.Ecosystem != key.eco {
					continue
				}
				kind := "Needs investigation"
				detail := investigationGuidance(r.ResultReasons)
				if fix := toolFixNote(project, r.Package, r.Version); fix != "" {
					detail = fix + " " + detail
				}
				if r.Status == "none-available" {
					kind = "No eligible candidate"
				}
				add(proposal{Package: r.Package, Current: r.Version, Location: r.Location, Kind: kind, Reason: candidateReasonLabel(r.Reason),
					Detail: detail}, true)
			}
			summary.Summary = quantity(len(out.Actions)-start, "package recommendation") + " · " + quantity(len(out.Reviews)-pending, "decision")
		}
		if len(out.Actions) == start && len(out.Reviews) == pending {
			continue
		}
		out.Coordinated = out.Coordinated || plan != nil
		out.Independent = out.Independent || plan == nil
		out.Projects = append(out.Projects, summary)
		out.listed[key] = true
		if ecosystem == "" {
			ecosystem = key.eco
		} else if ecosystem != key.eco {
			ecosystem = "mixed"
		}
	}
	if len(out.Projects) == 0 {
		return
	}
	p.PackagePlan = out
	if p.Planned {
		ecosystem = "mixed"
	}
	switch ecosystem {
	case "php":
		p.Phases[0].Title = "Composer lock refresh"
		p.Phases[1].Title = "Package upgrades"
		p.Phases[2].Title = "Constraint changes"
	case "python":
		p.Phases[0].Title = "Requirements refresh"
		p.Phases[1].Title = "Package upgrades"
		p.Phases[2].Title = "Constraint changes"
	case "mixed":
		p.Phases[0].Title = "Dependency refresh"
		p.Phases[2].Title = "Constraint changes"
	}
}

// of adds what the findings say of the row's package.
func (row *proposal) of(project model.Project, x resultIndex) {
	row.Library = x.libraries[libKey{projectKey{project.Dir, project.Ecosystem}, row.Package, row.Current, ""}]
	if row.Library != "" {
		for _, lib := range project.Libraries {
			if lib.Name == row.Package && lib.Version == row.Current {
				row.Scope = lib.Scope
				row.Publisher = publisherAdvice(lib, x.advice)
				break
			}
		}
	}
	if row.Scope == "" {
		row.Scope = "unknown"
	}
}

func packagePhase(action string) int {
	switch action {
	case "runtime-upgrade":
		return 0
	case "range-refresh", "child-refresh", "refresh":
		return 1
	case "override", "manifest-edit":
		return 3
	default:
		return 2
	}
}

func (row proposal) Name() string {
	title := strings.TrimSpace(row.Package + " " + row.Current)
	if row.Target != "" {
		title += " → " + row.Target
	}
	return title
}

// toolFixNote states the audit tool's own fix for a package version Audit could not decide: the
// release it names and the advisories that release leaves open, or the advisories it lists no
// fixed release for. An enrichment fix or a fix of another package is not the tool's.
func toolFixNote(project model.Project, name, version string) string {
	for _, lib := range project.Libraries {
		if lib.Name != name || lib.Version != version {
			continue
		}
		fix := lib.Fix
		if lib.ToolFix != nil {
			fix = *lib.ToolFix
		}
		if len(lib.Fix.AboveLastAffected) != 0 && lib.Fix.Target == fix.Target {
			fix = lib.Fix
		}
		if fix.Source != "tool" || fix.Package != "" && fix.Package != lib.Name {
			return ""
		}
		open := strings.Join(fix.Unresolved, ", ")
		above := ""
		for _, last := range fix.AboveLastAffected {
			above += " It is above the last affected version " + last.Version + " of " + last.ID + "."
		}
		switch {
		case fix.Target == "" && fix.Available:
			// npm reports a fix without a release when it is a parent change or uncertain.
			return "The audit tool reports a fix but names no release."
		case fix.Target == "" && open != "":
			return "The audit tool lists no fixed release for " + open + "."
		case fix.Target == "":
			return ""
		case open == "":
			return "The audit tool names " + fix.Target + " as its fix." + above
		default:
			return "The audit tool names " + fix.Target + " as its fix. That release leaves " + open + " open." + above
		}
	}
	return ""
}

// Retain all distinct causes from the saved search, including reasons introduced
// after this renderer. An unknown assessment does not rule out a suitable release.
func investigationGuidance(reasons []string) string {
	if len(reasons) == 0 {
		return "Check the requirements, resolved versions and runtime compatibility before selecting a release."
	}
	notes := make([]string, 0, len(reasons))
	for _, reason := range reasons {
		var note string
		switch reason {
		case "inconclusive_search":
			note = "The saved search was inconclusive. A suitable fix may still exist. Check the project's version constraints and test compatible releases."
		case "release_limit":
			note = "The search reached its release limit. Review the remaining versions against the project requirements."
		case "metadata_missing":
			note = "Release metadata is missing. Confirm the available versions and their requirements before selecting a release."
		case "locked_release_unknown":
			note = "The locked release is unknown. Confirm the resolved version from the project inputs."
		case "advisory_range_unknown":
			note = "The affected range is unknown. Check the advisory against the resolved version."
		case "minimum_unknown":
			note = "The minimum suitable version is unknown. Review lower eligible releases before choosing a target."
		default:
			note = "Recorded gap — " + candidateReasonLabel(reason) + ". Review the saved assessment and its constraints before choosing a target."
		}
		notes = append(notes, note)
	}
	return strings.Join(notes, " ")
}
