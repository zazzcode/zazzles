package mavenplan

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"example.test/resolver/mavenversion"
)

// part writes one part down: the steps of the line that the planner holds, and why its open aims
// are left. Without a confirmed resolution of the whole there are no steps.
func (p *planner) part(ctx context.Context, look int, cut, confirmed bool) (Part, error) {
	record := p.ask.record
	part := Part{Changes: []Change{}, Open: []OpenCopy{}, Look: look}
	end := p.now
	if !confirmed {
		end, p.steps, part.Look = p.start, nil, p.start.look
	}
	p.texts = map[string]string{}
	for _, s := range p.steps {
		if s.forced {
			part.Forced = p.withStep(part.Forced, s)
		} else {
			part.Changes = p.withStep(part.Changes, s)
		}
	}
	// The misfits of the project with the part: the look of the last step. The look at the whole
	// has the same ones, or the part is not confirmed.
	part.Misfits = FitCount{len(record.Looks[p.start.look].Misfits), len(record.Looks[end.look].Misfits)}
	// An aim for whose version the facts name no advisory is left, and no trial was run for it.
	for _, c := range slices.SortedFunc(slices.Values(p.policy.Aims), compareCopies) {
		if _, affected := p.start.open[c]; !affected {
			versions := orEmpty(p.start.copies[c].versions)
			part.Open = append(part.Open, OpenCopy{Copy: c, Installed: versions, Planned: versions, Advisories: []string{}, Reason: ReasonSourcesDisagree})
		}
	}
	for _, c := range sortedCopies(end.aims) {
		open := OpenCopy{Copy: c, Installed: orEmpty(p.start.copies[c].versions), Planned: end.copies[c].versions, Advisories: end.open[c],
			NewAdvisories: newOnes(p.start.open[c], end.open[c])}
		switch {
		case !confirmed:
			open.Reason = ReasonNotConfirmed
		case cut:
			open.Reason = ReasonTrialLimit
		default:
			if err := p.explain(ctx, &open); err != nil {
				return Part{}, err
			}
		}
		part.Open = append(part.Open, open)
	}
	slices.SortFunc(part.Open, func(a, b OpenCopy) int { return compareCopies(a.Copy, b.Copy) })
	return part, nil
}

// result joins the parts and says what each is to the other.
func (p *planner) result(parts []Part, stoppedIn string) Result {
	record := p.ask.record
	result := Result{Claim: Claim, Inside: parts[0], Unknown: orNone(sortedCopies(p.start.unknown)), Tried: slices.Clip(p.tried), Asked: record,
		Spent: Spent{Trials: p.ask.used(), Documents: record.Documents, Stopped: record.Stopped, StoppedIn: stoppedIn}}
	result.NotAimed = len(p.start.open) - len(p.start.aims)
	if result.Tried == nil {
		result.Tried = []Attempt{}
	}
	inside := clearedBy(parts[0].Changes)
	result.Counts = Counts{Aims: len(p.start.aims), Inside: len(inside), Left: len(p.start.aims) - len(inside)}
	p.alternatives(result.Inside.Changes, nil)
	if len(parts) == 1 {
		return result
	}
	second := &parts[1]
	result.Across = second
	across := clearedBy(second.Changes)
	for c := range across {
		if inside[c] == 0 {
			result.Counts.OnlyAcross++
		}
	}
	result.Counts.Left -= result.Counts.OnlyAcross
	for c := range inside {
		if across[c] == 0 {
			result.Counts.OnlyInside++
		}
	}
	for i := range result.Inside.Open {
		result.Inside.Open[i].OtherPart = across[result.Inside.Open[i].Copy]
	}
	for i := range second.Open {
		second.Open[i].OtherPart = inside[second.Open[i].Copy]
	}
	for i := range result.Inside.Changes {
		c := &result.Inside.Changes[i]
		c.Second = &Standing{Fate: StandsNotNeeded}
		key := c.value().key()
		for j, other := range second.Changes {
			if k := slices.IndexFunc(other.Edits(), func(e Edit) bool { return e.value().key() == key }); k >= 0 {
				c.Second.Fate, c.Second.Step = StandsSame, j+1
				if to := other.Edits()[k].To; to != c.To {
					c.Second.Fate, c.Second.To = StandsWithOtherText, to
				}
				break
			}
		}
		for _, k := range c.Clears {
			if across[k.Copy] == 0 {
				c.Second.Left = append(c.Second.Left, k.Copy)
			}
		}
	}
	p.alternatives(result.Inside.Changes, second.Changes)
	p.alternatives(second.Changes, result.Inside.Changes)
	return result
}

// clearedBy returns the copies that the steps of a part clear, each with its step, counted from 1.
func clearedBy(changes []Change) map[Copy]int {
	cleared := map[Copy]int{}
	for i, c := range changes {
		for _, k := range c.Clears {
			cleared[k.Copy] = i + 1
		}
	}
	return cleared
}

