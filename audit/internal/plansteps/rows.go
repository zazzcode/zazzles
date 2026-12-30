package plansteps

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

func isRemoval(r digest.Record) bool {
	return r.Kind == digest.KindDependency && r.Action != nil && r.Action.Class == digest.ClassRemove
}

// changes says whether a row changes its own declaration to a release.
func changes(r digest.Record) bool {
	return r.Kind == digest.KindDependency && r.Action != nil && r.Action.Target != "" && !isRemoval(r)
}

func cleared(r digest.Record) digest.Cleared {
	if r.Clears == nil {
		return digest.Cleared{}
	}
	return *r.Clears
}

// fromRows makes the steps of a project whose installed copies are known, in the order of its rows.
func (p *planner) fromRows() (remediationplan.Count, string) {
	members := map[string][]digest.Record{}
	declared := map[string][]string{}
	var replaced, without []string
	for _, r := range p.Records {
		if c := cleared(r); c.Copies != len(c.Refs)+c.More {
			return remediationplan.Count{}, fmt.Sprintf("%s%s: it clears %d copies and names %d", inRows, r.ID, c.Copies, len(c.Refs)+c.More)
		}
		switch {
		case r.Kind == digest.KindPackage && r.Package != nil && r.Action != nil:
			members[r.Package.SetID] = append(members[r.Package.SetID], r)
		case changes(r):
			// What the plan moves holds without a next step. What comes with several declared steps needs them
			// all, so a row counts for every recommendation whose action it holds, not only for its own.
			if _, ids := p.standsFor(r); !p.fromNextStep(r) {
				for _, id := range ids {
					declared[id] = append(declared[id], r.ID)
				}
			}
		case isRemoval(r):
			about, all := p.standsFor(r)
			replaced, without = append(replaced, about...), append(without, all...)
		}
	}
	total := 0
	for _, r := range p.Records {
		credit := cleared(r).Copies
		if r.Order != nil {
			total += credit
		}
		switch {
		case r.Kind == digest.KindRuntime:
			p.runtimeRow(r)
		case r.Kind == digest.KindSet:
			if unbalanced := p.set(r, members[r.ID], declared); unbalanced != "" {
				return remediationplan.Count{}, unbalanced
			}
			delete(members, r.ID)
		case isRemoval(r) || changes(r):
			p.steps = append(p.steps, p.declaredStep(r))
		case r.Order != nil && credit > 0:
			return remediationplan.Count{}, fmt.Sprintf("%s%s: it clears %d copies and has no action of its own", inRows, r.ID, credit)
		}
	}
	for _, r := range p.Records {
		if r.Package != nil && len(members[r.Package.SetID]) > 0 {
			return remediationplan.Count{}, inRows + r.ID + ": its set " + r.Package.SetID + " has no row"
		}
	}
	return p.count(total, remediationplan.BasisCredited), p.carryRest(replaced, without)
}

func (p *planner) runtimeRow(r digest.Record) {
	target := ""
	if r.Action != nil {
		target = r.Action.Target
	}
	for i := range p.actions {
		if a := &p.actions[i]; a.becomes() == raisesRuntime {
			a.held = true
		}
	}
	p.raise(r.ID, target)
}

// declaredBy says whether an edge is the declaration that a row stands for.
func (p *planner) declaredBy(e facts.Edge, r digest.Record) bool {
	return declares(e) && p.manifest(e) == r.Project.Manifest && e.Name == r.Name
}

// movesCopyOf says whether a plan action moves the copy of a row's declaration.
func (p *planner) movesCopyOf(a action, r digest.Record) bool {
	return a.Target != "" && slices.ContainsFunc(a.Selectors, func(e facts.Edge) bool { return p.declaredBy(e, r) })
}

// fromNextStep says whether a row's change comes from a next step. The basis alone does not tell: a row
// of the plan has the same one when its target rests on a projected tree with an unmet peer. An action
// of the plan gives such a row its target.
func (p *planner) fromNextStep(r digest.Record) bool {
	return r.Basis == "step" && !slices.ContainsFunc(p.actions, func(a action) bool { return p.movesCopyOf(a, r) && a.Target == r.Action.Target })
}

