package mavenplan

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"example.test/resolver/mavenversion"
)

// maxRefused bounds how many releases of one value are tried and refused before the search gives
// the value up on one side of the breaking line: the newest, the lowest, and four more below the
// newest. The steps between those double, so they reach back over fifteen releases.
const maxRefused = 6

// refusal says why a release is no target.
type refusal struct{ reason, detail string }

// target is a release that was tried and accepted.
type target struct {
	// offer is the value that the step is of. It is the one that was searched, or the first of
	// its companions when that makes it needless: see needed.
	offer   offer
	to      string
	with    []Setting // its companions
	state   *state
	cleared []Copy // of the copies that the value was tried for
	// left orders the targets of one value: what the project still has with it.
	left [2]int
}

// search finds the target of a value on one side of the line, or nil. Of the releases that clear
// an aim, do no harm and fit, the target is the one that leaves the fewest advisories on the aims
// of the project, then the fewest misfits, then the lowest: Policy.Target names the rule.
//
// Not every release is tried. The search assumes that a later release leaves no more than an
// earlier one. It takes the newest release that is a target, and then the lowest one that leaves
// no more than that. Where the assumption does not hold, a lower release is missed; the one that
// is named was tried.
func (p *planner) search(ctx context.Context, o offer, r route) (*target, error) {
	from := p.now.inUse(o)
	releases, err := p.above(ctx, o, r, from)
	if err != nil || len(releases) == 0 {
		return nil, err
	}
	versions := map[string][]string{o.value.Artifact: releases}
	for _, c := range o.own {
		versions[c.Package] = releases
	}
	p.ask.prepare(ctx, versions)
	s := &seeker{p: p, o: o, from: from, releases: releases, barred: map[int]*refusal{}, known: map[int]outcome{}}
	defer func() { p.looked[r.side(o.value)] = s.looked() }()
	best, at, err := s.newest(ctx)
	if best == nil || err != nil {
		return nil, err
	}
	if best, err = s.lowest(ctx, best, at); err != nil {
		return nil, err
	}
	return p.trim(ctx, best)
}

// seeker tries the releases of one value. Each is asked about once.
type seeker struct {
	p        *planner
	o        offer
	from     string
	releases []string         // from the lowest
	barred   map[int]*refusal // why the facts alone say that a release is no target, or nil
	known    map[int]outcome  // of the releases that were tried
	// floor is the version that another module has, when a trial said that the value lowers it:
	// every release below it does the same.
	floor string
}

// outcome is what a trial of a release gave: a target or a refusal.
type outcome struct {
	target *target
	no     *refusal
}

// free reports whether the facts allow a release: no trial is needed to refuse the others.
func (s *seeker) free(ctx context.Context, i int) (bool, error) {
	if s.floor != "" && mavenversion.Compare(s.releases[i], s.floor) < 0 {
		return false, nil
	}
	no, asked := s.barred[i]
	if !asked {
		var err error
		if no, err = s.p.noTarget(ctx, s.o, s.from, s.releases[i]); err != nil {
			return false, err
		}
		s.barred[i] = no
	}
	return no == nil, nil
}

// at tries a release that the facts allow.
func (s *seeker) at(ctx context.Context, i int) (outcome, error) {
	if found, ok := s.known[i]; ok {
		return found, nil
	}
	found, no, err := s.p.try(ctx, s.o, s.releases[i])
	if err != nil {
		return outcome{}, err
	}
	if no != nil && no.reason == ReasonLowers {
		s.floor = later(s.floor, no.detail)
	}
	s.known[i] = outcome{found, no}
	return s.known[i], nil
}

// between returns a release between two places that the facts allow, the nearest to the middle.
func (s *seeker) between(ctx context.Context, low, high int) (int, bool, error) {
	return s.middle(low, high, func(i int) (bool, error) { return s.free(ctx, i) })
}

