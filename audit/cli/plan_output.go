package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"time"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/plansteps"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// planName is the record of the remediation plan. The manifest does not name it: a reader builds
// it from the bundle again instead.
const planName = "remediation-plan.json"

// buildPlan places the steps of every project; tests replace it to reach its failure.
var buildPlan = remediationplan.Build

// planFacts reads an ecosystem's manifest name and typed facts for the steps of a plan. With the
// address of a release's page, which source reads from the same table, it is the one lookup by name:
// it chooses data, and no step is made in another way because of a name.
func planFacts(ecosystem string) (manifest string, lines bool, versions *model.VersionScheme, ranges model.RangeMatcher) {
	row := model.EcosystemOf(ecosystem)
	return row.Manifest, row.VersionLine, model.VersionsOf(ecosystem), versionPolicy(ecosystem).Match
}

// planEvidence is what the record takes from findings.json and raw/run.json, apart from the
// evaluator and the digests of files, which stand in the record. The record has its digest, so a
// reader can tell a record of other evidence from a wrong one.
type planEvidence struct {
	Target   string        `json:"target"`
	Revision string        `json:"revision"`
	Limit    string        `json:"limit"`
	Projects []planProject `json:"projects"`
	// Run is what the record tells about the run. Its time is that of the evidence, which a replay keeps.
	Run remediationplan.Run `json:"run"`
}

type planProject struct {
	Dir            string `json:"dir"`
	Ecosystem      string `json:"ecosystem"`
	Manifest       string `json:"manifest"`
	Lockfile       string `json:"lockfile"`
	Audited        bool   `json:"audited"`
	CopiesComputed bool   `json:"copies_computed"`
	Affected       int    `json:"affected"`
	// Unsupported has the reasons of a project for which recommendations were asked and cannot be
	// made. It is null for any other project.
	Unsupported []string `json:"unsupported"`
	// Peers has each saved release that was asked about its peers, by name and version, with the ranges
	// that it names. A release that the run did not save has null.
	Peers map[string]map[string]string `json:"peers"`
	plansteps.Found
}

// plan makes the record from the saved findings, the companion, the manifest and rows, which are
// the records that the manifest names. It evaluates nothing and reads no lockfile, so the record
// of a bundle is the same whichever command makes it, and whenever.
func (q *queryBundle) plan(rows []depdigest.Record, build model.RunBuild) ([]byte, error) {
	f, err := q.loadFindings()
	if err != nil {
		return nil, err
	}
	companion, err := q.planCompanion()
	if err != nil {
		return nil, err
	}
	peers, err := q.planPeers()
	if err != nil {
		return nil, err
	}
	evidence := q.planEvidence(f, companion)
	var sources []plansteps.Source
	var projects []remediationplan.ProjectInput
	for i := range evidence.Projects {
		p := &evidence.Projects[i]
		s := p.source(evidence.Limit, companion.Candidates, rows)
		s.Copies = p.copies(companion.Projects)
		s.Peers = p.asked(peers)
		sources = append(sources, s)
		projects = append(projects, plansteps.Project(s))
	}
	// The steps come first: the evidence has the peers that they asked for.
	encoded, err := compactJSON(evidence)
	if err != nil {
		return nil, err
	}
	in := remediationplan.Input{Projects: projects, Identity: remediationplan.Identity{Target: evidence.Target, Evaluator: q.m.CandidateEvaluationVersion,
		AuditRun: q.auditRun, Build: remediationplan.ToolBuild(build), FactsSHA256: digest(append(encoded, '\n'))}}
	if evidence.Revision != "" {
		in.Identity.Revision = &evidence.Revision
	}
	if r := q.m.Remediation; r != nil && r.Path != "" {
		in.Identity.Inputs = append(in.Identity.Inputs, remediationplan.InputFile{Path: r.Path, SHA256: r.SHA256})
	}
	if d := q.m.Dependencies; d != nil {
		in.Identity.Inputs = append(in.Identity.Inputs, remediationplan.InputFile{Path: d.Path, SHA256: d.SHA256})
	}
	record, err := buildPlan(in)
	if err != nil {
		return nil, err
	}
	return remediationplan.Encode(plansteps.WithBeside(record, evidence.Run, sources))
}

// planCompanion decodes the companion, empty when the bundle has none. The plan needs no copy IDs,
// so the lockfiles are not read for those that an older companion lacks.
func (q *queryBundle) planCompanion() (copyCompanion, error) {
	data, name, err := q.readCompanion()
	if data == nil || err != nil {
		return copyCompanion{}, err
	}
	var c copyCompanion
	if json.Unmarshal(data, &c) != nil {
		return c, bundleFailure("invalid", entry{"file", name}, entry{"message", "remediation companion cannot be decoded"})
	}
	return c, nil
}