// standsFor takes the plan actions that a row stands for. It gives the recommendations that are about
// its declaration, and all that ask for an action on the declaration's copy.
//
// A row that changes its declaration stands for every action on the copy: the digest saves the highest
// release of the copy once, here or in a member. So a row from a next step stands also for the lower
// release of the plan, which it replaces. A removal takes only the place of the upgrade that is about
// its declaration. Another recommendation still moves the copy, which stays where another package
// asks for it.
func (p *planner) standsFor(r digest.Record) (about, all []string) {
	for i := range p.actions {
		a := &p.actions[i]
		if !p.movesCopyOf(*a, r) {
			continue
		}
		all = append(all, a.Recommendations...)
		if a.about() {
			about = append(about, a.Recommendations...)
		}
		a.held = a.held || a.about() || !isRemoval(r)
	}
	return about, all
}

// declaredStep is a row that removes or changes its own declaration.
func (p *planner) declaredStep(r digest.Record) made {
	s := p.newStep(r.ID, r.ID, remediationplan.KindChange, r.Name)
	if s.later = p.fromNextStep(r); s.later {
		s.replaces = slices.ContainsFunc(p.actions, func(a action) bool {
			return p.movesCopyOf(a, r) && p.leavesOption(p.line(a.ChangeSize, a.Current))
		})
	}
	s.Commands = r.Action.Commands
	s.Clears = p.count(cleared(r).Copies, remediationplan.BasisCredited)
	p.unconfirmed(&s, r)
	own := remediationplan.Edit{File: r.Project.Manifest, Value: r.Name, Before: r.Declared, Target: r.Action.Target}
	if isRemoval(r) {
		s.Kind, own.Target, own.Removes = remediationplan.KindRemove, "", true
		s.Edits = []remediationplan.Edit{own}
		return s
	}
	s.Line = p.line(r.Action.Change, r.Installed)
	s.Needs = r.Action.With
	s.about, s.recommendations = p.standsFor(r)
	s.Edits = append([]remediationplan.Edit{own}, p.otherEdits(&s, r)...)
	s.move(r.Name, r.Installed, r.Action.Target, s.Line)
	target := cmp.Or(r.Target, &digest.Target{})
	n, requires := p.releaseNeed(target.Runtime, target.RuntimeStatus)
	p.waits(&s, n, requires, r.Name+" "+r.Action.Target)
	return s
}

// unconfirmed copies what Audit asks to check before the credit is trusted.
func (p *planner) unconfirmed(s *made, r digest.Record) {
	c := cleared(r)
	for _, d := range c.Unconfirmed {
		look := d.Package + " in " + cmp.Or(p.Lockfile, "the lockfile")
		if d.Reason == facts.ReasonReleasesRefuse {
			look = d.Package + ", whose planned release and this one refuse each other"
		}
		s.say(aboutClears, remediationplan.ReasonClearsUnconfirmed, look)
	}
	if c.UnconfirmedMore > 0 {
		s.say(aboutClears, remediationplan.ReasonClearsUnconfirmed, fmt.Sprintf("%splan.unconfirmed: %d packages more", inPlan, c.UnconfirmedMore))
	}
}

// releaseNeed reads what a row says about the runtime of a release that it installs. The row compared
// more than the plan's action did: also every line of the runtime's schedule.
func (p *planner) releaseNeed(runtime map[string]string, status string) (need, string) {
	requires := runtime[p.runtimeName()]
	base := p.Candidates.Runtime
	switch {
	case !p.raises || status == "met_by_current":
		return need{state: remediationplan.RuntimeMet}, requires
	case status == "needs_recommended" && base != nil && base.Current != "" && base.CurrentBasis != "unbound":
		return need{state: remediationplan.RuntimeNeeded}, requires
	case status == "needs_recommended":
		return need{remediationplan.RuntimeNotVerified, remediationplan.ReasonRuntimeNotStated}, requires
	case status == "exceeds_recommended":
		return need{remediationplan.RuntimeNotVerified, remediationplan.ReasonRuntimeAboveTarget}, requires
	}
	return need{remediationplan.RuntimeNotVerified, remediationplan.ReasonRuntimeRequirementUnknown}, requires
}

