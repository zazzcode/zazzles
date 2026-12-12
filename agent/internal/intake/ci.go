package intake

import (
	"cmp"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode"
)

// CIPlan is the reviewed selection of jobs and independently pinned run metadata.
type CIPlan struct {
	Repository string          `json:"repository"`
	Head       string          `json:"head"`
	Jobs       []ciExpectedJob `json:"jobs"`
}

// CIObservations holds normalized job and test evidence collected from saved runs.
type CIObservations struct {
	Repository string          `json:"repository"`
	Head       string          `json:"head"`
	Jobs       []ciObservedJob `json:"jobs"`
}

// CIReport describes whether supplied observations match the supplied plan.
type CIReport struct {
	Repository string    `json:"repository"`
	Head       string    `json:"head"`
	Status     string    `json:"status"`
	Issues     []ciIssue `json:"issues"`
}

type ciJobKey struct {
	Workflow string `json:"workflow,omitempty"`
	Event    string `json:"event,omitempty"`
	Name     string `json:"name,omitempty"`
}

type ciRunPin struct {
	RunID       int64   `json:"run_id"`
	Attempt     int64   `json:"attempt"`
	Tested      string  `json:"tested"`
	PullRequest *int64  `json:"pull_request,omitempty"`
	Base        *string `json:"base,omitempty"`
}

type ciExpectedJob struct {
	ciJobKey
	ciRunPin
	Kind     string   `json:"kind"`
	Steps    []string `json:"steps"`
	Profiles []string `json:"profiles,omitempty"`
}

type ciObservedJob struct {
	ciJobKey
	ciRunPin
	Conclusion string              `json:"conclusion"`
	Steps      []ciStep            `json:"steps"`
	Tests      *ciCounts           `json:"tests,omitempty"`
	Profiles   []ciObservedProfile `json:"profiles,omitempty"`
}

type ciStep struct {
	Name       string `json:"name"`
	Conclusion string `json:"conclusion"`
}

type ciCounts struct {
	Passed *int64 `json:"passed"`
	Failed *int64 `json:"failed"`
}

type ciObservedProfile struct {
	Configuration string `json:"configuration"`
	ciCounts
}

type ciIssue struct {
	Code string `json:"code"`
	ciJobKey
	Detail string `json:"detail,omitempty"`
}

// CheckCI compares saved evidence without consulting Git or the host.
func CheckCI(plan CIPlan, observed CIObservations) (CIReport, error) {
	expected, err := indexCIPlan(plan)
	if err != nil {
		return CIReport{}, fmt.Errorf("CI plan: %w", err)
	}
	if !validCIBinding(observed.Repository, observed.Head) || observed.Jobs == nil {
		return CIReport{}, errors.New("CI observations: expected owner/repository, full head and a jobs array")
	}
	report := CIReport{Repository: plan.Repository, Head: plan.Head, Status: "match", Issues: []ciIssue{}}
	if plan.Repository != observed.Repository {
		report.add("repository_mismatch", ciJobKey{}, "")
	}
	if plan.Head != observed.Head {
		report.add("head_mismatch", ciJobKey{}, "")
	}
	jobs := make(map[ciJobKey][]ciObservedJob, len(observed.Jobs))
	for _, job := range observed.Jobs {
		if !job.ciJobKey.valid() {
			return CIReport{}, fmt.Errorf("CI observations: invalid identity for job %q", job.Name)
		}
		key := job.ciJobKey
		jobs[key] = append(jobs[key], job)
	}
	for key, matches := range jobs {
		if len(matches) > 1 {
			report.add("duplicate_job", key, "")
		}
		job, required := expected[key]
		switch {
		case !required:
			report.add("unexpected_job", key, "")
		case len(matches) == 1:
			report.checkJob(job, matches[0])
		}
	}
	for key := range expected {
		if len(jobs[key]) == 0 {
			report.add("missing_job", key, "")
		}
	}
	if len(report.Issues) != 0 {
		report.Status = "hold"
		slices.SortFunc(report.Issues, compareCIIssues)
	}
	return report, nil
}

