package lifecycle

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/composer"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

// norm is a declaration's normalized form: its kind, the line keys it names (a floor or range
// lists its lowest admitted line), an environment marker and declaration limits.
type norm struct {
	kind   string
	lines  []string
	marker string
	limits []string
}

// VersionLine returns the release line when it fits the lifecycle wire format.
func VersionLine(runtime, version string) string {
	key := freshness.LineKey(runtime, version)
	if !linePattern.MatchString(key) {
		return ""
	}
	return key
}

func lineOf(runtime, kind, version string) norm {
	key := VersionLine(runtime, version)
	if key == "" {
		return norm{kind: "unsupported_syntax", limits: []string{"unsupported_syntax"}}
	}
	return norm{kind: kind, lines: []string{key}}
}

var (
	nodeVersion    = regexp.MustCompile(`^v?([0-9]+)(?:\.([0-9]+|[xX*]))?(?:\.([0-9]+|[xX*]))?$`)
	dottedVersion  = regexp.MustCompile(`^([0-9]+)(?:\.([0-9]+|[xX*]))?(?:\.([0-9]+)(?:[a-z]+[0-9]*)?)?$`)
	nodeAliases    = []string{"node", "stable", "current", "latest", "lts", "lts/*"}
	pythonFloating = regexp.MustCompile(`^(?:[0-9]+|[0-9]+\.[xX*]|latest|stable)$`)
	implementation = regexp.MustCompile(`^(?i:pypy|graalpy|jython|ironpython|micropython|cpython-|pyston|stackless|anaconda|miniconda|mambaforge|miniforge)`)
)

// versionText normalizes a version file line or a setup action literal: a full release is
// exact, a major (Node, Java) or major.minor (Python, PHP) is a line, an alias is floating.
func versionText(runtime, text string) norm {
	text = strings.TrimSpace(text)
	if runtime == javaRuntime {
		return javaVersionText(text)
	}
	if runtime == "node" {
		lower := strings.ToLower(text)
		if slices.Contains(nodeAliases, lower) || strings.HasPrefix(lower, "lts/") {
			return norm{kind: "floating"}
		}
		parts := nodeVersion.FindStringSubmatch(text)
		if parts == nil {
			return norm{kind: "unsupported_syntax", limits: []string{"unsupported_syntax"}}
		}
		if parts[3] != "" && numeric(parts[3]) && numeric(parts[2]) {
			return lineOf(runtime, "exact", text)
		}
		return lineOf(runtime, "line", text)
	}
	if runtime == "python" && implementation.MatchString(text) {
		return norm{kind: "unsupported_implementation", limits: []string{"unsupported_implementation"}}
	}
	if pythonFloating.MatchString(strings.ToLower(text)) {
		return norm{kind: "floating"}
	}
	parts := dottedVersion.FindStringSubmatch(text)
	if parts == nil || !numeric(parts[2]) {
		return norm{kind: "unsupported_syntax", limits: []string{"unsupported_syntax"}}
	}
	if parts[3] != "" {
		return lineOf(runtime, "exact", text)
	}
	return lineOf(runtime, "line", text)
}

func numeric(s string) bool { return s != "" && strings.Trim(s, "0123456789") == "" }

// enginesNorm normalizes package.json engines.node: the lowest admitted line, a floor for a
// single lower bound, missing_minimum when the range admits every release.
func enginesNorm(text string) norm {
	minimum := npm.MinimumVersion(text)
	switch minimum {
	case "":
		return norm{kind: "unsupported_syntax", limits: []string{"unsupported_syntax"}}
	case "0.0.0":
		return norm{kind: "missing_minimum"}
	}
	return lineOf("node", rangeKind(text), minimum)
}

var lowerBoundOnly = regexp.MustCompile(`^>=?\s*v?[0-9][0-9A-Za-z.*-]*$`)

func rangeKind(text string) string {
	if lowerBoundOnly.MatchString(strings.TrimSpace(text)) {
		return "floor"
	}
	return "range"
}

var pythonClause = regexp.MustCompile(`^\s*(~=|===|==|!=|<=|>=|<|>)\s*([0-9][0-9A-Za-z.*+!-]*)\s*$`)

