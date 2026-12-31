package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/composer"
	"github.com/zazzcode/zazzles/audit/internal/parse/python"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// compareUsage is the command line of audit compare.
const compareUsage = "usage: audit compare --before DIR --after DIR [--parent DIR] [--objective FILE] [--format summary|jsonl|evidence|html] [--row ID] [--advisory ID | --library NAME[@ECOSYSTEM]]"

// objectiveLimit bounds the objective file a caller supplies.
const objectiveLimit = 1 << 20

// compareCommand compares two saved bundles. It reads only the two bundles and the objective,
// never writes a file, runs no tool and constructs no network transport. Output is computed in
// full before the first byte is written.
func compareCommand(args []string, stdout, stderr io.Writer) int {
	fs := flags("compare", stderr)
	var before, after, parent, objective, format, row, advisory, library string
	fs.StringVar(&before, "before", "", "baseline bundle directory (required)")
	fs.StringVar(&after, "after", "", "candidate bundle directory (required)")
	fs.StringVar(&parent, "parent", "", "with --format evidence or html, the intermediate bundle of a chain: before, parent, after")
	fs.StringVar(&objective, "objective", "", "objective JSON file keyed to the baseline")
	fs.StringVar(&format, "format", "summary", "summary, jsonl, evidence or html")
	fs.StringVar(&row, "row", "", "print one detail row by ID")
	fs.StringVar(&advisory, "advisory", "", "with --format evidence or html, print the tracking of one advisory ID or alias")
	fs.StringVar(&library, "library", "", "with --format evidence or html, print the tracking of one library, NAME[@ECOSYSTEM]")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		if errors.Is(err, flag.ErrHelp) && helpFlag(args[0]) {
			fmt.Fprintln(stderr, compareUsage)
			return exitOK
		}
		return compareFailure(stderr, usageFailure("usage", compareUsage))
	}
	if err := validateCompareFlags(fs, before, after, parent, format, row, advisory, library); err != nil {
		return compareFailure(stderr, err)
	}
	var o *compare.Objective
	var canonical []byte
	if objective != "" {
		data, err := readLimited(objective, objectiveLimit)
		if errors.Is(err, errObjectiveLimit) {
			// Over-limit input is an input failure (exit 3), not a malformed argument.
			return compareFailure(stderr, bundleFailure("objective_limit", entry{"limit", objectiveLimit}))
		}
		if err != nil {
			return compareFailure(stderr, usageFailure("objective_unreadable", err.Error()))
		}
		parsed, c, err := compare.ParseObjective(data)
		if err != nil {
			return compareFailure(stderr, objectiveFailure(err))
		}
		o, canonical = &parsed, c
	}
	bs, err := loadSide(before)
	if err != nil {
		return compareFailure(stderr, sideFailure("before", err))
	}
	as, err := loadSide(after)
	if err != nil {
		return compareFailure(stderr, sideFailure("after", err))
	}
	if parent != "" {
		// The parent is validated like the other sides before any comparison runs.
		if _, err := loadSide(parent); err != nil {
			return compareFailure(stderr, sideFailure("parent", err))
		}
	}
	// The objective is resolved against the baseline before the steps of a chain are computed.
	pair, err := bindSides(bs, as, o, canonical)
	if err != nil {
		return compareFailure(stderr, err)
	}
	var steps []computed
	if parent != "" {
		if steps, err = chainSteps(before, parent, after); err != nil {
			return compareFailure(stderr, err)
		}
	}
	delta, result, err := comparePair(pair, steps...)
	if err != nil {
		return compareFailure(stderr, err)
	}
	var out bytes.Buffer
	switch {
	case evidenceFormat(format):
		req := evidenceRequest{before: before, after: after, parent: parent, format: format, advisory: advisory, library: library}
		data, err := comparisonEvidence(req, computed{pair, delta, result}, steps...)
		if err != nil {
			return compareFailure(stderr, err)
		}
		out.Write(data)
	case row != "":
		line, ok := result.Row(row)
		if !ok {
			return compareFailure(stderr, &queryError{exit: exitUsage, object: object{{"error", "unknown_row"}, {"row", truncateText(row, 80)},
				{"message", "no detail row of this comparison has that ID"}}})
		}
		out.Write(line)
		out.WriteByte('\n')
	case format == "jsonl":
		out.Write(result.SummaryLine())
		out.WriteByte('\n')
		for _, line := range result.Lines {
			out.Write(line)
			out.WriteByte('\n')
		}
	default:
		out.Write(result.SummaryLine())
		out.WriteByte('\n')
	}
	if _, err := stdout.Write(out.Bytes()); err != nil {
		return operational(stderr, err)
	}
	return exitOK
}

