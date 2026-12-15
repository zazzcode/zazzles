package codescan

import (
	"cmp"
	"slices"
)

type matchPair struct{ left, right int }

type matchGraph struct {
	pairs  map[matchPair]string
	left   [][]matchPair
	right  [][]matchPair
	review map[matchPair]string
	// unchanged marks unchanged-identity edges, whose cited source is equal.
	unchanged map[matchPair]bool
}

func relate(before, after []identity, b *budget, hash func(...string) string) (matchGraph, error) {
	g := matchGraph{pairs: make(map[matchPair]string), left: make([][]matchPair, len(before)),
		right: make([][]matchPair, len(after)), unchanged: make(map[matchPair]bool)}
	buckets := make(map[string][]int)
	transitions := make(map[rolePossibility][]int)
	weakPeers, err := indexWeakPeers(before, after, b)
	if err != nil {
		return g, err
	}
	pairs := make(weakInvocationPairs)
	exact, claimed, err := unchangedIdentities(before, after, b, pairs)
	if err != nil {
		return g, err
	}
	for n, item := range after {
		if item.complete {
			key := fingerprint(item, hash)
			buckets[key] = append(buckets[key], n)
			if move, ok := possibleRole(item, hash); ok {
				transitions[move] = append(transitions[move], n)
			}
		}
	}
	keys := make([]string, len(before))
	moves := make([][]int, len(before))
	for n, item := range before {
		if exact[n] >= 0 {
			if err := b.add(1); err != nil {
				return g, err
			}
			continue
		}
		var candidates int
		if item.complete {
			keys[n] = fingerprint(item, hash)
			if move, ok := possibleRole(item, hash); ok {
				move.slot = 1 - move.slot
				moves[n] = transitions[move]
			}
			candidates = len(buckets[keys[n]]) + len(moves[n])
		}
		for _, group := range weakPeers.peers(item) {
			candidates += len(group)
		}
		if err := b.add(candidates); err != nil {
			return g, err
		}
	}
	for n, a := range before {
		if exact[n] >= 0 {
			g.add(matchPair{n, exact[n]}, "snapshot")
			g.unchanged[matchPair{n, exact[n]}] = true
			continue
		}
		if a.complete {
			for _, m := range buckets[keys[n]] {
				z := after[m]
				if claimed[m] || a.ingress != z.ingress || !sameCaller(a, z) || !sameOperation(a, z) {
					continue
				}
				switch {
				case a.roles == z.roles && a.item.FindingID == z.item.FindingID:
					g.add(matchPair{n, m}, "snapshot")
				case a.roles == z.roles:
					g.add(matchPair{n, m}, "logical")
				}
			}
		}
		for _, m := range moves[n] {
			z := after[m]
			if !claimed[m] && a.ingress == z.ingress && sameCaller(a, z) && sameOperation(a, z) && sqlRoleTransition(a, z) {
				g.add(matchPair{n, m}, "possible")
			}
		}
		for _, group := range weakPeers.peers(a) {
			for _, m := range group {
				if claimed[m] {
					continue
				}
				compatible, err := pairs.compatible(a, after[m], b)
				if err != nil {
					return matchGraph{}, err
				}
				if compatible {
					g.add(matchPair{n, m}, "possible")
				}
			}
		}
	}
	return g, nil
}

