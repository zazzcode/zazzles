package facts

import (
	"maps"
	"slices"
)

// maxGraphPasses bounds how often the consolidated graph is built: a pass that retargets,
// removes or appends a routed refresh builds it again through what the plan now installs.
const maxGraphPasses = 3

// rerouted returns the overrides the next pass is built with, and whether they route the graph
// differently from this pass: a retargeted or appended refresh through its installed release,
// a removed one not at all.
func (r *reconciler) rerouted() (map[string]string, bool) {
	next := maps.Clone(r.overrides)
	if next == nil {
		next = map[string]string{}
	}
	again := false
	route := func(location, version string) {
		routed, ok := r.routed[location]
		if ok && routed.version != version || !ok && r.routable(location, version) {
			next[location], again = version, true
		}
	}
	for _, location := range slices.Sorted(maps.Keys(r.retargets)) {
		route(location, r.retargets[location])
	}
	for _, a := range r.appended {
		route(a.Location, installed(a.RecommendationAction))
	}
	for _, location := range slices.Sorted(maps.Keys(r.removed)) {
		if _, moved := r.changed[location]; !moved {
			if _, ok := r.routed[location]; ok {
				next[location], again = "", true
			}
		}
	}
	return next, again
}

// installed is the release a refresh installs: the release the package manager selects within
// its selectors when known, else its target.
func installed(a RecommendationAction) string {
	if a.ResolvesTo != "" {
		return a.ResolvesTo
	}
	return a.Target
}

// routedReleases is the selected changes plus the release of each plan refresh whose dependency
// metadata is complete, so the steps below a refreshed package start from what it declares.
func (r *reconciler) routedReleases() map[string]releaseChoice {
	graph := maps.Clone(r.changed)
	for _, a := range r.plan.Actions {
		if _, moved := graph[a.Location]; moved || !r.refreshes(a) {
			continue
		}
		version := installed(a.RecommendationAction)
		if override, ok := r.overrides[a.Location]; ok {
			version = override
		}
		if release, ok := r.refreshRelease(a.Location, version); version != "" && ok {
			graph[a.Location] = releaseChoice{version, release}
		}
	}
	// A refresh an earlier pass appended is routed through the release it installs.
	for _, location := range slices.Sorted(maps.Keys(r.overrides)) {
		_, routed := graph[location]
		if version := r.overrides[location]; !routed && version != "" && !slices.ContainsFunc(r.plan.Actions, func(a PlanAction) bool {
			return a.Location == location && r.refreshes(a)
		}) {
			if release, ok := r.refreshRelease(location, version); ok {
				graph[location] = releaseChoice{version, release}
			}
		}
	}
	return graph
}

// refreshRelease is the release a refresh installs, when its dependency metadata is complete.
func (r *reconciler) refreshRelease(location, target string) (Release, bool) {
	node, ok := r.graph.nodes[location]
	if !ok || !node.Public {
		return Release{}, false
	}
	node.Location = location
	release, ok := r.snapshot(node).Releases[target]
	return release, ok && completeRelease(release)
}

func (r *reconciler) routable(location, target string) bool {
	_, ok := r.refreshRelease(location, target)
	return ok
}

// refreshes reports whether a plan action only refreshes its location: a child refresh, or a
// controller refresh at a location no selected change moves.
func (r *reconciler) refreshes(a PlanAction) bool {
	_, moved := r.changed[a.Location]
	return a.Target != "" && (a.Action == "child-refresh" || a.Action == rangeRefresh && !moved)
}

// retarget keeps a covered copy covered and, when the consolidated selectors exclude the
// target of the action that refreshes it, moves that action to the highest admitted clearing
// release on the target's line, else the lowest admitted clearing release.
func (r *reconciler) retarget(copy Copy, entry RecommendationCopy, selected []Edge) {
	node := r.graph.nodes[copy.Location]
	node.Location = copy.Location
	for i := range r.plan.Actions {
		a := &r.plan.Actions[i]
		if a.Location != copy.Location || !r.refreshes(*a) || len(selected) == 0 || r.admitted(node, a.Target, selected) == "" {
			continue
		}
		target := r.sameLineTarget(copy, node, a.Target, selected)
		if target == "" {
			target = entry.Target
		}
		if target == "" || target == a.Target {
			continue
		}
		a.Target, a.Selectors = target, selected
		a.ResolvesTo, a.ResolvesStatus, a.UndatedDependencies = "", "", nil
		r.noteResolves(&a.RecommendationAction, node)
		r.retargets[a.Location] = installed(a.RecommendationAction)
		a.ChangeSize = r.changeSize(a.Current, a.Target)
		a.Recommendations = r.record(copy, "retargeted", entry.Reason, selected)
	}
}

// sameLineTarget is the highest release on old's line that every selector admits and that
// clears the copy as the member rule requires, or "".
func (r *reconciler) sameLineTarget(copy Copy, node Node, old string, selected []Edge) string {
	snapshot := r.snapshot(node)
	versions := r.versions(snapshot)
	for _, version := range slices.Backward(versions) {
		if !r.newer(node.Version, version) || !r.policy.Stable(version) || !r.compatible(old, version) {
			continue
		}
		release := snapshot.Releases[version]
		if r.admitted(node, version, selected) != "" {
			continue
		}
		if status, _ := r.classifyVersion(copy, version); status != clears {
			continue
		}
		if eligibility, _ := r.eligibilityAt(node, version, release); eligibility != "eligible" {
			continue
		}
		if !terminalRelease(release) && !r.resolvedChild(release) || r.overrideChange(node, version) != "" {
			continue
		}
		if young, _ := r.dependencyAge(node.Location, version, release); young {
			continue
		}
		return version
	}
	return ""
}
