package codescan

type intakeJudgment struct {
	UseID             string        `json:"use_id"`
	APIModelID        *string       `json:"api_model_id"`
	Outcome           string        `json:"outcome"`
	ExecutionComplete bool          `json:"execution_complete"`
	Reason            *string       `json:"reason"`
	Gate              *judgmentGate `json:"gate"`
	ReusedFrom        *string       `json:"reused_from"`
	Requests          int           `json:"requests"`
	TransportAttempts int           `json:"transport_attempts"`
	Retries           int           `json:"retries"`
}

// Preserve the validated use order. Discovery has no caller and a reused
// assessment does not inherit the origin's transport. Each row names the
// saved operation contract of its use so triage can tell operations of one
// kind apart without reading the report.
func intakeJudgments(j *scanJudgment, uses map[string]scanUse) []intakeJudgment {
	rows := make([]intakeJudgment, len(j.Uses))
	byUse := make(map[string]*intakeJudgment, len(rows))
	for i, u := range j.Uses {
		rows[i] = intakeJudgment{
			UseID: u.UseID, Outcome: u.Outcome, Reason: u.Reason,
			Gate: u.Gate, ReusedFrom: u.ReusedFrom, ExecutionComplete: completeComparisonJudgment(u),
		}
		if model := uses[u.UseID].APIModel; model != nil && safeLabel(model.ID, 128) {
			id := model.ID
			rows[i].APIModelID = &id
		}
		byUse[u.UseID] = &rows[i]
	}
	// A direct origin can sort after its follower. A partial split or failed
	// follow-up at that origin also limits the reused result.
	for i, row := range rows {
		if row.ReusedFrom != nil {
			rows[i].ExecutionComplete = row.ExecutionComplete && byUse[*row.ReusedFrom].ExecutionComplete
		}
	}
	for _, a := range j.Attempts {
		if a.UseID == nil {
			continue
		}
		row := byUse[*a.UseID]
		row.TransportAttempts++
		if a.AttemptIndex == 0 {
			row.Requests++
		} else {
			row.Retries++
		}
	}
	return rows
}
