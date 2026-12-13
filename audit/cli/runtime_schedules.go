package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// runtimeSchedules is the runtime_schedules object of raw/run.json: the exact schedule
// snapshot the bundle's runtime baselines were evaluated on, inline, and the SHA-256 of its
// canonical bytes. It is inline, not a bound raw file, so tools that copy a bundle's bound files
// carry it with run.json.
type runtimeSchedules struct {
	SHA256   string          `json:"sha256"`
	Snapshot json.RawMessage `json:"snapshot"`
}

// embeddedSnapshot is the schedule a fresh assessment uses; the test harness replaces it.
var embeddedSnapshot = freshness.Embedded

// runtimeSnapshot is the schedule the bundle's baselines, digest line listing and Python line
// search read: the saved snapshot; else the legacy snapshot for a bundle of an evaluator before
// saved snapshots (both set on read); else the embedded snapshot of a fresh assessment.
func (b bundle) runtimeSnapshot() *freshness.Snapshot {
	if b.schedule != nil {
		return b.schedule
	}
	return embeddedSnapshot()
}

// bindRuntimeSchedules saves the snapshot in run.json when this assessment evaluated a runtime
// baseline, and drops a stale one otherwise.
func (b *bundle) bindRuntimeSchedules() {
	b.Manifest.RuntimeSchedules = nil
	if b.candidates == nil || !hasBaseline(b.candidates.runtimes) {
		return
	}
	snapshot := b.runtimeSnapshot()
	b.Manifest.RuntimeSchedules = &runtimeSchedules{SHA256: snapshot.SHA256(), Snapshot: bytes.TrimSpace(snapshot.Bytes())}
}

func hasBaseline(runtimes map[int]*facts.RuntimeBaseline) bool {
	for _, base := range runtimes {
		if base != nil {
			return true
		}
	}
	return false
}

// loadRuntimeSchedules restores the saved snapshot and checks that every runtime baseline of
// the companion names it. Every reader of a bundle's runtime status calls it, so replay, query
// and report read one schedule and refuse the same tampering.
func (b *bundle) loadRuntimeSchedules(companion []byte) error {
	if err := b.restoreRuntimeSchedules(); err != nil {
		return err
	}
	if err := b.checkBaselineSchedules(companion); err != nil {
		return err
	}
	return b.restoreLifecycle()
}

// restoreRuntimeSchedules reads and validates the saved snapshot: its canonical bytes, at most
// 1 MiB, must have the recorded digest. A bundle without one from an evaluator before 11 is
// read and re-evaluated on the legacy snapshot.
func (b *bundle) restoreRuntimeSchedules() error {
	saved := b.Manifest.RuntimeSchedules
	if saved == nil {
		if v := b.Manifest.CandidateEvaluationVersion; v != nil && *v < runtimeScheduleEvaluator {
			b.schedule = freshness.Legacy()
		}
		return nil
	}
	// Validate the wire shape before typed decoding can replace missing fields with zero values.
	if err := schema.Validate(schema.RuntimeSchedules, saved.Snapshot, schema.Current); err != nil {
		return errors.New("invalid saved runtime schedule snapshot: " + err.Error())
	}
	// run.json may be indented; the identity and size are those of the canonical bytes.
	snapshot, err := freshness.CanonicalSnapshot(saved.Snapshot)
	if err == nil {
		err = snapshot.Validate()
	}
	if err != nil {
		return errors.New("invalid saved runtime schedule snapshot: " + err.Error())
	}
	if snapshot.SHA256() != saved.SHA256 {
		return errors.New("saved runtime schedule snapshot differs from its recorded digest")
	}
	b.schedule = snapshot
	return nil
}

// runtimeScheduleEvaluator is the first candidate evaluator that saves the schedule snapshot.
const runtimeScheduleEvaluator = 11

