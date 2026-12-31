package judge

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// requestLimit is the largest provider request the client sends. Tests lower it
// to exercise the budget; production code never changes it.
var requestLimit = 64 << 10

// evidenceTooLarge prefixes the reason of a record whose blocking and path
// evidence alone exceed the request limit. It is a stable, greppable code.
const evidenceTooLarge = "evidence_too_large"

// gateRoles are evidence roles a scanner gate reads besides a claim's required
// roles. The budget never sheds them, so the model sees what the gate weighs.
var gateRoles = map[string]bool{
	"input_source": true, "sink_binding": true, "invoked_callable": true, "control_flow": true,
	"invocation_binding": true, "path_operands": true, "field_policy": true, "conditional_value": true,
	"sql_all_inputs_hex": true, "selector_type_guard": true, "selector_path_string": true,
	"allowlist_definition": true, "path_conditions": true,
	"redirect_raw_substring": true, "redirect_origin_prefix": true, "code_constrained_operand": true,
}

// controlKinds are evidence kinds that record a control on a value or path.
// They are path evidence wherever they appear, so the budget never sheds them.
var controlKinds = map[string]bool{
	"branch_precondition": true, "branch_true_precondition": true, "branch_false_precondition": true, "branch_alternative": true,
	"guard_test": true, "conditional_test": true, "conditional_false_test": true, "exception_precondition": true, "condition": true,
	"terminating_guard": true, "enclosing_guard": true, "allowlist_definition": true,
}

type spanKey struct {
	file, hash string
	start, end int
}

func keyOf(e analysis.Evidence) spanKey {
	return spanKey{e.Span.File, e.SHA256, e.Span.StartByte, e.Span.EndByte}
}

func contains(outer spanKey, inner analysis.Span) bool {
	return outer.file == inner.File && outer.start <= inner.StartByte && outer.end >= inner.EndByte && outer.end > outer.start
}

// sheddable is one context span the budget may leave out, with its order key.
type sheddable struct {
	key       spanKey
	kind      string
	bytes     int
	contained bool // text wholly inside another kept item: omitting it loses no source
	noSource  bool // it has no source text of its own, as the names of what a file leaves out
	otherFile bool
	distance  int
}

type omittedEntry struct {
	key  spanKey
	item analysis.EvidenceOmission
}

// restoreOrphanedLossless restores any previously lossless-omitted item whose
// last kept holder was just dropped, re-queuing it in remaining as a lossy
// candidate. Checking widest spans first ensures restoring B in A ⊂ B ⊂ C
// keeps A validly contained in B.
func restoreOrphanedLossless(
	dropped map[spanKey]bool,
	holders []analysis.Evidence,
	droppedLossless, remaining []sheddable,
	entries []omittedEntry,
) ([]sheddable, []sheddable, []omittedEntry) {
	sort.Slice(droppedLossless, func(i, j int) bool {
		a, b := droppedLossless[i], droppedLossless[j]
		wa, wb := a.key.end-a.key.start, b.key.end-b.key.start
		if wa != wb {
			return wa > wb
		}
		return lessSheddable(a, b)
	})
	keptLossless := droppedLossless[:0]
	restored := map[spanKey]bool{}
	for _, d := range droppedLossless {
		if hasKeptHolder(d.key, d.noSource, dropped, holders) {
			keptLossless = append(keptLossless, d)
			continue
		}
		delete(dropped, d.key)
		restored[d.key] = true
		d.contained = false
		remaining = insertSheddable(remaining, d)
	}
	droppedLossless = keptLossless
	if len(restored) > 0 {
		filtered := entries[:0]
		for _, e := range entries {
			if !restored[e.key] {
				filtered = append(filtered, e)
			}
		}
		entries = filtered
	}
	return droppedLossless, remaining, entries
}

