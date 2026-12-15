package analysis

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzSharedTitle holds the title rule as a property: for any evidence text
// the title is one line of at most 120 characters of valid UTF-8 without
// control characters, so no source text makes a saved place invalid.
func FuzzSharedTitle(f *testing.F) {
	for _, seed := range []string{
		"function a() {\n", "function a() {\r  body", "a\rb", "a b", "a b", "a\x85b", "\x00tab\there",
		"bad \xff\xfe utf8", "\v\f", strings.Repeat("é", 200), strings.Repeat("x", 119) + "€€",
		"   ", "", "‎ mark", "a\x1bb\x7fc",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		title := sharedTitle(text)
		if !SharedTitleValid(title) || !utf8.ValidString(title) || utf8.RuneCountInString(title) > sharedTitleLimit {
			t.Fatalf("title %q of %q", title, text)
		}
		// A saved report holds the text as JSON wrote it; the title a reader
		// recomputes from it must equal the saved title.
		encoded, _ := json.Marshal(text)
		var saved string
		if err := json.Unmarshal(encoded, &saved); err != nil || sharedTitle(saved) != title {
			t.Fatalf("title after a JSON round trip %q, at scan time %q", sharedTitle(saved), title)
		}
		if first, _, _ := strings.Cut(text, "\n"); utf8.ValidString(first) && !strings.ContainsFunc(first, func(r rune) bool { return r < ' ' || r >= 0x7f && r <= 0x9f || r == 0x2028 || r == 0x2029 }) &&
			utf8.RuneCountInString(strings.TrimSpace(first)) <= sharedTitleLimit && title != strings.TrimSpace(first) {
			t.Fatalf("a plain first line changed: %q -> %q", first, title)
		}
	})
}
