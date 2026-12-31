package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// A set of Python versions gives the plan its order, also when the upgrade of Python is not due yet. So no view says
// that an order is missing. Each view names the upgrade when the record of the plan has it, and else gives the
// line for later, in the same words. The report does neither.
func TestRuntimeBesideASetOfVersions(t *testing.T) {
	parallel(t)
	fakeTools(t)
	for _, tc := range []struct{ python, line, end, note string }{
		{"3.9", "3.11.x", "", "The plan has the upgrade to 3.11.x."},
		{"3.11", "3.12.x", "2028-10", "The plan has no upgrade yet. Audit adds it 6 months before that month."},
		{"3.13.3", "3.14.x", "2030-10", ""},
	} {
		t.Run(tc.python, func(t *testing.T) {
			out, _ := setRun(t, made(), map[string]string{".python-version": tc.python + "\n", "requirements.txt": "a==1\nb==1\n"})
			if planned := len(onlyProject(t, out).Runtimes) > 0; planned != (tc.end == "") {
				t.Fatalf("the record has an upgrade: %v", planned)
			}
			expectNoRuntimeAdvice(t, out)
			later := "Next line with enough support: " + tc.line + " (until " + tc.end + ")."
			for _, name := range []string{"digest.md", "summary.md", planPageName} {
				text := string(get(t, filepath.Join(out, name)))
				if strings.HasSuffix(name, ".html") {
					text = htmlText(text)
				}
				text = strings.ReplaceAll(text, "`", "")
				if strings.Contains(text, "found no order") {
					t.Errorf("%s says that the plan has no order", name)
				}
				if name != planPageName && !strings.Contains(text, tc.note) {
					t.Errorf("%s does not say %q", name, tc.note)
				}
				if strings.Contains(text, later) != (tc.end != "") || strings.Contains(text, "enough support") != (tc.end != "") {
					t.Errorf("%s: the line for later %q is wrong", name, later)
				}
				if tc.end != "" && (strings.Contains(text, "target "+tc.line) || strings.Contains(text, "Recommended runtime") || strings.Contains(text, "Suggested")) {
					t.Errorf("%s has a target although no upgrade is planned", name)
				}
			}
		})
	}
}
