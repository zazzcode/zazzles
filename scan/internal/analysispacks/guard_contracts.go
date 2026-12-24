package analysispacks

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// GuardContract is the source-backed semantics of one recognised guard on a
// record: which values it accepts, including the edge cases a model must weigh
// to decide whether an accepted value can still alter the protected operation.
// It states what the guard accepts, never whether that is adequate.
type GuardContract struct {
	Guard     string `json:"guard"`
	At        string `json:"at"`
	Text      string `json:"text"`
	Accepts   string `json:"accepts"`
	Reference string `json:"reference,omitempty"`
}

// partOfTextGuard names the contract of a condition that only reads parts of
// a text.
const partOfTextGuard = "part_of_text"

// The parts of the patterns below: one complete literal, one without a quote
// (a check for a quote can be all that a quoted value needs), and a name with
// its members and literal keys.
const (
	unquotedLiteral = "(?:'[^'\"`$\\\\]*'|\"[^'\"`$\\\\]*\"|`[^'\"`$\\\\]*`)"
	guardLiteral    = `(?:'(?:[^'\\]|\\.)*'|"(?:[^"\\]|\\.)*"|` + "`[^`$\\\\]*`" + `)`
	guardValue      = `[A-Za-z_$][\w$]*(?:\??\.[A-Za-z_$][\w$]*|\[\s*` + guardLiteral + `\s*\])*`
)

// literalSearch is a search for one complete literal: line.includes(';'). It
// asks what a text contains and is no allow-list of the value.
var literalSearch = regexp.MustCompile(guardValue + `\??\.includes\s*\(\s*` + guardLiteral + `\s*\)`)

// partOfText matches a guard whose whole condition consists of checks of a
// text's beginning, its end or a contained literal, joined by and/or. It is
// anchored on purpose: a condition with anything else in it, or a check in the
// body of the guard, gets no contract here, so its adequacy stays unknown.
var partOfText = func() *regexp.Regexp {
	const (
		literals = `(?:` + unquotedLiteral + `|\(\s*` + unquotedLiteral + `(?:\s*,\s*` + unquotedLiteral + `)*\s*,?\s*\))`
		check    = `(?:` + guardValue + `\??\.(?:startsWith|endsWith|startswith|endswith|includes)\s*\(\s*` + literals + `\s*\)|` + unquotedLiteral + `\s+(?:not\s+)?in\s+` + guardValue + `)`
		part     = `(?:!|not\b|\(|\s)*` + check + `(?:\s*\))*`
		// The guard is the condition alone, or a statement that starts with it.
		end = `\s*(?:$|:\s|\)\s*(?:\{|return\b|throw\b))`
	)
	return regexp.MustCompile(`^\s*(?:if\b)?` + part + `(?:\s*(?:&&|\|\||\band\b|\bor\b)` + part + `)*` + end)
}()

// guardSemantics are the recognised guards and what each accepts. Semantics
// follow the language references (PHP manual is_numeric/ctype_digit/in_array/
// PCRE anchors, Python re, ECMAScript RegExp), reviewed 2026-11-19.
var guardSemantics = []struct {
	name    string
	pattern *regexp.Regexp
	accepts string
}{
	{"is_numeric", regexp.MustCompile(`\bis_numeric\s*\(`),
		"PHP is_numeric(v) is true for a numeric string: optional leading whitespace, an optional sign, decimal digits with an optional decimal point and an optional exponent (for example '12', '-1.5', '.5', '1e5', ' 7'), and since PHP 8.0 optional trailing whitespace (space, \\t, \\n, \\r, \\v, \\f). Hex, binary and any other character make it false. It checks only the value passed to it; a value assembled later from checked parts is the concatenation of accepted strings plus whatever joins them."},
	{"ctype_digit", regexp.MustCompile(`\bctype_digit\s*\(`),
		"PHP ctype_digit(v) is true only for a non-empty string of the ASCII digits 0-9; whitespace, signs, points and other characters make it false. An int argument is read as an ASCII code (deprecated since PHP 8.1)."},
	{"integer_cast", regexp.MustCompile(`\(int\)|\(integer\)|\bintval\s*\(|\bint\s*\(|\bparseInt\s*\(|\bNumber\s*\(|\babsint\s*\(`),
		"An integer cast or conversion (PHP (int)/intval, Python int(), JavaScript parseInt/Number) yields a number whose decimal text is digits with an optional leading minus (Number can also yield NaN, Infinity, a decimal point or an exponent). The original string is not changed; only the converted value is constrained."},
	{"anchored_regex", regexp.MustCompile(`\bpreg_match\s*\(\s*['"]([^\w\s\\]).*?\^.*?\$.*?['"]|\bre\.(fullmatch|match)\s*\(|/\^[^/]*\$/[a-z]*\s*\.\s*test\s*\(`),
		"A regular expression anchored at both ends accepts only strings its pattern matches as a whole. Edge cases: in PCRE (preg_match) and Python re, $ also matches before a final newline unless the D modifier is set (PCRE) or fullmatch/\\Z is used (Python); a multiline m flag makes ^ and $ match at line breaks; JavaScript $ without the m flag matches only at the end. The accepted set is exactly the pattern's language under those rules."},
	{"regex_match", regexp.MustCompile(`\.match\s*\(|\.test\s*\(|\bpreg_match\s*\(|\bre\.(search|match)\s*\(|\.search\s*\(`),
		"A regular-expression match that is not anchored at both ends accepts every string that contains a match of the pattern somewhere (Python re.match anchors only at the start); characters before or after the matched part, including shell syntax, are not checked. A capture group taken from the match holds only what the group's own sub-pattern allows."},
	{"allow_list", regexp.MustCompile(`\bin_array\s*\(|\.includes\s*\(|\bin\s*[\[\(\{]|\bin\s+\w*(ALLOW|allow|VALID|valid|PERMIT|permit)`),
		"Allow-list membership accepts only values equal to a listed member. PHP in_array without strict=true compares loosely (since PHP 8.0 a numeric string compares numerically, so '1.0' equals 1); Python 'in' on a literal tuple/list/set and JavaScript Array.prototype.includes compare exactly (includes uses SameValueZero). The accepted set is the listed literals under that comparison."},
	{partOfTextGuard, partOfText,
		"This check reads only a part of a text: its beginning (startsWith, startswith), its end (endsWith, endswith) or whether it contains something (includes, Python 'x' in text). It says nothing about the other characters of that text, including shell syntax. A check that requires the part accepts every text around it, and a check that rejects the part accepts every text without it."},
}

