// Package report renders the audit's shared JSON, HTML and Markdown output.
package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// WriteFindings encodes the versioned findings file compactly, or indented by two spaces when
// the run record asks for pretty output, with one trailing newline.
func WriteFindings(w io.Writer, f model.Findings) error {
	data, err := EncodeFindings(f)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// EncodeFindings returns the exact bytes WriteFindings writes.
func EncodeFindings(f model.Findings) ([]byte, error) {
	if !validFindings(f) {
		return nil, errors.New("normalized findings failed schema validation")
	}
	var data bytes.Buffer
	encoder := json.NewEncoder(&data)
	if f.Run.PrettyOutput() {
		encoder.SetIndent("", "  ")
	}
	if err := encoder.Encode(f); err != nil {
		return nil, err
	}
	return data.Bytes(), nil
}

// ReadFindings validates saved findings before they can drive status or rendering.
func ReadFindings(data []byte) (model.Findings, error) {
	var f model.Findings
	reader := json.NewDecoder(bytes.NewReader(data))
	reader.DisallowUnknownFields()
	if reader.Decode(&f) != nil || reader.Decode(new(any)) != io.EOF || !validFindings(f) {
		return model.Findings{}, errors.New("invalid or unsupported findings schema")
	}
	return f, nil
}

func validFindings(f model.Findings) bool {
	if f.Schema != model.Schema || f.AuditVersion == "" || model.HasFilePath(f.AuditVersion) ||
		!relative(f.Target) || path.Base(f.Target) != f.Target || f.Target == "." ||
		f.TargetRevision != "" && !revisionPattern.MatchString(f.TargetRevision) ||
		slices.ContainsFunc(f.Limits, model.HasFilePath) || slices.ContainsFunc(f.Ecosystems, model.HasFilePath) ||
		f.Projects == nil || f.Limits == nil || f.Ecosystems == nil || f.FailOn != "" && model.SeverityRank(f.FailOn) == 6 ||
		!f.Run.ValidFor(f.AuditVersion, f.Scope, f.FailOn, f.AdvisoryDetails) {
		return false
	}
	if _, err := time.Parse(time.RFC3339Nano, f.GeneratedAt); err != nil {
		return false
	}
	switch f.Scope {
	case "all", "prod", "dev":
	default:
		return false
	}
	switch f.Layout {
	case "empty", "single", "workspace", "monorepo":
	default:
		return false
	}
	for _, p := range f.Projects {
		if !relative(p.Dir) || p.Name == "" || p.Language == "" || p.Ecosystem == "" || len(p.Workspaces) == 0 ||
			p.Inputs == nil || p.Libraries == nil || !safeProject(p) || !validMaintenance(p.Maintenance) ||
			!p.ReleaseAgePolicy.Valid() || p.ReleaseAgePolicy != nil && !model.NodeEcosystem(p.Ecosystem) {
			return false
		}
		switch p.Status {
		case "audited":
		case "failed", "excluded", "no_lockfile", "unsupported":
			// A Python, PHP or Yarn project keeps the records found when its cross-check fails.
			if p.Reason == "" || len(p.Libraries) != 0 && (p.Status != "failed" || !slices.Contains([]string{"python", "php", model.EcosystemYarn}, p.Ecosystem)) {
				return false
			}
		default:
			return false
		}
		for _, l := range p.Libraries {
			if l.Name == "" || l.Scope != "prod" && l.Scope != "dev" ||
				len(l.Advisories) == 0 && (l.Abandoned == nil || l.Fix.Available || len(l.Fix.Unresolved) > 0 || l.Rank != 0) ||
				l.Abandoned != nil && p.Ecosystem != "php" || !safeLibrary(l) ||
				l.AffectedCopies != nil && (*l.AffectedCopies < 1 || len(l.Advisories) == 0 ||
					f.Remediation == nil || f.Remediation.Path == "") {
				return false
			}
			for _, a := range l.Advisories {
				if len(a.IDs) == 0 || a.Severity == "" || a.Source == "" {
					return false
				}
			}
		}
		if p.Counts != legacyToolCounts(p) {
			return false
		}
	}
	return f.Run.MatchesProjectTools(f.Projects) && validRemediation(f) && validPlatform(f.Platform) && validPublisherAdvisories(f) &&
		validRuntimes(f) && (f.Totals == nil || reflect.DeepEqual(*f.Totals, model.ComputeTotals(f)))
}

// validPublisherAdvisories checks the state of the check with the publishers: closed states, nothing
// left open under "done", links only, and no local path or control character in its text.
func validPublisherAdvisories(f model.Findings) bool {
	c := f.PublisherAdvisories
	if c == nil {
		// Without the check no advisory can come from it.
		return !slices.ContainsFunc(f.Projects, func(p model.Project) bool {
			return slices.ContainsFunc(p.Libraries, func(l model.Library) bool {
				return slices.ContainsFunc(l.Advisories, func(a model.Advisory) bool { return a.Source == model.SourcePublisher })
			})
		})
	}
	if !slices.Contains([]string{"done", "partial", "rate_limited", "failed", "offline", "nothing_to_ask"}, c.State) || c.NotChecked == nil || c.Undecided == nil ||
		c.State == "done" && len(c.NotChecked)+len(c.Undecided) > 0 {
		return false
	}
	for _, n := range c.NotChecked {
		if n.Ecosystem == "" || n.Reason == "" || n.Project == "" && n.Package == "" || n.Project != "" && !relative(n.Project) ||
			slices.ContainsFunc(append([]string{n.Ecosystem, n.Package, n.Version, n.Reason, n.Cause}, n.Repositories...), unsafeText) {
			return false
		}
	}
	for _, u := range c.Undecided {
		if !relative(u.Project) || u.Package == "" || u.Version == "" || u.ID == "" || u.URL == "" || model.AdvisoryURL(u.URL) != u.URL ||
			!safeStatement(u.PublisherStatement) || slices.ContainsFunc([]string{u.Ecosystem, u.Package, u.Version, u.ID, u.Severity}, unsafeText) {
			return false
		}
	}
	return true
}

// safeStatement accepts an empty list of entries: an advisory without one is undecided.
func safeStatement(s model.PublisherStatement) bool {
	return s.Repository != "" && !unsafeText(s.Published) && s.Entries != nil && !unsafeText(s.Repository) &&
		!slices.ContainsFunc(s.Entries, func(e model.PublisherEntry) bool {
			return slices.ContainsFunc([]string{e.Ecosystem, e.Package, e.Range, e.Patched}, unsafeText)
		})
}

// validRuntimes checks the runtime lifecycle view: closed statuses, rows of the bundle's
// projects that name its declarations, and no local path or control character in its text.
func validRuntimes(f model.Findings) bool {
	r := f.Runtimes
	if r == nil {
		return true
	}
	if r.Summary == nil || r.Declarations == nil || r.Limits == nil || !digestPattern.MatchString(r.Schedule.SHA256) ||
		slices.ContainsFunc([]string{r.Algorithm, r.Schedule.ID, r.Schedule.Retrieved}, unsafeText) ||
		slices.ContainsFunc(r.Limits, unsafeText) {
		return false
	}
	if _, err := time.Parse(time.RFC3339Nano, r.AssessedAt); err != nil {
		return false
	}
	ecosystems := map[[2]string]bool{}
	projectRuntimes := map[[2]string]bool{}
	for _, p := range f.Projects {
		if runtime := model.RuntimeOfEcosystem(p.Ecosystem); runtime != "" && p.Status != "excluded" {
			ecosystems[[2]string{p.Dir, p.Ecosystem}] = true
			projectRuntimes[[2]string{p.Dir, runtime}] = true
		}
	}
	declarations := map[string]model.RuntimeDeclaration{}
	for _, d := range r.Declarations {
		if _, seen := declarations[d.ID]; seen || !projectRuntimes[[2]string{d.Project, d.Runtime}] ||
			d.Normalized == nil || d.Limits == nil || d.File != "" && (d.File == "." || !relative(d.File)) ||
			slices.ContainsFunc([]string{d.ID, d.File, d.Source, d.Declaration, d.Field, d.Context, d.Marker, d.Environment,
				d.Kind, d.Binding, d.StageRole, d.ServerRole, d.Ref, d.RecordSHA256}, unsafeText) ||
			slices.ContainsFunc(d.Limits, unsafeText) || slices.ContainsFunc(d.Normalized, unsafeText) {
			return false
		}
		declarations[d.ID] = d
	}
	for _, row := range r.Summary {
		if !ecosystems[[2]string{row.Project, row.Ecosystem}] || row.Runtime != model.RuntimeOfEcosystem(row.Ecosystem) ||
			!validRuntimeRow(row, declarations) {
			return false
		}
	}
	return true
}

func validRuntimeRow(row model.RuntimeRow, declarations map[string]model.RuntimeDeclaration) bool {
	if !slices.Contains(model.RuntimeStatuses, row.Status) ||
		!slices.Contains([]string{"exact", "floor", "none"}, row.Governing) || row.Reasons == nil || row.Lines == nil ||
		row.Listed == nil || row.Declarations == nil || row.Limits == nil ||
		slices.ContainsFunc([]string{row.Environment, row.Context, row.Suggested, row.SuggestedEnd, row.SuggestedReason,
			row.Fallback, row.FallbackEnd}, unsafeText) ||
		slices.ContainsFunc(row.Limits, unsafeText) || slices.ContainsFunc(row.Reasons, unsafeText) {
		return false
	}
	for _, line := range row.Lines {
		if !slices.Contains(model.RuntimeStatuses, line.Status) ||
			slices.ContainsFunc([]string{line.Line, line.End, line.Precision}, unsafeText) {
			return false
		}
	}
	for _, listed := range row.Listed {
		if unsafeText(listed.Line) || unsafeText(listed.Kind) {
			return false
		}
	}
	for _, id := range row.Declarations {
		d, found := declarations[id]
		if !found || d.Project != row.Project || d.Runtime != row.Runtime || d.Environment != row.Environment || d.Context != row.Context {
			return false
		}
	}
	return true
}

func unsafeText(s string) bool {
	return model.HasFilePath(s) || strings.ContainsFunc(s, func(r rune) bool { return r < 0x20 || r == 0x7f })
}

func validRemediation(f model.Findings) bool {
	r := f.Remediation
	if r == nil {
		return true
	}
	if r.Path == "" {
		if r.Schema != "" || r.SHA256 != "" {
			return false
		}
	} else if r.Path != "remediation.json" || r.Schema != model.RemediationSchema ||
		!digestPattern.MatchString(r.SHA256) {
		return false
	}
	if r.Projects == nil || len(r.Projects) != len(f.Projects) {
		return false
	}
	for i, status := range r.Projects {
		if status.Dir != f.Projects[i].Dir || status.Ecosystem != f.Projects[i].Ecosystem ||
			!slices.Contains([]string{"computed", "partial", "unsupported", "not_requested"}, status.Copies) ||
			!slices.Contains([]string{"", "computed", "partial", "unsupported", "not_requested"}, status.Candidates) ||
			slices.ContainsFunc(status.Reasons, model.HasFilePath) ||
			status.Copies == "computed" && r.Path == "" {
			return false
		}
	}
	return true
}

func legacyToolCounts(p model.Project) model.Counts {
	if !slices.ContainsFunc(p.Libraries, func(l model.Library) bool { return l.Rank != 0 }) {
		return model.Count(p.Libraries)
	}
	libraries := slices.Clone(p.Libraries)
	for i := range libraries {
		libraries[i].Advisories = slices.Clone(libraries[i].Advisories)
		libraries[i].PythonVersion = p.Ecosystem == "python"
	}
	model.SortLibraries(libraries)
	return model.Count(libraries)
}

var revisionPattern = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)
var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func safeProject(p model.Project) bool {
	if slices.ContainsFunc([]string{p.Name, p.Language, p.Ecosystem, p.Tool.Name, p.Tool.Version, p.Tool.Pinned, p.Reason, p.ScopeRule}, model.HasFilePath) ||
		slices.ContainsFunc(p.Workspaces, func(p string) bool { return !relative(p) }) {
		return false
	}
	if p.Lockfile != nil {
		names := map[string]string{"npm": "package-lock.json", "pnpm": "pnpm-lock.yaml", "composer": "composer.lock"}
		name := names[p.Tool.Name]
		if model.NodeEcosystem(p.Ecosystem) {
			// A Node project's lockfile is keyed by its ecosystem; its tool is the manager, or
			// OSV-Scanner for Yarn (D-3).
			name = model.NodeLockName(p.Ecosystem)
			tool := p.Ecosystem
			if p.Ecosystem == model.EcosystemYarn {
				tool = "osv-scanner"
			}
			if p.Tool.Name != tool {
				name = ""
			}
		}
		if name == "" || !relative(p.Lockfile.Path) || p.Lockfile.Path != path.Join(p.Dir, name) ||
			!digestPattern.MatchString(p.Lockfile.SHA256) && (p.Status == "audited" || p.Lockfile.SHA256 != "") {
			return false
		}
	}
	validInput := func(input model.Input) bool {
		return relative(input.Path) && strings.HasPrefix(input.Path, "raw/projects/") && digestPattern.MatchString(input.SHA256)
	}
	for _, input := range p.Inputs {
		if !validInput(input) || input.Scope != "all" && input.Scope != "prod" && (p.Ecosystem != "python" || input.Scope != "dev") {
			return false
		}
	}
	if p.Markers != nil && (p.Tool.Name != "pip-audit" ||
		slices.ContainsFunc([]string{p.Markers.Version, p.Markers.Platform, p.Markers.Machine}, model.HasFilePath) ||
		p.Markers.Measured != "" && !model.IsVersion(p.Markers.Measured)) {
		return false
	}
	if len(p.PythonInputs) > 0 && p.Ecosystem != "python" {
		return false
	}
	var outputs []model.Input
	seen := map[string]bool{}
	for _, input := range p.PythonInputs {
		if input.Source == "." || !relative(input.Source) || seen[input.Source] || model.HasFilePath(input.Reason) ||
			!slices.Contains([]string{"all", "prod", "dev"}, input.Scope) ||
			!slices.Contains([]string{"audited", "partial", "failed", "unpinned"}, input.Status) ||
			(input.Status == "audited") != (input.Reason == "") ||
			(input.Status == "audited" || input.Status == "partial") && input.Output == nil ||
			input.Status == "partial" && len(input.NotAudited) == 0 || input.Status == "audited" && len(input.NotAudited) != 0 ||
			slices.ContainsFunc(input.NotAudited, func(l model.UnauditedLine) bool { return !l.Valid() || !relative(l.File) }) ||
			p.Status == "audited" && input.Status != "audited" ||
			input.Snapshot != nil && (!validInput(*input.Snapshot) || input.Snapshot.Scope != "source") {
			return false
		}
		seen[input.Source] = true
		if input.Output != nil {
			if input.Snapshot == nil || !validInput(*input.Output) || input.Output.Scope != input.Scope {
				return false
			}
			outputs = append(outputs, *input.Output)
		}
	}
	return len(p.PythonInputs) == 0 || slices.Equal(outputs, p.Inputs)
}

