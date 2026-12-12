package comparison

import (
	"cmp"
	"maps"
	"slices"
)

type block struct {
	targets []target
	bytes   int
	key     string
}

func partition(targets []target, hints relationships) ([]target, []target) {
	canonical := slices.Clone(targets)
	slices.SortFunc(canonical, compareTargets)
	levels := []func(target) []string{
		func(t target) []string { return []string{projectKey(t.Dir, t.Ecosystem)} },
		func(t target) []string { return hints.byTarget[t.key()].workspace },
		func(t target) []string { return hints.byTarget[t.key()].parent },
		func(t target) []string { return hints.byTarget[t.key()].candidate },
		func(t target) []string { return []string{t.Unit + "|" + copyKey(t.Dir, t.Ecosystem, t.ID)} },
		func(t target) []string { return []string{t.key()} },
	}
	unitLevel := len(levels) - 2
	for level := range levels {
		if !slices.ContainsFunc(canonical, func(t target) bool { return len(levels[level](t)) != 0 }) {
			continue
		}
		groups := grouped(canonical, func(t target) []string {
			for i := level; i < unitLevel; i++ {
				if labels := levels[i](t); len(labels) != 0 {
					return append([]string{"unit\x00" + levels[unitLevel](t)[0]}, namespaceLabels(i, labels)...)
				}
			}
			if level <= unitLevel {
				return []string{"unit\x00" + levels[unitLevel](t)[0]}
			}
			return levels[level](t)
		})
		if len(groups) > 1 {
			return pack(groups)
		}
	}
	panic("partition requires distinct targets")
}

func namespaceLabels(level int, labels []string) []string {
	qualified := make([]string, len(labels))
	for i, label := range labels {
		qualified[i] = string(rune('0'+level)) + "\x00" + label
	}
	return qualified
}

func compareTargets(a, b target) int { return cmp.Compare(a.key(), b.key()) }

func grouped(targets []target, labels func(target) []string) []block {
	parents := make([]int, len(targets))
	var find func(int) int
	find = func(i int) int {
		if parents[i] != i {
			parents[i] = find(parents[i])
		}
		return parents[i]
	}
	seen := map[string]int{}
	for i, t := range targets {
		parents[i] = i
		for _, key := range labels(t) {
			if first, ok := seen[key]; ok {
				a, b := find(i), find(first)
				parents[max(a, b)] = min(a, b)
			} else {
				seen[key] = i
			}
		}
	}
	blocks := map[int]block{}
	for i, t := range targets {
		root := find(i)
		group := blocks[root]
		group.key = targets[root].key()
		group.targets = append(group.targets, t)
		// Estimate the rendered key, outcome and fixed-width row ID.
		group.bytes += len(t.key()) + 112
		blocks[root] = group
	}
	return slices.Collect(maps.Values(blocks))
}

func pack(groups []block) ([]target, []target) {
	slices.SortFunc(groups, func(a, b block) int {
		return cmp.Or(cmp.Compare(b.bytes, a.bytes), cmp.Compare(a.key, b.key))
	})
	var bins [2][]target
	var sizes [2]int
	for _, group := range groups {
		i := 0
		if sizes[0] > sizes[1] {
			i = 1
		}
		bins[i] = append(bins[i], group.targets...)
		sizes[i] += group.bytes
	}
	slices.SortFunc(bins[0], compareTargets)
	slices.SortFunc(bins[1], compareTargets)
	if compareTargets(bins[0][0], bins[1][0]) > 0 {
		return bins[1], bins[0]
	}
	return bins[0], bins[1]
}