// validateCompareFlags checks audit compare's flag combinations: which flags are required,
// which need a format or a value, and which exclude each other.
func validateCompareFlags(fs *flag.FlagSet, before, after, parent, format, row, advisory, library string) error {
	switch {
	case before == "" || after == "":
		return usageFailure("usage", "--before and --after are required")
	case format != "summary" && format != "jsonl" && !evidenceFormat(format):
		return usageFailure("usage", "--format is summary, jsonl, evidence or html")
	case row != "" && explicitlySet(fs, "format"):
		return usageFailure("usage", "--row prints one detail object and takes no --format")
	case explicitlySet(fs, "parent") && (row != "" || !evidenceFormat(format)):
		return usageFailure("usage", "--parent needs --format evidence or html and takes no --row")
	case explicitlySet(fs, "parent") && parent == "":
		return usageFailure("usage", "--parent needs a value")
	case explicitlySet(fs, "advisory") && explicitlySet(fs, "library"):
		return usageFailure("usage", "--advisory and --library exclude each other")
	case (explicitlySet(fs, "advisory") || explicitlySet(fs, "library")) && (row != "" || !evidenceFormat(format)):
		return usageFailure("usage", "--advisory and --library need an explicit --format evidence or html and take no --row")
	case explicitlySet(fs, "advisory") && advisory == "" || explicitlySet(fs, "library") && library == "":
		return usageFailure("usage", "--advisory and --library need a value")
	}
	return nil
}

// runCompare binds, compares and renders two loaded sides.
func runCompare(before, after *compare.Side, o *compare.Objective, canonical []byte) (*compare.Result, error) {
	_, _, result, err := runCompareDelta(before, after, o, canonical)
	return result, err
}

// runCompareDelta binds, compares and renders two loaded sides, and returns the bound pair and
// the computed delta the comparison evidence reads beside the rendered result.
func runCompareDelta(before, after *compare.Side, o *compare.Objective, canonical []byte) (*compare.Pair, *compare.Delta, *compare.Result, error) {
	pair, err := bindSides(before, after, o, canonical)
	if err != nil {
		return nil, nil, nil, err
	}
	delta, result, err := comparePair(pair)
	return pair, delta, result, err
}

func bindSides(before, after *compare.Side, o *compare.Objective, canonical []byte) (*compare.Pair, error) {
	pair, err := compare.Bind(before, after, o, canonical)
	if err != nil {
		var ie *compare.InputError
		if errors.As(err, &ie) {
			return nil, bundleFailure(ie.Code, entry{"message", ie.Message})
		}
		return nil, objectiveFailure(err)
	}
	return pair, nil
}

// comparePair compares and renders a bound pair. With the two steps of a chain, the pair is its
// whole stack.
func comparePair(pair *compare.Pair, steps ...computed) (*compare.Delta, *compare.Result, error) {
	var delta *compare.Delta
	var err error
	if len(steps) == 2 {
		delta, err = compare.CompareChain(pair, steps[0].delta, steps[1].delta)
	} else {
		delta, err = compare.Compare(pair)
	}
	if err != nil {
		return nil, nil, bundleFailure("comparison_failed", entry{"message", err.Error()})
	}
	result, err := compare.Render(delta)
	if err != nil {
		var le *compare.LimitError
		if errors.As(err, &le) {
			return nil, nil, bundleFailure("comparison_limit", entry{"message", le.Message})
		}
		return nil, nil, err
	}
	return delta, result, nil
}