func indexCIPlan(plan CIPlan) (map[ciJobKey]ciExpectedJob, error) {
	if !validCIBinding(plan.Repository, plan.Head) || len(plan.Jobs) == 0 {
		return nil, errors.New("expected owner/repository, full head and at least one job")
	}
	type workflowEvent struct{ workflow, event string }
	type run struct{ id, attempt int64 }
	jobs := make(map[ciJobKey]ciExpectedJob, len(plan.Jobs))
	runs := map[workflowEvent]run{}
	events := map[int64]workflowEvent{}
	var prNumber int64
	var prBase string
	for _, job := range plan.Jobs {
		if err := job.validate(plan.Head); err != nil {
			return nil, fmt.Errorf("job %q (%s %s): %w", job.Name, job.Workflow, job.Event, err)
		}
		if _, exists := jobs[job.ciJobKey]; exists {
			return nil, fmt.Errorf("duplicate job identity %q (%s %s)", job.Name, job.Workflow, job.Event)
		}
		scope, pin := workflowEvent{job.Workflow, job.Event}, run{job.RunID, job.Attempt}
		if old, exists := runs[scope]; exists && old != pin {
			return nil, fmt.Errorf("conflicting run pins for %s %s", job.Workflow, job.Event)
		}
		if previous, exists := events[job.RunID]; exists && previous != scope {
			return nil, fmt.Errorf("run %d is pinned to multiple workflow events", job.RunID)
		}
		if job.Event == "pull_request" {
			if prNumber != 0 && (prNumber != *job.PullRequest || prBase != *job.Base) {
				return nil, errors.New("conflicting pull request numbers or base commits")
			}
			prNumber, prBase = *job.PullRequest, *job.Base
		}
		jobs[job.ciJobKey], runs[scope], events[job.RunID] = job, pin, scope
	}
	return jobs, nil
}

func validCIBinding(repository, head string) bool {
	return destination.MatchString(repository) && path.Clean(repository) == repository && validCICommit(head, len(head))
}

func validCICommit(sha string, width int) bool {
	return len(sha) == width && gitHex(sha) && strings.Trim(sha, "0") != ""
}

func (k ciJobKey) valid() bool {
	return relativePath(k.Workflow) && validCILabel(k.Workflow) && path.Dir(k.Workflow) == ".github/workflows" &&
		(path.Ext(k.Workflow) == ".yml" || path.Ext(k.Workflow) == ".yaml") &&
		(k.Event == "push" || k.Event == "pull_request") && validCILabel(k.Name)
}

func validCILabel(value string) bool {
	return value != "" && strings.TrimSpace(value) == value && strings.IndexFunc(value, unicode.IsControl) == -1
}

func (job ciExpectedJob) validate(head string) error {
	if !job.ciJobKey.valid() {
		return errors.New("expected a workflow path, supported event and exact expanded job name")
	}
	if job.RunID < 1 || job.Attempt < 1 || !validCICommit(job.Tested, len(head)) {
		return errors.New("expected positive run ID and attempt and full tested commit")
	}
	if job.Event == "push" && (job.Tested != head || job.PullRequest != nil || job.Base != nil) {
		return errors.New("push must test the candidate head and omit pull request metadata")
	}
	if job.Event == "pull_request" && (job.PullRequest == nil || *job.PullRequest < 1 ||
		job.Base == nil || !validCICommit(*job.Base, len(head))) {
		return errors.New("pull request requires a positive number and full base commit")
	}
	if job.Kind != "test" && job.Kind != "non_test" {
		return errors.New("kind must be test or non_test")
	}
	if len(job.Steps) == 0 || !uniqueCILabels(job.Steps) {
		return errors.New("expected at least one valid selected step with distinct names")
	}
	if (job.Kind == "non_test" && len(job.Profiles) != 0) || !uniqueCILabels(job.Profiles) {
		return errors.New("only test jobs may select profiles and each configuration must be distinct")
	}
	return nil
}

func uniqueCILabels(labels []string) bool {
	seen := make(map[string]bool, len(labels))
	for _, label := range labels {
		if seen[label] || !validCILabel(label) {
			return false
		}
		seen[label] = true
	}
	return true
}