// otherEdits gives the other declarations that a row's action edits. Entries that were cut from the
// row's list are read from the plan.
func (p *planner) otherEdits(s *made, r digest.Record) []remediationplan.Edit {
	var out []remediationplan.Edit
	known := []string{r.ID}
	for _, id := range r.Action.Edits {
		known = append(known, id)
		e := remediationplan.Edit{Target: r.Action.Target}
		if i := slices.IndexFunc(p.Records, func(o digest.Record) bool { return o.ID == id }); i >= 0 {
			edited := p.Records[i]
			e.File, e.Value, e.Before = edited.Project.Manifest, edited.Name, edited.Declared
		} else {
			e.File, e.Value = declaration(id)
		}
		out = append(out, e)
	}
	missing := r.Action.EditsMore
	if missing == 0 {
		return out
	}
	for _, e := range p.editedWith(r) {
		if id := "dep:" + p.manifest(e) + ":" + e.Name; !slices.Contains(known, id) {
			known = append(known, id)
			out = append(out, remediationplan.Edit{File: p.manifest(e), Value: e.Name, Before: e.Range, Target: r.Action.Target})
			missing--
		}
	}
	if missing > 0 {
		s.say(aboutEdits, remediationplan.ReasonListCut, fmt.Sprintf("%s%s: %d declarations more; remediation.json", inRows, r.ID, missing))
	}
	return out
}

// declaration reads the ID of a declared dependency whose row is not there: dep:<manifest path>:<name>.
func declaration(id string) (file, name string) {
	id = strings.TrimPrefix(id, "dep:")
	at := strings.LastIndex(id, ":")
	return id[:max(at, 0)], id[at+1:]
}

// editedWith gives the declarations that the plan edits together with a row's own: those of its
// actions, or for a row from a next step those of the steps to the same release.
func (p *planner) editedWith(r digest.Record) []facts.Edge {
	own := func(e facts.Edge) bool { return p.declaredBy(e, r) }
	var out []facts.Edge
	for _, a := range p.actions {
		if a.Target == r.Action.Target && slices.ContainsFunc(a.ManifestEdits, own) {
			out = append(out, a.ManifestEdits...)
		}
	}
	for _, n := range p.next {
		if !p.fromNextStep(r) || n.Target != r.Action.Target || !slices.ContainsFunc(n.Selectors, own) {
			continue
		}
		for _, e := range n.Selectors {
			if declares(e) && (e.To != n.Location || p.excludes(n.Package, e, n.Target)) {
				out = append(out, e)
			}
		}
	}
	return out
}

// excludes says whether the saved range of an edge is known to exclude a version of a package. It
// reads the forms that Audit reads when it judges the range, and the edge or its alias must name the
// package. The matcher gets every other text as it is and does not understand it.
func (p *planner) excludes(name string, e facts.Edge, version string) bool {
	if p.Ranges == nil {
		return false
	}
	actual, constraint := facts.SelectorRange(e.Name, e.Range)
	matches, understood := p.Ranges(version, constraint)
	return actual == name && understood && !matches
}

// set makes the steps of a set's members. Their credits must add up to the set's.
func (p *planner) set(r digest.Record, members []digest.Record, declared map[string][]string) string {
	if r.Set != nil && r.Set.Packages != len(members) {
		return fmt.Sprintf("%s%s: it has %d packages, and %d have a record", inRows, r.ID, r.Set.Packages, len(members))
	}
	sum := 0
	for _, m := range members {
		sum += cleared(m).Copies
		p.steps = append(p.steps, p.member(m, r.Action != nil && r.Action.Class == digest.ClassOverride, declared)...)
	}
	if want := cleared(r).Copies; sum != want {
		return fmt.Sprintf("%s%s: it clears %d copies and its members %d", inRows, r.ID, want, sum)
	}
	return ""
}

