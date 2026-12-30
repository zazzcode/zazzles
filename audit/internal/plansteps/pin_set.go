package plansteps

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

const (
	setChanges  = "pin_set.changes["
	runtimeOnly = "runtime"
	ageOfRun    = "zazzles-floor" // the code that Audit has for its own minimum age

	// Why a package stays open beside a set, where the search gives no reason of its own.
	setDoesNotFit  = "does_not_fit"
	setNoClear     = "no_clear_release"
	setNotCompared = "advisories_not_known"
	setNotMoved    = "not_in_set"
	setKept        = "kept_in_a_file"
)

// planSet is the set of versions that is the plan of a project, or nil. A project with a plan of Audit's
// evaluation keeps that one.
func (s Source) planSet() *model.PinSet {
	if !s.PinSet.Plans() || s.CopiesComputed || s.Candidates == nil || s.Candidates.Plan != nil {
		return nil
	}
	return s.PinSet
}

// setOnTarget says that the set is for the line to which the plan raises the runtime, and not for today's.
func (s Source) setOnTarget() bool {
	base := s.Candidates.Runtime
	return s.RuntimeDue != "" && lineLike(s.PinSet.Python, base.Recommended) != lineLike(base.Current, base.Recommended)
}

// fromSet makes a step of each change of a set. The releases were checked together, so each package that one
// of them clears counts with all of them in place.
func (p *planner) fromSet(set *model.PinSet) remediationplan.Count {
	if p.RuntimeDue != "" {
		p.raise(runtimeOnly, p.Candidates.Runtime.Recommended)
	}
	total := 0
	for i, c := range set.Changes {
		s := p.newStep(setStep(set, c), fmt.Sprintf("%s%d]", setChanges, i), remediationplan.KindChange, c.Package)
		s.Line = p.line(p.size(c.From, c.To), c.From)
		s.move(c.Package, c.From, c.To, s.Line)
		for _, at := range c.At {
			// The file has an exact version, so its text is known before and after.
			edit := remediationplan.Edit{File: path.Join(p.Dir, at.File), Value: c.Package, Before: c.From, After: c.To, Target: c.To}
			if !slices.Contains(s.Edits, edit) {
				s.Edits = append(s.Edits, edit)
			}
		}
		if len(s.Edits) == 0 {
			s.Edits = []remediationplan.Edit{{Value: c.Package, Before: c.From, After: c.To, Target: c.To}}
		}
		s.InstalledAfter.File = s.Edits[0].File // A file with exact versions says itself what is installed.
		for _, other := range set.Changes {
			if asksForMove(other, c) {
				s.Needs = append(s.Needs, setStep(set, other))
			}
		}
		if p.setOnTarget() {
			p.waits(&s, need{state: remediationplan.RuntimeNeeded}, "", c.Package+" "+c.To)
		}
		clears := 0
		for _, found := range p.Packages {
			if p.clearedBySet(found) && p.changeOf(found) == &set.Changes[i] { // once, also when files get different versions
				clears++
			}
		}
		s.Clears = p.count(clears, remediationplan.BasisEvaluated)
		total += clears
		p.steps = append(p.steps, s)
	}
	return p.count(total, remediationplan.BasisEvaluated)
}

// setStep names the step of a change. Files that are not installed together can change a package more than once.
// Then the version of today tells the steps apart, and where that is the same, the new one too.
func setStep(set *model.PinSet, c model.PinChange) string {
	id, from, to := "pin:"+c.Package, "", ""
	for _, o := range set.Changes {
		if o.Package == c.Package && (o.From != c.From || o.To != c.To) {
			from = "@" + c.From
			if o.From == c.From {
				to = ":" + c.To
			}
		}
	}
	return id + from + to
}

// asksForMove says whether a package moves because the new release of another one asks for it.
func asksForMove(moved, by model.PinChange) bool {
	return moved.Package != by.Package && slices.ContainsFunc(moved.By, func(b model.PinBlock) bool {
		return b.Package == by.Package && b.Release == by.To && b.Of == "" && b.Range != ""
	})
}

// changeOf is the change that the set has for an installed version, or nil. Of several files with different new
// versions it is the first one that is not known to be clear.
func (s Source) changeOf(p FoundPackage) (first *model.PinChange) {
	for i, c := range s.PinSet.Changes {
		if c.Package == p.Name && s.sameVersion(c.From, p.Version) && (first == nil || first.Clear && !c.Clear) {
			first = &s.PinSet.Changes[i]
		}
	}
	return first
}

