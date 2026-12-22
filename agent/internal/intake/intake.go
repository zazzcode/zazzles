// Package intake qualifies saved Dependency Audit evidence against an independently pinned inventory.
package intake

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"time"
)

type Request struct {
	Tree     string    `json:"tree"`
	Revision string    `json:"revision"`
	Projects []Project `json:"projects"`
	Bundles  []Bundle  `json:"bundles"`
}

type Project struct {
	ID                 string   `json:"id"`
	Dir                string   `json:"dir"`
	Ecosystem          string   `json:"ecosystem"`
	Members            []string `json:"members"`
	ExpectedLockSHA256 string   `json:"expected_lock_sha256"`
}

type Bundle struct {
	Scope          string `json:"scope"`
	Directory      string `json:"directory"`
	ManifestSHA256 string `json:"manifest_sha256"`
	FindingsSHA256 string `json:"findings_sha256"`
}

type Result struct {
	RecommendationsAvailable bool `json:"recommendations_available"`

	AssessedAt     time.Time     `json:"assessed_at,omitzero"`
	Tree           string        `json:"tree"`
	Revision       string        `json:"revision"`
	ManifestSHA256 string        `json:"manifest_sha256,omitempty"`
	FindingsSHA256 string        `json:"findings_sha256,omitempty"`
	Qualified      bool          `json:"qualified"`
	Reasons        []string      `json:"reasons"`
	Keys           []string      `json:"keys"`
	Coverage       []Coverage    `json:"coverage"`
	Associations   []Association `json:"associations"`
	Strategy       []Strategy    `json:"strategy"`
}

type Coverage struct {
	RecommendationEvidence RecommendationEvidence `json:"recommendation_evidence"`

	ProjectID        string   `json:"project_id"`
	Scope            string   `json:"scope"`
	Qualified        bool     `json:"qualified"`
	Reasons          []string `json:"reasons"`
	Members          []string `json:"members,omitempty"`
	LockSHA256       string   `json:"lock_sha256,omitempty"`
	DetectorSHA256   string   `json:"detector_sha256,omitempty"`
	DetectorVersion  string   `json:"detector_version,omitempty"`
	ManifestSHA256   string   `json:"manifest_sha256,omitempty"`
	FindingsSHA256   string   `json:"findings_sha256,omitempty"`
	CaptureMode      string   `json:"capture_mode,omitempty"`
	Limits           []string `json:"limits,omitempty"`
	AssociationCount *int     `json:"association_count,omitempty"`
}

type Association struct {
	Key          string          `json:"key"`
	ProjectID    string          `json:"project_id"`
	AdvisoryID   string          `json:"advisory_id"`
	CopyID       string          `json:"copy_id"`
	Name         string          `json:"name"`
	Version      string          `json:"version"`
	Location     string          `json:"location"`
	PackageScope string          `json:"package_scope"`
	Members      json.RawMessage `json:"members,omitempty"`
	Paths        json.RawMessage `json:"paths,omitempty"`
	Dependents   json.RawMessage `json:"dependents,omitempty"`
	Advisory     json.RawMessage `json:"advisory"`
}

type Strategy struct {
	ProjectID   string            `json:"project_id"`
	Maintenance json.RawMessage   `json:"maintenance,omitempty"`
	Publication []Publication     `json:"publication,omitempty"`
	ReleaseAge  json.RawMessage   `json:"release_age_policy,omitempty"`
	Libraries   []json.RawMessage `json:"libraries"`
	Candidates  json.RawMessage   `json:"candidates,omitempty"`
	Precision   string            `json:"copy_precision,omitempty"`
	CopyLimits  []string          `json:"copy_limits,omitempty"`
}

// Inspect qualifies both detector passes and enumerates the immutable all-scope objective.
// A held project leaves independent coverage and readable strategy evidence in the result.
// It reads no committed file, so it holds every Yarn project; InspectCommitted reads them.
func Inspect(request Request) (Result, error) { return inspect(request, nil) }

