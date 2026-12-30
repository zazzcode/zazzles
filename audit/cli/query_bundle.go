package cli

import (
	"encoding/json"
	"errors"
	"path"
	"slices"
	"strings"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// queryFiles opens a bundle directory for bounded reading inside it; tests replace it with a
// counting double.
var queryFiles = func(dir string) (schema.Files, func() error, error) {
	files, err := schema.OpenRoot(dir)
	if err != nil {
		return nil, nil, err
	}
	return files, files.Close, nil
}

// queryBundle is one bundle opened for reading. Every file is read on first use, within its
// limit and inside the bundle directory, and checked against the digest the bundle records.
type queryBundle struct {
	files   schema.Files
	closer  func() error
	hasRun  bool
	m       manifest
	mode    schema.Mode
	old     bool
	stored  bool
	records []depdigest.Record
	lines   [][]byte

	findings *model.Findings
	// auditRun is what the record of the plan says of the run of findings, nil for a run without an ID.
	auditRun      *remediationplan.AuditRun
	companion     *copyCompanion
	companionData []byte
	result        *depdigest.Result
	raw           map[string][]byte
	// schedule is the saved runtime schedule snapshot, or the legacy one, once scheduleRead.
	schedule          *freshness.Snapshot
	lifecycleSchedule *freshness.Snapshot
	scheduleRead      bool
	// releases are the saved releases, once planPeers read them.
	releases *freshness.CandidateSnapshot
}

func openQuery(dir string) (*queryBundle, error) {
	base, hasRun := schema.BundleBase(dir)
	files, closer, err := queryFiles(base)
	if err != nil {
		return nil, bundleFailure("unreadable", entry{"file", "."}, entry{"message", "the bundle directory cannot be opened"})
	}
	q := &queryBundle{files: files, closer: closer, hasRun: hasRun, mode: schema.Legacy, raw: map[string][]byte{}}
	if !hasRun {
		if !files.Exists("findings.json") {
			q.close()
			return nil, bundleFailure("unreadable", entry{"file", "raw/run.json"}, entry{"message", "the directory holds neither raw/run.json nor findings.json"})
		}
		return q, nil
	}
	data, err := files.Read("raw/run.json", schema.RunLimit)
	if err != nil {
		q.close()
		return nil, fileFailure("raw/run.json", err)
	}
	m, err := readManifest(data)
	if err == nil {
		err = bundle{Manifest: m, reevaluate: true}.validateManifest()
	}
	if err != nil {
		q.close()
		return nil, bundleFailure("invalid", entry{"file", "raw/run.json"}, entry{"message", "invalid or unsupported run manifest"})
	}
	q.m = m
	q.old = m.AdvisoryEvidence != nil && m.AdvisoryEvidence.Path == enrichmentEvidencePath ||
		m.CandidateInputs != nil && m.CandidateInputs.Path == legacyCandidateInputsPath || files.Exists(rawCompanion)
	q.mode = schema.ModeFor(data, recommendationEvaluator)
	if q.old {
		q.mode = schema.Legacy
	}
	if err := schema.Validate(schema.Run, data, q.mode); err != nil {
		q.close()
		return nil, invalidFile("raw/run.json", 0, err)
	}
	return q, nil
}

func (q *queryBundle) close() {
	if q.closer != nil {
		_ = q.closer()
	}
}

// load reads one file and checks it against its recorded digest; sha256 "" skips the check
// for a file the bundle does not record.
func (q *queryBundle) load(name, sha256 string, limit int64) ([]byte, error) {
	data, err := q.files.Read(name, limit)
	if err != nil {
		return nil, fileFailure(name, err)
	}
	if sha256 != "" && digest(data) != sha256 {
		return nil, bundleFailure("digest_mismatch", entry{"file", name})
	}
	return data, nil
}

// loadRecords reads dependencies.jsonl when run.json records it; otherwise it builds the
// records in memory with the builder the writing commands use.
func (q *queryBundle) loadRecords() error {
	if q.records != nil || q.stored {
		return nil
	}
	if q.hasRun && q.m.Dependencies != nil {
		if q.m.RuntimeSchedules != nil || q.m.RuntimeLifecycle != nil || q.m.CandidateEvaluationVersion != nil {
			b := bundle{Manifest: q.m}
			if err := q.restoreSchedule(&b); err != nil {
				return runtimeScheduleFailure(err)
			}
		}
		data, err := q.load(q.m.Dependencies.Path, q.m.Dependencies.SHA256, depdigest.FileLimit)
		if err != nil {
			return err
		}
		lines := schema.RecordLines(data)
		problems := schema.RecordProblems(lines)
		for i := range lines {
			if reason := problems[i+1]; reason != "" {
				return bundleFailure("invalid", entry{"file", q.m.Dependencies.Path}, entry{"line", i + 1}, entry{"reason", reason},
					entry{"message", schema.ProblemText(reason)})
			}
		}
		for i, line := range lines {
			if err := schema.Validate(schema.Dependency, line, q.mode); err != nil {
				return invalidFile(q.m.Dependencies.Path, i+1, err)
			}
		}
		records, err := depdigest.Decode(data)
		if err != nil {
			return invalidFile(q.m.Dependencies.Path, 0, err)
		}
		q.records, q.lines, q.stored = records, lines, true
		return nil
	}
	result, err := q.build()
	if err != nil {
		return err
	}
	q.records = result.Records
	for _, r := range result.Records {
		line, err := depdigest.EncodeRecord(r)
		if err != nil {
			return err
		}
		q.lines = append(q.lines, line)
	}
	return nil
}

// loadFindings reads the findings: findings.json, or raw/enrichment.json of a bundle written
// before Audit 13.02, checked against run.json's advisory evidence when it records one.
func (q *queryBundle) loadFindings() (model.Findings, error) {
	if q.findings != nil {
		return *q.findings, nil
	}
	name, sum := q.findingsReference()
	data, err := q.load(name, sum, schema.FindingsLimit)
	if err != nil {
		return model.Findings{}, err
	}
	if err := schema.Validate(schema.Findings, data, q.mode); err != nil {
		return model.Findings{}, invalidFile(name, 0, err)
	}
	f, err := report.ReadFindings(data)
	if err != nil {
		return model.Findings{}, bundleFailure("invalid", entry{"file", name}, entry{"message", err.Error()})
	}
	if q.auditRun, err = planRun(f, data); err != nil {
		return model.Findings{}, invalidFile(name, 0, err)
	}
	q.findings = &f
	return f, nil
}

func (q *queryBundle) findingsReference() (path, sha256 string) {
	if q.hasRun && q.m.AdvisoryEvidence != nil {
		return q.m.AdvisoryEvidence.Path, q.m.AdvisoryEvidence.SHA256
	}
	return advisoryEvidencePath, ""
}

// loadCompanion reads remediation.json (raw/remediation.json before Audit 13.02), checked
// against run.json, or against findings.json when the bundle has no raw/. It returns nil
// without a companion.
func (q *queryBundle) loadCompanion() (*copyCompanion, error) {
	if q.companion != nil {
		return q.companion, nil
	}
	data, name, err := q.readCompanion()
	if data == nil || err != nil {
		return nil, err
	}
	var c copyCompanion
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, bundleFailure("invalid", entry{"file", name}, entry{"message", "remediation companion cannot be decoded"})
	}
	if err := q.assignMissingIDs(&c); err != nil {
		return nil, err
	}
	q.companion = &c
	return q.companion, nil
}

