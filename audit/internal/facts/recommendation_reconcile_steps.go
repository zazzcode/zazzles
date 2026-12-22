package facts

import (
	"maps"
	"slices"
)

// Rule: the next steps of what the plan leaves are searched on the consolidated graph, so a
// parent step for a package a selected change moves starts from the selected release and offers
// only releases above it. The project has one step allowance of consolidatedStepVisits per
// picked recommendation; a copy a selected change reaches that the allowance no longer covers
// is held with consolidated_limit. The plan also has one marking allowance of
// consolidatedStepVisits for the copies that keep their individual steps; a copy whose parent or
// manifest step it no longer covers is held with consolidated_limit too.
func (r *reconciler) planSteps() {
	r.after, r.afterChanged = r.proposed, r.afterReleases()
	defer func() { r.after, r.afterChanged = nil, nil }()
	local := consolidatedStepVisits * len(r.picked)
	marks := consolidatedStepVisits
	exhausted := false
	for _, location := range slices.Sorted(maps.Keys(r.remaining)) {
		entry := r.remaining[location]
		copy, affected := r.copies[location]
		original, had := r.original[location]
		switch {
		case r.held[location] != "":
			entry = r.heldEntry(location, entry, r.held[location])
		case !affected || !r.subtree[location] || copy.Bundled != nil && *copy.Bundled ||
			had && original.Reason == "becomes_locked_copy":
			continue
		case r.unjudged[location] || len(r.picked) == 0 || exhausted && !r.reached[location]:
			// Rule: a copy no selected change reaches is not held by the step allowance: its
			// individual entry and steps are already on the right graph, which for it is the
			// locked graph. With nothing picked, that is every copy, and the plan has no step
			// allowance of its own. individualEntry holds it only when the marking allowance
			// cannot cover its parent or manifest step.
			entry = r.individualEntry(location, entry, &marks)
		case exhausted:
			entry = r.heldEntry(location, entry, holdLimit)
		default:
			var cut bool
			entry, cut = r.recomputed(entry, &local)
			if cut {
				exhausted = true
				if r.reached[location] {
					entry = r.heldEntry(location, entry, holdLimit)
				} else {
					entry = r.individualEntry(location, r.remaining[location], &marks)
				}
			}
		}
		r.remaining[location] = entry
	}
}

// afterReleases is the selected changes plus the plan's refresh targets: the release the plan
// leaves at each location it moves, which a parent step starts from.
func (r *reconciler) afterReleases() map[string]releaseChoice {
	after := maps.Clone(r.routed)
	for _, a := range append(slices.Clone(r.plan.Actions), r.appended...) {
		if _, moved := after[a.Location]; !moved && r.refreshes(a) && !r.removed[a.Location] {
			after[a.Location] = releaseChoice{version: installed(a.RecommendationAction)}
		}
	}
	return after
}

// heldEntry is a held copy: its individual entry and reason, no step and the hold.
func (r *reconciler) heldEntry(location string, entry RecommendationCopy, hold string) RecommendationCopy {
	if original, ok := r.original[location]; ok {
		entry = original
	}
	entry.NextSteps, entry.Hold = nil, hold
	return entry
}

// individualEntry keeps a copy's individual entry and steps, adding the selectors a parent or
// manifest step leaves on the locked graph.
//
// Rule: a copy whose parent or manifest step the marking allowance no longer covers is held with
// consolidated_limit, as every other spent allowance holds a copy, because an unmarked step could
// rank as clearing the copy alone. A copy with no such step, or with no release evidence or no
// clearing release to mark against, keeps its steps as they are.
func (r *reconciler) individualEntry(location string, entry RecommendationCopy, marks *int) RecommendationCopy {
	if original, ok := r.original[location]; ok {
		entry = original
	}
	if !slices.ContainsFunc(entry.NextSteps, chainStep) {
		return entry
	}
	after, afterChanged := r.after, r.afterChanged
	r.after, r.afterChanged = nil, nil
	defer func() { r.after, r.afterChanged = after, afterChanged }()
	node, clearing, _, lookup := r.clearingReleases(entry, marks)
	if lookup == lookupSpent {
		r.held[location] = holdLimit
		return r.heldEntry(location, entry, holdLimit)
	}
	if lookup != lookupDone || len(clearing) == 0 {
		return entry
	}
	entry.NextSteps = slices.Clone(entry.NextSteps)
	r.markRemaining(entry.NextSteps, node, location, clearing)
	return entry
}

