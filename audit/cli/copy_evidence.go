package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/parse/yarn"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

const (
	companionName = "remediation.json"
	rawCompanion  = "raw/" + companionName
	copySource    = "declarations.json"
	copyRole      = "declarations"
	copyByteLimit = 64 << 20
	copyFileLimit = 1 << 20
	// prettyCompanionLimit bounds the bytes read of an indented companion whose compact form
	// is within copyByteLimit.
	prettyCompanionLimit = 4 * copyByteLimit
)

// companionLimit is the compact-byte limit deriveCopies applies; tests lower it.
var companionLimit = copyByteLimit

type copyCompanion struct {
	Schema string `json:"schema"`
	// CandidateEvaluationVersion repeats the raw manifest's evaluator version, so a reader of
	// the companion alone can tell which evaluator produced the recommendations.
	CandidateEvaluationVersion *int                      `json:"candidate_evaluation_version,omitempty"`
	Projects                   []facts.ProjectCopies     `json:"projects"`
	Candidates                 []facts.ProjectCandidates `json:"candidates,omitempty"`
}

type copyDeclarations struct {
	PNPMOverridesChecked bool              `json:"pnpm_overrides_checked,omitempty"`
	Environment          map[string]string `json:"environment,omitempty"`
	// EnvironmentSources records where each bound runtime came from: "pin", "engines",
	// "ancestor-pin:<dir>" or "ancestor-engines:<dir>" (dir relative to the target, "." for the root).
	EnvironmentSources map[string]string `json:"environment_sources,omitempty"`
	PublicRegistry     bool              `json:"public_registry"`
	Overrides          map[string]string `json:"overrides,omitempty"`
	// ReleaseAge is the package manager's minimum release age, which holds a release published
	// too recently from every target.
	ReleaseAge *releaseAgeDeclaration `json:"release_age,omitempty"`
	// ReleaseAgeChecked marks a declaration file whose release age was read; without it an
	// absent ReleaseAge (from an earlier build) means the policy was not captured.
	ReleaseAgeChecked bool `json:"release_age_checked,omitempty"`
	// UncapturedOverrides names packages that a scoped or nested npm override may pin to a
	// version Audit does not model. Their copies are held as unverified overrides; the rest
	// of the project is still assessed.
	UncapturedOverrides []string `json:"uncaptured_overrides,omitempty"`
	Reasons             []string `json:"reasons,omitempty"`
	// Peers holds the peerDependencies of each pnpm member directory ("." is the project root):
	// true for a name no other section declares. The lockfile lists such a peer as a production
	// dependency. PeersIncomplete marks a manifest that could not be read. Without either the
	// project declares no peer, or an earlier build captured it.
	Peers           map[string]map[string]bool `json:"peers,omitempty"`
	PeersIncomplete bool                       `json:"peers_incomplete,omitempty"`
}

func (b *bundle) captureCopyDeclarations(target string, candidates bool) {
	root, err := os.OpenRoot(target)
	if err != nil {
		return
	}
	defer root.Close()
	for i := range b.Manifest.Projects {
		pr := &b.Manifest.Projects[i]
		p := pr.Project
		if pr.Lock == nil || !model.NodeEcosystem(p.Ecosystem) {
			continue
		}
		declarations := copyDeclarations{PublicRegistry: freshness.PublicRegistryFor(b.vars, filepath.Join(target, p.Dir), p.Ecosystem)}
		if candidates {
			declarations.readNodeTarget(root, p.Dir, len(p.Workspaces) <= 1)
		}
		// Rule: the release-age policy is captured in every run, with or without remediation facts.
		if p.Ecosystem == model.EcosystemYarn {
			// prepareYarn read it when the lockfile was saved and stated its limits; Yarn's
			// resolutions are saved with its declarations (D-8).
			if age := b.yarnReleaseAge[i]; age != nil {
				declarations.ReleaseAge, declarations.ReleaseAgeChecked = age.ReleaseAge, age.ReleaseAgeChecked
			}
		} else {
			declarations.readReleaseAge(root, p)
		}
		if p.Ecosystem == "npm" {
			declarations.readOverrides(root, path.Join(p.Dir, "package.json"))
		}
		if p.Ecosystem == model.EcosystemPNPM {
			declarations.readPeers(root, p)
		}
		if candidates && p.Ecosystem == "pnpm" {
			declarations.readPNPMOverrides(root, p, b.Raw[pr.Lock.Path])
		}
		data, err := json.Marshal(declarations)
		if err == nil {
			pr.CopyDeclarations = b.addRaw(i, copySource, copyRole, data)
		}
	}
}

