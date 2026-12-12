package compare

import (
	"cmp"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

type located struct{ location, version string }

// movementRows reports package adds, removals, version and placement changes, root
// declaration changes and byte-only lock changes. It returns edge counts when both sides
// have complete edge evidence.
func (b *builder) movementRows() (added, removed int, known bool) {
	pp := b.pp
	bs, as := pp.Before, pp.After
	if bs.p.Graph == nil || as.p.Graph == nil {
		return 0, 0, false
	}
	bn, an := packagesByName(bs), packagesByName(as)
	names := map[string]bool{}
	for n := range bn {
		names[n] = true
	}
	for n := range an {
		names[n] = true
	}
	precision := PrecisionRecord
	if copyPrecision(bs.p) && copyPrecision(as.p) {
		precision = PrecisionCopy
	}
	moved := 0
	for _, name := range slices.Sorted(maps.Keys(names)) {
		before, after := bn[name], an[name]
		reasons := b.movementReasons(before, after, precision)
		if len(reasons) == 0 {
			continue
		}
		moved++
		b.packageMovementRow(name, before, after, reasons, precision)
	}
	b.declarationRows(precision)
	b.inputRows()
	if moved == 0 && bs.p.Lock != nil && as.p.Lock != nil && bs.p.Lock.SHA256 != as.p.Lock.SHA256 {
		b.d.movement.ByteOnlyChanges++
		b.d.addRow(pp, KindMovement, "lockfile", []string{"lock:" + bs.p.LockTarget}, Row{Precision: precision,
			Reasons: []string{ReasonByteOnlyChange}, Before: RowSide{Present: true, Value: bs.p.Lock.SHA256},
			After: RowSide{Present: true, Value: as.p.Lock.SHA256}, Refs: append(lockRefs(bs, "lockfile"), lockRefs(as, "lockfile")...)}, nil)
	}
	if !bs.p.EdgesAvailable || !as.p.EdgesAvailable {
		return 0, 0, false
	}
	added, removed = edgeDelta(bs, as)
	return added, removed, true
}

// packagesByName lists each named package's installed copies sorted by location.
func packagesByName(s *state) map[string][]located {
	out := map[string][]located{}
	for location, node := range s.p.Graph.Nodes {
		if node.Name == "" {
			continue
		}
		out[node.Name] = append(out[node.Name], located{location, node.Version})
	}
	for name := range out {
		slices.SortFunc(out[name], func(x, y located) int { return cmp.Compare(x.location, y.location) })
	}
	return out
}

// movementReasons names how one package's copies changed and counts the change in the movement summary.
func (b *builder) movementReasons(before, after []located, precision string) []string {
	m := &b.d.movement
	var reasons []string
	versions := func(list []located) []string {
		var v []string
		for _, l := range list {
			v = append(v, l.version)
		}
		return sortedUnique(v)
	}
	locations := func(list []located) []string {
		var v []string
		for _, l := range list {
			v = append(v, l.location)
		}
		return sortedUnique(v)
	}
	switch {
	case len(before) == 0:
		reasons = append(reasons, ReasonPackageAdded)
		m.PackagesAdded++
	case len(after) == 0:
		reasons = append(reasons, ReasonPackageRemoved)
		m.PackagesRemoved++
	default:
		if !slices.Equal(versions(before), versions(after)) {
			reasons = append(reasons, ReasonVersionChanged)
			m.VersionsChanged++
		}
		if !slices.Equal(locations(before), locations(after)) && precision == PrecisionCopy {
			reasons = append(reasons, ReasonPlacementMoved)
			m.PlacementsMoved++
		}
		if len(reasons) == 0 && !slices.Equal(before, after) {
			reasons = append(reasons, ReasonVersionChanged)
			m.VersionsChanged++
		}
	}
	return reasons
}

// packageMovementRow adds the movement row of one changed package.
func (b *builder) packageMovementRow(name string, before, after []located, reasons []string, precision string) {
	pp := b.pp
	bs, as := pp.Before, pp.After
	row := Row{Precision: precision, Reasons: reasons}
	meta := &rowMeta{}
	for _, l := range before {
		row.Before.Units = append(row.Before.Units, RowUnit{ID: "node:" + l.location, Location: l.location, Name: name, Version: l.version,
			Scope: bs.p.Graph.Nodes[l.location].Scope, Members: []string{}})
		meta.nodes[0] = append(meta.nodes[0], l.location)
	}
	for _, l := range after {
		row.After.Units = append(row.After.Units, RowUnit{ID: "node:" + l.location, Location: l.location, Name: name, Version: l.version,
			Scope: as.p.Graph.Nodes[l.location].Scope, Members: []string{}})
		meta.nodes[1] = append(meta.nodes[1], l.location)
	}
	row.Before.Present, row.After.Present = len(before) != 0, len(after) != 0
	row.Refs = append(lockRefs(bs, "package:"+name), lockRefs(as, "package:"+name)...)
	b.d.addRow(pp, KindMovement, name, []string{"package:" + name}, row, meta)
}

// edgeDelta counts dependency edges present only after and only before.
func edgeDelta(bs, as *state) (added, removed int) {
	edgeSet := func(s *state) map[string]bool {
		out := map[string]bool{}
		for _, e := range s.p.Graph.Edges {
			if e.From == "" {
				continue
			}
			from, to := s.p.Graph.Nodes[e.From], s.p.Graph.Nodes[e.To]
			out[from.Name+"@"+from.Version+">"+e.Name+">"+to.Name+"@"+to.Version] = true
		}
		return out
	}
	be, ae := edgeSet(bs), edgeSet(as)
	for e := range ae {
		if !be[e] {
			added++
		}
	}
	for e := range be {
		if !ae[e] {
			removed++
		}
	}
	return added, removed
}

// declarationRows reports manifest declarations added, removed or with a changed range.
func (b *builder) declarationRows(precision string) {
	decl := func(s *state) map[string]string {
		out := map[string]string{}
		for _, e := range s.p.Graph.Edges {
			if e.From == "" && e.Manifest != "" {
				out[e.Manifest+">"+e.Name+">"+e.Kind] = e.Range
			}
		}
		return out
	}
	bd, ad := decl(b.pp.Before), decl(b.pp.After)
	keys := map[string]bool{}
	for k := range bd {
		keys[k] = true
	}
	for k := range ad {
		keys[k] = true
	}
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		before, inB := bd[k]
		after, inA := ad[k]
		var reason string
		switch {
		case !inB:
			reason = ReasonDeclarationAdded
		case !inA:
			reason = ReasonDeclarationRemoved
		case before != after:
			reason = ReasonRangeChanged
		default:
			continue
		}
		b.d.movement.InputsChanged++
		manifest, _, _ := strings.Cut(k, ">")
		meta := &rowMeta{owner: path.Dir(manifest), ownerDev: strings.HasSuffix(k, ">dev"), owned: true}
		b.d.addRow(b.pp, KindMovement, "declaration:"+k, []string{"declaration:" + k}, Row{Precision: precision, Reasons: []string{reason},
			Before: RowSide{Present: inB, Value: before}, After: RowSide{Present: inA, Value: after}}, meta)
	}
}

