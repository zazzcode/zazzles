package cli

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/agent/internal/intake"
)

type trialPlan struct {
	Baseline string       `json:"baseline"`
	Trials   []trialInput `json:"trials"`
}

type trialInput struct {
	Label           string  `json:"label"`
	Kind            string  `json:"kind"`
	Candidate       string  `json:"candidate"`
	FirstDraftUTC   *string `json:"first_draft_utc,omitempty"`
	PublishedCommit *string `json:"published_commit,omitempty"`
}

type trialReport struct {
	Complete bool               `json:"complete"`
	Baseline trialBaseline      `json:"baseline"`
	Trials   []trialObservation `json:"trials"`
}

type trialBaseline struct {
	Revision       string     `json:"revision"`
	ManifestSHA256 string     `json:"manifest_sha256"`
	FindingsSHA256 string     `json:"findings_sha256"`
	AssessedAt     time.Time  `json:"assessed_at"`
	Original       int        `json:"original"`
	AffectedCopies copyCounts `json:"affected_copies"`
}

type trialObservation struct {
	Label                 string                 `json:"label"`
	Kind                  string                 `json:"kind"`
	AssessedAt            time.Time              `json:"assessed_at"`
	ElapsedCaptureSeconds int64                  `json:"elapsed_capture_seconds"`
	FirstDraft            *trialDraftObservation `json:"first_draft,omitempty"`
	ExclusiveClearKeys    []string               `json:"exclusive_clear_keys"`
	Outcome               observation            `json:"outcome"`
}

type trialDraftObservation struct {
	UTC             time.Time `json:"utc"`
	PublishedCommit string    `json:"published_commit"`
	ElapsedSeconds  int64     `json:"elapsed_seconds"`
	Source          string    `json:"source"`
}