// readCompanion reads the companion's bytes and checks them against their digest and schema;
// nil without a companion.
func (q *queryBundle) readCompanion() ([]byte, string, error) {
	name, sum, limit := companionName, "", int64(copyByteLimit)
	switch {
	case q.hasRun && (q.m.Remediation == nil || q.m.Remediation.Path == ""):
		return nil, name, nil
	case q.hasRun:
		sum = q.m.Remediation.SHA256
		if q.old {
			name = rawCompanion
		} else if q.m.Run.PrettyOutput() {
			limit = prettyCompanionLimit
		}
	default:
		f, err := q.loadFindings()
		if err != nil {
			return nil, name, err
		}
		if f.Remediation == nil || f.Remediation.Path != companionName {
			return nil, name, nil
		}
		sum = f.Remediation.SHA256
		if f.Run.PrettyOutput() {
			limit = prettyCompanionLimit
		}
	}
	if q.companionData != nil {
		return q.companionData, name, nil
	}
	data, err := q.load(name, sum, limit)
	if err != nil {
		return nil, name, err
	}
	if err := schema.Validate(schema.Remediation, data, q.mode); err != nil {
		return nil, name, invalidFile(name, 0, err)
	}
	q.companionData = data
	return data, name, nil
}

// assignMissingIDs gives the copies of a companion written before Audit 13.02 their IDs: from
// the saved lockfile graph, as the writing commands compute them, or without raw/ from the
// locator fallback.
func (q *queryBundle) assignMissingIDs(c *copyCompanion) error {
	for pi := range c.Projects {
		p := &c.Projects[pi]
		missing := false
		for _, copy := range p.Copies {
			missing = missing || copy.ID == ""
		}
		if !missing {
			continue
		}
		computed := map[string]facts.Copy{}
		if q.hasRun {
			f, err := q.loadFindings()
			if err != nil {
				return err
			}
			b, err := q.rawBundle(false)
			if err != nil {
				return err
			}
			for i, project := range f.Projects {
				if project.Dir == p.Dir && project.Ecosystem == p.Ecosystem && i < len(b.Manifest.Projects) {
					assessment, _ := b.assessProjectCopies(i, project, f.Scope)
					for _, copy := range assessment.Copies {
						computed[copy.Location] = copy
					}
				}
			}
		}
		for i := range p.Copies {
			copy := &p.Copies[i]
			if copy.ID != "" {
				continue
			}
			if found, ok := computed[copy.Location]; ok && found.ID != "" {
				copy.ID, copy.Anchor, copy.AnchorFallback = found.ID, found.Anchor, found.AnchorFallback
				continue
			}
			copy.Anchor, copy.AnchorFallback = "unattributed>"+copy.Location, true
			copy.ID = facts.CopyID(p.Dir, p.Ecosystem, copy.Anchor, 10)
		}
	}
	return nil
}

