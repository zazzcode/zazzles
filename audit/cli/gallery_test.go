package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/report"
)

// The public gallery is a curated pair of JSON files per application. It has
// neither the private raw bundle nor the dependency stream. Never use this
// fixture-only reconstruction for an untrusted report command.
func TestAuditPlanningGallery(t *testing.T) {
	parallel(t)
	for _, sample := range []struct {
		name, source                string
		packages, sets, occurrences int
	}{
		{"juice-shop", "https://github.com/juice-shop/juice-shop", 58, 161, 193},
		{"vuln-nextjs", "https://github.com/zazzcode/vuln-nextjs", 12, 80, 109},
		{"vuln-symfony", "https://github.com/zazzcode/vuln-symfony", 29, 131, 131},
		{"ThreatByte", "https://github.com/anotherik/ThreatByte", 4, 22, 22},
		{"capital", "https://github.com/Checkmarx/capital", 97, 235, 286},
		{"DVWA", "https://github.com/digininja/DVWA", 1, 2, 2},
		{"Damn-Vulnerable-GraphQL-Application", "https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application", 13, 56, 56},
	} {
		t.Run(sample.name, func(t *testing.T) {
			dir := filepath.Join("../../docs/samples/dependency-audit", sample.name)
			f, err := loadFindings(dir)
			if err != nil {
				t.Fatal(err)
			}
			if f.Totals == nil || f.Totals.Records != sample.packages || f.Totals.Advisories.Total() != sample.sets || f.Totals.Occurrences.Total() != sample.occurrences {
				t.Fatalf("unexpected source counts %+v", f.Totals)
			}
			companion := reportCompanion(dir, f)
			if companion == nil {
				t.Fatal("missing or altered remediation companion")
			}
			in := bundle{}.digestInputWithoutTrials(f, companion)
			built := depdigest.Build(in)
			if built.Unbalanced != "" {
				t.Fatal(built.Unbalanced)
			}
			if f.Run == nil || f.Run.Options == nil || f.Run.Options.RemediationFacts == nil || !*f.Run.Options.RemediationFacts {
				t.Fatal("sample lacks remediation evaluation")
			}
			completeSampleVersions(t, in, built.Records)
			displayCandidates(&f, in.Candidates)
			// Preserve the baseline identity while explaining how the archived input
			// relates to the upstream repository. Never relabel a projection as a full audit.
			switch sample.name {
			case "DVWA":
				f.Target += " · API Composer lockfile only"
			case "Damn-Vulnerable-GraphQL-Application":
				f.Target += " · projection of upstream a961308 · 46 PyPI pins only (Git dependency excluded)"
			}
			var page bytes.Buffer
			if err := report.WriteHTMLEvidence(&page, f, sample.source, &report.Digest{Header: built.Header, Records: built.Records, Copies: built.Copies}, nil); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(dir, "report.html")
			before, _ := os.ReadFile(file)
			if *update {
				if err := os.WriteFile(file, page.Bytes(), 0644); err != nil {
					t.Fatal(err)
				}
			}
			t.Logf("%s %d to %d bytes, %d copies, %d changes, %d decisions", sample.name, len(before), page.Len(), len(built.Copies), bytes.Count(page.Bytes(), []byte(`data-record="change"`))+bytes.Count(page.Bytes(), []byte(`data-record="proposal"`)), bytes.Count(page.Bytes(), []byte(`data-record="decision"`))+bytes.Count(page.Bytes(), []byte(`data-record="review"`)))
			if !bytes.Equal(get(t, file), page.Bytes()) {
				t.Error("regenerate the offline planning gallery with -run TestAuditPlanningGallery -update")
			}
		})
	}
}
