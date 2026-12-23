package publisher

import (
	"regexp"
	"strings"
)

// alternative is one interval a publisher wrote. An empty bound is open. Versions from doubtful
// up to doubtEnd are inside it, but the text does not say whether they are affected.
type alternative struct {
	low, high      string
	lowOut, highIn bool // the lower bound is excluded; the upper bound is included
	exact          bool
	doubtful       place
	doubtEnd       string
}

// fix is a version a publisher names as fixed. A placeholder such as 16.3.? has the first version
// after its line as at, and the start of the line as from.
type fix struct{ at, from string }

// line returns a version of the release line the fix belongs to.
func (f fix) line() string {
	if f.from != "" {
		return f.from
	}
	return f.at
}

type token struct {
	operator, version string
	start, end        string // set for a version with a wildcard or placeholder: its line
}

var (
	rangeWords = strings.NewReplacer("≤", "<=", "≥", ">=", "=<", "<=", "=>", ">=", "\u00a0", " ", "\r", " ", "\n", ";", "&&", " ", "==", "=")
	joinWord   = regexp.MustCompile(`(?i)\s+and\s+`)
	orWord     = regexp.MustCompile(`(?i)\s+or\s+|\|\|?|;`)
	hyphenated = regexp.MustCompile(`(^|[\s,])v?([0-9][0-9A-Za-z.+-]*)\s+-\s+v?([0-9][0-9A-Za-z.+-]*)`)
	tokenText  = regexp.MustCompile(`^[\s,]*(<=|>=|<|>|=)?\s*v?([0-9][0-9A-Za-z.+!_*?-]*)`)
	wildcard   = regexp.MustCompile(`^([0-9]+)(?:\.([0-9]+))?((?:\.[xX*?])+)$`)
	preRelease = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+){0,3})[-_.]?(?i:alpha|beta|a|b|rc|dev)[-_.]?[0-9]*$`)
	longNumber = regexp.MustCompile(`^[0-9.!]*[0-9]{10}`)
	joined     = regexp.MustCompile(`^[0-9.]+-(?:[1-9][0-9]*$|[0-9]+\.[0-9])`) // 1.0.0-2.0.0 may be a range
	noFix      = regexp.MustCompile(`(?i)^\s*(?:-+|n/?a|none(?: yet)?|no (?:fix|patch)[a-z ]*|not (?:yet )?(?:fixed|patched|available)|unfixed|unpatched|unknown|pending|tb[ad])\s*\.?\s*$`)
	shortForm  = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)?$`)
)

// version completes a written version for its ecosystem, or returns "". pre reports a Composer
// pre-release, whose base release is returned: Audit orders only Composer's stable releases.
func (o order) version(raw string) (version string, pre bool) {
	if longNumber.MatchString(raw) || joined.MatchString(raw) {
		return "", false
	}
	if o.valid(raw) {
		return raw, false
	}
	if shortForm.MatchString(raw) {
		full := raw + strings.Repeat(".0", 2-strings.Count(raw, "."))
		if o.valid(full) {
			return full, false
		}
	}
	if o.lowest == "" {
		if m := preRelease.FindStringSubmatch(raw); m != nil && o.valid(m[1]) {
			return m[1], true
		}
	}
	return "", false
}

// tokens reads operators and versions. It reports false when any text is left over.
func (o order) tokens(text string) ([]token, bool) {
	var out []token
	for strings.Trim(text, " \t\r\n,") != "" {
		m := tokenText.FindStringSubmatch(text)
		if m == nil {
			return out, false
		}
		text = text[len(m[0]):]
		if text != "" && !strings.ContainsAny(text[:1], " \t\r\n,<>=") {
			return out, false
		}
		t := token{operator: strings.Trim(m[1], "="), version: m[2]}
		if strings.HasPrefix(m[1], "<=") || strings.HasPrefix(m[1], ">=") {
			t.operator = m[1]
		}
		if w := wildcard.FindStringSubmatch(t.version); w != nil {
			if longNumber.MatchString(t.version) {
				return out, false
			}
			first := w[1] + ".0"
			t.end = o.majorEnd(first)
			if w[2] != "" {
				first = w[1] + "." + w[2]
				t.end = o.minorEnd(first)
			}
			epoch, major, minor := line(first)
			t.start = o.startOf(epoch, major, minor)
			// 10.x names a line; 16.3.? names a version the publisher did not know yet.
			if t.operator == "" && strings.Contains(w[3], "?") {
				return out, false
			}
			out = append(out, t)
			continue
		}
		version, pre := o.version(t.version)
		if version == "" {
			return out, false
		}
		if pre {
			// Every stable release is ordered against a pre-release as against its base release.
			switch t.operator {
			case "<=":
				t.operator = "<"
			case ">":
				t.operator = ">="
			case "":
				return out, false
			}
		} else if (t.operator == "<=" || t.operator == "") && shortForm.MatchString(t.version) {
			// "<= 1.5" and "1.5" may mean 1.5.0 or every 1.5 release.
			t.start, t.end = version, o.minorEnd(version)
			if !strings.Contains(t.version, ".") {
				t.end = o.majorEnd(version)
			}
		}
		t.version = version
		out = append(out, t)
	}
	return out, true
}

