package cli

import (
	"fmt"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
)

// runtimeContext is what the report states about the lifecycle assessment from run.json: the
// replay marker and the candidate assessment time.
func runtimeContext(m manifest) *model.RuntimeContext {
	return &model.RuntimeContext{ReplayedBy: m.LifecycleReplayedBy, CandidateAssessedAt: m.CandidateAssessedAt}
}

// runtimeNames are the runtimes --runtime accepts.
var runtimeNames = []string{"node", "python", "php", "java"}

// runtimeQuery prints findings.runtimes as JSON lines: a header with the bundle scope, the
// assessment marker, the schedule, the limits and the availability statements, then each summary
// row in summary order that matches the filters. The saved lifecycle object is re-derived and
// must match findings.runtimes, so a swapped object or schedule exits 3.
func (q *queryBundle) runtimeQuery(o queryOptions) ([]outLine, error) {
	f, err := q.loadFindings()
	if err != nil {
		return nil, err
	}
	if err := q.checkLifecycle(f); err != nil {
		return nil, err
	}
	companion, err := q.loadCompanion()
	if err != nil {
		return nil, err
	}
	if companion != nil {
		displayCandidates(&f, companion.Candidates)
	}
	if q.hasRun {
		f.RuntimeContext = runtimeContext(q.m)
	}
	header := object{{"kind", "header"}, {"scope", f.Scope}}
	r := f.Runtimes
	if r == nil {
		header = append(header, entry{"lifecycle", "not_recorded"})
	} else {
		assessment, by := f.RuntimeContext.Assessment()
		header = append(header, entry{"lifecycle", "recorded"}, entry{"algorithm", r.Algorithm}, entry{"assessed_at", r.AssessedAt},
			entry{"assessment", assessment})
		if by != "" {
			header = append(header, entry{"replayed_by", by})
		}
		header = append(header, entry{"schedule", r.Schedule}, entry{"limits", r.Limits})
	}
	if f.RuntimeContext != nil {
		header = header.add("candidate_assessed_at", f.RuntimeContext.CandidateAssessedAt)
	}
	availability := report.RuntimeAvailability(f)
	if availability == nil {
		availability = []string{}
	}
	header = append(header, entry{"availability", availability})
	lines := []outLine{{obj: header}}
	if r == nil {
		return lines, nil
	}
	declarations := r.DeclarationsByID()
	for _, row := range r.Summary {
		if o.project != "" && row.Project != o.project || o.runtime != "" && row.Runtime != o.runtime ||
			o.environment != "" && row.Environment != o.environment {
			continue
		}
		line := object{{"kind", "runtime"}, {"project", row.Project}, {"ecosystem", row.Ecosystem}, {"runtime", row.Runtime},
			{"environment", row.Environment}, {"context", row.Context}, {"status", row.Status}, {"reasons", row.Reasons},
			{"governing", row.Governing}, {"lines", row.Lines}, {"listed", row.Listed}, {"conflict", row.Conflict}}
		line = line.add("suggested", row.Suggested).add("suggested_end", row.SuggestedEnd).add("suggested_reason", row.SuggestedReason).
			add("fallback", row.Fallback).add("fallback_end", row.FallbackEnd).add("vendor", row.Vendor)
		if len(row.Sources) > 0 {
			line = append(line, entry{"sources", row.Sources})
		}
		if o.declarations {
			var full []model.RuntimeDeclaration
			for _, id := range row.Declarations {
				full = append(full, declarations[id])
			}
			line = append(line, entry{"declarations", append([]model.RuntimeDeclaration{}, full...)})
		} else {
			line = append(line, entry{"declarations", row.Declarations})
		}
		line = append(line, entry{"limits", row.Limits})
		if b := f.CandidateReport.RuntimeBaseline(row.Project, row.Runtime); b != nil {
			line = append(line, entry{"baseline", baselineObject(*b)})
		}
		lines = append(lines, outLine{obj: line})
	}
	return lines, nil
}

// baselineObject is the companion's runtime baseline of a row's project as the report shows it:
// the target with its reason, the fallback with its impact and any projection summary, and the
// evaluated runtime with its blockers.
func baselineObject(b model.CandidateRuntimeSummary) object {
	rows := func(impact []model.CandidateRuntimeImpact) []object {
		out := []object{}
		for _, x := range impact {
			out = append(out, object{{"package", x.Package}, {"version", x.Version}, {"location", x.Location},
				{"requires", x.Requires}, {"reason", x.Reason}})
		}
		return out
	}
	out := object{}.add("current", b.Current).add("current_basis", b.CurrentBasis).add("current_status", b.CurrentStatus).
		add("recommended", b.Recommended).add("recommended_reason", b.RecommendedReason)
	if b.Fallback != "" {
		fallback := object{{"line", b.Fallback}}.add("end", b.FallbackEOL)
		fallback = append(fallback, entry{"impact", rows(b.FallbackImpact)})
		if p := b.FallbackProjection; p != nil {
			projection := object{{"status", p.Status}, {"blocker_count", p.BlockerCount}}.add("limits", p.Limits)
			fallback = append(fallback, entry{"projection", projection})
		}
		out = append(out, entry{"fallback", fallback})
	}
	out = out.add("evaluated", b.Evaluated).add("schedule_id", b.ScheduleID).add("schedule_sha256", b.ScheduleSHA256)
	limits := b.Limits
	if limits == nil {
		limits = []string{}
	}
	return append(out, entry{"blockers", rows(b.Blockers)}, entry{"limits", limits})
}

// checkLifecycle refuses a bundle whose findings.runtimes run.json's saved lifecycle object and
// schedule snapshot do not reproduce.
func (q *queryBundle) checkLifecycle(f model.Findings) error {
	if err := q.lifecycleMismatch(f); err != nil {
		return runtimeScheduleFailure(err)
	}
	return nil
}

// lifecycleMismatch re-derives findings.runtimes from run.json's saved lifecycle object and
// schedule snapshot, as replay does; a difference, a swapped object or a swapped snapshot is an
// error. A bundle without run.json has nothing to re-derive.
func (q *queryBundle) lifecycleMismatch(f model.Findings) error {
	if !q.hasRun {
		return nil
	}
	b := bundle{Manifest: q.m}
	if err := q.restoreSchedule(&b); err != nil {
		return err
	}
	// A saved object of another lifecycle algorithm is derived again only by ingest --raw
	// --reevaluate; its findings.runtimes stays as saved when it names the same algorithm, as the
	// run that wrote both did. An object whose algorithm alone was changed is refused, as replay
	// refuses it.
	if raw := q.m.RuntimeLifecycle; raw != nil && raw.Algorithm != lifecycle.Algorithm {
		if f.Runtimes != nil && f.Runtimes.Algorithm == raw.Algorithm {
			at, _ := time.Parse(time.RFC3339Nano, raw.AssessedAt) // Already validated by restoreSchedule.
			findingsAt, err := time.Parse(time.RFC3339Nano, f.Runtimes.AssessedAt)
			if err != nil || !at.Equal(findingsAt) || raw.Schedule.ID != f.Runtimes.Schedule.ID ||
				raw.Schedule.SHA256 != f.Runtimes.Schedule.SHA256 {
				return fmt.Errorf("saved runtime lifecycle findings differ in assessment time or schedule")
			}
			return nil
		}
		return fmt.Errorf("saved runtime lifecycle algorithm %q differs from this build's %q and from the findings'", raw.Algorithm, lifecycle.Algorithm)
	}
	_, err := b.replayRuntimes(f, f.Runtimes, true)
	return err
}
