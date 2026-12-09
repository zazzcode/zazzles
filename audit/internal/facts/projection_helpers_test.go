package facts

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// projectionFixtureFile is a synthetic graph with its metadata under
// audit/testdata/recommendations/projection.
type projectionFixtureFile struct {
	Graph    Graph                      `json:"graph"`
	Project  model.Project              `json:"project"`
	Packages map[string]ReleaseSnapshot `json:"packages"`
}

// loadProjection reads a projection fixture. A release written without a field gets it as
// known-empty, as a full registry manifest would.
func loadProjection(t *testing.T, name string) (Graph, model.Project, *projectionEvidence) {
	t.Helper()
	return loadRecommendationFixture(t, "projection", name)
}

// loadRecommendationFixture reads a fixture of that format from a directory under
// audit/testdata/recommendations.
func loadRecommendationFixture(t *testing.T, dir, name string) (Graph, model.Project, *projectionEvidence) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "recommendations", dir, name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture projectionFixtureFile
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for name, snapshot := range fixture.Packages {
		for version, rel := range snapshot.Releases {
			snapshot.Releases[version] = knownEmpty(rel)
		}
		fixture.Packages[name] = snapshot
	}
	return fixture.Graph, fixture.Project, newProjectionEvidence(fixture.Packages)
}

func knownEmpty(rel Release) Release {
	if rel.Dependencies == nil {
		rel.Dependencies = map[string]string{}
	}
	if rel.OptionalDependencies == nil {
		rel.OptionalDependencies = map[string]string{}
	}
	if rel.PeerDependencies == nil {
		rel.PeerDependencies = map[string]string{}
	}
	if rel.Overrides == nil {
		rel.Overrides = map[string]string{}
	}
	if rel.Bundled == nil {
		rel.Bundled = []string{}
	}
	return rel
}

// projectionEvidence is a CandidateSource double that implements the projection allowance and
// prefetch, counting lookups and concurrent prefetches.
type projectionEvidence struct {
	candidateEvidence
	allowance  *ProjectionAllowance
	stops      map[string]string
	lookups    []string
	advance    func()
	prefetched atomic.Int32
	inFlight   atomic.Int32
	maxFlight  atomic.Int32
	mu         sync.Mutex
}

func newProjectionEvidence(packages map[string]ReleaseSnapshot) *projectionEvidence {
	return &projectionEvidence{candidateEvidence: candidateEvidence{packages: packages}, stops: map[string]string{}}
}

func (e *projectionEvidence) ProjectionReleases(node Node) ReleaseSnapshot {
	if reason := e.stops[node.Name]; reason != "" {
		return ReleaseSnapshot{Reason: reason}
	}
	if e.allowance != nil {
		if reason := e.allowance.Take(); reason != "" {
			e.stops[node.Name] = reason
			return ReleaseSnapshot{Reason: reason}
		}
	}
	e.lookups = append(e.lookups, node.Name)
	if e.advance != nil {
		e.advance()
	}
	return e.packages[node.Name]
}

func (e *projectionEvidence) PrefetchProjection(Node) {
	n := e.inFlight.Add(1)
	for {
		seen := e.maxFlight.Load()
		if n <= seen || e.maxFlight.CompareAndSwap(seen, n) {
			break
		}
	}
	time.Sleep(200 * time.Microsecond)
	e.prefetched.Add(1)
	e.inFlight.Add(-1)
}

// projectionPolicy is the npm fixture policy with caret selectors.
func projectionPolicy() VersionPolicy {
	policy := fixturePolicy()
	policy.Match = caretMatch
	return policy
}

func evaluateProjection(graph Graph, project model.Project, source CandidateSource, policy VersionPolicy) ProjectCandidates {
	copies := Assess(graph, project, "all", nil, policy.Match)
	return EvaluateRecommendations(graph, project, copies, "all", source, policy)
}

func recommendationFor(t *testing.T, result ProjectCandidates, controller string) Recommendation {
	t.Helper()
	for _, rec := range *result.Recommendations {
		if rec.Controller.To == controller {
			return rec
		}
	}
	t.Fatalf("no recommendation for %s: %+v", controller, result.Recommendations)
	return Recommendation{}
}

// projectedTrialFor runs the projected trial of one controller release over a fixture, the way
// the evaluator runs it after its search.
func projectedTrialFor(t *testing.T, graph Graph, project model.Project, source CandidateSource, policy VersionPolicy,
	controller, version string) Recommendation {
	t.Helper()
	copies := Assess(graph, project, "all", nil, policy.Match)
	s, locked, gaps := explainSearch(graph, project, copies, "all", source, policy)
	affected, uncertain := splitCopies(locked)
	i := slices.IndexFunc(s.graph.roots, func(root Edge) bool { return root.To == controller })
	if i < 0 {
		t.Fatalf("no root %s", controller)
	}
	search := coordinatedSearch{candidateSearch: s, root: s.graph.roots[i], gaps: gaps, affected: affected, uncertain: uncertain,
		budget: recommendationBudget}
	search.indexMembers()
	release, ok := s.snapshot(s.graph.nodes[controller]).Releases[version]
	if !ok {
		t.Fatalf("no release %s@%s", controller, version)
	}
	return search.projectedTrial(version, release)
}

func copyEntry(entries []RecommendationCopy, location string) (RecommendationCopy, bool) {
	i := slices.IndexFunc(entries, func(c RecommendationCopy) bool { return c.Location == location })
	if i < 0 {
		return RecommendationCopy{}, false
	}
	return entries[i], true
}

func trialFor(rec Recommendation, version string) (RecommendationTrial, bool) {
	i := slices.IndexFunc(rec.Evaluated, func(t RecommendationTrial) bool { return t.Target == version })
	if i < 0 {
		return RecommendationTrial{}, false
	}
	return rec.Evaluated[i], true
}

func setRelease(e *projectionEvidence, name, version string, rel Release) {
	snapshot := e.packages[name]
	if snapshot.Releases == nil {
		snapshot = ReleaseSnapshot{Releases: map[string]Release{}, Complete: true, AdvisoriesComplete: true}
	}
	snapshot.Releases[version] = knownEmpty(rel)
	e.packages[name] = snapshot
}

func deps(pairs ...string) Release {
	rel := Release{Dependencies: map[string]string{}}
	for i := 0; i+1 < len(pairs); i += 2 {
		rel.Dependencies[pairs[i]] = pairs[i+1]
	}
	return knownEmpty(rel)
}