func (q *queryBundle) planEvidence(f model.Findings, companion copyCompanion) planEvidence {
	out := planEvidence{Target: f.Target, Revision: f.TargetRevision, Limit: q.rowsLimit(),
		Run: plansteps.RunOf(f, q.m.CandidateAssessedAt)}
	in := depdigest.Input{Findings: f, Copies: companion.Projects, Candidates: companion.Candidates}
	for _, p := range f.Projects {
		manifest, _, _, _ := planFacts(p.Ecosystem)
		s := planProject{Dir: p.Dir, Ecosystem: p.Ecosystem, Manifest: path.Join(p.Dir, manifest), Found: plansteps.FoundIn(f, p)}
		if s.Affected, s.CopiesComputed = depdigest.AffectedCopies(in, p); !s.CopiesComputed {
			s.Affected = affectedPackages(p)
		}
		// A project can fail although a part of it was audited. What was found then has a plan, as it
		// has rows in the digest. Without a finding nobody knows that nothing is affected.
		s.Audited = p.Status == "audited" || p.Status == "failed" && s.Affected > 0
		switch {
		case p.Lockfile != nil:
			s.Lockfile = p.Lockfile.Path
		case len(p.PythonInputs) == 1:
			// Several files can fix the versions of such a project, so it has a list and no Lockfile.
			// With more inputs the saved data does not say which one a step changes.
			s.Lockfile = path.Join(p.Dir, p.PythonInputs[0].Source)
		}
		for _, c := range companion.Candidates {
			if at, err := time.Parse(time.RFC3339, q.m.CandidateAssessedAt); err == nil && c.Dir == p.Dir && c.Ecosystem == p.Ecosystem {
				s.RuntimeDue = upgradeBesideSet(p.PinSet, c.Runtime, at, bundle{Manifest: q.m}.upgradeMonths())
				if plansteps.UpgradeWaits(plansteps.BesideSet(p.PinSet, c.Runtime, s.RuntimeDue)) {
					s.UpgradeMonths = bundle{Manifest: q.m}.upgradeMonths()
				}
			}
		}
		if f.Remediation != nil {
			for _, status := range f.Remediation.Projects {
				if status.Dir == p.Dir && status.Ecosystem == p.Ecosystem && status.Candidates == "unsupported" {
					s.Unsupported = append([]string{}, status.Reasons...)
				}
			}
		}
		out.Projects = append(out.Projects, s)
	}
	return out
}

// rowsLimit says why the bundle has no rows, "" when it has them. A manifest that names neither
// rows nor a limit is one of an older build whose digest audit report could not write either.
func (q *queryBundle) rowsLimit() string {
	if i := slices.IndexFunc(q.m.Limits, isDigestLimit); i >= 0 {
		return q.m.Limits[i]
	}
	if q.m.Dependencies == nil {
		return digestUnbalanced
	}
	return ""
}

// affectedPackages counts the packages of a project that have an advisory.
func affectedPackages(p model.Project) int {
	n := 0
	for _, l := range p.Libraries {
		if len(l.Advisories) > 0 {
			n++
		}
	}
	return n
}

// source is a project as the planner of steps reads it.
func (p planProject) source(limit string, candidates []facts.ProjectCandidates, rows []depdigest.Record) plansteps.Source {
	s := plansteps.Source{Dir: p.Dir, Ecosystem: p.Ecosystem, Manifest: p.Manifest, Lockfile: p.Lockfile, Audited: p.Audited,
		CopiesComputed: p.CopiesComputed, Affected: p.Affected, Limit: limit, Found: p.Found,
		ReleasePage: model.EcosystemOf(p.Ecosystem).ReleasePage, Following: model.EcosystemOf(p.Ecosystem).Following}
	_, s.VersionsStateLines, s.Versions, s.Ranges = planFacts(p.Ecosystem)
	s.SameVersion = func(a, b string) bool { return recordKey(p.Ecosystem, "", a) == recordKey(p.Ecosystem, "", b) }
	for _, r := range rows {
		if r.Project.Dir == p.Dir && r.Project.Ecosystem == p.Ecosystem {
			s.Records = append(s.Records, r)
		}
	}
	for i, c := range candidates {
		if c.Dir == p.Dir && c.Ecosystem == p.Ecosystem {
			s.Candidates = &candidates[i]
		}
	}
	// The companion has no entry for a project that the evaluator cannot judge. The findings say so.
	if s.Candidates == nil && p.Unsupported != nil {
		s.Candidates = &facts.ProjectCandidates{Dir: p.Dir, Ecosystem: p.Ecosystem, Status: "unsupported", Reasons: p.Unsupported}
	}
	return s
}

// copies are the installed copies that the companion has for the project.
func (p planProject) copies(projects []facts.ProjectCopies) []facts.Copy {
	for _, c := range projects {
		if c.Dir == p.Dir && c.Ecosystem == p.Ecosystem {
			return c.Copies
		}
	}
	return nil
}

// planRows reads the rows that the manifest names, nil when it names none.
func (q *queryBundle) planRows() ([]depdigest.Record, error) {
	if q.m.Dependencies == nil {
		return nil, nil
	}
	err := q.loadRecords()
	return q.records, err
}

