package compare

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Limits of the v1 output. Tests lower them; the matching algorithm never reads them.
var (
	summaryCap     = 16 << 10
	maxDetailBytes = 64 << 20
	maxRowBytes    = 1 << 20
	maxRows        = 100_000
	exampleLimit   = 8
)

// LimitError is an exceeded full-detail limit; nothing is published and the CLI exits 3.
type LimitError struct{ Message string }

func (e *LimitError) Error() string { return "comparison_limit: " + e.Message }

// Result is a projected, encoded comparison.
type Result struct {
	Summary Summary
	Rows    []*Row
	// Lines are the canonical detail records, one per row, without newlines.
	Lines   [][]byte
	summary []byte
}

// Render applies the objective as a second projection over the already computed delta,
// counts both sides, decides the objective verdict and encodes every record.
func Render(d *Delta) (*Result, error) {
	pair := d.Pair
	for _, r := range d.Rows {
		associate(pair, d.meta[r], r)
	}
	res := &Result{Rows: d.Rows}
	res.Summary = Summary{Schema: Schema, Kind: KindSummary, Algorithm: Algorithm, BeforeID: pair.Before.ID, AfterID: pair.After.ID,
		Binding: pair.Binding, Coverage: rollup(d.coverage), MovementCounts: d.movement, Projects: []ProjectSummary{}}
	if pair.Objective != nil {
		id := pair.ObjectiveID
		res.Summary.ObjectiveID = &id
	}
	res.Summary.Counts = count(d)
	for _, r := range d.Rows {
		if r.Kind == KindMovement && r.Precision != PrecisionInconclusive {
			switch r.Association {
			case AssocObjective:
				res.Summary.MovementCounts.Objective++
			case AssocCollateral:
				res.Summary.MovementCounts.Collateral++
			default:
				res.Summary.MovementCounts.Unattributed++
			}
		}
	}
	res.Summary.Status, res.Summary.StatusReasons = status(d)
	res.Summary.ObjectiveResult = verdict(d, res.Summary)
	res.Summary.ExampleRowIDs = examples(d.Rows)
	res.Summary.Projects = projects(d)
	if len(d.Rows) > maxRows {
		return nil, &LimitError{Message: fmt.Sprintf("%d detail rows exceed the %d-row limit", len(d.Rows), maxRows)}
	}
	total := 0
	digests := make([]string, 0, len(d.Rows))
	var stream bytes.Buffer
	for _, r := range d.Rows {
		line, err := Canonical(r)
		if err != nil {
			return nil, err
		}
		if len(line) > maxRowBytes {
			return nil, &LimitError{Message: fmt.Sprintf("row %s is %d bytes, over the %d-byte limit", r.ID, len(line), maxRowBytes)}
		}
		total += len(line) + 1
		if total > maxDetailBytes {
			return nil, &LimitError{Message: fmt.Sprintf("the detail stream exceeds its %d-byte limit", maxDetailBytes)}
		}
		res.Lines = append(res.Lines, line)
		digests = append(digests, Sum(line))
		stream.Write(line)
		stream.WriteByte('\n')
	}
	res.Summary.DetailCount = len(res.Lines)
	res.Summary.DetailSHA256 = Sum(stream.Bytes())
	res.Summary.ComparisonID = ComparisonID(pair.Before.ID, pair.After.ID, pair.ObjectiveCanonical, digests)
	summary, err := fitSummary(&res.Summary)
	if err != nil {
		return nil, err
	}
	res.summary = summary
	return res, nil
}

// SummaryLine returns the canonical summary record.
func (r *Result) SummaryLine() []byte { return r.summary }

// Row returns the canonical line of one detail row, or false for an unknown ID.
func (r *Result) Row(id string) ([]byte, bool) {
	for i, row := range r.Rows {
		if row.ID == id {
			return r.Lines[i], true
		}
	}
	return nil, false
}

func fitSummary(s *Summary) ([]byte, error) {
	data, err := Canonical(s)
	if err != nil || len(data) <= summaryCap {
		return data, err
	}
	s.ProjectsOmitted, s.Projects = len(s.Projects), []ProjectSummary{}
	if data, err = Canonical(s); err != nil || len(data) <= summaryCap {
		return data, err
	}
	for i := range s.Coverage {
		if len(s.Coverage[i].Reasons) > 2 {
			s.Coverage[i].Reasons = append(s.Coverage[i].Reasons[:2:2], fmt.Sprintf("+%d_more", len(s.Coverage[i].Reasons)-2))
		}
	}
	if data, err = Canonical(s); err != nil || len(data) <= summaryCap {
		return data, err
	}
	return nil, &LimitError{Message: fmt.Sprintf("the reconciled summary is %d bytes, over its %d-byte cap", len(data), summaryCap)}
}

