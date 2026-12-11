package compare

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// node and edge describe a synthetic lock graph compactly.
type node struct{ loc, name, version string }
type edge struct{ from, name, to string }

// graphOf builds a graph: an edge with an empty from is a root declaration of package.json
// (or of member/package.json when written member:name).
func graphOf(nodes []node, edges []edge, members ...string) *facts.Graph {
	g := &facts.Graph{Nodes: map[string]facts.Node{}, WorkspaceMembers: members}
	for _, n := range nodes {
		g.Nodes[n.loc] = facts.Node{Location: n.loc, Name: n.name, Version: n.version, Ecosystem: "npm", Scope: "prod", Public: true}
	}
	for _, e := range edges {
		fe := facts.Edge{From: e.from, To: e.to, Name: e.name, Kind: "prod", Range: "*"}
		if e.from == "" {
			fe.Manifest = "package.json"
			if dir, name, ok := strings.Cut(e.name, ":"); ok {
				fe.Manifest, fe.Name = dir+"/package.json", name
			}
		}
		g.Edges = append(g.Edges, fe)
	}
	return g
}

func adv(id, severity, affected string) Advisory {
	return Advisory{IDs: []string{id}, Severity: severity, Affected: affected, Source: "npm"}
}

func rec(name, version string, advisories ...Advisory) Record {
	return Record{Name: name, Version: version, Scope: "prod", Advisories: advisories}
}

func npmProject(g *facts.Graph, records ...Record) Project {
	members := g.WorkspaceMembers
	if len(members) == 0 {
		members = []string{"."}
	}
	return Project{Dir: ".", Ecosystem: "npm", Status: "audited", Members: members, Tool: "npm", ToolVersion: "12.2.0",
		Lock: &Evidence{Path: "raw/projects/0/package-lock.json", SHA256: strings.Repeat("a", 64)}, LockTarget: "package-lock.json",
		Passes:     []Pass{{Scope: "all", Exit: 1, SHA256: strings.Repeat("b", 64)}, {Scope: "prod", Exit: 1, SHA256: strings.Repeat("c", 64)}},
		ReleaseAge: `{"declared":{}}`, Graph: g, EdgesAvailable: true, Records: records,
		Findings: Evidence{Path: "findings.json", SHA256: strings.Repeat("d", 64)}}
}

func sideOf(name string, projects ...Project) *Side {
	s := &Side{Provenance: ProvenanceManifest, Scope: "all", Evaluator: 10, Projects: projects, RunSHA256: Sum([]byte(name))}
	for _, p := range projects {
		s.Evidence = append(s.Evidence, Evidence{Path: "lock/" + p.Dir, SHA256: Sum([]byte(name + p.Dir))})
	}
	s.ID = SideID(s.Provenance, s.RunSHA256, s.Evidence)
	return s
}

// bound gives both sides captures of one lineage so that binding is proved.
func bound(before, after *Side) {
	for _, s := range []*Side{before, after} {
		s.Capture = &Capture{Schema: ContextSchema, Kind: "capture", Declared: Context{Lineage: "lineage-1", BaselineRevision: "rev-1",
			ProjectRoots: []string{"."}}, Observed: Observed{InputsStable: true}}
	}
}

// freeze makes both captures name one fixture and links every pass by a receipt.
func freeze(sides ...*Side) {
	fixture := strings.Repeat("f", 64)
	for _, s := range sides {
		s.Capture.Declared.EvidenceOrigin = ContextOrigin{Class: "frozen_fixture", FeedFixture: "feed-1", FeedFixtureSHA: fixture}
		s.Capture.Observed.FeedFixtureSHA256 = fixture
		for _, p := range s.Projects {
			for _, pass := range p.Passes {
				s.Capture.Declared.EvidenceOrigin.Receipts = append(s.Capture.Declared.EvidenceOrigin.Receipts,
					ContextReceipt{RequestSHA256: strings.Repeat("e", 64), ResponseSHA256: pass.SHA256, FixtureSHA256: fixture})
			}
		}
	}
}

func run(t *testing.T, before, after *Side, objective *Objective) *Result {
	t.Helper()
	var canonical []byte
	if objective != nil {
		data, _ := json.Marshal(objective)
		o, c, err := ParseObjective(data)
		if err != nil {
			t.Fatal(err)
		}
		objective, canonical = &o, c
	}
	pair, err := Bind(before, after, objective, canonical)
	if err != nil {
		t.Fatal(err)
	}
	d, err := Compare(pair)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Render(d)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// advisoryRows lists the advisory rows of a subject as "outcome/precision/basis" strings.
func advisoryRows(res *Result, subject string) []string {
	var out []string
	for _, r := range res.Rows {
		if r.Kind == KindAdvisory && (subject == "" || r.Subject == subject) {
			out = append(out, r.Outcome+"/"+r.Precision+"/"+r.MatchBasis)
		}
	}
	slices.Sort(out)
	return out
}

func rowsWith(res *Result, kind, reason string) []*Row {
	var out []*Row
	for _, r := range res.Rows {
		if r.Kind == kind && (reason == "" || slices.ContainsFunc(r.Reasons, func(x string) bool { return x == reason || strings.HasPrefix(x, reason+":") })) {
			out = append(out, r)
		}
	}
	return out
}

func clears(res *Result) int { return res.Summary.Counts.Transitions.Whole.Cleared }

func wantTally(t *testing.T, label string, got *Tally, want Tally) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s: tally is null", label)
	}
	if *got != want {
		t.Fatalf("%s: tally\n got %+v\nwant %+v", label, *got, want)
	}
	if got.BeforeAffected != got.Cleared+got.Remaining+got.Inconclusive || got.AfterAffected != got.Survivors+got.New+got.UnresolvedAfter {
		t.Fatalf("%s: tally does not reconcile: %+v", label, *got)
	}
}