// pythonSpecifier normalizes a PEP 440 Requires-Python specifier against the full constraint.
func pythonSpecifier(text string, schedule *freshness.Snapshot) norm {
	text = strings.TrimSpace(text)
	if text == "" || text == "*" {
		return norm{kind: "missing_minimum"}
	}
	var bounds []string
	var exact []string
	kind, hasMinimum := "range", true
	arms := strings.Split(text, "||")
	for _, arm := range arms {
		lower := false
		clauses := strings.Split(arm, ",")
		for _, clause := range clauses {
			if strings.TrimSpace(clause) == "*" {
				continue
			}
			parts := pythonClause.FindStringSubmatch(clause)
			if parts == nil {
				return norm{kind: "unsupported_syntax", limits: []string{"unsupported_syntax"}}
			}
			bounds = append(bounds, parts[2])
			lower = lower || pythonLowerBound(parts[1])
			if len(arms) != 1 || len(clauses) != 1 {
				continue
			}
			switch parts[1] {
			case ">=", ">":
				kind = "floor"
			case "==", "===":
				exact = parts
			}
		}
		hasMinimum = hasMinimum && lower
	}
	if !hasMinimum {
		return norm{kind: "missing_minimum"}
	}
	if exact != nil {
		if version, wildcard := strings.CutSuffix(exact[2], ".*"); wildcard {
			return lineOf("python", "line", version)
		}
		if !model.IsPythonVersion(exact[2]) {
			return norm{kind: "unsupported_syntax", limits: []string{"unsupported_syntax"}}
		}
		return lineOf("python", "exact", exact[2])
	}
	line, known := lowestPythonLine(schedule, bounds, func(line string) model.LineMatch {
		match, _ := model.PythonSpecifierOnLine(text, line)
		return match
	})
	if !known {
		return norm{kind: "unsupported_syntax", limits: []string{"unsupported_syntax"}}
	}
	if line == "" {
		return norm{kind: kind}
	}
	return norm{kind: kind, lines: []string{line}}
}

func pythonLowerBound(operator string) bool {
	return slices.Contains([]string{">=", ">", "~=", "==", "==="}, operator)
}

var pythonBoundLine = regexp.MustCompile(`^([0-9]+)(?:\.([0-9]+))?`)

// lowestPythonLine prefers the first listed line admitted by a constraint. Clause boundaries
// and their successors distinguish an unlisted admitted line from an empty intersection.
func lowestPythonLine(schedule *freshness.Snapshot, versions []string, admit func(string) model.LineMatch) (string, bool) {
	if rt := schedule.Runtime("python"); rt != nil {
		for _, line := range rt.Lines {
			if VersionLine("python", line.Line) == "" {
				continue
			}
			switch admit(line.Line) {
			case model.LineAll, model.LineSome:
				return line.Line, true
			case model.LineUnknown:
				return "", false
			}
		}
	}
	candidates := []string{"0.0"}
	outOfRange := false
	for _, version := range versions {
		parts := pythonBoundLine.FindStringSubmatch(version)
		if parts == nil {
			continue
		}
		major, majorErr := strconv.Atoi(parts[1])
		minor := 0
		var minorErr error
		if parts[2] != "" {
			minor, minorErr = strconv.Atoi(parts[2])
		}
		if majorErr != nil || minorErr != nil || major >= 10000 || minor >= 10000 {
			outOfRange = true
			continue
		}
		prefix := strconv.Itoa(major) + "."
		candidates = append(candidates, prefix+strconv.Itoa(minor))
		if minor < 9999 {
			candidates = append(candidates, prefix+strconv.Itoa(minor+1))
		}
		if major < 9999 {
			candidates = append(candidates, strconv.Itoa(major+1)+".0")
		}
	}
	slices.SortFunc(candidates, freshness.CompareLineKeys)
	for _, line := range slices.Compact(candidates) {
		switch admit(line) {
		case model.LineAll, model.LineSome:
			return line, true
		case model.LineUnknown:
			return "", false
		}
	}
	return "", !outOfRange
}

var poetryClause = regexp.MustCompile(`^\s*([\^~])\s*([0-9]+(?:\.[0-9]+){0,2})\s*$`)

// poetrySpecifier rewrites Poetry's caret and tilde forms as PEP 440 before normalizing.
func poetrySpecifier(text string, schedule *freshness.Snapshot) norm {
	return pythonSpecifier(poetryPEP440(text), schedule)
}

