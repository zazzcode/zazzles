package comparison

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
)

// RelationRequest pins a bounded objective and its original Audit side.
type RelationRequest struct {
	BeforeBundle    string   `json:"before_bundle"`
	ObjectiveFile   string   `json:"objective_file"`
	BeforeID        string   `json:"before_id"`
	ObjectiveID     string   `json:"objective_id"`
	ExpectedTargets []string `json:"expected_targets"`
}

// RelationReport lists observed declaration paths and the projections of recommendations that
// move one declared package to one release, including a declaration shared by several members.
type RelationReport struct {
	BeforeID             string   `json:"before_id"`
	ObjectiveID          string   `json:"objective_id"`
	BeforeManifestSHA256 string   `json:"before_manifest_sha256"`
	BeforeFindingsSHA256 string   `json:"before_findings_sha256"`
	Parents              []Parent `json:"parents"`
	UnmappedTargets      []string `json:"unmapped_targets"`
}

// Parent identifies a declaration and the exact copies a path or recommendation relates to it.
// SharedManifests lists the other manifests whose declaration of the package the
// recommendation also edits.
type Parent struct {
	Dir              string            `json:"dir"`
	Ecosystem        string            `json:"ecosystem"`
	Manifest         string            `json:"manifest"`
	Name             string            `json:"name"`
	ReachableCopies  []string          `json:"reachable_copies"`
	ReachableTargets []string          `json:"reachable_targets"`
	RecommendationID string            `json:"recommendation_id,omitempty"`
	SuggestedRelease string            `json:"suggested_release,omitempty"`
	ProjectedCopies  []string          `json:"projected_copies,omitempty"`
	ProjectedTargets []string          `json:"projected_targets,omitempty"`
	SharedManifests  []string          `json:"shared_manifests,omitempty"`
	Actions          []json.RawMessage `json:"actions,omitempty"`
}