// readPeers records the peerDependencies of a pnpm project's root and member manifests.
func (d *copyDeclarations) readPeers(root *os.Root, p model.Project) {
	for _, member := range slices.Compact(slices.Sorted(slices.Values(append([]string{"."}, p.Workspaces...)))) {
		var manifest struct {
			Dependencies map[string]json.RawMessage `json:"dependencies"`
			Optional     map[string]json.RawMessage `json:"optionalDependencies"`
			Development  map[string]json.RawMessage `json:"devDependencies"`
			Peer         map[string]json.RawMessage `json:"peerDependencies"`
		}
		name := path.Join(p.Dir, member, "package.json")
		info, err := root.Lstat(name)
		if err != nil || !info.Mode().IsRegular() || info.Size() > copyFileLimit {
			d.PeersIncomplete = true
			continue
		}
		data, err := root.ReadFile(name)
		if err != nil || len(data) > copyFileLimit || json.Unmarshal(data, &manifest) != nil {
			d.PeersIncomplete = true
			continue
		}
		for peer := range manifest.Peer {
			if !model.IsNPMPackageName(peer) {
				continue
			}
			only := true
			for _, section := range []map[string]json.RawMessage{manifest.Dependencies, manifest.Optional, manifest.Development} {
				if _, declared := section[peer]; declared {
					only = false
				}
			}
			if d.Peers == nil {
				d.Peers = map[string]map[string]bool{}
			}
			if d.Peers[member] == nil {
				d.Peers[member] = map[string]bool{}
			}
			d.Peers[member][peer] = only
		}
	}
}

func (d *copyDeclarations) readOverrides(root *os.Root, name string) {
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > copyFileLimit {
		d.Reasons = []string{"declarations_unavailable"}
		return
	}
	f, err := root.Open(name)
	if err != nil {
		d.Reasons = []string{"declarations_unavailable"}
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, copyFileLimit+1))
	var manifest struct {
		Overrides map[string]json.RawMessage `json:"overrides"`
	}
	if err != nil || len(data) > copyFileLimit || json.Unmarshal(data, &manifest) != nil {
		d.Reasons = []string{"declarations_unavailable"}
		return
	}
	uncaptured := map[string]bool{}
	for key, raw := range manifest.Overrides {
		var selector string
		if model.IsNPMPackageName(key) && json.Unmarshal(raw, &selector) == nil && safeOverride(selector) {
			if d.Overrides == nil {
				d.Overrides = map[string]string{}
			}
			d.Overrides[key] = selector
			continue
		}
		if !scopedOverride(key, raw, uncaptured) {
			d.Reasons = []string{"overrides_incompletely_captured"}
		}
	}
	d.UncapturedOverrides = slices.Sorted(maps.Keys(uncaptured))
}

// scopedOverride records the packages that an npm override Audit does not model can pin: a
// key limited to a version range, such as `lru-cache@^11`, or an object scoped to a parent's
// subtree. A `$name` value is held too: npm forces every copy of the key's package in the tree
// onto the root's declared spec, whatever the lock currently resolves. It reports false for any shape npm does not
// define, which holds the whole project.
func scopedOverride(key string, raw json.RawMessage, uncaptured map[string]bool) bool {
	name := overrideName(key)
	if name == "" {
		return false
	}
	var selector string
	if json.Unmarshal(raw, &selector) == nil {
		if selector == "" || len(selector) > 256 || model.HasFilePath(selector) {
			return false
		}
		uncaptured[name] = true
		return true
	}
	var nested map[string]json.RawMessage
	if json.Unmarshal(raw, &nested) != nil || len(nested) == 0 {
		return false
	}
	for child, value := range nested {
		if child == "." {
			child = name
		}
		if !scopedOverride(child, value, uncaptured) {
			return false
		}
	}
	return true
}

