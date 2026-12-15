package codescan

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

type identityFact struct {
	kind, hash string
	values     []string
	references []*identityFact
}

type identityFactPool struct {
	buckets map[string][]*identityFact
	ingress map[ingressKey]ingressFact
}

type ingressFact struct {
	key    ingressKey
	digest string
	node   *identityFact
	ok     bool
}

func newFactPool() *identityFactPool {
	return &identityFactPool{buckets: map[string][]*identityFact{}, ingress: map[ingressKey]ingressFact{}}
}

func (p *identityFactPool) intern(kind string, values []string, refs ...*identityFact) *identityFact {
	fields := make([]string, 0, 2+len(values)+len(refs))
	fields = append(fields, kind, strconv.Itoa(len(values)))
	fields = append(fields, values...)
	for _, ref := range refs {
		fields = append(fields, ref.hash)
	}
	hash := framedDigest(fields...)
	for _, prior := range p.buckets[hash] {
		if prior.kind == kind && slices.Equal(prior.values, values) && slices.Equal(prior.references, refs) {
			return prior
		}
	}
	fact := &identityFact{kind, hash, values, refs}
	p.buckets[hash] = append(p.buckets[hash], fact)
	return fact
}

func compareFacts(a, b *identityFact) int {
	if a == b {
		return 0
	}
	if a == nil {
		return -1
	}
	if b == nil {
		return 1
	}
	if n := cmp.Compare(a.hash, b.hash); n != 0 {
		return n
	}
	if n := cmp.Or(cmp.Compare(a.kind, b.kind), slices.Compare(a.values, b.values)); n != 0 {
		return n
	}
	return slices.CompareFunc(a.references, b.references, compareFacts)
}

func (p *identityFactPool) entry(e entry) ingressFact {
	key, ok := typedIngress(e)
	if f, found := p.ingress[key]; found && f.ok == ok {
		return f
	}
	node := p.intern("ingress", []string{comparisonValue(key)})
	f := ingressFact{key, node.hash, node, ok}
	if ok {
		p.ingress[key] = f
	}
	return f
}

type identityObservation struct {
	ingress ingressFact
	entry   entry
	inv     invocation
	d       dispatch
	c       callable
	r       registration
	caller  instanceFact
	proof   *invocationProof
}

type identityBuilder struct {
	index       reportIndex
	budget      *budget
	pool        *identityFactPool
	entries     map[string]ingressFact
	related     map[string]*relatedEntryProof
	dispatches  map[string]dispatchProof
	invocations map[string]identityObservation
	sources     map[sourceFactKey]*identityFact
	inputs      map[string]string
	inventoried map[string]bool
	cites       map[string]citedInputs
	checks      map[string][]checkMatch
}

type sourceFactKey struct{ Kind, File, Text string }

func newIdentityBuilder(index reportIndex, b *budget, pool *identityFactPool) *identityBuilder {
	return &identityBuilder{
		index: index, budget: b, pool: pool, entries: map[string]ingressFact{},
		related: map[string]*relatedEntryProof{}, dispatches: map[string]dispatchProof{},
		invocations: map[string]identityObservation{}, sources: map[sourceFactKey]*identityFact{},
		inputs: map[string]string{}, cites: map[string]citedInputs{},
	}
}

func (m *identityBuilder) source(e evidence) *identityFact {
	k := sourceFactKey{e.Kind, e.Span.File, e.Text}
	if f, ok := m.sources[k]; ok {
		return f
	}
	f := m.pool.intern("source", []string{k.Kind, k.File, k.Text})
	m.sources[k] = f
	return f
}

func (m *identityBuilder) ingress(e entry) ingressFact {
	if f, ok := m.entries[e.ID]; ok {
		return f
	}
	f := m.pool.entry(e)
	m.entries[e.ID] = f
	return f
}