type relationCopy struct {
	ID       string `json:"id"`
	Location string `json:"location"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	Status   string `json:"status"`
	Members  []struct {
		Dir string `json:"dir"`
	} `json:"members"`
	Paths []struct {
		Manifest  string   `json:"manifest"`
		Name      string   `json:"name"`
		Locations []string `json:"locations"`
	} `json:"paths"`
}

type companion struct {
	Schema   string `json:"schema"`
	Projects []struct {
		Dir       string         `json:"dir"`
		Ecosystem string         `json:"ecosystem"`
		Copies    []relationCopy `json:"copies"`
	} `json:"projects"`
	Candidates []struct {
		Dir             string           `json:"dir"`
		Ecosystem       string           `json:"ecosystem"`
		Recommendations []recommendation `json:"recommendations"`
	} `json:"candidates"`
}

type controller struct {
	Manifest string `json:"manifest"`
	Name     string `json:"name"`
	To       string `json:"to"`
}

type recommendation struct {
	ID          string            `json:"id"`
	Controller  controller        `json:"controller"`
	Status      string            `json:"status"`
	Eligibility string            `json:"eligibility"`
	Actions     []json.RawMessage `json:"actions"`
	Covered     []struct {
		Location    string   `json:"location"`
		Copy        string   `json:"copy"`
		AdvisoryIDs []string `json:"advisory_ids"`
	} `json:"covered"`
}

type relationships struct {
	report   RelationReport
	byTarget map[string]relationLabels
}

type relationLabels struct {
	workspace []string
	parent    []string
	candidate []string
}

// Relations validates the baseline through Audit before reading manifest-bound recommendations.
func Relations(req RelationRequest) (RelationReport, error) {
	o, err := readObjective(req.ObjectiveFile)
	if err != nil {
		return RelationReport{}, err
	}
	if _, err := checkedPin(o, req.BeforeID, req.ObjectiveID, req.ExpectedTargets); err != nil {
		return RelationReport{}, err
	}
	dir, err := os.MkdirTemp("", "zazzles-relations-")
	if err != nil {
		return RelationReport{}, err
	}
	defer os.RemoveAll(dir)
	s, err := captureBundle(req.BeforeBundle, filepath.Join(dir, "before"))
	if err != nil {
		return RelationReport{}, err
	}
	// The self-comparison binds every requested unit, scope and workspace to the
	// pinned baseline. It also exercises the same overflow path as a candidate pair.
	state := comparator{dir: dir, pair: [2]snapshot{s, s}, beforeID: req.BeforeID, afterID: req.BeforeID, run: runPublic}
	if err := state.collect(o); err != nil {
		return RelationReport{}, err
	}
	if state.relationIndex != nil {
		return state.relationIndex.report, nil
	}
	r, err := loadRelations(s, o)
	if err != nil {
		return RelationReport{}, err
	}
	return r.report, nil
}

func loadRelations(s snapshot, o objective) (relationships, error) {
	pin, err := o.pin()
	if err != nil {
		return relationships{}, err
	}
	r := relationships{report: RelationReport{
		BeforeID: pin.BeforeID, ObjectiveID: pin.ObjectiveID,
		BeforeManifestSHA256: s.digests["raw/run.json"], BeforeFindingsSHA256: s.digests[s.findings],
		Parents: []Parent{}, UnmappedTargets: []string{},
	}, byTarget: map[string]relationLabels{}}
	var c companion
	if s.manifest.Remediation != nil && s.manifest.Remediation.Path != "" {
		data, err := s.reference(s.manifest.Remediation, bundleFileLimit)
		if err != nil {
			return r, fmt.Errorf("relationship companion: %w", err)
		}
		if err := json.Unmarshal(data, &c); err != nil {
			return r, err
		}
		if c.Schema != "zazzles.audit.remediation/v1" {
			return r, errors.New("unsupported Audit relationship companion schema")
		}
	}
	copies := map[string]relationCopy{}
	for _, p := range c.Projects {
		for _, copy := range p.Copies {
			key := copyKey(p.Dir, p.Ecosystem, copy.ID)
			if _, ok := copies[key]; ok {
				return r, fmt.Errorf("duplicate relationship copy %s", key)
			}
			copies[key] = copy
		}
	}
	parents := map[string]*Parent{}
	targetsByCopy := map[string][]target{}
	advisoryIDs, err := indexAdvisories(s)
	if err != nil {
		return r, err
	}
	for _, t := range o.Targets {
		key := copyKey(t.Dir, t.Ecosystem, t.ID)
		copy, ok := copies[key]
		if t.Unit != "copy" || !ok || copy.Status != "affected" {
			r.report.UnmappedTargets = append(r.report.UnmappedTargets, t.key())
			continue
		}
		targetsByCopy[key] = append(targetsByCopy[key], t)
		if !r.addReach(t, copy, parents) {
			r.report.UnmappedTargets = append(r.report.UnmappedTargets, t.key())
		}
	}
	withRecommendation := map[string]bool{}
	seen := map[string]bool{}
	for _, p := range c.Candidates {
		for _, rec := range p.Recommendations {
			owner := parentKey(p.Dir, p.Ecosystem, rec.Controller.Manifest, rec.Controller.Name)
			reach := parents[owner]
			if reach == nil || rec.Status != "candidate-found" || rec.Eligibility != "eligible" || rec.ID == "" {
				continue
			}
			identity := owner + "|" + rec.ID
			if seen[identity] {
				return r, fmt.Errorf("duplicate Audit recommendation %s", rec.ID)
			}
			seen[identity] = true
			release, shared := controllerRelease(rec)
			if release == "" {
				continue
			}
			projected := *reach
			projected.RecommendationID, projected.SuggestedRelease, projected.Actions = rec.ID, release, rec.Actions
			projected.SharedManifests = shared
			for _, covered := range rec.Covered {
				key := copyKey(p.Dir, p.Ecosystem, covered.Copy)
				copy := copies[key]
				if copy.Location != covered.Location || !slices.Contains(reach.ReachableCopies, covered.Copy) ||
					!hasControllerPath(copy, rec.Controller) {
					continue
				}
				projected.ProjectedCopies = append(projected.ProjectedCopies, covered.Copy)
				for _, t := range targetsByCopy[key] {
					ids := advisoryIDs[copyKey(t.Dir, t.Ecosystem, copy.Name+"@"+copy.Version)]
					if !coversAdvisory(t, copy.Name, ids, covered.AdvisoryIDs) {
						continue
					}
					key := t.key()
					projected.ProjectedTargets = append(projected.ProjectedTargets, key)
					label := r.byTarget[key]
					label.candidate = append(label.candidate, identity)
					r.byTarget[key] = label
				}
			}
			projected.ProjectedCopies = sortedUnique(projected.ProjectedCopies)
			projected.ProjectedTargets = sortedUnique(projected.ProjectedTargets)
			r.report.Parents = append(r.report.Parents, projected)
			withRecommendation[owner] = true
		}
	}
	for _, owner := range slices.Sorted(maps.Keys(parents)) {
		if !withRecommendation[owner] {
			r.report.Parents = append(r.report.Parents, *parents[owner])
		}
	}
	for i := range r.report.Parents {
		p := &r.report.Parents[i]
		p.ReachableCopies, p.ReachableTargets = sortedUnique(p.ReachableCopies), sortedUnique(p.ReachableTargets)
	}
	slices.SortFunc(r.report.Parents, func(a, b Parent) int {
		return cmp.Or(cmp.Compare(parentKey(a.Dir, a.Ecosystem, a.Manifest, a.Name), parentKey(b.Dir, b.Ecosystem, b.Manifest, b.Name)), cmp.Compare(a.RecommendationID, b.RecommendationID))
	})
	return r, nil
}

func indexAdvisories(s snapshot) (map[string][][]string, error) {
	data, err := readFile(filepath.Join(s.dir, s.findings), 64<<20)
	if err != nil {
		return nil, err
	}
	var findings struct {
		Projects []struct {
			Dir       string `json:"dir"`
			Ecosystem string `json:"ecosystem"`
			Libraries []struct {
				Name       string `json:"name"`
				Version    string `json:"version"`
				Advisories []struct {
					IDs []string `json:"ids"`
				} `json:"advisories"`
			} `json:"libraries"`
		} `json:"projects"`
	}
	if err := json.Unmarshal(data, &findings); err != nil {
		return nil, err
	}
	index := map[string][][]string{}
	for _, p := range findings.Projects {
		for _, library := range p.Libraries {
			k := copyKey(p.Dir, p.Ecosystem, library.Name+"@"+library.Version)
			for _, a := range library.Advisories {
				index[k] = append(index[k], a.IDs)
			}
		}
	}
	return index, nil
}

func coversAdvisory(t target, pkg string, aliases [][]string, covered []string) bool {
	names := func(id string) bool { return t.Advisory == id || t.Advisory == id+"@"+t.Ecosystem+"/"+pkg }
	if slices.ContainsFunc(covered, names) {
		return true
	}
	for _, ids := range aliases {
		if slices.ContainsFunc(ids, names) && slices.ContainsFunc(ids, func(id string) bool { return slices.Contains(covered, id) }) {
			return true
		}
	}
	return false
}

func (r relationships) addReach(t target, copy relationCopy, parents map[string]*Parent) bool {
	var label relationLabels
	pk := projectKey(t.Dir, t.Ecosystem)
	for _, member := range copy.Members {
		if safePath(member.Dir) {
			label.workspace = append(label.workspace, pk+"|"+member.Dir)
		}
	}
	for _, route := range copy.Paths {
		if route.Manifest == "." || !safePath(route.Manifest) || route.Name == "" || len(route.Locations) == 0 || route.Locations[len(route.Locations)-1] != copy.Location {
			continue
		}
		owner := parentKey(t.Dir, t.Ecosystem, route.Manifest, route.Name)
		parent := parents[owner]
		if parent == nil {
			parent = &Parent{Dir: t.Dir, Ecosystem: t.Ecosystem, Manifest: route.Manifest, Name: route.Name}
			parents[owner] = parent
		}
		parent.ReachableCopies = append(parent.ReachableCopies, t.ID)
		parent.ReachableTargets = append(parent.ReachableTargets, t.key())
		label.workspace = append(label.workspace, pk+"|"+path.Dir(route.Manifest))
		label.parent = append(label.parent, owner)
	}
	r.byTarget[t.key()] = label
	return len(label.parent) != 0
}

func hasControllerPath(copy relationCopy, c controller) bool {
	for _, p := range copy.Paths {
		if p.Manifest == c.Manifest && p.Name == c.Name && len(p.Locations) != 0 &&
			p.Locations[0] == c.To && p.Locations[len(p.Locations)-1] == copy.Location {
			return true
		}
	}
	return false
}

// controllerRelease returns the release a recommendation moves its controller to and the
// other manifests whose declaration of the package the recommendation also edits.
func controllerRelease(r recommendation) (string, []string) {
	var release string
	var shared []string
	for _, raw := range r.Actions {
		var a struct {
			Action        string       `json:"action"`
			Package       string       `json:"package"`
			Location      string       `json:"location"`
			Current       string       `json:"current"`
			Target        string       `json:"target"`
			ManifestEdit  bool         `json:"manifest_edit"`
			ManifestEdits []controller `json:"manifest_edits"`
		}
		if json.Unmarshal(raw, &a) != nil {
			return "", nil
		}
		// Audit lists a declaration in manifest_edits only when its range excludes the target,
		// and a declaration shared by several workspace members gets one recommendation per
		// declaring manifest, each listing the edits it needs. The controller's own manifest is
		// absent when its range already admits the target. Each edit must move the controller's
		// package at the controller's location in a safe path; an aliased declaration, which
		// names another package, drops the projection.
		for _, edit := range a.ManifestEdits {
			if edit.Name != r.Controller.Name || edit.To != r.Controller.To || !safePath(edit.Manifest) {
				return "", nil
			}
			if edit.Manifest != r.Controller.Manifest {
				shared = append(shared, edit.Manifest)
			}
		}
		if a.ManifestEdit && len(a.ManifestEdits) == 0 {
			return "", nil
		}
		if a.Action != "parent-upgrade" && a.Action != "direct-upgrade" && a.Action != "range-refresh" {
			continue
		}
		if a.Package != r.Controller.Name || a.Location != r.Controller.To || a.Target == "" || a.Target == a.Current || (release != "" && a.Target != release) {
			return "", nil
		}
		release = a.Target
	}
	if release == "" {
		return "", nil
	}
	return release, sortedUnique(shared)
}

func copyKey(dir, ecosystem, id string) string { return projectKey(dir, ecosystem) + "|" + id }
func parentKey(dir, ecosystem, manifest, name string) string {
	return projectKey(dir, ecosystem) + "|" + manifest + "|" + name
}

func sortedUnique(values []string) []string {
	slices.Sort(values)
	return slices.Compact(values)
}