// overrideName returns the package an npm override key names, without its version range.
func overrideName(key string) string {
	if model.IsNPMPackageName(key) {
		return key
	}
	at := strings.LastIndexByte(key, '@')
	if at <= 0 || !model.IsNPMPackageName(key[:at]) {
		return ""
	}
	if _, supported := npm.MatchRange("0.0.0", key[at+1:]); !supported {
		return ""
	}
	return key[:at]
}

func safeOverride(selector string) bool {
	if selector == "" || len(selector) > 256 || model.HasFilePath(selector) {
		return false
	}
	_, supported := npm.MatchRange("0.0.0", selector)
	return supported
}

func loadCopyDeclarations(data []byte) (copyDeclarations, bool) {
	var d copyDeclarations
	reader := json.NewDecoder(bytes.NewReader(data))
	reader.DisallowUnknownFields()
	if len(data) > copyFileLimit || reader.Decode(&d) != nil || reader.Decode(new(any)) != io.EOF {
		return d, false
	}
	for key, version := range d.Environment {
		switch key {
		case "node":
			if !model.IsStableVersion(version) {
				return d, false
			}
		case "os", "cpu":
			if !nodePlatformToken.MatchString(version) {
				return d, false
			}
		default:
			return d, false
		}
	}
	for key, source := range d.EnvironmentSources {
		if _, bound := d.Environment[key]; !bound || key != "node" || !validEnvironmentSource(source) {
			return d, false
		}
	}
	for name, value := range d.Overrides {
		if !model.IsNPMPackageName(name) || !safeOverride(value) {
			return d, false
		}
	}
	if !validReleaseAge(d.ReleaseAge) {
		return d, false
	}
	for dir, peers := range d.Peers {
		if !filepath.IsLocal(dir) {
			return d, false
		}
		for name := range peers {
			if !model.IsNPMPackageName(name) {
				return d, false
			}
		}
	}
	for i, name := range d.UncapturedOverrides {
		if !model.IsNPMPackageName(name) || i > 0 && d.UncapturedOverrides[i-1] >= name {
			return d, false
		}
	}
	return d, len(d.Reasons) == 0 || len(d.Reasons) == 1 &&
		(d.Reasons[0] == "declarations_unavailable" || d.Reasons[0] == "overrides_incompletely_captured")
}

func nodeCopies(ecosystem string) bool { return ecosystem == "npm" || ecosystem == "pnpm" }

// readNodeGraph builds a Node project's copy graph from its saved lockfile: npm and pnpm from
// the lockfile and the members, Yarn from the lockfile and its saved declarations (D-7).
func readNodeGraph(p model.Project, lock, yarnDeclarations []byte) (facts.Graph, error) {
	switch p.Ecosystem {
	case model.EcosystemNPM:
		return npm.CopyGraph(lock, p.Workspaces)
	case model.EcosystemPNPM:
		return pnpm.CopyGraph(lock, p.Workspaces)
	case model.EcosystemYarn:
		return yarn.CopyGraph(lock, yarnDeclarations)
	}
	return facts.Graph{}, errors.New("not a Node project")
}

// nodeLockGraph parses a Node project's saved lock into its copy graph; nil for another
// ecosystem or a lock that does not parse.
func nodeLockGraph(p model.Project, lock, yarnDeclarations []byte) *facts.Graph {
	if graph, err := readNodeGraph(p, lock, yarnDeclarations); err == nil {
		return &graph
	}
	return nil
}

// yarnDeclarationBytes is a project's saved Yarn declarations, nil for another ecosystem.
func (b bundle) yarnDeclarationBytes(i int) []byte {
	if input := b.Manifest.Projects[i].YarnDeclarations; input != nil {
		return b.Raw[input.Path]
	}
	return nil
}