func (m *identityBuilder) observation(item Item) (identityObservation, error) {
	if prior, ok := m.invocations[item.InvocationContextID]; ok {
		return prior, nil
	}
	inv := m.index.invocations[item.InvocationContextID]
	d := m.index.dispatch[inv.DispatchID]
	e := m.index.entries[item.EntryID]
	c, r := m.index.callables[d.CallableID], m.index.registrations[d.RegistrationID]
	proof, err := m.invocationContext(r, d, c, inv)
	if err != nil {
		return identityObservation{}, err
	}
	var common *identityFact
	if proof != nil {
		common = proof.complete
	}
	result := identityObservation{m.ingress(e), e, inv, d, c, r, m.instance(e, common, inv.Receiver != nil), proof}
	m.invocations[item.InvocationContextID] = result
	return result, nil
}

type dispatchProof struct {
	callable, file, mechanism          string
	stage                              *int
	registration, conditions, complete *identityFact
}

func (m *identityBuilder) dispatchContext(r registration, d dispatch, c callable) (dispatchProof, error) {
	if prior, ok := m.dispatches[d.ID]; ok {
		return prior, nil
	}
	if err := m.budget.add(1 + len(d.Conditions)); err != nil {
		return dispatchProof{}, err
	}
	facts := dispatchProof{mechanism: d.Mechanism, stage: d.Stage}
	name := c.Name
	if name == "" && c.Language == "python" {
		match := pythonDefinition.FindStringSubmatch(strings.TrimSpace(c.Definition.Text))
		if len(match) == 3 {
			name = match[2]
		}
	}
	if comparisonSymbol(name) {
		facts.callable = name
	}
	if sourceBacked(c.Definition) {
		facts.file = c.Definition.Span.File
	}
	if nonblankSource(r.Origin) {
		facts.registration = m.source(r.Origin)
	}
	conditions := make([]*identityFact, 0, len(d.Conditions)+1)
	for _, condition := range d.Conditions {
		if nonblankSource(condition) {
			conditions = append(conditions, m.source(condition))
		}
	}
	slices.SortFunc(conditions, compareFacts)
	facts.conditions = m.proofGroup("dispatch-conditions", conditions, len(d.Conditions)-len(conditions))
	if len(conditions) == len(d.Conditions) && facts.callable != "" && nonblankSource(c.Definition) &&
		facts.registration != nil && facts.mechanism != "" && d.Resolution == "resolved" &&
		facts.stage != nil && safeLabel(c.Language, 128) {
		facts.complete = m.pool.intern("dispatch",
			[]string{c.Language, facts.file, facts.callable, facts.mechanism, strconv.Itoa(*facts.stage)},
			append(conditions, facts.registration)...)
	}
	m.dispatches[d.ID] = facts
	return facts, nil
}

type invocationProof struct {
	dispatch         dispatchProof
	inputs, closures argumentProof
	receiver         argumentOrigin
	complete         *identityFact
}

type argumentProof struct {
	bySlot   map[[2]string]argumentSlot
	order    [][2]string
	complete *identityFact
}

func (m *identityBuilder) invocationContext(r registration, d dispatch, c callable, inv invocation) (*invocationProof, error) {
	if inv.ID == "" {
		return nil, nil
	}
	dispatch, err := m.dispatchContext(r, d, c)
	if err != nil {
		return nil, err
	}
	n, references := invocationDimensions(inv)
	if err := m.budget.add(references + len(inv.Inputs) + len(inv.Closures)); err != nil {
		return nil, err
	}
	inputs, rawInputs := m.arguments("input", inv.Inputs)
	closures, rawClosures := m.arguments("closure", inv.Closures)
	facts := &invocationProof{dispatch: dispatch, inputs: inputs, closures: closures}
	if inv.Receiver != nil {
		facts.receiver = m.input("receiver", *inv.Receiver)
	}
	if dispatch.complete != nil && inputs.complete != nil && closures.complete != nil &&
		(inv.Receiver == nil || facts.receiver.complete != nil) {
		bindings := make([]*identityFact, 0, n+1)
		bindings = append(bindings, rawInputs...)
		bindings = append(bindings, rawClosures...)
		if facts.receiver.complete != nil {
			bindings = append(bindings, facts.receiver.complete)
		}
		slices.SortFunc(bindings, compareFacts)
		facts.complete = m.pool.intern("invocation", nil, append(bindings, dispatch.complete)...)
	}
	return facts, nil
}