// budgetUse returns a reduced copy of use whose context leaves out the fewest
// whole evidence items, in a fixed order, needed for fit(use) to hold. Blocking
// and path evidence is never removed. The second result lists what was left out,
// in shedding order; the reduced copy states the same list in a coverage gap.
// When nothing more can be shed and fit still fails, the reduced copy is returned
// with every sheddable item left out, and the caller applies the floor.
func budgetUse(use analysis.CandidateUse, fit func(analysis.CandidateUse) bool) (analysis.CandidateUse, []analysis.EvidenceOmission) {
	keep := map[spanKey]bool{}
	keep[keyOf(use.Sink)] = true
	pathSpans := []analysis.Span{use.Sink.Span}
	for _, d := range use.Dependencies {
		keep[keyOf(d.Source)] = true
		pathSpans = append(pathSpans, d.Source.Span)
		for _, t := range d.Transfers {
			keep[keyOf(t)] = true
			pathSpans = append(pathSpans, t.Span)
		}
	}
	for _, e := range use.ControlEdges {
		keep[keyOf(e.From)], keep[keyOf(e.To)] = true, true
	}
	decisive := map[string]bool{}
	if c := use.Completeness; c != nil {
		for _, role := range c.Required {
			decisive[role] = true
		}
		for _, g := range c.Blockers {
			pathSpans = append(pathSpans, g.At)
		}
	}
	if use.Components != nil {
		for _, role := range use.Components.Required {
			decisive[role] = true
		}
	}
	for role := range gateRoles {
		decisive[role] = true
	}
	for _, i := range indexedContext(use) {
		if i >= 0 && i < len(use.Context) {
			keep[keyOf(use.Context[i])] = true
		}
	}
	candidates := map[spanKey]analysis.Evidence{}
	consider := func(e analysis.Evidence, decisiveRole bool) {
		k := keyOf(e)
		if decisiveRole || controlKinds[e.Kind] || analysis.PageValueFact(e) {
			keep[k] = true
			return
		}
		if _, ok := candidates[k]; !ok {
			candidates[k] = e
		}
	}
	for _, e := range use.Context {
		consider(e, false)
	}
	if c := use.Completeness; c != nil {
		for role, items := range c.Evidence {
			for _, e := range items {
				consider(e, decisive[role])
			}
		}
	}
	holders := holderItems(use)
	var order []sheddable
	for k, e := range candidates {
		if keep[k] {
			continue
		}
		onPath := false
		for _, s := range pathSpans {
			onPath = onPath || contains(k, s)
		}
		if onPath {
			continue
		}
		item := sheddable{key: k, kind: e.Kind, bytes: len(e.Text), noSource: e.Text == ""}
		if item.noSource {
			item.bytes = len(e.ModelText)
		}
		item.otherFile = k.file != use.Sink.Span.File
		if !item.otherFile {
			item.distance = k.start - use.Sink.Span.EndByte
			if k.end < use.Sink.Span.StartByte {
				item.distance = use.Sink.Span.StartByte - k.end
			}
			if item.distance < 0 {
				item.distance = 0
			}
		}
		item.contained = hasKeptHolder(k, item.noSource, nil, holders)
		order = append(order, item)
	}
	sort.Slice(order, func(i, j int) bool { return lessSheddable(order[i], order[j]) })
	// A contained item never changes which source text is supplied while a
	// holder stays kept, so the lossless prefix is taken first. When a holder
	// is later dropped, any lossless item left without a kept holder is
	// restored and re-queued as lossy so it is neither falsely recorded as
	// lossless nor stuck kept past the floor.
	dropped := map[spanKey]bool{}
	var entries []omittedEntry
	var droppedLossless []sheddable
	reduced := use
	remaining := order
	for len(remaining) > 0 {
		item := remaining[0]
		remaining = remaining[1:]
		if item.contained && !hasKeptHolder(item.key, item.noSource, dropped, holders) {
			item.contained = false
			remaining = insertSheddable(remaining, item)
			continue
		}
		dropped[item.key] = true
		entries = append(entries, omittedEntry{
			key:  item.key,
			item: analysis.EvidenceOmission{Kind: item.kind, Span: spanOf(item.key, candidates[item.key].Span), Bytes: item.bytes, Lossless: item.contained},
		})
		if item.contained {
			droppedLossless = append(droppedLossless, item)
		} else if len(droppedLossless) > 0 {
			droppedLossless, remaining, entries = restoreOrphanedLossless(dropped, holders, droppedLossless, remaining, entries)
		}
		omitted := make([]analysis.EvidenceOmission, len(entries))
		for i, e := range entries {
			omitted[i] = e.item
		}
		reduced = withoutContext(use, dropped, omitted)
		if fit(reduced) {
			return reduced, omitted
		}
	}
	omitted := make([]analysis.EvidenceOmission, len(entries))
	for i, e := range entries {
		omitted[i] = e.item
	}
	return reduced, omitted
}

