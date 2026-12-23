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
		text := model.SupportText{Dir: fmt.Sprintf("app%d", i), Ecosystem: "npm", Basis: "Status.", OtherUnknown: 3, Unread: i < 2}
		for j := range 12 {
			text.Warnings = append(text.Warnings, fmt.Sprintf("`p%d`: %s", j, strings.Repeat("x", 100)))
			text.Unknown = append(text.Unknown, fmt.Sprintf("`u%d`", j))
		}
		h.Support = append(h.Support, text)
	}
	one := h
	one.Support = h.Support[:1]
	md, over := Render(one, nil)
	if over || !strings.Contains(string(md), "  - 2 more packages: `findings.json`.\n") || !strings.Contains(string(md), "`u9` and 2 more.") {
		t.Errorf("one project:\n%s", md)
	}
	md, over = Render(h, nil)
	if over || !strings.Contains(string(md), "- 480 packages with an end within twelve months or in the past.") ||
		!strings.Contains(string(md), "- 600 packages with an unknown end of the installed, a proposed or the newest version. That does not mean supported.\n"+
			"- 2 projects with a missing or not fully readable lockfile or input, so package dates can be missing there.\n- Status.\n") ||
		!strings.Contains(string(md), "- Support dates by package collapsed: `projects[].support` in `findings.json`.") || strings.Contains(string(md), "`p1`") {
		t.Errorf("40 projects, over the limit %v:\n%.3000s", over, md)
	}
}

// TestSupportNoWarning checks that a project without a warning reads as free of one only when an
// end is known, and that a newest release with an early end is not denied.
func TestSupportNoWarning(t *testing.T) {
	const none = "No warning for the installed and proposed versions with a known end."
	supported := model.Support{Status: model.SupportSupported, Until: "2028-04"}
	unknown := model.Support{Status: model.SupportUnknown, Reason: model.SupportNoPolicy}
	for name, c := range map[string]struct {
		list model.ProjectSupport
		says bool
	}{
		"all unknown": {model.ProjectSupport{Packages: []model.PackageSupport{{Name: "a", Version: "1", Support: unknown}}}, false},
		"unreadable":  {model.ProjectSupport{Reason: model.SupportLockfileNotReadable}, false},
		"supported":   {model.ProjectSupport{Packages: []model.PackageSupport{{Name: "a", Version: "1", Support: supported}}}, true},
		"newest ends": {model.ProjectSupport{Packages: []model.PackageSupport{{Name: "a", Version: "1", Support: supported,
			Newest: &model.NewestRelease{Version: "2", Support: model.Support{Status: model.SupportEnding, Until: "2027-12"}}}}}, true},
	} {
		h := Header{Support: model.SupportTexts([]model.Project{{Dir: ".", Ecosystem: "npm", Support: &c.list}}, CodeSpan)}
		md, _ := Render(h, nil)
		if strings.Contains(string(md), none) != c.says || strings.Contains(string(md), "No known end") {
			t.Errorf("%s:\n%s", name, md)
		}
	}
}
