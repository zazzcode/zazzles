package digest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// TestSupportCollapsed checks the caps of the support section, and that it gives way before any
// row when the digest is over its limit.
func TestSupportCollapsed(t *testing.T) {
	h := Header{}
	for i := range 40 {
		text := model.SupportText{Dir: fmt.Sprintf("app%d", i), Ecosystem: "npm", Basis: "Status."}
		for j := range 12 {
			text.Warnings = append(text.Warnings, fmt.Sprintf("`p%d`: %s", j, strings.Repeat("x", 100)))
			text.Unknown = append(text.Unknown, fmt.Sprintf("`u%d`", j))
		}
		h.Support = append(h.Support, text)
	}
	one := h
	one.Support = h.Support[:1]
	md, over := Render(one, nil)
	if over || !strings.Contains(string(md), "  - 2 more packages: `summary.md`.\n") || !strings.Contains(string(md), "`u9` and 2 more.") {
		t.Errorf("one project:\n%s", md)
	}
	md, over = Render(h, nil)
	if over || !strings.Contains(string(md), "- 480 packages with an end within twelve months or in the past.") ||
		!strings.Contains(string(md), "- 480 packages in the plan or with a newer line, of unknown end. That does not mean supported.") ||
		!strings.Contains(string(md), "- Support dates by package collapsed: `summary.md`.") || strings.Contains(string(md), "`p1`") {
		t.Errorf("40 projects, over the limit %v:\n%.3000s", over, md)
	}
}
