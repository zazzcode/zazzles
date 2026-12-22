package codescan

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

// viewCorpusCase is one case of the scanner's view corpus,
// scan/cli/testdata/registrations/view.json: a capture with edits under shared_code, the
// registration_context rows that the scanner's view gives for it with the use IDs inside each
// definition, and the smallest definition that holds each use's sink.
type viewCorpusCase struct {
	Name    string `json:"name"`
	Capture string `json:"capture"`
	Edits   []struct {
		Op    string          `json:"op"`
		Path  []any           `json:"path"`
		Value json.RawMessage `json:"value"`
	} `json:"edits"`
	Definitions []struct {
		Row     json.RawMessage `json:"row"`
		Records []string        `json:"records"`
	} `json:"definitions"`
	In map[string]string `json:"registered_in"`
}

// contextOf gives the rows of the context of a report as the corpus writes them.
func contextOf(t *testing.T, r report) ([][]byte, [][]string, map[string]string) {
	t.Helper()
	c := buildRegistrationContext(r)
	var rows [][]byte
	var records [][]string
	for n := range c.definitions {
		raw, err := json.Marshal(c.definitions[n].row())
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, raw)
		records = append(records, c.definitions[n].records)
	}
	in := map[string]string{}
	for use, n := range c.in {
		in[use] = c.definitions[n].id
	}
	return rows, records, in
}

// shuffleContext reorders every list that the context reads.
func shuffleContext(r *report, seed uint64) {
	rng := rand.New(rand.NewPCG(seed, seed+7))
	rng.Shuffle(len(r.Entries), func(i, j int) { r.Entries[i], r.Entries[j] = r.Entries[j], r.Entries[i] })
	rng.Shuffle(len(r.Uses), func(i, j int) { r.Uses[i], r.Uses[j] = r.Uses[j], r.Uses[i] })
	rng.Shuffle(len(r.Findings), func(i, j int) { r.Findings[i], r.Findings[j] = r.Findings[j], r.Findings[i] })
	rng.Shuffle(len(r.Files), func(i, j int) { r.Files[i], r.Files[j] = r.Files[j], r.Files[i] })
	if s := r.SharedCode; s != nil {
		rng.Shuffle(len(s.Registrations), func(i, j int) { s.Registrations[i], s.Registrations[j] = s.Registrations[j], s.Registrations[i] })
		rng.Shuffle(len(s.Objects), func(i, j int) { s.Objects[i], s.Objects[j] = s.Objects[j], s.Objects[i] })
		for k := range s.Objects {
			o := &s.Objects[k]
			rng.Shuffle(len(o.EntryIDs), func(i, j int) { o.EntryIDs[i], o.EntryIDs[j] = o.EntryIDs[j], o.EntryIDs[i] })
			rng.Shuffle(len(o.HandedTo), func(i, j int) { o.HandedTo[i], o.HandedTo[j] = o.HandedTo[j], o.HandedTo[i] })
		}
	}
}

// TestRegistrationContextCorpus is 07.5 and 07.14 for the Agent: on every case of the
// scanner's view corpus, the Agent's own registration context gives the scanner's rows,
// records and smallest definitions, also on shuffled input: the same entries behind each
// definition by source, the same members of each saved group and the same counts.
func TestRegistrationContextCorpus(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(registrationCaptureRoot, "view.json"))
	if err != nil {
		t.Fatal(err)
	}
	var corpus struct {
		Cases []viewCorpusCase `json:"cases"`
	}
	if err := json.Unmarshal(raw, &corpus); err != nil {
		t.Fatal(err)
	}
	if len(corpus.Cases) < 10 {
		t.Fatalf("the view corpus has %d cases", len(corpus.Cases))
	}
	for _, c := range corpus.Cases {
		m := registrationMutation{Name: c.Name, Capture: c.Capture}
		for _, e := range c.Edits {
			m.Edits = append(m.Edits, struct {
				Op    string          `json:"op"`
				Path  []any           `json:"path"`
				Value json.RawMessage `json:"value"`
			}(e))
		}
		data := applyRegistrationMutation(t, m)
		for seed := range uint64(4) {
			var r report
			if err := json.Unmarshal(data, &r); err != nil {
				t.Fatalf("%s: %v", c.Name, err)
			}
			if seed > 0 {
				shuffleContext(&r, seed)
			}
			rows, records, in := contextOf(t, r)
			if len(rows) != len(c.Definitions) {
				t.Fatalf("%s (seed %d): %d definitions, the scanner %d", c.Name, seed, len(rows), len(c.Definitions))
			}
			for n, d := range c.Definitions {
				var want bytes.Buffer
				if err := json.Compact(&want, d.Row); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(rows[n], want.Bytes()) {
					t.Errorf("%s (seed %d), definition %d:\n got %s\nwant %s", c.Name, seed, n, rows[n], want.Bytes())
				}
				if got, _ := json.Marshal(records[n]); string(got) != mustJSON(t, d.Records) {
					t.Errorf("%s (seed %d), definition %d: records %s, the scanner %s", c.Name, seed, n, got, mustJSON(t, d.Records))
				}
			}
			if mustJSON(t, in) != mustJSON(t, c.In) {
				t.Errorf("%s (seed %d): smallest definitions %v, the scanner %v", c.Name, seed, in, c.In)
			}
		}
	}
}
