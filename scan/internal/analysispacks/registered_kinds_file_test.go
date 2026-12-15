package analysispacks_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const (
	registeredKindsFile = "../../../agent/internal/codescan/testdata/registered-kinds.json"
	coveragePage        = "../../../docs/scan/detection-capabilities.md"
)

// TestRegisteredKindsFile keeps the list of kinds that the Agent's tests read
// equal to the registered families. The Agent does not import the scanner, so
// this file is how a new kind reaches its tests. -update rewrites it.
func TestRegisteredKindsFile(t *testing.T) {
	kinds := map[string]string{}
	for _, family := range analysispacks.Families() {
		for _, kind := range family.Kinds {
			name := analysispacks.FamilySlugForKind(kind)
			if family.ObservationOnly {
				name = family.Name
			}
			kinds[kind] = name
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
		t.Fatalf("%s differs from the registered families; run go test ./scan/internal/analysispacks -run TestRegisteredKindsFile -update, then the tests in agent/internal/codescan", registeredKindsFile)
	}
}

// TestCoveragePageNamesEveryFamily: the coverage page has a table row for every
// family, under the name that --only-family accepts.
func TestCoveragePageNamesEveryFamily(t *testing.T) {
	page, err := os.ReadFile(coveragePage)
	if err != nil {
		t.Fatal(err)
	}
	for _, family := range analysispacks.Families() {
		name := analysispacks.FamilySlugForKind(family.Kinds[0])
		if family.ObservationOnly {
			name = family.Name
		}
		found := false
		for line := range strings.SplitSeq(string(page), "\n") {
			found = found || strings.HasPrefix(line, "| ") && strings.Contains(line, "`"+name+"`")
		}
		if !found {
			t.Errorf("docs/scan/detection-capabilities.md has no row for the family %s", name)
		}
	}
}
