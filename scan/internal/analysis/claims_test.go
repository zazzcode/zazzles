package analysis_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/cli"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestClaimDescriptors(t *testing.T) {
	out := t.TempDir()
	fixture := "../langjs/testdata/typescript/graphql"
	var stdout, stderr bytes.Buffer
	args := []string{"--analyze", "--json", "--run-manifest", "--output-dir", out, fixture}
	if code := cli.Run(args, &stdout, &stderr); code != 0 {
		t.Fatalf("offline fixture exited %d: %s", code, stderr.String())
	}
	var saved analysis.AnalysisReport
	if err := json.Unmarshal(stdout.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved.Findings) < 2 {
		t.Fatal("fixture requires multiple contextual findings")
	}
	files, err := filepath.Glob(filepath.Join(out, "*", "run-*", "scan-run.json"))
	if err != nil || len(files) != 1 {
		t.Fatalf("expected a single run manifest, got %d (%v)", len(files), err)
	}
	raw, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Profile string          `json:"profile"`
		Claims  json.RawMessage `json:"claims"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	var claims []struct {
		FindingID      string   `json:"finding_id"`
		UseID          string   `json:"use_id"`
		CoverageRowIDs []string `json:"coverage_row_ids"`
		Descriptor     struct {
			Version string `json:"version"`
		} `json:"descriptor"`
	}
	if err := json.Unmarshal(manifest.Claims, &claims); err != nil {
		t.Fatal(err)
	}
	if len(claims) != len(saved.Findings) {
		t.Fatalf("manifest recorded %d claim descriptors for %d saved findings (profile %q)", len(claims), len(saved.Findings), manifest.Profile)
	}
	findings := make(map[string]string, len(saved.Findings))
	for _, f := range saved.Findings {
		findings[f.ID] = f.UseID
	}
	for _, claim := range claims {
		if findings[claim.FindingID] != claim.UseID || claim.UseID == "" ||
			claim.Descriptor.Version != "claim/v1" || len(claim.CoverageRowIDs) == 0 {
			t.Fatal("claim descriptor does not preserve finding, use and coverage identity")
		}
		delete(findings, claim.FindingID)
	}
	if len(findings) != 0 {
		t.Fatal("some findings lack a descriptor")
	}
}

// Exercise distinct saved callers and operations even when they share a sink
// kind and logical ingress. Gap classification must survive presentation.
func TestClaimDescriptorProjection(t *testing.T) {
	at := analysis.Span{File: "handlers.js", StartLine: 2, EndLine: 2, StartByte: 12, EndByte: 16}
	repeated := at
	repeated.StartByte, repeated.EndByte = 30, 34
	sink := analysis.Evidence{Kind: "redirect", Span: at}
	covered := analysis.Gap{Kind: "coverage_limit", Detail: "bounded", At: at}
	unclassified := analysis.Gap{Kind: "other", Detail: "unclassified", At: at}
	resolved := analysis.Gap{Kind: "missing_control", Detail: "verified", At: at}
	use := analysis.CandidateUse{
		ID: "use-a", Kind: "redirect", EntryID: "entry-a", InvocationContextID: "call-a", Sink: sink,
		Dependencies: []analysis.Dependency{{SinkSlot: "target"}, {SinkSlot: "base"}},
		Gaps:         []analysis.Gap{covered, unclassified, resolved},
		Completeness: &analysis.Completeness{
			ClaimKind: "redirect", Coverage: []analysis.Gap{covered}, Blockers: []analysis.Gap{resolved}, Resolved: []analysis.Gap{resolved},
		},
	}
	other := use
	other.ID, other.EntryID, other.InvocationContextID = "use-b", "entry-b", "call-b"
	other.Sink.Span = repeated
	other.Dependencies = []analysis.Dependency{{SinkSlot: "base"}, {}}
	instance := "express:src/routes/hr & payroll/[member]/" + strings.Repeat("deep/", 25) + "app.js:api"
	r := &analysis.AnalysisReport{
		Entries: []analysis.EntryPoint{
			{ID: "entry-a", Kind: "http", InstanceID: instance, HTTP: &analysis.HTTPEntryMetadata{Method: "GET", Path: "/users/[member]"}},
			{ID: "entry-b", Kind: "http", InstanceID: instance + "-other", HTTP: &analysis.HTTPEntryMetadata{Method: "GET", Path: "/users/[member]"}},
		},
		Uses: []analysis.CandidateUse{other, use},
		Findings: []analysis.Finding{
			{ID: "finding-b", UseID: "use-b", LinkedUseIDs: []string{"use-a"}},
			{ID: "finding-a", UseID: "use-a", LinkedUseIDs: []string{"use-b"},
				BlockingEvidence: []analysis.BlockingReason{{Kind: covered.Kind, Detail: covered.Detail, At: &at}, {Kind: unclassified.Kind, Detail: unclassified.Detail, At: &at}, {Kind: resolved.Kind, Detail: resolved.Detail, At: &at}}},
		},
	}
	rows := []analysis.CoverageRow{{ID: "row-z", UseIDs: []string{"use-a"}}, {ID: "row-a", UseIDs: []string{"use-b", "use-a"}}}
	got := analysis.DescribeClaims(r, rows)
	if err := analysis.ValidateRunClaims(r, rows, got); err != nil {
		t.Fatal(err)
	}
	a, b := got[0], got[1]
	if a.FindingID != "finding-a" || b.FindingID != "finding-b" ||
		!slices.Equal(a.LinkedFindingIDs, []string{"finding-b"}) || !slices.Equal(b.LinkedFindingIDs, []string{"finding-a"}) ||
		!slices.Equal(a.CoverageRowIDs, []string{"row-a", "row-z"}) {
		t.Fatal("linked findings and joined coverage must preserve report identity")
	}
	expectedInstance := fmt.Sprintf("%x", sha256.Sum256([]byte("claim/v1:instance\x00"+instance)))
	if a.Descriptor.Entry.InstanceSHA256 == nil || b.Descriptor.Entry.InstanceSHA256 == nil ||
		*a.Descriptor.Entry.InstanceSHA256 != expectedInstance ||
		*a.Descriptor.Entry.InstanceSHA256 == *b.Descriptor.Entry.InstanceSHA256 ||
		a.Descriptor.Entry.Path == nil || b.Descriptor.Entry.Path == nil ||
		*a.Descriptor.Entry.Path != *b.Descriptor.Entry.Path ||
		slices.Contains(a.Descriptor.Unknowns, "entry_identity_unrecorded") || slices.Contains(b.Descriptor.Unknowns, "entry_identity_unrecorded") {
		t.Fatal("nested instance coordinates must distinguish duplicate logical ingress")
	}
	if a.Descriptor.Caller.InvocationContextID == b.Descriptor.Caller.InvocationContextID ||
		*a.Descriptor.Operation.Location == *b.Descriptor.Operation.Location ||
		a.Descriptor.Operands[0].Roles[0] == b.Descriptor.Operands[0].Roles[0] ||
		!slices.Contains(b.Descriptor.Unknowns, "operand_unrecorded") ||
		!slices.Contains(b.Descriptor.Unknowns, "caller_unrecorded") {
		t.Fatal("caller, repeated operation and operand differences must remain explicit")
	}
	if len(a.Blockers) != 0 || len(a.CoverageGaps) != 1 || len(a.UnclassifiedGaps) != 1 || len(a.ResolvedGaps) == 0 {
		t.Fatal("coverage, unclassified and resolved gaps must retain separate ledger references")
	}
	got[0].CoverageRowIDs = []string{"orphan"}
	if err := analysis.ValidateRunClaims(r, rows, got); err == nil {
		t.Fatal("accepted a forged coverage reference")
	}
}

// Mutate a saved resolution while rebuilding its manifest projection to
// exercise independent validation of the underlying citation.
func TestClaimDischargeEvidence(t *testing.T) {
	source := analysis.Span{File: "fixture.js", StartLine: 1, EndLine: 1, StartByte: 1, EndByte: 3}
	sink := analysis.Span{File: "fixture.js", StartLine: 4, EndLine: 4, StartByte: 20, EndByte: 25}
	foreign := analysis.Span{File: "other.js", StartLine: 1, EndLine: 1, StartByte: 1, EndByte: 3}
	gap := analysis.Gap{Kind: "local_flow_unresolved", At: analysis.Span{File: "fixture.js", StartLine: 3, EndLine: 3, StartByte: 10, EndByte: 15}}
	linesOnly := func(at analysis.Span) analysis.Span {
		at.StartByte, at.EndByte = 0, 0
		return at
	}
	dep := 0
	rows := []analysis.CoverageRow{{ID: "row", UseIDs: []string{"use", "other"}}}
	for _, tt := range []struct {
		name    string
		spans   []analysis.Span
		active  bool
		wantErr bool
	}{
		{"bound exact offsets", []analysis.Span{source, gap.At, sink}, false, false},
		{"bound model wire lines", []analysis.Span{linesOnly(source), linesOnly(gap.At), linesOnly(sink)}, false, false},
		{"cross caller", []analysis.Span{foreign, gap.At, sink}, false, true},
		{"missing spans", nil, false, true},
		{"still active", []analysis.Span{source, gap.At, sink}, true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			u := analysis.CandidateUse{ID: "use", Sink: analysis.Evidence{Span: sink},
				Dependencies: []analysis.Dependency{{Source: analysis.Evidence{Span: source}}},
				Gaps:         []analysis.Gap{gap}, Assessment: analysis.Assessment{Resolutions: []analysis.Resolution{{
					Blocker: &gap, Dependency: &dep, Verified: true, Discharged: true,
					Citation: []string{"e0", "g0", "e1"}, CitedSpans: tt.spans,
				}}},
			}
			if tt.active {
				u.Assessment.BlockingGaps = []analysis.Gap{gap}
			}
			r := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{u, {ID: "other", Dependencies: []analysis.Dependency{{Source: analysis.Evidence{Span: foreign}}}}},
				Findings: []analysis.Finding{{ID: "finding", UseID: u.ID}}}
			if err := analysis.ValidateRunClaims(r, rows, analysis.DescribeClaims(r, rows)); (err != nil) != tt.wantErr {
				t.Fatalf("validation error = %v, expected error = %t", err, tt.wantErr)
			}
		})
	}
}

func TestClaimScannerImpliedDischarge(t *testing.T) {
	source := analysis.Span{File: "fixture.js", StartLine: 1, EndLine: 1, StartByte: 1, EndByte: 3}
	sink := analysis.Span{File: "fixture.js", StartLine: 3, EndLine: 3, StartByte: 13, EndByte: 23}
	dep := 0
	r := &analysis.AnalysisReport{
		Uses: []analysis.CandidateUse{{
			ID: "use", Command: &analysis.CommandFacts{}, Sink: analysis.Evidence{Span: sink},
			Dependencies: []analysis.Dependency{{Source: analysis.Evidence{Span: source}}},
			Assessment: analysis.Assessment{Resolutions: []analysis.Resolution{{
				QuestionVersion: "bypass-citation-v2", Dependency: &dep, Verified: true, Discharged: true, Verifier: "scanner",
				Citation: []string{"implied_single_path"}, CitedSpans: []analysis.Span{source, sink},
			}}},
		}},
		Findings: []analysis.Finding{{ID: "finding", UseID: "use"}},
	}
	rows := []analysis.CoverageRow{{ID: "row", UseIDs: []string{"use"}}}
	if err := analysis.ValidateRunClaims(r, rows, analysis.DescribeClaims(r, rows)); err != nil {
		t.Fatal(err)
	}
	r.Uses[0].Assessment.Resolutions[0].CitedSpans[0].StartByte = 0
	r.Uses[0].Assessment.Resolutions[0].CitedSpans[0].EndByte = 0
	if err := analysis.ValidateRunClaims(r, rows, analysis.DescribeClaims(r, rows)); err == nil {
		t.Fatal("accepted a scanner-implied span with missing recorded offsets")
	}
}
