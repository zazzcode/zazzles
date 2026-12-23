package codescan

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/reportversion"
)

// cardCase is one case of the scanner's card corpus,
// scan/cli/testdata/shared-code-capture/rule3/cards/mutations.json, which
// the scanner's reader and the Agent's commands read too.
type cardCase struct {
	Name    string         `json:"name"`
	Capture string         `json:"capture"`
	Strip   bool           `json:"strip"`
	Set     map[string]any `json:"set"`
	Delete  []string       `json:"delete"`
	Budget  bool           `json:"budget"`
	Rescan  bool           `json:"rescan"`
}

var cardCaptureRoot = filepath.Join("..", "..", "..", "scan", "cli", "testdata", "shared-code-capture")

func readCardCorpus(t *testing.T) (valid, invalid []cardCase) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(cardCaptureRoot, "rule3", "cards", "mutations.json"))
	var corpus struct{ Valid, Invalid []cardCase }
	if err != nil || json.Unmarshal(raw, &corpus) != nil || len(corpus.Valid) == 0 || len(corpus.Invalid) == 0 {
		t.Fatalf("card corpus: %v", err)
	}
	return corpus.Valid, corpus.Invalid
}

// cardCapture reads a pinned capture by name: rule3/<name> or a frozen rule
// 1 capture.
func cardCapture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join(cardCaptureRoot, filepath.FromSlash(name), "findings.json")
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		if raw, err = os.ReadFile(path + ".gz"); err == nil {
			var r *gzip.Reader
			if r, err = gzip.NewReader(bytes.NewReader(raw)); err == nil {
				raw, err = io.ReadAll(r)
			}
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// applyCardCase returns the report bytes of one case.
func applyCardCase(t *testing.T, c cardCase) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(cardCapture(t, c.Capture), &doc); err != nil {
		t.Fatal(err)
	}
	if c.Strip {
		delete(doc, "shared_code")
	} else {
		s := doc["shared_code"].(map[string]any)
		for _, key := range c.Delete {
			delete(s, key)
		}
		for key, value := range c.Set {
			s[key] = value
		}
		if c.Budget {
			card := s["cards"].([]any)[0].(map[string]any)
			ids := make([]any, 1_000_001)
			for n := range ids {
				ids[n] = card["place_ids"].([]any)[0]
			}
			card["place_ids"] = ids
		}
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func readCardReport(raw []byte) (reportIndex, error) {
	r, err := decodeReport(raw, new(budget))
	if err != nil {
		return reportIndex{}, err
	}
	return index(r)
}

// TestCardMutationCorpus is the Agent's half of the card corpus: each valid
// case is read and each invalid one refused, as the scanner's reader does,
// with an error that holds no source text. Only a case marked rescan, a
// report of another rule, gets the rescan message: every other invalid case
// is malformed.
func TestCardMutationCorpus(t *testing.T) {
	t.Parallel()
	valid, invalid := readCardCorpus(t)
	for _, c := range valid {
		if _, err := readCardReport(applyCardCase(t, c)); err != nil {
			t.Errorf("%s refused: %v", c.Name, err)
		}
	}
	for _, c := range invalid {
		_, err := readCardReport(applyCardCase(t, c))
		switch {
		case err == nil:
			t.Errorf("%s accepted", c.Name)
		case strings.Contains(err.Error(), "$_") || strings.Contains(err.Error(), "lookup"):
			t.Errorf("%s: error holds source text: %v", c.Name, err)
		case reportversion.IsRescan(err) != c.Rescan:
			t.Errorf("%s: rescan message %v, want %v: %v", c.Name, !c.Rescan, c.Rescan, err)
		case testing.Verbose():
			t.Logf("%s: %v", c.Name, err)
		}
	}
}

// TestCardRoundTrip reads the cards capture: every eligible place has one
// home, the lookup lines one function card, the quiet line its own card,
// the top-level line a card without a function, and the footer an included
// page.
func TestCardRoundTrip(t *testing.T) {
	i, err := readCardReport(cardCapture(t, "rule3/cards"))
	if err != nil {
		t.Fatal(err)
	}
	r, _ := decodeReport(cardCapture(t, "rule3/cards"), new(budget))
	file := map[string]string{}
	for _, p := range r.SharedCode.Places {
		file[p.ID] = p.Location.File
	}
	cards := map[string][]string{}
	for place, card := range i.cards.cardByPlace {
		cards[card] = append(cards[card], file[place])
	}
	shape := map[string]int{}
	for _, files := range cards {
		shape[strings.Join(files, ",")]++
	}
	if len(cards) != 3 || shape["lib/store.php,lib/store.php"] != 1 || shape["lib/count.php"] != 1 || shape["lib/banner.php"] != 1 {
		t.Fatalf("cards: %v", shape)
	}
	if len(i.cards.pageByPlace) != 1 {
		t.Fatalf("included pages: %v", i.cards.pageByPlace)
	}
	for place := range i.cards.pageByPlace {
		if file[place] != "lib/footer.php" {
			t.Fatalf("included page at %s", file[place])
		}
	}
	// A report of another rule is not read: no card is derived from it.
	other := editSharedCode(t, cardCapture(t, "rule3/cards"), func(r map[string]any) { r["shared_code"].(map[string]any)["version"] = 1.0 })
	if i, err := readCardReport(other); err == nil || !strings.Contains(err.Error(), "saved under rule 1") || i.cards.cardByPlace != nil {
		t.Fatalf("rule 1: %v %v", err, i.cards)
	}
}

// TestCardUnitPage is 07.15 for the function of an included page in the Agent's reader: the
// two entries of the page put it on no card, also when one operation inside is reached by
// one of them, and a third entry behind the function puts all of it on its card.
func TestCardUnitPage(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("ab", 32)
	op := func(start int, entries ...string) *sharedOperation {
		o := &sharedOperation{file: "inc/lib.php", startByte: start, endByte: start + 10, function: "fn-inc", uses: entries, entries: map[string]bool{}, digests: map[string]bool{sha: true},
			first: scanUse{Sink: evidence{SHA256: sha, Span: span{File: "inc/lib.php", StartLine: start, EndLine: start, StartByte: start, EndByte: start + 10}}}}
		for _, e := range entries {
			o.entries[e] = true
		}
		return o
	}
	pages := pageEvidence{
		mapped: map[string][]evidence{"direct": {{SHA256: sha, Span: span{File: "inc/lib.php", StartLine: 1, EndLine: 90, StartByte: 0, EndByte: 500}}}},
		files:  map[string]string{"page": "page.php", "direct": "inc/lib.php"},
		pages:  map[string]bool{"page": true, "direct": true},
	}
	for _, tc := range []struct {
		name string
		ops  []*sharedOperation
		page bool
	}{
		{"both entries, and one alone", []*sharedOperation{op(100, "direct", "page"), op(200, "page")}, true},
		{"a third entry behind the function", []*sharedOperation{op(100, "direct", "page"), op(200, "page"), op(300, "other")}, false},
	} {
		ops := map[sharedOperationKey]*sharedOperation{}
		var order []sharedOperationKey
		for _, o := range tc.ops {
			k := sharedOperationKey{o.file, o.startByte, o.endByte}
			ops[k], order = o, append(order, k)
		}
		units := cardUnits(ops, order, map[string]bool{"fn-inc": true},
			&registrationContext{blocks: savedBlocks{rows: map[string]savedEnclosingFunction{"fn-inc": {ID: "fn-inc", Name: "render"}}}})
		if len(units) != 1 || len(units[0].ops) != len(tc.ops) || !units[0].eligible() {
			t.Fatalf("%s: units %+v", tc.name, units)
		}
		owner, direct, ok := pages.owns(units[0])
		if ok != tc.page || ok && (owner != "page" || direct != "direct") {
			t.Errorf("%s: owner %q direct %q, %v", tc.name, owner, direct, ok)
		}
	}
}

// TestBlockHandler is rule (a) of the block (07 section 4) on the Agent: a callable of a route
// that starts inside the callback and ends with it is the callback or its body. One that only
// ends at the same byte is another function, and the callback stays part of the one around it.
func TestBlockHandler(t *testing.T) {
	t.Parallel()
	sha, outer := strings.Repeat("ab", 32), "fn-outer"
	at := func(start, end int) span {
		return span{File: "a.js", StartLine: 1, EndLine: 9, StartByte: start, EndByte: end}
	}
	for start, want := range map[int]string{300: "fn-callback", 320: "fn-callback", 200: outer} {
		r := report{
			Functions: []savedEnclosingFunction{{ID: outer, Name: "audit", Span: at(0, 900), SHA256: sha},
				{ID: "fn-callback", Name: "function (no name) (a.js:3)", Span: at(300, 500), SHA256: sha, ParentID: &outer}},
			Entries:   []entry{{ID: "route", Kind: "http"}},
			Callables: []callable{{ID: "handler", Definition: evidence{Span: at(start, 500), SHA256: sha}}},
			Dispatch:  []dispatch{{EntryID: "route", CallableID: "handler"}},
		}
		if got := newSavedBlocks(r, nil).block("fn-callback"); got != want {
			t.Errorf("a handler from byte %d: the callback is in the block of %s, want %s", start, got, want)
		}
	}
}

// TestBehindOperationRuns is the rule of who gets the entries of a registration (07 section 4)
// on the Agent's side, for the cases that need no capture: the entries stand behind the
// function that the rows name in runs, with a callback of it, and behind a helper that its
// function entry reaches; not behind the function around it or one inside it that is its own.
func TestBehindOperationRuns(t *testing.T) {
	t.Parallel()
	at := func(start, end int) span {
		return span{File: "a.js", StartLine: 1, EndLine: 9, StartByte: start, EndByte: end}
	}
	factory, returned := "fn-factory", "fn-returned"
	rows := map[string]savedEnclosingFunction{
		factory:       {ID: factory, Name: "limiter", Span: at(0, 900)},
		"fn-handler":  {ID: "fn-handler", Name: "function (no name) (a.js:2)", Span: at(100, 200), ParentID: &factory},
		returned:      {ID: returned, Name: "function returned by limiter", Span: at(300, 800), ParentID: &factory, Returned: true},
		"fn-callback": {ID: "fn-callback", Name: "function (no name) (a.js:4)", Span: at(310, 350), ParentID: &returned},
		"fn-further":  {ID: "fn-further", Name: "function returned by limiter", Span: at(400, 700), ParentID: &returned, Returned: true},
	}
	c := &registrationContext{byEntry: map[string]string{"f-started": returned},
		running: map[string]entriesBehind{returned: {ties: map[string]bool{"r1": true, "r2": true}}},
		blocks:  savedBlocks{rows: rows, alone: map[string]bool{"fn-handler": true}, ofEntry: map[string]string{"f-callback": "fn-callback", "f-factory": factory}}}
	for id, want := range map[string]int{factory: 0, "fn-handler": 0, returned: 2, "fn-callback": 2, "fn-further": 0} {
		if ties, _ := c.behindOperation(id, nil); len(ties) != want {
			t.Errorf("%s: %d routes, want %d", id, len(ties), want)
		}
	}
	for entry, want := range map[string]int{"f-started": 2, "f-callback": 2, "f-factory": 0} {
		if ties, _ := c.behindOperation("", []string{entry}); len(ties) != want {
			t.Errorf("a helper that %s reaches: %d routes, want %d", entry, len(ties), want)
		}
	}
	if ties, _ := c.behindOperation("fn-further", []string{"f-started"}); len(ties) != 0 {
		t.Errorf("a function that the one that runs returns, reached by its entry: %d routes, want 0", len(ties))
	}
}
