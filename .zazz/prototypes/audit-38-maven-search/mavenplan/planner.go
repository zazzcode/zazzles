package mavenplan

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
)

// planner chooses the changes. Its state is the project after every change that was accepted in
// the part that it searches.
type planner struct {
	ask    *observer
	policy Policy
	start  *state
	tried  []Attempt
	first  map[string]bool // the versions of the project without a change, by name@version
	aimed  map[Copy]bool   // the aims that the caller named, or nil for every affected copy
	line                   // the part that is searched
	// crossing says that the second part is searched: a change may leave the major line.
	crossing bool
	forcing  bool   // the forced routes are tried: a misfit is no refusal
	stage    string // the step of the search that is running
	route    route  // the kind of change that is searched now
	// texts holds, while the rows of a part are written, the text that the rows so far wrote at
	// the place of each value.
	texts map[string]string
}

// line is a part as the search left it: its steps, and what the search found out about the
// copies that it leaves.
type line struct {
	now     *state
	steps   []step             // the accepted changes in their order
	refusal map[Copy][]refusal // why values that lead to a copy got no target
	// forced holds, for a copy, the candidate that would clear it and is no step.
	forced map[Copy]forcedRoute
	looked map[string]Looked // how far the search for a value went, by the value and its side of the line
}

func (p *planner) fresh() line {
	return line{now: p.start, refusal: map[Copy][]refusal{}, forced: map[Copy]forcedRoute{}, looked: map[string]Looked{}}
}

// The steps of a search, as Spent.StoppedIn names them.
const (
	stageRaises       = "first part, raises inside the major line"
	stagePins         = "first part, pins inside the major line"
	stageRaisesAcross = "second part, raises across the major line"
	stageRaisesAfter  = "second part, raises inside the major line"
	stagePinsAfter    = "second part, pins inside the major line"
	stagePinsAcross   = "second part, pins across the major line"
	stageForced       = "forced routes"
)

// forcedRoute is a candidate that clears a copy and is no step.
type forcedRoute struct {
	offer   offer
	changes []Setting // the candidate first, then its companions
	misfits []Misfit
	cleared []Copy
	look    int
	route   route  // the kind of change that the candidate was tried as
	reason  string // of the copy
}

// step is one accepted change, with the project before and after it.
type step struct {
	offer         offer
	to            string
	with          []Setting // the companions that complete it
	before, after *state
	forced        bool
	misfits       []Misfit // of a forced step: what it adds
}

// route is a kind of change on one side of the breaking line.
type route struct {
	pin, breaking bool
}

// side names a value on one side of the line, for what the search found out about it there.
func (r route) side(v Value) string { return fmt.Sprint(v.key(), "\x00", r.breaking) }

// run finds the two parts of the plan. Each is searched on the project as it is.
//
// The first part has the raises inside the major line and then the pins inside it, on the raised
// project. The second part is searched when the first leaves an aim. It begins with the raises
// across the line of the values that lead to such an aim, goes on as the first part does, on top
// of them, and ends with the pins across the line. So for each copy the order of routes is that of
// the other ecosystems: a raise inside the breaking line, a pin inside it, a raise across it, a
// pin across it.
//
// search ends with the budget, ctx does not.
func run(ctx, search context.Context, ask *observer) (Result, error) {
	p := &planner{ask: ask, policy: ask.record.Policy, first: map[string]bool{}}
	if aims := p.policy.Aims; aims != nil {
		p.aimed = map[Copy]bool{}
		for _, c := range aims {
			p.aimed[c] = true
		}
	}
	if err := p.begin(ctx); err != nil {
		return Result{}, err
	}
	// cut says that the first part was not searched to its end.
	cut, stoppedIn := false, ""
	err := p.inside(search)
	lines := []line{p.line}
	switch {
	case errors.Is(err, errSpent):
		cut, stoppedIn = true, p.stage
	case err != nil:
		return Result{}, err
	case len(p.now.aims) > 0:
		left := p.now.aims
		p.line = p.fresh()
		err := p.across(search, left)
		switch {
		case errors.Is(err, errSpent):
			// A second part that was not searched to its end is none: what it has so far says
			// nothing about the steps of the first that it did not reach.
			stoppedIn = p.stage
		case err != nil:
			return Result{}, err
		case sameSteps(lines[0].steps, p.steps):
			// Nothing crosses a line: it is the first part again, and it knows which routes
			// across the line there are for the copies that it leaves.
			lines[0] = p.line
		default:
			lines = append(lines, p.line)
		}
	}
	parts := make([]Part, len(lines))
	for i := range lines {
		p.line = lines[i]
		cut := cut && i == 0
		if p.policy.Forced && stoppedIn == "" {
			if err := p.force(search); errors.Is(err, errSpent) {
				cut, stoppedIn = true, p.stage
			} else if err != nil {
				return Result{}, err
			}
		}
		look, confirmed, err := p.confirm(ctx)
		if err != nil {
			return Result{}, err
		}
		if parts[i], err = p.part(ctx, look, cut, confirmed); err != nil {
			return Result{}, err
		}
	}
	return p.result(parts, stoppedIn), nil
}