const phpFilterReference = "https://www.php.net/manual/en/filter.constants.validation.php"

var phpFilterAccepts = map[string]string{
	"filter_validate_url":     "Checks ASCII URL structure. The allowed scheme is not restricted to HTTP or HTTPS and the check does not enforce a trusted host. Valid URL components can still hold shell metacharacters such as semicolon, ampersand, dollar sign, single quote, parentheses, asterisk, and question mark.",
	"filter_validate_email":   "Accepts the supported RFC 822 addr-spec forms. Comments, folding whitespace, and dotless domains are excluded. The default excludes Unicode in the local part.",
	"filter_validate_int":     "Trims input strings and accepts integer values in the supported decimal syntax and machine integer range. The default has no octal or hexadecimal allowance. A successful filter returns an int; an acceptance check leaves the original input unchanged.",
	"filter_validate_ip":      "Accepts syntactically valid IPv4 or IPv6 address strings. With no additional flags it does not exclude private or reserved addresses.",
	"filter_validate_boolean": "Recognizes true, on, yes, and one and recognizes false, off, no, zero, and the empty string as false. String comparisons ignore case. With default options an input the filter does not recognize also returns false.",
	"filter_validate_domain":  "Checks the total domain length and the length of its dot-delimited labels. With no hostname flag it does not enforce hostname character rules.",
}

// guardEvidenceKinds are the context roles that carry a dominating or
// enclosing control on a command path.
var guardEvidenceKinds = map[string]bool{"branch_precondition": true, "branch_true_precondition": true, "branch_false_precondition": true, "guard": true, "control": true, "control_statement": true, "path_guard": true}

// GuardContracts returns the contract of every recognised guard on a record's
// controls: the branch preconditions and guard evidence in its context and the
// controls its guarded command paths name. Unrecognised controls have no
// contract; their adequacy stays unknown.
func GuardContracts(use analysis.CandidateUse) []GuardContract {
	candidates := map[int]bool{}
	for i, e := range use.Context {
		filter, verified := strings.CutPrefix(e.Kind, "php_filter_")
		if guardEvidenceKinds[e.Kind] || verified && phpFilterAccepts[filter] != "" {
			candidates[i] = true
		}
	}
	if use.Command != nil {
		for _, p := range use.Command.Paths {
			for _, c := range p.Controls {
				if c >= 0 && c < len(use.Context) {
					candidates[c] = true
				}
			}
		}
	}
	var indexes []int
	for i := range candidates {
		indexes = append(indexes, i)
	}
	sort.Ints(indexes)
	seen := map[string]bool{}
	var out []GuardContract
	for _, i := range indexes {
		e := use.Context[i]
		if filter, ok := strings.CutPrefix(e.Kind, "php_filter_"); ok && phpFilterAccepts[filter] != "" {
			at := fmt.Sprintf("%s:%d", e.Span.File, e.Span.StartLine)
			if !seen[filter+"|"+at] {
				out = append(out, GuardContract{Guard: filter, At: at, Text: compactGuardText(e.Text), Accepts: phpFilterAccepts[filter], Reference: phpFilterReference})
				seen[filter+"|"+at] = true
			}
		}
		onPath, partTested := guardsCommandPath(use, e.Span)
		for _, g := range guardSemantics {
			text := e.Text
			if g.name == partOfTextGuard && !partTested {
				continue
			}
			if g.name == "allow_list" && onPath {
				text = literalSearch.ReplaceAllString(partOfText.ReplaceAllString(text, ""), "")
			}
			if !g.pattern.MatchString(text) {
				continue
			}
			at := fmt.Sprintf("%s:%d", e.Span.File, e.Span.StartLine)
			if seen[g.name+"|"+at] || g.name == "regex_match" && seen["anchored_regex|"+at] {
				continue
			}
			seen[g.name+"|"+at] = true
			out = append(out, GuardContract{Guard: g.name, At: at, Text: compactGuardText(e.Text), Accepts: g.accepts})
		}
	}
	return append(out, captureContracts(use)...)
}

