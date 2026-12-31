package run

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	PipAudit     = "pip-audit"
	OSVScanner   = "osv-scanner"
	pythonConfig = "osv-scanner.toml"
)

var pythonLocks = []string{"uv.lock", "poetry.lock", "Pipfile.lock", "pdm.lock", "pylock.toml"}
var pythonMetadata = []string{"pyproject.toml", "setup.py", "setup.cfg", "Pipfile"}
var requirementName = regexp.MustCompile(`(?i)(?:^|[-_.])requirements(?:[-_.]|$)`)
var requirementPin = regexp.MustCompile(`(?i)^[a-z0-9](?:[a-z0-9._-]*[a-z0-9])?(?:\[\s*[a-z0-9][a-z0-9._-]*(?:\s*,\s*[a-z0-9][a-z0-9._-]*)*\s*\])?\s*==\s*([^\s;]+)\s*(;.*)?$`)
var includeOption = regexp.MustCompile(`^(--requirement|--constraint|-r|-c)(?:\s+|=)?(.+)$`)

// pipLineEnd matches each line end of Python's str.splitlines, which pip and pip-audit use.
var pipLineEnd = regexp.MustCompile(`\r\n|[\n\v\f\r\x{1c}-\x{1e}\x{85}\x{2028}\x{2029}]`)

const requirementHash = `--hash(?:=|[ \t]+)[a-zA-Z0-9]+:[a-fA-F0-9]+`
const buildSetting = `--config-settings(?:=|[ \t]+)[a-zA-Z0-9_][a-zA-Z0-9_.-]*=[^\s\p{Z}]+`

// A build setting leaves the source unchanged, but unlike a hash it
// still keeps the requirement out of the audit snapshot.
var hashOption = regexp.MustCompile(`(?:[ \t]+` + requirementHash + `)+$`)
var sourceNeutralOptions = regexp.MustCompile(`(?:[ \t]+(?:` + requirementHash + `|` + buildSetting + `))+$`)

func PythonLock(name string) bool { return slices.Contains(pythonLocks, name) }

func PythonTool(name string) bool { return name == PipAudit || name == OSVScanner }

func pythonDev(name string) bool {
	return hasWord(name, "dev", "test", "tests", "lint", "docs", "ci")
}

// hasWord reports whether one of the words stands in a path as a word of its own.
func hasWord(name string, words ...string) bool {
	return slices.ContainsFunc(strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), func(word string) bool { return slices.Contains(words, word) })
}

func requirementFile(name string, inRequirements bool) bool {
	lower := strings.ToLower(name)
	return (strings.HasSuffix(lower, ".txt") || strings.HasSuffix(lower, ".in")) &&
		(inRequirements || requirementName.MatchString(lower))
}

type PythonPlan struct {
	Files []string
}

func PythonInputScope(dir, name string) string {
	if pythonDev(path.Join(dir, name)) {
		return "dev"
	}
	return "prod"
}

func (d *directory) pythonMarker() string {
	for _, name := range pythonMetadata {
		if d.files[name] != nil {
			return name
		}
	}
	return ""
}

func pythonCandidates(d *directory) bool {
	if d.pythonMarker() != "" {
		return true
	}
	for name := range d.files {
		if PythonLock(name) || requirementFile(name, false) {
			return true
		}
	}
	return false
}

