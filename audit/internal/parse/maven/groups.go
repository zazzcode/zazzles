package maven

import (
	"slices"
	"strings"
)

// Before Maven settles versions it says which nodes it settles together, and in which order.
//
// Together: the nodes of one artifact at any version, and with them the nodes of every artifact
// that a relocation joins to it. A relocated package carries its old names, so the old and the new
// coordinates are one group.
//
// The order: a group comes after the groups whose nodes stand above its own, so that losers are
// gone before the groups below them are looked at. Groups in a circle have no such order; Maven
// then starts with the one nearest to the file.

// keyHash is the hash that Maven gives an artifact without its version.
func keyHash(a artifact) int32 {
	group, name, _ := strings.Cut(a.name, ":")
	hash := int32(17)
	for _, part := range []string{name, group, a.classifier, a.extension} {
		hash = hash*31 + javaStringHash(part)
	}
	return hash
}

// group is a set of artifacts that are settled together. Its number is its identity.
type group struct {
	keys  *hashSet[artifact]
	index int
}

type marker struct {
	seen      map[*node]bool
	groups    map[artifact]*group
	next      int
	collected map[*[]*node][]*node
}

// markGroups gives every dependency of the tree the number of its group, and returns how many
// numbers were used. It also keeps a copy of each list of dependencies, because the second step
// removes nodes from them.
func markGroups(root *node, collected map[*[]*node][]*node) int {
	m := &marker{seen: map[*node]bool{}, groups: map[artifact]*group{}, collected: collected}
	m.visit(root, false)
	for n := range m.seen {
		n.group = noGroup
		if n != root {
			n.group = m.groups[n.artifact].index
		}
	}
	return m.next
}

func (m *marker) visit(n *node, isDependency bool) {
	if m.seen[n] {
		return
	}
	m.seen[n] = true
	if isDependency {
		m.join(keysOf(n))
	}
	if _, kept := m.collected[n.children]; !kept {
		m.collected[n.children] = slices.Clone(*n.children)
	}
	for _, child := range *n.children {
		m.visit(child, true)
	}
}

func keysOf(n *node) *hashSet[artifact] {
	keys := &hashSet[artifact]{}
	for _, key := range append([]artifact{n.artifact}, n.aliases...) {
		keys.add(key, keyHash(key))
	}
	return keys
}

// join puts the keys of one node into one group, and merges the groups that they were in.
func (m *marker) join(keys *hashSet[artifact]) {
	var joined *group
	remap := false
	for _, key := range keys.ordered() {
		known := m.groups[key]
		if joined == known {
			continue
		}
		switch {
		case joined == nil:
			merged := mergeKeys(known.keys, keys)
			if merged == known.keys {
				joined, remap = known, false
			} else {
				joined, remap = m.newGroup(merged), true
			}
		case known == nil:
			remap = true
			continue
		default:
			merged := mergeKeys(known.keys, joined.keys)
			if merged == known.keys {
				joined, remap = known, false
			} else if merged != joined.keys {
				joined, remap = m.newGroup(merged), true
			}
		}
		if joined == known {
			break // The group of this key holds all the others.
		}
	}
	if joined == nil {
		joined, remap = m.newGroup(keys), true
	}
	if remap {
		for _, key := range joined.keys.items {
			m.groups[key] = joined
		}
	}
}

func (m *marker) newGroup(keys *hashSet[artifact]) *group {
	m.next++
	return &group{keys: keys, index: m.next - 1}
}

// mergeKeys returns the set that holds both, which is one of the two when it holds the other.
func mergeKeys(a, b *hashSet[artifact]) *hashSet[artifact] {
	if len(a.items) < len(b.items) {
		if b.holdsAll(a) {
			return b
		}
	} else if a.holdsAll(b) {
		return a
	}
	merged := &hashSet[artifact]{}
	for _, keys := range []*hashSet[artifact]{a, b} {
		for _, key := range keys.ordered() {
			merged.add(key, keyHash(key))
		}
	}
	return merged
}

// groupNode is a group in the graph of "a node of this group stands above a node of that one".
type groupNode struct {
	index    int
	below    hashSet[*groupNode]
	inDegree int
	minDepth int
}

