package codescan

type intakeJudgment struct {
	UseID             string        `json:"use_id"`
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
// assessment does not inherit the origin's transport.
func intakeJudgments(j *scanJudgment) []intakeJudgment {
	rows := make([]intakeJudgment, len(j.Uses))
	byUse := make(map[string]*intakeJudgment, len(rows))
	for i, u := range j.Uses {
		rows[i] = intakeJudgment{
			UseID: u.UseID, Outcome: u.Outcome, Reason: u.Reason,
			Gate: u.Gate, ReusedFrom: u.ReusedFrom, ExecutionComplete: completeComparisonJudgment(u),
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