// selectedUnit reports whether a requested member reaches a unit on its own side within the
// objective scope; known is false when member attribution is unavailable.
func selectedUnit(pair *Pair, pp *ProjectPair, s *state, u *unit) (selected, known bool, keys []string) {
	if pair.Objective == nil || pp.Requested == nil {
		return false, true, nil
	}
	if u.precision == PrecisionCopy && s.inv != nil && s.inv.MemberReason != "" {
		return false, false, nil
	}
	reach := u.members
	if len(reach) == 0 && u.precision == PrecisionCopy && s.p.Graph != nil && len(s.p.Graph.WorkspaceMembers) == 0 {
		reach = []memberReach{{Dir: ".", Scope: u.scope}}
	}
	for _, m := range reach {
		if slices.Contains(pp.Requested, m.Dir) && (pair.Objective.Scope != "prod" || m.Scope == "prod") {
			selected = true
			keys = append(keys, "member|"+pp.Key+"|"+m.Dir)
		}
	}
	return selected, true, keys
}

// exclusive reports whether every non-root member reaching a unit is requested.
func exclusive(pp *ProjectPair, u *unit) bool {
	for _, m := range u.members {
		if m.Dir != "." && !slices.Contains(pp.Requested, m.Dir) {
			return false
		}
	}
	return true
}

func stateFor(pp *ProjectPair, side int) *state {
	if side == 0 {
		return pp.Before
	}
	return pp.After
}

func associate(pair *Pair, meta *rowMeta, r *Row) {
	if pair.Objective == nil {
		r.Association = AssocDescriptive
		return
	}
	pp := meta.pp
	switch r.Kind {
	case KindAdvisory:
		if pair.Objective.Kind == "bounded" {
			associateBounded(pair, meta, r)
			return
		}
		associateAdvisory(pair, meta, r)
	case KindMovement:
		associateMovement(pair, meta, r)
	default:
		if pp == nil || pp.Requested != nil {
			r.Association = AssocObjective
		} else {
			r.Association = AssocCollateral
		}
	}
}

// associateBounded ties an advisory row to the bounded objective targets it names, else collateral.
func associateBounded(pair *Pair, meta *rowMeta, r *Row) {
	pp := meta.pp
	r.Association = AssocCollateral
	for _, t := range pair.Objective.Targets {
		unitKey := pair.Targets[t.Key()]
		if ProjectKey(t.Dir, t.Ecosystem) != pp.Key || r.Advisory == nil || !namesAdvisory(r.Advisory.IDs, t.Ecosystem, r.Subject, t.Advisory) {
			continue
		}
		for _, u := range meta.before {
			if u.key == unitKey && meta.entry != nil && meta.entry.before != nil && namesAdvisory(meta.entry.before.IDs, t.Ecosystem, meta.entry.pkg, t.Advisory) {
				r.Association = AssocObjective
				r.ObjectiveKeys = append(r.ObjectiveKeys, t.Key())
			}
		}
	}
	r.ObjectiveKeys = sortedUnique(r.ObjectiveKeys)
}

// associateAdvisory ties an advisory row to a severity-threshold or all-advisories objective by band and selected units.
func associateAdvisory(pair *Pair, meta *rowMeta, r *Row) {
	pp := meta.pp
	// An unknown band is not below the floor: it could lie at or above it.
	unknownBand := pair.Objective.Kind == "threshold" && (meta.entry == nil || meta.entry.band() == "unknown")
	if pair.Objective.Kind == "threshold" && !unknownBand && severityRank[meta.entry.band()] < severityRank[pair.Objective.SeverityFloor] {
		r.Association = AssocCollateral
		return
	}
	selected, unknown := false, false
	var keys []string
	for side, units := range [][]*unit{meta.before, meta.after} {
		for _, u := range units {
			sel, known, k := selectedUnit(pair, pp, stateFor(pp, side), u)
			selected = selected || sel
			unknown = unknown || !known
			keys = append(keys, k...)
		}
	}
	switch {
	case selected && unknownBand:
		r.Association = AssocUnknown
		r.Reasons = sortedUnique(append(r.Reasons, ReasonSeverityUnknown))
	case selected:
		r.Association = AssocObjective
	case unknown:
		r.Association = AssocUnknown
	default:
		r.Association = AssocCollateral
	}
	r.ObjectiveKeys = sortedUnique(keys)
	if selected && len(meta.before) == 1 && len(meta.after) == 1 && meta.before[0].precision == PrecisionCopy {
		was, is := exclusive(pp, meta.before[0]), exclusive(pp, meta.after[0])
		label := map[[2]bool]string{{true, true}: ReasonSelectedExclusive, {false, false}: ReasonSelectedShared,
			{false, true}: ReasonSharedToExclusive, {true, false}: ReasonExclusiveToShared}[[2]bool{was, is}]
		r.Reasons = sortedUnique(append(r.Reasons, label))
	}
}