func compareFailure(stderr io.Writer, err error) int {
	var qe *queryError
	if !errors.As(err, &qe) {
		qe = bundleFailure("unreadable", entry{"message", err.Error()})
	}
	if qe.report != nil {
		// A bounded diagnostic: the first invalid file of the validation report.
		for _, line := range qe.report {
			if line.obj.get("error") != nil {
				qe = &queryError{exit: qe.exit, object: append(object{{"error", "invalid"}}, line.obj...)}
				break
			}
		}
	}
	fmt.Fprintln(stderr, truncateText(qe.Error(), 2048))
	return qe.exit
}

func sideFailure(side string, err error) error {
	var qe *queryError
	if errors.As(err, &qe) {
		if qe.report == nil {
			qe.object = append(object{{"side", side}}, qe.object...)
		}
		return qe
	}
	return bundleFailure("unreadable", entry{"side", side}, entry{"message", err.Error()})
}

func objectiveFailure(err error) error {
	var oe *compare.ObjectiveError
	if errors.As(err, &oe) {
		exit := exitUsage
		if oe.Code == compare.ObjectiveUnsupported {
			exit = exitNotClean
		}
		return &queryError{exit: exit, object: object{{"error", oe.Code}, {"message", truncateText(oe.Message, 512)}}}
	}
	return bundleFailure("unreadable", entry{"message", err.Error()})
}

func truncateText(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "…"
}

var errObjectiveLimit = errors.New("the objective exceeds its byte limit")

func readLimited(name string, limit int64) ([]byte, error) {
	f, err := openRegular(os.Lstat, os.Open, name)
	if err != nil {
		return nil, errors.New("the objective is not a readable regular file")
	}
	defer f.Close()
	data, err := readBounded(f, limit)
	if errors.Is(err, errFileLimit) {
		return nil, errObjectiveLimit
	}
	if err != nil {
		return nil, errors.New("the objective cannot be read")
	}
	return data, nil
}

// loadSide validates one bundle with the query validator and reads the evidence a comparison
// consumes, every file bounded and checked against its recorded digest.
func loadSide(dir string) (*compare.Side, error) {
	q, err := openQuery(dir)
	if err != nil {
		return nil, err
	}
	defer q.close()
	// A bundle without raw/run.json is the findings-only legacy case that query reads but does not
	// fully validate; its findings and companion are checked by the loaders below.
	if q.hasRun {
		if _, err := q.validate(queryOptions{}); err != nil {
			return nil, err
		}
	}
	f, err := q.loadFindings()
	if err != nil {
		return nil, err
	}
	side := &compare.Side{AuditVersion: f.AuditVersion, Scope: f.Scope, FailOn: f.FailOn, AdvisoryDetails: f.AdvisoryDetails,
		DiscoveryIncomplete: f.DiscoveryIncomplete, DiscoveryUnlocated: f.DiscoveryIncomplete && !run.DiscoveryGapsNamed(f.Limits)}
	findingsRef, err := readFindingsEvidence(q)
	if err != nil {
		return nil, err
	}
	side.Evidence = append(side.Evidence, findingsRef)
	if f.Run != nil && f.Run.Options != nil {
		side.EcosystemFilter = f.Run.Options.Ecosystems
	}
	if !q.hasRun {
		return loadFindingsOnlySide(q, f, side, findingsRef)
	}
	return loadManifestSide(dir, q, f, side, findingsRef)
}

// readFindingsEvidence reads the findings file a comparison cites, by manifest digest when run.json records one.
func readFindingsEvidence(q *queryBundle) (compare.Evidence, error) {
	findingsName := advisoryEvidencePath
	findingsBytes, err := q.files.Read(findingsName, schema.FindingsLimit)
	if q.hasRun && q.m.AdvisoryEvidence != nil {
		findingsName = q.m.AdvisoryEvidence.Path
		findingsBytes, err = q.load(findingsName, q.m.AdvisoryEvidence.SHA256, schema.FindingsLimit)
	}
	if err != nil {
		return compare.Evidence{}, fileFailure(findingsName, err)
	}
	return compare.Evidence{Path: findingsName, SHA256: digest(findingsBytes)}, nil
}