func collectPython(root string, dirs map[string]*directory, order []string, result *Discovery) []model.Project {
	var projects []model.Project
	requirements := make(map[string][]string)
	for _, rel := range order {
		d := dirs[rel]
		owner := rel
		// requirements/ is a layout within its enclosing project, not a project by itself.
		for current := rel; current != "."; current = path.Dir(current) {
			if path.Base(current) == "requirements" {
				owner = path.Dir(current)
				break
			}
		}
		for name := range d.files {
			if requirementFile(name, owner != rel) {
				file, err := filepath.Rel(owner, path.Join(rel, name))
				if err == nil {
					requirements[owner] = append(requirements[owner], filepath.ToSlash(file))
				}
			}
		}
	}
	for _, rel := range order {
		d := dirs[rel]
		files := requirements[rel]
		slices.Sort(files)
		var locks []string
		for _, name := range pythonLocks {
			if d.files[name] != nil {
				locks = append(locks, name)
			}
		}
		p := project(rel, "python", "Python")
		limit := func(s string) { result.Limits = append(result.Limits, rel+" (python): "+s) }
		switch {
		case len(locks) != 0:
			p.Tool.Name = OSVScanner
			if len(files) != 0 {
				limit(model.LimitSkippedRequirements + model.CleanText(strings.Join(files, ", ")))
			}
			if slices.ContainsFunc(locks, func(name string) bool { return name != "Pipfile.lock" }) {
				p.ScopeRule = "lockfile has no split"
				limit(model.LimitNoScopeSplit)
			} else {
				p.ScopeRule = "Pipfile.lock default and develop"
			}
			files = locks
		case len(files) != 0:
			p.Tool.Name = PipAudit
			p.ScopeRule = "file names"
			files = requirementInputs(filepath.Join(root, rel), files)
			if len(files) == 1 && PythonInputScope(rel, files[0]) == "prod" {
				p.ScopeRule = "single file, all production"
			}
			limit(model.LimitUnlisted)
			limit("directness is unknown from flattened requirements pins")
		case d.pythonMarker() != "":
			marker := d.pythonMarker()
			p.Status = "no_lockfile"
			p.Reason = marker + " has no auditable Python input; in a trusted checkout run " + pythonLockCommand(filepath.Join(root, rel), marker)
		default:
			continue
		}
		projects = append(projects, p)
		result.Python[rel] = PythonPlan{Files: files}
	}
	return projects
}

var markerSection = regexp.MustCompile(`(?m)^\s*\[tool\.(uv|poetry|pdm)(?:\.[^\]\n]+)?\]\s*(?:#.*)?$`)

func pythonLockCommand(dir, marker string) string {
	if marker == "Pipfile" {
		return "pipenv lock"
	}
	if marker == "pyproject.toml" {
		data, err := ReadRegular(filepath.Join(dir, marker))
		if err == nil {
			if match := markerSection.FindSubmatch(data); match != nil {
				return string(match[1]) + " lock"
			}
			if strings.Contains(string(data), "[tool.pip-tools]") {
				return "pip-compile pyproject.toml"
			}
		}
	}
	return "uv lock"
}

// PythonSource retains one exact source file from a validated input graph.
type PythonSource struct {
	Path string
	Data []byte
}

// PythonInput is a read-only snapshot and the files from which it was prepared.
type PythonInput struct {
	Name           string
	Snapshot       []byte
	Files          []PythonSource
	Status, Reason string
	// NotAudited lists the requirement lines left out of Snapshot because Audit cannot check them.
	NotAudited []model.UnauditedLine
	validated  bool
}

type requirementGraph struct {
	root        *os.Root
	input       *PythonInput
	seen        map[string]bool
	active      map[string]bool
	included    map[string]bool
	constraints map[string]bool
	lines       []string
	// gapStatus and gapReason describe the first line left out, for an input with no pin at all.
	gapStatus, gapReason string
}

// requirementInputs gives the files to audit: the discovered ones, and what they include with -r. That another
// file names one with -c says nothing about whether it is installed itself. So it stays, unless its path says that
// it holds constraints, and a file whose path does not say so names it.
func requirementInputs(dir string, discovered []string) []string {
	required, constraints := map[string]bool{}, map[string]bool{}
	holdsConstraints := func(name string) bool { return hasWord(name, "constraint", "constraints") }
	for _, name := range discovered {
		installed, obeyed := RequirementNames(dir, name)
		for _, file := range installed {
			required[file] = true
		}
		for _, file := range obeyed {
			constraints[file] = constraints[file] || !holdsConstraints(name)
		}
	}
	for _, name := range discovered {
		if !constraints[name] || !holdsConstraints(name) {
			required[name] = true
		}
	}
	return slices.Sorted(maps.Keys(required))
}

