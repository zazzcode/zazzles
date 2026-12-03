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

func TestDocumentDisclosureRequiresContentWitness(t *testing.T) {
	for _, tc := range []struct {
		output, want      string
		private, resolved bool
	}{
		{"internal_state", "needs_evidence", false, true},
		{"internal_state", "confirmed_vulnerability", true, true},
		{"benign", "not_applicable", false, true},
		{"benign", "needs_evidence", true, true},
		{"benign", "needs_evidence", false, false},
	} {
		use := analysis.CandidateUse{Kind: analysis.ExposureKind, APIModel: analysispacks.ExposureContract(analysispacks.NodeDiagnosticOutput),
			Exposure: &analysis.ExposureFacts{Operation: "verified renderer", Subject: analysis.ExposureRenderedDocument, EntryServed: "yes"},
			Completeness: &analysis.Completeness{ClaimKind: "exposure", Required: []string{analysis.DocumentContentEvidence}, Evidence: map[string][]analysis.Evidence{
				"diagnostic_operation": {{Kind: "diagnostic_operation"}}, "entry": {{Kind: "entry"}}, "control_flow": {{Kind: "control_flow"}},
			}},
		}
		if tc.resolved {
			use.Completeness.Evidence[analysis.DocumentContentEvidence] = []analysis.Evidence{{Kind: analysis.DocumentContentEvidence}}
		}
		if tc.private {
			use.Completeness.Evidence[analysis.DocumentSensitiveEvidence] = []analysis.Evidence{{Kind: analysis.DocumentSensitiveEvidence}}
		}
		a := analysis.Assessment{QuestionVersion: analysispacks.RenderedDocumentProtocol, Answers: map[string]string{"exposure_output": tc.output, "exposure_reach": "reachable"}}
		applyExposurePolicy(use, &a)
		if a.FindingStatus != tc.want {
			t.Errorf("%+v: got %s (%s)", tc, a.FindingStatus, a.Reason)
		}
	}
}
