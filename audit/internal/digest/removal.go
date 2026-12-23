package digest

import (
	"maps"
	"path"
	"slices"
	"strconv"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/usage"
)

// ReasonOwnActionRemoved leaves a copy that a removed dependency's own upgrade would have
// cleared but that another, kept declaration still reaches: with the dependency removed, its
// upgrade is not applied and the copy stays.
const ReasonOwnActionRemoved = "own_action_removed"

// fallbackRow is what the ladder gave a removed dependency without rule 1.
type fallbackRow struct {
	class, via string
	own        *ownAction
}

// usageResult is the project's captured usage scan, nil when it was not assessed.
func (b *projectBuilder) usageResult() *usage.Result {
	if b.index < len(b.in.Projects) {
		return b.in.Projects[b.index].Usage
	}
	return nil
}

// usageOf is a declared dependency's usage, with ok false when it was not assessed.
func (b *projectBuilder) usageOf(s *subject) (usage.DependencyResult, bool) {
	u := b.usageResult()
	if u == nil || s == nil {
		return usage.DependencyResult{}, false
	}
	r, ok := u.Dependencies[s.name]
	if !ok || r.Status == usage.StatusNotAssessed {
		return usage.DependencyResult{}, false
	}
	return r, true
}

// notFound reports ladder rule 1: a complete scan evaluated all seven categories, nothing
// matched and no guard applied. A stored not-found that fails any of these is not trusted.
func (b *projectBuilder) notFound(s *subject) bool {
	r, ok := b.usageOf(s)
	u := b.usageResult()
	return ok && r.Status == usage.StatusNotFound && u.Complete && len(r.Guards) == 0 &&
		!slices.ContainsFunc(usage.Categories, func(c string) bool { return !slices.Contains(u.Categories, c) })
}

func (b *projectBuilder) anyNotFound() bool {
	for _, r := range b.deps {
		if b.notFound(r.subject) {
			return true
		}
	}
	return false
}

// routeCut reports that the project's copy paths were cut by the route budget. The companion
// records it per project, not per copy, so no copy of such a project is counted as cleared
// by a removal.
func (b *projectBuilder) routeCut() bool {
	return b.copies != nil && slices.Contains(b.copies.Reasons, "route_limit")
}

// applyRemovals applies ladder rule 1 after the ladder has classified every row without it.
// A not-found dependency keeps that class as its fallback and becomes remove-unused with no
// own action. An affected copy every path of which starts at a removed declaration is cleared
// by a removal, unless a kept upgrade selects it again; a copy its own upgrade cleared that a
// kept declaration still reaches is left.
func (b *projectBuilder) applyRemovals() {
	removed := map[string]*row{}
	for _, id := range slices.Sorted(maps.Keys(b.deps)) {
		r := b.deps[id]
		if !b.notFound(r.subject) {
			continue
		}
		r.fallback = &fallbackRow{class: r.class, via: r.via, own: r.own}
		r.removed, r.class, r.via = true, ClassRemove, ""
		r.own, r.step, r.plan = nil, false, false
		r.attributed = map[string]bool{}
		removed[id] = r
	}
	if len(removed) == 0 {
		return
	}
	cut := b.routeCut()
	again := b.comesBack()
	for _, c := range b.ordered {
		clearable := !cut && !again[c.c.Location] && len(c.subjects) > 0 && !slices.ContainsFunc(c.subjects, func(id string) bool { return removed[id] == nil })
		switch {
		case clearable:
			c.removal = true
			c.reason, c.route = "", Route{}
			b.clear(c, removed[c.subjects[0]])
		case c.cleared != nil && c.cleared.removed:
			c.cleared = nil
			b.leave(c, ReasonOwnActionRemoved, Route{Class: ClassNone, Package: c.c.Name, Change: changeNone})
		}
	}
	for _, r := range removed {
		for _, c := range b.reachable(r.id) {
			if c.removal && len(c.subjects) == 1 {
				r.clearSet[c.c.Location] = true
			}
		}
	}
}

// comesBack holds the copies that the upgrade of a dependency that is not removed selects again.
// Where only removed dependencies' upgrades would, nothing selects the copy: those upgrades are
// not applied.
func (b *projectBuilder) comesBack() map[string]bool {
	back := map[string]bool{}
	if b.cand == nil || b.cand.Plan == nil {
		return back
	}
	for _, entry := range b.cand.Plan.Reconciled {
		if entry.Reason == facts.ReasonSelectedAgain {
			back[entry.Location] = b.applied(entry.Recommendations)
		}
	}
	return back
}

