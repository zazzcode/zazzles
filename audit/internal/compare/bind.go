package compare

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// InputError is a side that cannot be compared at all: duplicate or unsafe project keys. The
// CLI exits 3.
type InputError struct {
	Code    string
	Message string
}

func (e *InputError) Error() string { return e.Code + ": " + e.Message }

// Pair is two bound sides, their paired projects and the resolved objective.
type Pair struct {
	Before, After *Side
	Objective     *Objective
	// ObjectiveCanonical is the canonical objective, or WholeScope when descriptive.
	ObjectiveCanonical []byte
	ObjectiveID        string
	Binding            Binding
	// Frozen is true when both sides prove the same content-addressed feed snapshot.
	Frozen   bool
	Projects []*ProjectPair
	// Targets maps each bounded target key to its resolved baseline unit key.
	Targets map[string]string
}

// ProjectPair is one project joined across the sides; Before or After is nil when absent.
type ProjectPair struct {
	Key            string
	Dir, Ecosystem string
	Before, After  *state
	Reasons        []string
	// Requested holds the objective's members for this project; nil when not requested.
	Requested []string
}

type memberReach = facts.MemberReach

// state is one side of a project pair with its located units.
type state struct {
	side    *Side
	label   string
	p       *Project
	inv     *facts.Inventory
	units   []*unit
	records map[string]*Record
	// versions maps each package name to its sorted locked versions from the full inventory;
	// nil without an inventory.
	versions map[string][]string
	complete bool
}

// unit is one installed copy, or one record when the project has record precision.
type unit struct {
	key       string
	precision string
	name      string
	version   string
	scope     string
	location  string
	anchor    string
	fallback  bool
	parents   []string
	peers     string
	bundled   bool
	members   []facts.MemberReach
	affected  map[string]bool
	unknown   bool
	record    *Record
}

// Bind pairs the projects of two validated sides and resolves an optional objective against
// the baseline. It reads no file.
func Bind(before, after *Side, objective *Objective, canonical []byte) (*Pair, error) {
	pair := &Pair{Before: before, After: after, Objective: objective, Targets: map[string]string{}}
	pair.Binding = binding(before, after)
	pair.Frozen = frozen(before, after)
	if objective == nil {
		pair.ObjectiveCanonical = []byte(WholeScope)
	} else {
		pair.ObjectiveCanonical = canonical
	}
	pair.ObjectiveID = ObjectiveID(pair.ObjectiveCanonical)
	beforeProjects, err := indexProjects(before)
	if err != nil {
		return nil, err
	}
	afterProjects, err := indexProjects(after)
	if err != nil {
		return nil, err
	}
	keys := map[string]bool{}
	for k := range beforeProjects {
		keys[k] = true
	}
	for k := range afterProjects {
		keys[k] = true
	}
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		b, a := beforeProjects[key], afterProjects[key]
		pp := &ProjectPair{Key: key}
		if b != nil {
			pp.Dir, pp.Ecosystem = b.Dir, b.Ecosystem
		} else {
			pp.Dir, pp.Ecosystem = a.Dir, a.Ecosystem
		}
		names := advisoryNames(b, a)
		if b != nil {
			pp.Before = newState(before, "before", b, names)
		} else {
			pp.Reasons = append(pp.Reasons, ReasonProjectAbsentBefore)
		}
		if a != nil {
			pp.After = newState(after, "after", a, names)
		} else {
			pp.Reasons = append(pp.Reasons, ReasonProjectAbsentAfter)
		}
		if b != nil && a != nil && b.LockTarget != a.LockTarget {
			pp.Reasons = append(pp.Reasons, ReasonLockRoleChanged)
		}
		pair.Projects = append(pair.Projects, pp)
	}
	if objective != nil {
		if err := resolveObjective(pair, objective); err != nil {
			return nil, err
		}
	}
	return pair, nil
}