// holderItems returns the evidence items that the request builder for use
// actually sends, so an item only counts as contained in text the request holds.
func holderItems(use analysis.CandidateUse) []analysis.Evidence {
	// Dropping context cannot hide another holder: the operation and
	// blocker spans stay pinned. Track later drops by span key.
	use = familyRequestUse(use)
	if sqlTextOperation(use) {
		out := []analysis.Evidence{use.Sink}
		for _, e := range use.Context {
			if parse.SQLTextEvidenceKinds[e.Kind] {
				out = append(out, e)
			}
		}
		return out
	}
	if documentOperation(use) {
		out := []analysis.Evidence{use.Sink}
		if c := use.Completeness; c != nil {
			if binding := c.Evidence["sink_binding"]; len(binding) > 0 {
				out = append(out, binding[:len(binding)-1]...)
			}
		}
		for _, e := range use.Context {
			if documentSourceKinds[e.Kind] {
				out = append(out, e)
			}
		}
		return out
	}
	out := append([]analysis.Evidence{use.Sink}, use.Context...)
	if c := use.Completeness; c != nil {
		for _, items := range c.Evidence {
			out = append(out, items...)
		}
	}
	return out
}

func hasKeptHolder(k spanKey, noSource bool, dropped map[spanKey]bool, holders []analysis.Evidence) bool {
	if noSource {
		return false
	}
	span := analysis.Span{File: k.file, StartByte: k.start, EndByte: k.end}
	for _, o := range holders {
		other := keyOf(o)
		if !dropped[other] && other != k && other.hash == k.hash && o.Text != "" && contains(other, span) {
			return true
		}
	}
	return false
}

func lessSheddable(a, b sheddable) bool {
	if a.noSource != b.noSource {
		return b.noSource // it says what is missing, and nothing else does
	}
	if a.contained != b.contained {
		return a.contained
	}
	aExcerpt := a.kind == analysis.SourceExcerptKind
	bExcerpt := b.kind == analysis.SourceExcerptKind
	if aExcerpt != bExcerpt {
		return aExcerpt
	}
	if a.otherFile != b.otherFile {
		return a.otherFile
	}
	if a.otherFile && a.bytes != b.bytes {
		return a.bytes > b.bytes
	}
	if !a.otherFile && a.distance != b.distance {
		return a.distance > b.distance
	}
	if a.key.file != b.key.file {
		return a.key.file < b.key.file
	}
	if a.key.start != b.key.start {
		return a.key.start < b.key.start
	}
	if a.key.end != b.key.end {
		return a.key.end < b.key.end
	}
	return a.kind < b.kind
}

func insertSheddable(items []sheddable, item sheddable) []sheddable {
	i := sort.Search(len(items), func(i int) bool { return lessSheddable(item, items[i]) })
	items = append(items, sheddable{})
	copy(items[i+1:], items[i:])
	items[i] = item
	return items
}

func spanOf(k spanKey, s analysis.Span) analysis.Span {
	s.File, s.StartByte, s.EndByte = k.file, k.start, k.end
	return s
}