// leftOut is the first entry of the set for lines that keep an installed version, or nil.
func (s Source) leftOut(p FoundPackage) *model.PinLeftOut {
	i := slices.IndexFunc(s.PinSet.LeftOut, func(l model.PinLeftOut) bool { return l.Package == p.Name && s.sameVersion(l.From, p.Version) })
	if i < 0 {
		return nil
	}
	return &s.PinSet.LeftOut[i]
}

// clearedBySet says whether the set clears an installed version: no file keeps it, and each new release was
// compared with the published advisories, and none names it. The evaluation's own check asks more, whether the
// release fits, and here the set answers that.
func (s Source) clearedBySet(p FoundPackage) bool {
	c := s.changeOf(p)
	return c != nil && c.Clear && s.leftOut(p) == nil
}

// leftBySet are the affected packages that the set does not clear, in the form in which a plan names them.
func (b *shown) leftBySet() []facts.RecommendationCopy {
	var out []facts.RecommendationCopy
	for _, p := range b.Packages {
		if b.clearedBySet(p) {
			continue
		}
		c := facts.RecommendationCopy{Name: p.Name, Version: p.Version, Location: p.Name + "@" + p.Version, Record: &facts.RecordKey{Name: p.Name, Version: p.Version}}
		switch change, left := b.changeOf(p), b.leftOut(p); {
		case change != nil && left != nil:
			c.Reason = setKept
		case left != nil:
			c.Reason = whyLeftOut(*left)
		case change != nil:
			c.Reason = setNotCompared
		case p.Fix != nil && p.Fix.Target != "":
			c.Reason = setNotMoved
			c.NextSteps = []facts.RecommendationStep{{Action: stepEditsFile, Package: p.Name, Target: p.Fix.Target}}
		default:
			c.Reason = b.pinOpen(p).Reason.Code
		}
		out = append(out, c)
	}
	return out
}

// whyLeftOut is the reason of the search. A complete search gives none: then the fix has an advisory itself and
// nothing else was tried, or it does not fit.
func whyLeftOut(l model.PinLeftOut) string {
	switch {
	case l.Reason != "":
		return l.Reason
	case len(l.By) == 1 && l.By[0].Package == l.Package && l.By[0].Problem == model.PinAffected:
		return setNoClear
	}
	return setDoesNotFit
}

// setReason is the text for why a package stays open beside a set. change is what the set does with it, or nil.
func setReason(code string, change *model.PinChange) string {
	switch code {
	case setDoesNotFit:
		return "the release with the fix does not fit the other versions"
	case setNoClear:
		return "the release with the fix has a known advisory, and Audit found no later release that can be taken"
	case setNotCompared:
		return "whether " + model.CleanTextUnbounded(change.To) + " has advisories of its own is not known: " + model.PinReasonText(change.Reason)
	case setNotMoved:
		return "the set does not move it"
	case setKept:
		return "the set moves it in some files, and others keep it"
	}
	return cmp.Or(pinTexts[code], model.PinReasonText(code))
}