// writePlan writes the record of the bundle into the staged folder. notices are the lines for
// standard error, and missing says that there is no record, which makes the exit code 3. A project
// that has steps and no place for them has a line and changes no exit code: the record says so.
func writePlan(q *queryBundle, rows []depdigest.Record, build model.RunBuild, stage string) (notices []string, missing bool, err error) {
	data, err := q.plan(rows, build)
	if err != nil {
		return []string{planNotWritten(err)}, true, nil
	}
	// The notices are read from what is written, so they say what a reader of the file finds.
	record, err := remediationplan.Decode(data)
	if err != nil {
		return []string{planNotWritten(err)}, true, nil
	}
	for _, p := range record.Projects {
		if p.NoPlan != nil && p.NoPlan.Reason == remediationplan.NoPlanNotPlaced {
			notices = append(notices, "plan: project "+model.CleanText(p.Dir)+": not placed: "+p.NoPlan.About)
		}
	}
	return notices, false, writeArtifact(filepath.Join(stage, planName), func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	})
}

func planNotWritten(err error) string { return "plan: not written: " + planFailure(err) }

// planFailure is an error of the bundle's reader in words on one line: the file, and what is wrong.
func planFailure(err error) string {
	var failure *queryError
	if !errors.As(err, &failure) {
		return model.CleanText(err.Error())
	}
	file, _ := failure.object.get("file").(string)
	what, _ := failure.object.get("message").(string)
	if code, _ := failure.object.get("error").(string); what == "" {
		what = code
	}
	if file != "" {
		what = file + ": " + what
	}
	return model.CleanText(what)
}

// stagePlan writes the record of a staged bundle that has its manifest, and keeps what finish
// prints about it.
func (rc *runContext) stagePlan(stage string) error {
	var rows []depdigest.Record
	q, err := openQuery(stage)
	if err == nil {
		defer q.close()
		rows, err = q.planRows()
	}
	if err != nil {
		rc.digest.plan, rc.digest.planMissing = []string{planNotWritten(err)}, true
		return nil
	}
	rc.digest.plan, rc.digest.planMissing, err = writePlan(q, rows, rc.build, stage)
	return err
}

// reportPlan is what audit report does with the record of a saved bundle. unbound says why the
// bundle's files cannot be tied to its evidence; the record that is there is then left as it is.
type reportPlan struct {
	q       *queryBundle
	rows    []depdigest.Record
	unbound error
	work    *planWork // nil when nobody worked on the plan; else the record is left as it is
}

// planReportPlan reads the saved files of a bundle and takes the manifest and the rows that report
// is about to write in place of the saved ones.
func planReportPlan(out string, d reportDigest) reportPlan {
	work := readPlanWork(out)
	q, err := openQuery(out)
	if err != nil {
		return reportPlan{unbound: err, work: work}
	}
	p := reportPlan{q: q, work: work}
	p.rows, p.unbound = q.boundRows(d)
	if p.unbound == nil && d.manifest != nil {
		q.m = *d.manifest
	}
	return p
}

// boundRows checks the files that the record is made from against the manifest and gives the rows.
func (q *queryBundle) boundRows(d reportDigest) ([]depdigest.Record, error) {
	if !q.hasRun {
		return nil, errors.New("raw/run.json is missing")
	}
	if _, err := q.loadFindings(); err != nil {
		return nil, err
	}
	if _, _, err := q.readCompanion(); err != nil {
		return nil, err
	}
	if _, err := q.planPeers(); err != nil {
		return nil, err
	}
	rows, err := q.planRows()
	switch {
	case err != nil:
		return nil, err
	case d.built != nil:
		return depdigest.Decode(d.built.records)
	case q.m.Dependencies == nil && d.unread != nil && !slices.ContainsFunc(q.m.Limits, isDigestLimit):
		return nil, fmt.Errorf("the rows cannot be built: %w", d.unread)
	}
	return rows, nil
}

func (p reportPlan) close() {
	if p.q != nil {
		p.q.close()
	}
}

// names are the files that report replaces for the plan: none when the record is left, and its page with it.
func (p reportPlan) names() []string {
	if p.work != nil {
		return p.work.names()
	}
	if p.unbound != nil {
		return nil
	}
	return []string{planName, planPageName}
}

// saved is the folder of a record that report leaves as it is, "" when it replaces the record.
func (p reportPlan) saved(out string) string {
	if slices.Contains(p.names(), planName) {
		return ""
	}
	return out
}

// write writes the record into the staged folder and adds to the summary what finish prints.
func (p reportPlan) write(out, stage string, build model.RunBuild, summary *digestSummary) (err error) {
	switch {
	case p.work != nil:
		if err := p.work.write(stage, summary); err != nil {
			return err
		}
	case p.unbound == nil:
		summary.plan, summary.planMissing, err = writePlan(p.q, p.rows, build, stage)
		return err
	}
	if _, err := os.Lstat(filepath.Join(out, planName)); err == nil && p.unbound != nil {
		summary.plan = append(summary.plan, "plan: "+planName+" was not checked against the evidence: "+planFailure(p.unbound))
	}
	return nil
}
