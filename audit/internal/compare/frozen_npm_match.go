package compare

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

// Match emits one deterministic npm audit v2 report from the frozen predicates and
// exact installed locations. Both scopes require evidence for the entire graph.
func (c *FrozenNPMCatalog) Match(lock []byte, members []string, scope string) ([]byte, error) {
	if c == nil || c.packages == nil || scope != "all" && scope != "prod" {
		return nil, errors.New("invalid frozen matcher inputs")
	}
	if len(members) == 0 {
		members = []string{"."}
	}
	if !slices.Contains(members, ".") {
		return nil, errors.New("missing frozen npm root manifest coverage")
	}
	copies, err := frozenCopies(lock, members)
	if err != nil {
		return nil, err
	}
	type hit struct {
		nodes  []string
		via    map[int]frozenAdvisory
		direct bool
	}
	hits := map[string]*hit{}
	predicateBudget := 1_000_000
	for _, copy := range copies {
		p, ok := c.packages[copy.Name]
		if !ok {
			return nil, fmt.Errorf("missing frozen package coverage: %s", copy.Name)
		}
		if p.Coverage == "listed_versions" {
			if _, ok := slices.BinarySearch(p.Versions, copy.Version); !ok {
				return nil, fmt.Errorf("unobserved frozen version: %s@%s", copy.Name, copy.Version)
			}
		}
		predicateBudget -= len(p.Advisories)
		if predicateBudget < 0 {
			return nil, errors.New("frozen npm predicate budget exhausted")
		}
		for _, ad := range p.Advisories {
			matched, known := npm.MatchRange(copy.Version, ad.Range)
			if !known {
				return nil, errors.New("unsupported frozen npm predicate")
			}
			if !matched || scope == "prod" && copy.Scope != "prod" {
				continue
			}
			h := hits[copy.Name]
			if h == nil {
				h = &hit{via: map[int]frozenAdvisory{}}
				hits[copy.Name] = h
			}
			if len(h.nodes) == 0 || h.nodes[len(h.nodes)-1] != copy.Location {
				h.nodes = append(h.nodes, copy.Location)
			}
			h.via[ad.Source] = ad
			h.direct = h.direct || slices.ContainsFunc(copy.Dependents, func(e facts.Edge) bool { return e.Manifest != "" && (scope != "prod" || e.Kind != "dev") })
		}
	}
	vulns := map[string]any{}
	counts := map[string]int{"total": len(hits)}
	for name, h := range hits {
		var ranges []string
		var via []frozenAdvisory
		severity := "info"
		for _, id := range slices.Sorted(maps.Keys(h.via)) {
			ad := h.via[id]
			via = append(via, ad)
			ranges = append(ranges, ad.Range)
			if model.SeverityRank(ad.Severity) > model.SeverityRank(severity) {
				severity = ad.Severity
			}
		}
		counts[severity]++
		vulns[name] = map[string]any{"name": name, "severity": severity, "isDirect": h.direct, "nodes": h.nodes, "via": via, "range": strings.Join(ranges, " || "), "effects": []string{}, "fixAvailable": false}
	}
	report, err := json.Marshal(map[string]any{"auditReportVersion": 2, "vulnerabilities": vulns, "metadata": map[string]any{"vulnerabilities": counts}})
	if err != nil {
		return nil, err
	}
	if _, limits, err := npm.Read(report, lock, members, scope == "prod"); err != nil || len(limits) > 0 {
		return nil, errors.New("frozen npm report could not be reconciled to the lock graph")
	}
	return report, nil
}

