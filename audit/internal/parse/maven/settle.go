package maven

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/mavenorder"
)

// The second of Maven's two steps: settle one version and one scope for each artifact, and remove
// the nodes that lost with all that is below them. Maven does this for one artifact after the
// other, the ones nearer to the file first, so that a node below a loser never has a say.
//
// The step follows Maven's own (ConflictResolver, NearestVersionSelector, JavaScopeSelector and
// JavaScopeDeriver of maven-resolver 1.9), also in its order of work: where artifacts need each
// other in a circle, the order decides the result.

// settlement is what the second step decided.
type settlement struct {
	winners []*node // the node that was chosen for each group, by the group's number
	// collected holds the dependencies of every node as the first step read them, before losers
	// were removed. They are the edges of the graph.
	collected map[*[]*node][]*node
}

// settle chooses the winners of a collected tree and removes the losers from it.
func settle(ctx context.Context, root *node) (*settlement, error) {
	result := &settlement{collected: map[*[]*node][]*node{}}
	groups := markGroups(root, result.collected)
	result.winners = make([]*node, groups)
	order, circles := sortGroups(root)
	s := &settler{winners: result.winners, settled: make([]bool, groups), ancestors: make([]bool, groups), onStack: map[*[]*node]bool{}}
	for i, group := range order {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		winner, err := s.settleGroup(root, group, circles[group])
		if err != nil {
			return nil, err
		}
		// Losers can remain below the winners of groups in a circle. One last walk removes them.
		if i == len(order)-1 && len(circles) > 0 && winner != nil {
			s.prepare(noGroup, nil)
			s.gather(winner)
		}
	}
	return result, nil
}

const noGroup = -1

// item is one node of the group that is being settled, at one place of the tree.
type item struct {
	parent   *[]*node // the list that holds the node
	node     *node
	scopes   []string // every scope that a path to the node hands down
	required bool     // some path to the node is not optional
	depth    int
}

func (i *item) addScope(scope string) {
	if !slices.Contains(i.scopes, scope) {
		i.scopes = append(i.scopes, scope)
	}
}

// listInfo is what a walk knows about one list of dependencies, which several nodes can share.
type listInfo struct {
	minDepth           int
	scopes             []string
	optional, required bool // a path to it is optional, a path to it is not
	items              []*item
}

// update records one more path to the list. It reports whether the path brought a new scope and
// whether it brought a new answer to "is it optional".
func (l *listInfo) update(depth int, scope string, optional bool) (newScope, newOptional bool) {
	l.minDepth = min(l.minDepth, depth)
	if !slices.Contains(l.scopes, scope) {
		l.scopes, newScope = append(l.scopes, scope), true
	}
	if optional && !l.optional {
		l.optional, newOptional = true, true
	}
	if !optional && !l.required {
		l.required, newOptional = true, true
	}
	return newScope, newOptional
}

// frame is one node on the way from the root to the place of a walk.
type frame struct {
	node     *node
	scope    string
	optional bool
	info     *listInfo // nil when the list was walked before: its items exist and are only updated
}

type settler struct {
	winners []*node // by the number of the group
	settled []bool  // the groups that were settled, with or without a winner
	// ancestors are the groups whose nodes can stand above the group that is being settled: the
	// settled ones, and those in a circle with it.
	ancestors []bool

	current int
	items   []*item
	infos   map[*[]*node]*listInfo
	onStack map[*[]*node]bool
	parents []frame
}

func (s *settler) prepare(group int, circle map[int]bool) {
	s.current, s.items, s.infos = group, nil, map[*[]*node]*listInfo{}
	for other := range circle {
		s.ancestors[other] = true
	}
}

// settleGroup chooses the node of one group, gives it its scope and removes the other nodes of the
// group. It returns nil when no node of the group is left in the tree.
func (s *settler) settleGroup(root *node, group int, circle map[int]bool) (*node, error) {
	s.prepare(group, circle)
	s.gather(root)
	s.setDepths()
	s.ancestors[group], s.settled[group] = true, true
	if len(s.items) == 0 {
		return nil, nil
	}
	winner, err := nearest(s.items)
	if err != nil {
		return nil, err
	}
	winner.node.scope = widestScope(winner, s.items)
	winner.node.optional = allOptional(s.items)
	for _, loser := range s.items {
		if loser != winner {
			*loser.parent = slices.DeleteFunc(*loser.parent, func(n *node) bool { return n == loser.node })
		}
	}
	s.winners[group] = winner.node
	return winner.node, nil
}

// gather walks the tree for the nodes of the current group. It reports false for a node that lost
// in an earlier group and is still there, which its parent then removes.
func (s *settler) gather(n *node) bool {
	group, isDependency := n.group, n.group != noGroup
	switch {
	case isDependency && group == s.current:
		s.add(n)
	case isDependency && s.lost(n, group):
		return false
	case s.push(n, group, isDependency):
		list := n.children
		for i := 0; i < len(*list); {
			if s.gather((*list)[i]) {
				i++
			} else {
				*list = slices.Delete(*list, i, i+1)
			}
		}
		s.pop()
	}
	return true
}

func (s *settler) lost(n *node, group int) bool {
	winner := s.winners[group]
	return winner != nil && winner != n
}