// associateMovement ties a movement row to the requested workspace members that reach its nodes.
func associateMovement(pair *Pair, meta *rowMeta, r *Row) {
	pp := meta.pp
	if pp == nil || pp.Requested == nil {
		r.Association = AssocCollateral
		return
	}
	if meta.owned {
		// A manifest or declaration change belongs to the member whose manifest holds it.
		r.Association = AssocCollateral
		if slices.Contains(pp.Requested, meta.owner) && (pair.Objective.Scope != "prod" || !meta.ownerDev) {
			r.Association, r.ObjectiveKeys = AssocObjective, []string{"member|" + pp.Key + "|" + meta.owner}
		}
		return
	}
	selected, attributed := false, false
	var keys []string
	for side, nodes := range meta.nodes {
		s := stateFor(pp, side)
		for _, location := range nodes {
			if s.inv == nil || s.inv.MemberReason != "" {
				continue
			}
			reach := s.inv.Reach[location]
			if s.inv.Reach == nil && len(s.p.Graph.WorkspaceMembers) == 0 {
				reach = []memberReach{{Dir: ".", Scope: s.p.Graph.Nodes[location].Scope}}
			}
			for _, m := range reach {
				attributed = true
				if slices.Contains(pp.Requested, m.Dir) && (pair.Objective.Scope != "prod" || m.Scope == "prod") {
					selected = true
					keys = append(keys, "member|"+pp.Key+"|"+m.Dir)
				}
			}
		}
	}
	switch {
	case selected:
		r.Association = AssocObjective
	case attributed:
		r.Association = AssocCollateral
	default:
		r.Association = AssocUnattributed
	}
	r.ObjectiveKeys = sortedUnique(keys)
}

func tallyAdd(t *Tally, lu *ledgerUnit) {
	if lu.side == 0 {
		if !lu.affected {
			t.BeforeUnknown++
			return
		}
		t.BeforeAffected++
		switch lu.class {
		case OutcomeCleared:
			t.Cleared++
		case OutcomeRemaining:
			t.Remaining++
		default:
			t.Inconclusive++
		}
		if lu.ambiguous {
			t.AmbiguousBefore++
		}
		return
	}
	if !lu.affected {
		t.AfterUnknown++
		return
	}
	t.AfterAffected++
	switch lu.class {
	case "survivor":
		t.Survivors++
	case OutcomeNew:
		t.New++
	default:
		t.UnresolvedAfter++
	}
	if lu.ambiguous {
		t.AmbiguousAfter++
	}
}

