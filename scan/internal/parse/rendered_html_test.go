package parse

import (
	"strings"
	"testing"
)

func TestRenderedHTML(t *testing.T) {
	for _, tc := range []struct {
		name, before, value, after string
		known, escaped             bool
		want                       string
	}{
		{"raw", "", "<script>", "", true, false, "script"},
		{"escaped", "", "<script>", "", true, true, "html_text"},
		{"pieces", "<scr", "ip", "t>", true, false, "script"},
		{"unknown", "", "", "", false, false, ""},
		{"escaped field", "<p>", "", "</p><script>", false, true, "script"},
		{"partial tag", "<scr", "", "pt>", false, true, ""},
		{"size bound", "", strings.Repeat("x", 1<<20), "a", true, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var h RenderedHTML
			h.Literal(tc.before)
			h.Field(tc.value, tc.known, tc.escaped)
			h.Literal(tc.after)
			prefix, ok := h.Prefix()
			if ok != (tc.want != "") || ok && HTMLOutputContext(prefix) != tc.want {
				t.Errorf("known=%v, context=%q, want %q", ok, HTMLOutputContext(prefix), tc.want)
			}
		})
	}
}
