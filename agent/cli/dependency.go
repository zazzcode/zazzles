package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"

	"slices"

	"github.com/zazzcode/zazzles/agent/internal/comparison"
	"github.com/zazzcode/zazzles/agent/internal/control"
	"github.com/zazzcode/zazzles/agent/internal/intake"
)

type config struct {
	Artifacts                                 string
	Feed                                      comparison.Context
	Repository, Environment, Policy, Approval string
	ReviewLimit                               int
	Keys                                      map[string]string
	Paths, Requires                           map[string][]string
	Baseline                                  intake.Request
}
type evidence struct {
	Kind, Subject, Environment string
	IDs                        []string
	Candidate                  intake.Request
	BeforeID, AfterID          string
	Behavior                   map[string]control.Pair
}

func inventory(repo, revision, bundle string) (intake.Request, error) {
	var r intake.Request
	tree, projects, err := intake.Inventory(repo, revision)
	if err != nil {
		return r, err
	}
	dir, err := filepath.Abs(bundle)
	if err != nil {
		return r, err
	}
	manifest, err := fileSum(filepath.Join(dir, "raw", "run.json"))
	if err != nil {
		return r, err
	}
	report, err := fileSum(filepath.Join(dir, "findings.json"))
	if err != nil {
		return r, err
	}
	r = intake.Request{Tree: tree, Revision: revision, Projects: projects}
	for _, scope := range []string{"all", "production"} {
		r.Bundles = append(r.Bundles, intake.Bundle{Scope: scope, Directory: dir, ManifestSHA256: manifest, FindingsSHA256: report})
	}
	return r, nil
}

func qualify(repo string, req intake.Request, baseline string) (intake.Result, error) {
	return inspectBound(repo, req, baseline, nil)
}
func inspectBound(repo string, req intake.Request, baseline string, versions *intake.Versions) (intake.Result, error) {
	var r intake.Result
	if len(req.Bundles) != 2 || req.Bundles[0].Scope != "all" || req.Bundles[1].Scope != "production" || !filepath.IsAbs(req.Bundles[0].Directory) {
		return r, errors.New("expected inventory with both passes")
	}
	first := req.Bundles[0]
	first.Scope = "production"
	if first != req.Bundles[1] {
		return r, errors.New("this workflow requires one combined capture with both passes")
	}
	var bindErr error
	if versions != nil {
		*versions, bindErr = intake.BoundVersions(repo, req, baseline)
	} else {
		bindErr = intake.Bind(repo, req, baseline)
	}
	if err := bindErr; err != nil {
		return r, err
	}
	r, err := intake.InspectCommitted(repo, req)
	if err == nil && !r.Qualified {
		err = fmt.Errorf("coverage held: %v", r.Reasons)
	}
	return r, err
}
func initialize(dir, file string) (any, error) {
	var c config
	if err := read(file, &c); err != nil {
		return nil, err
	}
	r, err := qualify(c.Repository, c.Baseline, c.Baseline.Revision)
	if err != nil {
		return nil, err
	}
	if !slices.Equal(r.Keys, slices.Sorted(maps.Keys(c.Paths))) {
		return nil, errors.New("path grants must account for every original association exactly")
	}
	build, err := framework()
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(c.Baseline)
	if err != nil {
		return nil, err
	}
	if c.Feed.FeedFixture == "" || len(c.Feed.FeedFixtureSHA256) != 64 {
		return nil, errors.New("explicit frozen feed identity and SHA-256 required")
	}
	if _, err := hex.DecodeString(c.Feed.FeedFixtureSHA256); err != nil {
		return nil, err
	}
	if err := comparison.ValidateBaselineContext(c.Baseline.Bundles[0].Directory, r.ManifestSHA256, c.Feed); err != nil {
		return nil, err
	}
	feed, _ := json.Marshal(c.Feed)
	g := control.Genesis{Artifacts: c.Artifacts, Feed: feed, Base: r.Revision, Tree: r.Tree, Repository: c.Repository, Environment: c.Environment, Policy: c.Policy, Framework: build, Keys: c.Keys, Approval: c.Approval, ReviewLimit: c.ReviewLimit, Paths: c.Paths, Requires: c.Requires, Baseline: raw}
	return control.Create(dir, g)
}

func verification(g control.Genesis, file string) (control.Action, error) {
	var input evidence
	var a control.Action
	if err := read(file, &input); err != nil {
		return a, err
	}
	if input.Kind != "verify" && input.Kind != "finish" || input.Environment != g.Environment {
		return a, errors.New("expected verify or finish under the pinned environment")
	}
	var base intake.Request
	if err := json.Unmarshal(g.Baseline, &base); err != nil {
		return a, err
	}
	candidate, err := qualify(g.Repository, input.Candidate, g.Base)
	if err != nil {
		return a, err
	}
	for _, id := range input.IDs {
		if g.Paths[id] == nil || slices.Contains(candidate.Keys, id) {
			return a, fmt.Errorf("unknown or remaining target %s", id)
		}
	}
	if input.Kind == "finish" && len(candidate.Keys) != 0 {
		return a, errors.New("final candidate has residual findings")
	}
	var feed comparison.Context
	if err := json.Unmarshal(g.Feed, &feed); err != nil {
		return a, err
	}
	r, err := compareEvidence(base, input, &feed)
	if err != nil {
		return a, err
	}
	if !r.Qualified || !slices.Equal(r.Cleared, input.IDs) {
		return a, fmt.Errorf("comparison held or incomplete: %v", r.Holds)
	}
	b := base.Bundles[0]
	if r.BeforeManifestSHA256 != b.ManifestSHA256 || r.BeforeFindingsSHA256 != b.FindingsSHA256 || r.AfterManifestSHA256 != candidate.ManifestSHA256 || r.AfterFindingsSHA256 != candidate.FindingsSHA256 {
		return a, errors.New("Audit sides changed since intake")
	}
	raw, err := json.Marshal(r)
	if err != nil {
		return a, err
	}
	hash := sha256.Sum256(raw)
	candidateRaw, _ := json.Marshal(input.Candidate)
	a = control.Action{Kind: input.Kind, IDs: input.IDs, Subject: input.Subject, Proof: &control.Proof{CapturedAt: candidate.AssessedAt, Candidate: candidateRaw, Commit: candidate.Revision, Tree: candidate.Tree, Comparison: hex.EncodeToString(hash[:]), Behavior: input.Behavior, Cleared: r.Cleared, Receipt: raw}}
	return a, nil
}

func compareEvidence(base intake.Request, input evidence, feed *comparison.Context) (comparison.Result, error) {
	var empty comparison.Result
	o, err := comparison.Bounded(base.Projects, input.BeforeID, input.IDs)
	if err != nil {
		return empty, err
	}
	dir, err := os.MkdirTemp("", "remediation-objective-")
	if err != nil {
		return empty, err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "objective.json")
	raw, err := json.Marshal(o)
	if err != nil {
		return empty, err
	}
	if err := os.WriteFile(file, raw, 0600); err != nil {
		return empty, err
	}
	pin, err := comparison.PinObjective(file)
	if err != nil {
		return empty, err
	}
	return comparison.Compare(comparison.Request{Context: feed, BeforeBundle: base.Bundles[0].Directory, AfterBundle: input.Candidate.Bundles[0].Directory, BeforeID: input.BeforeID, AfterID: input.AfterID, ExpectedTargets: input.IDs, ObjectiveFile: file, ObjectiveID: pin.ObjectiveID})
}