// rawBundle reads the saved evidence the builder and the evaluator read: each project's
// lockfile or inventory, declarations, usage scan and tool outputs, and the platform evidence; with inputs
// it also restores the candidate inputs. Every file is bounded and checked against run.json.
func (q *queryBundle) rawBundle(inputs bool) (bundle, error) {
	b := bundle{Manifest: q.m, Raw: q.raw, oldLayout: q.old}
	if !q.hasRun {
		b.Manifest = manifest{}
		return b, nil
	}
	if err := q.restoreSchedule(&b); err != nil {
		return b, runtimeScheduleFailure(err)
	}
	if err := b.restoreSupportDates(); err != nil {
		return b, invalidFile("raw/run.json", 0, err)
	}
	read := func(input *model.Input, limit int64) error {
		if input == nil || q.raw[input.Path] != nil {
			return nil
		}
		data, err := q.load(input.Path, input.SHA256, limit)
		if err == nil {
			q.raw[input.Path] = data
		}
		return err
	}
	for _, p := range q.m.Projects {
		for _, entry := range p.Python {
			for _, input := range pythonRaw(entry) {
				if err := read(&input, copyByteLimit); err != nil {
					return b, err
				}
			}
		}
		for _, input := range []*model.Input{p.Lock, p.Composer} {
			if err := read(input, copyByteLimit); err != nil {
				return b, err
			}
		}
		for _, input := range []*model.Input{p.PythonDeclarations, p.CopyDeclarations, p.YarnDeclarations} {
			if err := read(input, copyFileLimit); err != nil {
				return b, err
			}
		}
		if input := p.Inventory; input != nil {
			if err := read(input, schema.InventoryLimit); err != nil {
				return b, err
			}
			if err := checkInventory(p, q.raw[input.Path]); err != nil {
				return b, invalidFile(input.Path, 0, err)
			}
		}
		for _, source := range p.Sources {
			if err := read(&source.Raw, copyByteLimit); err != nil {
				return b, err
			}
		}
		if err := read(p.UsageEvidence, usageFileLimit); err != nil {
			return b, err
		}
		if p.UsageEvidence != nil {
			if err := schema.Validate(schema.Usage, q.raw[p.UsageEvidence.Path], q.mode); err != nil {
				return b, invalidFile(p.UsageEvidence.Path, 0, err)
			}
		}
		for _, pass := range p.Passes {
			input := pass.Input
			if err := read(&input, copyByteLimit); err != nil {
				return b, err
			}
			if err := read(pass.Stderr, copyByteLimit); err != nil {
				return b, err
			}
		}
	}
	if input := q.m.PlatformEvidence; input != nil {
		if err := read(&model.Input{Path: input.Path, SHA256: input.SHA256}, platformEvidenceLimit); err != nil {
			return b, err
		}
	}
	if input := q.m.PublisherAdvisories; input != nil {
		if err := read(&model.Input{Path: input.Path, SHA256: input.SHA256}, publisherAdvisoriesLimit); err != nil {
			return b, err
		}
		if _, err := publisher.Load(q.raw[input.Path]); err != nil {
			return b, invalidFile(input.Path, 0, err)
		}
	}
	if inputs && q.m.CandidateInputs != nil {
		ref := q.m.CandidateInputs
		if err := read(&model.Input{Path: ref.Path, SHA256: ref.SHA256}, candidateInputLimit); err != nil {
			return b, err
		}
		// Callers ask for the inputs only when this build's evaluator wrote them.
		if err := b.restoreCandidateInputs(); err != nil {
			return b, bundleFailure("invalid", entry{"file", ref.Path}, entry{"message", err.Error()})
		}
	}
	return b, nil
}

