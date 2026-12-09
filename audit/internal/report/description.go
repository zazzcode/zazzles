package report

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// descriptionLimit is the most characters of description text an advisory block adds under
// its title.
const descriptionLimit = 400

// Rule: the listed labels of a description's preparation, in the specification's order.
var descriptionLabels = []string{"Impact", "Summary", "Overview", "Description", "Details"}

// Rule: a sentence names a flaw when it contains one of these stems, ignoring case. The list is
// the specification's ("Report: advisory content"); a change to it is a change to the
// specification. "dos" matches only as a whole word and the apostrophe of "doesn't" matches any
// character.
var flawWords = []string{
	"vulnerab", "attack", "inject", "bypass", "denial", "dos", "redos", "overflow", "pollut", "travers", "expos", "leak",
	"execut", "arbitrar", "crash", "xss", "cross-site", "malicious", "exploit", "allow", "unauthor", "improper", "incorrect",
	"fail", "does not", "did not", "doesn't", "could", "insecure", "sensitive", "disclos", "spoof", "forg", "smuggl",
	"poison", "hang", "infinite", "out-of-bounds", "out of bounds", "memory", "craft", "unsafe", "flaw", "issue", "bug",
	"weak", "predictab", "collision", "backtrack", "exhaust", "untrusted", "escape", "sanitiz", "validat", "mishandl",
	"tamper", "hijack", "redirect", "ssrf", "csrf", "deserializ", "race", "panic", "loop", "incomplete", "missing", "lack",
	"can be", "may be", "was found", "susceptib", "affected", "prior to", "before", "fixed in", "patched",
}

var flawPattern = func() *regexp.Regexp {
	parts := make([]string, 0, len(flawWords))
	for _, w := range flawWords {
		switch w {
		case "dos":
			parts = append(parts, `\bdos\b`)
		case "doesn't":
			parts = append(parts, `doesn.t`)
		default:
			parts = append(parts, regexp.QuoteMeta(w))
		}
	}
	return regexp.MustCompile(`(?i)` + strings.Join(parts, "|"))
}()

var (
	labelAlternation = strings.Join(descriptionLabels, "|")
	// leadingHeading is a # heading at the start of the text; its first word decides whether
	// it is a listed label.
	leadingHeading = regexp.MustCompile(`^\s*#{1,6}\s*([^\s#:*]+)`)
	// boldField is a bold field line, **Name**: or **Name:**.
	boldField = regexp.MustCompile(`^\s*\*\*[^*\n]{1,60}?(\*\*:|:\*\*)`)
	// labelHeading is a later listed-label heading, written inline in flattened text.
	labelHeading = regexp.MustCompile(`(?i)#{1,6}\s*(?:` + labelAlternation + `)\b\s*:?`)
	// leadingLabel is a listed label at the start, with or without # marks, bold marks or a
	// colon; a bare label needs a following capital so that ordinary prose is kept.
	leadingLabel = regexp.MustCompile(`(?i)^\s*(?:#{1,6}\s*)?(?:\*\*|__)?(?:` + labelAlternation + `)\b(?:\*\*|__)?\s*:?(?:\*\*)?\s*`)
	bareLabel    = regexp.MustCompile(`(?i)^\s*(?:` + labelAlternation + `)\s+\p{Lu}`)
	// stopMark is the next heading or code fence.
	stopMark     = regexp.MustCompile("(?:^|\\s)#{1,6}\\s|```|~~~")
	imageLink    = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	markdownLink = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	refLink      = regexp.MustCompile(`\[([^\]]+)\]\[[^\]]*\]`)
	htmlTag      = regexp.MustCompile(`</?[A-Za-z][^<>]*>`)
	strongMark   = regexp.MustCompile(`\*\*|__|~~`)
	emphasisMark = regexp.MustCompile(`(^|[\s(])[*_]([^\s*_][^*_]*?)[*_]([\s).,;:!?]|$)`)
	questions    = regexp.MustCompile(`(?i)what kind of vulnerability is it\?|who is impacted\?`)
	spaces       = regexp.MustCompile(`\s+`)
	// productSentence is a product introduction: one to three words, then one of the verbs.
	productSentence = regexp.MustCompile(`^(\S+(?:\s+\S+){0,2}?)\s+(?:is|provides|adds|turns|takes|matches|contains|determines)\s`)
)

// Rule: a product introduction's subject never starts with one of these words.
var productExcluded = map[string]bool{"when": true, "if": true, "this": true, "it": true, "there": true, "the": true, "a": true,
	"an": true, "in": true, "on": true, "with": true, "using": true, "by": true, "for": true, "as": true}

// describe chooses the text added under an advisory's title: the advisory database's stored
// description, else the NVD text given, prepared and cut by the rule of "Report: advisory
// content". It is "" when nothing is left or the text only repeats the title.
func describe(title, advisoryDatabase, nvd string) string {
	source := advisoryDatabase
	if strings.TrimSpace(source) == "" {
		source = nvd
	}
	sentences := splitSentences(prepare(source))
	// Rule: a first sentence that names no flaw and introduces the product is skipped when
	// another sentence follows.
	if len(sentences) > 1 && !flawPattern.MatchString(sentences[0]) && introducesProduct(sentences[0]) {
		sentences = sentences[1:]
	}
	text := selectSentences(sentences)
	if text == "" || sameText(text, title) {
		return ""
	}
	return text
}