// unchangedIdentities pairs an original with the candidate that carries the
// same scanner content identity over unchanged cited source. Each Finding ID
// and Use ID must be unique on both sides. The entry, invocation and dispatch
// snapshot IDs, typed ingress, caller, operation and operand evidence must
// agree, other recorded facts must stay compatible, and every file cited by
// either side's records must have the same read digest in both inventories.
// Identical bytes at the same offsets distinguish the occurrence, so this
// edge holds even when the claim's own evidence is incomplete. It replaces
// every competing edge for both endpoints. It returns the candidate index per
// original, or -1, and which candidates are claimed.
func unchangedIdentities(before, after []identity, b *budget, pairs weakInvocationPairs) ([]int, []bool, error) {
	exact := make([]int, len(before))
	claimed := make([]bool, len(after))
	for n := range exact {
		exact[n] = -1
	}
	unique := func(side []identity) (findings, uses map[string]int) {
		findings, uses = make(map[string]int, len(side)), make(map[string]int, len(side))
		note := func(ids map[string]int, id string, n int) {
			if _, seen := ids[id]; seen {
				n = -1
			}
			ids[id] = n
		}
		for n, i := range side {
			note(findings, i.item.FindingID, n)
			note(uses, i.item.UseID, n)
		}
		return findings, uses
	}
	leftFindings, leftUses := unique(before)
	rightFindings, rightUses := unique(after)
	for n, a := range before {
		id, use := a.item.FindingID, a.item.UseID
		m, found := rightFindings[id]
		if id == "" || use == "" || !found || m < 0 || leftFindings[id] != n || leftUses[use] != n || rightUses[use] != m {
			continue
		}
		z := after[m]
		if err := b.add(citedFiles(a) + citedFiles(z)); err != nil {
			return nil, nil, err
		}
		if !sameSnapshotContext(a, z) || !unchangedInputs(a, z) {
			continue
		}
		compatible, err := pairs.compatible(a, z, b)
		if err != nil {
			return nil, nil, err
		}
		if compatible {
			exact[n], claimed[m] = m, true
		}
	}
	return exact, claimed, nil
}

func sameSnapshotContext(a, z identity) bool {
	x, y := a.item, z.item
	return x.FindingID == y.FindingID && x.UseID == y.UseID && x.EntryID == y.EntryID &&
		x.InvocationContextID == y.InvocationContextID && x.DispatchBindingID == y.DispatchBindingID &&
		a.ingress == z.ingress && a.ingressDigest == z.ingressDigest && a.callerAvailable == z.callerAvailable &&
		sameCaller(a, z) && slices.Equal(a.instance, z.instance) && sameOperation(a, z) && operandRolesUnchanged(a, z)
}

// operandRolesUnchanged accepts equal operand roles, and also roles that one
// side did not record: both sides list the same dependencies and, for each,
// the role sets are equal or exactly one is empty. Then the descriptors'
// unknowns may differ only by operand_unrecorded. A baseline from a scanner
// that recorded fewer roles thus still relates to a rescan of the same tree;
// two recorded, different role sets never do.
func operandRolesUnchanged(a, z identity) bool {
	if a.roles == z.roles {
		return true
	}
	left, right := a.review.Operands, z.review.Operands
	if len(left) != len(right) {
		return false
	}
	for n := range left {
		x, y := left[n], right[n]
		if x.DependencyIndex != y.DependencyIndex {
			return false
		}
		if !slices.Equal(x.Roles, y.Roles) && len(x.Roles) > 0 && len(y.Roles) > 0 {
			return false
		}
	}
	other := func(unknowns []string) []string {
		return slices.DeleteFunc(slices.Clone(unknowns), func(u string) bool { return u == "operand_unrecorded" })
	}
	return slices.Equal(other(a.unknowns), other(z.unknowns))
}

func fingerprint(i identity, hash func(...string) string) string {
	return hash(descriptorVersion, i.language, i.ingress.Kind, i.ingressDigest,
		i.caller, i.claim, i.check, i.component, comparisonValue(i.operation), i.roles)
}

type rolePossibility struct {
	core string
	slot int
}

func possibleRole(i identity, hash func(...string) string) (rolePossibility, bool) {
	if i.claim != "injection" || i.operation.Kind != "sql_query_candidate" ||
		len(i.review.Operands) != 1 || !singleRole(i.review.Operands[0], "sql_text", "sql_parameters") {
		return rolePossibility{}, false
	}
	slot := 0
	if i.review.Operands[0].Roles[0] == "sql_parameters" {
		slot = 1
	}
	i.roles = ""
	return rolePossibility{fingerprint(i, hash), slot}, true
}