func (b bundle) assessProjectCopies(i int, p model.Project, scope string) (facts.ProjectCopies, *facts.Graph) {
	empty := facts.ProjectCopies{Dir: p.Dir, Ecosystem: p.Ecosystem, Copies: []facts.Copy{}, Records: []facts.RecordCopies{}}
	switch {
	case p.Status == "excluded":
		empty.Status = "not_requested"
		return empty, nil
	case !model.NodeEcosystem(p.Ecosystem):
		empty.Status, empty.Reasons = "unsupported", []string{"ecosystem"}
		return empty, nil
	case b.Manifest.Projects[i].Lock == nil:
		empty.Status, empty.Reasons = "partial", []string{"lockfile_unavailable"}
		empty.MemberReason = unavailableMemberReason(p, "lockfile unavailable")
		return empty, nil
	}
	pr := b.Manifest.Projects[i]
	data := b.Raw[pr.Lock.Path]
	graph, err := readNodeGraph(p, data, b.yarnDeclarationBytes(i))
	if errors.Is(err, npm.ErrCopyLockVersion) {
		empty.Status, empty.Reasons = "unsupported", []string{"lockfile_v1"}
		empty.MemberReason = unavailableMemberReason(p, "npm v1 lockfile has no member graph")
		return empty, nil
	}
	if errors.Is(err, pnpm.ErrCopyLockVersion) {
		empty.Status, empty.Reasons = "unsupported", []string{"lockfile_version"}
		empty.MemberReason = unavailableMemberReason(p, "unsupported lockfile version")
		return empty, nil
	}
	if err != nil {
		empty.Status, empty.Reasons = "partial", []string{"lockfile_graph_unavailable"}
		empty.MemberReason = unavailableMemberReason(p, "lockfile graph unavailable")
		return empty, nil
	}
	declarations := copyDeclarations{}
	if input := pr.CopyDeclarations; input != nil {
		declarations, _ = loadCopyDeclarations(b.Raw[input.Path])
	}
	overrides, _ := b.nodeOverrides(i, p, declarations)
	// An npm or pnpm override names the package a copy is; a Yarn resolution names the declared
	// name, so it binds only the copies an edge of that name reaches, never an alias (D-8).
	selectors := map[string][]string{}
	for _, edge := range graph.Edges {
		if edge.To != "" && p.Ecosystem == model.EcosystemYarn {
			selectors[edge.To] = append(selectors[edge.To], edge.Name)
		}
	}
	for location, node := range graph.Nodes {
		node.Public = node.Public && declarations.PublicRegistry
		names := []string{node.Name}
		if p.Ecosystem == model.EcosystemYarn {
			names = slices.Compact(slices.Sorted(slices.Values(selectors[location])))
			node.OverridesByEdgeName = true
		}
		for _, name := range names {
			if selector := overrides[name]; selector != "" {
				node.Override = &facts.Override{Source: "package.json", Selector: name, Range: selector}
				break
			} else if slices.Contains(declarations.UncapturedOverrides, name) {
				node.Override = &facts.Override{Source: "package.json", Selector: name}
			}
		}
		graph.Nodes[location] = node
	}
	assessment := facts.Assess(graph, p, scope, b.nodeExact(i, p, scope, graph), npm.MatchRange)
	if len(declarations.Reasons) != 0 {
		assessment.Status, assessment.Complete = "partial", false
		assessment.Reasons = append(assessment.Reasons, declarations.Reasons...)
		slices.Sort(assessment.Reasons)
		assessment.Reasons = slices.Compact(assessment.Reasons)
	}
	return assessment, &graph
}

func unavailableMemberReason(p model.Project, reason string) string {
	if len(p.Workspaces) > 1 {
		return reason
	}
	return ""
}

// nodeOverrides returns a Node project's understood overrides, keyed by the name they bind, and
// whether an override was not understood: npm's and pnpm's from the copy declarations, Yarn's
// root resolutions from its own declarations (D-8).
func (b bundle) nodeOverrides(i int, p model.Project, declarations copyDeclarations) (map[string]string, bool) {
	if p.Ecosystem != model.EcosystemYarn {
		return declarations.Overrides, false
	}
	saved, err := yarnlock.ReadDeclarations(b.yarnDeclarationBytes(i))
	if err != nil {
		return nil, true
	}
	return saved.Resolutions, saved.ResolutionsIncomplete
}

// nodeExact maps each affected copy to the advisories the audit tool names for its exact name
// and version: npm's saved pass, or OSV-Scanner's records for Yarn; nil for pnpm, whose copies
// are decided by range.
func (b bundle) nodeExact(i int, p model.Project, scope string, graph facts.Graph) map[string][]string {
	if p.Ecosystem == model.EcosystemYarn {
		return yarn.ExactCopyAdvisories(p.Libraries, graph)
	}
	if p.Ecosystem != "npm" {
		return nil
	}
	passScope := "all"
	if scope == "prod" {
		passScope = "prod"
	}
	for _, pass := range b.Manifest.Projects[i].Passes {
		if pass.Scope == passScope && pass.Reason == "" {
			return npm.ExactCopyAdvisories(b.Raw[pass.Input.Path], graph)
		}
	}
	return nil
}