// push enters the dependencies of a node. It reports false when there is nothing to do there: the
// node's group cannot stand above the current one, its list is already on the way, or the list
// was walked before and this path brings nothing new.
func (s *settler) push(n *node, group int, isDependency bool) bool {
	if isDependency && !s.ancestors[group] {
		return false
	}
	list := n.children
	if len(*list) == 0 || s.onStack[list] {
		return false // Nothing is below it, or it is its own ancestor.
	}
	s.onStack[list] = true
	depth := len(s.parents)
	fixed := isDependency && s.settled[group]
	scope, optional := s.scopeAt(n, fixed), s.optionalAt(n, fixed)
	info := s.infos[list]
	if info == nil {
		info = &listInfo{minDepth: depth, scopes: []string{scope}, optional: optional, required: !optional}
		s.infos[list] = info
		s.parents = append(s.parents, frame{n, scope, optional, info})
		return true
	}
	newScope, newOptional := info.update(depth, scope, optional)
	if !newScope && !newOptional {
		delete(s.onStack, list)
		return false
	}
	s.parents = append(s.parents, frame{n, scope, optional, nil})
	for _, known := range slices.Backward(info.items) {
		if newScope {
			known.addScope(s.scopeAt(known.node, false))
		}
		if newOptional && !s.optionalAt(known.node, false) {
			known.required = true
		}
	}
	return true
}

func (s *settler) pop() {
	last := len(s.parents) - 1
	delete(s.onStack, s.parents[last].node.children)
	s.parents = s.parents[:last]
}

// add records a node of the current group below the last node of the way.
func (s *settler) add(n *node) {
	if len(s.parents) == 0 {
		return
	}
	top := s.parents[len(s.parents)-1]
	if top.info == nil {
		return
	}
	found := &item{parent: top.node.children, node: n, scopes: []string{s.scopeAt(n, false)}, required: !s.optionalAt(n, false)}
	top.info.items = append(top.info.items, found)
	s.items = append(s.items, found)
}

// scopeAt is the scope of a node at the place of the walk. A scope that management set, and the
// scope of a node whose group is settled, do not change with the path.
func (s *settler) scopeAt(n *node, fixed bool) string {
	if n.scopeManaged || fixed || len(s.parents) == 0 {
		return n.scope
	}
	return handedDown(n.scope, s.parents[len(s.parents)-1].scope)
}

// handedDown is the scope that a dependency has below a parent with this scope.
func handedDown(own, parent string) string {
	switch {
	case own == "system" || own == "test", parent == "" || parent == "compile":
		return own
	case parent == "test" || parent == "runtime":
		return parent
	case parent == "system" || parent == "provided":
		return "provided"
	}
	return own
}

// optionalAt reports whether a node is optional at the place of the walk: by its own mark, or
// because it stands below an optional one.
func (s *settler) optionalAt(n *node, fixed bool) bool {
	if n.optional || n.optionalManaged || fixed || len(s.parents) == 0 {
		return n.optional
	}
	return s.parents[len(s.parents)-1].optional
}

// setDepths gives every item the least depth at which its parent list was met.
func (s *settler) setDepths() {
	for _, found := range s.items {
		found.depth = s.infos[found.parent].minDepth + 1
	}
}

// nearest chooses among the nodes of a group as Maven does. Without ranges the nearest node to
// the file wins, and of two at the same depth the first. A range is hard: every node whose version
// is outside it is out, also one that was chosen before. Of the versions of one range, which stand
// side by side, the highest wins.
func nearest(items []*item) (*item, error) {
	var winner *item
	var ranges []mavenorder.Constraint
	var candidates []*item
	acceptable := func(found *item) bool {
		return !slices.ContainsFunc(ranges, func(c mavenorder.Constraint) bool { return !c.Contains(found.node.picked) })
	}
	choose := func() {
		winner = nil
		candidates = slices.DeleteFunc(candidates, func(found *item) bool { return !acceptable(found) })
		for _, candidate := range candidates {
			if winner == nil || nearer(candidate, winner) {
				winner = candidate
			}
		}
	}
	for _, found := range items {
		again := false
		if asked := found.node.asked; asked.Hard() {
			ranges = append(ranges, asked)
			again = winner != nil && !asked.Contains(winner.node.picked)
		}
		if acceptable(found) {
			candidates = append(candidates, found)
			if !again && (winner == nil || nearer(found, winner)) {
				winner = found
			}
		}
		if again {
			if choose(); winner == nil {
				return nil, conflict(items, ranges)
			}
		}
	}
	if winner == nil {
		return nil, conflict(items, ranges)
	}
	return winner, nil
}

func nearer(a, b *item) bool {
	if a.parent == b.parent {
		return a.node.picked.Compare(b.node.picked) > 0
	}
	return a.depth < b.depth
}

func conflict(items []*item, ranges []mavenorder.Constraint) error {
	var texts []string
	for _, c := range ranges {
		texts = append(texts, c.String())
	}
	slices.Sort(texts)
	return fmt.Errorf("no version of %s satisfies the ranges %s", items[0].node.artifact.name, strings.Join(slices.Compact(texts), " "))
}

// widestScope is the scope of the winner. A declaration of the file decides it, the first one
// first. Otherwise it is the widest scope that a path to any node of the group hands down, and
// system only when no path gives another.
func widestScope(winner *item, items []*item) string {
	if winner.node.scope == "system" {
		return "system"
	}
	var scopes []string
	for _, found := range items {
		if found.depth <= 1 {
			return found.node.scope
		}
		for _, scope := range found.scopes {
			if !slices.Contains(scopes, scope) {
				scopes = append(scopes, scope)
			}
		}
	}
	if len(scopes) > 1 {
		scopes = slices.DeleteFunc(scopes, func(scope string) bool { return scope == "system" })
	}
	if len(scopes) == 1 {
		return scopes[0]
	}
	for _, scope := range []string{"compile", "runtime", "provided", "test"} {
		if slices.Contains(scopes, scope) {
			return scope
		}
	}
	return ""
}

// allOptional reports whether the winner is optional: as a declaration of the file says, or when
// every path to every node of the group is optional.
func allOptional(items []*item) bool {
	optional := true
	for _, found := range items {
		if found.depth <= 1 {
			return found.node.optional
		}
		optional = optional && !found.required
	}
	return optional
}