// inputRows reports captured input files that differ between two captures.
func (b *builder) inputRows() {
	inputs := func(s *Side) map[string]ObservedInput {
		out := map[string]ObservedInput{}
		if s.Capture == nil {
			return nil
		}
		for _, p := range s.Capture.Observed.Projects {
			if p.Dir != b.pp.Dir || p.Ecosystem != b.pp.Ecosystem {
				continue
			}
			for _, in := range p.Inputs {
				out[in.Path+"|"+in.Role] = in
			}
		}
		return out
	}
	bi, ai := inputs(b.d.Pair.Before), inputs(b.d.Pair.After)
	if bi == nil || ai == nil {
		return
	}
	keys := map[string]bool{}
	for k := range bi {
		keys[k] = true
	}
	for k := range ai {
		keys[k] = true
	}
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		x, inB := bi[k]
		y, inA := ai[k]
		if inB && inA && x.State == y.State && x.SHA256 == y.SHA256 {
			continue
		}
		reason := ReasonInputChanged
		if !inB || x.State == "absent" {
			reason = ReasonInputAdded
		} else if !inA || y.State == "absent" {
			reason = ReasonInputRemoved
		}
		b.d.movement.InputsChanged++
		var meta *rowMeta
		if name, role, _ := strings.Cut(k, "|"); role == "root_manifest" || role == "member_manifest" {
			meta = &rowMeta{owner: path.Dir(name), owned: true}
		}
		b.d.addRow(b.pp, KindMovement, "input:"+k, []string{"input:" + k}, Row{Precision: PrecisionInconclusive, Reasons: []string{reason},
			Before: RowSide{Present: inB, Value: x.SHA256}, After: RowSide{Present: inA, Value: y.SHA256}}, meta)
	}
}

func lockRefs(s *state, key string) []Ref {
	if s.p.Lock == nil {
		return nil
	}
	return []Ref{{Side: s.label, File: s.p.Lock.Path, SHA256: s.p.Lock.SHA256, Key: key}}
}

func findingRefs(s *state, u *unit) []Ref {
	var refs []Ref
	if u.record != nil && s.p.Findings.Path != "" {
		refs = append(refs, Ref{Side: s.label, File: s.p.Findings.Path, SHA256: s.p.Findings.SHA256,
			Key: fmt.Sprintf("projects/%s/libraries/%s@%s", ProjectKey(s.p.Dir, s.p.Ecosystem), u.name, u.version)})
	}
	if u.precision == PrecisionCopy {
		refs = append(refs, lockRefs(s, "location:"+u.location)...)
	}
	return refs
}
