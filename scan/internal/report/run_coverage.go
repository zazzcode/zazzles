package report

import (
	"errors"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

func validateRunCoverage(m analysis.RunManifest, saved *analysis.AnalysisReport) error {
	applied := m.Scope.Applied
	if m.Judgment.Discovery.Enabled != applied.DiscoverRoutes ||
		applied.DiscoveryLimit != nil && m.Judgment.Discovery.Limit != *applied.DiscoveryLimit {
		return errors.New("judgment discovery disagrees with the applied scope")
	}
	if err := analysis.ValidateCoverage(m.Coverage, saved, applied, m.Claims); err != nil {
		return err
	}
	if err := analysis.ValidateRunClaims(saved, m.Coverage.Rows, m.Claims); err != nil {
		return err
	}
	return analysis.ValidateJudgment(m.Judgment, saved, analysispacks.FamilySlugForKind)
}