// middle returns the place between two others that is nearest to their middle and may be tried.
func (s *seeker) middle(low, high int, may func(int) (bool, error)) (int, bool, error) {
	middle := (low + high + 1) / 2
	for _, i := range slices.Concat(upTo(middle, high), downTo(middle-1, low)) {
		if ok, err := may(i); ok || err != nil {
			return i, ok, err
		}
	}
	return 0, false, nil
}

// upTo counts from a place to the one before high, downTo from a place to the one after low.
func upTo(from, high int) []int {
	var places []int
	for i := from; i < high; i++ {
		places = append(places, i)
	}
	return places
}

func downTo(from, low int) []int {
	var places []int
	for i := from; i > low; i-- {
		places = append(places, i)
	}
	return places
}

// newest returns the newest release that is a target, and its place.
//
// The newest release of all is tried first. When it does harm or does not fit, the usual cause is
// that it is too new for the project: it asks for the next line of a package. So the lowest
// release is tried next. When that one is a target, the newest target lies between the two and is
// found by halving. When it is not, the search goes down from the newest in steps that double, so
// that a few trials reach far back, and halves between the target that it finds and the lowest
// refused release above it. It gives the value up after maxRefused refusals.
func (s *seeker) newest(ctx context.Context) (*target, int, error) {
	top, err := s.next(ctx, len(s.releases)-1, -1)
	if top < 0 || err != nil {
		return nil, 0, err
	}
	got, err := s.at(ctx, top)
	switch {
	case err != nil:
		return nil, 0, err
	case got.target != nil:
		return got.target, top, nil
	case got.no.reason == ReasonNotCleared:
		// What the newest release does not clear, a lower one is taken not to clear.
		return nil, 0, nil
	}
	found, above, refused := -1, top, 1
	low, err := s.next(ctx, 0, top)
	if err != nil {
		return nil, 0, err
	}
	if low < top {
		if got, err = s.at(ctx, low); err != nil {
			return nil, 0, err
		}
		if got.target != nil {
			found = low
		} else {
			refused++
		}
	}
	for i, back := top-1, 2; found < 0 && refused < maxRefused && i > low; i, back = i-back, back*2 {
		if i, err = s.next(ctx, i, low); err != nil {
			return nil, 0, err
		}
		if i <= low {
			break
		}
		if got, err = s.at(ctx, i); err != nil {
			return nil, 0, err
		}
		if got.target != nil {
			found = i
		} else {
			refused, above = refused+1, i
		}
	}
	if found < 0 {
		return nil, 0, nil
	}
	for {
		i, ok, err := s.between(ctx, found, above)
		if err != nil {
			return nil, 0, err
		}
		if !ok {
			return s.known[found].target, found, nil
		}
		if got, err = s.at(ctx, i); err != nil {
			return nil, 0, err
		}
		if got.target != nil {
			found = i
		} else {
			above = i
		}
	}
}

// next returns the first release from a place towards an end that the facts allow, or the end.
func (s *seeker) next(ctx context.Context, i, end int) (int, error) {
	step := 1
	if end < i {
		step = -1
	}
	for ; i != end; i += step {
		if free, err := s.free(ctx, i); free || err != nil {
			return i, err
		}
	}
	return end, nil
}

// lowest returns the lowest release that leaves no more than the best one does. A release that,
// by the facts alone, leaves more advisories on the copies whose version the value is leaves
// more, and is not tried. The lowest of the others is tried first: for a value that is the
// version of its aims, that one is often the answer, and one trial says so.
func (s *seeker) lowest(ctx context.Context, best *target, at int) (*target, error) {
	most, err := s.ownLeft(ctx, at)
	if err != nil {
		return nil, err
	}
	able := func(i int) (bool, error) {
		free, err := s.free(ctx, i)
		if !free || err != nil {
			return false, err
		}
		left, err := s.ownLeft(ctx, i)
		return left <= most, err
	}
	low := -1
	for i := 0; i < at && low < 0; i++ {
		ok, err := able(i)
		if err != nil {
			return nil, err
		}
		if ok {
			low = i
		}
	}
	// Every release up to low leaves more than the best one, every one from at on does not.
	for i, ok := low, low >= 0; ok; {
		got, err := s.at(ctx, i)
		if err != nil {
			return nil, err
		}
		if got.target != nil && !worse(got.target, best) {
			best, at = got.target, i
		} else {
			low = i
		}
		if i, ok, err = s.middle(low, at, able); err != nil {
			return nil, err
		}
	}
	return best, nil
}

