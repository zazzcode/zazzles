package judge

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// AssessableUse reports whether the candidate has a model assessment.
func AssessableUse(u analysis.CandidateUse) bool {
	return !analysispacks.ObservationOnly(u.Kind) && u.Kind != "xss_data_candidate"
}

func securitySinkPriority(u analysis.CandidateUse) int {
	if !AssessableUse(u) {
		return 2
	}
	if u.Kind == "input_validation_candidate" {
		return 1
	}
	return 0
}

// ScheduleOptions bounds assessment calls and records exact per-candidate traces.
type ScheduleOptions struct {
	Limit int
	// Concurrency caps in-flight assessment requests; 0 or less means 1.
	Concurrency                   int
	SkippedFamilies, OnlyFamilies []string
	SaveTrace                     func(string, DecisionTrace) error
}

// planned is one assessable candidate after the offline plan pass.
type planned struct {
	index      int // into report.Uses
	rank       int // position in priority order
	group      int
	phase      string
	use        analysis.CandidateUse
	signature  string
	shares     bool // signature computed; the candidate may reuse or record a decision
	preview    DecisionTrace
	previewErr error
	spends     bool    // reaches HTTP if dispatched with the limiter open
	slot       bool    // assigned a request slot by the plan pass
	offline    *result // pre-dispatch outcome of a candidate that cannot reach HTTP
}

// result is one assessment attempt.
type result struct {
	assessment analysis.Assessment
	trace      DecisionTrace
}

// AssessScheduled assesses stable priority groups, reusing only completed equivalent
// decisions. It returns true when a requested assessment or trace is incomplete.
//
// It runs in three passes. The plan pass is offline and sequential: it groups
// candidates by equivalence signature and assigns request slots in priority
// order before any request starts. Dispatch sends each group's leader through a
// pool of opts.Concurrency workers, in waves: a group whose leader did not
// complete promotes its next member into a remaining slot. Finalization then
// walks priority order alone, replaying members, applying limit and halt
// outcomes, saving traces, and writing limitations, so output never depends on
// completion order. With Concurrency 1 it reproduces the serial scheduler.
func (c *Client) AssessScheduled(ctx context.Context, report *analysis.AnalysisReport, opts ScheduleOptions) bool {
	report.SkippedFamilies, report.OnlyFamilies = opts.SkippedFamilies, opts.OnlyFamilies
	n := max(opts.Concurrency, 1)
	rec := accountingFrom(ctx)
	rec.schedule(opts.Limit, n)
	if c.limiter != nil {
		c.limiter.useConcurrency(n)
	}
	order := make([]int, len(report.Uses))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		return securitySinkPriority(report.Uses[order[i]]) < securitySinkPriority(report.Uses[order[j]])
	})
	attachUnreadHelpers(ctx, report, opts)
	groups, early, stops := c.plan(ctx, report, order, opts)
	results := c.waves(ctx, groups, stops, opts.Limit, n)
	failed := c.finalize(ctx, report, order, opts, groups, early, results, stops)
	rec.finish(ctx.Err() != nil)
	return failed
}

// familyExclusion returns the not-run assessment for a family this run excludes.
func familyExclusion(u analysis.CandidateUse, opts ScheduleOptions) (analysis.Assessment, bool) {
	family := analysispacks.FamilySlugForKind(u.Kind)
	if !containsFamily(opts.SkippedFamilies, family) && (len(opts.OnlyFamilies) == 0 || containsFamily(opts.OnlyFamilies, family)) {
		return analysis.Assessment{}, false
	}
	flag, names := "--skip-family", opts.SkippedFamilies
	if len(opts.OnlyFamilies) > 0 {
		flag, names = "--only-family", opts.OnlyFamilies
	}
	return analysis.Assessment{Status: "not_run", Reason: fmt.Sprintf("%s analyzer not used for this run (%s %s)", family, flag, strings.Join(names, ","))}, true
}

// groupStop is why a group stopped sending while it still had members to send:
// the scan had stopped (or its context had ended), or the request cap left
// fewer free use slots (available) than the use slots its next member needed
// (required). Both numbers come from the one decision, so required > available.
type groupStop struct {
	halted              bool
	available, required int
}

// stopAt decides why a group stops sending at the moment its next member
// would be sent: a stopped scan first, then a member that does not fit the
// free use slots. It returns false when the member can be sent.
func (c *Client) stopAt(ctx context.Context, free, cost int) (groupStop, bool) {
	switch {
	case c.limiter.haltReason() != "" || ctx.Err() != nil:
		return groupStop{halted: true}, true
	case free < cost:
		return groupStop{available: free, required: cost}, true
	}
	return groupStop{}, false
}

