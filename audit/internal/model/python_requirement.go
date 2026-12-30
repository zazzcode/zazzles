package model

import (
	"maps"
	"regexp"
	"strings"
)

var pythonRequirement = regexp.MustCompile(`^\s*([a-zA-Z0-9][a-zA-Z0-9._-]*)(\[[a-zA-Z0-9_,. -]+\])?\s*(.*?)\s*$`)
var pythonSpecText = regexp.MustCompile(`^[a-zA-Z0-9.*+!<>=~_, -]+$`)
var pythonMarkerToken = regexp.MustCompile(`^\s*('([^']*)'|"([^"]*)"|[a-zA-Z_][a-zA-Z_0-9]*|[!<>=~]{1,3}|[()])`)

type PythonRequirement struct {
	Name, Specifier, Marker string
	Extras                  bool
	// ExtraNames are the requested extras, normalized.
	ExtraNames []string
}

// ParsePythonRequirement extracts a registry requirement. URL requirements
// retain their recognizable name but provide no registry selector.
func ParsePythonRequirement(text string) (PythonRequirement, bool) {
	base, marker, _ := strings.Cut(text, ";")
	p := pythonRequirement.FindStringSubmatch(base)
	if p == nil {
		return PythonRequirement{}, false
	}
	r := PythonRequirement{Name: PythonPackage(p[1]), Extras: p[2] != "", Marker: strings.TrimSpace(marker)}
	for _, extra := range strings.Split(strings.Trim(p[2], "[]"), ",") {
		if extra = PythonExtra(extra); extra != "" {
			r.ExtraNames = append(r.ExtraNames, extra)
		}
	}
	spec := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(p[3]), "("), ")"))
	if spec == "" {
		spec = "*"
	}
	if r.Name == "" || len(spec) > 256 || !pythonSpecText.MatchString(spec) || !SafePythonMarker(r.Marker) {
		return r, false
	}
	r.Specifier = spec
	return r, true
}

var pythonExtraMarkers = []*regexp.Regexp{
	regexp.MustCompile(`(\bextra\s*(?:===?|!=)\s*)(?:'([^']*)'|"([^"]*)")()`),
	regexp.MustCompile(`()(?:'([^']*)'|"([^"]*)")(\s*(?:===?|!=)\s*extra\b)`),
}

// PythonExtra normalizes the name of an extra as Python compares it, or gives "" when it is none.
func PythonExtra(name string) string { return PythonPackage(strings.TrimSpace(name)) }

// PythonRequirementActive decides whether a requirement of a release applies when a pin requests
// the extras. known is false when a value the marker needs is not in the environment.
func PythonRequirementActive(marker string, environment map[string]string, extras []string) (active, known bool) {
	// The metadata can spell an extra another way than the pin.
	for _, form := range pythonExtraMarkers {
		marker = form.ReplaceAllStringFunc(marker, func(text string) string {
			p := form.FindStringSubmatch(text)
			return p[1] + `"` + PythonExtra(p[2]+p[3]) + `"` + p[4]
		})
	}
	env := maps.Clone(environment)
	if env == nil {
		env = map[string]string{}
	}
	known = true
	for _, extra := range append([]string{""}, extras...) {
		env["extra"] = extra
		on, decided := PythonMarker(marker, env)
		if on && decided {
			return true, true
		}
		known = known && decided
	}
	return false, known
}

func SafePythonMarker(marker string) bool {
	if len(marker) > 512 {
		return false
	}
	_, ok := pythonMarkerTokens(marker)
	return ok && !strings.ContainsAny(marker, ":/@\\")
}

type markerToken struct {
	value   string
	literal bool
}

func pythonMarkerTokens(marker string) ([]markerToken, bool) {
	var tokens []markerToken
	for marker = strings.TrimSpace(marker); marker != ""; marker = strings.TrimSpace(marker) {
		part := pythonMarkerToken.FindStringSubmatch(marker)
		if part == nil {
			return nil, false
		}
		token := markerToken{value: part[1]}
		if strings.HasPrefix(part[1], "'") || strings.HasPrefix(part[1], `"`) {
			token = markerToken{value: part[1][1 : len(part[1])-1], literal: true}
		}
		tokens = append(tokens, token)
		marker = marker[len(part[0]):]
	}
	return tokens, true
}

// WholePythonMarker reports whether the text is a condition by itself, so that another one can be joined to it.
func WholePythonMarker(marker string) bool {
	tokens, ok := pythonMarkerTokens(marker)
	parser := markerParser{tokens: tokens}
	if ok = ok && len(tokens) <= maxMarkerTokens; ok {
		parser.expression(false)
	}
	return ok && !parser.invalid && len(parser.tokens) == 0
}

// maxMarkerTokens bounds the condition that Audit decides.
const maxMarkerTokens = 120

// PythonMarker evaluates a marker only against captured bindings. Unknown
// operands propagate unless another branch decides the boolean expression.
func PythonMarker(marker string, environment map[string]string) (bool, bool) {
	if marker == "" {
		return true, true
	}
	tokens, ok := pythonMarkerTokens(marker)
	if !ok || len(tokens) > maxMarkerTokens {
		return false, false
	}
	parser := markerParser{tokens: tokens, env: environment}
	result := parser.expression(false)
	return result == markerTrue, !parser.invalid && len(parser.tokens) == 0 && result != markerUnknown
}