// ownLeft counts, from the facts, the advisories that a release leaves on the packages whose
// version the value is.
func (s *seeker) ownLeft(ctx context.Context, i int) (int, error) {
	left := 0
	var names []string
	for _, c := range s.o.own {
		if slices.Contains(names, c.Package) {
			continue
		}
		names = append(names, c.Package)
		advisories, err := s.p.ask.affecting(ctx, c.Package, s.releases[i])
		if err != nil {
			return 0, err
		}
		left += len(advisories.IDs)
	}
	return left, nil
}

// worse reports whether a target leaves more than another one.
func worse(a, b *target) bool { return slices.Compare(a.left[:], b.left[:]) > 0 }

// looked says how far the search went.
func (s *seeker) looked() Looked {
	places := slices.Sorted(maps.Keys(s.known))
	found := Looked{Releases: len(s.releases), Tried: len(places)}
	for _, no := range s.barred {
		if no != nil {
			found.RuledOut++
		}
	}
	if len(places) > 0 {
		found.Lowest, found.Newest = s.releases[places[0]], s.releases[places[len(places)-1]]
	}
	return found
}

// leaves is what orders the targets of a value. With the rule of the plan it is the number of
// advisories that the aims of the project still have, then the number of edges that do not fit.
// With TargetLowest it is the number of the value's copies that stay open.
func (p *planner) leaves(o offer, next *state, cleared []Copy) [2]int {
	if p.policy.Target == TargetLowest {
		return [2]int{len(o.copies) - len(cleared), 0}
	}
	advisories := 0
	for _, ids := range next.aims {
		advisories += len(ids)
	}
	return [2]int{advisories, len(p.ask.record.Looks[next.look].Misfits)}
}

// trim drops every change of an accepted step without which the project resolves to the same: no
// row of a plan changes nothing in the look that it stands on.
func (p *planner) trim(ctx context.Context, found *target) (*target, error) {
	if len(found.with) == 0 {
		return found, nil
	}
	changes := append([]Setting{{Value: found.offer.value, To: found.to}}, found.with...)
	look, rest, err := p.needed(ctx, found.state.look, changes)
	if err != nil || len(rest) == len(changes) {
		return found, err
	}
	trimmed, _, err := p.judged(ctx, offerOf(found.offer, rest), rest, look, false)
	return trimmed, err
}

// needed returns the changes of a candidate without those that change nothing, and their look. A
// candidate that its own companions make needless is dropped as any other row.
func (p *planner) needed(ctx context.Context, look int, changes []Setting) (int, []Setting, error) {
	for i := 0; i < len(changes) && len(changes) > 1; {
		rest := slices.Delete(slices.Clone(changes), i, i+1)
		without, err := p.ask.look(ctx, p.now.look, rest, false)
		if err != nil {
			return 0, nil, err
		}
		if p.sameProject(without, look) {
			changes, look = rest, without
		} else {
			i++
		}
	}
	return look, changes, nil
}

// offerOf returns the offer of a candidate whose changes were trimmed. When the value that was
// searched is no longer among them, the first companion is the change of the step.
func offerOf(o offer, changes []Setting) offer {
	if changes[0].Value.key() == o.value.key() {
		return o
	}
	changes[0].Companion = ""
	return offer{value: changes[0].Value, copies: o.copies, pin: changes[0].Value.adds()}
}

// sameProject reports whether two looks resolved to the same: the same packages in every module,
// and the same edges that do not fit.
func (p *planner) sameProject(a, b int) bool {
	one, other := p.ask.record.Looks[a], p.ask.record.Looks[b]
	held := func(a, b held) bool { return slices.Equal(a.versions, b.versions) && a.scope == b.scope }
	return one.Failed == "" && other.Failed == "" && slices.Equal(one.Gaps, other.Gaps) && len(one.Lost) == len(other.Lost) &&
		slices.Equal(one.Misfits, other.Misfits) && maps.EqualFunc(p.ask.seen[a].copies, p.ask.seen[b].copies, held)
}

