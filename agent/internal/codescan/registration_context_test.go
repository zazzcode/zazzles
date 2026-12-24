package codescan

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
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
		Row       json.RawMessage `json:"row"`
		Records   []string        `json:"records"`
		Registers bool            `json:"registers"`
	} `json:"definitions"`
	In      map[string]string `json:"registered_in"`
	Objects []viewObject      `json:"objects"`
}

// viewObject is an object of the corpus with its counts on the page.
type viewObject struct {
	ID        string `json:"id"`
	Entries   int    `json:"entries"`
	Functions int    `json:"functions"`
}

// contextOf gives the rows of the context of a report as the corpus writes them.
func contextOf(t *testing.T, r report) ([][]byte, *registrationContext, map[string]string) {
	t.Helper()
	c := buildRegistrationContext(r)
	var rows [][]byte
	for n := range c.definitions {
		d := &c.definitions[n]
		ids := []string{}
		for _, row := range d.rows {
			ids = append(ids, c.rows[row].id)
			if c.rows[row].def != n {
				t.Errorf("row %d names definition %d, not %d", row, c.rows[row].def, n)
			}
		}
		slices.Sort(ids)
		raw, err := json.Marshal(struct {
			ID              string         `json:"id"`
			Name            *string        `json:"name"`
			Path            string         `json:"path"`
			StartLine       int            `json:"start_line"`
			EndLine         int            `json:"end_line"`
			RegistrationIDs []string       `json:"registration_ids"`
			EntriesOwnLines int            `json:"entries_own_lines"`
			EntriesOnObject int            `json:"entries_on_object"`
			Outcomes        map[string]int `json:"outcomes"`
			Kinds           map[string]int `json:"kinds"`
		}{d.id, d.name, d.at.File, d.at.StartLine, d.at.EndLine, ids, len(d.own), len(d.onObject), d.outcomes, d.kinds})
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, raw)
	}
	in := map[string]string{}
	for use, n := range c.in {
		in[use] = c.definitions[n].id
	}
	return rows, c, in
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
// records and smallest definitions and the page's counts, also on shuffled input.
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
			rows, got, in := contextOf(t, r)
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
				if records := mustJSON(t, got.definitions[n].records); records != mustJSON(t, d.Records) || got.definitions[n].registers != d.Registers {
					t.Errorf("%s (seed %d), definition %d: records %s, registers %v, the scanner %s, %v", c.Name, seed, n, records,
						got.definitions[n].registers, mustJSON(t, d.Records), d.Registers)
				}
			}
			for _, o := range c.Objects {
				if got.functions[o.ID] != o.Functions {
					t.Errorf("%s (seed %d), object %s: %d functions, the page %d", c.Name, seed, o.ID, got.functions[o.ID], o.Functions)
				}
			}
			if mustJSON(t, in) != mustJSON(t, c.In) {
				t.Errorf("%s (seed %d): smallest definitions %v, the scanner %v", c.Name, seed, in, c.In)
			}
		}
	}
}
