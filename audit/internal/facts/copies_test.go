package facts

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestInstalledCopies(t *testing.T) {
	project := flaggedProject("example", "1.0.0", "<=1.0.0")
	graph := Graph{Nodes: map[string]Node{
		"fixed": {Location: "fixed", Name: "example", Version: "2.0.0"},
	}, Edges: []Edge{{To: "fixed", Kind: "prod", Manifest: "package.json", Name: "example"}}}
	var oldPaths []model.Path
	for i := range 18 {
		location := fmt.Sprintf("locked/%02d", i)
		graph.Nodes[location] = Node{Location: location, Name: "example", Version: "1.0.0"}
		graph.Edges = append(graph.Edges, Edge{
			To: location, Kind: "prod", Manifest: location + "/package.json", Name: "example",
		})
		oldPaths = append(oldPaths, model.Path{Workspace: location, Chain: []string{"example"}})
	}
	project.Libraries[0].SetPaths(oldPaths)
	assessment := Assess(graph, project, "all", nil, fixtureMatch)
	if !assessment.Complete || assessment.Status != "computed" || len(assessment.Copies) != 19 ||
		len(assessment.Records) != 1 || !assessment.Records[0].Complete || assessment.Records[0].Affected != 18 {
		t.Fatalf("unexpected copy coverage: %+v", assessment)
	}
	if fixed := assessment.Copies[0]; fixed.Location != "fixed" || fixed.Status != "clear" || fixed.Record != nil {
		t.Fatalf("unexpected fixed copy: %+v", fixed)
	}
	if len(project.Libraries[0].Paths) != 5 {
		t.Fatal("assessment changed the primary findings path cap")
	}
}

func TestCopyEvidence(t *testing.T) {
	project := flaggedProject("example", "1.0.0", "1.0.0")
	bundled := true
	override := &Override{Source: "package.json", Selector: "example", Range: "1.0.0"}
	graph := Graph{Nodes: map[string]Node{
		"a":      {Name: "parent-a", Version: "1.0.0"},
		"b":      {Name: "parent-b", Version: "1.0.0"},
		"c":      {Name: "parent-c", Version: "1.0.0"},
		"z":      {Name: "parent-z", Version: "1.0.0"},
		"target": {Name: "example", Version: "1.0.0", Bundled: &bundled, BundleOwner: "b", Override: override},
	}, Edges: []Edge{
		{To: "a", Name: "parent-a", Kind: "prod", Manifest: "apps/a/package.json"},
		{To: "c", Name: "parent-c", Kind: "dev", Manifest: "apps/b/package.json"},
		{From: "a", To: "z", Name: "parent-z", Kind: "prod"},
		{From: "a", To: "b", Name: "parent-b", Kind: "prod"},
		{From: "b", To: "target", Name: "alias", Range: "npm:example@1.0.0", Kind: "prod"},
		{From: "c", To: "target", Name: "example", Kind: "optional"},
		{From: "z", To: "target", Name: "example", Range: "<=1.0.0", Kind: "prod"},
		{From: "target", To: "a", Name: "parent-a", Kind: "prod"},
	}}
	assessment := Assess(graph, project, "all", nil, fixtureMatch)
	if !assessment.Complete || len(assessment.Copies) != 1 {
		t.Fatalf("unexpected copy coverage: %+v", assessment)
	}
	copy := assessment.Copies[0]
	if copy.Status != "affected" || copy.Scope != "prod" || copy.Bundled == nil || !*copy.Bundled ||
		copy.BundleOwner != "b" || !reflect.DeepEqual(copy.Override, override) {
		t.Fatalf("unexpected copy: %+v", copy)
	}
	if len(copy.Paths) != 2 ||
		copy.Paths[0].Manifest != "apps/a/package.json" || !slices.Equal(copy.Paths[0].Locations, []string{"a", "b", "target"}) ||
		copy.Paths[1].Manifest != "apps/b/package.json" || !slices.Equal(copy.Paths[1].Locations, []string{"c", "target"}) {
		t.Errorf("unexpected display paths: %+v", copy.Paths)
	}
	edges := copy.Dependents
	if len(edges) != 3 || edges[0].From != "b" || edges[0].Pin == nil || !*edges[0].Pin ||
		edges[1].From != "c" || edges[1].Pin != nil || edges[1].Kind != "optional" ||
		edges[2].From != "z" || edges[2].Pin == nil || *edges[2].Pin {
		t.Errorf("unexpected edge projections: %+v", edges)
	}
	slices.Reverse(graph.Edges)
	if reordered := Assess(graph, project, "all", nil, fixtureMatch); !reflect.DeepEqual(reordered, assessment) {
		t.Errorf("edge ordering changed assessment: %+v", reordered)
	}
}