// inUse returns the version of the artifact that a value sets: the one in the modules that the value
// leads to or, for a parent or a BOM, which no module holds, what the text means.
func (s *state) inUse(o offer) string {
	version := ""
	for _, c := range o.copies {
		version = later(version, highest(s.copies[Copy{c.Module, o.value.Artifact}].versions))
	}
	return cmp.Or(version, o.value.InUse)
}

func later(a, b string) string {
	if mavenversion.Compare(a, b) < 0 {
		return b
	}
	return a
}

// above returns the releases on one side of the breaking line that may follow by their text, from
// the lowest.
func (p *planner) above(ctx context.Context, o offer, r route, from string) ([]string, error) {
	if from == "" {
		return nil, nil
	}
	list, err := p.ask.releases(ctx, o.value.Artifact)
	if err != nil {
		return nil, err
	}
	releases := sortedAbove(list.Versions, from)
	// A release is a candidate when every package that reads the value has it: one property can
	// set two packages, and one of them can end where the other goes on.
	for _, reader := range o.value.Readers {
		if reader == o.value.Artifact {
			continue
		}
		other, err := p.ask.releases(ctx, reader)
		if err != nil {
			return nil, err
		}
		releases = slices.DeleteFunc(releases, func(release string) bool { return !slices.Contains(other.Versions, release) })
	}
	return slices.DeleteFunc(releases, func(release string) bool {
		return !mavenversion.Eligible(from, release) || breaking(from, release) != r.breaking
	}), nil
}

func sortedAbove(versions []string, from string) []string {
	above := slices.DeleteFunc(slices.Clone(versions), func(v string) bool {
		return !mavenversion.Valid(v) || mavenversion.Compare(v, from) <= 0
	})
	// The text decides between two that Maven orders as equal, so the order of the list does not.
	slices.SortFunc(above, func(a, b string) int { return cmp.Or(mavenversion.Compare(a, b), cmp.Compare(a, b)) })
	return slices.Compact(above)
}

// unusable says why a release that may follow by its text is no target, or nil. The order is that of
// the cost of the answers. A release published before the one in use is none: a high number can be
// an old date, such as 20040902.021138 above 1.6.1.
func (p *planner) unusable(ctx context.Context, name, from, release string) (*refusal, error) {
	advisories, err := p.ask.affecting(ctx, name, release)
	switch {
	case err != nil:
		return nil, err
	case len(advisories.IDs) > 0:
		return &refusal{ReasonNoClearRelease, release + " has " + strings.Join(advisories.IDs, ", ")}, nil
	case !advisories.Known:
		return &refusal{ReasonAdvisoriesUnknown, release}, nil
	}
	return p.untimely(ctx, name, from, release)
}

// noTarget says why the facts alone rule a release of a value out, or nil. A value that is the
// version of aims is tried at a release that clears one of them: a release that clears none clears
// nothing. Another value is tried at a release of its own package that no advisory affects.
func (p *planner) noTarget(ctx context.Context, o offer, from, release string) (*refusal, error) {
	names := []string{o.value.Artifact}
	if len(o.own) > 0 {
		names = nil
		for _, c := range o.own {
			if !slices.Contains(names, c.Package) {
				names = append(names, c.Package)
			}
		}
	}
	var no *refusal
	clear := false
	for _, name := range names {
		advisories, err := p.ask.affecting(ctx, name, release)
		switch {
		case err != nil:
			return nil, err
		case len(advisories.IDs) > 0:
			no = cmp.Or(no, &refusal{ReasonNoClearRelease, release + " has " + strings.Join(advisories.IDs, ", ")})
		case !advisories.Known:
			no = cmp.Or(no, &refusal{ReasonAdvisoriesUnknown, release})
		default:
			clear = true
		}
	}
	if !clear {
		return no, nil
	}
	return p.untimely(ctx, o.value.Artifact, from, release)
}