// plan is the offline, sequential pass. It settles excluded and non-assessable
// candidates, groups the rest by signature in priority order, predicts which
// attempts reach HTTP (Preview plus the size and TPM preflight), and assigns
// request slots to group leaders in priority order until opts.Limit; a leader
// without a slot stops its group (stops). It starts no goroutine and sends
// nothing.
func (c *Client) plan(ctx context.Context, report *analysis.AnalysisReport, order []int, opts ScheduleOptions) (groups [][]planned, early map[int]analysis.Assessment, stops map[int]groupStop) {
	early, stops = map[int]analysis.Assessment{}, map[int]groupStop{}
	rec := accountingFrom(ctx)
	bySignature := map[string]int{}
	for rank, i := range order {
		u := report.Uses[i]
		if a, excluded := familyExclusion(u, opts); excluded {
			rec.skip(u.ID, "family_filter")
			early[i] = a
			continue
		}
		selectOperation(&report.Uses[i])
		u = report.Uses[i]
		if a, fixed := sendGate(u, opts); fixed {
			rec.skip(u.ID, "evidence_gate")
			early[i] = a
			continue
		}
		if !AssessableUse(u) {
			rec.skip(u.ID, "observation_only")
			early[i] = c.Assess(ctx, u) // observation records return before any request
			continue
		}
		p := planned{index: i, rank: rank, use: u, phase: "assessment"}
		var err error
		p.signature, err = c.EquivalenceSignature(u)
		p.shares = err == nil
		p.preview, p.previewErr = c.Preview(u)
		if len(p.preview.Groups) != 0 {
			p.phase = "split"
		}
		// Failed preflight and zero-call size limits do not spend HTTP slots.
		p.spends = p.previewErr == nil && p.preview.RequestBytes > 0 && p.preview.RequestBytes <= requestLimit && !c.limiter.oversized(p.preview.RequestBytes)
		if !p.spends {
			preflightCtx := withAccountingCall(ctx, accountingCall{useID: u.ID, phase: p.phase})
			a, trace := c.AssessTrace(preflightCtx, u) // returns before transport: payload, size or TPM refusal
			p.offline = &result{assessment: a, trace: trace}
		}
		g, ok := bySignature[p.signature]
		if !ok || !p.shares {
			g = len(groups)
			groups = append(groups, nil)
			if p.shares {
				bySignature[p.signature] = g
			}
		}
		p.group = g
		groups[g] = append(groups[g], p)
	}
	// Slots go to each group's first spending member, in priority order.
	var leaders []*planned
	for g := range groups {
		if m := nextSpender(groups[g], 0); m >= 0 {
			leaders = append(leaders, &groups[g][m])
		}
	}
	sort.Slice(leaders, func(i, j int) bool { return leaders[i].rank < leaders[j].rank })
	// A path-group record costs one slot per group request (D-15).
	used := 0
	for k := 0; k < len(leaders); k++ {
		cost := groupCost(leaders[k].preview)
		if used+cost > opts.Limit {
			stops[leaders[k].group], _ = c.stopAt(ctx, opts.Limit-used, cost)
			continue
		}
		leaders[k].slot = true
		used += cost
	}
	return groups, early, stops
}

// nextSpender returns the first member at or after from that reaches HTTP, or -1.
func nextSpender(group []planned, from int) int {
	for m := from; m < len(group); m++ {
		if group[m].spends {
			return m
		}
	}
	return -1
}

// waves dispatches slotted leaders, then promotes the next spending member of
// each group whose dispatched member did not complete. Results are keyed by
// use index.
//
// A group stops sending at the moment its next member would be sent, and
// stopAt names the cause in stops: the scan had stopped (an account failure,
// an unresponsive model or an ended context), or no free use slot was left.
// The plan decides the same way for a leader it leaves without a slot. Every
// cause is fixed before finalize: a preflight refusal in the plan, a group's
// stop in the plan or here, or the dispatched result. finalize only applies
// them and keeps no state about a stop, so priority order decides none.
func (c *Client) waves(ctx context.Context, groups [][]planned, stops map[int]groupStop, limit, n int) map[int]result {
	results := map[int]result{}
	free := limit
	type cursor struct{ group, member int }
	var wave []cursor
	for g := range groups {
		for m := range groups[g] {
			if groups[g][m].slot {
				wave = append(wave, cursor{g, m})
				free -= groupCost(groups[g][m].preview)
			}
		}
	}
	for len(wave) > 0 {
		sort.Slice(wave, func(i, j int) bool {
			return groups[wave[i].group][wave[i].member].rank < groups[wave[j].group][wave[j].member].rank
		})
		leaders := make([]planned, len(wave))
		for k, at := range wave {
			leaders[k] = groups[at.group][at.member]
		}
		for index, r := range c.dispatch(ctx, leaders, n) {
			results[index] = r
		}
		var next []cursor
		for _, at := range wave {
			if results[groups[at.group][at.member].index].assessment.Status == "completed" {
				continue
			}
			m := nextSpender(groups[at.group], at.member+1)
			if m < 0 {
				continue
			}
			cost := groupCost(groups[at.group][m].preview)
			if stop, ok := c.stopAt(ctx, free, cost); ok {
				stops[at.group] = stop
				continue
			}
			groups[at.group][m].slot = true
			next = append(next, cursor{at.group, m})
			free -= cost
		}
		wave = next
	}
	return results
}

