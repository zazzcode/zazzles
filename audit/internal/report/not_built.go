package report

import (
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maveninv"
)

// notBuilt names the ecosystems of a run whose packages come from an inventory. Audit does not build
// recommendations for them yet.
type notBuilt struct {
	Names string
	// Only is set when no other project of the run was audited with a tool.
	Only bool
}

func newNotBuilt(projects []model.Project) notBuilt {
	var names []string
	others := false
	for _, p := range projects {
		switch row := model.EcosystemOf(p.Ecosystem); {
		case row.Inventory && !slices.Contains(names, row.Display):
			names = append(names, row.Display)
		case !row.Inventory && len(row.Tools) > 0:
			others = true
		}
	}
	return notBuilt{Names: strings.Join(names, " and "), Only: len(names) > 0 && !others}
}

// noFixReason says why a vulnerable package has no fix target, for an ecosystem whose reader decides
// the target. The two reasons are those that the limits of the project count.
func noFixReason(ecosystem string, l model.Library) string {
	if !model.EcosystemOf(ecosystem).ReaderFix || len(l.Advisories) == 0 || l.Fix.Target != "" {
		return ""
	}
	if maveninv.NamesFix(l) {
		return "An advisory names a fixed version. Maven Central lists no later stable release of this kind that clears all such advisories."
	}
	return "The advisories name no fixed version for this version."
}
