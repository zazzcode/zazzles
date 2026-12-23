package cli

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/osvscanner"
	"github.com/zazzcode/zazzles/audit/internal/parse/pipaudit"
	"github.com/zazzcode/zazzles/audit/internal/parse/python"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

type pythonRun struct {
	Source      string         `json:"source"`
	Scope       string         `json:"scope"`
	Status      string         `json:"status,omitempty"`
	Reason      string         `json:"reason,omitempty"`
	Snapshot    *model.Input   `json:"snapshot,omitempty"`
	Sources     []pythonSource `json:"sources,omitempty"`
	Pass        *passRun       `json:"pass,omitempty"`
	Diagnostics *model.Input   `json:"diagnostics,omitempty"`
	// NotAudited lists the requirement lines left out of the snapshot.
	NotAudited []model.UnauditedLine `json:"not_audited,omitempty"`
}

type pythonSource struct {
	Source string      `json:"source"`
	Raw    model.Input `json:"raw"`
}

func planPython(plan run.PythonPlan, p model.Project, scope string) []pythonRun {
	var entries []pythonRun
	for _, file := range plan.Files {
		selected := run.PythonInputScope(p.Dir, file)
		if p.Tool.Name == run.OSVScanner {
			selected = "all"
		}
		if scope == "prod" && selected == "dev" {
			continue
		}
		entries = append(entries, pythonRun{Source: file, Scope: selected})
	}
	return entries
}

func pythonEvidenceName(index int, name string) string {
	return path.Join("python", strconv.Itoa(index+1), name)
}

func (b *bundle) savePythonInput(project, index int, prepared run.PythonInput) {
	p := &b.Manifest.Projects[project].Python[index]
	p.Status, p.Reason, p.NotAudited = prepared.Status, prepared.Reason, prepared.NotAudited
	if p.Status != "" {
		return
	}
	p.Snapshot = b.addRaw(project, pythonEvidenceName(index, "input"), "source", prepared.Snapshot)
	for n, file := range prepared.Files {
		raw := b.addRaw(project, pythonEvidenceName(index, "source-"+strconv.Itoa(n+1)), "source", file.Data)
		p.Sources = append(p.Sources, pythonSource{Source: file.Path, Raw: *raw})
	}
}

func (b *bundle) savePythonPass(project, index int, result run.Result) {
	p := &b.Manifest.Projects[project].Python[index]
	p.Pass = &passRun{Scope: p.Scope, Exit: result.Exit, Reason: result.Reason,
		Input: *b.addRaw(project, pythonEvidenceName(index, "stdout.json"), p.Scope, result.Stdout)}
	if len(result.Stderr) != 0 {
		p.Diagnostics = b.addRaw(project, pythonEvidenceName(index, "stderr.txt"), "diagnostic", result.Stderr)
	}
}

func (b *bundle) runPython(project int, target string, env Env, stderr io.Writer, timeout time.Duration) {
	p := &b.Manifest.Projects[project]
	dir := filepath.Join(target, p.Project.Dir)
	var tool run.CheckedTool
	checked := false
	if len(p.Python) == 0 {
		p.Project.Status, p.Project.Reason = "failed", "no Python inputs for the requested scope"
		return
	}
	for index := range p.Python {
		input := &p.Python[index]
		if env.Context.Err() != nil {
			input.Status, input.Reason = "failed", "canceled"
			continue
		}
		prepared := run.PreparePython(dir, input.Source)
		b.savePythonInput(project, index, prepared)
		if prepared.Status != "" {
			continue
		}
		if !checked {
			tool = run.CheckTool(env.Context, env.vars, p.Project.Tool.Name, target, dir, "", timeout)
			checked = true
			if tool.Supports() {
				p.Project.Tool.Version, p.Project.Markers = tool.Version, b.withMeasuredPython(p.Project.Dir, tool.Markers)
				if !tool.Tested {
					b.projectLimit(*p, p.Project.Tool.Name+" "+tool.Version+" is untested")
				}
			} else {
				toolDiagnostic(stderr, tool.Diagnostic)
			}
		}
		if !tool.Supports() {
			input.Status, input.Reason = "failed", tool.Reason
			continue
		}
		result := run.AuditPython(env.Context, tool, prepared)
		toolDiagnostic(stderr, result.Stderr)
		b.savePythonPass(project, index, result)
	}
}