// dispatch sends leaders, in the given order, through at most n workers.
func (c *Client) dispatch(ctx context.Context, leaders []planned, n int) map[int]result {
	jobs := make(chan planned)
	out := make(map[int]result, len(leaders))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for w := 0; w < min(n, len(leaders)); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range jobs {
				attemptCtx := withAccountingCall(ctx, accountingCall{group: p.group, useID: p.use.ID, phase: p.phase})
				a, trace := c.AssessTrace(attemptCtx, p.use)
				r := result{assessment: a, trace: trace}
				mu.Lock()
				out[p.index] = r
				mu.Unlock()
			}
		}()
	}
	for _, p := range leaders {
		jobs <- p
	}
	close(jobs)
	wg.Wait()
	return out
}

// finalize walks priority order alone. It replays equivalent members, applies
// the causes fixed before it, saves traces and writes limitations in that
// order. It never sends a request: a member that was not dispatched keeps its
// preflight refusal, or, in a group the stopped scan stopped, is assessed
// against the closed limiter or ended context, or, in a group the request cap
// stopped, receives the request-limit outcome.
func (c *Client) finalize(ctx context.Context, report *analysis.AnalysisReport, order []int, opts ScheduleOptions, groups [][]planned, early map[int]analysis.Assessment, results map[int]result, stops map[int]groupStop) bool {
	rec := accountingFrom(ctx)
	byIndex := map[int]*planned{}
	for g := range groups {
		for m := range groups[g] {
			byIndex[groups[g][m].index] = &groups[g][m]
		}
	}
	attempt := func(p *planned) result {
		if r, ok := results[p.index]; ok {
			return r
		}
		if p.offline != nil { // the plan's preflight refusal: this member never reaches HTTP
			return *p.offline
		}
		// Invariant: a spending member without a result belongs to a group
		// that stopped sending before it, so its group has an entry in stops
		// (plan or waves). The zero groupStop is never a decision.
		stop := stops[p.group]
		if stop.halted {
			attemptCtx := withAccountingCall(ctx, accountingCall{group: p.group, useID: p.use.ID, phase: p.phase})
			a, trace := c.AssessTrace(attemptCtx, p.use) // returns before transport: closed limiter or ended context
			return result{assessment: a, trace: trace}
		}
		rec.cut(p.use.ID, "request_cap", "use_slots", int64(stop.available), int64(stop.required))
		return result{assessment: analysis.Assessment{Status: "not_run", Reason: analysis.JudgeRequestLimitReason}}
	}
	type decision struct {
		id    string
		trace DecisionTrace
	}
	completed := map[string]decision{}
	calls, derived, contexts, undecidable, unknownDestination, unresolvable := 0, 0, 0, 0, 0, 0
	failed := false
	for _, i := range order {
		u := &report.Uses[i]
		if a, ok := early[i]; ok {
			u.Assessment = a
			_, excluded := familyExclusion(*u, opts)
			_, fixed := sendGate(*u, opts)
			if _, v := validationGate(*u, opts); v {
				undecidable++
			} else if a.Reason == ConfiguredDestinationRoleUnresolved {
				unknownDestination++
			} else if fixed && a.FindingStatus != "not_applicable" {
				unresolvable++
			}
			if !excluded && !fixed {
				failed = true
			}
			continue
		}
		p := byIndex[i]
		contexts++
		var trace DecisionTrace
		if previous, ok := completed[p.signature]; p.shares && ok {
			trace = p.preview
			if p.previewErr == nil {
				trace.Response, trace.ResponseBytes, trace.HTTPStatus = previous.trace.Response, previous.trace.ResponseBytes, previous.trace.HTTPStatus
				// An equivalent path-group record shares each group's decision
				// with its equivalent group only.
				trace.Groups = append([]DecisionTrace{}, trace.Groups...)
				for g := range trace.Groups {
					if g < len(previous.trace.Groups) {
						trace.Groups[g].Response, trace.Groups[g].ResponseBytes, trace.Groups[g].HTTPStatus = previous.trace.Groups[g].Response, previous.trace.Groups[g].ResponseBytes, previous.trace.Groups[g].HTTPStatus
					}
				}
				u.Assessment = c.Replay(*u, trace)
				if u.Assessment.Status == "completed" {
					u.Assessment.DeduplicatedFrom = previous.id
					u.Assessment.Usage = nil
					derived++
				}
			}
		} else {
			r := attempt(p)
			u.Assessment, trace = r.assessment, r.trace
			if len(trace.Groups) > 0 {
				for _, g := range trace.Groups {
					if g.HTTPStatus != 0 || g.RequestBytes > 0 && g.RequestBytes <= requestLimit && !notSent(u.Assessment.Reason) {
						calls++
					}
				}
			} else if trace.HTTPStatus != 0 || trace.RequestBytes > 0 && trace.RequestBytes <= requestLimit && !notSent(u.Assessment.Reason) {
				calls++
			}
			if p.shares && u.Assessment.Status == "completed" {
				completed[p.signature] = decision{u.ID, trace}
			}
		}
		if u.Assessment.Status != "completed" {
			failed = true
		}
		if opts.SaveTrace != nil && len(trace.Request) > 0 {
			if err := opts.SaveTrace(u.ID, trace); err != nil {
				report.Limitations = append(report.Limitations, "Decision trace not saved: "+err.Error())
				failed = true
			}
		}
	}
	rec.retainPrimary(report.Uses)
	if sent, unresolved := c.followUps(ctx, report, order, opts, calls, byIndex); sent+unresolved > 0 {
		report.Limitations = append(report.Limitations, fmt.Sprintf("Evidence follow-ups: %d sent beside %d assessment requests, at most one per record; %d named items the snapshot did not resolve exactly.", sent, calls, unresolved))
	}
	reopenFunctionRecords(report.Uses)
	if len(opts.SkippedFamilies) > 0 || len(opts.OnlyFamilies) > 0 {
		report.Limitations = append(report.Limitations, "Analyzer family selection: skipped ["+strings.Join(opts.SkippedFamilies, ",")+"], only ["+strings.Join(opts.OnlyFamilies, ",")+"]. Excluded records remain unassessed; existing deterministic findings are retained. This scope choice is not an assessment.")
	}
	if undecidable > 0 {
		report.Limitations = append(report.Limitations, fmt.Sprintf("%d validation records were not sent to the judge: their field-policy gate lacks required evidence, so no answer could change their Review outcome (%s).", undecidable, ValidationUndecidable))
	}
	if unknownDestination > 0 {
		report.Limitations = append(report.Limitations, fmt.Sprintf("%d configured log records were not sent to the judge: their only evidenced role is an outbound destination (%s).", unknownDestination, ConfiguredDestinationRoleUnresolved))
	}
	if unresolvable > 0 {
		report.Limitations = append(report.Limitations, fmt.Sprintf("%d records were not sent to the judge: a scanner blocker fixes their Review outcome and has no resolution question, so no answer could change it (%s).", unresolvable, BlockerUnresolvable))
	}
	report.Limitations = append(report.Limitations, fmt.Sprintf("Judged %d distinct candidate signatures across %d total entry contexts (%d derived across equivalent entry contexts).", len(completed), contexts, derived))
	return failed
}

// sendGate settles a record no answer could change before any request: the
// validation and configured-destination checks, then the resolution gate (D-7).
func sendGate(u analysis.CandidateUse, opts ScheduleOptions) (analysis.Assessment, bool) {
	if analysis.StoredDocumentOnly(u) {
		return storedDocumentAssessment(), true
	}
	if a, fixed := validationGate(u, opts); fixed {
		return a, true
	}
	if gap, fixed := configuredDestinationOnly(u); fixed {
		return analysis.Assessment{
			Status: "not_run", Reason: gap.Kind, BlockingGaps: []analysis.Gap{gap},
		}, true
	}
	return resolutionGate(u)
}

func containsFamily(names []string, family string) bool {
	for _, name := range names {
		if name == family {
			return true
		}
	}
	return false
}

func storedDocumentAssessment() analysis.Assessment {
	return analysis.Assessment{Status: "not_run", FindingStatus: "not_applicable", Protection: "not_applicable",
		Reason: "The verified insert stores a document without a selector or expression operand."}
}