func binding(before, after *Side) Binding {
	b := Binding{Status: BindingBound, Reasons: []string{}, BeforeProvenance: before.Provenance, AfterProvenance: after.Provenance,
		BeforeDowngrades: sortedUnique(before.Downgrades), AfterDowngrades: sortedUnique(after.Downgrades)}
	switch {
	case before.Capture == nil && after.Capture == nil:
		b.Status, b.Reasons = BindingUnbound, []string{ReasonCaptureAbsentAfter, ReasonCaptureAbsentBefore}
	case before.Capture == nil:
		b.Status, b.Reasons = BindingUnbound, []string{ReasonCaptureAbsentBefore}
	case after.Capture == nil:
		b.Status, b.Reasons = BindingUnbound, []string{ReasonCaptureAbsentAfter}
	case before.Capture.Declared.Lineage != after.Capture.Declared.Lineage:
		b.Status, b.Reasons = BindingConflict, []string{ReasonLineageConflict}
	default:
		if before.Capture.Declared.BaselineRevision != after.Capture.Declared.BaselineRevision {
			b.Reasons = append(b.Reasons, ReasonBaselineRevisionDiffers)
		}
		for _, side := range []*Side{before, after} {
			if !side.Capture.Observed.InputsStable {
				b.Reasons = append(b.Reasons, ReasonInputsChangedPrefix+sideLabel(side, before))
			}
			observed := map[string]bool{}
			for _, p := range side.Projects {
				observed[p.Dir] = true
			}
			for _, root := range side.Capture.Declared.ProjectRoots {
				if !observed[root] {
					b.Reasons = append(b.Reasons, ReasonRootUnobservedPrefix+sideLabel(side, before)+":"+root)
				}
			}
		}
		if len(b.Reasons) != 0 {
			b.Status = BindingBoundWithReasons
		}
	}
	if before.Provenance == ProvenanceFiles || after.Provenance == ProvenanceFiles {
		b.Reasons = append(b.Reasons, ReasonWeakProvenance)
	}
	b.Reasons = sortedUnique(b.Reasons)
	return b
}

func sideLabel(side, before *Side) string {
	if side == before {
		return "before"
	}
	return "after"
}

// frozen reports whether both captures name the same feed fixture digest, Audit observed that
// digest itself from the fixture bytes on each side, and every detector pass of every audited
// project on each side is linked to it by a receipt whose response digest is the saved pass
// output. Supplied text alone never verifies a feed.
func frozen(before, after *Side) bool {
	for _, side := range []*Side{before, after} {
		if side.Capture == nil || side.Capture.Declared.EvidenceOrigin.FeedFixtureSHA == "" ||
			side.Capture.Observed.FeedFixtureSHA256 != side.Capture.Declared.EvidenceOrigin.FeedFixtureSHA {
			return false
		}
	}
	digest := before.Capture.Declared.EvidenceOrigin.FeedFixtureSHA
	if after.Capture.Declared.EvidenceOrigin.FeedFixtureSHA != digest {
		return false
	}
	for _, side := range []*Side{before, after} {
		receipts := map[string]bool{}
		for _, r := range side.Capture.Declared.EvidenceOrigin.Receipts {
			if r.FixtureSHA256 != digest {
				return false
			}
			receipts[r.ResponseSHA256] = true
		}
		passes := 0
		for _, p := range side.Projects {
			for _, pass := range p.Passes {
				if pass.Reason != "" {
					continue
				}
				passes++
				if !receipts[pass.SHA256] {
					return false
				}
			}
		}
		if passes == 0 {
			return false
		}
	}
	return true
}

func indexProjects(side *Side) (map[string]*Project, error) {
	out := map[string]*Project{}
	for i := range side.Projects {
		p := &side.Projects[i]
		if !safeRelative(p.Dir) || p.Ecosystem == "" {
			return nil, &InputError{Code: "unsafe_project", Message: fmt.Sprintf("project directory %q is not safe", p.Dir)}
		}
		key := ProjectKey(p.Dir, p.Ecosystem)
		if out[key] != nil {
			return nil, &InputError{Code: "duplicate_project", Message: "project " + key + " appears twice in one bundle"}
		}
		out[key] = p
	}
	return out, nil
}

func advisoryNames(projects ...*Project) map[string]bool {
	names := map[string]bool{}
	for _, p := range projects {
		if p == nil {
			continue
		}
		for _, r := range p.Records {
			if len(r.Advisories) != 0 {
				names[r.Name] = true
			}
		}
	}
	return names
}

// copyPrecision reports whether a project's units are installed copies: a Node project with a
// saved graph, whatever its manager.
func copyPrecision(p *Project) bool {
	return model.NodeEcosystem(p.Ecosystem) && p.Graph != nil
}