func (g *groupNode) addBelow(child *groupNode) {
	if g.below.add(child, int32(child.index)) {
		child.inDegree++
	}
}

// pullUp records that the group was met nearer to the file, and with it the groups below.
func (g *groupNode) pullUp(depth int) {
	if depth < g.minDepth {
		g.minDepth = depth
		for _, child := range g.below.items {
			child.pullUp(depth + 1)
		}
	}
}

type sorter struct {
	visited map[*node]bool
	byIndex map[int]*groupNode
	found   []*groupNode // in the order in which the walk met them
}

// sortGroups returns the groups in the order in which they are settled, and for every group that
// stands in a circle the groups of its circles.
func sortGroups(root *node) ([]int, map[int]map[int]bool) {
	s := &sorter{visited: map[*node]bool{}, byIndex: map[int]*groupNode{}}
	s.walk(root, nil, 0)
	sorted, circular := s.sorted()
	if !circular {
		return sorted, nil
	}
	return sorted, s.circles()
}

func (s *sorter) walk(n *node, above *groupNode, depth int) {
	if s.visited[n] {
		return
	}
	s.visited[n] = true
	depth++
	for _, child := range *n.children {
		index := child.group
		below := s.byIndex[index]
		if below == nil {
			below = &groupNode{index: index, minDepth: depth}
			s.byIndex[index] = below
			s.found = append(s.found, below)
		} else {
			below.pullUp(depth)
		}
		if above != nil {
			above.addBelow(below)
		}
		s.walk(child, below, depth)
	}
}

// sorted orders the groups: one that nothing unsorted stands above, the nearest first. When a
// circle leaves none, the nearest group with the fewest groups above it goes first.
func (s *sorter) sorted() (sorted []int, circular bool) {
	var ready []*groupNode // by depth; among equals, the one that was ready first
	enqueue := func(g *groupNode) {
		at := len(ready)
		for at > 0 && ready[at-1].minDepth > g.minDepth {
			at--
		}
		ready = slices.Insert(ready, at, g)
	}
	drain := func() {
		for len(ready) > 0 {
			next := ready[0]
			ready = ready[1:]
			sorted = append(sorted, next.index)
			for _, child := range next.below.ordered() {
				if child.inDegree--; child.inDegree == 0 {
					enqueue(child)
				}
			}
		}
	}
	for _, g := range s.found {
		if g.inDegree <= 0 {
			enqueue(g)
		}
	}
	drain()
	circular = len(sorted) < len(s.found)
	for len(sorted) < len(s.found) {
		var nearest *groupNode
		for _, g := range s.found {
			if g.inDegree <= 0 {
				continue
			}
			if nearest == nil || g.minDepth < nearest.minDepth || g.minDepth == nearest.minDepth && g.inDegree < nearest.inDegree {
				nearest = g
			}
		}
		nearest.inDegree = 0
		enqueue(nearest)
		drain()
	}
	return sorted, circular
}

// circles returns, for each group in a circle, the groups of the circles that Maven finds for it.
// Maven walks from every group and notes a circle when it meets a group that is on its way. It
// walks each group once, so it does not find every circle.
func (s *sorter) circles() map[int]map[int]bool {
	circles := map[int]map[int]bool{}
	onWay := map[int]int{} // the place of each group on the way
	walked := map[*groupNode]bool{}
	var find func(g *groupNode)
	find = func(g *groupNode) {
		if place, on := onWay[g.index]; on {
			var circle []int
			for index, at := range onWay {
				if at >= place {
					circle = append(circle, index)
				}
			}
			for _, member := range circle {
				if circles[member] == nil {
					circles[member] = map[int]bool{}
				}
				for _, other := range circle {
					circles[member][other] = true
				}
			}
			return
		}
		onWay[g.index] = len(onWay)
		if !walked[g] {
			walked[g] = true
			for _, child := range g.below.ordered() {
				find(child)
			}
		}
		delete(onWay, g.index)
	}
	for _, g := range s.found {
		find(g)
	}
	return circles
}