func (r *CIReport) add(code string, key ciJobKey, detail string) {
	r.Issues = append(r.Issues, ciIssue{Code: code, ciJobKey: key, Detail: detail})
}

func compareCIIssues(a, b ciIssue) int {
	return cmp.Or(cmp.Compare(a.Workflow, b.Workflow), cmp.Compare(a.Event, b.Event), cmp.Compare(a.Name, b.Name),
		cmp.Compare(a.Code, b.Code), cmp.Compare(a.Detail, b.Detail))
}

func (r *CIReport) checkJob(expected ciExpectedJob, observed ciObservedJob) {
	key := expected.ciJobKey
	if expected.RunID != observed.RunID {
		r.add("run_id_mismatch", key, "")
	}
	if expected.Attempt != observed.Attempt {
		r.add("attempt_mismatch", key, "")
	}
	if expected.Tested != observed.Tested {
		r.add("tested_commit_mismatch", key, "")
	}
	if !equalCIValue(expected.PullRequest, observed.PullRequest) {
		r.add("pr_number_mismatch", key, "")
	}
	if !equalCIValue(expected.Base, observed.Base) {
		r.add("base_commit_mismatch", key, "")
	}
	if observed.Conclusion != "success" {
		r.add("job_not_successful", key, observed.Conclusion)
	}
	r.checkSteps(key, expected.Steps, observed.Steps)
	r.checkTests(expected, observed)
}

func equalCIValue[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func (r *CIReport) checkSteps(key ciJobKey, required []string, observed []ciStep) {
	steps := make(map[string][]string, len(observed))
	for _, step := range observed {
		steps[step.Name] = append(steps[step.Name], step.Conclusion)
	}
	for _, name := range required {
		switch list := steps[name]; {
		case len(list) == 0:
			r.add("missing_step", key, name)
		case len(list) > 1:
			r.add("duplicate_step", key, name)
		case list[0] != "success":
			r.add("step_not_successful", key, name)
		}
	}
}

func (counts *ciCounts) passing() bool {
	return counts != nil && counts.Passed != nil && *counts.Passed > 0 && counts.Failed != nil && *counts.Failed == 0
}

func (r *CIReport) checkTests(expected ciExpectedJob, observed ciObservedJob) {
	key := expected.ciJobKey
	if expected.Kind == "non_test" {
		if observed.Tests != nil {
			r.add("unexpected_tests", key, "")
		}
	} else if !observed.Tests.passing() {
		r.add("tests_not_passing", key, "")
	}
	profiles := make(map[string][]ciCounts, len(observed.Profiles))
	for _, profile := range observed.Profiles {
		name := profile.Configuration
		profiles[name] = append(profiles[name], profile.ciCounts)
	}
	required := make(map[string]bool, len(expected.Profiles))
	for _, name := range expected.Profiles {
		required[name] = true
	}
	for name, counts := range profiles {
		if !required[name] {
			r.add("unexpected_profile", key, name)
		}
		if len(counts) > 1 {
			r.add("duplicate_profile", key, name)
		}
	}
	if len(required) != 0 {
		r.checkProfileTotals(key, expected.Profiles, profiles, observed.Tests)
	}
}

func (r *CIReport) checkProfileTotals(key ciJobKey, required []string, observed map[string][]ciCounts, tests *ciCounts) {
	complete := true
	var remaining int64
	if tests.passing() {
		remaining = *tests.Passed
	}
	// Subtract from the aggregate so summed counts cannot overflow.
	for _, name := range required {
		counts := observed[name]
		switch {
		case len(counts) == 0:
			r.add("missing_profile", key, name)
			complete = false
		case len(counts) > 1:
			complete = false
		case !counts[0].passing():
			r.add("profile_not_passing", key, name)
			complete = false
		default:
			if remaining >= 0 {
				remaining -= *counts[0].Passed
			}
		}
	}
	if complete && tests.passing() && remaining != 0 {
		r.add("profile_totals_mismatch", key, "")
	}
}