// row is the row of a setting at this place of the plan. Where an earlier row wrote to the place
// of the value, the row changes that text, and states nothing that the entry states already.
func (p *planner) row(s Setting) Edit {
	e := editOf(s)
	if written, ok := p.texts[s.Value.key()]; ok && written != e.From {
		e.From, e.Line, e.Scope, e.Exclusions = written, 0, "", nil
	}
	return e
}

// alternatives names, for each step of a part, what the search found for its value on the other
// side of the major line: the step of the other part for the value or, when it has none, the
// release there that cleared the most when it was tried. A step that writes across the line gets
// the one inside it, and a step inside it the one across.
func (p *planner) alternatives(changes, others []Change) {
	for i := range changes {
		c := &changes[i]
		var found *Alternative
		for _, other := range others {
			if other.value().key() == c.value().key() && other.Breaking != c.Breaking && other.InUse == c.InUse {
				found = &Alternative{To: other.To, Clears: len(other.Clears)}
				for _, k := range other.Clears {
					found.Covered = append(found.Covered, k.Copy)
				}
			}
		}
		if found == nil {
			var best *Attempt
			for j, a := range p.tried {
				same := a.Manifest == c.Manifest && a.Section == c.Section && a.Profile == c.Profile && a.Name == c.Name
				if same && breaking(c.InUse, a.To) != c.Breaking && (best == nil || a.Clears > best.Clears) {
					best = &p.tried[j]
				}
			}
			if best != nil {
				found = &Alternative{To: best.To, Clears: best.Clears, Refused: best.Refused, Detail: best.Detail}
			}
		}
		switch {
		case found == nil:
		case c.Breaking:
			c.Alternatives = &Alternatives{WithinLine: found}
		default:
			c.Alternatives = &Alternatives{FullCoverage: found}
		}
	}
}

func orNoMisfits(misfits []Misfit) []Misfit {
	if misfits == nil {
		return []Misfit{}
	}
	return misfits
}

func orNone(copies []Copy) []Copy {
	if copies == nil {
		return []Copy{}
	}
	return copies
}

// withStep adds an accepted step to the rows of a part. The rows are made in their order, so each
// one names the text that stands in the file when it is made: the text that an earlier row wrote
// there, where one did.
func (p *planner) withStep(changes []Change, s step) []Change {
	v := s.offer.value
	c := Change{Action: Raise, Edit: p.row(Setting{Value: v, To: s.to}), Artifact: v.Artifact, InUse: s.before.inUse(s.offer), Misfits: s.misfits, Look: s.after.look}
	if s.offer.pin {
		c.Action = Pin
	}
	c.Size, c.Breaking = mavenversion.Change(c.InUse, s.to), breaking(c.InUse, s.to)
	cross := func(v Value, from, to string) {
		if from != "" && from != to && breaking(from, to) {
			c.Crosses = append(c.Crosses, Crossing{Name: v.Name, Package: v.Artifact, From: from, To: to})
		}
	}
	cross(v, c.InUse, s.to)
	p.texts[v.key()] = s.to
	for _, companion := range s.with {
		e := p.row(companion)
		c.Companions = append(c.Companions, e)
		cross(companion.Value, s.before.versionOf(companion.Value), e.To)
		p.texts[e.value().key()] = e.To
	}
	for _, copied := range sortedCopies(s.after.aims) {
		// Named, not refused: a raise of a parent moves open aims to other affected versions,
		// and later steps clear them.
		if more := newOnes(p.start.open[copied], s.after.aims[copied]); len(more) > 0 && !slices.Equal(s.before.aims[copied], s.after.aims[copied]) {
			c.AddsAdvisories = append(c.AddsAdvisories, Worse{copied, more})
		}
	}
	for _, copied := range sortedCopies(s.before.aims) {
		if !s.after.clears(copied) {
			continue
		}
		c.Clears = append(c.Clears, Cleared{Copy: copied, From: s.before.copies[copied].versions,
			To: orEmpty(s.after.copies[copied].versions), Advisories: s.before.open[copied]})
	}
	c.Moves.add(differences(s.before.copies, s.after.copies), c.Clears)
	return append(changes, c)
}

// add counts the packages without a cleared copy and names the copies that a person should see.
func (m *Moves) add(moved []Move, cleared []Cleared) {
	if m.Breaking == nil {
		m.Breaking, m.Down, m.Scopes = []Move{}, []Move{}, []Move{}
	}
	const changed, added, removed = 1, 2, 4
	packages := map[string]int{}
	for _, move := range moved {
		switch {
		case len(move.From) == 0:
			packages[move.Package] |= added
		case len(move.To) == 0:
			packages[move.Package] |= removed
		case !slices.Equal(move.From, move.To):
			packages[move.Package] |= changed
		}
		if move.breaks() {
			m.Breaking = append(m.Breaking, move)
		}
		if move.goesDown() {
			m.Down = append(m.Down, move)
		}
		if move.stays() && move.FromScope != move.ToScope {
			m.Scopes = append(m.Scopes, move)
		}
	}
	for _, c := range cleared {
		delete(packages, c.Package)
	}
	for _, how := range packages {
		switch { // A package that moves in one module and is new in another moves.
		case how&changed != 0 || how == added|removed:
			m.Moved++
		case how == added:
			m.Added++
		default:
			m.Removed++
		}
	}
}