// indexedContext lists the use.Context positions that family facts reference.
func indexedContext(use analysis.CandidateUse) []int {
	var interpreterIndices []int
	for _, p := range use.CodePaths() {
		interpreterIndices = append(interpreterIndices, p.Controls...)
	}
	out := interpreterIndices
	if f := use.Deserialization; f != nil {
		for _, c := range f.Controls {
			out = append(out, c.Context)
		}
	}
	if f := use.Pollution; f != nil {
		for _, p := range f.Paths {
			out = append(out, p.Controls...)
		}
	}
	if f := use.Command; f != nil {
		for _, o := range f.Operands {
			out = append(out, o.Context...)
		}
		for _, p := range f.Paths {
			out = append(out, p.Controls...)
		}
	}
	if f := use.Path; f != nil {
		for _, o := range f.Operands {
			out = append(out, o.Context...)
		}
		for _, g := range f.Guards {
			out = append(out, g.Context)
		}
		if f.Extractor != nil {
			out = append(out, f.Extractor.Context)
		}
	}
	if f := use.Outbound; f != nil {
		for _, p := range f.Paths {
			out = append(out, p.Controls...)
		}
	}
	return out
}

// withoutContext copies use without the dropped spans in Context and in
// non-decisive roles, remaps every context index held by family facts, and adds
// the omission gap. The input use is never modified.
func withoutContext(use analysis.CandidateUse, dropped map[spanKey]bool, omitted []analysis.EvidenceOmission) analysis.CandidateUse {
	out := use
	remap := make([]int, len(use.Context))
	out.Context = nil
	for i, e := range use.Context {
		remap[i] = -1
		if !dropped[keyOf(e)] {
			remap[i] = len(out.Context)
			out.Context = append(out.Context, e)
		}
	}
	mapAll := func(items []int) []int {
		if items == nil {
			return nil
		}
		next := make([]int, len(items))
		for i, v := range items {
			next[i] = remap[v]
		}
		return next
	}
	if f := use.Command; f != nil {
		copyFacts := *f
		copyFacts.Operands = append([]analysis.CommandOperand(nil), f.Operands...)
		for i := range copyFacts.Operands {
			copyFacts.Operands[i].Context = mapAll(f.Operands[i].Context)
		}
		copyFacts.Paths = append([]analysis.CommandPath(nil), f.Paths...)
		for i := range copyFacts.Paths {
			copyFacts.Paths[i].Controls = mapAll(f.Paths[i].Controls)
		}
		out.Command = &copyFacts
	}
	if f := use.Path; f != nil {
		copyFacts := *f
		copyFacts.Operands = append([]analysis.PathOperand(nil), f.Operands...)
		for i := range copyFacts.Operands {
			copyFacts.Operands[i].Context = mapAll(f.Operands[i].Context)
		}
		copyFacts.Guards = append([]analysis.PathGuard(nil), f.Guards...)
		for i := range copyFacts.Guards {
			copyFacts.Guards[i].Context = remap[f.Guards[i].Context]
		}
		if f.Extractor != nil {
			ex := *f.Extractor
			ex.Context = remap[ex.Context]
			copyFacts.Extractor = &ex
		}
		out.Path = &copyFacts
	}
	if f := use.Outbound; f != nil {
		copyFacts := *f
		copyFacts.Paths = append([]analysis.CommandPath(nil), f.Paths...)
		for i := range copyFacts.Paths {
			copyFacts.Paths[i].Controls = mapAll(f.Paths[i].Controls)
		}
		out.Outbound = &copyFacts
	}
	if f := use.Deserialization; f != nil {
		copyFacts := *f
		copyFacts.Controls = append([]analysis.DeserializationControl(nil), f.Controls...)
		for i := range copyFacts.Controls {
			copyFacts.Controls[i].Context = remap[f.Controls[i].Context]
		}
		copyFacts.Paths = append([]analysis.CommandPath(nil), f.Paths...)
		for i := range copyFacts.Paths {
			copyFacts.Paths[i].Controls = mapAll(f.Paths[i].Controls)
		}
		out.Deserialization = &copyFacts
	}
	if f := use.Code; f != nil {
		copyFacts := *f
		copyFacts.Paths = append([]analysis.CommandPath(nil), f.Paths...)
		for i := range copyFacts.Paths {
			copyFacts.Paths[i].Controls = mapAll(f.Paths[i].Controls)
		}
		out.Code = &copyFacts
	}
	if f := use.Pollution; f != nil {
		copyFacts := *f
		copyFacts.Paths = append([]analysis.CommandPath(nil), f.Paths...)
		for i := range copyFacts.Paths {
			copyFacts.Paths[i].Controls = mapAll(f.Paths[i].Controls)
		}
		out.Pollution = &copyFacts
	}
	if f := use.Redirect; f != nil {
		copyFacts := *f
		copyFacts.Paths = append([]analysis.CommandPath(nil), f.Paths...)
		for i := range copyFacts.Paths {
			copyFacts.Paths[i].Controls = mapAll(f.Paths[i].Controls)
		}
		out.Redirect = &copyFacts
	}
	gap := omissionGap(use.Sink.Span, omitted)
	if c := use.Completeness; c != nil {
		copyC := *c
		copyC.Evidence = map[string][]analysis.Evidence{}
		for role, items := range c.Evidence {
			var kept []analysis.Evidence
			for _, e := range items {
				if !dropped[keyOf(e)] {
					kept = append(kept, e)
				}
			}
			if len(kept) > 0 || len(items) == 0 {
				copyC.Evidence[role] = kept
			}
		}
		copyC.Coverage = append(append([]analysis.Gap{}, c.Coverage...), gap)
		out.Completeness = &copyC
	} else {
		out.Gaps = append(append([]analysis.Gap{}, use.Gaps...), gap)
	}
	return out
}

