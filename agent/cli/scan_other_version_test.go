package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/cli"
)

// otherVersionCase is a report this build does not read: the rule 3 capture
// or the shared-helper pair with one version mark changed, and the one
// message both readers give for it.
type otherVersionCase struct {
	name     string
	findings []byte
	manifest map[string]any
	message  string
}

func otherVersionCases(t *testing.T) []otherVersionCase {
	t.Helper()
	capture := sharedCodeCaptureBytes(t, "rule3/js")
	edit := func(change func(report map[string]any)) []byte {
		report := decodeSaved(t, capture)
		change(report)
		return scanJSON(t, report)
	}
	rule := func(v int) func(map[string]any) {
		return func(r map[string]any) { r["shared_code"].(map[string]any)["version"] = v }
	}
	// The form a build of rule 2 wrote: one count of findings.
	ruleTwo := func(r map[string]any) {
		rule(2)(r)
		for _, p := range r["shared_code"].(map[string]any)["places"].([]any) {
			c := p.(map[string]any)["counts"].(map[string]any)
			p.(map[string]any)["counts"] = map[string]any{"entries": c["entries"], "entries_with_finding": 1, "findings": 1,
				"review": c["review"], "protected": c["protected"], "not_applicable": c["not_applicable"]}
		}
	}
	base := scanReference(t, "before")
	pairFindings, _ := savedScanObject(t, base, "findings.json")
	artifact := func(field string, v int) map[string]any {
		_, manifest := savedScanObject(t, base, "scan-run.json")
		manifest["artifact"].(map[string]any)[field] = v
		return manifest
	}
	const rescan = ": rescan the application with this build"
	return []otherVersionCase{
		{"shared code rule 4, before the cards of registered functions", edit(rule(4)), nil, "shared code of this report was saved under rule 4; this build reads rule 5" + rescan},
		{"shared code rule 3, before the registered functions", edit(rule(3)), nil, "shared code of this report was saved under rule 3; this build reads rule 5" + rescan},
		{"shared code rule 1", edit(rule(1)), nil, "shared code of this report was saved under rule 1; this build reads rule 5" + rescan},
		{"shared code rule 2 with its own counts", edit(ruleTwo), nil, "shared code of this report was saved under rule 2; this build reads rule 5" + rescan},
		{"shared code without a rule number", edit(func(r map[string]any) { delete(r["shared_code"].(map[string]any), "version") }), nil,
			"shared code of this report was saved without a rule number; this build reads rule 5" + rescan},
		{"shared code rule 99", edit(rule(99)), nil, "shared code of this report was saved under rule 99; this build reads rule 5" + rescan},
		{"schema 3", edit(func(r map[string]any) { r["schema_version"] = 3 }), nil,
			"this report has schema_version 3; this build reads schema_version 4" + rescan},
		{"presentation 6", edit(func(r map[string]any) { r["presentation_version"] = 6 }), nil,
			"this report has presentation_version 6; this build reads presentation_version 7" + rescan},
		{"source schema 3", edit(func(r map[string]any) { r["source_schema_version"] = 3 }), nil,
			"this report has source_schema_version 3; this build reads reports without source_schema_version" + rescan},
		{"run of schema 3", pairFindings, artifact("schema_version", 3),
			"this report has schema_version 3; this build reads schema_version 4" + rescan},
		{"run of presentation 6", pairFindings, artifact("presentation_version", 6),
			"this report has presentation_version 6; this build reads presentation_version 7" + rescan},
	}
}

// runAgentRequest runs one Agent command on a request and returns its exit
// code, stdout and stderr.
func runAgentRequest(t *testing.T, args []string, request map[string]any) (int, []byte, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "request.json")
	if err := os.WriteFile(path, scanJSON(t, request), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := cli.Run(append(args, path), strings.NewReader(""), &stdout, &stderr)
	return code, stdout.Bytes(), stderr.String()
}

// TestScanInspectOtherVersion is 352.11 for scan-inspect: a report of another
// schema, presentation or shared code rule gives no inspection, exit 1 and
// the one rescan message under invalid_schema.
func TestScanInspectOtherVersion(t *testing.T) {
	for _, tc := range otherVersionCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeScanPair(t, tc.findings, tc.manifest)
			for _, args := range [][]string{{"scan-inspect"}, {"scan-inspect", "--evidence"}} {
				code, stdout, stderr := runAgentRequest(t, args, intakeRequest(dir))
				if code != 1 || len(stdout) != 0 || stderr != "invalid_schema: "+tc.message+"\n" {
					t.Errorf("%v: exit %d, %d bytes, %q", args, code, len(stdout), stderr)
				}
			}
		})
	}
}

// TestScanPacketOtherVersion is 352.11 for scan-packet: the same reports give
// no packet and the same message.
func TestScanPacketOtherVersion(t *testing.T) {
	ids := sortedValues(intakeWorkIDs(t, writeScanPair(t, sharedCodeCaptureBytes(t, "rule3/js"), nil)))
	for _, tc := range otherVersionCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeScanPair(t, tc.findings, tc.manifest)
			code, stdout, stderr := runAgentRequest(t, []string{"scan-packet"}, packetRequest(intakeRequest(dir), "work_ids", ids[0]))
			if code != 1 || len(stdout) != 0 || stderr != "invalid_schema: "+tc.message+"\n" {
				t.Errorf("exit %d, %d bytes, %q", code, len(stdout), stderr)
			}
		})
	}
}

// TestOtherVersionCasesRead: each case differs from a report this build
// reads by its version mark only.
func TestOtherVersionCasesRead(t *testing.T) {
	var report map[string]any
	if err := json.Unmarshal(sharedCodeCaptureBytes(t, "rule3/js"), &report); err != nil {
		t.Fatal(err)
	}
	runScanInspect(t, intakeRequest(writeScanPair(t, scanJSON(t, report), nil)), 0)
	_, manifest := savedScanObject(t, scanReference(t, "before"), "scan-run.json")
	findings, _ := savedScanObject(t, scanReference(t, "before"), "findings.json")
	runScanInspect(t, intakeRequest(writeScanPair(t, findings, manifest)), 0)
}