// loadFindingsOnlySide completes a side from a legacy bundle that has findings.json but no raw/run.json.
func loadFindingsOnlySide(q *queryBundle, f model.Findings, side *compare.Side, findingsRef compare.Evidence) (*compare.Side, error) {
	side.Provenance = compare.ProvenanceFiles
	side.Downgrades = append(side.Downgrades, "findings_only")
	if f.Remediation != nil && f.Remediation.Path == companionName {
		// loadCompanion checks the companion against the digest findings.json records.
		if _, err := q.loadCompanion(); err != nil {
			return nil, err
		}
		side.Evidence = append(side.Evidence, compare.Evidence{Path: companionName, SHA256: f.Remediation.SHA256})
	}
	for _, p := range f.Projects {
		side.Projects = append(side.Projects, sideProject(p, findingsRef, nil))
	}
	side.ID = compare.SideID(side.Provenance, "", side.Evidence)
	return side, nil
}

// loadManifestSide completes a side from a bundle with raw/run.json and its digest-checked raw evidence.
func loadManifestSide(dir string, q *queryBundle, f model.Findings, side *compare.Side, findingsRef compare.Evidence) (*compare.Side, error) {
	runBytes, err := q.files.Read("raw/run.json", schema.RunLimit)
	if err != nil {
		return nil, fileFailure("raw/run.json", err)
	}
	side.Provenance, side.RunSHA256 = compare.ProvenanceManifest, digest(runBytes)
	m := q.m
	if q.old {
		side.Downgrades = append(side.Downgrades, "legacy_layout")
	}
	applyManifestOptions(side, m)
	b, err := q.rawBundle(false)
	if err != nil {
		return nil, err
	}
	if m.Remediation != nil && m.Remediation.Path != "" {
		side.Evidence = append(side.Evidence, compare.Evidence{Path: m.Remediation.Path, SHA256: m.Remediation.SHA256})
	}
	if err := loadComparisonContext(q, m, side); err != nil {
		return nil, err
	}
	if m.AdvisoryEvidence == nil {
		// Without enrichment run.json records no findings.json digest, because the findings can be
		// derived again from the digest-checked tool evidence. Derive them and refuse saved
		// findings whose project facts differ, so an edited findings.json cannot fake a clear.
		// This runs after every referenced file passed its own digest check, so a tampered file
		// is reported by name.
		base, ok := schema.BundleBase(dir)
		if !ok {
			return nil, bundleFailure("unreadable", entry{"file", "."}, entry{"message", "the bundle base cannot be resolved"})
		}
		if err := checkReplayedFindings(filepath.Join(base, "raw"), f); err != nil {
			return nil, err
		}
	}
	for _, input := range slices.Sorted(maps.Keys(b.Raw)) {
		side.Evidence = append(side.Evidence, compare.Evidence{Path: input, SHA256: digest(b.Raw[input])})
	}
	answers := b.publisherAnswers()
	for i, p := range f.Projects {
		if i >= len(m.Projects) {
			return nil, bundleFailure("invalid", entry{"file", "raw/run.json"}, entry{"message", "run.json lists fewer projects than findings.json"})
		}
		sp := sideProject(p, findingsRef, &m.Projects[i])
		readGraph(b, i, p, f.Scope, &sp)
		if model.EcosystemOf(p.Ecosystem).Inventory && p.Status != "excluded" {
			// A project that failed early has no inventory, and one that cannot be read has failed its project. The minimum of the run holds for both.
			var packages inventory.Inventory
			if saved := m.Projects[i].Inventory; saved != nil {
				packages, _ = inventory.Decode(b.Raw[saved.Path])
			}
			sp.ReleaseAge = b.inventoryAgeCondition(packages)
		}
		sp.PublisherClear = publisherClear(answers, p.Ecosystem)
		side.Projects = append(side.Projects, sp)
	}
	side.Downgrades = slices.Compact(slices.Sorted(slices.Values(side.Downgrades)))
	side.ID = compare.SideID(side.Provenance, side.RunSHA256, side.Evidence)
	return side, nil
}