// RequirementNames gives the files that a requirements file names, itself or through another one: those that it
// installs with -r, and those that it only obeys with -c.
func RequirementNames(dir, name string) (installed, obeyed []string) {
	g := prepareRequirements(dir, name)
	for file := range g.constraints {
		if !g.included[file] {
			obeyed = append(obeyed, file)
		}
	}
	slices.Sort(obeyed)
	return slices.Sorted(maps.Keys(g.included)), obeyed
}

func PreparePython(dir, name string) PythonInput {
	if !PythonLock(name) {
		return *prepareRequirements(dir, name).input
	}
	result := PythonInput{Name: name}
	root, err := os.OpenRoot(dir)
	if err != nil {
		result.Status, result.Reason = "failed", "project directory could not be opened"
		return result
	}
	defer root.Close()
	data, err := readPythonSource(root, name)
	if err != nil {
		result.Status, result.Reason = "failed", "lockfile is unreadable or nonregular"
		return result
	}
	result.Snapshot = data
	result.validated = true
	config, err := readPythonSource(root, pythonConfig)
	switch {
	case err == nil:
		result.Files = []PythonSource{{pythonConfig, config}}
	case !errors.Is(err, fs.ErrNotExist):
		result.Status, result.Reason = "failed", "osv-scanner.toml is unreadable or nonregular"
	}
	return result
}

// PythonSourceParentOK rejects symlinks in the directory of a Python source.
// Check again at hashing time because the detector may have changed the path.
func PythonSourceParentOK(root *os.Root, name string) bool {
	return checkPythonPath(root, path.Dir(name), true) == nil
}

// RequirementSources returns local includes and constraints reached through the
// selected roots. A missing or nonregular leaf still has a state to capture, but
// its directory must have passed the same confinement checks as a detector input.
func RequirementSources(project *os.Root, roots []string) []string {
	sources := make(map[string]bool)
	for _, name := range roots {
		g := readRequirements(project, name)
		for _, children := range []map[string]bool{g.included, g.constraints} {
			for file := range children {
				if !sources[file] && PythonSourceParentOK(project, file) {
					sources[file] = true
				}
			}
		}
	}
	return slices.Sorted(maps.Keys(sources))
}

// InstalledRequirements names the files of an input whose requirements pip installs: the input
// and every -r include, also one that a constraints file names. The other files are constraints.
// sources holds each file's bytes.
func InstalledRequirements(name string, sources map[string][]byte) map[string]bool {
	installed, seen := map[string]bool{name: true}, map[string]bool{name: true}
	for queue := []string{name}; len(queue) > 0; queue = queue[1:] {
		for _, line := range ConfigLines(sources[queue[0]]) {
			match := includeOption.FindStringSubmatch(uncomment(line))
			if match == nil {
				continue
			}
			child, _, ok := includePath(path.Dir(queue[0]), match[2])
			if !ok {
				continue
			}
			installed[child] = installed[child] || match[1] == "-r" || match[1] == "--requirement"
			if !seen[child] {
				seen[child] = true
				queue = append(queue, child)
			}
		}
	}
	return installed
}

func readRequirements(root *os.Root, name string) requirementGraph {
	g := requirementGraph{root: root, input: &PythonInput{Name: name}, seen: map[string]bool{},
		active: map[string]bool{}, included: map[string]bool{}, constraints: map[string]bool{}}
	if reason := g.read(name, false); reason != "" {
		g.fail("failed", name, 0, reason)
	}
	if len(g.lines) == 0 && g.gapStatus != "" && g.input.Status == "" {
		g.input.Status, g.input.Reason = g.gapStatus, g.gapReason
	}
	return g
}

func prepareRequirements(dir, name string) requirementGraph {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return requirementGraph{input: &PythonInput{Name: name, Status: "failed", Reason: "project directory could not be opened"}}
	}
	defer root.Close()
	g := readRequirements(root, name)
	input := g.input
	if input.Status == "" {
		input.validated = true
		input.Snapshot = []byte(strings.Join(g.lines, "\n"))
		if len(g.lines) > 0 {
			input.Snapshot = append(input.Snapshot, '\n')
		}
	}
	return g
}