// applied reports whether one of the recommendations belongs to a dependency that is not removed.
func (b *projectBuilder) applied(recommendations []string) bool {
	return slices.ContainsFunc(recommendations, func(id string) bool {
		r := b.recs[id]
		if r == nil {
			return true
		}
		s := b.subjectAt(r.Controller.To, []string{id})
		return s == nil || !b.notFound(s)
	})
}

// usageRecord is a dependency record's usage: the status with confidence hint, and the
// surfaces (where capped at three for the first surface in the Used order and one for each
// further surface), guards and mentions; not-assessed when the project was not scanned.
func (b *projectBuilder) usageRecord(s *subject) *Usage {
	r, ok := b.usageOf(s)
	if !ok {
		return &Usage{Status: usageNotAssessed}
	}
	u := &Usage{Status: r.Status, Confidence: usage.Confidence, Guards: slices.Clone(r.Guards), Mentions: slices.Clone(r.Mentions),
		installScriptUnknown: r.InstallScriptUnknown}
	if r.Status == usage.StatusNotFound && !b.notFound(s) {
		guard := usage.GuardCategoryUnscanned
		if !b.usageResult().Complete {
			guard = usage.GuardScanIncomplete
		}
		u.Status = usage.StatusInconclusive
		if !slices.Contains(u.Guards, guard) {
			u.Guards = append(u.Guards, guard)
		}
	}
	first := true
	for _, name := range usage.SurfaceOrder {
		surface, found := r.Surfaces[name]
		if !found {
			continue
		}
		if u.Surfaces == nil {
			u.Surfaces = map[string]Surface{}
		}
		limit := 1
		if first {
			limit, first = usage.MaxLocations, false
		}
		samples := surface.Where
		// Rule: a declaration in a manifest of its own lists the samples in that manifest's order.
		if own, ok := r.Members[path.Dir(s.manifest)][name]; ok {
			samples = own
		}
		where, _ := capList(slices.Clone(samples), limit)
		u.Surfaces[name] = Surface{Count: surface.Count, Files: surface.Files, Where: where, Categories: slices.Clone(surface.Categories)}
	}
	return u
}

// usageNotes are the note codes usage gives a record: usage_inconclusive, and
// referenced_by_tooling_only for a reference found only in ci or scripts, and
// install_script_unknown for a removal that could drop an unrecorded install script.
func usageNotes(u *Usage) []string {
	switch {
	case u == nil:
		return nil
	case u.Status == usage.StatusInconclusive:
		return []string{NoteUsageInconclusive}
	case u.Status == usage.StatusNotFound && u.installScriptUnknown:
		return []string{NoteInstallScriptUnknown}
	case u.Status == usage.StatusReferenced:
		for name := range u.Surfaces {
			if name != usage.SurfaceCI && name != usage.SurfaceScripts {
				return nil
			}
		}
		return []string{NoteToolingOnly}
	}
	return nil
}

// usageReason is the code-change evidence code for a breaking move's usage.
func usageReason(u *Usage) string {
	switch {
	case u == nil || u.Status == usageNotAssessed:
		return "usage_not_assessed"
	case u.Status == usage.StatusReferenced:
		return "referenced"
	case u.Status == usage.StatusNotFound:
		return "not_referenced"
	}
	return "usage_inconclusive"
}

// fallbackAction is the action the ladder gives a removed dependency without rule 1.
func (b *projectBuilder) fallbackAction(r *row) *Action {
	f := r.fallback
	s := r.subject
	action := &Action{Class: f.class, Cwd: b.dir()}
	if f.own != nil {
		cc := b.commandContext()
		action.Target, action.Change, action.ManifestEdit = f.own.target, f.own.change, true
		action.Commands, action.CommandReason = b.installCommands(cc, s, f.own)
		action.Edits, action.EditsMore = capList(f.own.allEdits(), capEdits)
		if len(f.own.recommendations) > 0 {
			action.Recommendation = f.own.recommendations[0]
		}
		return action
	}
	action.ManifestEdit = f.class == ClassOverride
	action.CommandReason = commandNoClass
	return action
}

// usageCondition is the project's run condition for the usage scan, "" when not assessed.
func (b *projectBuilder) usageCondition() string {
	u := b.usageResult()
	switch {
	case u == nil:
		return ""
	case !u.Complete:
		return "incomplete: " + codeWord(u.Limit)
	}
	return "complete, " + quantity(u.Files, "file") + ", " + strconv.Itoa(len(u.Categories)) + " categories"
}