// omissionGap states what was omitted by count (D-4): items by kind, how many
// only repeat supplied text, the source bytes removed and one line range per
// file. The assessment and trace keep the full list.
func omissionGap(at analysis.Span, omitted []analysis.EvidenceOmission) analysis.Gap {
	kinds := map[string]int{}
	type fileRange struct{ first, last, n int }
	files := map[string]*fileRange{}
	total, lossless := 0, 0
	for _, o := range omitted {
		kinds[o.Kind]++
		f := files[o.Span.File]
		if f == nil {
			f = &fileRange{first: o.Span.StartLine, last: o.Span.EndLine}
			files[o.Span.File] = f
		}
		f.first, f.last, f.n = min(f.first, o.Span.StartLine), max(f.last, o.Span.EndLine), f.n+1
		if o.Lossless {
			lossless++
			continue
		}
		if o.Span.EndByte > o.Span.StartByte { // a line of names is no source
			total += o.Bytes
		}
	}
	names := make([]string, 0, len(kinds))
	for k := range kinds {
		names = append(names, fmt.Sprintf("%s x%d", k, kinds[k]))
	}
	sort.Strings(names)
	ranges := make([]string, 0, len(files))
	for file, f := range files {
		ranges = append(ranges, fmt.Sprintf("%s: %d-%d (%d)", file, f.first, f.last, f.n))
	}
	sort.Strings(ranges)
	return analysis.Gap{Kind: "evidence_omitted_for_size", At: at, Detail: fmt.Sprintf(
		"%d context evidence item(s) (%s) were left out so the request fits the %d-byte limit; %d of them only repeat source text still supplied in another item, and the others remove %d source bytes. None is dependency, control or required evidence; the scanner still holds them. Omitted by file, first-last line (items): %s. Do not treat omitted context as absent protection or absent risk.",
		len(omitted), strings.Join(names, ", "), requestLimit, lossless, total, strings.Join(ranges, ", "))}
}

// sectionSizes reports request bytes by section of the encoded evidence so an
// over-limit reason shows where the size is.
func sectionSizes(payload []byte) string {
	var outer map[string]json.RawMessage
	if json.Unmarshal(payload, &outer) != nil {
		return ""
	}
	var text string
	for _, field := range []string{"input", "state"} {
		if raw, ok := outer[field]; ok && json.Unmarshal(raw, &text) == nil {
			break
		}
	}
	var inner map[string]json.RawMessage
	if json.Unmarshal([]byte(text), &inner) != nil {
		return ""
	}
	var use map[string]json.RawMessage
	_ = json.Unmarshal(inner["use"], &use)
	type part struct {
		name string
		size int
	}
	var parts []part
	for k, v := range use {
		parts = append(parts, part{k, len(v)})
	}
	for k, v := range inner {
		if k != "use" {
			parts = append(parts, part{k, len(v)})
		}
	}
	sort.Slice(parts, func(i, j int) bool {
		if parts[i].size != parts[j].size {
			return parts[i].size > parts[j].size
		}
		return parts[i].name < parts[j].name
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, fmt.Sprintf("%s %d", p.name, p.size))
	}
	return strings.Join(out, ", ")
}

