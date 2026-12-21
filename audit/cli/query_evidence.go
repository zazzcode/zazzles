package cli

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// evidenceQuerySection is one section audit query evidence --section prints, and the part of the
// evidence it holds.
type evidenceQuerySection struct {
	name string
	part func(evidence.Evidence) any
}

// evidenceSections are the sections in the order the usage message names them.
var evidenceSections = []evidenceQuerySection{
	{"exposure", func(e evidence.Evidence) any { return e.Exposure }},
	{"locations", func(e evidence.Evidence) any { return e.Locations }},
	{"sources", func(e evidence.Evidence) any { return e.Sources }},
	{"disagreements", func(e evidence.Evidence) any { return e.Disagreements }},
	{"graph", func(e evidence.Evidence) any { return e.Graph }},
	{"evidence_needs", func(e evidence.Evidence) any { return e.Needs }},
}

// evidenceSectionNames lists the section names in order.
func evidenceSectionNames() []string {
	names := make([]string, len(evidenceSections))
	for i, s := range evidenceSections {
		names[i] = s.name
	}
	return names
}

// evidenceSectionPart is the named section's part of e, nil for a name that is not a section.
func evidenceSectionPart(e evidence.Evidence, name string) any {
	for _, s := range evidenceSections {
		if s.name == name {
			return s.part(e)
		}
	}
	return nil
}

// evidenceQuery prints the evidence rebuilt from the bundle, or one section of it. It never
// reads a saved evidence.json.
func (q *queryBundle) evidenceQuery(o queryOptions) ([]outLine, error) {
	e, err := q.evidence(o.project)
	if err != nil {
		return nil, err
	}
	if len(o.links) > 0 {
		linked, err := linkedBundles(o.links)
		if err != nil {
			return nil, err
		}
		e = evidence.Link(e, linked)
	}
	if o.section == "" {
		data, err := evidence.Marshal(e)
		if errors.Is(err, evidence.ErrLimit) {
			return nil, bundleFailure("evidence_limit", entry{"limit", evidence.FileLimit})
		} else if err != nil {
			return nil, err
		}
		return []outLine{{raw: bytes.TrimSuffix(data, []byte("\n"))}}, nil
	}
	data, err := compactJSON(evidenceSectionPart(e, o.section))
	if err != nil {
		return nil, err
	}
	return []outLine{{raw: data}}, nil
}

// evidence builds the run evidence from the validated bundle alone.
func (q *queryBundle) evidence(project string) (evidence.Evidence, error) {
	f, err := q.loadFindings()
	if err != nil {
		return evidence.Evidence{}, err
	}
	findingsSHA, err := q.findingsDigest()
	if err != nil {
		return evidence.Evidence{}, err
	}
	companion, err := q.loadCompanion()
	if err != nil {
		return evidence.Evidence{}, err
	}
	// A saved lock or declaration file that fails its digest fails the build; a lock that does
	// not parse leaves the copy's parents named by location and the lock unchecked.
	var lockErr error
	fail := func(err error) {
		if lockErr == nil {
			lockErr = err
		}
	}
	locks := map[int][]byte{}
	rawLock := func(i int) ([]byte, error) {
		if data, ok := locks[i]; ok {
			return data, nil
		}
		if !q.hasRun || i >= len(q.m.Projects) || q.m.Projects[i].Lock == nil {
			return nil, fs.ErrNotExist
		}
		lock := q.m.Projects[i].Lock
		data, err := q.load(lock.Path, lock.SHA256, copyByteLimit)
		if err != nil {
			fail(err)
			return nil, err
		}
		locks[i] = data
		return data, nil
	}
	in := evidence.Input{Findings: f, FindingsSHA256: findingsSHA, Project: project, RawLock: rawLock, Policy: versionPolicy,
		Graph: func(i int) *facts.Graph {
			data, err := rawLock(i)
			if err != nil {
				return nil
			}
			var declarations []byte
			if input := q.m.Projects[i].YarnDeclarations; input != nil {
				if declarations, err = q.load(input.Path, input.SHA256, copyFileLimit); err != nil {
					fail(err)
					return nil
				}
			}
			return nodeLockGraph(f.Projects[i], data, declarations)
		},
		Overrides: func(i int) ([]string, bool) {
			names, captured, err := q.overrides(i)
			if err != nil {
				fail(err)
			}
			return names, captured
		}}
	switch {
	case q.hasRun && q.m.Remediation != nil:
		in.RemediationSHA256 = q.m.Remediation.SHA256
	case !q.hasRun && f.Remediation != nil:
		in.RemediationSHA256 = f.Remediation.SHA256
	}
	if companion != nil && len(companion.Projects) > 0 {
		in.Copies = companion.Projects
	}
	if q.hasRun {
		if in.Run, err = q.evidenceRun(); err != nil {
			return evidence.Evidence{}, err
		}
		in.RawPass = func(i int, scope string) ([]byte, error) {
			for _, pass := range q.m.Projects[i].Passes {
				if pass.Scope == scope {
					return q.load(pass.Input.Path, pass.Input.SHA256, copyByteLimit)
				}
			}
			return nil, fs.ErrNotExist
		}
	}
	e, err := evidence.Build(in)
	if err == nil {
		err = lockErr
	}
	return e, err
}