func count(d *Delta) Counts {
	pair := d.Pair
	c := Counts{ByEcosystem: []KeyedTally{}, ByBand: []KeyedTransits{}}
	whole := map[string]*Tally{PrecisionCopy: {}, PrecisionRecord: {}}
	selected := map[string]*Tally{PrecisionCopy: {}, PrecisionRecord: {}}
	selectedReason := ""
	if pair.Objective == nil {
		selectedReason = ReasonDescriptive
	}
	byEco := map[string]*Tally{}
	present := map[string]bool{}
	for _, lu := range d.ledger {
		prec := lu.u.precision
		present[prec] = true
		tallyAdd(whole[prec], lu)
		ek := lu.pp.Ecosystem + "|" + prec
		if byEco[ek] == nil {
			byEco[ek] = &Tally{}
		}
		tallyAdd(byEco[ek], lu)
		if pair.Objective == nil {
			continue
		}
		sel, known, _ := selectedUnit(pair, lu.pp, stateFor(lu.pp, lu.side), lu.u)
		if !known {
			selectedReason = ReasonMemberAttribution
		}
		if sel && (pair.Objective.Kind != "threshold" || severityRank[lu.band] >= severityRank[pair.Objective.SeverityFloor]) {
			tallyAdd(selected[prec], lu)
		}
	}
	for _, pp := range pair.Projects {
		for _, s := range []*state{pp.Before, pp.After} {
			if s == nil {
				continue
			}
			if copyPrecision(s.p) {
				present[PrecisionCopy] = true
			} else {
				present[PrecisionRecord] = true
			}
		}
	}
	for _, prec := range []string{PrecisionCopy, PrecisionRecord} {
		uc := UnitCounts{}
		if present[prec] {
			uc.Whole = whole[prec]
		} else {
			uc.WholeReason = "no_" + prec + "_precision_project"
		}
		if selectedReason == "" && present[prec] {
			uc.Selected = selected[prec]
		} else if selectedReason != "" {
			uc.SelectedReason = selectedReason
		} else {
			uc.SelectedReason = "no_" + prec + "_precision_project"
		}
		if prec == PrecisionCopy {
			c.Copy = uc
		} else {
			c.Record = uc
		}
	}
	for _, k := range slices.Sorted(maps.Keys(byEco)) {
		parts := strings.SplitN(k, "|", 2)
		c.ByEcosystem = append(c.ByEcosystem, KeyedTally{Key: parts[0], Unit: parts[1], Tally: *byEco[k]})
	}
	bands := map[string]*Transitions{}
	var sel *Transitions
	if pair.Objective != nil && selectedReason == "" {
		sel = &Transitions{}
	}
	for _, r := range d.Rows {
		if r.Kind != KindAdvisory {
			continue
		}
		addTransition(&c.Transitions.Whole, r.Outcome)
		if sel != nil && r.Association == AssocObjective {
			addTransition(sel, r.Outcome)
		}
		band := "unknown"
		if e := d.meta[r].entry; e != nil {
			band = e.band()
		}
		if bands[band] == nil {
			bands[band] = &Transitions{}
		}
		addTransition(bands[band], r.Outcome)
	}
	c.Transitions.Selected = sel
	for _, band := range []string{"critical", "high", "moderate", "low", "info", "unknown"} {
		if t := bands[band]; t != nil {
			c.ByBand = append(c.ByBand, KeyedTransits{Key: band, Transitions: *t})
		}
	}
	return c
}

func addTransition(t *Transitions, outcome string) {
	switch outcome {
	case OutcomeCleared:
		t.Cleared++
	case OutcomeRemaining:
		t.Remaining++
	case OutcomeNew:
		t.New++
	default:
		t.Inconclusive++
	}
}

var statusRank = map[string]int{"complete": 0, "changed": 1, "partial": 2, "unavailable": 3}

func rollup(entries []Coverage) []Coverage {
	byDim := map[string]*Coverage{}
	var order []string
	for _, e := range entries {
		c := byDim[e.Dimension]
		if c == nil {
			c = &Coverage{Project: "*", Dimension: e.Dimension, Status: "complete"}
			byDim[e.Dimension] = c
			order = append(order, e.Dimension)
		}
		if statusRank[e.Status] > statusRank[c.Status] {
			c.Status = e.Status
		}
		c.Reasons = append(c.Reasons, e.Reasons...)
	}
	out := []Coverage{}
	slices.Sort(order)
	for _, dim := range order {
		c := byDim[dim]
		c.Reasons = sortedUnique(c.Reasons)
		if len(c.Reasons) > exampleLimit {
			c.Reasons = append(c.Reasons[:exampleLimit:exampleLimit], fmt.Sprintf("+%d_more", len(c.Reasons)-exampleLimit))
		}
		out = append(out, *c)
	}
	return out
}

// statusDimensions are the coverage dimensions whose limitation makes a result partial.
var statusDimensions = map[string]bool{"detection": true, "graph": true, "member_reach": true}