func maybeCompatible(a, b identity) bool {
	if !compatibleIngress(a.ingress, b.ingress) || !compatibleKnown(a.language, b.language) ||
		!compatibleKnown(a.claim, b.claim) || !compatibleKnown(a.check, b.check) ||
		!compatibleKnown(a.component, b.component) || !compatibleOperation(a.operation, b.operation) {
		return false
	}
	if len(a.instance) != 0 && len(b.instance) != 0 && !slices.Equal(a.instance, b.instance) {
		return false
	}
	if a.callerAvailable && b.callerAvailable && !sameCaller(a, b) {
		return false
	}
	return compatibleOperands(a, b)
}

func compatibleKnown(a, b string) bool { return a == "" || b == "" || a == b }

func compatibleIngress(a, b ingressKey) bool {
	sameKind := compatibleKnown(a.Kind, b.Kind) || a.Kind == "unknown" || b.Kind == "unknown"
	return a == b || sameKind && compatibleKnown(a.Framework, b.Framework) &&
		compatibleKnown(a.Method, b.Method) && compatibleKnown(a.Route, b.Route) &&
		compatibleKnown(a.Source, b.Source) && compatibleKnown(a.Surface, b.Surface) &&
		compatibleKnown(a.Operation, b.Operation) && compatibleKnown(a.Type, b.Type) &&
		compatibleKnown(a.Field, b.Field) && compatibleKnown(a.Package, b.Package) &&
		compatibleKnown(a.Service, b.Service) && compatibleKnown(a.Category, b.Category) &&
		compatibleKnown(a.Target, b.Target) && compatibleKnown(a.Event, b.Event)
}

func compatibleOperation(a, b operationKey) bool {
	return compatibleKnown(a.Kind, b.Kind) && compatibleKnown(a.APIModel, b.APIModel) &&
		compatibleKnown(a.Name, b.Name) && compatibleKnown(a.Contract, b.Contract) &&
		compatibleKnown(a.Context, b.Context) && compatibleKnown(a.Binding, b.Binding)
}

func compatibleOperands(a, b identity) bool {
	if a.roles == b.roles || sqlRoleTransition(a, b) && sqlRoleTransition(b, a) {
		return true
	}
	left, right := a.review.Operands, b.review.Operands
	for n := range min(len(left), len(right)) {
		x, y := left[n], right[n]
		if len(x.Roles) > 0 && len(y.Roles) > 0 &&
			(x.DependencyIndex != y.DependencyIndex || !slices.Equal(x.Roles, y.Roles)) {
			return false
		}
	}
	unrecorded := func(op descriptorOperand) bool { return len(op.Roles) == 0 }
	return len(left) == len(right) || len(left) == 0 || len(right) == 0 ||
		slices.ContainsFunc(left, unrecorded) || slices.ContainsFunc(right, unrecorded)
}

func (g *matchGraph) add(pair matchPair, basis string) {
	if _, ok := g.pairs[pair]; ok {
		return
	}
	g.pairs[pair] = basis
	g.left[pair.left] = append(g.left[pair.left], pair)
	g.right[pair.right] = append(g.right[pair.right], pair)
}

func (g matchGraph) relation(left int, before, after []identity) string {
	edges := g.left[left]
	if len(edges) == 0 {
		return "missing"
	}
	for _, edge := range edges {
		if kind := g.review[edge]; kind != "" {
			return kind
		}
	}
	if len(edges) != 1 {
		return "ambiguous"
	}
	edge := edges[0]
	if len(g.right[edge.right]) != 1 || g.pairs[edge] == "possible" {
		return "ambiguous"
	}
	if before[left].item.FindingID == after[edge.right].item.FindingID {
		return "matched"
	}
	return "moved"
}

func (g matchGraph) ordered(before, after []identity) {
	for _, edges := range g.left {
		slices.SortFunc(edges, func(a, b matchPair) int {
			return cmp.Compare(after[a.right].item.FindingID, after[b.right].item.FindingID)
		})
	}
	for _, edges := range g.right {
		slices.SortFunc(edges, func(a, b matchPair) int {
			return cmp.Compare(before[a.left].item.WorkID, before[b.left].item.WorkID)
		})
	}
}
