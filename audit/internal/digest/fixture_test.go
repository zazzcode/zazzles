package digest

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/audit/internal/usage"
)

var update = flag.Bool("update", false, "rewrite the digest goldens")

// fixture builds a one-project Input from invented packages.
type fixture struct {
	t        *testing.T
	dir      string
	project  model.Project
	copies   facts.ProjectCopies
	cand     facts.ProjectCandidates
	plan     facts.ConsolidatedPlan
	graph    facts.Graph
	recs     []facts.Recommendation
	declared map[string]facts.Edge
	advisory int
	packages map[string]PackageFacts
	trial    func(int, string, string) ([]string, bool)
	confirm  *Confirmations
	noCand   bool
	usage    *usage.Result
	resolves string // the release a refresh resolves to, when a test sets one
}

// peerOn adds a package whose peer range the installed copy at the location satisfies.
func (f *fixture) peerOn(location, selector string) {
	f.declare("zz-plugin", "^1.0.0", "prod", "1.0.0")
	f.graph.Edges = append(f.graph.Edges, facts.Edge{From: loc("zz-plugin"), To: location, Name: f.graph.Nodes[location].Name, Range: selector, Kind: "peer"})
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{t: t, dir: ".", declared: map[string]facts.Edge{}, packages: map[string]PackageFacts{}}
	f.project = model.Project{Dir: ".", Name: "zz-app", Ecosystem: "npm", Tool: model.Tool{Name: "npm", Version: "12.2.0"},
		Status: "audited", Workspaces: []string{"."}, Lockfile: &model.File{Path: "package-lock.json", SHA256: strings.Repeat("ab", 32)}}
	f.copies = facts.ProjectCopies{Dir: ".", Ecosystem: "npm", Status: "computed", Complete: true}
	f.cand = facts.ProjectCandidates{Dir: ".", Ecosystem: "npm", Status: "computed"}
	f.graph = facts.Graph{Nodes: map[string]facts.Node{}}
	return f
}

func loc(name string) string { return "node_modules/" + name }

// declare adds a root declaration of the manifest package.json.
func (f *fixture) declare(name, declared, kind, version string) {
	f.declareIn("package.json", name, declared, kind, version, loc(name))
}

func (f *fixture) declareIn(manifest, name, declared, kind, version, location string) {
	e := facts.Edge{To: location, Manifest: manifest, Name: name, Range: declared, Kind: kind}
	f.declared[manifest+"|"+name+"|"+kind] = e
	f.graph.Edges = append(f.graph.Edges, e)
	f.graph.Nodes[location] = facts.Node{Location: location, Name: name, Version: version}
}

// node adds an installed package and the dependency edge from its parent.
func (f *fixture) node(parent, location, name, version, selector string) {
	f.graph.Nodes[location] = facts.Node{Location: location, Name: name, Version: version}
	f.graph.Edges = append(f.graph.Edges, facts.Edge{From: parent, To: location, Name: name, Range: selector, Kind: "prod"})
}

func (f *fixture) root(name string) facts.Edge {
	for _, kind := range []string{"prod", "dev", "optional", "peer"} {
		if e, ok := f.declared["package.json|"+name+"|"+kind]; ok {
			return e
		}
	}
	for _, key := range slices.Sorted(maps.Keys(f.declared)) {
		if strings.Split(key, "|")[1] == name {
			return f.declared[key]
		}
	}
	f.t.Fatalf("undeclared %s", name)
	return facts.Edge{}
}

// affected adds an affected copy with one advisory of the band, reachable from each named
// root through its own location.
func (f *fixture) affected(location, name, version, scope, band string, roots ...string) *facts.Copy {
	f.advisory++
	native := fmt.Sprintf("npm-advisory:%d", 1000+f.advisory)
	primary := fmt.Sprintf("GHSA-zzzz-zzzz-%04d", f.advisory)
	sum := sha256.Sum256([]byte(location))
	c := facts.Copy{ID: "c-" + hex.EncodeToString(sum[:])[:10], Location: location,
		Name: name, Version: version, Scope: scope, Status: "affected", AdvisoryIDs: []string{native},
		Record: &facts.RecordKey{Name: name, Version: version}, Paths: []facts.Route{}}
	for _, r := range roots {
		e := f.root(r)
		locations := []string{e.To}
		if e.To != location {
			locations = append(locations, location)
		}
		c.Paths = append(c.Paths, facts.Route{Manifest: e.Manifest, Name: e.Name, Range: e.Range, Kind: e.Kind, Scope: scope, Locations: locations})
	}
	if _, ok := f.graph.Nodes[location]; !ok {
		f.graph.Nodes[location] = facts.Node{Location: location, Name: name, Version: version}
	}
	f.copies.Copies = append(f.copies.Copies, c)
	advisory := model.Advisory{IDs: []string{primary, native}, Severity: band, Source: "npm"}
	for i := range f.project.Libraries {
		l := &f.project.Libraries[i]
		if l.Name == name && l.Version == version {
			l.Advisories = append(l.Advisories, advisory)
			return &f.copies.Copies[len(f.copies.Copies)-1]
		}
	}
	f.project.Libraries = append(f.project.Libraries, model.Library{Name: name, Version: version, Scope: scope, Advisories: []model.Advisory{advisory}})
	return &f.copies.Copies[len(f.copies.Copies)-1]
}