// refusalOrder is the order in which a copy names the harm that its trials did.
var refusalOrder = []string{ReasonLosesVersion, ReasonBringsAffected, ReasonBringsIneligible, ReasonAdvisoriesUnknown, ReasonIncomplete, ReasonLowers, ReasonFailed, ReasonRegistryUnreadable}

// explain says why a copy is left. That no release may take its place says more than what a trial
// of another value did.
func (p *planner) explain(ctx context.Context, open *OpenCopy) error {
	release, no, err := p.clearRelease(ctx, open.Package, highest(open.Planned))
	if err != nil {
		return err
	}
	// A change that would clear the copy says more than that no release of the copy itself is
	// clear: the change can take the package away.
	if route, ok := p.forced[open.Copy]; ok {
		if no == nil {
			open.Release = release
		}
		open.Reason, open.Detail = route.reason, route.offer.value.Name+" "+route.changes[0].To+": "+sentences(route.misfits)
		if route.reason == ReasonFixManyCompanions {
			open.Detail = fmt.Sprintf("%s %s with %d companions, and a step has at most %d", route.offer.value.Name, route.changes[0].To, len(route.changes)-1, maxCompanions)
		}
		open.Forced = &ForcedRoute{route.changes, orNoMisfits(route.misfits), route.cleared, route.look, p.looked[route.route.side(route.offer.value)]}
		return nil
	}
	if no != nil {
		open.Reason, open.Detail = no.reason, no.detail
		// A release that is too new carries its time, so that a reader knows when the wait ends.
		if no.reason == ReasonTooNew {
			first, _, _ := strings.Cut(no.detail, "; ")
			published, err := p.ask.published(ctx, open.Package, first)
			if err != nil {
				return err
			}
			open.Published = published.At
		}
		return nil
	}
	open.Release = release
	values := p.now.sources[open.Copy]
	if values.Raise == nil && len(values.Pins) == 0 {
		open.Reason, open.Detail = ReasonNoValue, values.Reason
		return nil
	}
	for _, reason := range refusalOrder {
		if i := slices.IndexFunc(p.refusal[open.Copy], func(r refusal) bool { return r.reason == reason }); i >= 0 {
			open.Reason, open.Detail = reason, p.refusal[open.Copy][i].detail
			return nil
		}
	}
	open.Reason = ReasonNotCleared
	return nil
}

// clearOrder says which of the reasons against single releases speaks for all of them.
var clearOrder = []string{ReasonTooNew, ReasonTimeUnknown, ReasonAdvisoriesUnknown, ReasonOtherQualifier, ReasonPublishedBefore, ReasonNoClearRelease}

// clearRelease returns the lowest release that may follow the installed one and that no advisory
// affects, or why there is none.
func (p *planner) clearRelease(ctx context.Context, name, installed string) (string, *refusal, error) {
	list, err := p.ask.releases(ctx, name)
	if err != nil {
		return "", nil, err
	}
	if list.Problem != "" {
		return "", &refusal{ReasonRegistryUnreadable, list.Problem}, nil
	}
	against := map[string][]string{}
	releases := sortedAbove(list.Versions, installed)
	p.ask.prepare(ctx, map[string][]string{name: releases})
	for _, release := range releases {
		var no *refusal
		var err error
		if mavenversion.Eligible(installed, release) {
			no, err = p.unusable(ctx, name, installed, release)
		} else {
			no, err = p.otherwiseClear(ctx, name, release)
		}
		if err != nil {
			return "", nil, err
		}
		if no == nil {
			return release, nil, nil
		}
		against[no.reason] = append(against[no.reason], no.detail)
	}
	for _, reason := range clearOrder {
		if details := against[reason]; len(details) > 0 {
			return "", &refusal{reason, strings.Join(slices.Compact(details[max(0, len(details)-3):]), "; ")}, nil
		}
	}
	return "", &refusal{ReasonNoClearRelease, "no release is higher"}, nil
}

// otherwiseClear is the refusal of a release whose text does not let it follow.
func (p *planner) otherwiseClear(ctx context.Context, name, release string) (*refusal, error) {
	answer, err := p.ask.affecting(ctx, name, release)
	if err != nil {
		return nil, err
	}
	if len(answer.IDs) > 0 || !answer.Known {
		return &refusal{ReasonNoClearRelease, release}, nil
	}
	return &refusal{ReasonOtherQualifier, release}, nil
}
