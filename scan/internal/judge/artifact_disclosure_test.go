package judge

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

func TestListingRequiresSensitiveArtifactEvidence(t *testing.T) {
	use := analysis.CandidateUse{Kind: analysis.ConfigurationKind,
		Configuration: &analysis.ConfigurationFacts{Check: analysis.CheckDirectoryListing},
		Completeness: &analysis.Completeness{ClaimKind: "configuration", Evidence: map[string][]analysis.Evidence{
			"setting": {{Kind: "setting"}}, "scope": {{Kind: "scope"}}, analysis.DirectoryInventoryEvidence: {{Kind: analysis.DirectoryInventoryEvidence}},
		}},
	}
	assessment := func() analysis.Assessment {
		return analysis.Assessment{QuestionVersion: analysispacks.DirectoryDisclosureProtocol,
			Answers: map[string]string{"setting_effect": "in_effect", "weakness": "weakens", "mitigation": "none"}}
	}
	a := assessment()
	applyConfigurationPolicy(use, &a)
	if a.FindingStatus != "needs_evidence" {
		t.Fatalf("bare listing = %s", a.FindingStatus)
	}
	use.Completeness.Evidence[analysis.DirectorySensitiveEvidence] = []analysis.Evidence{{Kind: analysis.DirectorySensitiveEvidence}}
	a = assessment()
	applyConfigurationPolicy(use, &a)
	if a.FindingStatus != "confirmed_vulnerability" {
		t.Fatalf("listed sensitive artifact = %s (%s)", a.FindingStatus, a.Reason)
	}
}
