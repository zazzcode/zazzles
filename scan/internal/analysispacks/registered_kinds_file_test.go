package analysispacks_test

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const (
	registeredKindsFile = "../../../agent/internal/codescan/testdata/registered-kinds.json"
	coveragePage        = "../../../docs/scan/detection-capabilities.md"
)

// registeredKind is what both readers of saved reports must know about a kind.
type registeredKind struct {
	Family string `json:"family"`
	// Facts is the JSON name of the one fact object its record carries, empty
	// when it carries none.
	Facts string `json:"facts"`
	// Claim is the claim kind of its completeness record.
	Claim string `json:"claim"`
}

// factsAndClaims is written by hand: it is the expectation, not a copy of what
// a reader does. A new kind is added here.
var factsAndClaims = map[string][2]string{
	"sql_query_candidate":           {"", "injection"},
	"nosql_query_candidate":         {"", "injection"},
	"input_validation_candidate":    {"", "validation"},
	"log_sink_candidate":            {"", "log_sink"},
	"xss_candidate":                 {"xss", "xss"},
	"command_execution_candidate":   {"command", "command_execution"},
	"path_traversal_candidate":      {"path", "path_traversal"},
	"code_execution_candidate":      {"code", "code"},
	"template_injection_candidate":  {"code", "code"},
	"open_redirect_candidate":       {"redirect", "redirect"},
	"file_upload_candidate":         {"upload", "upload"},
	"ssrf_candidate":                {"outbound", "ssrf"},
	"outbound_http_candidate":       {"outbound", "outbound_http"},
	analysis.DeserializationKind:    {"deserialization", "deserialization"},
	analysis.PollutionKind:          {"pollution", "pollution"},
	analysis.ExposureKind:           {"exposure", "exposure"},
	analysis.MassAssignmentKind:     {"mass_assignment", "mass_assignment"},
	analysis.AuthorizationKind:      {"authorization", "authorization"},
	analysis.AccountEnumerationKind: {"enumeration", "account_enumeration"},
	analysis.RecoveryDeliveryKind:   {"recovery", "recovery_delivery"},
	analysis.PasswordHashKind:       {"password_hash", "password_hash"},
	analysis.ConfigurationKind:      {"configuration", "configuration"},
}

func cliName(family analysispacks.Family) string {
	if family.ObservationOnly {
		return family.Name
	}
	return analysispacks.FamilySlugForKind(family.Kinds[0])
}

// TestRegisteredKindsFile keeps the list that the tests of both readers and of
// the report use equal to the registered families. The Agent does not import
// the scanner, so this file is how a new kind reaches its tests. -update
// rewrites it.
func TestRegisteredKindsFile(t *testing.T) {
	kinds := map[string]registeredKind{}
	for _, family := range analysispacks.Families() {
		for _, kind := range family.Kinds {
			known, ok := factsAndClaims[kind]
			if !ok {
				t.Fatalf("family %s registers %s: add its facts and claim to factsAndClaims", family.Name, kind)
			}
			kinds[kind] = registeredKind{Family: cliName(family), Facts: known[0], Claim: known[1]}
		}
	}
	want, err := json.MarshalIndent(kinds, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')
	if *updateDocs {
		if err := os.WriteFile(registeredKindsFile, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(registeredKindsFile)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("%s differs from the registered families; run go test ./scan/internal/analysispacks -run TestRegisteredKindsFile -update, then the tests that read it", registeredKindsFile)
	}
}

// TestCoveragePageNamesEveryFamily: the coverage page has a table row with a
// cell for every family, under the name that --only-family accepts.
func TestCoveragePageNamesEveryFamily(t *testing.T) {
	page, err := os.ReadFile(coveragePage)
	if err != nil {
		t.Fatal(err)
	}
	cells := map[string]bool{}
	for line := range strings.SplitSeq(string(page), "\n") {
		if strings.HasPrefix(line, "| ") {
			for _, cell := range strings.Split(line, "|") {
				cells[strings.TrimSpace(cell)] = true
			}
		}
	}
	names := []string{}
	for _, family := range analysispacks.Families() {
		names = append(names, cliName(family))
	}
	slices.Sort(names)
	for _, name := range names {
		if !cells["`"+name+"`"] {
			t.Errorf("docs/scan/detection-capabilities.md has no row for the family %s", name)
		}
	}
}
