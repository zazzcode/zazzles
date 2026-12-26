package intake

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const scannerConfig = "osv-scanner.toml"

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
	case scannerConfig:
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
			declarationsBound, err := bindPythonDeclarations(snapshot, inputs, saved.bundle, run)
			if err != nil {
				return err
			}
			p.incompleteInputs = !declarationsBound || missingPythonSource(inputs, id, d.Scope, locks[id])
		}
		d.Projects = append(d.Projects, p)
	}
	for _, entry := range inputs {
		if entry.Kind == "requirements" && entry.Status == "held" && len(entry.Reasons) == 0 && locks[entry.ProjectID] {
			entry.Reasons = append(entry.Reasons, "no matching raw Audit source in this scope; Audit may skip requirements when a lock is present")
		}
	}
	d.Inputs = append(d.Inputs, orderedDiagnosticInputs(inputs)...)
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
				// Audit captures the exact lock bytes as the OSV-Scanner snapshot.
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
		rawSources, bound, err := bindPassSources(snapshot, inputs, report, raw)
		if err != nil {
			return nil, err
		}
		bound = bound && slices.ContainsFunc(rawSources, func(raw diagnosticRawSource) bool { return raw.Path == source })
		pass.RawSources, pass.SourcesBound = rawSources, bound
		switch {
		case info.Status != "audited":
			holdDiagnosticInput(inputs[source], info.Reason)
		case mode != "run" || pass.Exit == nil || (*pass.Exit != 0 && *pass.Exit != 1):
			holdDiagnosticInput(inputs[source], "no successful native detector pass")
		case !bound:
			holdDiagnosticInput(inputs[source], "detector input lacks matching raw sources from the committed revision")
		default:
			for _, observed := range rawSources {
				input := inputs[observed.Path]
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

// bindPassSources compares the files that a pass read with the committed ones, and reports whether all
// are the same. OSV-Scanner's configuration can hide advisories, so a committed one that the pass did
// not use is no match either.
func bindPassSources(snapshot *committedSnapshot, inputs map[string]*diagnosticInput, report *projectReport, sources []pythonSource) ([]diagnosticRawSource, bool, error) {
	observed := make([]diagnosticRawSource, 0, len(sources))
	config := path.Join(report.Dir, scannerConfig)
	matched, hasConfig := true, false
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
		observed = append(observed, diagnosticRawSource{Path: name, SHA256: source.Raw.SHA256})
		hasConfig = hasConfig || name == config
	}
	if report.Tool.Name == "osv-scanner" && snapshot.objects[config].id != "" && !hasConfig {
		if err := addDiagnosticInput(snapshot, inputs, report.id(), config, "scanner_config"); err != nil {
			return nil, false, err
		}
		holdDiagnosticInput(inputs[config], "committed OSV-Scanner configuration was omitted from the raw Audit pass")
		matched = false
	}
	return observed, matched, nil
}

// Check the committed inventory independently of the passes that survived
// discovery. A source can be bound through an include or constraint.
func missingPythonSource(inputs map[string]*diagnosticInput, id, scope string, locked bool) bool {
	for _, entry := range inputs {
		if entry.ProjectID != id || entry.Status == "bound" {
			continue
		}
		if entry.Kind == "lock" || (entry.Kind == "requirements" && !locked &&
			(scope != "prod" || !pythonDevelopmentPath(entry.Path))) {
			return true
		}
	}
	return false
}

// Match Audit's file-name scope rule, including tokens in parent directories.
func pythonDevelopmentPath(name string) bool {
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	for _, word := range words {
		switch word {
		case "dev", "test", "tests", "lint", "docs", "ci":
			return true
		}
	}
	return false
}

// Audit records sanitized declarations, not a digest of the original TOML.
// Only an exact byte match can bind them here. Do not approximate the
// producer's normalization or infer equality from the revision label.
func bindPythonDeclarations(snapshot *committedSnapshot, inputs map[string]*diagnosticInput, bundle Bundle, run *projectRun) (bool, error) {
	var declarations struct {
		Manifest   []byte            `json:"pyproject"`
		Workspaces map[string][]byte `json:"workspaces"`
	}
	if ref := run.PythonDeclarations; ref != nil {
		if !relativePath(ref.Path) {
			return false, fmt.Errorf("invalid Python declaration path")
		}
		root, err := os.OpenRoot(bundleBase(bundle.Directory))
		if err != nil {
			return false, err
		}
		defer root.Close()
		raw, err := readPinned(root, ref.Path, ref.SHA256, findingsLimit)
		if err != nil {
			return false, err
		}
		if err := json.Unmarshal(raw, &declarations); err != nil {
			return false, err
		}
	}
	paths := declarations.Workspaces
	if paths == nil {
		paths = map[string][]byte{}
	}
	paths["pyproject.toml"] = declarations.Manifest
	bound := true
	for _, file := range slices.Sorted(maps.Keys(paths)) {
		name := path.Join(run.Project.Dir, file)
		if len(paths[file]) == 0 && snapshot.objects[name].id == "" {
			continue
		}
		if err := addDiagnosticInput(snapshot, inputs, run.Project.id(), name, "metadata"); err != nil {
			return false, err
		}
		input := inputs[name]
		switch {
		case len(paths[file]) == 0:
			holdDiagnosticInput(input, "missing Python declarations, capture with --remediation-facts")
		case digest(paths[file]) != input.SHA256:
			holdDiagnosticInput(input, "sanitized Python declarations cannot be bound to the committed bytes")
		default:
			if len(input.Reasons) == 0 {
				input.Status = "bound"
			}
			continue
		}
		bound = false
	}
	return bound, nil
}