// copyMove is one installed copy that a member moves, as far as the plan's own data tells.
type copyMove struct {
	location, version, release string
	need                       need
	// requires is the runtime requirement of the release, as it was read.
	requires string
	// later says that a next step moves it, and declared that a manifest of the project names it.
	later, declared bool
	recommendations []string
	// about are those of them that are about the declaration of the copy.
	about []string
	// asked has the ranges that libraries ask for.
	asked []facts.Edge
	// source is the plan action that moves it, or "".
	source string
}

// versionMove is one installed version of a member with the releases that it moves to. A member is
// split between versions and never within one, because a split step is named after its versions.
type versionMove struct {
	from   string
	to     []string
	copies []copyMove
	line   string
	needs  []string
}

// waiting says whether a copy of the version is known to wait for the runtime.
func (v versionMove) waiting() bool {
	return slices.ContainsFunc(v.copies, func(c copyMove) bool { return c.need.state == remediationplan.RuntimeNeeded })
}

// member makes the step of a set's member, or several when its versions would stand in different
// places: one leaves its line and another does not, they need different steps, or only one waits
// for the runtime.
func (p *planner) member(r digest.Record, forced bool, declared map[string][]string) []made {
	copies, missing := p.copiesOf(r, forced)
	versions, cut := p.versionsOf(r, copies, forced)
	if !forced { // A forced version takes the place of the libraries' ranges, so it holds without an upgrade.
		linkVersions(versions, declared, missing > 0)
	}
	type side struct {
		leaves, waiting bool
		needs           string
	}
	var sides []side
	var parts [][]versionMove
	for _, v := range versions {
		of := side{p.leavesOption(v.line), v.waiting(), strings.Join(slices.Sorted(slices.Values(v.needs)), "\n")}
		at := slices.Index(sides, of)
		if at < 0 {
			sides, parts, at = append(sides, of), append(parts, nil), len(parts)
		}
		parts[at] = append(parts[at], v)
	}
	var steps []made
	for _, part := range parts {
		s := p.memberStep(r, part, forced)
		if missing > 0 {
			s.later = s.later || r.Basis == "step"
			s.say(aboutEdits, remediationplan.ReasonListCut, fmt.Sprintf("%s%s: %d locations are not known; remediation.json", inRows, r.ID, missing))
			if p.raises {
				p.waits(&s, need{remediationplan.RuntimeNotVerified, remediationplan.ReasonListCut}, "", "")
			}
		}
		if cut {
			s.say(aboutEdits, remediationplan.ReasonListCut, inRows+r.ID+": moves; remediation.json")
		}
		steps = append(steps, s)
	}
	if len(steps) > 1 {
		p.split(steps, parts, r)
	}
	if d := r.Action.Declaration; d != nil {
		p.declare(steps, d, r)
	}
	return steps
}

// declare adds the project's own declaration to the steps of a forced version whose copies it covers. One of them writes
// it: the one that also moves the project's own copy, when there is one. The others need that step.
func (p *planner) declare(steps []made, d *digest.Declaration, r digest.Record) {
	var covered []*made
	for i := range steps {
		if slices.ContainsFunc(steps[i].Moves, func(m remediationplan.Move) bool { return slices.Contains(d.Covers, m.From) }) {
			covered = append(covered, &steps[i])
		}
	}
	if d.After == "" { // the row has no command at all, so this is the reason of each of its steps
		for i := range steps {
			steps[i].say("commands", remediationplan.ReasonDeclarationCovers, inRows+r.ID)
		}
		return
	}
	own := func(s *made) bool {
		return slices.ContainsFunc(s.Moves, func(m remediationplan.Move) bool { return m.Own })
	}
	at := max(0, slices.IndexFunc(covered, own))
	for i, s := range covered {
		if i != at {
			s.Needs = union(s.Needs, []string{covered[at].ID})
			continue
		}
		s.Edits = slices.Insert(s.Edits, 0, remediationplan.Edit{File: p.Manifest, Value: s.Name, Before: d.Before, After: d.After, Target: d.Version()})
	}
}