func (p *planner) untimely(ctx context.Context, name, from, release string) (*refusal, error) {
	installed, err := p.ask.published(ctx, name, from)
	if err != nil {
		return nil, err
	}
	published, err := p.ask.published(ctx, name, release)
	switch {
	case err != nil:
		return nil, err
	case installed.At == nil:
		return &refusal{ReasonTimeUnknown, from}, nil
	case published.At == nil:
		return &refusal{ReasonTimeUnknown, release}, nil
	case published.At.Before(*installed.At):
		return &refusal{ReasonPublishedBefore, release}, nil
	case p.policy.Now.Sub(*published.At) < p.policy.MinimumAge:
		return &refusal{ReasonTooNew, release}, nil
	}
	return nil, nil
}

// try resolves the project with one more change, completes it with its companions and judges what
// that does. It returns a target or a refusal.
func (p *planner) try(ctx context.Context, o offer, to string) (*target, *refusal, error) {
	changes := []Setting{{Value: o.value, To: to}}
	look, err := p.ask.look(ctx, p.now.look, changes, false)
	if err != nil {
		return nil, nil, err
	}
	if look, changes, err = p.complete(ctx, look, changes); err != nil {
		return nil, nil, err
	}
	// A step is counted as it is written: without the rows that change nothing.
	if len(changes)-1 > maxCompanions {
		if look, changes, err = p.needed(ctx, look, changes); err != nil {
			return nil, nil, err
		}
	}
	return p.judged(ctx, offerOf(o, changes), changes, look, len(changes)-1 > maxCompanions)
}

// judged judges the look of a candidate with its companions. many says that it has more of them
// than a step may have.
func (p *planner) judged(ctx context.Context, o offer, changes []Setting, look int, many bool) (*target, *refusal, error) {
	to := changes[0].To
	next := &state{look: look, copies: p.ask.seen[look].copies}
	no, err := p.judge(ctx, changes, next)
	if err != nil {
		return nil, nil, err
	}
	var cleared []Copy
	if no == nil {
		for _, c := range o.copies {
			if next.clears(c) {
				cleared = append(cleared, c)
			}
		}
		if len(cleared) == 0 {
			no = &refusal{ReasonNotCleared, ""}
		}
	}
	if no == nil {
		no = p.fit(o, changes, look, cleared, many)
	}
	p.note(o, to, look, len(cleared), no)
	if no != nil {
		return nil, no, nil
	}
	return &target{o, to, changes[1:], next, cleared, p.leaves(o, next, cleared)}, nil, nil
}

// note keeps the attempt. A search that comes back to known answers does not repeat it.
func (p *planner) note(o offer, to string, look, clears int, no *refusal) {
	a := Attempt{Manifest: o.value.Manifest, Section: o.value.Section, Profile: o.value.Profile, Name: o.value.Name,
		To: to, Look: look, Clears: clears}
	if no != nil {
		a.Refused, a.Detail = no.reason, no.detail
		for _, c := range o.copies {
			p.refusal[c] = append(p.refusal[c], refusal{no.reason, strings.TrimSuffix(o.value.Name+" "+to+": "+no.detail, ": ")})
		}
	}
	if !slices.ContainsFunc(p.tried, func(b Attempt) bool { return a.Look == b.Look && a.To == b.To && a.Name == b.Name }) {
		p.tried = append(p.tried, a)
	}
}

