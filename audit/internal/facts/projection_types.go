package facts

import (
	"sync"
	"time"
)

// Reasons a projection stops with. The trial stays unknown with the reason in held.
const (
	projectionLimit      = "projection_limit"
	projectionIncomplete = "projection_metadata_incomplete"
	projectionOpaque     = "projection_opaque_dependency"
	projectionSelector   = "projection_selector_unknown"
	projectionConflict   = "projection_conflict"
	projectionPeerHold   = "projection_peer_unresolved"

	// Covered and remaining reasons a projected trial adds.
	replacedByTarget     = "replaced_by_target"
	projectedAffected    = "projected_affected"
	advisoryScopePartial = "advisory_scope_partial"
	introducesAffected   = "introduces_affected"
)

// ProjectionLookups and ProjectionTime are the snapshot reasons a ProjectionSource returns when
// the run-wide projection allowance stops a lookup, and the names ProjectCandidates.Limits
// records for them.
const (
	ProjectionLookups = "projection_lookups"
	ProjectionTime    = "projection_time"
)

// Bounds of the projected-tree resolver.
const (
	// projectionVersions is the most package versions one projection expands.
	projectionVersions = 2000
	// projectionsPerController is the most releases projected for one controller.
	projectionsPerController = 6
	// projectionLines is the most nearest later breaking lines projected for one controller;
	// the newest line is projected as well.
	projectionLines = 3
	// ProjectionLookupAllowance is the run-wide allowance of registry and advisory lookups for
	// packages outside the lock, separate from the candidate capture's own allowance.
	ProjectionLookupAllowance = 2000
	// ProjectionTimeAllowance bounds the wall time of projection fetches in one run.
	ProjectionTimeAllowance = 120 * time.Second
)

// projectionWorkers bounds the concurrent prefetches of projected packages. Prefetching only
// warms the source; every answer is read again in the deterministic work order. It is a
// variable so tests can compare one worker with four.
var projectionWorkers = 4

// projectionEnabled lets a test compare the evaluator's output with and without projection.
var projectionEnabled = true

// ProjectionSource is implemented by a candidate source that charges lookups of packages
// outside the lock to the projection allowance instead of the capture allowance, and saves
// each stop so replay reads it back. A source without it answers projection lookups through
// Releases.
type ProjectionSource interface {
	ProjectionReleases(node Node) ReleaseSnapshot
}

// ProjectionPrefetcher is implemented by a candidate source that can warm its cache with the
// packument of a package the projection is about to read. It must be safe for concurrent use
// and must not change what ProjectionReleases or Releases later answer.
type ProjectionPrefetcher interface {
	PrefetchProjection(node Node)
}

// ProjectionAllowance is the run-wide projection allowance: a number of lookups and the wall
// time since the first one, measured on an injected clock. It is safe for concurrent use.
type ProjectionAllowance struct {
	mu       sync.Mutex
	lookups  int
	limit    time.Duration
	now      func() time.Time
	started  time.Time
	used     int
	hasStart bool
}

// NewProjectionAllowance returns the default allowance on the given clock.
func NewProjectionAllowance(now func() time.Time) *ProjectionAllowance {
	return NewProjectionAllowanceOf(ProjectionLookupAllowance, ProjectionTimeAllowance, now)
}

// NewProjectionAllowanceOf returns an allowance of the given size, for tests.
func NewProjectionAllowanceOf(lookups int, limit time.Duration, now func() time.Time) *ProjectionAllowance {
	if now == nil {
		now = time.Now
	}
	return &ProjectionAllowance{lookups: lookups, limit: limit, now: now}
}

// Take charges one lookup. It returns "" when the lookup may proceed, ProjectionTime when the
// wall time since the first lookup has reached the limit, and ProjectionLookups when the
// lookups are spent.
func (a *ProjectionAllowance) Take() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	if !a.hasStart {
		a.started, a.hasStart = now, true
	}
	switch {
	case now.Sub(a.started) >= a.limit:
		return ProjectionTime
	case a.used >= a.lookups:
		return ProjectionLookups
	}
	a.used++
	return ""
}

// Spent reports, without charging, whether a lookup would stop now: the lookups are used up or
// the wall time since the first lookup has passed the limit.
func (a *ProjectionAllowance) Spent() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.used >= a.lookups || a.hasStart && a.now().Sub(a.started) >= a.limit
}

// Used is the number of lookups charged so far.
func (a *ProjectionAllowance) Used() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.used
}

// Projection is the tree one controller release would install, as projected from captured
// registry metadata: every package version reachable from the controller at that release.
type Projection struct {
	Controller string
	Target     string
	// Stop is the reason the resolver stopped, and Trigger the package that caused it.
	Stop, Trigger string
	// Packages lists the projected package versions by name: those resolved from metadata and
	// the reused locked copies with their locked subtrees.
	Packages map[string][]ProjectedPackage
	// Edges are the controller release's dependencies that reuse a locked copy, as edges from
	// the controller to that copy.
	Edges []Edge
	// Introduces lists the projected versions installed afresh that captured advisories affect.
	Introduces []Introduced
	// UnmetPeers lists required peers no projected or locked copy satisfies.
	UnmetPeers []string
	// Undated lists the packages installed afresh, as "name version", without a publish time.
	Undated []string
	// Vendored names the packages the release bundles; they are not expanded.
	Vendored []string
	// Partial is set when the advisory capture of a projected package is incomplete.
	Partial bool
	// Expanded counts the resolved package versions, Reused the reused locked copies and
	// Fetched the packages outside the lock.
	Expanded, Reused, Fetched int
	// reusedAt marks the locked locations the projected tree keeps: the reused copies and their
	// locked subtrees.
	reusedAt map[string]bool
}

// ProjectedPackage is one package version of a projected tree. Location is the locked location
// of a reused copy.
type ProjectedPackage struct {
	Name, Version, Location string
	Reused                  bool
}

// Introduced is a projected package version installed afresh that captured advisories affect.
type Introduced struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	AdvisoryIDs []string `json:"advisory_ids"`
}

// RecommendationProjection describes the projection a selected target rests on.
type RecommendationProjection struct {
	Target string `json:"target"`
	// Packages counts the projected package versions, Reused the locked copies reused where a
	// dependency would be resolved (their locked subtrees count in Packages) and Fetched the
	// packages looked up outside the lock.
	Packages   int          `json:"packages"`
	Reused     int          `json:"reused"`
	Fetched    int          `json:"fetched"`
	Introduces []Introduced `json:"introduces"`
	UnmetPeers []string     `json:"unmet_peers,omitempty"`
}

// packageCount is the number of distinct package versions in the projected tree.
func (p *Projection) packageCount() int {
	n := 0
	for _, versions := range p.Packages {
		seen := map[string]bool{}
		for _, v := range versions {
			if !seen[v.Version] {
				seen[v.Version] = true
				n++
			}
		}
	}
	return n
}

func (p *Projection) companion() *RecommendationProjection {
	out := &RecommendationProjection{Target: p.Target, Packages: p.packageCount(), Reused: p.Reused, Fetched: p.Fetched,
		Introduces: append([]Introduced{}, p.Introduces...), UnmetPeers: p.UnmetPeers}
	return out
}