// poetryPEP440 rewrites Poetry's caret, tilde and bare release forms as PEP 440 clauses.
func poetryPEP440(text string) string {
	var arms []string
	for arm := range strings.SplitSeq(strings.TrimSpace(text), "||") {
		var clauses []string
		for clause := range strings.SplitSeq(arm, ",") {
			if parts := poetryClause.FindStringSubmatch(clause); parts != nil {
				release := strings.Split(parts[2], ".")
				upper := poetryUpper(parts[1], release)
				clauses = append(clauses, ">="+parts[2], "<"+upper)
				continue
			}
			if dotted := strings.TrimSpace(clause); dottedVersion.MatchString(dotted) && !strings.ContainsAny(dotted, "xX*") {
				if strings.Count(dotted, ".") < 2 {
					dotted += ".*"
				}
				clauses = append(clauses, "=="+dotted)
				continue
			}
			clauses = append(clauses, strings.TrimSpace(clause))
		}
		arms = append(arms, strings.Join(clauses, ","))
	}
	return strings.Join(arms, " || ")
}

// lockSpecifier normalizes a lock's Python metadata: a bare release (Pipfile.lock) is exact or a
// line, anything else a Requires-Python specifier.
func lockSpecifier(text string, schedule *freshness.Snapshot) norm {
	if dottedVersion.MatchString(strings.TrimSpace(text)) {
		return versionText("python", text)
	}
	return pythonSpecifier(text, schedule)
}

// PythonRequires is the PEP 440 Requires-Python of a project or lock declaration: a project's
// requires-python or Poetry python, a lock's requires-python, Poetry python-versions or PDM
// target requires_python, or a lock's recorded interpreter. Poetry's forms are rewritten, and a
// bare release is ==X.Y.Z, or ==X.Y.* for a line. It reports false for any other declaration.
func PythonRequires(d model.RuntimeDeclaration) (string, bool) {
	if d.Runtime != "python" {
		return "", false
	}
	text := strings.TrimSpace(d.Declaration)
	switch {
	case d.Source == "requires_python" || d.Field == "metadata.targets.requires_python":
		return text, true
	case d.Source == "poetry_python" || d.Source == "lock_requires_python" && d.Field == "metadata.python-versions":
		return poetryPEP440(text), true
	case d.Source == "lock_requires_python" && dottedVersion.MatchString(text):
		if strings.Count(text, ".") < 2 {
			return "==" + text + ".*", true
		}
		return "==" + text, true
	case d.Source == "lock_requires_python":
		return text, true
	}
	return "", false
}

// poetryUpper is the exclusive upper bound of a caret or tilde requirement.
func poetryUpper(operator string, release []string) string {
	numbers := make([]int, len(release))
	for i, part := range release {
		numbers[i], _ = strconv.Atoi(part)
	}
	bump := 0
	if operator == "^" {
		for bump < len(numbers)-1 && numbers[bump] == 0 {
			bump++
		}
	} else if len(numbers) > 1 {
		bump = 1
	}
	parts := make([]string, bump+1)
	for i := 0; i <= bump; i++ {
		n := numbers[i]
		if i == bump {
			n++
		}
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ".")
}

// composerRequire normalizes require.php: the lowest release the constraint admits, read with
// Composer's own constraint rules.
func composerRequire(text string) norm {
	manifest, _ := json.Marshal(map[string]map[string]string{"require": {"php": text}})
	floor, _ := composer.DeclaredPHP(manifest, []byte("{}"))
	if floor == "" {
		return norm{kind: "unsupported_syntax", limits: []string{"unsupported_syntax"}}
	}
	return lineOf("php", rangeKind(text), floor)
}

// composerPlatform normalizes config.platform.php or a lock platform override: an exact
// platform version, or disabled for false.
func composerPlatform(text string) norm {
	if text == "false" {
		return norm{kind: "disabled"}
	}
	n := versionText("php", text)
	if n.kind == "floating" {
		return norm{kind: "unsupported_syntax", limits: []string{"unsupported_syntax"}}
	}
	return n
}

