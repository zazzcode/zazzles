package cli

import (
	"errors"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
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
	plan, line, _ := q.provenPlan(*o.build)
	switch {
	case line != nil:
		return nil, bundleFailure("plan_not_proven", entry{"plan", line})
	case plan == nil:
		return nil, bundleFailure("plan_absent", entry{"fix", "audit report --out DIR"})
	}
	return plan.answer(o)
}

// queryPlansFolder is planQuery for the plan that lies in the application. The first line says that it was not proven
// again, and names the run that it came from.
func queryPlansFolder(o queryOptions) ([]outLine, error) {
	folder, err := plansFolderFor(o.target, o.plans, o.vars)
	if err != nil {
		return nil, usageFailure("plans_folder", model.CleanText(err.Error()))
	}
	plan, err := readPlansFolder(folder)
	switch {
	case errors.Is(err, errNoSavedPlan):
		return nil, bundleFailure("plan_absent", entry{"fix", "audit plan save --bundle RUN --target DIR"})
	case errors.Is(err, errInterrupted), errors.Is(err, errOtherTool):
		return nil, bundleFailure("plan_not_usable", entry{"message", err.Error()})
	case errors.Is(err, errUnreadablePlan), errors.Is(err, errUnreadableFolder): // save refuses it too, so it is no way out
		return nil, bundleFailure("plan_not_usable", entry{"message", model.CleanText(err.Error())})
	case errors.As(err, new(*remediationplan.OtherAlgorithmError)): // the run of the plan has the same rules, so saving it again is no way out
		return nil, bundleFailure("plan_not_usable", entry{"message", model.CleanText(err.Error())}, entry{"fix", "audit run, and audit plan save with that new run"})
	case err != nil:
		return nil, bundleFailure("plan_not_usable", entry{"message", model.CleanText(err.Error())},
			entry{"fix", "correct " + planWorkName + ", or put the plan back with audit plan save --bundle RUN --target DIR"})
	}
	if o.project != "" && !slices.ContainsFunc(plan.record.Projects, func(p remediationplan.Project) bool { return p.Dir == o.project }) {
		return nil, &queryError{exit: exitUsage, object: object{{"error", "unknown_project"}, {"project", o.project}}}
	}
	lines, err := plan.answer(o)
	if err != nil {
		return nil, err
	}
	source := object{{"kind", "source"}, {"proven", false}}.add("run", runID(plan.record))
	return append([]outLine{{obj: source}}, lines...), nil
}

// answer is lines for the project and the unit that the caller names.
func (r provenRecord) answer(o queryOptions) ([]outLine, error) {
	lines := r.lines(o.project, o.unit)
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