func TestCopyEvidenceLimits(t *testing.T) {
	project := flaggedProject("example", "1.0.0", "")
	graph := Graph{Nodes: map[string]Node{
		"exact":   {Name: "example", Version: "1.0.0"},
		"variant": {Name: "example", Version: "1.0.0"},
	}, Edges: []Edge{
		{To: "exact", Name: "example", Kind: "prod", Manifest: "packages/a/package.json"},
		{To: "variant", Name: "example", Kind: "prod", Manifest: "packages/b/package.json"},
	}}
	exact := map[string][]string{"exact": {"npm-advisory:101"}}
	assessment := Assess(graph, project, "all", exact, fixtureMatch)
	if assessment.Complete || len(assessment.Copies) != 2 || assessment.Copies[0].Status != "affected" ||
		assessment.Copies[1].Status != "unknown" || assessment.Copies[1].Reason != "advisory_range_unknown" ||
		len(assessment.Records) != 1 || assessment.Records[0].Affected != 1 || assessment.Records[0].Complete {
		t.Fatalf("unknown version range lost copy coverage detail: %+v", assessment)
	}
	project.Libraries[0].Advisories[0].Affected = "2.0.0"
	assessment = Assess(graph, project, "all", exact, fixtureMatch)
	if assessment.Complete || assessment.Copies[0].Status != "unknown" ||
		assessment.Copies[0].Reason != "advisory_conflict" || assessment.Copies[1].Status != "clear" {
		t.Errorf("known range conflict was not retained: %+v", assessment)
	}
}

func TestCopyCoverage(t *testing.T) {
	project := flaggedProject("example-alias", "1.0.0", "1.0.0")
	graph := Graph{Nodes: map[string]Node{
		"dev":   {Name: "example", Version: "1.0.0", Scope: "dev"},
		"known": {Name: "example", Version: "1.0.0", Scope: "prod"},
	}, Edges: []Edge{
		{To: "known", Name: "example-alias", Kind: "prod", Manifest: "package.json"},
		{To: "known", Name: "example", Kind: "prod", Manifest: "apps/uses/package.json"},
		{To: "dev", Name: "example", Kind: "dev", Manifest: "package.json"},
		{Kind: "dev", Name: "missing-dev", Reason: "missing_edge", Manifest: "package.json"},
	}}
	assessment := Assess(graph, project, "prod", nil, fixtureMatch)
	if !assessment.Complete || len(assessment.Records) != 1 || assessment.Records[0].Affected != 1 ||
		assessment.Records[0].Record.Name != "example-alias" || !assessment.Records[0].Complete ||
		len(assessment.Copies) != 2 || assessment.Copies[0].Reason != "out_of_scope" ||
		len(assessment.Copies[1].Paths) != 2 || assessment.Copies[1].Name != "example" {
		t.Fatalf("alias or scope inflated the proven count: %+v", assessment)
	}
	assessment = Assess(graph, project, "all", nil, fixtureMatch)
	if assessment.Complete || len(assessment.Records) != 1 || assessment.Records[0].Affected != 2 ||
		assessment.Records[0].Complete || !slices.Contains(assessment.Reasons, "missing_edge") {
		t.Errorf("reachable missing target did not downgrade coverage: %+v", assessment)
	}
	library := project.Libraries[0]
	library.Name = "example"
	project.Libraries = append(project.Libraries, library)
	assessment = Assess(graph, project, "prod", nil, fixtureMatch)
	if assessment.Complete || assessment.Copies[1].Reason != "ambiguous_record" ||
		assessment.Records[0].Affected != 0 || assessment.Records[1].Affected != 0 {
		t.Errorf("one location was attributed to ambiguous finding records: %+v", assessment)
	}
}