func composerPlatformCheck(text string) norm {
	if text == "false" || text == "php-only" {
		return norm{kind: "disabled", limits: []string{"platform_check_disabled"}}
	}
	return norm{kind: "unsupported_syntax", limits: []string{"unsupported_syntax"}}
}

// normalizeText normalizes a declaration whose text alone decides its form, given its source
// and field; it reports false for any other declaration.
func normalizeText(runtime, source, field, text string, schedule *freshness.Snapshot) (norm, bool) {
	switch source {
	case "engines":
		return enginesNorm(text), true
	case "nvmrc", "node_version_file", "python_version_file", "php_version_file", "java_version_file", "sdkmanrc", "tool_versions":
		return versionText(runtime, text), true
	case "maven_compiler":
		// An empty text marks a parent that was not read; the text alone does not say so.
		return javaLevel(text), text != ""
	case "gradle_toolchain", "gradle_compatibility":
		return gradleNorm(source, text), true
	case "requires_python":
		return pythonSpecifier(text, schedule), true
	case "poetry_python":
		return poetrySpecifier(text, schedule), true
	case "lock_requires_python":
		// poetry.lock states python-versions in Poetry's syntax.
		if field == "metadata.python-versions" {
			return poetrySpecifier(text, schedule), true
		}
		return lockSpecifier(text, schedule), true
	case "composer_require":
		return composerRequire(text), true
	case "composer_platform", "lock_platform_override":
		if field == "config.platform-check" {
			return composerPlatformCheck(text), true
		}
		return composerPlatform(text), true
	case "runtime_evidence":
		return lineOf(runtime, "exact", text), true
	case "detector_interpreter":
		return detectorVersion(text), true
	case "setup_node", "setup_python", "setup_php", "setup_java", "azure_task":
		// A literal version input; a matrix or other expression also depends on its job.
		switch {
		case strings.HasSuffix(field, "-file"):
			return norm{kind: "file_reference"}, true
		case !expression.MatchString(text):
			return versionText(runtime, text), true
		}
	}
	return norm{}, false
}

func detectorVersion(text string) norm {
	if !model.IsPythonVersion(text) || strings.Count(text, ".") < 2 {
		return norm{kind: "unresolved"}
	}
	return lineOf("python", "exact", text)
}

var markerClause = regexp.MustCompile(`^\s*(python_full_version|python_version)\s*(~=|===|==|!=|<=|>=|<|>)\s*["']([^"']+)["']\s*$`)

// environmentMarker keeps minor comparisons on major.minor and full-version comparisons
// on the final patches. A future admitted line is distinct from a contradictory marker.
func environmentMarker(marker string, schedule *freshness.Snapshot) norm {
	cleaned, _ := cleanText(marker)
	if strings.Contains(marker, " or ") || strings.Contains(marker, "(") {
		return norm{kind: "unsupported_syntax", marker: cleaned, limits: []string{"unsupported_syntax"}}
	}
	var minor, full, bounds []string
	hasMinimum := false
	for clause := range strings.SplitSeq(marker, " and ") {
		if parts := markerClause.FindStringSubmatch(clause); parts != nil {
			condition := parts[2] + parts[3]
			if parts[1] == "python_version" {
				minor = append(minor, condition)
			} else {
				full = append(full, condition)
			}
			bounds = append(bounds, parts[3])
			hasMinimum = hasMinimum || pythonLowerBound(parts[2])
		}
	}
	if len(bounds) == 0 {
		return norm{kind: "missing_minimum", marker: cleaned}
	}
	line, known := lowestPythonLine(schedule, bounds, func(line string) model.LineMatch {
		match, _ := model.PythonSpecifiersOnLine(line, full...)
		for _, spec := range minor {
			ok, known := model.MatchPythonSpecifier(line, spec)
			if !known {
				return model.LineUnknown
			}
			if !ok && match != model.LineUnknown {
				match = model.LineNone
			}
		}
		return match
	})
	switch {
	case !known:
		return norm{kind: "unsupported_syntax", marker: cleaned, limits: []string{"unsupported_syntax"}}
	case line == "":
		return norm{kind: "range", marker: cleaned, limits: []string{"marker_conflict"}}
	case !hasMinimum:
		return norm{kind: "missing_minimum", marker: cleaned}
	}
	return norm{kind: "range", lines: []string{line}, marker: cleaned}
}