// Path-group requests (close-findings-gaps W4, D-14 to D-17). A record whose
// mandatory evidence exceeds the request limit is sent as several ordinary
// requests for the same claim. Each carries the dependency paths of one
// group, lossless for those paths, and names the withheld sibling paths. The
// group key is structural: the dispatch alternative of the dependency's
// source (its file), split by storage key only when a file group alone is
// over the limit.

// Every path group of a record is judged, and the aggregate digest of a
// record's groups covers all of them.

// pathGroupFamilies are the families whose policy combines path groups
// (D-17: XSS first).
var pathGroupFamilies = map[string]bool{"xss": true}

// pathGroup is one planned group: its key and record dependency indices.
type pathGroup struct {
	key  string
	deps []int
}

// planPathGroups returns the groups of an over-limit record in send order,
// or false when the record fits or its family does not combine groups.
func (c *Client) planPathGroups(use analysis.CandidateUse) ([]pathGroup, bool) {
	if !pathGroupFamilies[familyOf(use)] || len(use.Dependencies) < 2 {
		return nil, false
	}
	full, _, err := c.budgetedPayload(use)
	if err != nil || len(full) <= requestLimit {
		return nil, false
	}
	byFile := map[string][]int{}
	for i, d := range use.Dependencies {
		byFile[d.Source.Span.File] = append(byFile[d.Source.Span.File], i)
	}
	if len(byFile) < 2 {
		return nil, false
	}
	var groups []pathGroup
	for file, deps := range byFile {
		g := pathGroup{key: file, deps: deps}
		if c.groupFits(use, g) {
			groups = append(groups, g)
			continue
		}
		byKey := map[string][]int{}
		for _, i := range deps {
			byKey[use.Dependencies[i].StorageKey] = append(byKey[use.Dependencies[i].StorageKey], i)
		}
		if len(byKey) < 2 {
			groups = append(groups, g) // still over the limit; reported
			continue
		}
		for key, ds := range byKey {
			groups = append(groups, pathGroup{key: file + "|" + key, deps: ds})
		}
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].key < groups[j].key })
	groups = c.packPathGroups(use, groups)
	raw := func(g pathGroup) bool {
		for _, i := range g.deps {
			if xssPathProtection(use, i) == "raw" {
				return true
			}
		}
		return false
	}
	sort.SliceStable(groups, func(i, j int) bool {
		if ri, rj := raw(groups[i]), raw(groups[j]); ri != rj {
			return ri
		}
		return groups[i].key < groups[j].key
	})
	return groups, true
}

// packPathGroups merges whole structural groups into one request while the
// merged request still fits, in key order (first fit). A merged request
// carries every path of the groups it holds, so it stays lossless; packing
// only lowers the request count.
func (c *Client) packPathGroups(use analysis.CandidateUse, groups []pathGroup) []pathGroup {
	var bins []pathGroup
	for _, g := range groups {
		placed := false
		if c.groupFits(use, g) {
			for b := range bins {
				merged := pathGroup{key: bins[b].key + " + " + g.key, deps: append(append([]int{}, bins[b].deps...), g.deps...)}
				sort.Ints(merged.deps)
				if c.groupFits(use, merged) {
					bins[b], placed = merged, true
					break
				}
			}
		}
		if !placed {
			bins = append(bins, g)
		}
	}
	return bins
}

// xssPathProtection is dependency i's rendering protection.
func xssPathProtection(use analysis.CandidateUse, i int) string {
	if use.XSS == nil {
		return ""
	}
	for _, p := range use.XSS.Paths {
		if p.Dependency == i {
			return p.Protection
		}
	}
	return use.XSS.Protection
}

