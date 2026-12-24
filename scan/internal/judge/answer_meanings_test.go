package judge

import (
	"encoding/json"
	"maps"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// TestAnswerMeaningsMatchRequests holds the answer-meaning catalog to the
// requests the scanner sends: over every fixture record and the built records
// of the strategy coverage test, each sent question's name, choices and
// descriptions equal the catalog's definition for the request's version.
// Every catalog question is sent at least once. A question sent with other
// text than its definition is marked general form, and every general-form
// question is seen so.
func TestAnswerMeaningsMatchRequests(t *testing.T) {
	defs, err := analysispacks.QuestionDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := analysispacks.AnswerMeanings()
	if err != nil {
		t.Fatal(err)
	}
	var uses []analysis.CandidateUse
	for _, root := range strategyFixtureRoots(t) {
		r, err := pipeline.Analyze(root, "")
		if err != nil {
			t.Fatalf("%s: %v", root, err)
		}
		uses = append(uses, r.Uses...)
	}
	uses = append(uses, selectedHelperUses(t)...)
	uses = append(uses, openExample(t))
	c, err := New("openai", "fixture-model", "synthetic-test-key")
	if err != nil {
		t.Fatal(err)
	}
	sent, varied := map[string]bool{}, map[string]bool{}
	requests := 0
	for _, u := range uses {
		if f := analysispacks.FamFamily(u.Kind); f == nil || f.ObservationOnly || analysis.StoredDocumentOnly(u) {
			continue
		}
		payload, err := c.payload(u)
		if err != nil {
			continue
		}
		var request struct {
			Questions []struct {
				Name         string              `json:"name"`
				Instructions string              `json:"instructions"`
				Choices      []map[string]string `json:"choices"`
			} `json:"questions"`
		}
		if err := json.Unmarshal(payload, &request); err != nil {
			t.Fatal(err)
		}
		requests++
		version := protocolVersion(u)
		for _, q := range request.Questions {
			if strings.HasPrefix(q.Name, resolvePrefix) {
				continue
			}
			def, ok := defs[version][q.Name]
			if !ok {
				t.Fatalf("%s %s: sent but not in the catalog", version, q.Name)
			}
			key := version + " " + q.Name
			sent[key] = true
			if !slices.EqualFunc(q.Choices, def.Choices, maps.Equal[map[string]string]) {
				t.Errorf("%s: sent choices %v differ from the catalog's %v", key, q.Choices, def.Choices)
			}
			if q.Instructions != def.Instructions {
				varied[key] = true
				if !catalog[version][q.Name].GeneralForm {
					t.Errorf("%s: sent with record-specific text but not marked general form", key)
				}
			}
		}
	}
	var missing, unseen []string
	for version, questions := range defs {
		for question := range questions {
			key := version + " " + question
			if !sent[key] {
				missing = append(missing, key)
			}
			if catalog[version][question].GeneralForm && !varied[key] {
				unseen = append(unseen, key)
			}
		}
	}
	sort.Strings(missing)
	sort.Strings(unseen)
	if len(missing) > 0 {
		t.Errorf("catalog questions never sent: %v", missing)
	}
	if len(unseen) > 0 {
		t.Errorf("general-form questions never sent with record-specific text: %v", unseen)
	}
	t.Logf("%d requests, %d questions sent, %d with record-specific text", requests, len(sent), len(varied))
}

// selectedHelperUses are the built records of the strategy coverage test
// with their components selected, so that a request can be built for the
// protocols chosen per record that no fixture reaches. A record whose
// selection fails is kept as built: the operation protocols need none.
func selectedHelperUses(t *testing.T) []analysis.CandidateUse {
	t.Helper()
	var out []analysis.CandidateUse
	for _, u := range strategyHelperUses(t) {
		if u.EntryFacts != nil && u.EntryFacts.Kind == "" {
			entry := *u.EntryFacts
			entry.Kind = "http"
			u.EntryFacts = &entry
		}
		if selection, err := analysispacks.Select(u); err == nil {
			u.Components = selection
		}
		out = append(out, u)
	}
	return out
}
