package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// validatePlan is the line of audit query validate for the saved plan. An absent record and a proven
// one print no line, so the output for a bundle without one keeps its bytes.
func (q *queryBundle) validatePlan(running model.RunBuild) (object, bool, error) {
	_, line, failed, err := q.provenPlan(running)
	return line, failed, err
}

// provenRecord is a saved plan that was proven, with the digest of the bytes that were proven.
type provenRecord struct {
	record remediationplan.Record
	sha256 string
}

// provenPlan proves a saved remediation-plan.json: it builds the record again from the bundle's
// files and compares the bytes. running is the build of this program. It is asked only when the
// bytes differ, because equal bytes are the proof whichever build wrote them. It gives the plan only
// when it is proven, and else the line that says why. An absent record gives neither. A record
// that is not proven and not wrong either stays valid with a notice.
func (q *queryBundle) provenPlan(running model.RunBuild) (*provenRecord, object, bool, error) {
	if !q.files.Exists(planName) {
		return nil, nil, false, nil
	}
	line := object{{"file", planName}, {"schema", schema.IdentifierFor(schema.RemediationPlan)}, {"mode", schema.Current.String()}}
	invalid := func(reason string, err error) (*provenRecord, object, bool, error) {
		return nil, append(line, entry{"result", schema.ResultInvalid}, entry{"reason", reason}, entry{"error", err.Error()}), true, nil
	}
	notice := func(name string) object {
		return append(line, entry{"result", schema.ResultValid}, entry{"notice", name}, entry{"fix", "audit report writes it again"})
	}
	data, err := q.files.Read(planName, schema.RemediationPlanLimit)
	if err != nil {
		return invalid("plan_invalid", err)
	}
	saved, err := remediationplan.Decode(data)
	var doubled *remediationplan.DoubledKeyError
	var version *remediationplan.OtherVersionError
	var algorithm *remediationplan.OtherAlgorithmError
	switch {
	// The schema reads one of the two values, and would speak of that one or of nothing.
	case errors.As(err, &doubled):
		return invalid("plan_invalid", err)
	case errors.As(err, &version):
		return invalid("plan_version_unsupported", err)
	case errors.As(err, &algorithm):
		return nil, notice("plan_algorithm_differs"), false, nil
	}
	// The schema names the place of a break, which the types do not.
	if json.Valid(data) {
		if broken := schema.Validate(schema.RemediationPlan, data, schema.Current); broken != nil {
			err = broken
		}
	}
	if err != nil {
		return invalid("plan_invalid", err)
	}
	rebuilt, current, err := q.rebuildPlan(model.RunBuild(saved.Identity.Build))
	switch {
	case err != nil:
		return invalid("plan_not_rebuilt", errors.New(planFailure(err)))
	case bytes.Equal(rebuilt, data):
		return &provenRecord{record: saved, sha256: digest(data)}, nil, false, nil
	// No command leaves the plan of another run, so somebody put the file there.
	case runID(saved) != runID(current):
		return invalid("plan_other_run", errors.New(planName+" belongs to another audit run"))
	// The digests of files do not depend on code, so they are asked before the build. The facts do.
	case dataOf(saved) != dataOf(current) || !slices.Equal(saved.Identity.Inputs, current.Identity.Inputs):
		return nil, notice("plan_stale"), false, nil
	case !reflect.DeepEqual(model.RunBuild(saved.Identity.Build), running):
		return nil, append(notice("plan_other_build"), entry{"written_by", writtenBy(saved.Identity.Build)}), false, nil
	case saved.Identity.FactsSHA256 != current.Identity.FactsSHA256:
		return nil, notice("plan_stale"), false, nil
	}
	// The bytes do not say whether a person or the code made the difference.
	return invalid("plan_mismatch", errors.New(planName+" differs from what this build writes from the same evidence"))
}

// runID is the audit run that a record names, "" when it names none.
func runID(r remediationplan.Record) string {
	if r.Identity.AuditRun == nil {
		return ""
	}
	return r.Identity.AuditRun.ID
}

// dataOf is the hash of the findings that a record names, "" when it names no run.
func dataOf(r remediationplan.Record) string {
	if r.Identity.AuditRun == nil {
		return ""
	}
	return r.Identity.AuditRun.DataSHA256
}

// rebuildPlan makes the record of the bundle as a writing command does, naming the given build.
func (q *queryBundle) rebuildPlan(build model.RunBuild) ([]byte, remediationplan.Record, error) {
	rows, err := q.planRows()
	if err != nil {
		return nil, remediationplan.Record{}, err
	}
	data, err := q.plan(rows, build)
	if err != nil {
		return nil, remediationplan.Record{}, err
	}
	record, err := remediationplan.Decode(data)
	return data, record, err
}

// writtenBy is the version and the revision that a record names. The file can hold any text there,
// so a revision is shown only in its form.
func writtenBy(b remediationplan.ToolBuild) object {
	out := object{{"audit_version", model.CleanText(b.AuditVersion)}}
	if gitSHA.MatchString(b.VCSRevision) {
		out = append(out, entry{"vcs_revision", b.VCSRevision})
	}
	return out
}
