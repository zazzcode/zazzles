package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
)

// runtimeSchedules is the runtime_schedules object of raw/run.json: the exact schedule
// snapshot the bundle's runtime baselines were evaluated on, inline, and the SHA-256 of its
// canonical bytes. It is inline, not a bound raw file, so tools that copy a bundle's bound files
// carry it with run.json.
type runtimeSchedules struct {
	SHA256   string          `json:"sha256"`
	Snapshot json.RawMessage `json:"snapshot"`
}

// runtimeSnapshotLimit bounds the inline snapshot as it is read from run.json.
const runtimeSnapshotLimit = freshness.SnapshotLimit

// embeddedSnapshot is the schedule a fresh assessment uses; the test harness replaces it.
var embeddedSnapshot = freshness.Embedded

// runtimeSnapshot is the schedule the bundle's baselines, digest line listing and Python line
// search read: the saved snapshot; else the legacy snapshot chosen for a pre-19 bundle under
// --reevaluate (both set on read); else the embedded snapshot of a fresh assessment.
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

// restoreRuntimeSchedules reads and validates the saved snapshot: its canonical bytes must have
// the recorded digest. A bundle without one that is re-evaluated from an evaluator before 11 is
// evaluated on the legacy snapshot.
func (b *bundle) restoreRuntimeSchedules() error {
	saved := b.Manifest.RuntimeSchedules
	if saved == nil {
		if v := b.Manifest.CandidateEvaluationVersion; b.reevaluate && v != nil && *v < runtimeScheduleEvaluator {
			b.schedule = freshness.Legacy()
		}
		return nil
	}
	decoded, err := freshness.LoadSnapshot(saved.Snapshot)
	var snapshot *freshness.Snapshot
	if err == nil {
		// run.json may be indented; the identity is the snapshot's canonical bytes.
		snapshot, err = freshness.LoadSnapshot(freshness.Canonical(decoded))
	}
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

// checkBaselineSchedules requires every saved baseline's schedule digest to name the saved
// snapshot. A baseline of an evaluator that saves snapshots must carry one, unless the bundle
// is being re-evaluated.
func (b bundle) checkBaselineSchedules() error {
	if b.companionEvidence == nil {
		return nil
	}
	var companion struct {
		Candidates []struct {
			Runtime *struct {
				ScheduleSHA256 string `json:"schedule_sha256"`
			} `json:"runtime"`
		} `json:"candidates"`
	}
	if json.Unmarshal(b.companionEvidence, &companion) != nil {
		return nil
	}
	saves := b.Manifest.CandidateEvaluationVersion != nil && *b.Manifest.CandidateEvaluationVersion >= runtimeScheduleEvaluator
	for _, entry := range companion.Candidates {
		rt := entry.Runtime
		switch {
		case rt == nil:
		case b.Manifest.RuntimeSchedules == nil && (rt.ScheduleSHA256 != "" || saves && !b.reevaluate):
			return errors.New("remediation runtime baseline names a schedule snapshot the bundle does not hold")
		case b.Manifest.RuntimeSchedules != nil && rt.ScheduleSHA256 != b.Manifest.RuntimeSchedules.SHA256:
			return errors.New("remediation runtime baseline schedule digest " + strconv.Quote(rt.ScheduleSHA256) + " differs from the saved snapshot")
		}
	}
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