// sameSteps reports whether two parts make the same changes in the same order.
func sameSteps(a, b []step) bool {
	return slices.EqualFunc(a, b, func(a, b step) bool {
		return a.to == b.to && a.offer.value.key() == b.offer.value.key() && sameSettings(a.with, b.with)
	})
}

// begin looks at the project without a change.
func (p *planner) begin(ctx context.Context) error {
	look, err := p.ask.look(ctx, 0, nil, false)
	if err != nil {
		return err
	}
	found := p.ask.record.Looks[look]
	if found.Failed != "" {
		return fmt.Errorf("the project cannot be resolved as it is: %s", found.Detail)
	}
	// Before anybody is asked about a package: a project that was not read whole gets no plan.
	if len(found.Gaps) > 0 {
		return fmt.Errorf("%w: %s", ErrIncomplete, found.Gaps[0])
	}
	p.start = &state{look: look, copies: p.ask.seen[look].copies}
	p.line = p.fresh()
	for c, h := range p.start.copies {
		for _, version := range h.versions {
			p.first[c.Package+"@"+version] = true
		}
	}
	return p.classify(ctx, p.start, nil)
}

// inside searches the first part. Nothing in it leaves a major line: no target, and no companion.
func (p *planner) inside(ctx context.Context) error {
	p.crossing = false
	p.stage = stageRaises
	if err := p.follow(ctx, route{}, nil); err != nil {
		return err
	}
	p.stage = stagePins
	return p.follow(ctx, route{pin: true}, nil)
}

// across searches the second part, for the aims that the first part left. A raise across the line
// is tried only for a value that leads to one of them, and goes first: a step inside the line can
// hold a package where a step across it needs it higher. What such a raise is judged by are all
// aims that the value leads to, not only those that were left.
func (p *planner) across(ctx context.Context, left map[Copy][]string) error {
	p.crossing, p.ask.wholes = true, 2
	p.stage = stageRaisesAcross
	if err := p.follow(ctx, route{breaking: true}, left); err != nil {
		return err
	}
	p.stage = stageRaisesAfter
	if err := p.follow(ctx, route{}, nil); err != nil {
		return err
	}
	p.stage = stagePinsAfter
	if err := p.follow(ctx, route{pin: true}, nil); err != nil {
		return err
	}
	p.stage = stagePinsAcross
	return p.follow(ctx, route{pin: true, breaking: true}, nil)
}