func safeLibrary(l model.Library) bool {
	if l.Abandoned != nil && model.HasFilePath(l.Abandoned.Replacement) {
		return false
	}
	if slices.ContainsFunc([]string{l.Name, l.Version, l.Fix.Package, l.Fix.Target, l.Fix.Change, l.Fix.Source}, model.HasFilePath) ||
		slices.ContainsFunc(l.Fix.Unresolved, model.HasFilePath) ||
		slices.ContainsFunc(l.Fix.AboveLastAffected, func(a model.LastAffected) bool {
			return model.HasFilePath(a.ID) || model.HasFilePath(a.Version)
		}) {
		return false
	}
	for _, p := range l.Paths {
		if !relative(p.Workspace) || slices.ContainsFunc(p.Chain, model.HasFilePath) {
			return false
		}
	}
	for _, a := range l.Advisories {
		if slices.ContainsFunc([]string{a.Title, a.Severity, a.Affected, a.Patched, a.Source}, model.HasFilePath) ||
			slices.ContainsFunc(a.IDs, model.HasFilePath) || slices.ContainsFunc(a.FixVersions, func(v string) bool { return !model.IsPythonVersion(v) }) || slices.ContainsFunc(a.CWE, model.HasFilePath) ||
			a.CVSS != nil && model.HasFilePath(a.CVSS.Vector) ||
			a.URL != "" && model.AdvisoryURL(a.URL) != a.URL ||
			(a.Source == model.SourcePublisher) != (a.Publisher != nil) || a.Publisher != nil && (len(a.Publisher.Entries) == 0 || !safeStatement(*a.Publisher)) {
			return false
		}
	}
	return true
}

func relative(p string) bool {
	return p != "" && !path.IsAbs(p) && path.Clean(p) == p && p != ".." && !strings.HasPrefix(p, "../") &&
		!strings.ContainsAny(p, "\\:\x00")
}
