package report

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Package plans and published fixes have no incremental digest credit. Keep the
// recorded order, remaining assessments and units separate from installation counts.
type packagePlan struct {
	Projects                 []packageProject
	Actions, Reviews         []*proposal
	Coordinated, Independent bool
}

type packageProject struct {
	Label, Source, Summary, First string
}

type proposal struct {
	Anchor, Label, Package, Current, Target, Scope, Library string
	Kind, Detail, Location, Reason, Source                  string
	Phase                                                   int
	Refactor                                                bool
	Next                                                    []string
}

func (p *resultsPage) packageRecommendations(f model.Findings, x resultIndex) {
	c := f.CandidateReport
	labels := recommendationLabels(c)
	out := &packagePlan{}
	var ecosystem string
	for i, project := range f.Projects {
		key := projectKey{project.Dir, project.Ecosystem}
		pr := x.projects[key]
		if pr.Planned {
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
		summary := packageProject{Label: pr.Label, Source: key.eco}
		if project.Lockfile != nil {
			summary.Source = project.Lockfile.Path
		}
		if len(project.PythonInputs) == 1 {
			summary.Source = project.PythonInputs[0].Source
		}
		add := func(row proposal, review bool) {
			row.Library = x.libraries[libKey{key, row.Package, row.Current, ""}]
			if row.Library != "" {
				for _, lib := range project.Libraries {
					if lib.Name == row.Package && lib.Version == row.Current {
						row.Scope = lib.Scope
						break
					}
				}
			}
			if row.Scope == "" {
				row.Scope = "unknown"
			}
			row.Label = pr.Label
			if review {
				row.Anchor = fmt.Sprintf("review-%d-%d", i, len(out.Reviews)-pending+1)
				out.Reviews = append(out.Reviews, &row)
				return
			}
			number := len(out.Actions) - start + 1
			row.Label = fmt.Sprintf("%s step %d", pr.Label, number)
			row.Anchor = fmt.Sprintf("proposal-%d-%d", i, number)
			if number == 1 {
				summary.First = row.Anchor
			}
			out.Actions = append(out.Actions, &row)
			if row.Phase > 0 {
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
				detail := "Check the requirements, resolved versions and runtime compatibility before selecting a release."
				if slices.Contains(r.ResultReasons, "inconclusive_search") {
					detail = "The saved search was inconclusive. A suitable fix may still exist. Check the project's version constraints and test compatible releases."
				} else if slices.Contains(r.ResultReasons, "release_limit") {
					detail = "The search reached its release limit. Review the remaining versions against the project requirements."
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