// linkVersions gives each version the declared steps that its copies come with. While a copy is not
// known, each version needs every declared step that a known copy names.
func linkVersions(versions []versionMove, declared map[string][]string, missing bool) {
	var named []string
	for i := range versions {
		for _, c := range versions[i].copies {
			versions[i].needs = union(versions[i].needs, following(c.recommendations, declared))
			for _, id := range c.recommendations {
				named = union(named, declared[id])
			}
		}
	}
	for i := range versions {
		if missing {
			versions[i].needs = named
		}
	}
}

// memberStep makes one step of the versions that stand in one place.
func (p *planner) memberStep(r digest.Record, versions []versionMove, forced bool) made {
	s := p.newStep(r.ID, r.ID, remediationplan.KindRefresh, r.Package.Name)
	s.Commands = r.Action.Commands
	s.Clears = p.count(cleared(r).Copies, remediationplan.BasisCredited)
	p.unconfirmed(&s, r)
	file := p.Lockfile
	if forced {
		// The file is known only where Audit printed the command that writes it, and what stands there today
		// is not saved.
		file, s.Kind, s.Forced = "", remediationplan.KindChange, remediationplan.ForcedNotKnown
		if len(r.Action.Commands) > 0 || r.Action.Declaration != nil {
			file = p.Manifest
		}
	}
	for _, v := range versions {
		s.Line, s.Needs = higherLine(s.Line, v.line), v.needs
		before := v.from
		if forced {
			before = ""
		}
		for _, to := range v.to {
			s.Edits = append(s.Edits, remediationplan.Edit{File: file, Value: r.Package.Name, Forces: forced, Before: before, Target: to})
			s.move(r.Package.Name, v.from, to, p.line(p.memberSize(r, v.from, to), v.from))
			s.Moves[len(s.Moves)-1].Own = slices.ContainsFunc(r.Package.OwnMoves, func(m digest.OwnMove) bool { return m.From == v.from && m.To == to })
			if to == "" {
				s.say("edits.target", remediationplan.ReasonListCut, inRows+r.ID+": moves; remediation.json")
			}
		}
		for _, c := range v.copies {
			s.later = s.later || c.later
			s.recommendations, s.about = union(s.recommendations, c.recommendations), union(s.about, c.about)
			p.waits(&s, c.need, c.requires, r.Package.Name+" "+c.release)
			if forced && c.source != "" {
				s.say(aboutForced, remediationplan.ReasonRangeJudgedBeforePlan, inPlan+c.source)
			}
			if forced {
				if len(p.refusing(r.Package.Name, c, v.to)) > 0 {
					s.Forced = remediationplan.ForcedYes
				}
				own := v.to
				if slices.Contains(v.to, c.release) {
					own = []string{c.release}
				}
				s.asked = append(s.asked, p.refusing(r.Package.Name, c, own)...)
			}
		}
	}
	if s.Forced == remediationplan.ForcedNotKnown {
		s.say(aboutForced, remediationplan.ReasonRangeNotRead, inPlan+"the selectors of "+r.Package.Name)
	}
	return s
}

// memberSize is the saved size of a member with one move, and measured for one with several.
func (p *planner) memberSize(r digest.Record, from, to string) string {
	if len(r.Package.From) == 1 && r.Package.To != "" {
		return r.Action.Change
	}
	return p.size(from, to)
}

