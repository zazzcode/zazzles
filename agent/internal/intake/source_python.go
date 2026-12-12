package intake

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
)

type pythonRun struct {
	Source   string         `json:"source"`
	Scope    string         `json:"scope"`
	Snapshot *evidence      `json:"snapshot"`
	Sources  []pythonSource `json:"sources"`
	Pass     *detector      `json:"pass"`
}

type pythonSource struct {
	Source string   `json:"source"`
	Raw    evidence `json:"raw"`
}

type pythonReport struct {
	Source string `json:"source"`
	Status string `json:"status"`
	Reason string `json:"reason"`
}

type pythonMarkers struct {
	Version  string `json:"version"`
	Platform string `json:"platform"`
	Machine  string `json:"machine"`
}

var pythonRequirementsName = regexp.MustCompile(`(?i)(?:^|[-_.])requirements(?:[-_.]|$)`)
var pythonConstraintsName = regexp.MustCompile(`(?i)(?:^|[-_.])constraints(?:[-_.]|$)`)

func pythonInput(name string) (dir, kind string) {
	dir, file := path.Dir(name), path.Base(name)
	switch file {
	case "uv.lock", "poetry.lock", "Pipfile.lock", "pdm.lock", "pylock.toml":
		return dir, "lock"
	case "pyproject.toml", "setup.py", "setup.cfg", "Pipfile":
		return dir, "metadata"
	case "osv-scanner.toml":
		return dir, "scanner_config"
	case ".python-version":
		return dir, "runtime_pin"
	}
	inRequirements := false
	for candidate := dir; candidate != "."; candidate = path.Dir(candidate) {
		if path.Base(candidate) == "requirements" {
			dir, inRequirements = path.Dir(candidate), true
			break
		}
	}
	lower := strings.ToLower(file)
	if !strings.HasSuffix(lower, ".txt") && !strings.HasSuffix(lower, ".in") {
		return dir, ""
	}
	if inRequirements || pythonRequirementsName.MatchString(file) {
		return dir, "requirements"
	}
	if pythonConstraintsName.MatchString(file) {
		return dir, "included_source"
	}
	return dir, ""
}

func (d *CoverageDiagnostic) reconcilePython(snapshot *committedSnapshot, saved *capture) error {
	inputs := map[string]*diagnosticInput{}
	projects := map[string]bool{}
	locks := map[string]bool{}
	hasTOMLLock := false
	for _, name := range slices.Sorted(maps.Keys(snapshot.objects)) {
		dir, kind := pythonInput(name)
		if kind == "" || inventoryExcluded(path.Dir(name)) {
			continue
		}
		id := "python:" + dir
		if err := addDiagnosticInput(snapshot, inputs, id, name, kind); err != nil {
			return err
		}
		switch kind {
		case "metadata", "requirements":
			projects[id] = true
		case "lock":
			projects[id], locks[id] = true, true
			hasTOMLLock = hasTOMLLock || path.Base(name) != "Pipfile.lock"
		}
	}
	for _, input := range inputs {
		if input.Kind == "included_source" || !projects[input.ProjectID] {
			input.ProjectID = ""
		}
	}
	if len(projects) == 0 {
		d.Reasons = append(d.Reasons, "no recognized committed Python inputs")
	}
	if hasTOMLLock {
		d.Reasons = append(d.Reasons, "Audit labels TOML lock packages as production without identifying the deployed groups")
	}
	for id, report := range saved.reports {
		if _, expected := projects[id]; report.Ecosystem == "python" && !expected {
			projects[id] = false
		}
	}
	for _, id := range slices.Sorted(maps.Keys(projects)) {
		p := diagnosticProject{ID: id, Expected: projects[id], Outcome: "missing", Reason: "project missing from manifest or findings",
			Passes: []diagnosticPass{}, Observations: []diagnosticLibrary{}}
		run, report := saved.projects[id], saved.reports[id]
		if run != nil && report != nil {
			var err error
			p, err = diagnosticsForProject(report)
			if err != nil {
				return err
			}
			p.Expected = projects[id]
			p.Passes, err = pythonPassDiagnostics(snapshot, inputs, run, report, d.CaptureMode)
			if err != nil {
				return err
			}
		}
		d.Projects = append(d.Projects, p)
	}
	for _, entry := range inputs {
		if entry.Kind == "requirements" && entry.Status == "held" && len(entry.Reasons) == 0 && locks[entry.ProjectID] {
			entry.Reasons = append(entry.Reasons, "no matching raw Audit source in this scope; Audit may skip requirements when a lock is present")
		}
	}
	d.Inputs = orderedDiagnosticInputs(inputs)
	return nil
}