func (f *fixture) unknownCopy(location, name, version string) {
	f.copies.Copies = append(f.copies.Copies, facts.Copy{Location: location, Name: name, Version: version, Scope: "dev", Status: "unknown", Reason: "advisory_range_unknown"})
}

func (f *fixture) rec(id, controller, status string, covered ...string) *facts.Recommendation {
	r := facts.Recommendation{ID: id, Controller: f.root(controller), Status: status, Coverage: "complete", Eligibility: "eligible"}
	for _, location := range covered {
		r.Covered = append(r.Covered, facts.RecommendationCopy{Location: location, Name: f.graph.Nodes[location].Name, Reason: "requires_resolution"})
	}
	f.recs = append(f.recs, r)
	return &f.recs[len(f.recs)-1]
}

func (f *fixture) action(kind, pkg, location, current, target, change string, recs ...string) {
	a := facts.PlanAction{RecommendationAction: facts.RecommendationAction{Action: kind, Package: pkg, Location: location,
		Current: current, Target: target, ChangeSize: change}, Recommendations: recs}
	if kind == "child-refresh" || kind == "range-refresh" {
		a.ResolvesStatus = "clears"
	}
	// A direct or parent move edits the declared range unless a test says its range admits it.
	a.ManifestEdit = kind == "direct-upgrade" || kind == "parent-upgrade"
	f.plan.Actions = append(f.plan.Actions, a)
	for _, id := range recs {
		if !slices.Contains(f.plan.Recommendations, id) {
			f.plan.Recommendations = append(f.plan.Recommendations, id)
		}
	}
}

func (f *fixture) cover(locations ...string) { f.plan.Covered = append(f.plan.Covered, locations...) }

func (f *fixture) remain(location, reason string, steps ...facts.RecommendationStep) {
	c := facts.RecommendationCopy{Location: location, Name: f.graph.Nodes[location].Name, Version: f.graph.Nodes[location].Version,
		Record: &facts.RecordKey{Name: f.graph.Nodes[location].Name, Version: f.graph.Nodes[location].Version}, Reason: reason, NextSteps: steps}
	f.plan.Remaining = append(f.plan.Remaining, c)
}

func (f *fixture) runtime(current, recommended string, impact ...string) {
	f.cand.Runtime = &facts.RuntimeBaseline{Runtime: "node", Current: current, CurrentSource: "unbound", CurrentStatus: "unknown",
		Recommended: recommended, RecommendedEOL: "2028-04-30", Schedule: "https://example.invalid/schedule.json"}
	if current != "" {
		f.cand.Runtime.CurrentSource, f.cand.Runtime.CurrentStatus = "pin", "supported"
	}
	for _, name := range impact {
		f.cand.Runtime.Impact = append(f.cand.Runtime.Impact, facts.RuntimeImpact{Package: name, Version: "1.0.0", Location: loc(name), Requires: "<20"})
	}
	f.plan.Actions = append([]facts.PlanAction{{RecommendationAction: facts.RecommendationAction{Action: "runtime-upgrade", Package: "node", Target: recommended}}}, f.plan.Actions...)
}

func step(action, pkg, location, current, target, change string) facts.RecommendationStep {
	s := facts.RecommendationStep{Action: action, Package: pkg, Location: location, Current: current, Target: target, ChangeSize: change}
	if action == "refresh" {
		s.ResolvesStatus, s.ResolvesTo = "clears", target
	}
	if change == "major" {
		s.RefactorRequired = true
	}
	return s
}

