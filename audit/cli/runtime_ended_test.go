package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// Where the plan has no upgrade of the runtime, every page says why, by the support of today's line. Only a supported
// line can stay, so only there "no change is planned" is right. Two files that pin one package differently have no order.
func TestWhyThereIsNoUpgrade(t *testing.T) {
	parallel(t)
	fakeTools(t)
	needed, soon, unknown := "The upgrade is needed, but Audit found no order for it. So the plan has no step for it.",
		"The support of today's line ends soon, and the plan has no upgrade.", "Whether an upgrade is needed is not known, so none is planned."
	for _, tc := range []struct{ python, why, row string }{
		{"3.9\n", needed, "upgrade needed, no order found"},
		{"3.11\n", soon, "no upgrade planned"},
		{"", unknown, "no upgrade planned"},
		{"3.13\n", "", "no change planned"},
	} {
		t.Run(tc.python, func(t *testing.T) {
			out, _ := setRun(t, made(), map[string]string{".python-version": tc.python, "requirements.txt": "a==1\nb==1\nb==2\n"})
			if p := onlyProject(t, out); p.NoPlan == nil {
				t.Fatal("the project has a plan")
			}
			for _, name := range []string{"digest.md", "summary.md", "report.html", planPageName} {
				text := string(get(t, filepath.Join(out, name)))
				if strings.HasSuffix(name, ".html") {
					text = htmlText(text)
				}
				for _, why := range []string{needed, soon, unknown} {
					if strings.Contains(text, why) != (why == tc.why) {
						t.Errorf("%s: %q is there or missing, want only %q", name, why, tc.why)
					}
				}
				if stays := strings.Contains(text, "No change is planned.") || strings.Contains(text, "No change of Python is planned."); stays != (tc.why == "") {
					t.Errorf("%s says that no change is planned: %t", name, stays)
				}
				if name == "report.html" && !strings.Contains(text, tc.row) {
					t.Errorf("%s: the lifecycle does not say %q", name, tc.row)
				}
			}
		})
	}
}