// guardsCommandPath reports whether the code at span is a control of a guarded
// command path, or a part of one: a condition is recorded on its own and again
// inside its whole statement. partTested says that such a path has no other
// protection the scanner could have missed: every control is a check of a part
// of a text, and nothing else reads the value on its way to the command.
func guardsCommandPath(use analysis.CandidateUse, span analysis.Span) (onPath, partTested bool) {
	if use.Command == nil {
		return false, false
	}
	// The scanner says itself when it did not read what runs before a function.
	unread := slices.ContainsFunc(use.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.FunctionOriginGap })
	for _, p := range use.Command.Paths {
		if p.Protection != "guarded" {
			continue
		}
		on, only := false, p.OnlyChecked && !unread
		for _, c := range p.Controls {
			if c < 0 || c >= len(use.Context) {
				continue
			}
			control := use.Context[c]
			on = on || control.Span.File == span.File && control.Span.StartByte <= span.StartByte && span.EndByte <= control.Span.EndByte
			only = only && partOfText.MatchString(control.Text)
		}
		onPath, partTested = onPath || on, partTested || on && only
	}
	return onPath, partTested
}

// captureContracts states, for each guarded command path that reads a
// regex capture, what that capture's sub-pattern accepts (close-findings-gaps
// D-5, D-6): the scanner's classification replaces leaving the sub-pattern
// for the model to find.
func captureContracts(use analysis.CandidateUse) []GuardContract {
	if use.Command == nil {
		return nil
	}
	var out []GuardContract
	seen := map[string]bool{}
	for _, p := range use.Command.Paths {
		if p.Protection != "guarded" || p.Dependency < 0 || p.Dependency >= len(use.Dependencies) {
			continue
		}
		for _, x := range use.Dependencies[p.Dependency].Transforms {
			if x.Kind != "regex_capture" {
				continue
			}
			at := fmt.Sprintf("%s:%d", x.At.File, x.At.StartLine)
			if seen[at] {
				continue
			}
			seen[at] = true
			out = append(out, GuardContract{Guard: "regex_capture", At: at, Text: compactGuardText(fmt.Sprintf("group %d of %s (flags %q)", x.Group, x.Pattern, x.Flags)), Accepts: CaptureAccepts(x)})
		}
	}
	return out
}

// CaptureAccepts renders what a classified capture accepts.
func CaptureAccepts(x analysis.ValueTransform) string {
	head := fmt.Sprintf("The operand is capture group %d, whose own sub-pattern is %s (%s syntax).", x.Group, x.SubPattern, x.Flavor)
	switch x.Class {
	case CaptureAdmitsAny:
		return head + " It admits any character, including the shell metacharacters ; | & $ ` ( ) < >."
	case CaptureExplicitAlphabet:
		return head + " It accepts only these characters: " + x.Alphabet + ". Whether that alphabet can alter the command is your call."
	}
	return head + " The scanner could not list what it accepts (backreference, lookaround or unsupported syntax); judge it from the pattern."
}

// GuardContractMember returns the recognised guard on the record whose
// contract describes symbol's final member (for example "item.match" under
// regex_match), or "" when no contract on the record describes it.
func GuardContractMember(use analysis.CandidateUse, symbol string) string {
	member := symbol[strings.LastIndex(symbol, ".")+1:]
	if member == "" {
		return ""
	}
	call := member + "("
	if strings.Contains(symbol, ".") {
		call = "." + call
	}
	for _, c := range GuardContracts(use) {
		if member == "filter_var" && phpFilterAccepts[c.Guard] != "" {
			return c.Guard
		}
		for _, g := range guardSemantics {
			if g.name == c.Guard && g.pattern.MatchString(call) {
				return c.Guard
			}
		}
	}
	return ""
}

// GuardedCommandPath reports a request-derived command path whose protection
// is a control the assessment must judge.
func GuardedCommandPath(f *analysis.CommandFacts) bool {
	if f == nil {
		return false
	}
	for _, p := range f.Paths {
		if p.Protection == "guarded" {
			return true
		}
	}
	return false
}

// GuardContractText renders a record's guard contracts for the bypass question.
func GuardContractText(use analysis.CandidateUse) string {
	contracts := GuardContracts(use)
	if len(contracts) == 0 {
		return " No recognised guard contract is supplied for this record: answer guard_semantics_unknown unless no request-derived path is guarded (not_applicable)."
	}
	var parts []string
	for _, c := range contracts {
		part := fmt.Sprintf("%s at %s (%s): %s", c.Guard, c.At, c.Text, c.Accepts)
		if c.Reference != "" {
			part += " Reference: " + c.Reference
		}
		parts = append(parts, part)
	}
	return " Recognised guard contracts on this record: " + strings.Join(parts, " | ")
}

func compactGuardText(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if len(text) > 160 {
		text = text[:160] + "…"
	}
	return text
}