// versionsOf gives the versions of a member in the saved order. It says whether a move was cut from
// the member's list and is not in the plan either.
func (p *planner) versionsOf(r digest.Record, copies []copyMove, forced bool) ([]versionMove, bool) {
	missing := r.Package.MovesMore
	var out []versionMove
	for _, from := range r.Package.From {
		v := versionMove{from: from, line: remediationplan.LineNoValue}
		if r.Package.To != "" {
			v.to = []string{r.Package.To}
		}
		for _, m := range r.Package.Moves {
			if m.From == from {
				v.to = append(v.to, m.To)
			}
		}
		own := forced
		for _, c := range copies {
			if c.version != from {
				continue
			}
			v.copies = append(v.copies, c)
			own = own || c.declared
			if r.Package.MovesMore > 0 && c.release != "" && !slices.Contains(v.to, c.release) {
				v.to = append(v.to, c.release)
				missing--
			}
		}
		if len(v.to) == 0 {
			v.to = []string{""}
		}
		if own {
			for _, to := range v.to {
				v.line = higherLine(v.line, p.line(p.memberSize(r, from, to), from))
			}
		}
		out = append(out, v)
	}
	return out, missing > 0
}

// copiesOf gives the copies that a member moves, and how many of them are not known: their
// location was cut from the member's list and the plan does not name it, or it does not name the
// version that is installed there. What the member's row says about a release goes before what the plan
// or a next step says about it.
func (p *planner) copiesOf(r digest.Record, forced bool) ([]copyMove, int) {
	var out []copyMove
	known := locationsOf(r)
	for _, location := range known {
		c, found := p.copyAt(r.Package.Name, location, forced)
		if !found && len(r.Package.From) == 1 {
			c, found = copyMove{location: location, version: r.Package.From[0], release: r.Package.To, need: p.laterNeed(), later: r.Basis == "step"}, true
		}
		if found && slices.Contains(r.Package.From, c.version) {
			out = append(out, c)
		}
	}
	if cut := r.Package.Locations - len(known); cut > 0 {
		var more []copyMove
		for _, location := range p.locationsMoved(r.Package.Name, forced) {
			if c, found := p.copyAt(r.Package.Name, location, forced); found && !slices.Contains(known, location) && slices.Contains(r.Package.From, c.version) {
				more = append(more, c)
			}
		}
		// With more candidates than entries that were cut, the plan does not say which they are.
		if len(more) <= cut {
			out = append(out, more...)
		}
	}
	for i := range out {
		c := &out[i]
		if at := slices.IndexFunc(r.Package.Releases, func(o digest.PackageRelease) bool { return o.Version == c.release }); at >= 0 {
			c.need, c.requires = p.releaseNeed(r.Package.Releases[at].Runtime, r.Package.Releases[at].RuntimeStatus)
		}
	}
	return out, r.Package.Locations - len(out)
}

// locationsOf reads a member's locations, from a row that was decoded or one that was just built.
func locationsOf(r digest.Record) []string {
	switch list := r.EcosystemDetail["locations"].(type) {
	case []string:
		return list
	case []any:
		var out []string
		for _, entry := range list {
			if location, ok := entry.(string); ok {
				out = append(out, location)
			}
		}
		return out
	}
	return nil
}

// moves says whether a next step is one that a member of a forced set, or of another, is made from.
func (n nextStep) moves(name string, forced bool) bool {
	if n.Package != name || n.Target == "" {
		return false
	}
	if forced {
		return stepWords[n.Action] == forcesCopy
	}
	return stepWords[n.Action] == refreshesCopy
}