// inspect is Inspect with the second reason holding each Yarn project, "" for one admitted, as
// read from the committed revision (Audit 22 D-11).
func inspect(request Request, yarnGates map[string]string) (Result, error) {
	result := Result{
		Revision: request.Revision, Tree: request.Tree,
		Keys: []string{}, Reasons: []string{}, Coverage: []Coverage{},
		Associations: []Association{}, Strategy: []Strategy{},
	}
	if !gitHex(request.Tree) || !gitHex(request.Revision) {
		return result, fmt.Errorf("tree and revision must be full lowercase object IDs")
	}
	projects, err := expectedProjects(request.Projects)
	if err != nil {
		return result, err
	}
	held := yarnHolds(projects, yarnGates)
	scopes := map[string][]Bundle{}
	for _, b := range request.Bundles {
		if b.Scope != "all" && b.Scope != "production" {
			result.Reasons = append(result.Reasons, fmt.Sprintf("unknown bundle scope %q", b.Scope))
			continue
		}
		scopes[b.Scope] = append(scopes[b.Scope], b)
	}

	type pin struct{ directory, manifest, findings string }
	type load struct {
		capture *capture
		err     error
	}
	cache := map[pin]load{}
	for _, scope := range []string{"all", "production"} {
		var reason string
		var saved *capture
		switch entries := scopes[scope]; len(entries) {
		case 0:
			reason = "missing " + scope + " bundle"
		case 1:
			b := entries[0]
			k := pin{b.Directory, b.ManifestSHA256, b.FindingsSHA256}
			loaded, seen := cache[k]
			if !seen {
				loaded.capture, loaded.err = loadCapture(b)
				cache[k] = loaded
			}
			if loaded.err != nil {
				reason = fmt.Sprintf("%s bundle: %v", scope, loaded.err)
			} else {
				saved = loaded.capture
				if scope == "all" {
					result.AssessedAt = saved.assessedAt
					result.ManifestSHA256, result.FindingsSHA256 = b.ManifestSHA256, b.FindingsSHA256
				}
			}
		default:
			reason = "duplicate " + scope + " bundle"
		}
		if reason != "" {
			result.Reasons = append(result.Reasons, reason)
			for _, id := range slices.Sorted(maps.Keys(projects)) {
				result.Coverage = append(result.Coverage, Coverage{ProjectID: id, Scope: scope, Reasons: []string{reason}, RecommendationEvidence: missingRecommendations("scope_unavailable")})
			}
			continue
		}
		result.addScope(request.Revision, scope, projects, saved, held)
	}
	slices.Sort(result.Reasons)
	result.Reasons = slices.Compact(result.Reasons)
	slices.SortFunc(result.Associations, func(a, b Association) int { return strings.Compare(a.Key, b.Key) })
	for _, a := range result.Associations {
		result.Keys = append(result.Keys, a.Key)
	}
	result.Qualified = len(result.Reasons) == 0
	result.RecommendationsAvailable = result.Qualified && !slices.ContainsFunc(result.Coverage, func(c Coverage) bool {
		return !c.RecommendationEvidence.planningReady()
	})
	return result, nil
}

