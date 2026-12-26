package analysis

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// rangelessSettingNames names each setting record without a byte range by
// its saved fields (scanmeaning.SettingRecordName), so that the name does not
// change when the records are reordered.
func rangelessSettingNames(r *AnalysisReport, uses []int) map[int]string {
	var at []int
	var records []scanmeaning.SettingRecord
	for i, f := range r.Findings {
		u := &r.Uses[uses[i]]
		s := u.Sink.Span
		if u.Configuration != nil && !scanmeaning.Located(s.File, s.StartByte, s.EndByte) {
			at = append(at, i)
			records = append(records, scanmeaning.SettingRecord{FindingID: f.ID, UseID: u.ID, EntryID: u.EntryID,
				InvocationContextID: u.InvocationContextID, File: s.File, StartLine: s.StartLine, SinkText: u.Sink.Text})
		}
	}
	names := make(map[int]string, len(at))
	for n, name := range scanmeaning.SettingRecordName(records) {
		names[at[n]] = name
	}
	return names
}

// finishProblem sets a problem's worst outcome, its callers and its groups.
func finishProblem(r *AnalysisReport, h *Homes, p *Problem) {
	callers := map[string]*ProblemCaller{}
	type groupKey struct{ status, check, origin string }
	groups := map[groupKey]*EvidenceGroup{}
	for _, i := range p.Records {
		f, u := r.Findings[i], &r.Uses[h.Use[i]]
		o := OutcomeOf(f)
		p.Worst = scanmeaning.Worst(p.Worst, o)
		c := callers[u.EntryID]
		if c == nil {
			c = &ProblemCaller{EntryID: u.EntryID, Worst: o}
			callers[u.EntryID] = c
		}
		c.Worst = scanmeaning.Worst(c.Worst, o)
		c.Records = append(c.Records, i)
		k := groupKey{f.Status, recordCheck(u), originKey(u)}
		g := groups[k]
		if g == nil {
			g = &EvidenceGroup{Status: k.status, Check: k.check, Origin: k.origin}
			groups[k] = g
		}
		g.Records = append(g.Records, i)
	}
	byFinding := func(a, b int) int {
		return cmp.Or(strings.Compare(r.Findings[a].ID, r.Findings[b].ID), cmp.Compare(a, b))
	}
	slices.SortFunc(p.Records, byFinding)
	p.Also = p.Also[:0]
	for _, i := range p.Records {
		if o := OutcomeOf(r.Findings[i]); scanmeaning.Also(p.Worst, o) && !slices.Contains(p.Also, o) {
			p.Also = append(p.Also, o)
		}
	}
	slices.SortFunc(p.Also, scanmeaning.CompareOutcomes)
	p.Callers = p.Callers[:0]
	for _, c := range callers {
		slices.SortFunc(c.Records, byFinding)
		p.Callers = append(p.Callers, *c)
	}
	slices.SortFunc(p.Callers, func(a, b ProblemCaller) int { return strings.Compare(a.EntryID, b.EntryID) })
	p.Groups = p.Groups[:0]
	for _, g := range groups {
		slices.SortFunc(g.Records, byFinding)
		p.Groups = append(p.Groups, *g)
	}
	slices.SortFunc(p.Groups, func(a, b EvidenceGroup) int {
		return cmp.Or(scanmeaning.CompareOutcomes(OutcomeOf(r.Findings[a.Records[0]]), OutcomeOf(r.Findings[b.Records[0]])), strings.Compare(a.Status, b.Status),
			strings.Compare(a.Check, b.Check), strings.Compare(a.Origin, b.Origin), byFinding(a.Records[0], b.Records[0]))
	})
}

// recordCheck is the check a record answers: the setting check, the declared
// check, or none.
func recordCheck(u *CandidateUse) string {
	switch {
	case u.Configuration != nil:
		return u.Configuration.Check
	case u.Check != nil:
		return u.Check.ID
	}
	return ""
}

// originKey is the sorted set of a record's value origins: for each
// dependency its sink slot, source kind, file, digest and byte range. ""
// means the origin is not recorded.
func originKey(u *CandidateUse) string {
	var parts []string
	for _, d := range u.Dependencies {
		raw, _ := json.Marshal([]any{d.SinkSlot, d.Source.Kind, d.Source.Span.File, d.Source.SHA256, d.Source.Span.StartByte, d.Source.Span.EndByte})
		parts = append(parts, string(raw))
	}
	slices.Sort(parts)
	return strings.Join(slices.Compact(parts), ",")
}

// joinFindings joins each finding to its use by use ID. A use ID is unique
// in a report: ValidateUses refuses a repeated one in a fresh report and the
// saved report's reader in a saved one; a report built otherwise gets no
// homes.
func joinFindings(r *AnalysisReport, h *Homes) error {
	h.Use = make([]int, len(r.Findings))
	uses := make(map[string]int, len(r.Uses))
	for i := range r.Uses {
		if _, repeated := uses[r.Uses[i].ID]; repeated {
			return errors.New("a use ID is repeated")
		}
		uses[r.Uses[i].ID] = i
	}
	for i := range r.Findings {
		u, ok := uses[r.Findings[i].UseID]
		if !ok {
			return errors.New("finding lacks its contextual use")
		}
		h.Use[i] = u
	}
	return nil
}