func status(d *Delta) (string, []string) {
	pair := d.Pair
	reasons := append([]string{}, d.reasons...)
	if pair.Binding.Status == BindingConflict || slices.Contains(d.reasons, ReasonNoProjectOnBothSides) {
		return "incomparable", sortedUnique(append(reasons, pair.Binding.Reasons...))
	}
	if pair.Binding.Status != BindingBound {
		reasons = append(reasons, bindingReason(pair.Binding.Status))
	}
	if len(pair.Binding.BeforeDowngrades) != 0 || len(pair.Binding.AfterDowngrades) != 0 {
		reasons = append(reasons, ReasonLegacyEvidence)
	}
	for _, pp := range pair.Projects {
		reasons = append(reasons, pp.Reasons...)
	}
	for _, c := range d.coverage {
		if statusDimensions[c.Dimension] && (c.Status == "partial" || c.Status == "unavailable") {
			reasons = append(reasons, c.Dimension+"_"+c.Status)
		}
	}
	for _, r := range d.Rows {
		if r.Kind == KindAdvisory && r.Outcome == OutcomeInconclusive {
			reasons = append(reasons, ReasonInconclusiveRows)
			break
		}
	}
	if len(reasons) == 0 {
		return "complete", []string{}
	}
	return "partial", sortedUnique(reasons)
}

func verdict(d *Delta, s Summary) *ObjectiveResult {
	pair := d.Pair
	o := pair.Objective
	if o == nil {
		return nil
	}
	res := &ObjectiveResult{Kind: o.Kind, Reasons: []string{}, Targets: []TargetResult{}}
	for _, r := range d.Rows {
		switch {
		case r.Kind == KindAdvisory && r.Outcome == OutcomeNew:
			res.Regressions++
		case r.Kind == KindMovement && r.Association == AssocCollateral:
			res.Collateral++
		}
	}
	if s.Status == "incomparable" {
		res.Result, res.Reasons = "inconclusive", []string{ReasonIncomparable}
		return res
	}
	unresolved := unresolvedObjectiveReasons(d)
	if o.Kind == "bounded" {
		boundedVerdict(d, res, unresolved)
	} else {
		selectionVerdict(d, s, res, unresolved)
	}
	// A met objective that rests on a live-feed clear says so, since that basis is weaker than a
	// frozen source or a two-sided predicate.
	if res.Result == "met_in_compared_state" && slices.ContainsFunc(d.Rows, func(r *Row) bool {
		return r.Kind == KindAdvisory && r.Association == AssocObjective && r.Outcome == OutcomeCleared &&
			strings.HasSuffix(r.MatchBasis, BasisSuffixBeforePredicate)
	}) {
		res.Reasons = sortedUnique(append(res.Reasons, ReasonBeforePredicateClears))
	}
	return res
}

// unresolvedObjectiveReasons lists binding, project and coverage gaps that stop the objective from being met.
func unresolvedObjectiveReasons(d *Delta) []string {
	pair := d.Pair
	var unresolved []string
	if pair.Binding.Status != BindingBound {
		unresolved = append(unresolved, bindingReason(pair.Binding.Status))
	}
	requested := map[string]bool{}
	for _, pp := range pair.Projects {
		if pp.Requested != nil {
			requested[pp.Key] = true
			unresolved = append(unresolved, pp.Reasons...)
		}
	}
	for _, c := range d.coverage {
		if requested[c.Project] && statusDimensions[c.Dimension] && c.Status != "complete" && c.Status != "changed" {
			unresolved = append(unresolved, c.Dimension+"_"+c.Status)
		}
	}
	return unresolved
}

// boundedVerdict resolves each bounded target from its advisory rows and sets the objective result.
func boundedVerdict(d *Delta, res *ObjectiveResult, unresolved []string) {
	o := d.Pair.Objective
	open := false
	for _, t := range o.Targets {
		tr := TargetResult{Key: t.Key(), Outcome: OutcomeInconclusive}
		matched := false
		for _, r := range d.Rows {
			if r.Kind != KindAdvisory || !slices.Contains(r.ObjectiveKeys, t.Key()) {
				continue
			}
			outcome := r.Outcome
			if outcome == OutcomeCleared && t.Unit == "copy" && r.Precision != PrecisionCopy {
				outcome = OutcomeInconclusive
				unresolved = append(unresolved, ReasonCopyProofRequired)
			}
			// Rows of one target that disagree never resolve to the more favourable one: a
			// remaining row keeps it open, any other disagreement leaves it inconclusive.
			switch {
			case !matched:
				tr.Outcome, tr.RowID = outcome, r.ID
			case outcome == tr.Outcome:
			case outcome == OutcomeRemaining:
				tr.Outcome, tr.RowID = outcome, r.ID
			case tr.Outcome != OutcomeRemaining:
				tr.Outcome = OutcomeInconclusive
				unresolved = append(unresolved, ReasonTargetRowsDisagree)
			}
			matched = true
		}
		switch tr.Outcome {
		case OutcomeRemaining:
			open = true
		case OutcomeInconclusive:
			unresolved = append(unresolved, ReasonTargetInconclusive)
		}
		res.Targets = append(res.Targets, tr)
	}
	switch {
	case open:
		res.Result = "open"
	case len(unresolved) != 0:
		res.Result = "inconclusive"
	default:
		res.Result = "met_in_compared_state"
	}
	res.Reasons = sortedUnique(unresolved)
}