func (f *fixture) input() Input {
	f.t.Helper()
	p := f.project
	copies := f.copies
	cand := f.cand
	evaluator := 5
	in := Input{
		Findings: model.Findings{Schema: model.Schema, GeneratedAt: "2026-12-08T00:00:00Z", AuditVersion: "dev", Target: "zz-app",
			Scope: "all", Layout: "single", Ecosystems: []string{"npm"}, Projects: []model.Project{p}, Limits: []string{},
			Remediation: &model.Remediation{Projects: []model.RemediationProject{{Dir: ".", Ecosystem: "npm", Copies: copies.Status, Reasons: copies.Reasons, Candidates: "computed"}}}},
		Copies:    []facts.ProjectCopies{copies},
		Evaluator: &evaluator,
		Projects: []ProjectInput{{Graph: &f.graph, Policy: facts.VersionPolicy{NPM: true, Match: npm.MatchRange, Valid: model.IsVersion,
			Stable: model.IsStableVersion, Compare: model.CompareVersions, ChangeSize: model.VersionChange}, Usage: f.usage}},
		Packages: f.packages,
		Trial:    f.trial,
		Commands: f.confirm,
	}
	if !f.noCand {
		recs := slices.Clone(f.recs)
		cand.Recommendations = &recs
		plan := f.plan
		if plan.Recommendations == nil {
			plan.Recommendations = []string{}
		}
		cand.Plan = &plan
		in.Candidates = []facts.ProjectCandidates{cand}
	} else {
		in.Evaluator = nil
		in.Findings.Remediation.Projects[0].Candidates = ""
	}
	return in
}

// built runs Build and the shared checks on the result.
func built(t *testing.T, in Input) Result {
	t.Helper()
	res := Build(in)
	if res.Unbalanced != "" {
		t.Fatalf("unbalanced: %s", res.Unbalanced)
	}
	checkAccounting(t, in, res)
	checkRecords(t, res.Records)
	return res
}

// checkAccounting asserts the invariants every digest test relies on: one disposition per
// affected copy, the clears and left sums, leaves summing by band and reason, and leaves and
// standalone_clears unchanged under shuffled inputs.
func checkAccounting(t *testing.T, in Input, res Result) {
	t.Helper()
	for _, ph := range res.Header.Projects {
		if ph.State == stateNoCopies {
			continue
		}
		cleared, left := 0, 0
		for _, r := range res.Records {
			if r.Project.Dir != ph.Dir || r.Project.Ecosystem != ph.Ecosystem {
				continue
			}
			if r.Order != nil && r.Clears != nil {
				cleared += r.Clears.Copies
			}
			for _, c := range r.Residual {
				left += c.Copies
			}
			if r.Kind == KindResidual {
				left += r.Affected.Copies
			}
			if r.Leaves != nil {
				sumBand, sumReason := 0, 0
				for _, n := range r.Leaves.ByBand {
					sumBand += n
				}
				for reason, n := range r.Leaves.ByReason {
					sumReason += n
					if !reasonCode.MatchString(reason) {
						t.Errorf("%s: reason %q outside the pattern", r.ID, reason)
					}
				}
				if sumBand != r.Leaves.Copies || sumReason != r.Leaves.Copies {
					t.Errorf("%s: leaves %d, by band %d, by reason %d", r.ID, r.Leaves.Copies, sumBand, sumReason)
				}
			}
		}
		affected, _, _ := ph.decisionCounts()
		if cleared+left != affected {
			t.Errorf("project %s: cleared %d + left %d != affected %d", ph.Dir, cleared, left, affected)
		}
	}
	for seed := int64(1); seed <= 3; seed++ {
		again := Build(shuffled(in, seed))
		if again.Unbalanced != "" {
			continue
		}
		want := orderFree(res.Records)
		got := orderFree(again.Records)
		if !maps.Equal(want, got) {
			t.Errorf("seed %d: leaves or standalone_clears depend on the input order:\n%v\n%v", seed, want, got)
		}
	}
}

// orderFree keeps the order-independent numbers of each record.
func orderFree(records []Record) map[string]string {
	out := map[string]string{}
	for _, r := range records {
		value := ""
		if r.Leaves != nil {
			data, _ := json.Marshal(r.Leaves)
			value += string(data)
		}
		if r.StandaloneClears != nil {
			value += fmt.Sprintf("|%d", *r.StandaloneClears)
		}
		out[r.ID] = value
	}
	return out
}