// prepare applies the preparation steps: the leading heading or label, the stop at the next
// heading or fence, and the removal of marks, tags and template questions.
func prepare(s string) string {
	s = strings.TrimSpace(s)
	if m := leadingHeading.FindStringSubmatch(s); m != nil && !isLabel(m[1]) || boldField.MatchString(s) {
		if loc := labelHeading.FindStringIndex(s); loc != nil {
			s = s[loc[1]:]
		} else {
			// Without a later listed label, reading starts at the heading's own text.
			s = strings.TrimLeft(s, "# ")
		}
	} else if loc := leadingLabel.FindStringIndex(s); loc != nil && (marked(s[:loc[1]]) || bareLabel.MatchString(s)) {
		s = s[loc[1]:]
	}
	if loc := stopMark.FindStringIndex(s); loc != nil {
		s = s[:loc[0]]
	}
	s = imageLink.ReplaceAllString(s, "$1")
	s = markdownLink.ReplaceAllString(s, "$1")
	s = refLink.ReplaceAllString(s, "$1")
	// Rule: tags are stripped until none is left, so a nested tag cannot reassemble one.
	for stripped := htmlTag.ReplaceAllString(s, ""); stripped != s; stripped = htmlTag.ReplaceAllString(s, "") {
		s = stripped
	}
	s = strings.ReplaceAll(s, "`", "")
	s = strongMark.ReplaceAllString(s, "")
	for range 2 {
		s = emphasisMark.ReplaceAllString(s, "$1$2$3")
	}
	s = questions.ReplaceAllString(s, "")
	return strings.TrimSpace(spaces.ReplaceAllString(s, " "))
}

func isLabel(word string) bool {
	for _, label := range descriptionLabels {
		if strings.EqualFold(word, label) {
			return true
		}
	}
	return false
}

// marked reports whether a matched leading label carries # marks, bold marks or a colon.
func marked(label string) bool { return strings.ContainsAny(label, "#*_:") }

// introducesProduct reports whether a sentence has the form "<subject> is|provides|… …".
func introducesProduct(sentence string) bool {
	m := productSentence.FindStringSubmatch(sentence)
	if m == nil {
		return false
	}
	first, _, _ := strings.Cut(m[1], " ")
	return !productExcluded[strings.ToLower(strings.Trim(first, `"'(`))]
}

// splitSentences cuts text at sentence ends: ., ! or ? followed by a space and an upper-case
// letter, a backtick, a quote or an opening bracket, except after a single letter (e.g., U.S.)
// or a list number of one or two digits that starts the text or follows a space.
func splitSentences(s string) []string {
	var out []string
	start := 0
	runes := []rune(s)
	for i := 0; i < len(runes)-2; i++ {
		if !strings.ContainsRune(".!?", runes[i]) || runes[i+1] != ' ' || !sentenceStart(runes[i+2]) {
			continue
		}
		if i > 0 && unicode.IsLetter(runes[i-1]) && (i == 1 || !unicode.IsLetter(runes[i-2])) {
			continue
		}
		if listNumber(runes[:i]) {
			continue
		}
		out = append(out, strings.TrimSpace(string(runes[start:i+1])))
		start = i + 2
	}
	if rest := strings.TrimSpace(string(runes[start:])); rest != "" {
		out = append(out, rest)
	}
	return out
}

func sentenceStart(r rune) bool {
	return unicode.IsUpper(r) || strings.ContainsRune("`\"'“‘([", r)
}

// listNumber reports whether text ends with one or two digits that start the text or follow a
// space.
func listNumber(before []rune) bool {
	n := 0
	for n < len(before) && n < 3 && unicode.IsDigit(before[len(before)-1-n]) {
		n++
	}
	if n == 0 || n > 2 {
		return false
	}
	return n == len(before) || before[len(before)-1-n] == ' '
}

// selectSentences adds leading sentences while the total stays at or under the limit; a final
// sentence ending with a colon is dropped when another precedes it, and a first sentence over
// the limit is cut at a word boundary with an ellipsis.
func selectSentences(sentences []string) string {
	if len(sentences) == 0 {
		return ""
	}
	first := sentences[0]
	if utf8.RuneCountInString(first) > descriptionLimit {
		return cutWords(first, descriptionLimit)
	}
	chosen := []string{first}
	total := utf8.RuneCountInString(first)
	for _, s := range sentences[1:] {
		n := total + 1 + utf8.RuneCountInString(s)
		if n > descriptionLimit {
			break
		}
		chosen, total = append(chosen, s), n
	}
	if len(chosen) > 1 && strings.HasSuffix(chosen[len(chosen)-1], ":") {
		chosen = chosen[:len(chosen)-1]
	}
	return strings.Join(chosen, " ")
}

// cutWords cuts text at the last word boundary that leaves room for an ellipsis.
func cutWords(s string, limit int) string {
	runes := []rune(s)
	cut := limit - 1
	for cut > 0 && runes[cut] != ' ' {
		cut--
	}
	if cut == 0 {
		cut = limit - 1
	}
	return strings.TrimRight(string(runes[:cut]), " ,;:") + "…"
}

// sameText reports whether the description only repeats the title.
func sameText(text, title string) bool {
	norm := func(s string) string {
		return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
	}
	return norm(text) == norm(title)
}