func newState(side *Side, label string, p *Project, names map[string]bool) *state {
	s := &state{side: side, label: label, p: p, records: map[string]*Record{}}
	for i := range p.Records {
		r := &p.Records[i]
		s.records[r.Name+"@"+r.Version] = r
	}
	if p.Graph != nil {
		inv := facts.Locate(*p.Graph, p.Dir, p.Ecosystem, names)
		s.inv = &inv
		s.versions = map[string][]string{}
		for _, node := range p.Graph.Nodes {
			if node.Name != "" {
				s.versions[node.Name] = append(s.versions[node.Name], node.Version)
			}
		}
		for name, versions := range toolOnlyVersions(p) {
			// A release that the tool left out keeps its place: it decides the row as not audited.
			if !slices.ContainsFunc(s.versions[name], func(v string) bool { return slices.Contains(p.Unaudited, name+" "+v) }) {
				s.versions[name] = append(s.versions[name], versions...)
			}
		}
		for name, versions := range s.versions {
			s.versions[name] = sortedUnique(versions)
		}
		// A flat pin list is a complete inventory without edges: its directness gap limits
		// edge claims, not whether a package is installed.
		gaps := slices.DeleteFunc(slices.Clone(inv.Gaps), func(g string) bool { return g == ReasonFlatDirectnessUnknown })
		s.complete = p.GraphReason == "" && len(gaps) == 0 && inv.RoutesComplete
	}
	if copyPrecision(p) {
		for _, c := range s.inv.Copies {
			u := &unit{key: "copy:" + c.ID, precision: PrecisionCopy, name: c.Name, version: c.Version, scope: c.Scope,
				location: c.Location, anchor: c.Anchor, fallback: c.AnchorFallback, parents: c.Parents,
				peers: peerContext(p.Ecosystem, c.Location), bundled: c.Bundled != nil && *c.Bundled, members: c.Members,
				affected: map[string]bool{}}
			u.record = s.records[c.Name+"@"+c.Version]
			s.units = append(s.units, u)
		}
		return s
	}
	for i := range p.Records {
		r := &p.Records[i]
		if len(r.Advisories) == 0 {
			continue
		}
		u := &unit{key: "record:" + r.Name + "@" + r.Version, precision: PrecisionRecord, name: r.Name, version: r.Version,
			scope: r.Scope, record: r, affected: map[string]bool{}, members: []facts.MemberReach{{Dir: ".", Scope: r.Scope}}}
		s.units = append(s.units, u)
	}
	slices.SortFunc(s.units, func(a, b *unit) int { return cmp.Compare(a.key, b.key) })
	return s
}

// peerContext is the sorted set of peer package names in a pnpm location's suffix.
func peerContext(ecosystem, location string) string {
	if ecosystem != "pnpm" {
		return ""
	}
	var names []string
	for _, part := range strings.Split(location, "(")[1:] {
		part = strings.TrimSuffix(strings.TrimRight(part, ")"), ")")
		if i := strings.LastIndex(part, "@"); i > 0 {
			part = part[:i]
		}
		names = append(names, part)
	}
	return strings.Join(sortedUnique(names), ",")
}

func resolveObjective(pair *Pair, o *Objective) error {
	if o.BeforeID != pair.Before.ID {
		return objectiveError("objective_wrong_baseline", "before_id %s does not name the before bundle %s", o.BeforeID, pair.Before.ID)
	}
	byKey := map[string]*ProjectPair{}
	for _, pp := range pair.Projects {
		byKey[pp.Key] = pp
	}
	for _, op := range o.Projects {
		key := ProjectKey(op.Dir, op.Ecosystem)
		pp := byKey[key]
		if pp == nil || pp.Before == nil {
			return objectiveError("objective_unknown_project", "project %s is not in the baseline", key)
		}
		owned := map[string]bool{}
		for _, m := range pp.Before.p.Members {
			owned[m] = true
		}
		if len(pp.Before.p.Members) == 0 {
			owned["."] = true
		}
		for _, m := range op.Members {
			if !owned[m] {
				return objectiveError("objective_member", "member %s is not owned by project %s", m, key)
			}
		}
		pp.Requested = op.Members
	}
	for _, t := range o.Targets {
		pp := byKey[ProjectKey(t.Dir, t.Ecosystem)]
		var found *unit
		for _, u := range pp.Before.units {
			if t.Unit == "copy" && u.precision == PrecisionCopy && u.key == "copy:"+t.ID ||
				t.Unit == "record" && u.precision == PrecisionRecord && u.key == "record:"+t.ID {
				found = u
			}
		}
		if found == nil {
			return objectiveError("objective_unknown_key", "target %s names no %s unit of the baseline", t.Key(), t.Unit)
		}
		if found.record == nil || !recordHasAdvisory(found.record, t.Ecosystem, t.Advisory) {
			return objectiveError("objective_unknown_key", "target %s: advisory %s does not affect that baseline unit", t.Key(), t.Advisory)
		}
		pair.Targets[t.Key()] = found.key
	}
	return nil
}

func recordHasAdvisory(r *Record, ecosystem, advisory string) bool {
	for _, a := range r.Advisories {
		if namesAdvisory(a.IDs, ecosystem, r.Name, advisory) {
			return true
		}
	}
	return false
}

// namesAdvisory reports whether a target advisory names one of ids, either as a bare advisory ID or
// as the qualified key that detail rows publish (ID@ecosystem/package).
func namesAdvisory(ids []string, ecosystem, pkg, advisory string) bool {
	for _, id := range ids {
		if advisory == id || advisory == advisoryKey(ecosystem, pkg, id) {
			return true
		}
	}
	return false
}