// restoreSchedule gives the bundle its saved runtime schedule snapshot, read and verified once
// as replay reads and verifies it.
func (q *queryBundle) restoreSchedule(b *bundle) error {
	if !q.scheduleRead {
		companion, _, err := q.readCompanion()
		if err != nil {
			return err
		}
		if err := b.loadRuntimeSchedules(companion); err != nil {
			return err
		}
		q.schedule, q.lifecycleSchedule = b.schedule, b.lifecycleSchedule
		q.scheduleRead = true
	}
	b.schedule, b.lifecycleSchedule = q.schedule, q.lifecycleSchedule
	return nil
}

// runtimeScheduleFailure preserves file errors, including a companion digest mismatch, and
// attributes invalid inline evidence to the manifest.
func runtimeScheduleFailure(err error) *queryError {
	var failure *queryError
	if errors.As(err, &failure) {
		return failure
	}
	return invalidFile("raw/run.json", 0, err)
}

// build computes the records and every copy's disposition in memory: from the findings, the
// companion, the saved lockfiles and usage scans, without trial replay unless the bundle has
// no stored records and its inputs come from this build's evaluator.
func (q *queryBundle) build() (depdigest.Result, error) {
	if q.result != nil {
		return *q.result, nil
	}
	result, err := q.buildResult(true)
	if err == nil {
		q.result = &result
	}
	return result, err
}

func (q *queryBundle) buildResult(selected bool) (depdigest.Result, error) {
	f, err := q.loadFindings()
	if err != nil {
		return depdigest.Result{}, err
	}
	companion, err := q.loadCompanion()
	if err != nil {
		return depdigest.Result{}, err
	}
	trials := !(q.hasRun && q.m.Dependencies != nil) && q.m.CandidateInputs != nil &&
		q.m.CandidateEvaluationVersion != nil && *q.m.CandidateEvaluationVersion == recommendationEvaluator
	b, err := q.rawBundle(trials)
	if err != nil {
		return depdigest.Result{}, err
	}
	var in depdigest.Input
	if trials {
		in = b.digestInput(f, nil)
	} else {
		in = b.digestInputWithoutTrials(f, nil)
	}
	if companion != nil {
		in.Copies, in.Candidates, in.Evaluator = companion.Projects, companion.Candidates, companion.CandidateEvaluationVersion
	}
	if !selected {
		in.Selection = nil
	}
	result := depdigest.Build(in)
	if result.Unbalanced != "" {
		return result, bundleFailure("digest_unbalanced", entry{"message", result.Unbalanced})
	}
	return result, nil
}

// dispositions returns every affected copy's disposition, checking that the stored records
// count the same copies per row as the in-memory build.
func (q *queryBundle) dispositions() ([]depdigest.CopyState, error) {
	if err := q.loadRecords(); err != nil {
		return nil, err
	}
	result, err := q.build()
	if err != nil {
		return nil, err
	}
	if q.stored {
		counts := func(records []depdigest.Record) map[string]int {
			out := map[string]int{}
			for _, r := range records {
				if r.Order != nil && r.Clears != nil {
					out[r.ID] = r.Clears.Copies
				}
			}
			return out
		}
		stored, built := counts(q.records), counts(result.Records)
		for id, n := range stored {
			if built[id] != n {
				return nil, bundleFailure("records_mismatch", entry{"file", dependenciesName},
					entry{"message", "the stored records were written by another builder; replay the bundle with audit ingest --raw"})
			}
		}
		if len(stored) != len(built) {
			return nil, bundleFailure("records_mismatch", entry{"file", dependenciesName},
				entry{"message", "the stored records were written by another builder; replay the bundle with audit ingest --raw"})
		}
	}
	return result.Copies, nil
}

