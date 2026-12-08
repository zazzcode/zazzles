package cli

import (
	"cmp"
	"errors"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// release runs the current evaluator's copy-level check for one package release over the
// saved candidate inputs: one line per (affected copy, action) whose candidate actions
// include the package, once per install of the package the action moves (`at`). The evaluation
// trace is not an input.
func (q *queryBundle) release(o queryOptions) ([]outLine, error) {
	if !q.hasRun || q.m.CandidateInputs == nil {
		return nil, bundleFailure("inputs_missing")
	}
	// A bundle of the first candidate evaluator records no version.
	saved := 1
	if v := q.m.CandidateEvaluationVersion; v != nil {
		saved = *v
	}
	if saved != recommendationEvaluator {
		return nil, bundleFailure("evaluator_mismatch", entry{"saved", saved}, entry{"current", recommendationEvaluator})
	}
	f, err := q.loadFindings()
	if err != nil {
		return nil, err
	}
	b, err := q.rawBundle(true)
	if err != nil {
		return nil, err
	}
	name, version := o.args[0], o.args[1]
	known := false
	var checks []outLine
	for _, rp := range releaseProjects(b, f, o.project) {
		for _, node := range rp.graph.Nodes {
			known = known || node.Name == name
		}
		packages := map[string]string{}
		for _, c := range rp.copies.Copies {
			packages[c.Location] = c.Name
		}
		found := facts.ExplainRelease(rp.graph, rp.project, rp.copies, f.Scope, b.candidates, versionPolicy(rp.project.Ecosystem), name, version)
		slices.SortStableFunc(found, func(x, y facts.ReleaseCheck) int {
			return cmp.Or(cmp.Compare(x.Copy, y.Copy), cmp.Compare(x.Action, y.Action), cmp.Compare(x.ActionLocation, y.ActionLocation))
		})
		for i, check := range found {
			// Each (copy, action, install of the named package) is checked once.
			if i > 0 && found[i-1].Copy == check.Copy && found[i-1].Action == check.Action && found[i-1].ActionLocation == check.ActionLocation {
				continue
			}
			blocking := []object{}
			for _, edge := range check.Blocking {
				blocking = append(blocking, object{{"from", edge.Edge.From}, {"range", edge.Edge.Range}})
			}
			line := object{{"copy", check.Copy}, {"package", packages[check.Location]}, {"action", check.Action}, {"at", check.ActionLocation},
				{"result", check.Result}}.add("reason", check.Reason)
			checks = append(checks, outLine{obj: append(line, entry{"blocking", blocking})})
		}
	}
	if !known {
		return nil, &queryError{exit: exitUsage, object: object{{"error", "unknown_id"}, {"id", name}}}
	}
	return append([]outLine{{obj: object{{"evaluator", recommendationEvaluator}}}}, limited(checks, o.limit)...), nil
}

// releaseProject is one npm or pnpm project prepared for the evaluator.
type releaseProject struct {
	project model.Project
	graph   facts.Graph
	copies  facts.ProjectCopies
}

// releaseProjects prepares each npm and pnpm project's graph and copies exactly as a raw replay
// evaluates them.
func releaseProjects(b bundle, f model.Findings, only string) []releaseProject {
	var out []releaseProject
	for i, p := range f.Projects {
		if only != "" && p.Dir != only || i >= len(b.Manifest.Projects) || !nodeCopies(p.Ecosystem) {
			continue
		}
		assessment, graph := b.assessProjectCopies(i, p, f.Scope)
		if graph == nil {
			continue
		}
		evaluated := b.recommendationNodeGraph(i, p, *graph)
		copies := facts.Assess(evaluated, p, f.Scope, b.npmExact(i, p, f.Scope, evaluated), npm.MatchRange)
		if !assessment.Complete {
			copies.Reasons = slices.Compact(slices.Sorted(slices.Values(append(copies.Reasons, assessment.Reasons...))))
			copies.Complete, copies.Status = false, "partial"
		}
		out = append(out, releaseProject{project: p, graph: evaluated, copies: copies})
	}
	return out
}

// digestFiles checks every file run.json records against its digest as it is read.
type digestFiles struct {
	schema.Files
	sums map[string]string
}

func (d digestFiles) Read(name string, limit int64) ([]byte, error) {
	data, err := d.Files.Read(name, limit)
	if err == nil && d.sums[name] != "" && digest(data) != d.sums[name] {
		return nil, errors.New(name + " does not match the digest run.json records")
	}
	return data, err
}

// validate checks every file of the bundle in the validation mode that applies to it. A
// bundle with an invalid file exits 3 and its report goes to standard error.
func (q *queryBundle) validate(o queryOptions) ([]outLine, error) {
	sums := map[string]string{}
	if q.hasRun {
		m := q.m
		if m.AdvisoryEvidence != nil {
			sums[m.AdvisoryEvidence.Path] = m.AdvisoryEvidence.SHA256
		}
		if m.Remediation != nil && m.Remediation.Path != "" {
			name := companionName
			if q.old {
				name = rawCompanion
			}
			sums[name] = m.Remediation.SHA256
		}
		if m.CandidateInputs != nil {
			sums[m.CandidateInputs.Path] = m.CandidateInputs.SHA256
		}
		if m.Dependencies != nil {
			sums[m.Dependencies.Path] = m.Dependencies.SHA256
		}
		for _, p := range m.Projects {
			if p.UsageEvidence != nil {
				sums[p.UsageEvidence.Path] = p.UsageEvidence.SHA256
			}
		}
	}
	_, results, err := schema.CheckBundle(digestFiles{Files: q.files, sums: sums}, recommendationEvaluator)
	if err != nil {
		return nil, fileFailure("raw/run.json", err)
	}
	var lines []outLine
	invalid := false
	for _, r := range results {
		line := object{{"file", r.File}, {"schema", schema.IdentifierFor(r.Schema)}, {"mode", r.Mode.String()}, {"result", r.Result}}
		if r.Line > 0 {
			line = append(line, entry{"line", r.Line})
		}
		if r.Reason != "" {
			line = append(line, entry{"reason", r.Reason})
		}
		if r.Err != nil {
			invalid = true
			line = append(line, entry{"error", r.Err.Error()})
		}
		lines = append(lines, outLine{obj: line})
	}
	if invalid {
		return nil, &queryError{exit: exitNotClean, report: lines}
	}
	return lines, nil
}