// withMeasuredPython adds the application's own Python release to the audit tool's markers, when
// the runtime evidence names exactly one for the project.
func (b *bundle) withMeasuredPython(dir string, markers *model.PythonMarkers) *model.PythonMarkers {
	measured := ""
	for _, o := range b.observed {
		if o.Project != dir || o.Runtime != "python" || o.Version == measured {
			continue
		}
		if measured != "" {
			return markers
		}
		measured = o.Version
	}
	if markers == nil || measured == "" {
		return markers
	}
	bound := *markers
	bound.Measured = measured
	return &bound
}

// leftOutForMeasured lists the packages that the measured Python installs and that pip-audit left
// out, because their marker is not known to hold on its own Python. A package whose marker cannot
// be read for the measured Python is not listed.
func (b bundle) leftOutForMeasured(p projectRun) []string {
	markers := p.Project.Markers
	if markers == nil || markers.Measured == "" {
		return nil
	}
	own := *markers
	own.Measured = ""
	// A release that another file lists without a marker was audited there.
	audited := map[string]bool{}
	for _, entry := range p.Python {
		if entry.Pass != nil && entry.Pass.Reason == "" {
			releases, _, _ := pipaudit.Reported(b.Raw[entry.Pass.Input.Path])
			maps.Copy(audited, releases)
		}
	}
	var out []string
	for _, entry := range p.Python {
		if entry.Pass == nil || entry.Pass.Reason != "" || entry.Snapshot == nil {
			continue
		}
		_, skipped, ok := pipaudit.Reported(b.Raw[entry.Pass.Input.Path])
		if !ok {
			continue
		}
		for _, pin := range python.ListedPins(entry.Source, b.Raw[entry.Snapshot.Path]) {
			if active, known := python.MarkerActive(pin.Marker, markers); !active || !known || pin.Version == "" || skipped[pin.Name] ||
				audited[pipaudit.ReleaseKey(pin.Name, pin.Version)] {
				continue
			}
			if active, known := python.MarkerActive(pin.Marker, &own); !active || !known {
				out = append(out, pin.Name+" "+pin.Version)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// maxLeftOut bounds the packages the limit names; the rest is counted.
const maxLeftOut = 10

func leftOutText(markers *model.PythonMarkers, names []string) string {
	text := fmt.Sprintf("pip-audit ran on Python %s and left out packages that the measured Python %s installs. They were not audited: %s",
		markers.Version, markers.Measured, strings.Join(names[:min(len(names), maxLeftOut)], ", "))
	if rest := len(names) - maxLeftOut; rest > 0 {
		text += fmt.Sprintf("; and %d more", rest)
	}
	return text
}

func (b *bundle) ingestPython(project int, target string, bindings, versions map[string]string) {
	p := &b.Manifest.Projects[project]
	dir := filepath.Join(target, p.Project.Dir)
	if len(p.Python) == 0 {
		p.Project.Status, p.Project.Reason = "failed", "no Python inputs for the requested scope"
		return
	}
	if len(bindings) != 0 {
		p.Project.Tool.Version = versions[p.Project.Tool.Name]
		if p.Project.Tool.Version == "" {
			p.Project.Tool.Version = "unknown"
			b.projectLimit(*p, "historical audit tool version is unknown")
		}
		if p.Project.Tool.Name == run.PipAudit {
			b.projectLimit(*p, "historical interpreter marker environment is unknown")
		}
	}
	for i := range p.Python {
		input := &p.Python[i]
		prepared := run.PreparePython(dir, input.Source)
		b.savePythonInput(project, i, prepared)
		if prepared.Status != "" {
			continue
		}
		file := bindings[input.Source]
		if file == "" {
			input.Status, input.Reason = "failed", "saved evidence is missing"
			continue
		}
		data, err := run.ReadRegular(file)
		if err != nil {
			input.Status, input.Reason = "failed", "saved evidence could not be read"
			continue
		}
		b.savePythonPass(project, i, run.Result{Stdout: data, Exit: externalExit})
	}
}

func (b bundle) pythonLibraries(p projectRun) ([]model.Library, []model.PythonInput, []model.Input, []string, error) {
	var libraries []model.Library
	inputs := make([]model.PythonInput, 0, len(p.Python))
	outputs := []model.Input{}
	var reasons, limits []string
	var skipped []model.UnauditedLine
	for _, entry := range p.Python {
		info := model.PythonInput{Source: entry.Source, Scope: entry.Scope, Status: entry.Status, Reason: entry.Reason, Snapshot: entry.Snapshot, NotAudited: entry.NotAudited}
		for _, line := range entry.NotAudited {
			// A file read through an include is also an input of its own.
			skipped = model.AddUnauditedLine(skipped, line)
		}
		for _, source := range entry.Sources {
			if source.Source == "osv-scanner.toml" && p.Project.Tool.Name == run.OSVScanner {
				limits = append(limits, "osv-scanner.toml beside "+model.CleanText(entry.Source)+model.LimitSuppressed)
			}
		}
		if entry.Pass != nil {
			info.Output = &entry.Pass.Input
			outputs = append(outputs, entry.Pass.Input)
			rows, err := b.parsePythonPass(p.Project.Tool.Name, entry)
			libraries = append(libraries, rows...)
			if err != nil {
				info.Status, info.Reason = "failed", err.Error()
			} else if len(entry.NotAudited) != 0 {
				info.Status, info.Reason = "partial", model.UnauditedLinesText(entry.NotAudited)
			} else {
				info.Status = "audited"
			}
		}
		if info.Status != "audited" {
			reasons = append(reasons, model.CleanText(info.Source)+": "+info.Reason)
		}
		inputs = append(inputs, info)
	}
	if len(skipped) != 0 {
		limits = append(limits, model.UnauditedLinesText(skipped))
	}
	if names := b.leftOutForMeasured(p); len(names) != 0 {
		limits = append(limits, leftOutText(p.Project.Markers, names))
	}
	var err error
	if len(reasons) != 0 {
		err = errors.New(strings.Join(reasons, "; "))
	}
	return model.MergePythonLibraries(libraries, b.Manifest.Scope), inputs, outputs, limits, err
}

func (b bundle) parsePythonPass(tool string, entry pythonRun) ([]model.Library, error) {
	pass := entry.Pass
	if pass.Reason != "" {
		return nil, errors.New(pass.Reason)
	}
	if pass.Exit == 128 && tool == run.OSVScanner {
		return nil, errors.New("OSV-Scanner exited 128: no packages were extracted")
	}
	if pass.Exit != 0 && pass.Exit != 1 && pass.Exit != externalExit {
		return nil, fmt.Errorf("%s audit exited with code %d", tool, pass.Exit)
	}
	var rows []model.Library
	var err error
	if tool == run.PipAudit {
		rows, err = pipaudit.Read(b.Raw[pass.Input.Path], entry.Scope)
	} else {
		rows, err = osvscanner.Read(b.Raw[pass.Input.Path], b.Raw[entry.Snapshot.Path], entry.Source)
	}
	if err == nil && (pass.Exit == 1 && len(rows) == 0 || pass.Exit == 0 && len(rows) != 0) {
		err = errors.New("tool exit code disagrees with its JSON findings")
	}
	return rows, err
}

func pythonRaw(entry pythonRun) []model.Input {
	var evidence []model.Input
	if entry.Snapshot != nil {
		evidence = append(evidence, *entry.Snapshot)
	}
	for _, source := range entry.Sources {
		evidence = append(evidence, source.Raw)
	}
	if entry.Pass != nil {
		evidence = append(evidence, entry.Pass.Input)
	}
	if entry.Diagnostics != nil {
		evidence = append(evidence, *entry.Diagnostics)
	}
	return evidence
}

func validPythonRuns(i int, project projectRun, m manifest) bool {
	p := project.Project
	if p.ScopeRule == "" || !safeRelative(p.Dir) || p.Dir == "" ||
		p.Ecosystem != "python" || p.Lockfile != nil || project.Lock != nil || len(project.Passes) != 0 ||
		p.Tool.Pinned != "" || len(p.PythonInputs) != 0 || len(p.Inputs) != 0 ||
		(len(project.Python) == 0) != (p.Status != "") {
		return false
	}
	if p.Markers != nil && (p.Tool.Name != run.PipAudit ||
		slices.ContainsFunc([]string{p.Markers.Version, p.Markers.Platform, p.Markers.Machine}, model.HasFilePath) ||
		p.Markers.Measured != "" && !model.IsVersion(p.Markers.Measured)) {
		return false
	}
	seen := map[string]bool{}
	for n, entry := range project.Python {
		if entry.Source == "." || !safeRelative(entry.Source) || seen[entry.Source] ||
			model.HasFilePath(entry.Reason) || !slices.Contains([]string{"", "failed", "unpinned"}, entry.Status) ||
			entry.Status == "" && entry.Reason != "" || entry.Status != "" && entry.Reason == "" ||
			(entry.Pass != nil) != (entry.Status == "") {
			return false
		}
		seen[entry.Source] = true
		if p.Tool.Name == run.OSVScanner {
			if !run.PythonLock(entry.Source) || entry.Scope != "all" {
				return false
			}
		} else if run.PythonLock(entry.Source) || entry.Scope != run.PythonInputScope(p.Dir, entry.Source) ||
			m.Scope == "prod" && entry.Scope == "dev" {
			return false
		}
		if entry.Snapshot != nil && !validEvidence(i, *entry.Snapshot, pythonEvidenceName(n, "input"), "source") ||
			entry.Snapshot == nil && (entry.Pass != nil || len(entry.Sources) != 0) {
			return false
		}
		if entry.Pass != nil {
			pass := entry.Pass
			if pass.Scope != entry.Scope || model.HasFilePath(pass.Reason) || pass.Exit == externalExit && m.Mode != "external" ||
				!validEvidence(i, pass.Input, pythonEvidenceName(n, "stdout.json"), entry.Scope) {
				return false
			}
		}
		if entry.Diagnostics != nil && (entry.Pass == nil ||
			!validEvidence(i, *entry.Diagnostics, pythonEvidenceName(n, "stderr.txt"), "diagnostic")) {
			return false
		}
		if len(entry.NotAudited) != 0 && p.Tool.Name != run.PipAudit {
			return false
		}
		sources := map[string]bool{}
		for k, source := range entry.Sources {
			if !safeRelative(source.Source) || source.Source == "." || sources[source.Source] ||
				p.Tool.Name == run.OSVScanner && source.Source != "osv-scanner.toml" ||
				!validEvidence(i, source.Raw, pythonEvidenceName(n, "source-"+strconv.Itoa(k+1)), "source") {
				return false
			}
			sources[source.Source] = true
		}
		if entry.Snapshot != nil && p.Tool.Name == run.PipAudit && !sources[entry.Source] {
			return false
		}
		if slices.ContainsFunc(entry.NotAudited, func(l model.UnauditedLine) bool {
			return !l.Valid() || !safeRelative(l.File) || entry.Snapshot != nil && !sources[l.File]
		}) {
			return false
		}
	}
	return true
}
