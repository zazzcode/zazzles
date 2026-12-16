package review

import "testing"

// TestCode holds the rule that untrusted text becomes one code span on one
// line, whatever backticks, spaces or line breaks it holds.
func TestCode(t *testing.T) {
	for in, want := range map[string]string{
		"plain":           "`plain`",
		"a `b` c":         "``a `b` c``",
		"`edge`":          "`` `edge` ``",
		"x ``` y":         "````x ``` y````",
		"two\nlines\r\nx": "`two lines x`",
		" padded":         "`  padded `",
		"":                "(none)",
	} {
		if got := code(in); got != want {
			t.Errorf("code(%q) = %q, want %q", in, got, want)
		}
	}
}
