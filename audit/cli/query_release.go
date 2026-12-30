package cli

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/evidence"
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
	if reason, only := q.noCopies(o.project); only {
		return nil, bundleFailure("copies_not_computed", entry{"message", reason})
	}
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
	companion, err := q.loadCompanion()
	if err != nil {
		return nil, err
	}
	if companion != nil && b.candidates != nil {
		b.candidates.runtimes = savedRuntimes(f, companion.Candidates)
	}
	name, version := o.args[0], o.args[1]
	if !slices.ContainsFunc(f.Projects, func(p model.Project) bool {
		return (o.project == "" || p.Dir == o.project) && model.NodeEcosystem(p.Ecosystem)
	}) {
		// Release checks run on installed copies, which only Node graphs give.
		return nil, bundleFailure("copies_not_computed", entry{"message",
			"release checks need an npm, pnpm or Yarn project; read remediation.json assessments or capture with --evaluation-trace"})
	}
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

// releaseProject is one Node project prepared for the evaluator.
type releaseProject struct {
	project model.Project
	graph   facts.Graph
	copies  facts.ProjectCopies
}

// releaseProjects prepares each Node project's graph and copies exactly as a raw replay
// evaluates them.
func releaseProjects(b bundle, f model.Findings, only string) []releaseProject {
	var out []releaseProject
	for i, p := range f.Projects {
		if only != "" && p.Dir != only || i >= len(b.Manifest.Projects) || !model.NodeEcosystem(p.Ecosystem) {
			continue
		}
		assessment, graph := b.assessProjectCopies(i, p, f.Scope)
		if graph == nil {
			continue
		}
		evaluated := b.recommendationNodeGraph(i, p, *graph)
		copies := facts.Assess(evaluated, p, f.Scope, b.nodeExact(i, p, f.Scope, evaluated), npm.MatchRange)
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
			if p.Inventory != nil {
				sums[p.Inventory.Path] = p.Inventory.SHA256
			}
		}
	}
	_, results, err := schema.CheckBundle(digestFiles{Files: q.files, sums: sums}, recommendationEvaluator)
	if err != nil {
		return nil, fileFailure("raw/run.json", err)
	}
	for i, r := range results {
		if r.Schema == schema.Inventory && r.Err == nil {
			if err := q.checkSavedInventory(r.File); err != nil {
				results[i].Result, results[i].Err = schema.ResultInvalid, err
			}
		}
	}
	if !slices.ContainsFunc(results, func(r schema.FileResult) bool { return r.Err != nil }) {
		if failure := q.validateSavedRuntime(); failure != nil {
			i := slices.IndexFunc(results, func(r schema.FileResult) bool { return r.File == failure.File })
			if i >= 0 {
				results[i] = *failure
			} else {
				results = append(results, *failure)
			}
		}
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
			line = append(line, entry{"error", r.Err.Error() + otherBuild(r.Err)})
		}
		lines = append(lines, outLine{obj: line})
	}
	if invalid {
		return nil, &queryError{exit: exitNotClean, report: lines}
	}
	// Two files are proven by building them again. A fault of one does not hide that of the other.
	checks := []func() (object, bool, error){q.validateEvidence}
	if o.build != nil {
		checks = append(checks, func() (object, bool, error) { return q.validatePlan(*o.build) })
	}
	for _, check := range checks {
		line, failed, err := check()
		if err != nil {
			return nil, err
		}
		if line != nil {
			lines = append(lines, outLine{obj: line})
		}
		invalid = invalid || failed
	}
	if invalid {
		return nil, &queryError{exit: exitNotClean, report: lines}
	}
	return lines, nil
}

// checkSavedInventory applies the rules of an inventory that its schema cannot hold.
func (q *queryBundle) checkSavedInventory(name string) error {
	i := slices.IndexFunc(q.m.Projects, func(p projectRun) bool { return p.Inventory != nil && p.Inventory.Path == name })
	if i < 0 {
		return errors.New("no project of run.json declares this inventory")
	}
	data, err := q.load(name, q.m.Projects[i].Inventory.SHA256, schema.InventoryLimit)
	if err != nil {
		return err
	}
	return checkInventory(q.m.Projects[i], data)
}

// validateSavedRuntime checks schedule identity even when optional findings are absent. Where
// they are present, a failed semantic read or lifecycle derivation invalidates the bundle.
func (q *queryBundle) validateSavedRuntime() *schema.FileResult {
	runFailure := func(err error) *schema.FileResult {
		return &schema.FileResult{File: "raw/run.json", Schema: schema.Run, Mode: q.mode,
			Result: schema.ResultInvalid, Reason: "runtime_lifecycle_mismatch", Err: err}
	}
	if name, _ := q.findingsReference(); q.files.Exists(name) {
		f, err := q.loadFindings()
		if err != nil {
			return &schema.FileResult{File: name, Schema: schema.Findings, Mode: q.mode, Result: schema.ResultInvalid, Err: err}
		}
		if err := q.lifecycleMismatch(f); err != nil {
			return runFailure(err)
		}
	} else if q.hasRun {
		if err := q.restoreSchedule(&bundle{Manifest: q.m}); err != nil {
			return runFailure(err)
		}
	}
	return nil
}

// validateEvidence checks a saved evidence.json by rebuilding it. Another algorithm's file and
// one built from other findings stay valid with a notice; only a file this build would write
// differently is invalid. An absent file and a current one print no line, so the validation
// output of every other bundle keeps its bytes. A bundle the rebuild cannot read returns that
// failure.
func (q *queryBundle) validateEvidence() (object, bool, error) {
	line := object{{"file", evidenceName}, {"schema", schema.IdentifierFor(schema.Evidence)}, {"mode", schema.Current.String()}}
	if !q.files.Exists(evidenceName) {
		return nil, false, nil
	}
	invalid := func(err error) (object, bool, error) {
		return append(line, entry{"result", schema.ResultInvalid}, entry{"reason", "evidence_mismatch"}, entry{"error", err.Error()}), true, nil
	}
	data, err := q.files.Read(evidenceName, int64(evidence.FileLimit))
	if err != nil {
		return invalid(err)
	}
	if err := schema.Validate(schema.Evidence, data, schema.Current); err != nil {
		return invalid(err)
	}
	var saved struct {
		Algorithm string `json:"algorithm"`
		Bundle    struct {
			FindingsSHA256 string `json:"findings_sha256"`
		} `json:"bundle"`
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		return invalid(err)
	}
	valid := append(line, entry{"result", schema.ResultValid})
	if saved.Algorithm != evidence.Algorithm {
		return append(valid, entry{"notice", "evidence_algorithm_differs"}), false, nil
	}
	current, err := q.findingsDigest()
	if err != nil {
		return nil, false, err
	}
	if saved.Bundle.FindingsSHA256 != current {
		return append(valid, entry{"notice", "evidence_stale"}), false, nil
	}
	rebuilt, err := q.evidenceBytes("")
	if errors.Is(err, evidence.ErrLimit) {
		return invalid(err)
	} else if err != nil {
		return nil, false, err
	}
	if !bytes.Equal(rebuilt, data) {
		return invalid(errors.New("evidence.json differs from the evidence this build derives from the bundle"))
	}
	return nil, false, nil
}