func (b bundle) deriveCopies(f *model.Findings) ([]byte, *evaluationTrace, error) {
	var trace *evaluationTrace
	if b.candidates != nil && b.candidates.trace {
		trace = newEvaluationTrace()
	}
	// collect references copy IDs in a project's candidates and moves their ledger out.
	collect := func(candidates *facts.ProjectCandidates, assessment facts.ProjectCopies) {
		ids := copyIDs(assessment)
		if trace != nil {
			trace.collect(*candidates, ids)
		}
		referenceCopies(candidates, ids)
	}
	reference := &model.Remediation{Projects: []model.RemediationProject{}}
	companion := copyCompanion{Schema: model.RemediationSchema, Projects: []facts.ProjectCopies{}}
	f.Remediation = reference
	f.CandidateReport = nil
	available := false
	for i, p := range f.Projects {
		assessment, graph := b.assessProjectCopies(i, p, f.Scope)
		available = available || graph != nil
		status := model.RemediationProject{
			Dir: p.Dir, Ecosystem: p.Ecosystem, Copies: assessment.Status, Reasons: assessment.Reasons,
		}
		if b.candidates != nil {
			evaluationStart := b.run.now()
			status.Candidates = assessment.Status
			switch {
			case graph != nil:
				// No release is looked up for a copy no declared root reaches (facts.Unreached).
				reached := assessment
				reached.Copies = slices.DeleteFunc(slices.Clone(assessment.Copies), func(c facts.Copy) bool {
					return facts.Unreached(graph.Nodes[c.Location], p.Ecosystem)
				})
				b.candidates.prefetch(reached, *graph)
				var candidates facts.ProjectCandidates
				if b.candidates.evaluator == recommendationEvaluator {
					graphV2 := b.recommendationNodeGraph(i, p, *graph)
					updated := facts.Assess(graphV2, p, f.Scope, b.nodeExact(i, p, f.Scope, graphV2), npm.MatchRange)
					if !assessment.Complete {
						updated.Reasons = slices.Compact(slices.Sorted(slices.Values(append(updated.Reasons, assessment.Reasons...))))
						updated.Complete, updated.Status = false, "partial"
					}
					candidates = facts.EvaluateRecommendations(graphV2, p, updated, f.Scope, b.candidates, versionPolicy(p.Ecosystem))
					b.attachRuntime(i, p, &candidates)
					b.attachReleaseAge(i, p, &candidates)
					recordCandidateSources(&candidates, p, f.Run)
				} else {
					candidates = facts.EvaluateCandidates(*graph, p, assessment, f.Scope, b.candidates, npm.MatchRange)
				}
				status.Candidates = candidates.Status
				collect(&candidates, assessment)
				companion.Candidates = append(companion.Candidates, candidates)
			case b.candidates.evaluator == recommendationEvaluator && p.Status != "excluded" &&
				(p.Ecosystem == "python" || p.Ecosystem == "php" && p.Tool.Name == run.Composer):
				candidates := b.otherCandidateGraphs(i, p, f.Scope)
				recordCandidateSources(&candidates, p, f.Run)
				status.Candidates = candidates.Status
				collect(&candidates, assessment)
				companion.Candidates = append(companion.Candidates, candidates)
				available = true
			}
			b.run.addEvaluation(b.run.now().Sub(evaluationStart))
		}
		reference.Projects = append(reference.Projects, status)
		companion.Projects = append(companion.Projects, assessment)
		copyCounts := make(map[facts.RecordKey]int)
		for _, record := range assessment.Records {
			if record.Complete && record.Affected > 0 {
				copyCounts[record.Record] = record.Affected
			}
		}
		for i := range p.Libraries {
			l := &p.Libraries[i]
			l.AffectedCopies = nil
			if n := copyCounts[facts.RecordKey{Name: l.Name, Version: l.Version}]; n > 0 {
				l.AffectedCopies = &n
			}
		}
	}
	if !available {
		displayCandidates(f, nil)
		return nil, nil, nil
	}
	if b.candidates != nil && b.candidates.evaluator == recommendationEvaluator && len(companion.Candidates) > 0 {
		companion.CandidateEvaluationVersion = new(recommendationEvaluator)
	}
	// The limit is measured on the compact bytes, so --pretty never changes what is kept.
	data, err := encodeCompanion(companion, false)
	if err != nil {
		return nil, nil, err
	}
	if len(data) > companionLimit && len(companion.Candidates) > 0 {
		trace = nil
		companion.Candidates = nil
		for i := range reference.Projects {
			p := &reference.Projects[i]
			if p.Candidates == "computed" || p.Candidates == "partial" {
				p.Candidates = "partial"
				p.Reasons = append(p.Reasons, "candidate_companion_limit")
			}
		}
		data, err = encodeCompanion(companion, false)
		if err != nil {
			return nil, nil, err
		}
	}
	if len(data) > companionLimit {
		stripCopyCounts(f)
		for i := range reference.Projects {
			p := &reference.Projects[i]
			if p.Copies == "computed" || p.Copies == "partial" {
				p.Copies, p.Reasons = "partial", []string{"companion_limit"}
			}
		}
		return nil, nil, nil
	}
	if f.Run.PrettyOutput() {
		if data, err = encodeCompanion(companion, true); err != nil {
			return nil, nil, err
		}
	}
	displayCandidates(f, companion.Candidates)
	reference.Path, reference.Schema, reference.SHA256 = companionName, model.RemediationSchema, digest(data)
	return data, trace, nil
}