func TestRouteDisplayBound(t *testing.T) {
	graph := Graph{Nodes: map[string]Node{"target": {Name: "example", Version: "1.0.0"}}, Edges: []Edge{
		{To: "target", Name: "example", Kind: "prod", Manifest: "package.json"},
	}}
	index := indexGraph(graph)
	budget := 1
	if paths, complete := index.routes("target", &budget); complete || len(paths) != 0 {
		t.Errorf("bounded route display = %v, complete = %v", paths, complete)
	}
	if index.reachability().scopes["target"] != production {
		t.Error("display bound changed full-graph reachability")
	}
}

func TestCopyScopeWithUnresolvedProductionEdge(t *testing.T) {
	project := flaggedProject("example", "1.0.0", "1.0.0")
	graph := Graph{Nodes: map[string]Node{"target": {Name: "example", Version: "1.0.0"}}, Edges: []Edge{
		{Manifest: "package.json", To: "target", Name: "example", Kind: "dev"},
		{Manifest: "package.json", Name: "missing", Kind: "prod", Reason: "unresolved_dependency"},
	}}
	for _, scope := range []string{"prod", "dev"} {
		result := Assess(graph, project, scope, nil, fixtureMatch)
		if result.Complete || len(result.Copies) != 1 || result.Copies[0].Reason != "scope_unknown" ||
			result.Copies[0].Scope != "unknown" || result.Records[0].Affected != 0 {
			t.Errorf("%s assessment inferred scope from incomplete reachability: %+v", scope, result)
		}
	}
}

func flaggedProject(name, version, constraint string) model.Project {
	return model.Project{Dir: ".", Ecosystem: "npm", Status: "audited", Libraries: []model.Library{{
		Name: name, Version: version, Scope: "prod",
		Advisories: []model.Advisory{{IDs: []string{"tool-advisory", "npm-advisory:101"}, Affected: constraint}},
	}}}
}

func fixtureMatch(version, constraint string) (bool, bool) {
	if constraint == "" {
		return true, true
	}
	bound, inclusive := strings.CutPrefix(constraint, "<=")
	if !model.IsVersion(version) || !model.IsVersion(bound) {
		return false, false
	}
	order := model.CompareVersions(version, bound)
	return order == 0 || inclusive && order < 0, true
}

func TestMemberReach(t *testing.T) {
	project := flaggedProject("example", "1.0.0", "<=1.0.0")
	graph := Graph{
		WorkspaceMembers: []string{".", "a", "b", "lib", "lib2"},
		Nodes: map[string]Node{
			"lib": {Member: "lib"}, "lib2": {Member: "lib2"},
			"only-a":    {Name: "example", Version: "1.0.0"},
			"shared":    {Name: "example", Version: "1.0.0"},
			"test-only": {Name: "example", Version: "1.0.0"},
		},
		Edges: []Edge{
			{To: "only-a", Manifest: "a/package.json", Kind: "prod"},
			{To: "only-a", Manifest: "package.json", Kind: "prod"},
			{To: "lib", Manifest: "a/package.json", Kind: "dev"},
			{To: "lib", Manifest: "b/package.json", Kind: "optional"},
			{To: "shared", Manifest: "lib/package.json", Kind: "prod"},
			{To: "test-only", Manifest: "lib/package.json", Kind: "dev"},
			{From: "lib", To: "lib2", Kind: "prod"},
			{From: "lib2", To: "lib", Kind: "prod"},
			{From: "lib2", To: "shared", Kind: "prod"},
			{From: "lib", To: "test-only", Kind: "dev"},
		},
	}
	for i := range 30 {
		graph.Edges = append(graph.Edges, Edge{To: "shared", Manifest: "b/package.json", Kind: "prod", Name: fmt.Sprintf("via-%d", i)})
	}
	assessment := Assess(graph, project, "all", nil, fixtureMatch)
	expect := map[string][]MemberReach{
		"only-a":    {{".", "prod"}, {"a", "prod"}},
		"shared":    {{"a", "dev"}, {"b", "prod"}, {"lib", "prod"}},
		"test-only": {{"lib", "dev"}},
	}
	for _, c := range assessment.Copies {
		if !slices.Equal(c.Members, expect[c.Location]) {
			t.Errorf("%s members %v, want %v", c.Location, c.Members, expect[c.Location])
		}
	}
	if got := assessment.MemberClosures[1].Closure; !slices.Equal(got, []string{"a", "lib", "lib2"}) {
		t.Errorf("a's closure: %v", got)
	}
}