// selectionVerdict sets the result of a threshold or all-advisories objective from the selected-unit tallies.
func selectionVerdict(d *Delta, s Summary, res *ObjectiveResult, unresolved []string) {
	var copySel, recordSel *Tally = s.Counts.Copy.Selected, s.Counts.Record.Selected
	if s.Counts.Copy.SelectedReason == ReasonMemberAttribution {
		unresolved = append(unresolved, ReasonMemberAttribution)
	}
	residual, unknown := 0, 0
	for _, t := range []*Tally{copySel, recordSel} {
		if t != nil {
			residual += t.AfterAffected
			unknown += t.AfterUnknown + t.Inconclusive
		}
	}
	if unknown != 0 {
		unresolved = append(unresolved, ReasonSelectedUnresolved)
	}
	for _, r := range d.Rows {
		if r.Kind != KindAdvisory {
			continue
		}
		if r.Association == AssocObjective && r.Outcome == OutcomeInconclusive {
			unresolved = append(unresolved, ReasonObjectiveInconclusive)
		}
		if r.Outcome != OutcomeCleared && slices.Contains(r.Reasons, ReasonSeverityUnknown) {
			unresolved = append(unresolved, ReasonSeverityUnknown)
		}
	}
	switch {
	case residual != 0:
		res.Result = "open"
		unresolved = append(unresolved, ReasonResidualAffectedUnits)
	case len(unresolved) != 0:
		res.Result = "inconclusive"
	default:
		res.Result = "met_in_compared_state"
	}
	res.Reasons = sortedUnique(unresolved)
}

func examples(rows []*Row) Examples {
	e := Examples{Cleared: []string{}, Remaining: []string{}, New: []string{}, Inconclusive: []string{}, Movement: []string{},
		Scope: []string{}, Policy: []string{}, Source: []string{}, Coverage: []string{}}
	add := func(list *[]string, id string) {
		if len(*list) < exampleLimit {
			*list = append(*list, id)
		}
	}
	for _, r := range rows {
		switch r.Kind {
		case KindAdvisory:
			switch r.Outcome {
			case OutcomeCleared:
				add(&e.Cleared, r.ID)
			case OutcomeRemaining:
				add(&e.Remaining, r.ID)
			case OutcomeNew:
				add(&e.New, r.ID)
			default:
				add(&e.Inconclusive, r.ID)
			}
		case KindMovement:
			add(&e.Movement, r.ID)
		case KindScope:
			add(&e.Scope, r.ID)
		case KindPolicy:
			add(&e.Policy, r.ID)
		case KindSource:
			add(&e.Source, r.ID)
		case KindCoverage:
			add(&e.Coverage, r.ID)
		}
	}
	return e
}

func projects(d *Delta) []ProjectSummary {
	out := []ProjectSummary{}
	for _, pp := range d.Pair.Projects {
		ps := ProjectSummary{Project: pp.Key, Status: "complete", Reasons: append([]string{}, pp.Reasons...)}
		limited := len(pp.Reasons) != 0
		for _, c := range d.coverage {
			if c.Project == pp.Key && c.Status != "complete" {
				ps.Reasons = append(ps.Reasons, c.Dimension+"_"+c.Status)
				limited = limited || statusDimensions[c.Dimension] && c.Status != "changed"
			}
		}
		for _, r := range d.Rows {
			if d.meta[r].pp == pp {
				ps.Rows++
			}
		}
		if pp.Before == nil || pp.After == nil {
			ps.Status = "absent"
		} else if limited {
			ps.Status = "partial"
		}
		ps.Reasons = sortedUnique(ps.Reasons)
		out = append(out, ps)
	}
	return out
}
