package codescan

import "slices"

type weakIngressAnchor struct {
	kind, value string
}

type weakIngressIndex struct {
	all      []int
	byKind   map[string][]int
	byAnchor map[weakIngressAnchor][]int
}

type weakPeerIndex struct {
	all, weak weakIngressIndex
}

func indexWeakPeers(before, after []identity, b *budget) (weakPeerIndex, error) {
	var index weakPeerIndex
	wantAll := slices.ContainsFunc(before, func(i identity) bool { return !i.complete })
	wantWeak := slices.ContainsFunc(before, func(i identity) bool { return i.complete })
	for _, candidate := range after {
		slots := 2
		if weakAnchor(candidate.ingress).kind != "" {
			slots++
		}
		if wantAll {
			if err := b.add(slots); err != nil {
				return weakPeerIndex{}, err
			}
		}
		if wantWeak && !candidate.complete {
			if err := b.add(slots); err != nil {
				return weakPeerIndex{}, err
			}
		}
	}
	for n, candidate := range after {
		anchor := weakAnchor(candidate.ingress)
		if wantAll {
			index.all.add(n, anchor)
		}
		if wantWeak && !candidate.complete {
			index.weak.add(n, anchor)
		}
	}
	return index, nil
}

func weakAnchor(key ingressKey) weakIngressAnchor {
	switch key.Kind {
	case "", "unknown":
		return weakIngressAnchor{}
	case "http":
		return weakIngressAnchor{key.Kind, key.Route}
	case "graphql":
		return weakIngressAnchor{key.Kind, key.Field}
	case "grpc":
		return weakIngressAnchor{key.Kind, key.Service}
	case "browser":
		return weakIngressAnchor{key.Kind, key.Target}
	case "function":
		return weakIngressAnchor{key.Kind, key.Source}
	default:
		return weakIngressAnchor{kind: key.Kind}
	}
}

func (i *weakIngressIndex) add(n int, anchor weakIngressAnchor) {
	if i.byKind == nil {
		i.byKind = make(map[string][]int)
		i.byAnchor = make(map[weakIngressAnchor][]int)
	}
	i.all = append(i.all, n)
	i.byKind[anchor.kind] = append(i.byKind[anchor.kind], n)
	if anchor.kind != "" {
		i.byAnchor[anchor] = append(i.byAnchor[anchor], n)
	}
}

func (i weakPeerIndex) peers(a identity) [3][]int {
	byIngress := i.all
	if a.complete {
		byIngress = i.weak
	}
	anchor := weakAnchor(a.ingress)
	if anchor.kind == "" {
		return [3][]int{byIngress.all}
	}
	if anchor.value == "" {
		return [3][]int{byIngress.byKind[anchor.kind], byIngress.byKind[""]}
	}
	return [3][]int{byIngress.byAnchor[anchor], byIngress.byAnchor[weakIngressAnchor{kind: anchor.kind}], byIngress.byKind[""]}
}

type weakInvocationPairs map[[2]*invocationProof]bool

func (pairs weakInvocationPairs) compatible(a, b identity, budget *budget) (bool, error) {
	if !maybeCompatible(a, b) {
		return false, nil
	}
	if compatible, err := compatibleProofGroups(a.useReceiver, b.useReceiver, budget); err != nil || !compatible {
		return false, err
	}
	l, r := a.invocationProof, b.invocationProof
	if l == nil || r == nil || l == r {
		return true, nil
	}
	key := [2]*invocationProof{l, r}
	if compatible, found := pairs[key]; found {
		return compatible, nil
	}
	compatible, err := compatibleInvocationProofs(l, r, budget)
	if err == nil {
		pairs[key] = compatible
	}
	return compatible, err
}

func compatibleInvocationProofs(a, b *invocationProof, budget *budget) (bool, error) {
	if match, err := compatibleDispatchProofs(a.dispatch, b.dispatch, budget); err != nil || !match {
		return false, err
	}
	if match, err := compatibleOrigins(a.receiver, b.receiver, budget); err != nil || !match {
		return false, err
	}
	if equal, err := compatibleArgumentProofs(a.inputs, b.inputs, budget); err != nil || !equal {
		return false, err
	}
	return compatibleArgumentProofs(a.closures, b.closures, budget)
}

func compatibleDispatchProofs(a, b dispatchProof, budget *budget) (bool, error) {
	if !compatibleKnown(a.callable, b.callable) || !compatibleKnown(a.file, b.file) ||
		!compatibleKnown(a.mechanism, b.mechanism) || a.stage != nil && b.stage != nil && *a.stage != *b.stage ||
		!knownProofsAgree(a.registration, b.registration) {
		return false, nil
	}
	return compatibleProofGroups(a.conditions, b.conditions, budget)
}

func knownProofsAgree(a, b *identityFact) bool {
	return a == nil || b == nil || compareFacts(a, b) == 0
}

func compatibleArgumentProofs(a, b argumentProof, budget *budget) (bool, error) {
	if a.complete != nil && b.complete != nil {
		return compareFacts(a.complete, b.complete) == 0, nil
	}
	if len(a.order) > len(b.order) {
		a, b = b, a
	}
	if err := budget.add(len(a.order)); err != nil {
		return false, err
	}
	for _, slot := range a.order {
		if right, present := b.bySlot[slot]; present {
			match, err := compatibleArgumentSlots(a.bySlot[slot], right, budget)
			if err != nil || !match {
				return false, err
			}
		}
	}
	return true, nil
}