// Check every raw package key because a permissive inventory reader may skip a malformed
// entry. Workspace links must point to an identified member; registry sources must be explicit.
func frozenCopies(lock []byte, members []string) ([]facts.Located, error) {
	if len(lock) > 64<<20 || !json.Valid(lock) || RejectDuplicateKeys(lock) != nil {
		return nil, errors.New("ambiguous or invalid frozen npm lock")
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(lock, &doc); err != nil || !frozenLockFields(doc, []string{"lockfileVersion", "packages"}) {
		return nil, errors.New("ambiguous frozen npm lock envelope")
	}
	var packages map[string]map[string]json.RawMessage
	if err := json.Unmarshal(doc["packages"], &packages); err != nil {
		return nil, errors.New("unproven frozen npm package table")
	}
	graph, err := npm.CopyGraph(lock, members)
	if err != nil {
		return nil, fmt.Errorf("unproven frozen npm graph: %w", err)
	}
	names := map[string]bool{}
	for _, location := range slices.Sorted(maps.Keys(packages)) {
		fields := packages[location]
		if fields == nil || !frozenLockFields(fields, frozenInstallFields) {
			return nil, errors.New("ambiguous frozen npm package fields")
		}
		var resolved string
		var link bool
		if v := fields["resolved"]; v != nil && json.Unmarshal(v, &resolved) != nil {
			return nil, errors.New("invalid frozen npm package origin")
		}
		if v := fields["link"]; v != nil && json.Unmarshal(v, &link) != nil {
			return nil, errors.New("invalid frozen npm link")
		}
		if location == "" {
			if link {
				return nil, errors.New("unproven frozen npm root link")
			}
			continue
		}
		node, found := graph.Nodes[location]
		_, installedName, installed := strings.Cut("/"+location, "/node_modules/")
		if i := strings.LastIndex(installedName, "/node_modules/"); i >= 0 {
			installedName = installedName[i+len("/node_modules/"):]
		}
		if link {
			if path.Clean(location) != location || path.IsAbs(location) || strings.HasPrefix(location, "../") || strings.ContainsAny(location, "\\:") || strings.IndexFunc(location, unicode.IsControl) >= 0 {
				return nil, errors.New("invalid frozen npm link location")
			}
			target := graph.Nodes[resolved]
			if !installed || !slices.Contains(members, resolved) || target.Member == "" || target.Name != installedName {
				return nil, errors.New("unproven frozen workspace link or alias")
			}
			continue
		}
		if !found {
			return nil, errors.New("unproven frozen npm lock location")
		}
		if !installed && slices.Contains(members, location) && node.Member == location {
			continue
		}
		if !installed || node.Name != installedName || !node.Public || !model.IsPublicNPMTarball(node.Name, node.Version, resolved) {
			return nil, errors.New("unproven frozen npm package source or alias")
		}
		names[node.Name] = true
	}
	for _, e := range graph.Edges {
		if strings.HasPrefix(e.Range, "npm:") {
			return nil, errors.New("unsupported frozen npm dependency alias")
		}
		if e.Reason != "" && e.ExcludedBy == "" {
			return nil, fmt.Errorf("unproven frozen npm dependency graph: %s", e.Reason)
		}
		if e.To != "" && e.ExcludedBy == "" {
			matched, known := npm.MatchRange(graph.Nodes[e.To].Version, e.Range)
			if !known || !matched {
				return nil, errors.New("frozen npm resolved version violates its declared selector")
			}
		}
	}
	located := facts.Locate(graph, ".", "npm", names)
	if len(located.Gaps) > 0 || !located.RoutesComplete || located.MemberReason != "" {
		return nil, errors.New("incomplete frozen npm graph")
	}
	inventory, err := npm.Inventory(lock, members, "all")
	if err != nil {
		return nil, err
	}
	versions := map[facts.RecordKey]bool{}
	for _, p := range inventory {
		versions[facts.RecordKey{Name: p.Name, Version: p.Version}] = p.Public
	}
	copies := make([]facts.Located, 0, len(located.Copies))
	for _, c := range located.Copies {
		n := graph.Nodes[c.Location]
		if n.Member != "" {
			continue
		}
		if c.AnchorFallback {
			return nil, errors.New("ambiguous frozen npm copy lineage")
		}
		if !versions[facts.RecordKey{Name: c.Name, Version: c.Version}] || c.Scope != n.Scope || c.Scope == "unknown" || len(c.Members) == 0 {
			return nil, errors.New("unproven frozen npm inventory or scope")
		}
		copies = append(copies, c)
	}
	return copies, nil
}

var frozenInstallFields = []string{"name", "version", "resolved", "link", "dev", "extraneous", "inBundle", "os", "cpu", "dependencies", "devDependencies", "optionalDependencies", "peerDependencies", "peerDependenciesMeta"}

// ValidateFrozenNPMDeclarations proves the lock describes the dependencies in
// each current root and workspace manifest. Match separately verifies each edge
// resolves within its declared selector.
func ValidateFrozenNPMDeclarations(lock []byte, manifests map[string][]byte) error {
	var body struct {
		Packages map[string]map[string]json.RawMessage `json:"packages"`
	}
	if json.Unmarshal(lock, &body) != nil {
		return errors.New("unreadable npm declaration inventory")
	}
	sections := []string{"dependencies", "devDependencies", "optionalDependencies", "peerDependencies", "peerDependenciesMeta"}
	for _, member := range slices.Sorted(maps.Keys(manifests)) {
		location := member
		if member == "." {
			location = ""
		}
		var manifest map[string]json.RawMessage
		data := manifests[member]
		locked := body.Packages[location]
		if RejectDuplicateKeys(data) != nil || json.Unmarshal(data, &manifest) != nil ||
			manifest == nil || locked == nil || !frozenLockFields(manifest, append(slices.Clone(sections), "overrides")) {
			return errors.New("unproven npm workspace declaration")
		}
		overrides, valid := frozenDeclarationSection(manifest["overrides"])
		if !valid || len(overrides) != 0 {
			return errors.New("unsupported npm overrides in frozen inventory")
		}
		for _, section := range sections {
			current, ok := frozenDeclarationSection(manifest[section])
			saved, valid := frozenDeclarationSection(locked[section])
			if !ok || !valid || !maps.EqualFunc(current, saved, func(a, b json.RawMessage) bool {
				return sameFrozenJSON(a, b)
			}) {
				return fmt.Errorf("npm manifest and lock disagree on %s", section)
			}
		}
	}
	return nil
}

func frozenDeclarationSection(data json.RawMessage) (fields map[string]json.RawMessage, valid bool) {
	if data == nil {
		return nil, true
	}
	err := json.Unmarshal(data, &fields)
	return fields, err == nil && fields != nil
}

// npm lock readers use Go's case-insensitive struct decoding. Reject fields whose
// spelling could shadow an inventory-bearing field, including an explicit null.
func frozenLockFields(fields map[string]json.RawMessage, known []string) bool {
	for key, v := range fields {
		for _, name := range known {
			if strings.EqualFold(key, name) && (key != name || string(v) == "null") {
				return false
			}
		}
	}
	return true
}