// judge fills the state after a trial and says what harm the change does, if any.
func (p *planner) judge(ctx context.Context, changes []Setting, next *state) (*refusal, error) {
	found := p.ask.record.Looks[next.look]
	if found.Failed != "" {
		return &refusal{found.Failed, found.Detail}, nil
	}
	// A declaration that lost its version, and that no companion gave one, says more than the gap
	// that it is.
	if lost := p.lostIn(found); len(lost) > 0 {
		v := lost[0].Value
		return &refusal{ReasonLosesVersion, fmt.Sprintf("%s: the declaration of %s has no version any more", v.Manifest, v.Name)}, nil
	}
	if len(found.Gaps) > 0 {
		return &refusal{ReasonIncomplete, found.Gaps[0]}, nil
	}
	if err := p.classify(ctx, next, p.now); err != nil {
		return nil, err
	}
	moved := differences(p.now.copies, next.copies)
	for _, m := range moved {
		if ids := next.open[m.Copy]; ids != nil && p.now.open[m.Copy] == nil {
			return &refusal{ReasonBringsAffected, fmt.Sprintf("%s with %s", nameOf(m), strings.Join(ids, ", "))}, nil
		}
		if next.unknown[m.Copy] && !p.now.unknown[m.Copy] {
			return &refusal{ReasonAdvisoriesUnknown, nameOf(m)}, nil
		}
		// The versions that a pin sets are those with its text. It must not take one back.
		if m.goesDown() && slices.ContainsFunc(changes, func(c Setting) bool { return c.Value.adds() && highest(m.To) == c.To }) {
			return &refusal{ReasonLowers, highest(m.From)}, nil
		}
	}
	for _, m := range moved {
		if no, err := p.ineligible(ctx, m); no != nil || err != nil {
			return no, err
		}
	}
	return nil, nil
}

func nameOf(m Move) string { return m.Package + "@" + strings.Join(m.To, ", ") }

// ineligible says why a version that a change brings in is none that may be brought in: it is a
// pre-release where there was none, or it is too new. A version that the project has already may
// come to another module. The release times are not compared here as they are for a target: a
// family of packages can hold a late fix of an old line and go to the next line.
func (p *planner) ineligible(ctx context.Context, m Move) (*refusal, error) {
	for _, version := range m.To {
		if slices.Contains(m.From, version) || p.first[m.Package+"@"+version] {
			continue
		}
		if mavenversion.PreRelease(version) && !mavenversion.PreRelease(highest(m.From)) {
			return &refusal{ReasonBringsIneligible, m.Package + "@" + version + " is a pre-release"}, nil
		}
		if p.policy.MinimumAge <= 0 {
			continue
		}
		published, err := p.ask.published(ctx, m.Package, version)
		switch {
		case err != nil:
			return nil, err
		case published.At == nil:
			return &refusal{ReasonBringsIneligible, "the time of " + m.Package + "@" + version + " is not known"}, nil
		case p.policy.Now.Sub(*published.At) < p.policy.MinimumAge:
			return &refusal{ReasonBringsIneligible, m.Package + "@" + version + " is too new"}, nil
		}
	}
	return nil, nil
}

// fit judges a candidate last, after every other harm and after "clears nothing": a look that
// adds a misfit is no step, and neither is one with more companions than a step may have. Such a
// candidate is a forced route of the copies that it clears. A copy keeps the one that adds the
// fewest misfits: of two releases of one value that add as many, the lower one, and of two
// values, the one that was tried first.
func (p *planner) fit(o offer, changes []Setting, look int, cleared []Copy, many bool) *refusal {
	more := added(p.ask.record.Looks[p.now.look].Misfits, p.ask.record.Looks[look].Misfits)
	if p.forcing || len(more) == 0 && !many {
		return nil
	}
	no, reason := &refusal{ReasonDoesNotFit, sentences(more)}, ReasonFixDoesNotFit
	if many {
		var names []string
		for _, c := range changes[1:] {
			names = append(names, c.Value.Name+" "+c.To)
		}
		no, reason = &refusal{ReasonManyCompanions, fmt.Sprintf("%d, and a step has at most %d: %s", len(names), maxCompanions, strings.Join(names, ", "))}, ReasonFixManyCompanions
	}
	for _, c := range cleared {
		known, has := p.forced[c]
		lower := has && len(more) == len(known.misfits) && known.offer.value.key() == o.value.key() && mavenversion.Compare(changes[0].To, known.changes[0].To) < 0
		if !has || len(more) < len(known.misfits) || lower {
			p.forced[c] = forcedRoute{o, changes, more, cleared, look, p.route, reason}
		}
	}
	return no
}