// force tries the forced routes after the steps of a part, each on top of the last. Those that
// still clear, and do no other harm, are the forced changes of the part. They are kept apart from
// the steps, and each one names the misfits that it adds.
func (p *planner) force(ctx context.Context) error {
	p.forcing, p.stage = true, stageForced
	defer func() { p.forcing = false }()
	for _, c := range sortedCopies(p.now.aims) {
		route, ok := p.forced[c]
		if _, open := p.now.aims[c]; !ok || !open {
			continue
		}
		look, err := p.ask.look(ctx, p.now.look, route.changes, false)
		if err != nil {
			return err
		}
		found, _, err := p.judged(ctx, route.offer, route.changes, look, false)
		if err != nil {
			return err
		}
		if found == nil {
			continue
		}
		more := added(p.ask.record.Looks[p.now.look].Misfits, p.ask.record.Looks[found.state.look].Misfits)
		p.steps = append(slices.Clip(p.steps), step{route.offer, found.to, found.with, p.now, found.state, true, more})
		p.now = found.state
	}
	return nil
}

// follow tries every value of a route once. wanted names the open copies that the route is for;
// nil is all.
func (p *planner) follow(ctx context.Context, r route, wanted map[Copy][]string) error {
	p.route = r
	tried := map[string]bool{}
	for {
		var err error
		if p.now.sources, err = p.ask.sources(ctx, p.now.look, sortedCopies(p.now.aims)); err != nil {
			return err
		}
		o, ok := p.next(r, wanted, tried)
		if !ok {
			return nil
		}
		tried[o.value.key()] = true
		found, err := p.search(ctx, o, r)
		if err != nil {
			return err
		}
		if found == nil {
			continue
		}
		p.steps = append(slices.Clip(p.steps), step{offer: found.offer, to: found.to, with: found.with, before: p.now, after: found.state})
		p.now = found.state
	}
}

// offer is a value with the open copies that it leads to.
type offer struct {
	value  Value
	copies []Copy
	own    []Copy // those whose own version the value is
	pin    bool
	wanted bool // it leads to a copy that the route is for
}

// next returns the value to try next. A raise that leads to more copies goes first. Pins go in the
// order of the copies, each copy's pins in their own order. A value has all open copies that it
// leads to, and it is tried when one of them is wanted.
func (p *planner) next(r route, wanted map[Copy][]string, tried map[string]bool) (offer, bool) {
	var offers []*offer
	byKey := map[string]*offer{}
	for _, c := range sortedCopies(p.now.aims) {
		_, want := wanted[c]
		for _, v := range p.now.sources[c].of(r) {
			key := v.key()
			if tried[key] {
				continue
			}
			o := byKey[key]
			if o == nil {
				o = &offer{value: v, pin: r.pin}
				byKey[key], offers = o, append(offers, o)
			}
			o.add(c, v)
			o.wanted = o.wanted || want || wanted == nil
		}
	}
	offers = slices.DeleteFunc(offers, func(o *offer) bool { return !o.wanted })
	if len(offers) == 0 {
		return offer{}, false
	}
	if r.pin {
		return *offers[0], true
	}
	return *slices.MinFunc(offers, func(a, b *offer) int {
		return cmp.Or(cmp.Compare(len(b.copies), len(a.copies)), cmp.Compare(a.value.key(), b.value.key()))
	}), true
}

func (s Sources) of(r route) []Value {
	switch {
	case r.pin:
		return s.Pins
	case s.Raise != nil:
		return []Value{*s.Raise}
	}
	return nil
}

// add joins another copy to a value. What the first copy says about the value stays.
func (o *offer) add(c Copy, v Value) {
	o.copies = append(o.copies, c)
	if v.Own {
		o.own = append(o.own, c)
	}
}

// confirm resolves every module once more with the whole part. It must give what the steps gave.
// It returns the look of the whole.
func (p *planner) confirm(ctx context.Context) (int, bool, error) {
	if p.now == p.start {
		return p.start.look, true, nil
	}
	look, err := p.ask.look(ctx, p.now.look, nil, true)
	if err != nil {
		return 0, false, err
	}
	found := p.ask.record.Looks[look]
	return look, found.Failed == "" && len(found.Gaps) == 0 && len(found.Moved) == 0 && len(found.Lost) == len(p.ask.record.Looks[p.start.look].Lost) &&
		slices.Equal(found.Misfits, p.ask.record.Looks[p.now.look].Misfits), nil
}
