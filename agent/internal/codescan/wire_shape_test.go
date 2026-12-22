package codescan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestManifestClosedShapeAndAppliedScope(t *testing.T) {
	source := "../../../scan/testdata/remediation/shared-helper/reference/before"
	read := func(name string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	marker, findings := read("scan-run.json"), read("findings.json")
	object := func(m map[string]any, k string) map[string]any { return m[k].(map[string]any) }
	applied := func(m map[string]any) map[string]any { return object(object(m, "scope"), "applied") }
	for _, tc := range []struct {
		name string
		edit func(map[string]any)
	}{
		{"unknown target key", func(m map[string]any) { object(m, "target")["trap"] = "unexpected" }},
		{"missing nullable producer field", func(m map[string]any) { delete(object(m, "producer"), "scanner_version") }},
		{"missing nullable claim entry field", func(m map[string]any) {
			c := m["claims"].([]any)[0].(map[string]any)
			delete(object(object(c, "descriptor"), "entry"), "instance_sha256")
		}},
		{"missing nullable target field", func(m map[string]any) { delete(object(object(m, "target"), "before"), "revision") }},
		{"null required judgment cap", func(m map[string]any) { object(object(m, "judgment"), "caps")["max_retries"] = nil }},
		{"wrong runner", func(m map[string]any) { applied(m)["runners"] = []string{"javascript"} }},
		{"arbitrary cut", func(m map[string]any) {
			cut := applied(m)["exclusions"].([]any)[0].(map[string]any)
			cut["stage"], cut["reason"] = "invented", "invented"
		}},
		{"unchanged", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var modified map[string]any
			if err := json.Unmarshal(marker, &modified); err != nil {
				t.Fatal(err)
			}
			if tc.edit != nil {
				tc.edit(modified)
			}
			encoded, err := canonical(modified)
			if err != nil {
				t.Fatal(err)
			}
			bundle := t.TempDir()
			for name, data := range map[string][]byte{"findings.json": findings, "scan-run.json": encoded} {
				if err := os.WriteFile(filepath.Join(bundle, name), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			result, err := Inspect(Request{Schema: Schema, Mode: "inspect", BundleDir: bundle})
			if (err != nil) != (tc.edit != nil) {
				t.Fatalf("rejection mismatch: %v", err)
			}
			if err != nil && len(result.Items) != 0 {
				t.Fatal("rejected pair exposed partial items")
			}
			if tc.edit != nil {
				var m manifest
				if err := json.Unmarshal(encoded, &m); err != nil {
					t.Fatal(err)
				}
				bind := Request{Schema: Schema, Mode: "bind", BundleDir: bundle,
					Repository: t.TempDir(), RunID: "fixture", RepositoryID: str(m.Target.RepositoryID),
					Revision: str(m.Target.Revision), Tree: str(m.Target.Tree), ScopeSHA256: m.Scope.Digest,
					ManifestSHA256: digest(encoded), FindingsSHA256: digest(findings), ScannerSHA256: str(m.Producer.Binary),
					InputsSHA256: m.Target.InputsSHA256, ObjectiveSHA256: digest([]byte("complete fixture objective")),
					ExpectedScope: &m.Scope.Applied}
				result, err := Inspect(bind)
				if err == nil || len(result.Items) != 0 {
					t.Fatalf("repinned invalid bundle yielded %d items and error %v", len(result.Items), err)
				}
			}
		})
	}
}

// Rebuild the table from the coverage branch of the public v1 schema.
// Follow local $refs, flatten primitive alternatives into one wire type,
// retain explicit null as ?, and retain every required key. Mark the earlier
// profiles' five profile-dependent sections nullable in the shared top-level shape;
// the profile validator checks when each section must be present as an object
// or null. Object field types and constraints outside shape remain public API.
func TestManifestShapeSchemaPin(t *testing.T) {
	const recorded = "05555708115f67540abd315d544e5e65249a4919e4661deecc66dc2a6a51f1cb"
	raw, err := os.ReadFile("../../../docs/scan/schema/zazzles.scan.run.v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if actual := digest(raw); actual != recorded {
		t.Fatalf("public manifest schema changed to %s; re-audit private shape table", actual)
	}
}

// TestRule5Corpus is 07.12 and 07.14 for the Agent: the rule 5 cases of the shared mutation
// corpus (scan/cli/testdata/registrations/mutations.json), which the scanner writes from the
// cards it computes, are read by the Agent's own rule: every settled operation on a card
// with its sources, and each forged, missing or miscounted card refused by the card index
// or the closed card members, never by the rescan message.
func TestRule5Corpus(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(registrationCaptureRoot, "mutations.json"))
	var corpus struct{ Valid, Invalid []registrationMutation }
	if err != nil || json.Unmarshal(raw, &corpus) != nil {
		t.Fatalf("registration corpus: %v", err)
	}
	rule5 := func(c registrationMutation) bool { return strings.HasPrefix(c.Name, "rule 5:") }
	valid, invalid := 0, 0
	for _, c := range corpus.Valid {
		if !rule5(c) {
			continue
		}
		valid++
		data := applyRegistrationMutation(t, c)
		if _, err := readCardReport(data); err != nil {
			t.Errorf("%s refused: %v", c.Name, err)
			continue
		}
		var r report
		if err := json.Unmarshal(data, &r); err != nil || r.SharedCode == nil || len(r.SharedCode.Cards) == 0 && !strings.Contains(c.Name, "settles nothing") {
			t.Fatalf("%s: %v", c.Name, err)
		}
		for _, card := range r.SharedCode.Cards {
			if !slices.Contains(card.CountSources, "roster") || len(card.EntriesBySource) != len(card.CountSources) {
				t.Errorf("%s: card %s names sources %v %v", c.Name, card.ID, card.CountSources, card.EntriesBySource)
			}
		}
	}
	for _, c := range corpus.Invalid {
		if !rule5(c) {
			continue
		}
		invalid++
		_, err := readCardReport(applyRegistrationMutation(t, c))
		if err == nil || c.Rescan || !strings.Contains(err.Error(), "card") && !strings.Contains(err.Error(), "place") &&
			!strings.Contains(err.Error(), "native findings member") && !strings.Contains(err.Error(), "null required member") {
			t.Errorf("%s: %v", c.Name, err)
		}
	}
	if valid < 4 || invalid < 12 {
		t.Fatalf("the corpus holds %d valid and %d invalid cases of rule 5", valid, invalid)
	}
}
