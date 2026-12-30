package cli

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// A digest that could not be written leaves the page without a plan. The report beside it still has the upgrade, so
// the page does not say that Audit found no order for it.
func TestNoFalseReasonWithoutADigest(t *testing.T) {
	serial(t)
	saved := buildRecords
	t.Cleanup(func() { buildRecords = saved })
	buildRecords = func(in depdigest.Input) depdigest.Result {
		r := saved(in)
		r.Unbalanced, r.Limit, r.Records = "a record exceeds its limit", depdigest.LimitOverCap, nil
		return r
	}
	out := nodeFixtureRun(t, "node-ordering", nil)
	if p := onlyProject(t, out); noPlanReason(p) != remediationplan.NoPlanDigestUnbalanced || p.Beside == nil {
		t.Fatalf("no plan %+v", p.NoPlan)
	}
	page, report := htmlText(string(get(t, filepath.Join(out, planPageName)))), htmlText(string(get(t, filepath.Join(out, "report.html"))))
	if !strings.Contains(page, "The upgrade is needed, but this plan has no step for it.") || strings.Contains(page, "found no order") {
		t.Error("the page gives another reason than the saved one")
	}
	if strings.Contains(report, "found no order") || strings.Contains(report, "no order found") {
		t.Error("the report has the upgrade and says that it has no order")
	}
}

// The second phase of a plan speaks of an unknown runtime as the warning of the page does.
func TestPhaseTwoOfAnUnknownRuntime(t *testing.T) {
	parallel(t)
	out := nodeFixtureRun(t, "node-floor", func(target string) {
		for _, name := range []string{"package.json", "package-lock.json"} {
			file := filepath.Join(target, name)
			put(t, file, bytes.Replace(get(t, file), []byte(`"node": ">=18"`), []byte(`"npm": ">=1"`), 1))
		}
	})
	if base := baselineOf(t, out); base.Current != "" {
		t.Fatalf("the project states Node %s", base.Current)
	}
	page := htmlText(string(get(t, filepath.Join(out, planPageName))))
	const unknown = "Whether an upgrade is needed is not known, so none is planned."
	if !regexp.MustCompile(regexp.QuoteMeta(unknown)+` For \d+ of \d+ steps it is not known`).MatchString(page) || strings.Contains(page, "No change is planned.") {
		t.Errorf("the card of the second phase does not say %q", unknown)
	}
}