// checkBaselineSchedules requires every baseline of the companion to name the saved snapshot. A
// baseline of an evaluator that saves snapshots must carry one, unless the bundle is being
// re-evaluated.
func (b *bundle) checkBaselineSchedules(companionData []byte) error {
	if companionData == nil {
		return nil
	}
	var companion struct {
		Candidates []struct {
			Runtime *struct {
				ScheduleSHA256 string          `json:"schedule_sha256"`
				ScheduleID     string          `json:"schedule_id"`
				Retrieved      string          `json:"schedule_retrieved"`
				Runtime        string          `json:"runtime"`
				Current        string          `json:"current"`
				Limits         []string        `json:"limits"`
				Recommended    string          `json:"recommended"`
				TargetReason   json.RawMessage `json:"recommended_reason"`
				Fallback       json.RawMessage `json:"fallback"`
			} `json:"runtime"`
		} `json:"candidates"`
	}
	if json.Unmarshal(companionData, &companion) != nil {
		return errors.New("invalid remediation companion runtime schedules")
	}
	saves := b.Manifest.CandidateEvaluationVersion != nil && *b.Manifest.CandidateEvaluationVersion >= runtimeScheduleEvaluator
	legacyShape := b.Manifest.RuntimeSchedules != nil && b.Manifest.CandidateEvaluationVersion != nil &&
		*b.Manifest.CandidateEvaluationVersion == runtimeScheduleEvaluator && !b.schedule.HasNodeLTS()
	assessed, assessmentErr := time.Parse(time.RFC3339Nano, b.Manifest.CandidateAssessedAt)
	hasLegacyResult := false
	for _, entry := range companion.Candidates {
		rt := entry.Runtime
		if rt != nil && legacyShape {
			legacyShape = rt.TargetReason == nil && rt.Fallback == nil && !slices.Contains(rt.Limits, "no_maintained_line")
			if legacyShape && !hasLegacyResult {
				hasLegacyResult = rt.Recommended != ""
				if !hasLegacyResult && assessmentErr == nil && slices.Contains(rt.Limits, "no_line_with_twelve_months") &&
					b.schedule.Runtime(rt.Runtime) != nil {
					// An older baseline may have no target when no line has a year left.
					// Today's assessment would choose an ending line or explicitly report no
					// maintained line. The shared empty Node.js result needs no migration.
					choice := b.schedule.Choose(rt.Runtime, rt.Current, assessed, nil)
					hasLegacyResult = choice.Line != "" || len(choice.Maintained) == 0
				}
			}
		}
		switch {
		case rt == nil:
		case b.Manifest.RuntimeSchedules == nil && (rt.ScheduleSHA256 != "" || saves && !b.reevaluate):
			return errors.New("remediation runtime baseline names a schedule snapshot the bundle does not hold")
		case b.Manifest.RuntimeSchedules != nil && rt.ScheduleSHA256 != b.Manifest.RuntimeSchedules.SHA256:
			return errors.New("remediation runtime baseline schedule digest " + strconv.Quote(rt.ScheduleSHA256) + " differs from the saved snapshot")
		case b.Manifest.RuntimeSchedules != nil && rt.ScheduleID != b.schedule.ID:
			return errors.New("remediation runtime baseline schedule ID " + strconv.Quote(rt.ScheduleID) + " differs from the saved snapshot")
		case b.Manifest.RuntimeSchedules != nil && rt.Retrieved != "" && (b.schedule.Retrieved == nil || rt.Retrieved != *b.schedule.Retrieved):
			return errors.New("remediation runtime baseline schedule retrieval date differs from the saved snapshot")
		}
	}
	b.legacyRuntimeTargets = !b.reevaluate && legacyShape && hasLegacyResult
	b.legacyLifecycleRows = b.legacyRuntimeTargets
	return nil
}

// runtimeAssessedTime is the instant the bundle's baselines were assessed at: the candidate
// assessment time recorded in run.json, else the live assessment time.
func (b bundle) runtimeAssessedTime() time.Time {
	if when, err := time.Parse(time.RFC3339Nano, b.Manifest.CandidateAssessedAt); err == nil {
		return when.UTC()
	}
	return b.assessedTime()
}