// recomputed searches a remaining copy's steps on the consolidated graph and reports whether the
// allowance cut the search short. A search that spends the allowance is run again with one
// visit more: it was cut short only if it needs that visit too, so a search that finished on
// exactly the last visit keeps its steps.
func (r *reconciler) recomputed(entry RecommendationCopy, local *int) (RecommendationCopy, bool) {
	before := *local
	out := r.searched(entry, local)
	if *local > 0 {
		return out, false
	}
	probe := before + 1
	r.searched(entry, &probe)
	return out, probe == 0
}

// searched searches a remaining copy's steps on the consolidated graph.
func (r *reconciler) searched(entry RecommendationCopy, local *int) RecommendationCopy {
	entry.NextSteps, entry.Hold = nil, ""
	if entry.Record == nil || slices.Contains(nextStepSkipped, entry.Reason) {
		return entry
	}
	node, clearing, steps, lookup := r.clearingReleases(entry, local)
	if lookup == lookupDone && len(clearing) > 0 {
		steps = r.clearingSteps(node, entry, clearing, local)
		r.markRemaining(steps, node, entry.Location, clearing)
	}
	if len(steps) == 0 {
		return entry
	}
	entry.NextSteps = steps
	annotated := Recommendation{Remaining: []RecommendationCopy{entry}}
	r.annotateChanges(&annotated)
	return annotated.Remaining[0]
}

// Rule: a parent-upgrade or manifest-edit step changes the selectors of one parent chain. The
// copy's other incoming selectors that exclude every clearing release are written as
// remaining_selectors, because the step alone does not clear the copy.
func (r *reconciler) markRemaining(steps []RecommendationStep, node Node, location string, clearing []string) {
	selectors := r.stepSelecting(location)
	for i := range steps {
		step := &steps[i]
		if !chainStep(*step) {
			continue
		}
		var rest []Edge
		for _, edge := range selectors {
			if r.memberRedeclaration(edge, selectors) {
				continue
			}
			if !r.stepReplaces(*step, edge) && r.excludesAll(node, edge, clearing) {
				rest = append(rest, edge)
			}
		}
		slices.SortFunc(rest, compareEdge)
		step.RemainingSelectors = rest
	}
}

// chainStep reports whether a step changes the selectors of one parent chain, so markRemaining
// lists the selectors it leaves.
func chainStep(step RecommendationStep) bool {
	return step.Action == parentUpgrade || step.Action == "manifest-edit"
}

// stepReplaces reports whether a step changes a selector of the copy: a manifest edit changes
// the root declarations, a parent upgrade the parent's declaration, and a parent upgrade one
// level up the declaration of the parent it installs.
func (r *reconciler) stepReplaces(step RecommendationStep, edge Edge) bool {
	if step.Action == "manifest-edit" {
		return edge.From == ""
	}
	if edge.From == step.Location {
		return true
	}
	return len(step.Through) > 0 && edge.From != "" &&
		slices.ContainsFunc(r.stepSelecting(edge.From), func(parent Edge) bool { return parent.From == step.Location })
}

// excludesAll reports whether a selector admits none of the clearing releases.
func (r *reconciler) excludesAll(node Node, edge Edge, clearing []string) bool {
	for _, version := range clearing {
		if outcome, _ := r.checkSelector(node, version, edge, false); outcome == clears {
			return false
		}
	}
	return true
}