// set is what the search for one set of versions gave. The runtime has the name that the evaluation gives it.
func (b *shown) set() *remediationplan.VersionSet {
	set := b.PinSet
	if set == nil || !b.evaluated() || set.Status == model.PinSetFound && b.planSet() == nil {
		return nil
	}
	out := &remediationplan.VersionSet{None: set.Status == model.PinSetNone, Line: model.CleanTextUnbounded(set.Python),
		Moves: []remediationplan.SetMove{}, LeftOut: []remediationplan.SetLeftOut{}, NotChecked: []remediationplan.SetUnproven{}}
	if base := b.baseline(); base != nil {
		out.Runtime = model.CleanTextUnbounded(base.Runtime)
	}
	if set.Status != model.PinSetFound {
		out.Reason = setNote(set.Reason)
		if at := setPart(set.Package, set.Release, set.File, set.Line); at != (remediationplan.SetPart{}) {
			out.At = &at
		}
	}
	for _, a := range set.Apart {
		apart := remediationplan.SetApart{Package: a.Package, Files: []string{}}
		for _, file := range a.Files {
			apart.Files = append(apart.Files, model.CleanTextUnbounded(file))
		}
		out.Apart = append(out.Apart, apart)
	}
	for _, c := range set.Changes {
		move := remediationplan.SetMove{Step: setStep(set, c), Fixes: c.Why == model.PinFix, Large: large(c), Hashes: []string{}, Because: setCauses(c.Package, c.By)}
		for _, at := range c.At {
			if file := model.CleanTextUnbounded(at.File); at.Hashes && !slices.Contains(move.Hashes, file) {
				move.Hashes = append(move.Hashes, file)
			}
		}
		if !c.Clear {
			move.Open = &remediationplan.Note{Code: model.CleanTextUnbounded(cmp.Or(c.Reason, model.PinAdvisories)), Text: model.PinReasonText(cmp.Or(c.Reason, model.PinAdvisories))}
		}
		out.Moves = append(out.Moves, move)
	}
	for _, l := range set.LeftOut {
		left := remediationplan.SetLeftOut{Package: model.CleanTextUnbounded(l.Package), Today: model.CleanTextUnbounded(l.From), Release: model.CleanTextUnbounded(l.To),
			Later: b.fitsLater(l), Open: setNote(l.Reason), Because: setCauses(l.Package, l.By), Advisories: []remediationplan.Advisory{}}
		for _, at := range l.At {
			if file := model.CleanTextUnbounded(at.File); !slices.Contains(left.Files, file) {
				left.Files = append(left.Files, file)
			}
		}
		for _, p := range b.Packages {
			if p.Name == l.Package && b.sameVersion(p.Version, l.From) {
				left.Advisories = withAdvisories(left.Advisories, &p)
			}
		}
		out.LeftOut = append(out.LeftOut, left)
	}
	for _, n := range set.NotChecked {
		out.NotChecked = append(out.NotChecked, remediationplan.SetUnproven{Part: setPart(n.Package, n.Version, n.File, n.Line), Reason: remediationplan.Note{Code: model.CleanTextUnbounded(n.Reason), Text: n.Text()},
			NeedsRead: n.NeedsRead(), NeedsCanDiffer: n.Reason == model.PinSourceNeeds})
	}
	return out
}

// ageOfSet is the minimum age that the search for a set used. The package manager chooses the packages that no
// file lists, so nobody checked theirs. PassedOver stays empty, also when the search passed over a release as too young.
func (b *shown) ageOfSet(out remediationplan.ReleaseAge) remediationplan.ReleaseAge {
	switch {
	case b.SetMinAge == nil:
		out.State = remediationplan.AgeNotKnown
	case *b.SetMinAge > 0:
		out.State, out.Minutes, out.Source, out.NewUnchecked = remediationplan.AgeApplied, b.SetMinAge, known(ageOfRun), true
	}
	return out
}

// fitsLater says whether only the runtime of today keeps out a release, and it allows the one to which the plan
// goes. With a set that is for that one already, there is nothing to wait for.
func (b *shown) fitsLater(l model.PinLeftOut) bool {
	if b.RuntimeDue == "" || b.planSet() == nil || b.setOnTarget() || b.Ranges == nil || l.Reason != "" || len(l.By) == 0 {
		return false
	}
	line := strings.TrimSuffix(b.Candidates.Runtime.Recommended, ".x")
	return !slices.ContainsFunc(l.By, func(c model.PinBlock) bool {
		allows, understood := b.Ranges(line, c.Range)
		return c.Of != model.OfPython || c.Range == "" || !allows || !understood
	})
}

// large says whether the first number of the version changes.
func large(c model.PinChange) bool {
	from, _, _ := strings.Cut(c.From, ".")
	to, _, _ := strings.Cut(c.To, ".")
	return from != to
}

func setNote(reason string) *remediationplan.Note {
	if reason == "" {
		return nil
	}
	return &remediationplan.Note{Code: model.CleanTextUnbounded(reason), Text: model.PinReasonText(reason)}
}

func setPart(name, version, file string, line int) remediationplan.SetPart {
	return remediationplan.SetPart{Package: model.CleanTextUnbounded(name), Version: model.CleanTextUnbounded(version), File: model.CleanTextUnbounded(file), Line: line}
}

// setCauses names in each entry the package that a range is for, which Audit leaves out for the package itself.
func setCauses(name string, blocks []model.PinBlock) []remediationplan.SetCause {
	out := []remediationplan.SetCause{}
	for _, block := range blocks {
		cause := remediationplan.SetCause{By: setPart(block.Package, block.Release, block.File, block.Line), Runtime: block.Of == model.OfPython,
			Range: model.CleanTextUnbounded(block.Range), Condition: model.CleanTextUnbounded(block.Condition), Problem: setNote(block.Problem)}
		if !cause.Runtime && block.Problem == "" {
			cause.Needs = model.CleanTextUnbounded(cmp.Or(block.Of, name))
		}
		out = append(out, cause)
	}
	return out
}