// hasProject reports whether the bundle audits a project directory.
func (q *queryBundle) hasProject(dir string) bool {
	if q.hasRun {
		for _, p := range q.m.Projects {
			if p.Project.Dir == dir {
				return true
			}
		}
		return false
	}
	f, err := q.loadFindings()
	if err != nil {
		return true
	}
	for _, p := range f.Projects {
		if p.Dir == dir {
			return true
		}
	}
	return false
}

// nameAt is the package name a lockfile location installs, from its last node_modules part.
func nameAt(location string) string {
	if i := strings.LastIndex(location, "node_modules/"); i >= 0 {
		return location[i+len("node_modules/"):]
	}
	return path.Base(location)
}

// noCopies says which projects of the asked range have no installed copies in an answer, "" when nothing says
// that one has none, and whether no other project can have any. Audit does not count the copies of a project
// that needs an inventory yet, with or without a companion.
func (q *queryBundle) noCopies(project string) (reason string, only bool) {
	var projects []model.Project
	var states []depdigest.NamedState
	for _, p := range q.m.Projects {
		if project != "" && p.Project.Dir != project {
			continue
		}
		// The status of the project itself is the one from before its tool ran.
		p.Project.Status, p.Project.Reason = p.Outcome, p.OutcomeReason
		projects = append(projects, p.Project)
		if p.Project.Status != "excluded" && model.EcosystemOf(p.Project.Ecosystem).NeedsInventory() {
			f, err := q.loadFindings()
			for _, found := range f.Projects {
				if found.Dir == p.Project.Dir && found.Ecosystem == p.Project.Ecosystem {
					p.Project.Libraries = found.Libraries
				}
			}
			state := depdigest.StateOf(p.Project, q.inventory(p))
			state.Clean = state.Clean && err == nil
			states = append(states, depdigest.NamedState{Dir: p.Project.Dir, InventoryState: state})
		}
	}
	names, only := model.InventoryEcosystems(projects)
	if len(names) == 0 {
		return "", false
	}
	return "Audit does not count installed copies for " + strings.Join(names, " and ") + " yet" + depdigest.WhereInstead(states), only
}

// inventory is the saved inventory of a project, nil when it has none or it cannot be read.
func (q *queryBundle) inventory(p projectRun) *inventory.Inventory {
	if p.Inventory == nil {
		return nil
	}
	data, err := q.load(p.Inventory.Path, p.Inventory.SHA256, schema.InventoryLimit)
	if err != nil {
		return nil
	}
	packages, err := inventory.Decode(data)
	if err != nil {
		return nil
	}
	return &packages
}

// orNoCopies returns the lines of an answer that is built from copies. When a project of the asked range has
// no copies, a note beside the output says so. It is no failure. A workspace member is in a Node project.
func (q *queryBundle) orNoCopies(o queryOptions, lines []outLine) ([]outLine, error) {
	reason, _ := q.noCopies(o.project)
	if reason == "" || o.memberView != nil {
		return lines, nil
	}
	return nil, &queryError{exit: exitOK, lines: lines, object: object{{"note", "copies_not_computed"}, {"message", reason}}}
}

// unknownCopy is the answer for a copy or a package that no counted copy has. A package that an inventory of
// the asked range names is known: its copies were not counted.
func (q *queryBundle) unknownCopy(o queryOptions) error {
	reason, _ := q.noCopies(o.project)
	unknown := &queryError{exit: exitUsage, object: object{{"error", "unknown_id"}, {"id", o.args[0]}}}
	if reason == "" || o.memberView != nil {
		return unknown
	}
	for _, p := range q.m.Projects {
		if o.project != "" && p.Project.Dir != o.project {
			continue
		}
		packages := q.inventory(p)
		if packages == nil {
			continue
		}
		for _, m := range packages.Modules {
			if slices.ContainsFunc(m.Packages, func(p inventory.Package) bool { return o.args[0] == p.Name || o.args[0] == p.ID() }) {
				return bundleFailure("copies_not_computed", entry{"message", reason})
			}
		}
	}
	return unknown
}

var errNoCompanion = errors.New("the bundle has no remediation companion; copies were not computed")