// encodeCompanion writes remediation.json compactly, or indented by two spaces, with one
// trailing newline.
func encodeCompanion(companion copyCompanion, pretty bool) ([]byte, error) {
	var data []byte
	var err error
	if pretty {
		data, err = json.MarshalIndent(companion, "", "  ")
	} else {
		data, err = json.Marshal(companion)
	}
	return append(data, '\n'), err
}

func stripCopyCounts(f *model.Findings) {
	for i := range f.Projects {
		for j := range f.Projects[i].Libraries {
			f.Projects[i].Libraries[j].AffectedCopies = nil
		}
	}
}

func (b bundle) restoreCopies(f model.Findings) (model.Findings, error) {
	if b.Manifest.Remediation == nil {
		if f.Remediation != nil {
			return model.Findings{}, errors.New("unexpected remediation evidence in the findings snapshot")
		}
		return f, nil
	}
	saved := f.Remediation
	data, _, err := b.deriveCopies(&f)
	mismatch := errors.New("remediation evidence does not match the audit inputs")
	if err != nil {
		return model.Findings{}, mismatch
	}
	// A re-evaluation runs another evaluator than the saved companion's, so it has nothing to match.
	if b.reevaluate {
		computeTotals(&f)
		return f, nil
	}
	if !b.oldLayout {
		data, err = preserveLegacyMemberEvidence(b.companionEvidence, data, f.Run.PrettyOutput())
		if err != nil {
			return model.Findings{}, mismatch
		}
		if f.Remediation != nil && f.Remediation.Path != "" {
			f.Remediation.SHA256 = digest(data)
		}
	}

	reference := func(r *model.Remediation) *model.Remediation {
		if r == nil || !b.oldLayout {
			return r
		}
		// The companion of an older build is re-encoded with new fields, so its digest changes.
		copied := *r
		copied.SHA256 = ""
		return &copied
	}
	if !reflect.DeepEqual(reference(f.Remediation), reference(b.Manifest.Remediation)) ||
		saved != nil && !reflect.DeepEqual(reference(saved), reference(f.Remediation)) {
		return model.Findings{}, mismatch
	}
	if b.oldLayout && !sameOldCompanion(b.companionEvidence, data) || !b.oldLayout && !bytes.Equal(b.companionEvidence, data) {
		return model.Findings{}, mismatch
	}
	computeTotals(&f)
	return f, nil
}