func (m *identityBuilder) arguments(kind string, args []coverageInput) (argumentProof, []*identityFact) {
	facts := argumentProof{}
	if len(args) > 0 {
		facts.bySlot = make(map[[2]string]argumentSlot, len(args))
	}
	known := make([]*identityFact, 0, len(args))
	for _, arg := range args {
		if arg.Role == "" || arg.Parameter == "" {
			continue
		}
		proof := m.input(kind, arg)
		slot := [2]string{arg.Role, arg.Parameter}
		group, seen := facts.bySlot[slot]
		if !seen {
			facts.order = append(facts.order, slot)
		}
		if proof.order == nil {
			group.unknown++
		} else {
			group.known = append(group.known, proof)
			group.partial = group.partial || proof.complete == nil
			if proof.complete != nil {
				known = append(known, proof.complete)
			}
		}
		facts.bySlot[slot] = group
	}
	slices.SortFunc(facts.order, func(a, b [2]string) int {
		return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1]))
	})
	for _, slot := range facts.order {
		slices.SortFunc(facts.bySlot[slot].known, compareOrigins)
	}
	if len(known) == len(args) {
		slices.SortFunc(known, compareFacts)
		facts.complete = m.pool.intern(kind+"s", nil, known...)
	}
	return facts, known
}

func invocationDimensions(inv invocation) (bindings, references int) {
	bindings = len(inv.Inputs) + len(inv.Closures)
	references = 1 + bindings
	evidenceCount := func(a coverageInput) int {
		n := len(a.Origin.Evidence)
		if a.Origin.RelatedEntryID != "" {
			n++
		}
		return n
	}
	for _, args := range [][]coverageInput{inv.Inputs, inv.Closures} {
		for _, arg := range args {
			references += evidenceCount(arg)
		}
	}
	if inv.Receiver != nil {
		bindings++
		references += 1 + evidenceCount(*inv.Receiver)
	}
	return bindings, references
}

func (m *identityBuilder) input(kind string, a coverageInput) argumentOrigin {
	if a.Role == "" || a.Parameter == "" {
		return argumentOrigin{}
	}
	facts := argumentOrigin{role: a.Role, parameter: a.Parameter}
	if oneOf(a.Origin.Kind, "external", "derived", "constant") {
		facts.kind = a.Origin.Kind
	}
	if facts.kind == "constant" {
		facts.constant = a.Constant
	}
	known := make([]*identityFact, 0, len(a.Origin.Evidence)+1)
	for _, proof := range a.Origin.Evidence {
		if boundSource(proof) {
			known = append(known, m.source(proof))
		}
	}
	slices.SortFunc(known, compareFacts)
	facts.sources = m.proofGroup("origin-sources", known, len(a.Origin.Evidence)-len(known))
	if a.Origin.RelatedEntryID != "" {
		facts.related = m.relatedEntry(a.Origin.RelatedEntryID)
	}
	if facts.kind != "" && len(known) > 0 && len(known) == len(a.Origin.Evidence) &&
		(a.Constant == nil || facts.constant != nil) && (a.Origin.RelatedEntryID == "" || facts.related != nil && facts.related.complete != nil) {
		if facts.related != nil {
			known = append(known, facts.related.complete)
		}
		values := []string{kind, a.Role, a.Parameter, a.Origin.Kind, strconv.FormatBool(a.Constant != nil), str(a.Constant)}
		facts.complete = m.pool.intern("argument", values, known...)
		facts.order = facts.complete
	} else if facts.kind != "" || facts.related != nil || len(known) > 0 {
		values := []string{kind, a.Role, a.Parameter, facts.kind, strconv.FormatBool(facts.constant != nil), str(facts.constant),
			strconv.FormatBool(facts.sources != nil), strconv.FormatBool(facts.related != nil)}
		var refs []*identityFact
		if facts.sources != nil {
			refs = append(refs, facts.sources)
		}
		if facts.related != nil {
			refs = append(refs, facts.related.order)
		}
		facts.order = m.pool.intern("partial-argument", values, refs...)
	}
	return facts
}