func addDiagnosticInput(snapshot *committedSnapshot, inputs map[string]*diagnosticInput, id, name, kind string) error {
	if inputs[name] != nil {
		return nil
	}
	if len(inputs) == diagnosticInputLimit {
		return fmt.Errorf("committed source inventory exceeds %d diagnostic inputs", diagnosticInputLimit)
	}
	entry := &diagnosticInput{Path: name, ProjectID: id, Kind: kind, Status: "held"}
	inputs[name] = entry
	object := snapshot.objects[name]
	switch {
	case object.id == "":
		entry.Reasons = append(entry.Reasons, "Audit source is absent from the committed revision")
	case !relativePath(name) || object.kind != "blob" || (object.mode != "100644" && object.mode != "100755"):
		entry.Reasons = append(entry.Reasons, "committed source is unsafe or is not a regular blob")
	default:
		blob, err := snapshot.blob(object.id, findingsLimit)
		if err != nil {
			return fmt.Errorf("read committed source %q: %w", name, err)
		}
		entry.SHA256 = blob.sha256
	}
	return nil
}

func pythonPassDiagnostics(snapshot *committedSnapshot, inputs map[string]*diagnosticInput, run *projectRun, report *projectReport, mode string) ([]diagnosticPass, error) {
	passes := make([]diagnosticPass, 0, len(run.Python))
	observations := make(map[string]pythonReport, len(report.PythonInputs))
	for _, observation := range report.PythonInputs {
		observations[observation.Source] = observation
	}
	for _, entry := range run.Python {
		source := path.Join(report.Dir, entry.Source)
		kind := "requirements"
		raw := entry.Sources
		if report.Tool.Name == "osv-scanner" {
			kind = "lock"
			if entry.Snapshot != nil {
				raw = append(slices.Clone(raw), pythonSource{Source: entry.Source, Raw: *entry.Snapshot})
			}
		}
		if err := addDiagnosticInput(snapshot, inputs, report.id(), source, kind); err != nil {
			return nil, err
		}
		info := observations[entry.Source]
		pass := diagnosticPass{Source: source, Scope: entry.Scope, Status: info.Status, Reason: info.Reason}
		if entry.Snapshot != nil {
			pass.SnapshotSHA256 = entry.Snapshot.SHA256
		}
		if entry.Pass != nil {
			pass.Exit, pass.ResponseSHA256 = entry.Pass.Exit, entry.Pass.Input.SHA256
		}
		rawPaths, bound, err := bindPythonPassSources(snapshot, inputs, report, source, raw)
		if err != nil {
			return nil, err
		}
		pass.SourcesBound = bound
		switch {
		case info.Status != "audited":
			holdDiagnosticInput(inputs[source], info.Reason)
		case mode != "run" || pass.Exit == nil || (*pass.Exit != 0 && *pass.Exit != 1):
			holdDiagnosticInput(inputs[source], "no successful native detector pass")
		case !bound:
			holdDiagnosticInput(inputs[source], "detector input lacks matching raw sources from the committed revision")
		default:
			for _, name := range rawPaths {
				input := inputs[name]
				if (input.ProjectID == "" || input.ProjectID == report.id()) && len(input.Reasons) == 0 {
					input.ProjectID = report.id()
					input.Status = "bound"
				}
			}
		}
		passes = append(passes, pass)
	}
	return passes, nil
}

func holdDiagnosticInput(entry *diagnosticInput, reason string) {
	entry.Status = "held"
	if reason != "" && !slices.Contains(entry.Reasons, reason) {
		entry.Reasons = append(entry.Reasons, reason)
	}
}

func bindPythonPassSources(snapshot *committedSnapshot, inputs map[string]*diagnosticInput, report *projectReport, root string, sources []pythonSource) ([]string, bool, error) {
	names := make([]string, 0, len(sources))
	matched, hasRoot := true, false
	for _, source := range sources {
		name := path.Join(report.Dir, source.Source)
		_, kind := pythonInput(name)
		if kind == "" {
			kind = "included_source"
		}
		if err := addDiagnosticInput(snapshot, inputs, report.id(), name, kind); err != nil {
			return nil, false, err
		}
		input := inputs[name]
		if input.SHA256 == "" || input.SHA256 != source.Raw.SHA256 {
			if input.SHA256 != "" {
				holdDiagnosticInput(input, "raw Audit source SHA-256 differs from the committed blob")
			}
			matched = false
		}
		names = append(names, name)
		hasRoot = hasRoot || name == root
	}
	config := path.Join(report.Dir, "osv-scanner.toml")
	if report.Tool.Name == "osv-scanner" && snapshot.objects[config].id != "" && !slices.Contains(names, config) {
		if err := addDiagnosticInput(snapshot, inputs, report.id(), config, "scanner_config"); err != nil {
			return nil, false, err
		}
		holdDiagnosticInput(inputs[config], "committed OSV-Scanner configuration was omitted from the raw Audit pass")
		matched = false
	}
	return names, matched && hasRoot, nil
}