// overrides names the packages project i's saved declarations pin by an override, captured or
// not, and reports false when the bundle holds no declarations file for it. A Yarn project's
// understood resolutions are its overrides.
func (q *queryBundle) overrides(i int) ([]string, bool, error) {
	if q.hasRun && i < len(q.m.Projects) && q.m.Projects[i].YarnDeclarations != nil {
		input := q.m.Projects[i].YarnDeclarations
		data, err := q.load(input.Path, input.SHA256, copyFileLimit)
		if err != nil {
			return nil, false, err
		}
		declarations, err := yarnlock.ReadDeclarations(data)
		if err != nil {
			return nil, true, nil
		}
		return slices.Sorted(maps.Keys(declarations.Resolutions)), true, nil
	}
	if !q.hasRun || i >= len(q.m.Projects) || q.m.Projects[i].CopyDeclarations == nil {
		return nil, false, nil
	}
	input := q.m.Projects[i].CopyDeclarations
	data, err := q.load(input.Path, input.SHA256, copyFileLimit)
	if err != nil {
		return nil, false, err
	}
	declarations, ok := loadCopyDeclarations(data)
	if !ok {
		return nil, true, nil
	}
	return append(slices.Sorted(maps.Keys(declarations.Overrides)), declarations.UncapturedOverrides...), true, nil
}

// findingsDigest is the SHA-256 of the findings file loadFindings reads.
func (q *queryBundle) findingsDigest() (string, error) {
	name, sum := advisoryEvidencePath, ""
	if q.hasRun && q.m.AdvisoryEvidence != nil {
		name, sum = q.m.AdvisoryEvidence.Path, q.m.AdvisoryEvidence.SHA256
	}
	if sum != "" {
		return sum, nil
	}
	data, err := q.load(name, "", schema.FindingsLimit)
	if err != nil {
		return "", err
	}
	return digest(data), nil
}

// evidenceRun is the part of raw/run.json the evidence builder reads.
func (q *queryBundle) evidenceRun() (*evidence.Run, error) {
	run := &evidence.Run{Mode: q.m.Mode, Cache: q.m.Cache}
	for _, l := range q.m.ExcludedLocks {
		run.ExcludedLocks = append(run.ExcludedLocks, evidence.RunExcludedLock{Owner: l.Owner, Member: l.Member, Path: l.Path,
			Size: l.Size, SHA256: l.SHA256, DeclaredNotLocked: l.DeclaredNotLocked})
	}
	for _, p := range q.m.Projects {
		rp := evidence.RunProject{PerInput: len(p.Python) > 0}
		for _, d := range p.ManifestDrift {
			rp.Drift = append(rp.Drift, evidence.Drift{Manifest: d.Manifest, Name: d.Name, Range: d.Range})
		}
		for _, pass := range p.Passes {
			rp.Passes = append(rp.Passes, evidence.Pass{Scope: pass.Scope, Exit: pass.Exit, Reason: pass.Reason, SHA256: pass.Input.SHA256})
		}
		run.Projects = append(run.Projects, rp)
	}
	var side compare.Side
	if err := loadComparisonContext(q, q.m, &side); err != nil {
		return nil, err
	}
	if c := side.Capture; c != nil {
		run.Capture = &evidence.Capture{InputsStable: c.Observed.InputsStable, FeedFixtureSHA256: c.Observed.FeedFixtureSHA256}
	}
	return run, nil
}