// read adds the requirements of one file. It returns why the file itself cannot be read, which
// ends the input for its root and leaves out one line for an include.
func (g *requirementGraph) read(name string, constraint bool) string {
	if g.active[name] {
		g.fail("failed", name, 0, "requirements include cycle")
		return ""
	}
	key := fmt.Sprintf("%t:%s", constraint, name)
	if g.seen[key] || g.input.Status != "" {
		return ""
	}
	if len(g.seen) >= 256 {
		g.fail("failed", name, 0, "requirements include graph exceeds 256 inputs")
		return ""
	}
	data, err := readPythonSource(g.root, name)
	if err != nil {
		return "requirements input is unsafe, unreadable or nonregular"
	}
	if !utf8.Valid(data) || bytes.ContainsRune(data, 0) {
		return "requirements input is not valid UTF-8 text"
	}
	if !slices.ContainsFunc(g.input.Files, func(source PythonSource) bool { return source.Path == name }) {
		g.input.Files = append(g.input.Files, PythonSource{name, data})
	}
	g.seen[key], g.active[name] = true, true
	defer delete(g.active, name)
	// A line that only pip sees would escape the check or reach pip-audit inside another line.
	s := bufio.NewScanner(bytes.NewReader(pipLineEnd.ReplaceAll(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), []byte("\n"))))
	s.Buffer(make([]byte, 4096), 1024*1024)
	var logical strings.Builder
	start := 1
	for line := 1; s.Scan(); line++ {
		text := s.Text()
		comment := strings.HasPrefix(strings.TrimSpace(text), "#")
		if logical.Len() == 0 {
			start = line
			if comment {
				continue
			}
		}
		// pip's requirements parser joins escaped lines without adding a
		// separator. An intervening comment closes the logical line.
		if !comment && strings.HasSuffix(text, "\\") {
			logical.WriteString(strings.Trim(text, "\\"))
			continue
		}
		if comment {
			logical.WriteByte(' ')
		}
		logical.WriteString(text)
		g.line(name, start, uncomment(logical.String()), constraint)
		logical.Reset()
		if g.input.Status != "" {
			return ""
		}
	}
	if s.Err() != nil {
		g.fail("failed", name, start, "requirements line exceeds size limit")
	} else if logical.Len() != 0 {
		g.line(name, start, uncomment(logical.String()), constraint)
	}
	return ""
}

func (g *requirementGraph) line(name string, number int, line string, constraint bool) {
	if match := includeOption.FindStringSubmatch(line); match != nil {
		child, traversed, ok := includePath(path.Dir(name), match[2])
		if !ok {
			g.skipInclude(name, number, "unsafe requirements include")
			return
		}
		for _, dir := range traversed {
			if err := checkPythonPath(g.root, dir, true); err != nil {
				g.skipInclude(name, number, "unsafe or unreadable requirements include directory")
				return
			}
		}
		// As in pip, -r installs its file's requirements even when a constraints file holds it.
		asConstraint := match[1] == "-c" || match[1] == "--constraint"
		if asConstraint {
			g.constraints[child] = true
		} else {
			g.included[child] = true
		}
		if reason := g.read(child, asConstraint); reason != "" {
			g.skipInclude(name, number, reason)
		}
		return
	}
	if !pinned(line) {
		// The line never reaches pip-audit, which could resolve or build it.
		g.skip(unauditedLine(name, number, line, constraint), "unpinned", "requirements not pinned; use pip-compile or uv pip compile")
		return
	}
	if !constraint && line != "" && !strings.HasPrefix(line, "-") {
		g.lines = append(g.lines, strings.TrimSpace(hashOption.ReplaceAllString(line, "")))
	}
}

func (g *requirementGraph) fail(status, file string, line int, reason string) {
	g.input.Status, g.input.Reason = status, located(reason, file, line)
}

func located(reason, file string, line int) string {
	location := model.CleanText(file)
	if line > 0 {
		location += fmt.Sprintf(" line %d", line)
	}
	return reason + " (" + location + ")"
}

// skip leaves one line out of the snapshot and records it.
func (g *requirementGraph) skip(line model.UnauditedLine, status, reason string) {
	if g.gapStatus == "" {
		g.gapStatus, g.gapReason = status, located(reason, line.File, line.Line)
	}
	g.input.NotAudited = model.AddUnauditedLine(g.input.NotAudited, line)
}