func (c *Client) groupFits(use analysis.CandidateUse, g pathGroup) bool {
	p, _, err := c.budgetedPayload(groupUse(use, g, nil))
	return err == nil && len(p) <= requestLimit
}

// groupUse projects a record onto one group's dependencies. The withheld
// siblings are named in a path_group_omitted coverage gap; dependency
// indices of path facts are remapped; blockers on withheld paths only and
// their input-source roles leave with them.
func groupUse(use analysis.CandidateUse, g pathGroup, all []pathGroup) analysis.CandidateUse {
	keep := map[int]int{}
	out := use
	out.Dependencies = nil
	for _, i := range g.deps {
		keep[i] = len(out.Dependencies)
		out.Dependencies = append(out.Dependencies, use.Dependencies[i])
	}
	// The notice counts withheld paths per source file (D-4); the plan
	// keeps which paths they are.
	withheld := 0
	byFile := map[string]int{}
	for i, d := range use.Dependencies {
		if _, ok := keep[i]; !ok {
			withheld++
			byFile[d.Source.Span.File]++
		}
	}
	files := make([]string, 0, len(byFile))
	for file, n := range byFile {
		files = append(files, fmt.Sprintf("%s (%d)", file, n))
	}
	sort.Strings(files)
	if use.XSS != nil {
		x := *use.XSS
		x.Paths = nil
		for _, p := range use.XSS.Paths {
			if j, ok := keep[p.Dependency]; ok {
				p.Dependency = j
				x.Paths = append(x.Paths, p)
			}
		}
		out.XSS = &x
	}
	if use.InputFacts != nil {
		f := *use.InputFacts
		f.Values = nil
		for _, v := range use.InputFacts.Values {
			if j, ok := keep[v.Dependency]; ok {
				v.Dependency = j
				f.Values = append(f.Values, v)
			}
		}
		out.InputFacts = &f
	}
	if use.StoredOrigin != nil {
		keys := map[string]bool{}
		for _, d := range out.Dependencies {
			keys[d.StorageKey] = true
		}
		so := *use.StoredOrigin
		so.Stores = nil
		for _, s := range use.StoredOrigin.Stores {
			if keys[s.Key] {
				so.Stores = append(so.Stores, s)
			}
		}
		out.StoredOrigin = &so
	}
	if use.Completeness != nil {
		c := *use.Completeness
		sources := map[analysis.Evidence]bool{}
		for _, d := range use.Dependencies {
			sources[d.Source] = true
		}
		kept := map[analysis.Evidence]bool{}
		for _, d := range out.Dependencies {
			kept[d.Source] = true
		}
		c.Evidence = map[string][]analysis.Evidence{}
		for role, items := range use.Completeness.Evidence {
			for _, e := range items {
				if role == "input_source" && sources[e] && !kept[e] {
					continue
				}
				c.Evidence[role] = append(c.Evidence[role], e)
			}
		}
		c.Blockers = nil
		for _, b := range use.Completeness.Blockers {
			onKept, onAny := false, false
			for i, d := range use.Dependencies {
				if overlapsDependency(b, d, use.Sink) && (b.At.File != use.Sink.Span.File || b.At.StartByte != use.Sink.Span.StartByte) {
					onAny = true
					if _, ok := keep[i]; ok {
						onKept = true
					}
				}
			}
			if onKept || !onAny {
				c.Blockers = append(c.Blockers, b)
			}
		}
		if c.Blockers == nil {
			c.Blockers = []analysis.Gap{}
		}
		c.Coverage = append(append([]analysis.Gap{}, use.Completeness.Coverage...), analysis.Gap{Kind: "path_group_omitted", At: use.Sink.Span, Detail: fmt.Sprintf(
			"This request carries path group %s (%d of the record's %d dependency paths). The other %d paths are withheld for size and judged in their own requests; withheld paths by source file: %s. Judge only the supplied paths; a withheld path is neither absent nor protected.",
			g.key, len(g.deps), len(use.Dependencies), withheld, strings.Join(files, ", "))})
		out.Completeness = &c
	}
	return out
}