// locationsMoved lists the locations at which the plan or a next step moves a package.
func (p *planner) locationsMoved(name string, forced bool) []string {
	var out []string
	for _, a := range p.actions {
		if a.Package == name && a.Target != "" && !a.held {
			out = append(out, a.Location)
		}
	}
	for _, n := range p.next {
		if n.moves(name, forced) {
			out = append(out, n.Location)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// laterNeed is what is saved about the runtime of a next step: Audit judged its release on the
// target runtime and kept no requirement in the step.
func (p *planner) laterNeed() need {
	if !p.raises {
		return need{state: remediationplan.RuntimeMet}
	}
	return need{remediationplan.RuntimeNotVerified, remediationplan.ReasonRuntimeRequirementNotSaved}
}

// copyAt finds what moves a package at a location: the plan, else a next step. A forced version
// comes from a next step also where the plan moves the copy before it.
func (p *planner) copyAt(name, location string, forced bool) (copyMove, bool) {
	if forced {
		if c, found := p.steppedAt(name, location, forced); found {
			return c, true
		}
	}
	if c, found := p.plannedAt(name, location); found {
		return c, true
	}
	return p.steppedAt(name, location, forced)
}

func (p *planner) steppedAt(name, location string, forced bool) (copyMove, bool) {
	c := copyMove{location: location, need: p.laterNeed(), later: true}
	found := false
	for _, n := range p.next {
		if n.Location != location || !n.moves(name, forced) {
			continue
		}
		found = true
		c.version, c.release = n.Current, cmp.Or(n.ResolvesTo, n.Target)
		if n.entry.Location == location {
			c.declared = c.declared || slices.ContainsFunc(n.entry.Selectors, declares)
		}
		c.asked = append(c.asked, byLibraries(n.Selectors)...)
	}
	return c, found
}

func (p *planner) plannedAt(name, location string) (copyMove, bool) {
	c := copyMove{location: location}
	found := false
	for i := range p.actions {
		a := &p.actions[i]
		if a.Package != name || a.Location != location || a.Target == "" {
			continue
		}
		found, a.held = true, true
		c.version, c.release, c.need, c.source = a.Current, a.Target, p.need(a.PlanAction), a.source
		if p.Versions != nil && a.ResolvesTo != "" && p.Versions.Compare(a.ResolvesTo, a.Target) > 0 {
			c.release = a.ResolvesTo // A row shows the release that the package manager selects.
		}
		c.declared = movesDeclared(a.PlanAction)
		c.recommendations = append(c.recommendations, a.Recommendations...)
		if a.about() {
			c.about = append(c.about, a.Recommendations...)
		}
		c.asked = append(c.asked, byLibraries(a.Selectors)...)
	}
	return c, found
}

// byLibraries leaves out the declarations of the project.
func byLibraries(selectors []facts.Edge) []facts.Edge {
	return slices.DeleteFunc(slices.Clone(selectors), func(e facts.Edge) bool { return e.From == "" })
}

func union(a, b []string) []string {
	out := slices.Clone(a)
	for _, id := range b {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// split names the parts of a member after their versions and gives each its credits. A saved copy
// ID gives a location, and the location gives the version. When one ID gives none, or the list was
// cut, no part has a count. The one command of the member changes all of its parts.
func (p *planner) split(steps []made, parts [][]versionMove, r digest.Record) {
	counts := make([]int, len(steps))
	open := cleared(r).More > 0
	for _, id := range cleared(r).Refs {
		location := p.locationOf(id)
		at := slices.IndexFunc(parts, func(part []versionMove) bool {
			return slices.ContainsFunc(part, func(v versionMove) bool {
				return slices.ContainsFunc(v.copies, func(c copyMove) bool { return c.location == location })
			})
		})
		if at < 0 {
			open = true
			continue
		}
		counts[at]++
	}
	for i := range steps {
		var versions []string
		for _, v := range parts[i] {
			versions = append(versions, v.from)
		}
		s := &steps[i]
		s.ID += "@" + strings.Join(versions, ",")
		s.Clears = p.count(counts[i], remediationplan.BasisCredited)
		if open {
			s.Clears = p.openCount(inPlan + "the copies that " + r.ID + " clears")
		}
		if len(s.Commands) > 0 {
			s.Commands = nil
			s.say("commands", remediationplan.ReasonCommandCoversMore, inRows+r.ID)
		}
	}
}

// locationOf gives the location of a copy ID, or "".
func (p *planner) locationOf(id string) string {
	plan := p.Candidates.Plan
	if plan == nil {
		return ""
	}
	if i := slices.Index(plan.CoveredCopies, id); i >= 0 && i < len(plan.Covered) {
		return plan.Covered[i]
	}
	if i := slices.IndexFunc(plan.Remaining, func(c facts.RecommendationCopy) bool { return c.Copy == id }); i >= 0 {
		return plan.Remaining[i].Location
	}
	return ""
}