// applyManifestOptions copies the run manifest's evaluator, ecosystem filter and advisory options onto the side.
func applyManifestOptions(side *compare.Side, m manifest) {
	// A current manifest omits the evaluator when candidate evaluation did not run, so absence alone
	// is not a downgrade: Evaluator stays 0 and candidate_evaluation coverage reports it.
	if m.CandidateEvaluationVersion != nil {
		side.Evaluator = *m.CandidateEvaluationVersion
		if side.Evaluator != recommendationEvaluator {
			side.Downgrades = append(side.Downgrades, "legacy_evaluator_"+strconv.Itoa(side.Evaluator))
		}
	}
	if m.Run != nil && m.Run.Options != nil {
		side.EcosystemFilter = m.Run.Options.Ecosystems
	}
	if m.Run != nil {
		options := m.Run.EffectiveAdvisoryOptions()
		side.AdvisorySources = options.Sources
		// This is the floor of the recommendations. That of a project with an inventory is its own release-age policy.
		if options.RemediationFacts != nil && *options.RemediationFacts {
			side.MinReleaseAge = options.MinReleaseAge
		}
	}
}

// loadComparisonContext reads the digest-checked comparison capture, when the manifest references one, onto the side.
func loadComparisonContext(q *queryBundle, m manifest, side *compare.Side) error {
	ref := m.ComparisonContext
	if ref == nil {
		return nil
	}
	data, err := q.load(ref.Path, ref.SHA256, contextLimit)
	if err != nil {
		return err
	}
	capture, err := readCapture(data)
	if err != nil {
		return bundleFailure("invalid", entry{"file", ref.Path}, entry{"message", err.Error()})
	}
	side.Capture = capture
	side.CaptureEvidence = &compare.Evidence{Path: ref.Path, SHA256: ref.SHA256}
	side.Evidence = append(side.Evidence, *side.CaptureEvidence)
	return nil
}

func sideProject(p model.Project, findingsRef compare.Evidence, pr *projectRun) compare.Project {
	sp := compare.Project{Dir: p.Dir, Ecosystem: p.Ecosystem, Status: p.Status, Reason: p.Reason, Members: p.Workspaces,
		Tool: p.Tool.Name, ToolVersion: p.Tool.Version, Findings: findingsRef, GraphReason: "raw_evidence_unavailable"}
	if p.Lockfile != nil {
		sp.LockTarget = p.Lockfile.Path
	}
	if p.ReleaseAgePolicy != nil {
		data, _ := compare.Canonical(p.ReleaseAgePolicy)
		sp.ReleaseAge = string(data)
	}
	if p.Markers != nil {
		data, _ := compare.Canonical(p.Markers)
		sp.Runtime = string(data)
	}
	for i, l := range p.Libraries {
		r := compare.Record{Name: l.Name, Version: l.Version, Scope: l.Scope, Index: i}
		for _, a := range l.Advisories {
			adv := compare.Advisory{IDs: a.IDs, Severity: a.Severity, Affected: a.Affected,
				FixVersions: a.FixVersions, Source: a.Source, Title: a.Title, URL: a.URL}
			if adv.Affected == "" && a.Source == run.PipAudit && !slices.ContainsFunc(a.FixVersions, func(fix string) bool {
				order, known := model.ComparePythonVersions(fix, l.Version)
				return !known || order > 0
			}) {
				// pip-audit gives no range. Without a later fixed release, only OSV says where it ends.
				// OSV-Scanner has its own range, but findings.json does not hold it.
				adv.Affected = facts.PythonAdvisoryRange(versionPolicy(p.Ecosystem), everyAliasRead(p.Ecosystem, l, a))
			}
			if a.Ordering != nil {
				adv.Band = a.Ordering.Band
			}
			r.Advisories = append(r.Advisories, adv)
		}
		sp.Records = append(sp.Records, r)
	}
	if pr == nil {
		return sp
	}
	if pr.Lock != nil {
		sp.Lock = &compare.Evidence{Path: pr.Lock.Path, SHA256: pr.Lock.SHA256}
	}
	for _, pass := range pr.Passes {
		sp.Passes = append(sp.Passes, compare.Pass{Scope: pass.Scope, Exit: pass.Exit, Reason: pass.Reason, SHA256: pass.Input.SHA256})
	}
	for _, entry := range pr.Python {
		if entry.Pass != nil {
			sp.Passes = append(sp.Passes, compare.Pass{Scope: entry.Scope + ":" + entry.Source, Exit: entry.Pass.Exit,
				Reason: entry.Pass.Reason, SHA256: entry.Pass.Input.SHA256})
		} else if entry.Status != "" && entry.Status != "audited" {
			sp.Passes = append(sp.Passes, compare.Pass{Scope: entry.Scope + ":" + entry.Source, Reason: entry.Reason})
		}
	}
	return sp
}