// held maps each held Yarn project to its second reason (yarnHolds): its candidates are
// withheld from the strategy and its recommendations are not read.
func (r *Result) addScope(revision, scope string, projects map[string]Project, saved *capture, held map[string]string) {
	var global []string
	if saved.manifest.Revision != revision || saved.findings.Revision != revision {
		global = append(global, "Audit target revision does not match the expected revision")
	}
	if saved.manifest.Scope != saved.findings.Scope ||
		(scope == "all" && saved.manifest.Scope != "all") ||
		(scope == "production" && saved.manifest.Scope != "all" && saved.manifest.Scope != "prod") {
		global = append(global, "Audit report scope does not cover the requested detector scope")
	}
	if scope == "production" && saved.manifest.Scope == "all" &&
		(saved.bundle.ManifestSHA256 != r.ManifestSHA256 || saved.bundle.FindingsSHA256 != r.FindingsSHA256) {
		global = append(global, "combined production capture differs from the pinned all-scope capture")
	}
	if saved.manifest.Selection != nil {
		global = append(global, "Audit selection does not establish whole-project coverage")
	}
	if saved.manifest.Incomplete || saved.findings.Incomplete {
		// An incomplete discovery blocks overall completeness. Available listed projects can
		// still retain coverage when their own evidence is complete.
		r.Reasons = append(r.Reasons, scope+": Audit repository discovery was incomplete")
	}
	for id := range saved.projects {
		if _, expected := projects[id]; !expected {
			r.Reasons = append(r.Reasons, scope+": unexpected project "+id)
		}
	}
	for id := range saved.reports {
		if _, expected := projects[id]; !expected {
			r.Reasons = append(r.Reasons, scope+": unexpected findings project "+id)
		}
	}
	allAssociations := map[string]bool{}
	if scope == "production" && saved.manifest.Scope == "prod" {
		for _, a := range r.Associations {
			allAssociations[a.Key] = true
		}
	}
	for _, id := range slices.Sorted(maps.Keys(projects)) {
		report := saved.reports[id]
		c := saved.coverage(scope, projects[id], global)
		if report != nil {
			copies := saved.copies[id]
			if scope == "all" {
				candidates := saved.candidates[id]
				if held[id] != "" {
					candidates = nil
				}
				r.Strategy = append(r.Strategy, report.strategy(id, candidates, copies))
			}
			// Combined findings do not expose exact production advisory associations.
			if len(global) == 0 && (scope == "all" || saved.manifest.Scope == "prod") {
				associations, gaps := exactAssociations(id, report, copies)
				if scope == "all" {
					r.Associations = append(r.Associations, associations...)
				}
				c.Reasons = append(c.Reasons, gaps...)
				if len(gaps) == 0 {
					count := len(associations)
					c.AssociationCount = &count
					if scope == "production" {
						var unaccounted []string
						for _, a := range associations {
							if !allAssociations[a.Key] {
								unaccounted = append(unaccounted, a.Key)
							}
						}
						slices.Sort(unaccounted)
						for _, key := range unaccounted {
							c.Reasons = append(c.Reasons, "production association is missing from the all-scope objective: "+key)
						}
					}
				}
			}
		}
		c.Qualified = len(c.Reasons) == 0
		c.RecommendationEvidence = saved.evidence(id, c.Qualified && !saved.manifest.Incomplete && !saved.findings.Incomplete, held[id])
		for _, reason := range c.Reasons {
			r.Reasons = append(r.Reasons, fmt.Sprintf("%s %s: %s", scope, id, reason))
		}
		r.Coverage = append(r.Coverage, c)
	}
}

func expectedProjects(projects []Project) (map[string]Project, error) {
	if len(projects) == 0 {
		return nil, fmt.Errorf("at least one independently expected project is required")
	}
	expected := map[string]Project{}
	for _, p := range projects {
		if p.ID != p.Ecosystem+":"+p.Dir || !relativePath(p.Dir) || !identity(p.Ecosystem) {
			return nil, fmt.Errorf("invalid expected project identity %q", p.ID)
		}
		if _, exists := expected[p.ID]; exists {
			return nil, fmt.Errorf("duplicate expected project %q", p.ID)
		}
		if !hexSize(p.ExpectedLockSHA256, 64) {
			return nil, fmt.Errorf("project %q requires a pinned lock SHA-256", p.ID)
		}
		seen := map[string]bool{}
		for _, member := range p.Members {
			if !relativePath(member) || seen[member] {
				return nil, fmt.Errorf("project %q has an unsafe or duplicate member %q", p.ID, member)
			}
			seen[member] = true
		}
		if !seen["."] {
			return nil, fmt.Errorf("project %q must include its root workspace", p.ID)
		}
		expected[p.ID] = p
	}
	return expected, nil
}

func relativePath(value string) bool {
	return value != "" && path.Clean(value) == value && !path.IsAbs(value) &&
		value != ".." && !strings.HasPrefix(value, "../") && !strings.ContainsAny(value, "\\|\x00\r\n")
}

func identity(value string) bool {
	return value != "" && strings.TrimSpace(value) == value && !strings.ContainsAny(value, "|\x00\r\n")
}

func gitHex(value string) bool {
	return hexSize(value, 40) || hexSize(value, 64)
}

func hexSize(value string, size int) bool {
	if len(value) != size || strings.ToLower(value) != value {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}