// alternatives reads a range as written by a publisher.
func (o order) alternatives(text string) ([]alternative, bool) {
	text = joinWord.ReplaceAllString(rangeWords.Replace(text), " ")
	text = hyphenated.ReplaceAllString(text, "$1>=$2 <=$3")
	if strings.TrimSpace(text) == "*" {
		return []alternative{{}}, true
	}
	var out []alternative
	for _, part := range orWord.Split(text, -1) {
		tokens, ok := o.tokens(part)
		if !ok {
			return nil, false
		}
		out = append(out, o.join(tokens)...)
	}
	return out, len(out) > 0
}

// join puts one lower and one upper bound together. A second bound of the same direction, or one
// that would leave the interval empty, starts a new alternative.
func (o order) join(tokens []token) []alternative {
	var out []alternative
	var open alternative
	var low, high token // the bounds of the open alternative
	flush := func() {
		if low.version != "" || high.version != "" {
			out = append(out, open)
		}
		open, low, high = alternative{}, token{}, token{}
	}
	for i, t := range tokens {
		operator := t.operator
		if operator == "" && t.isLine() {
			flush()
			out = append(out, alternative{low: t.start, high: t.end}) // a line such as 10.x
			continue
		}
		if operator == "" && i+1 < len(tokens) && strings.HasPrefix(tokens[i+1].operator, "<") &&
			o.compare(t.version, cmpVersion(tokens[i+1])) < 0 {
			operator = ">="
		}
		switch operator {
		case "":
			flush()
			if t.start != "" {
				out = append(out, alternative{low: t.version, high: t.end, doubtful: place{version: t.version, after: true}, doubtEnd: t.end})
			} else {
				out = append(out, alternative{low: t.version, high: t.version, highIn: true, exact: true})
			}
		case ">", ">=":
			if low.version != "" || o.empty(t, high) {
				flush()
			}
			low = t
			open.low, open.lowOut = t.version, operator == ">"
			if t.isLine() {
				open.low, open.lowOut, open.doubtful, open.doubtEnd = t.start, false, place{version: t.start}, t.end
			}
		default:
			if high.version != "" || o.empty(low, t) {
				flush()
			}
			high = t
			open.high, open.highIn = t.version, operator == "<="
			if t.end != "" {
				open.high, open.highIn, open.doubtEnd = t.end, false, t.end
				open.doubtful = place{version: t.start, after: t.start == t.version}
			}
		}
	}
	flush()
	return out
}

// overlap reports that two intervals share versions. Bounds that only meet do not count.
func (o order) overlap(alternatives []alternative) bool {
	before := func(low, high string) bool { return low == "" || high == "" || o.compare(low, high) < 0 }
	for i, a := range alternatives {
		for _, b := range alternatives[:i] {
			if before(a.low, b.high) && before(b.low, a.high) {
				return true
			}
		}
	}
	return false
}

// isLine reports a version with a wildcard or placeholder.
func (t token) isLine() bool { return t.start != "" && t.start != t.version }

// empty reports that no version lies between two bounds. A line such as 2.x stands for one of its
// releases, the same in both bounds. "<= 2" means 2.0.0.
func (o order) empty(low, high token) bool {
	if low.version == "" || high.version == "" {
		return false
	}
	lowOut, highIn := low.operator == ">", high.operator == "<="
	if low.isLine() && high.isLine() && low.start == high.start && low.end == high.end {
		return lowOut || !highIn
	}
	from, to := low.version, high.version
	if high.isLine() {
		to, highIn = high.end, false
	}
	if low.isLine() {
		from = low.start
		if first := strings.TrimSuffix(from, o.lowest); o.compare(first, to) == 0 {
			from = first
		}
	}
	n := o.compare(from, to)
	return n > 0 || n == 0 && (lowOut || !highIn)
}

func cmpVersion(t token) string {
	if t.start != "" {
		return t.start
	}
	return t.version
}

// fixes reads the fixed versions a publisher names. known is false when some of the text is no
// version. The versions beside it, as in "unfixed in 1.5.0", then say nothing certain.
func (o order) fixes(text string) (out []fix, known bool) {
	if noFix.MatchString(text) {
		return nil, true
	}
	text = joinWord.ReplaceAllString(rangeWords.Replace(text), " ")
	text = strings.ReplaceAll(text, ":", " ")
	known = true
	for _, part := range orWord.Split(text, -1) {
		for _, field := range splitFixes(part) {
			if m := wildcard.FindStringSubmatch(strings.TrimLeft(field, ">= v")); m != nil {
				tokens, ok := o.tokens(">=" + strings.TrimLeft(field, ">= v"))
				known = known && ok
				if ok && len(tokens) == 1 {
					out = append(out, fix{at: tokens[0].end, from: tokens[0].start})
				}
				continue
			}
			tokens, ok := o.tokens(field)
			known = known && ok
			for _, t := range tokens {
				switch t.operator {
				case "", ">=":
					out = append(out, fix{at: t.version})
				case ">":
					known = false
				}
			}
		}
	}
	return out, known
}

var fixStart = regexp.MustCompile(`(<=|>=|<|>|=)\s*`)

// splitFixes separates "1.2.3, >= 2.0.0 < 3.0.0" into single versions with their operators.
func splitFixes(text string) []string {
	return strings.FieldsFunc(fixStart.ReplaceAllString(text, " $1"), func(r rune) bool { return r == ' ' || r == ',' || r == '\t' || r == '\n' || r == '\r' })
}