const (
	markerUnknown = iota
	markerFalse
	markerTrue
)

type markerParser struct {
	tokens  []markerToken
	env     map[string]string
	invalid bool
}

func (p *markerParser) take() markerToken {
	if len(p.tokens) == 0 {
		p.invalid = true
		return markerToken{}
	}
	token := p.tokens[0]
	p.tokens = p.tokens[1:]
	return token
}

func (p *markerParser) accept(value string) bool {
	if len(p.tokens) != 0 && !p.tokens[0].literal && p.tokens[0].value == value {
		p.take()
		return true
	}
	return false
}

func (p *markerParser) expression(and bool) int {
	if and {
		result := p.atom()
		for p.accept("and") {
			next := p.atom()
			if result == markerFalse || next == markerFalse {
				result = markerFalse
			} else {
				result = min(result, next)
			}
		}
		return result
	}
	result := p.expression(true)
	for p.accept("or") {
		next := p.expression(true)
		if result == markerTrue || next == markerTrue {
			result = markerTrue
		} else {
			result = min(result, next)
		}
	}
	return result
}

func (p *markerParser) atom() int {
	if p.accept("(") {
		value := p.expression(false)
		p.invalid = !p.accept(")") || p.invalid
		return value
	}
	left, op := p.take(), p.take()
	if op.value == "not" && p.accept("in") {
		op.value = "not in"
	}
	right := p.take()
	if left.value == "" && !left.literal || right.value == "" && !right.literal || op.literal {
		p.invalid = true
		return markerUnknown
	}
	resolve := func(token markerToken) (string, bool) {
		if token.literal {
			return token.value, true
		}
		value, ok := p.env[token.value]
		return value, ok
	}
	a, okA := resolve(left)
	b, okB := resolve(right)
	if !okA || !okB {
		return markerUnknown
	}
	if lineA, lineB := strings.HasPrefix(a, LinePrefix), strings.HasPrefix(b, LinePrefix); lineA || lineB {
		return markerOnLine(a, op.value, b, lineA)
	}
	version := left.value == "python_version" || left.value == "python_full_version" || left.value == "implementation_version" ||
		right.value == "python_version" || right.value == "python_full_version" || right.value == "implementation_version"
	var active bool
	switch {
	case op.value == "in" || op.value == "not in":
		active = strings.Contains(b, a) == (op.value == "in")
	case version:
		ok, known := MatchPythonSpecifier(a, op.value+b)
		if !known {
			return markerUnknown
		}
		active = ok
	default:
		switch op.value {
		case "==", "===":
			active = a == b
		case "!=":
			active = a != b
		case "<":
			active = a < b
		case ">":
			active = a > b
		case "<=":
			active = a <= b
		case ">=":
			active = a >= b
		default:
			return markerUnknown
		}
	}
	if active {
		return markerTrue
	}
	return markerFalse
}

// LinePrefix marks a python_full_version value that stands for a whole release line
// ("line:3.12") rather than one release, as in a projected environment.
const LinePrefix = "line:"

// markerOnLine decides a comparison with a line token by how much of the line it admits:
// every release is true, none is false, and part of the line or any other operator is unknown.
func markerOnLine(a, op, b string, lineLeft bool) int {
	flipped := map[string]string{"<": ">", "<=": ">=", ">": "<", ">=": "<=", "==": "==", "!=": "!="}
	line, value := a, b
	if !lineLeft {
		line, value = b, a
		var ok bool
		if op, ok = flipped[op]; !ok {
			return markerUnknown
		}
	}
	if strings.HasPrefix(value, LinePrefix) || op == "in" || op == "not in" {
		return markerUnknown
	}
	switch on, _ := PythonSpecifierOnLine(op+value, strings.TrimPrefix(line, LinePrefix)); on {
	case LineAll:
		return markerTrue
	case LineNone:
		return markerFalse
	}
	return markerUnknown
}

// PythonMarkerPatchOpen reports whether a python_full_version comparison in a marker is left
// open by the environment's line token, because the line admits only part of the compared range.
// A comparison the line decides, or a marker with no line token, is not open.
func PythonMarkerPatchOpen(marker string, environment map[string]string) bool {
	line := environment["python_full_version"]
	tokens, ok := pythonMarkerTokens(marker)
	if !strings.HasPrefix(line, LinePrefix) || !ok {
		return false
	}
	variable := func(t markerToken) bool { return !t.literal && t.value == "python_full_version" }
	for i := 0; i+2 < len(tokens); i++ {
		left, op, right := tokens[i], tokens[i+1], tokens[i+2]
		switch {
		case op.literal:
		case variable(left) && right.literal && markerOnLine(line, op.value, right.value, true) == markerUnknown,
			left.literal && variable(right) && markerOnLine(left.value, op.value, line, false) == markerUnknown:
			return true
		}
	}
	return false
}

// BindPythonVersion records runtime marker values from an exact captured pin.
func BindPythonVersion(env map[string]string, exact string) {
	version := strings.TrimSpace(strings.TrimPrefix(exact, "=="))
	if !StablePythonVersion(version) {
		return
	}
	parts := strings.Split(version, ".")
	if len(parts) < 3 {
		return
	}
	env["python_full_version"] = version
	env["python_version"] = strings.Join(parts[:2], ".")
}
