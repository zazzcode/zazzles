package cli

import (
	"slices"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// planQuery prints the planned pull requests of the saved plan, or one of them with its steps. It
// prints nothing of a plan that is not proven: a reader would then follow another plan than the page
// shows. So a notice of audit query validate is a refusal here.
func (q *queryBundle) planQuery(o queryOptions) ([]outLine, error) {
	// Without the run nothing can be proven, and audit report cannot help.
	if !q.hasRun {
		return nil, bundleFailure("missing", entry{"file", "raw/run.json"})
	}
	plan, line, _, err := q.provenPlan(*o.build)
	switch {
	case err != nil:
		return nil, err
	case line != nil:
		return nil, bundleFailure("plan_not_proven", entry{"plan", line})
	case plan == nil:
		return nil, bundleFailure("plan_absent", entry{"fix", "audit report --out DIR"})
	}
	lines := plan.lines(o.project, o.unit)
	if o.unit != "" && len(lines) == 0 {
		return nil, &queryError{exit: exitUsage, object: object{{"error", "unknown_unit"}, {"unit", o.unit}}}
	}
	return lines, nil
}

// lines are the lines of audit query plan. Each names its project by folder and ecosystem, because one
// folder can hold two projects, and an ID is unique only inside a project. Values stand as they are
// saved, so the published schema explains them.
func (r provenRecord) lines(project, unit string) []outLine {
	var out []outLine
	for _, p := range r.record.Projects {
		if project != "" && p.Dir != project {
			continue
		}
		add := func(kind string, rest ...entry) {
			out = append(out, outLine{obj: append(object{{"kind", kind}, {"dir", p.Dir}, {"ecosystem", p.Ecosystem}}, rest...)})
		}
		if unit != "" {
			i := slices.IndexFunc(p.Units, func(u remediationplan.Unit) bool { return u.ID == unit })
			if i < 0 {
				continue
			}
			u := p.Units[i]
			add("unit", entry{"unit", u})
			for _, runtime := range p.Runtimes {
				if runtime.ID == u.Runtime {
					add("runtime", entry{"runtime", runtime})
				}
			}
			for _, id := range u.Steps {
				for _, s := range p.Steps {
					// Two places can have a step with the same ID.
					if s.ID == id && s.Place == u.Place {
						add("step", entry{"step", s})
					}
				}
			}
			continue
		}
		head := []entry{{"plan_sha256", r.sha256}, {"shape", p.Shape}}
		if p.NoPlan != nil {
			head = append(head, entry{"no_plan", p.NoPlan})
		}
		add("project", append(head, entry{"open", p.Open})...)
		for _, u := range p.Units {
			add("unit", entry{"unit", u})
		}
		if p.Beside != nil {
			for _, s := range p.Beside.StaysOpen {
				add("stays_open", entry{"stays_open", s})
			}
		}
	}
	return out
}