// shuffled reorders the plan actions, the copies and the recommendations; the guard's file
// order of plan.remaining is kept, because it is part of the contract.
func shuffled(in Input, seed int64) Input {
	r := rand.New(rand.NewSource(seed))
	out := in
	out.Copies = slices.Clone(in.Copies)
	for i := range out.Copies {
		copies := slices.Clone(out.Copies[i].Copies)
		r.Shuffle(len(copies), func(a, b int) { copies[a], copies[b] = copies[b], copies[a] })
		out.Copies[i].Copies = copies
	}
	out.Candidates = slices.Clone(in.Candidates)
	for i := range out.Candidates {
		c := &out.Candidates[i]
		if c.Plan != nil {
			plan := *c.Plan
			plan.Actions = slices.Clone(plan.Actions)
			r.Shuffle(len(plan.Actions), func(a, b int) { plan.Actions[a], plan.Actions[b] = plan.Actions[b], plan.Actions[a] })
			c.Plan = &plan
		}
		if c.Recommendations != nil {
			recs := slices.Clone(*c.Recommendations)
			r.Shuffle(len(recs), func(a, b int) { recs[a], recs[b] = recs[b], recs[a] })
			c.Recommendations = &recs
		}
	}
	return out
}

// checkRecords validates every record against the schema and the size cap, decodes each line
// alone, and checks the kind table and the file order.
func checkRecords(t *testing.T, records []Record) {
	t.Helper()
	data, err := Encode(records)
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n"))
	for i, line := range lines {
		if len(records) == 0 {
			break
		}
		if schema.DependencyRecordOverCap(line) {
			t.Errorf("record %s is %d bytes", records[i].ID, len(line))
		}
		if err := schema.Validate(schema.Dependency, line, schema.Current); err != nil {
			t.Errorf("record %s: %v", records[i].ID, err)
		}
		var alone Record
		if err := json.Unmarshal(line, &alone); err != nil || alone.ID != records[i].ID {
			t.Errorf("line %d does not decode alone: %v", i, err)
		}
		if bytes.Contains(line, []byte("null")) {
			t.Errorf("record %s writes null", records[i].ID)
		}
	}
	decoded, err := Decode(data)
	if err != nil || len(decoded) != len(records) {
		t.Fatalf("decode: %v", err)
	}
	rank := func(r Record) int {
		switch r.Kind {
		case KindPackage:
			return 1
		case KindResidual:
			return 2
		}
		return 0
	}
	for i := 1; i < len(records); i++ {
		a, b := records[i-1], records[i]
		if a.Project.Dir != b.Project.Dir {
			if a.Project.Dir > b.Project.Dir {
				t.Errorf("projects out of order: %s before %s", a.Project.Dir, b.Project.Dir)
			}
			continue
		}
		if c := cmp.Compare(rank(a), rank(b)); c > 0 || c == 0 && rank(a) == 0 && *a.Order >= *b.Order || c == 0 && rank(a) > 0 && a.ID >= b.ID {
			t.Errorf("records out of file order: %s before %s", a.ID, b.ID)
		}
	}
	for _, r := range records {
		switch r.Kind {
		case KindPackage:
			if r.Order != nil || r.Leaves != nil || r.StandaloneClears != nil || r.OpenAfter != nil || r.Package == nil || r.Package.SetID == "" {
				t.Errorf("package record %s carries row fields or lacks set_id", r.ID)
			}
		case KindResidual:
			if r.Action != nil || r.Basis != "" || r.Clears != nil || r.Leaves != nil || r.Order != nil {
				t.Errorf("residual group %s carries action fields", r.ID)
			}
		}
	}
}

// golden compares (or with -update writes) a fixture's two files.
func golden(t *testing.T, name string, res Result) {
	t.Helper()
	jsonl, err := Encode(res.Records)
	if err != nil {
		t.Fatal(err)
	}
	md, _ := Render(res.Header, res.Records)
	dir := filepath.Join("..", "..", "testdata", "digest", name)
	for file, data := range map[string][]byte{"digest.md": md, "dependencies.jsonl": jsonl} {
		path := filepath.Join(dir, file)
		if *update {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%v (run with -update to create)", err)
		}
		if !bytes.Equal(want, data) {
			t.Errorf("%s differs from %s:\n%s", file, path, data)
		}
	}
}

func byID(records []Record) map[string]Record {
	out := map[string]Record{}
	for _, r := range records {
		out[r.ID] = r
	}
	return out
}