// time.Parse accepts single-digit hours and comma fractions that RFC3339 excludes.
var trialDraftTimestamp = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]+)?(Z|[+-]00:00)$`)

func trials(repo, file string) (trialReport, error) {
	var plan trialPlan
	if err := read(file, &plan); err != nil {
		return trialReport{}, fmt.Errorf("trial plan: %w", err)
	}
	if err := plan.validate(); err != nil {
		return trialReport{}, err
	}
	before, err := inspectTrialInventory(repo, trialInventoryPath(file, plan.Baseline), "")
	if err != nil {
		return trialReport{}, fmt.Errorf("baseline inventory: %w", err)
	}
	base := before.result
	if len(base.Keys) == 0 {
		return trialReport{}, errors.New("baseline inventory has no original associations")
	}
	report := trialReport{Baseline: trialBaseline{
		Revision: base.Revision, ManifestSHA256: base.ManifestSHA256, FindingsSHA256: base.FindingsSHA256,
		AssessedAt: base.AssessedAt.UTC(), Original: len(base.Keys), AffectedCopies: countCopies(base.Associations),
	}}
	slices.SortFunc(plan.Trials, func(a, b trialInput) int { return cmp.Compare(a.Label, b.Label) })
	heads := map[string]bool{base.Revision: true}
	for _, input := range plan.Trials {
		after, err := inspectTrialInventory(repo, trialInventoryPath(file, input.Candidate), base.Revision)
		if err != nil {
			return trialReport{}, fmt.Errorf("trial %q candidate inventory: %w", input.Label, err)
		}
		head := after.result.Revision
		if heads[head] {
			return trialReport{}, fmt.Errorf("trial %q has repeated candidate head %s", input.Label, head)
		}
		heads[head] = true
		result, err := compareTrial(before, after, input)
		if err != nil {
			return trialReport{}, fmt.Errorf("trial %q: %w", input.Label, err)
		}
		report.Trials = append(report.Trials, result)
	}
	assignExclusiveClears(report.Trials)
	return report, nil
}

func (p trialPlan) validate() error {
	if strings.TrimSpace(p.Baseline) == "" || len(p.Trials) == 0 {
		return errors.New("trial plan requires a baseline inventory and at least one trial")
	}
	labels := make(map[string]bool, len(p.Trials))
	for _, trial := range p.Trials {
		if trial.Label == "" || strings.TrimSpace(trial.Label) != trial.Label || strings.TrimSpace(trial.Candidate) == "" {
			return errors.New("each trial requires a nonempty label and candidate inventory")
		}
		if labels[trial.Label] {
			return fmt.Errorf("duplicate trial label %q", trial.Label)
		}
		labels[trial.Label] = true
		if trial.Kind != "native" && trial.Kind != "targeted" {
			return fmt.Errorf("trial %q kind must be native or targeted", trial.Label)
		}
		if (trial.FirstDraftUTC == nil) != (trial.PublishedCommit == nil) {
			return fmt.Errorf("trial %q requires first_draft_utc and published_commit together", trial.Label)
		}
	}
	return nil
}

func trialInventoryPath(plan, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(filepath.Dir(plan), path)
}

func inspectTrialInventory(repo, file, baseline string) (outcomeSide, error) {
	var req intake.Request
	if err := read(file, &req); err != nil {
		return outcomeSide{}, err
	}
	if baseline == "" {
		baseline = req.Revision
	}
	side, err := inspectOutcomeSide(repo, req, baseline)
	if err != nil {
		return outcomeSide{}, err
	}
	if side.result.AssessedAt.IsZero() {
		return outcomeSide{}, errors.New("bound Audit capture is missing its assessment time")
	}
	return side, nil
}

func compareTrial(before, after outcomeSide, input trialInput) (trialObservation, error) {
	base, candidate := before.result, after.result
	if candidate.AssessedAt.Before(base.AssessedAt) {
		return trialObservation{}, errors.New("candidate capture precedes baseline capture")
	}
	draft, err := firstTrialDraft(input, base.AssessedAt, candidate.Revision)
	if err != nil {
		return trialObservation{}, err
	}
	result, err := outcomeFromInspected(before, after)
	if err != nil {
		return trialObservation{}, err
	}
	if err := confirmTrialEvidence(result, base, candidate); err != nil {
		return trialObservation{}, err
	}
	return trialObservation{
		Label: input.Label, Kind: input.Kind, AssessedAt: candidate.AssessedAt.UTC(),
		ElapsedCaptureSeconds: trialElapsedSeconds(base.AssessedAt, candidate.AssessedAt),
		FirstDraft:            draft, ExclusiveClearKeys: []string{}, Outcome: result,
	}, nil
}

// Reconcile the reported evidence and exact keys with the captures used for timing.
func confirmTrialEvidence(result observation, base, candidate intake.Result) error {
	r := result.Comparison
	if result.Before != base.Revision || r.BeforeManifestSHA256 != base.ManifestSHA256 || r.BeforeFindingsSHA256 != base.FindingsSHA256 ||
		result.After != candidate.Revision || r.AfterManifestSHA256 != candidate.ManifestSHA256 || r.AfterFindingsSHA256 != candidate.FindingsSHA256 {
		return errors.New("outcome captures differ from the inventories used for timing")
	}
	keys := make([]string, 0, len(base.Keys))
	for _, part := range r.Parts {
		for _, target := range part.Targets {
			keys = append(keys, target.Key)
		}
	}
	slices.Sort(keys)
	if !slices.Equal(keys, base.Keys) {
		return errors.New("outcome targets differ from the pinned baseline associations")
	}
	if len(result.CurrentAssociations) != len(candidate.Keys) {
		return errors.New("outcome current keys differ from the candidate inventory")
	}
	for i, row := range result.CurrentAssociations {
		if row.Key != candidate.Keys[i] {
			return errors.New("outcome current keys differ from the candidate inventory")
		}
	}
	return nil
}

func firstTrialDraft(input trialInput, baseline time.Time, candidate string) (*trialDraftObservation, error) {
	if input.FirstDraftUTC == nil {
		return nil, nil
	}
	if *input.PublishedCommit != candidate {
		return nil, errors.New("published commit differs from the exact candidate revision")
	}
	when, err := time.Parse(time.RFC3339Nano, *input.FirstDraftUTC)
	if err != nil || when.IsZero() || !trialDraftTimestamp.MatchString(*input.FirstDraftUTC) {
		return nil, errors.New("first_draft_utc must be an RFC3339 UTC timestamp")
	}
	if when.Before(baseline) {
		return nil, errors.New("first draft precedes baseline capture")
	}
	return &trialDraftObservation{UTC: when.UTC(), PublishedCommit: candidate, ElapsedSeconds: trialElapsedSeconds(baseline, when), Source: "provided"}, nil
}

func trialElapsedSeconds(start, end time.Time) int64 {
	seconds := end.Unix() - start.Unix()
	if end.Nanosecond() < start.Nanosecond() {
		seconds--
	}
	return seconds
}

func assignExclusiveClears(trials []trialObservation) {
	if len(trials) < 2 {
		return
	}
	seen := map[string]int{}
	for _, trial := range trials {
		for _, key := range trial.Outcome.Comparison.Cleared {
			seen[key]++
		}
	}
	for i := range trials {
		for _, key := range trials[i].Outcome.Comparison.Cleared {
			if seen[key] == 1 {
				trials[i].ExclusiveClearKeys = append(trials[i].ExclusiveClearKeys, key)
			}
		}
	}
}