// readGraph rebuilds a project's saved lock graph with the readers the writing commands use.
func readGraph(b bundle, i int, p model.Project, scope string, sp *compare.Project) {
	pr := b.Manifest.Projects[i]
	switch {
	case p.Status == "excluded":
		sp.GraphReason = "not_requested"
	case model.NodeEcosystem(p.Ecosystem):
		assessment, graph := b.assessProjectCopies(i, p, scope)
		if graph == nil {
			sp.GraphReason = strings.Join(assessment.Reasons, ",")
			return
		}
		sp.Graph, sp.GraphReason, sp.EdgesAvailable = graph, "", true
	case p.Ecosystem == "php":
		if pr.Lock == nil || pr.Composer == nil {
			sp.GraphReason = "declarations_unavailable"
			return
		}
		// An undeclared PHP platform leaves the runtime unobserved, so a record replacement
		// cannot rest on it.
		if php, _ := composer.DeclaredPHP(b.Raw[pr.Composer.Path], b.Raw[pr.Lock.Path]); php != "" {
			sp.Runtime = "php " + php
		}
		graph, err := composer.CopyGraphOn(b.Raw[pr.Composer.Path], b.Raw[pr.Lock.Path], "")
		if err != nil {
			sp.GraphReason = "lockfile_graph_unavailable"
			return
		}
		sp.Graph, sp.GraphReason, sp.EdgesAvailable = &graph, "", true
		sp.Provided = composerProvided(b.Raw[pr.Lock.Path])
		sp.BranchCommits = composerBranchCommits(b.Raw[pr.Lock.Path])
	case p.Ecosystem == "python":
		var declarations pythonDeclarations
		if ref := pr.PythonDeclarations; ref != nil {
			loaded, ok := loadPythonDeclarations(b.Raw[ref.Path])
			if !ok {
				sp.GraphReason = "declarations_unavailable"
				return
			}
			declarations = loaded
		}
		merged := facts.Graph{Nodes: map[string]facts.Node{}}
		read := 0
		for _, entry := range pr.Python {
			if entry.Snapshot == nil {
				continue
			}
			graph := python.CopyGraph(entry.Source, b.Raw[entry.Snapshot.Path], declarations.Manifest, declarations.Workspaces,
				declarations.PublicDefaults, p.Markers, entry.Scope)
			for location, node := range graph.Nodes {
				merged.Nodes[path.Join(entry.Source)+"|"+location] = node
			}
			for _, edge := range graph.Edges {
				if edge.From != "" {
					edge.From = path.Join(entry.Source) + "|" + edge.From
					sp.EdgesAvailable = true
				}
				if edge.To != "" {
					edge.To = path.Join(entry.Source) + "|" + edge.To
				}
				merged.Edges = append(merged.Edges, edge)
			}
			read++
		}
		if read == 0 {
			sp.GraphReason = "pin_snapshot_unavailable"
			return
		}
		sp.Graph, sp.GraphReason = &merged, ""
	default:
		sp.GraphReason = "ecosystem_unsupported"
	}
}

