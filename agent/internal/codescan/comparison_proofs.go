package codescan

import (
	"errors"
	"slices"
	"strconv"
)

type argumentOrigin struct {
	role, parameter, kind    string
	constant                 *string
	related                  *relatedEntryProof
	sources, complete, order *identityFact
}

type argumentSlot struct {
	known   []argumentOrigin
	unknown int
	partial bool
}

func (m *identityBuilder) proofGroup(kind string, known []*identityFact, missing int) *identityFact {
	if len(known) == 0 && missing == 0 {
		return nil
	}
	return m.pool.intern(kind, []string{strconv.Itoa(missing)}, known...)
}

func compatibleProofGroups(a, b *identityFact, budget *budget) (bool, error) {
	if a == nil || b == nil || a == b {
		return true, nil
	}
	missingA, _ := strconv.Atoi(a.values[0])
	missingB, _ := strconv.Atoi(b.values[0])
	required := max(len(a.references)-missingB, len(b.references)-missingA)
	if required <= 0 {
		return true, nil
	}
	if required > min(len(a.references), len(b.references)) {
		return false, nil
	}
	if err := budget.add(len(a.references) + len(b.references)); err != nil {
		return false, err
	}
	return sharedSortedProofs(a.references, b.references, compareFacts) >= required, nil
}

func sharedSortedProofs[T any](a, b []T, compare func(T, T) int) int {
	shared := 0
	for len(a) > 0 && len(b) > 0 {
		n := compare(a[0], b[0])
		if n == 0 {
			shared++
		}
		if n <= 0 {
			a = a[1:]
		}
		if n >= 0 {
			b = b[1:]
		}
	}
	return shared
}

func compatibleOrigins(a, b argumentOrigin, budget *budget) (bool, error) {
	if !compatibleKnown(a.role, b.role) || !compatibleKnown(a.parameter, b.parameter) {
		return false, nil
	}
	if a.order == nil || b.order == nil || a.order == b.order {
		return true, nil
	}
	if a.complete != nil && b.complete != nil {
		return compareFacts(a.complete, b.complete) == 0, nil
	}
	if !compatibleKnown(a.kind, b.kind) || a.constant != nil && b.constant != nil && *a.constant != *b.constant ||
		!compatibleRelatedEntries(a.related, b.related) {
		return false, nil
	}
	return compatibleProofGroups(a.sources, b.sources, budget)
}

func compatibleRelatedEntries(a, b *relatedEntryProof) bool {
	if a == nil || b == nil || a == b {
		return true
	}
	return compatibleIngress(a.ingress, b.ingress) &&
		(len(a.instance) == 0 || len(b.instance) == 0 || slices.Equal(a.instance, b.instance)) &&
		knownProofsAgree(a.source, b.source)
}

func compatibleArgumentSlots(a, b argumentSlot, budget *budget) (bool, error) {
	if len(a.known)+a.unknown == 0 || len(b.known)+b.unknown == 0 {
		return true, nil
	}
	required := max(len(a.known)-b.unknown, len(b.known)-a.unknown)
	if required <= 0 {
		return true, nil
	}
	if required > min(len(a.known), len(b.known)) {
		return false, nil
	}
	if !a.partial && !b.partial {
		if err := budget.add(len(a.known) + len(b.known)); err != nil {
			return false, err
		}
		return sharedSortedProofs(a.known, b.known, compareOrigins) >= required, nil
	}
	return matchPartialOrigins(a.known, b.known, required, budget)
}

func compareOrigins(a, b argumentOrigin) int { return compareFacts(a.order, b.order) }

func matchPartialOrigins(a, b []argumentOrigin, required int, budget *budget) (bool, error) {
	if len(a) > maxReferences/len(b) {
		return false, errors.New("size_limit: operand proof expansion exceeds limit")
	}
	if err := budget.add(len(a)*len(b) + 3*(len(a)+len(b))); err != nil {
		return false, err
	}
	compatible := make([][]int, len(a))
	for left, original := range a {
		for right, candidate := range b {
			match, err := compatibleOrigins(original, candidate, budget)
			if err != nil {
				return false, err
			}
			if match {
				compatible[left] = append(compatible[left], right)
			}
		}
	}
	return matchProofSlots(compatible, len(b), required, budget)
}

func matchProofSlots(edges [][]int, rightSize, required int, budget *budget) (bool, error) {
	leftMatch := slices.Repeat([]int{-1}, len(edges))
	rightMatch := slices.Repeat([]int{-1}, rightSize)
	visited := make([]int, rightSize)
	parent := make([]int, rightSize)
	queue := make([]int, 0, len(edges))
	matched := 0
	for root := range edges {
		if matched+len(edges)-root < required {
			return false, nil
		}
		queue = append(queue[:0], root)
		end := -1
		for next := 0; next < len(queue) && end < 0; next++ {
			left := queue[next]
			if err := budget.add(len(edges[left])); err != nil {
				return false, err
			}
			for _, right := range edges[left] {
				if visited[right] == root+1 {
					continue
				}
				visited[right], parent[right] = root+1, left
				if rightMatch[right] < 0 {
					end = right
					break
				}
				queue = append(queue, rightMatch[right])
			}
		}
		if end < 0 {
			continue
		}
		for right := end; right >= 0; {
			left := parent[right]
			previous := leftMatch[left]
			leftMatch[left], rightMatch[right] = right, left
			right = previous
		}
		matched++
		if matched == required {
			return true, nil
		}
	}
	return false, nil
}