func (g *requirementGraph) skipInclude(file string, line int, reason string) {
	g.skip(model.UnauditedLine{File: file, Line: line, Kind: model.LineInclude}, "failed", reason)
}

func uncomment(line string) string {
	var quote byte
	for i := range len(line) {
		c := line[i]
		switch {
		case c == quote:
			quote = 0
		case quote != 0:
		case c == '"' || c == 39:
			quote = c
		case c == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t'):
			return strings.TrimSpace(line[:i])
		}
	}
	return strings.TrimSpace(line)
}

// RequirementFields removes comments and known trailing options that cannot
// change the source of a requirement. Keep all flags on directives visible.
func RequirementFields(line string) []string {
	line = uncomment(line)
	if !strings.HasPrefix(line, "-") {
		line = sourceNeutralOptions.ReplaceAllString(line, "")
	}
	return strings.Fields(line)
}

func pinned(line string) bool {
	line = uncomment(line)
	if line == "" || line == "--no-index" || line == "--require-hashes" {
		return true
	}
	if match := includeOption.FindStringSubmatch(line); match != nil {
		_, _, ok := includePath(".", match[2])
		return ok
	}
	option, argument := line, ""
	if i := strings.IndexAny(line, " \t="); i >= 0 {
		option, argument = line[:i], line[i+1:]
	}
	if slices.Contains([]string{"--index-url", "-i", "--extra-index-url", "--trusted-host", "--find-links", "-f"}, option) {
		return len(strings.Fields(argument)) == 1
	}
	line = strings.TrimSpace(hashOption.ReplaceAllString(line, ""))
	match := requirementPin.FindStringSubmatch(line)
	return match != nil && model.IsPythonVersion(match[1]) &&
		!strings.ContainsAny(line, "\x00\r\n\\") && !strings.Contains(match[2], "--") && !strings.Contains(match[2], " -")
}

func includePath(parent, child string) (string, []string, bool) {
	child = strings.TrimSpace(child)
	if len(child) >= 2 && (child[0] == '"' || child[0] == 39) && child[0] == child[len(child)-1] {
		child = child[1 : len(child)-1]
	}
	if child == "" || path.IsAbs(child) || strings.ContainsAny(child, "\\\x00\r\n:$") || strings.HasPrefix(child, "-") ||
		strings.HasSuffix(child, "/") || strings.HasSuffix(child, "/.") || strings.HasSuffix(child, "/..") {
		return "", nil, false
	}
	var parts, traversed []string
	if parent != "." {
		parts = strings.Split(parent, "/")
	}
	for part := range strings.SplitSeq(child, "/") {
		switch part {
		case "", ".":
		case "..":
			if len(parts) == 0 {
				return "", nil, false
			}
			// A component that disappears during lexical cleanup must still
			// have been a real directory on the original traversal.
			traversed = append(traversed, strings.Join(parts, "/"))
			parts = parts[:len(parts)-1]
		default:
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, "/"), traversed, len(parts) != 0
}

func checkPythonPath(root *os.Root, name string, directory bool) error {
	for current := name; current != "."; current = path.Dir(current) {
		info, err := root.Lstat(filepath.FromSlash(current))
		if err != nil {
			return err
		}
		needsDirectory := directory || current != name
		if needsDirectory && !info.IsDir() || !needsDirectory && !info.Mode().IsRegular() {
			return errors.New("unsafe input")
		}
	}
	return nil
}

func readPythonSource(root *os.Root, name string) ([]byte, error) {
	// Reject symlinks in all components, even when they stay within the project.
	if err := checkPythonPath(root, name, false); err != nil {
		return nil, err
	}
	f, err := openPythonFile(root, filepath.FromSlash(name))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		return nil, errors.New("nonregular input")
	}
	const maxSize = 64 << 20
	data, err := io.ReadAll(io.LimitReader(f, maxSize+1))
	if len(data) > maxSize {
		return nil, errors.New("input exceeds size limit")
	}
	return data, err
}