// composerProvided lists package names a locked package replaces or provides.
func composerProvided(lock []byte) []string {
	var doc struct {
		Packages    []composerProvides `json:"packages"`
		PackagesDev []composerProvides `json:"packages-dev"`
	}
	if json.Unmarshal(lock, &doc) != nil {
		return nil
	}
	var names []string
	for _, p := range append(doc.Packages, doc.PackagesDev...) {
		for name := range p.Replace {
			names = append(names, strings.ToLower(name))
		}
		for name := range p.Provide {
			names = append(names, strings.ToLower(name))
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

type composerProvides struct {
	Replace map[string]string `json:"replace"`
	Provide map[string]string `json:"provide"`
}

// composerBranchCommits lists the source and archive commits of the packages locked on a branch, by
// Composer's own rule: dev-main or 2.x-dev. A production audit does not check dev-main in packages-dev,
// so it can be complete with one. The lock already passed its reader; a malformed origin leaves no commit.
func composerBranchCommits(lock []byte) []string {
	type origin struct {
		Reference string `json:"reference"`
	}
	type locked struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		Source  origin `json:"source"`
		Dist    origin `json:"dist"`
	}
	var doc struct {
		Packages    []locked `json:"packages"`
		PackagesDev []locked `json:"packages-dev"`
	}
	_ = json.Unmarshal(lock, &doc)
	var commits []string
	for _, p := range append(doc.Packages, doc.PackagesDev...) {
		if version := strings.ToLower(p.Version); strings.HasPrefix(version, "dev-") || strings.HasSuffix(version, "-dev") {
			commits = append(commits, strings.ToLower(p.Name)+" "+p.Source.Reference+" "+p.Dist.Reference)
		}
	}
	slices.Sort(commits)
	return commits
}

// checkReplayedFindings compares the facts a comparison reads (each project's status, reason, lockfile,
// inputs and libraries with their advisories, and the gaps of discovery) between the saved findings and those replayed from
// the raw evidence.
func checkReplayedFindings(raw string, saved model.Findings) error {
	return checkReplayedFindingsWithBuild(raw, saved, nil)
}

func checkReplayedFindingsWithBuild(raw string, saved model.Findings, running *model.RunBuild) error {
	b, err := readBundle(raw)
	if err != nil {
		return bundleFailure("invalid", entry{"file", "raw/run.json"}, entry{"message", truncateText("the raw evidence cannot be read for replay: "+err.Error(), 512)})
	}
	b.runningBuild = running
	replayed, err := b.replay()
	if err != nil {
		return bundleFailure("invalid", entry{"file", advisoryEvidencePath}, entry{"message", truncateText("the findings cannot be derived again from the raw evidence: "+err.Error(), 512)})
	}
	// Without a recorded digest the whole project list must be the one the raw evidence gives
	// again: members, markers, inputs and counts included, not only the advisory facts. The
	// release-age policy, the support dates, the pins to move and display-only advisory fields
	// are left out.
	project := func(f model.Findings) ([]byte, error) {
		projects := slices.Clone(stripAdvisoryDisplay(f).Projects)
		for i := range projects {
			projects[i].ReleaseAgePolicy = nil
			projects[i].Support = nil
			projects[i].RequiresMoves, projects[i].PinSet = nil, nil
		}
		return json.Marshal(struct {
			Projects []model.Project `json:"projects"`
		}{Projects: projects})
	}
	want, err1 := project(replayed)
	got, err2 := project(saved)
	// A clear by a runtime step also reads whether discovery was complete and its limits name each gap.
	discovery := saved.DiscoveryIncomplete == replayed.DiscoveryIncomplete &&
		run.DiscoveryGapsNamed(saved.Limits) == run.DiscoveryGapsNamed(replayed.Limits)
	if err1 != nil || err2 != nil || !bytes.Equal(want, got) || !discovery {
		msg := "findings.json does not match the findings derived from the raw evidence" + otherBuildHelp
		if err1 == nil && err2 == nil && !bytes.Equal(want, got) {
			msg = b.formatMismatch("findings.json does not match the findings derived from the raw evidence", want, got)
		}
		return bundleFailure("invalid", entry{"file", advisoryEvidencePath}, entry{"message", truncateText(msg, 512)})
	}
	return nil
}