type relatedEntryProof struct {
	ingress                 ingressKey
	instance                []string
	source, complete, order *identityFact
}

func (m *identityBuilder) relatedEntry(id string) *relatedEntryProof {
	if prior, ok := m.related[id]; ok {
		return prior
	}
	e := m.index.entries[id]
	ingress := m.ingress(e)
	parts, _, _ := typedInstance(e.InstanceID, e.Location)
	proof := &relatedEntryProof{ingress: ingress.key, instance: parts}
	if boundSource(e.Location) {
		proof.source = m.source(e.Location)
	}
	if ingress.ok && len(parts) != 0 && proof.source != nil {
		proof.complete = m.pool.intern("related-entry", parts, ingress.node, proof.source)
		proof.order = proof.complete
	} else if !oneOf(ingress.key.Kind, "", "unknown") || len(parts) != 0 || proof.source != nil {
		refs := []*identityFact{ingress.node}
		if proof.source != nil {
			refs = append(refs, proof.source)
		}
		proof.order = m.pool.intern("partial-related-entry", parts, refs...)
	} else {
		proof = nil
	}
	m.related[id] = proof
	return proof
}

type instanceFact struct {
	common, fallback *identityFact
	parts            []string
}

func typedInstance(id string, location evidence) (parts []string, fromSource, ok bool) {
	if id == "" {
		return nil, false, false
	}
	path, remainder, _ := strings.Cut(id, ":")
	sourceSHA, discriminator, _ := strings.Cut(remainder, ":")
	if !sourceBacked(location) || path != location.Span.File || sourceSHA != location.SHA256 ||
		!safePath(path) || discriminator == "" {
		return []string{"opaque", id}, false, true
	}
	return []string{"source", path, discriminator}, true, true
}

func (m *identityBuilder) instance(e entry, common *identityFact, normalizeSource bool) instanceFact {
	parts, sourceInstance, ok := typedInstance(e.InstanceID, e.Location)
	if !ok {
		return instanceFact{}
	}
	result := instanceFact{common: common, parts: parts}
	if common == nil {
		return result
	}
	fallback := parts
	if sourceInstance && !normalizeSource {
		fallback = []string{"recorded", e.InstanceID}
	}
	result.fallback = m.pool.intern("instance", fallback, common)
	return result
}

func (m *identityBuilder) caller(instance instanceFact, context []evidence) (complete, observed *identityFact) {
	var receivers []*identityFact
	missing := 0
	for _, proof := range context {
		if proof.Kind != "receiver_binding" {
			continue
		}
		if !boundSource(proof) {
			missing++
			continue
		}
		receivers = append(receivers, m.source(proof))
	}
	if len(receivers) != 0 {
		slices.SortFunc(receivers, compareFacts)
		receivers = slices.Compact(receivers)
	}
	observed = m.proofGroup("use-receiver", receivers, missing)
	if missing != 0 || instance.fallback == nil {
		return nil, observed
	}
	if observed == nil {
		return instance.fallback, nil
	}
	receivers = append(receivers, instance.common)
	return m.pool.intern("receiver", instance.parts, receivers...), observed
}

func boundSource(e evidence) bool {
	return e.Kind != "" && nonblankSource(e)
}

func nonblankSource(e evidence) bool {
	return sourceBacked(e) && strings.TrimSpace(e.Text) != ""
}