// preserveLegacyMemberEvidence verifies pre-attribution companions using their earlier wire
// format. A modern companion is always checked against the full re-derived member evidence.
func preserveLegacyMemberEvidence(saved, derived []byte, pretty bool) ([]byte, error) {
	if len(saved) == 0 || len(derived) == 0 || bytes.Equal(saved, derived) {
		return derived, nil
	}
	var previous, current copyCompanion
	if json.Unmarshal(saved, &previous) != nil || json.Unmarshal(derived, &current) != nil {
		return nil, errors.New("invalid companion")
	}
	for _, p := range previous.Projects {
		if p.MemberReason != "" || len(p.MemberClosures) > 0 || slices.ContainsFunc(p.Copies, func(c facts.Copy) bool { return len(c.Members) > 0 }) {
			return derived, nil
		}
	}
	for i := range current.Projects {
		p := &current.Projects[i]
		p.MemberClosures, p.MemberReason = nil, ""
		for j := range p.Copies {
			p.Copies[j].Members = nil
		}
	}
	return encodeCompanion(current, pretty)
}

// sameOldCompanion compares a companion an earlier build wrote with the re-derived one as
// decoded values, without the fields this build adds and the ledger it no longer writes.
func sameOldCompanion(saved, derived []byte) bool {
	if saved == nil || derived == nil {
		return saved == nil && derived == nil
	}
	derived, err := preserveLegacyMemberEvidence(saved, derived, false)
	if err != nil {
		return false
	}
	var old, current any
	if json.Unmarshal(saved, &old) != nil || json.Unmarshal(derived, &current) != nil {
		return false
	}
	return reflect.DeepEqual(withoutKeys(old, "ledger"), withoutKeys(current, "copy", "covered_copies", "anchor", "anchor_fallback", "copy-id"))
}

// withoutKeys removes the named members at any depth; "copy-id" removes the id of each
// projects[].copies[] entry, the only id this build adds.
func withoutKeys(value any, keys ...string) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, member := range v {
			if slices.Contains(keys, key) {
				continue
			}
			if key == "projects" && slices.Contains(keys, "copy-id") {
				member = withoutCopyIDs(member)
			}
			out[key] = withoutKeys(member, keys...)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = withoutKeys(item, keys...)
		}
		return out
	default:
		return value
	}
}

func withoutCopyIDs(projects any) any {
	list, _ := projects.([]any)
	for _, project := range list {
		entry, _ := project.(map[string]any)
		copies, _ := entry["copies"].([]any)
		for _, c := range copies {
			if object, ok := c.(map[string]any); ok {
				delete(object, "id")
			}
		}
	}
	return projects
}

func checkCompanionForReport(out string, f *model.Findings) {
	record := f.Remediation
	if record == nil {
		return
	}
	if record.Path == "" {
		displayCandidates(f, nil)
		return
	}
	limit := int64(copyByteLimit)
	if f.Run.PrettyOutput() {
		limit = prettyCompanionLimit
	}
	info, err := os.Lstat(filepath.Join(out, companionName))
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		f.CopyDetailsUnavailable = true
		return
	}
	data, err := boundedRawFile(out, companionName, limit)
	var companion copyCompanion
	if err != nil || int64(len(data)) > limit || digest(data) != record.SHA256 ||
		json.Unmarshal(data, &companion) != nil || companion.Schema != model.RemediationSchema ||
		len(companion.Projects) != len(record.Projects) {
		f.CopyDetailsUnavailable = true
		return
	}
	for i, p := range companion.Projects {
		expected := record.Projects[i]
		reasons := slices.DeleteFunc(slices.Clone(expected.Reasons), func(r string) bool { return r == "candidate_companion_limit" })
		if p.Dir != expected.Dir || p.Ecosystem != expected.Ecosystem ||
			p.Status != expected.Copies || !slices.Equal(p.Reasons, reasons) {
			f.CopyDetailsUnavailable = true
			return
		}
	}
	if slices.ContainsFunc(companion.Candidates, func(c facts.ProjectCandidates) bool { return c.Recommendations != nil }) {
		b, savedErr := readBundle(filepath.Join(out, "raw"))
		if savedErr != nil || !reflect.DeepEqual(b.Manifest.Remediation, record) {
			f.CopyDetailsUnavailable = true
			return
		}
		validated, replayErr := b.replay()
		if replayErr != nil {
			f.CopyDetailsUnavailable = true
			return
		}
		f.CandidateReport = validated.CandidateReport
		// Rule: the plan notes of the library table come from the companion's plans, as the run
		// sets them, so report re-renders the run's own report.html.
		planTargets(f, companion.Candidates)
		return
	}
	displayCandidates(f, companion.Candidates)
}
