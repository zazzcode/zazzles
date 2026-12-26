package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

// functionCards gives the capture of one card per function and the index of the card of each
// function in it, by name.
func functionCards(t *testing.T) (*analysis.AnalysisReport, map[string]int) {
	t.Helper()
	r, err := analysis.ReadSaved(registrationCaptureBytes(t, "functions"))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, f := range r.Functions {
		names[f.ID] = f.Name
	}
	cards := map[string]int{}
	for i, c := range r.SharedCode.Cards {
		cards[names[c.FunctionID]] = i
	}
	return r, cards
}

// TestRule5FunctionCards checks that the scan of the fixture readers/functions gives
// a card to the one function that two routes reach, with both of its operations, and none to
// the registered functions, their helper, the method or the returned function: their problems
// stay at their own function entries, as that of a function that one route reaches does. The
// key of a problem that one entry reaches is the same on a card and at its entry.
func TestRule5FunctionCards(t *testing.T) {
	r, at := functionCards(t)
	places := map[string]analysis.SharedPlace{}
	for _, p := range r.SharedCode.Places {
		places[p.ID] = p
	}
	lookup, ok := at["lookup"]
	if !ok || len(at) != 1 || len(r.SharedCode.Cards) != 1 {
		t.Fatalf("cards of %v, want one of lookup", at)
	}
	var lines []int
	for _, id := range r.SharedCode.Cards[lookup].PlaceIDs {
		lines = append(lines, places[id].Location.StartLine)
		if len(places[id].Entries) != 1 {
			t.Errorf("a place of lookup with %d entries, want each line reached by one", len(places[id].Entries))
		}
	}
	if slices.Sort(lines); !slices.Equal(lines, []int{6, 7}) {
		t.Errorf("lookup: lines %v", lines)
	}
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	for i, home := range h.Of {
		u, p := r.Uses[h.Use[i]], h.Problems[h.ProblemOf[i]]
		if lookup := u.Sink.Span.File == "store.py" && u.Sink.Span.StartLine < 10; !lookup && home != (analysis.Home{Kind: analysis.HomeEntry, ID: u.EntryID}) || lookup && home.Kind != analysis.HomeCard {
			t.Errorf("%s:%d is at %v", u.Sink.Span.File, u.Sink.Span.StartLine, home)
		}
		if key := analysis.ProblemKey(p.File, p.StartByte, p.EndByte, p.Type, u.EntryID); p.Key != key || len(p.Callers) != 1 {
			t.Errorf("%s:%d: key %s, want the key at its entry %s", p.File, p.StartLine, p.Key, key)
		}
	}
}

// inlineCard is a card: its function by its label, the lines of its operations and the number
// of distinct entries that reach them.
type inlineCard struct {
	function string
	lines    []int
	entries  int
}

func sameCard(a, b inlineCard) bool {
	return a.function == b.function && slices.Equal(a.lines, b.lines) && a.entries == b.entries
}

// inlineCards gives the capture of functions written in the call and its cards in the order
// of their functions in the source.
func inlineCards(t *testing.T) (*analysis.AnalysisReport, []inlineCard) {
	t.Helper()
	return captureCards(t, "inline")
}

// captureCards is inlineCards for any capture.
func captureCards(t *testing.T, capture string) (*analysis.AnalysisReport, []inlineCard) {
	t.Helper()
	r, err := analysis.ReadSaved(registrationCaptureBytes(t, capture))
	if err != nil {
		t.Fatal(err)
	}
	rows, places := map[string]analysis.EnclosingFunction{}, map[string]analysis.SharedPlace{}
	for _, f := range r.Functions {
		rows[f.ID] = f
	}
	for _, p := range r.SharedCode.Places {
		places[p.ID] = p
	}
	saved := slices.Clone(r.SharedCode.Cards)
	slices.SortFunc(saved, func(a, b analysis.SharedCard) int {
		return compareRegistrationSpans(rows[a.FunctionID].Span, rows[b.FunctionID].Span)
	})
	var out []inlineCard
	for _, c := range saved {
		card, entries := inlineCard{function: rows[c.FunctionID].Name}, map[string]bool{}
		for _, id := range c.PlaceIDs {
			card.lines = append(card.lines, places[id].Location.StartLine)
			for _, e := range places[id].Entries {
				entries[e.EntryID] = true
			}
		}
		card.entries = len(entries)
		slices.Sort(card.lines)
		out = append(out, card)
	}
	return r, out
}

// TestRule5InlineFunctionCards checks functions without a name, written in the call that
// registers them: in JavaScript, TypeScript, Python and PHP the two
// operations of one such function name its one row, and two functions on one line have a row
// each under one label. The one that two routes reach has a card with both operations; the
// problems of the others stay at their function's own entry, which has the same label. Each
// problem of one entry has the key of that entry.
func TestRule5InlineFunctionCards(t *testing.T) {
	r, got := inlineCards(t)
	want := []inlineCard{{"function (no name) (site/index.php:6)", []int{7, 8}, 2}}
	if !slices.EqualFunc(got, want, sameCard) {
		t.Fatalf("cards %v, want %v", got, want)
	}
	entries := map[string]analysis.EntryPoint{}
	for _, e := range r.Entries {
		entries[e.ID] = e
	}
	rows := map[string]analysis.EnclosingFunction{}
	for _, f := range r.Functions {
		rows[f.ID] = f
		// Only the function around the Python one has a name.
		if !analysis.UnnamedFunction(f.Name) && f.Name != "install" {
			t.Errorf("row %s: the operations are inside functions without a name", f.Name)
		}
	}
	for _, u := range r.Uses {
		if e := entries[u.EntryID]; e.Kind == analysis.FunctionEntryKind && rows[u.FunctionID].Name != e.Name {
			t.Errorf("%s:%d: function %q, its entry is %q", u.Sink.Span.File, u.Sink.Span.StartLine, rows[u.FunctionID].Name, e.Name)
		}
	}
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	stay := map[string]int{}
	for i, home := range h.Of {
		if home.Kind == analysis.HomeEntry {
			if entries[home.ID].Kind != "function" {
				continue
			}
			stay[entries[home.ID].Name+" "+r.Uses[h.Use[i]].FunctionID]++
		}
	}
	apart := map[string][]int{}
	for at, n := range stay {
		name, _, _ := strings.Cut(at, " fn:v1:")
		apart[name] = append(apart[name], n)
	}
	if !maps.EqualFunc(apart, map[string][]int{"function (no name) (api/app.py:16)": {2}, "function (no name) (node/server.js:5)": {2},
		"function (no name) (node/server.js:12)": {1, 1}, "function (no name) (web/server.ts:6)": {2}}, slices.Equal) {
		t.Errorf("problems at the entry of each function: %v", apart)
	}
	for _, p := range h.Problems {
		if len(p.Callers) == 1 && p.Key != analysis.ProblemKey(p.File, p.StartByte, p.EndByte, p.Type, p.Callers[0].EntryID) {
			t.Errorf("%s:%d: key %s is not the key at its entry", p.File, p.StartLine, p.Key)
		}
	}
	// The page and the text print the label as the entry does, without the parentheses of a call.
	var page, text bytes.Buffer
	p, err := reportpkg.PrepareSaved(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := reportpkg.HTMLPrepared(&page, p, nil); err != nil {
		t.Fatal(err)
	}
	reportpkg.TextPrepared(&text, p)
	if !strings.Contains(page.String(), `<span class="source">Registered function</span><span class="signature">function (no name) (site/index.php:6)<`) ||
		!strings.Contains(text.String(), `place Registered function "function (no name) (site/index.php:6)" card=`) ||
		strings.Contains(page.String()+text.String(), ":6)()") {
		t.Error("the page or the text does not print the label of a function without a name")
	}
}

// TestRule5HandedOver checks that no registration
// gives an entry to a card. In the fixture readers/handed the lines of routes and of an object
// hand over functions, the results of calls, marks and classes. The three cards are those of
// functions that traces of two entries reach; every other problem is at the entry that reaches
// it, which for a function that no route's trace reaches is the function's own entry.
func TestRule5HandedOver(t *testing.T) {
	r, cards := captureCards(t, "handed")
	if want := []inlineCard{
		{"function (no name) (app.py:18)", []int{18}, 2},
		{"make", []int{36, 36}, 2},
		{"function returned by limiter", []int{10}, 3},
	}; !slices.EqualFunc(cards, want, sameCard) {
		t.Errorf("cards %+v, want %+v", cards, want)
	}
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	kinds, onCard := map[string]string{}, map[string]bool{"app.py:18": true, "node/server.js:36": true, "site/index.php:10": true}
	for _, e := range r.Entries {
		kinds[e.ID] = e.Kind
	}
	at := map[string]string{}
	for i, home := range h.Of {
		u := r.Uses[h.Use[i]]
		line := fmt.Sprintf("%s:%d", u.Sink.Span.File, u.Sink.Span.StartLine)
		if at[line] = kinds[u.EntryID]; onCard[line] != (home.Kind == analysis.HomeCard) || !onCard[line] && home.ID != u.EntryID {
			t.Errorf("%s of the entry %s is at %v", line, u.EntryID, home)
		}
	}
	for name, tc := range map[string]struct{ line, kind string }{
		"a middleware": {"rules.py:10", "function"},
		"code that runs once, its result handed over":       {"rules.py:16", "function"},
		"a helper of the function that a call returns":      {"rules.py:30", "function"},
		"a decorator, its own code":                         {"rules.py:36", "function"},
		"a decorator, the function that it returns":         {"rules.py:39", "function"},
		"one of two returned functions":                     {"rules.py:64", "function"},
		"a method of a class that is handed over":           {"rules.py:71", "function"},
		"handed over, and returns a function beside it":     {"rules.py:102", "function"},
		"handed over, and returns a list of functions":      {"rules.py:107", "function"},
		"given to a function that drops it, in a call":      {"rules.py:133", "function"},
		"given to a function that drops it, in a mark":      {"rules.py:137", "function"},
		"given to a function that drops it, by a new name":  {"rules.py:141", "function"},
		"a mark that runs once, called by one other route":  {"rules.py:149", "http"},
		"a JavaScript call whose result a route hands over": {"node/server.js:9", "function"},
	} {
		if at[tc.line] != tc.kind {
			t.Errorf("%s: %s is shown at an entry of the kind %q, want %q", name, tc.line, at[tc.line], tc.kind)
		}
	}
}

// TestRule5BlockCards checks that the scan of the fixture readers/blocks gives one
// card for a function with everything inside its callbacks, in JavaScript, TypeScript, Python
// and PHP: a middleware, a shared helper and a class method. A function that only a registration gives routes has none,
// and its problems stay at its own entry: a returned function, a method that is handed over
// alone or by its class, each of two functions that one setup function hands over,
// and a middleware whose only problems are in the callbacks of a driver.
func TestRule5BlockCards(t *testing.T) {
	r, got := captureCards(t, "blocks")
	want := []inlineCard{
		{"audit", []int{7, 8}, 2},
		{"audit", []int{11, 12}, 2},
		{"Session.open", []int{42, 43, 44}, 2},
		{"audit", []int{8, 9}, 2},
		{"archive", []int{6, 7}, 3},
		// Its own lambda and itself reach one problem together: it has one card, as any
		// problem that several entries reach, since it has no one entry to stay at.
		{"rebuild", []int{12}, 2},
		{"audit", []int{8, 9, 11}, 2},
	}
	if !slices.EqualFunc(got, want, sameCard) {
		t.Fatalf("cards %v, want %v", got, want)
	}
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	// Each weakness on a card is a problem of its own, and the rest stays at its entry.
	stay := map[string]bool{}
	for i, home := range h.Of {
		u := r.Uses[h.Use[i]]
		if home.Kind == analysis.HomeEntry {
			stay[fmt.Sprintf("%s:%d", u.Sink.Span.File, u.Sink.Span.StartLine)] = true
		}
	}
	if !maps.Equal(stay, map[string]bool{"guard.py:14": true, "guard.py:15": true, "guard.py:18": true, "guard.py:26": true, "guard.py:31": true, "node/relay.js:8": true, "node/relay.js:9": true,
		"node/relay.js:17": true, "node/relay.js:18": true, "node/server.js:23": true, "node/server.js:24": true, "node/server.js:32": true, "node/server.js:33": true, "node/server.js:38": true,
		"node/server.js:53": true, "node/server.js:54": true}) {
		t.Errorf("at their entries: %v", stay)
	}
	raw, err := json.Marshal(reportpkg.SARIF(r))
	if err != nil {
		t.Fatal(err)
	}
	var sarif struct {
		Runs []struct {
			Results []struct {
				PartialFingerprints map[string]string
				Properties          map[string]any
			}
		}
	}
	if err := json.Unmarshal(raw, &sarif); err != nil {
		t.Fatal(err)
	}
	cardOf := map[string][]any{}
	for _, result := range sarif.Runs[0].Results {
		key := result.PartialFingerprints["zazzlesProblem/v1"]
		cardOf[key] = append(cardOf[key], result.Properties["scan.cardId"])
	}
	for _, c := range h.Cards {
		if places := len(c.Operations); len(c.Problems) != places {
			t.Errorf("%s: %d problems at %d places", c.FunctionName, len(c.Problems), places)
		}
		for _, p := range c.Problems {
			if got := cardOf[h.Problems[p].Key]; len(got) != 1 || got[0] != c.ID {
				t.Errorf("%s line %d: SARIF results on cards %v, want one on %s", c.FunctionName, h.Problems[p].StartLine, got, c.ID)
			}
		}
	}
}

// TestRule5BlockRepair repairs one of the two weaknesses of the JavaScript audit, the command
// in the callback, then the other, the query: the open one keeps its key and its status on the
// card, and the closed one is gone. Two routes reach both, so no entry is in their keys; the
// key of a problem that one entry reaches names that entry, whose ID follows its file.
func TestRule5BlockRepair(t *testing.T) {
	problems := func(edit func(string) string) map[int]string {
		dir := t.TempDir()
		copyTree(t, filepath.Join("testdata", "registrations", "readers", "blocks"), filepath.Join(dir, "blocks"))
		file := filepath.Join(dir, "blocks", "node", "server.js")
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		changed := edit(string(raw))
		if err := os.WriteFile(file, []byte(changed), 0o644); err != nil {
			t.Fatal(err)
		}
		wd, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		r, err := analysis.ReadSaved(scanRegistrationFixture(t, dir, "blocks"))
		if err != nil {
			t.Fatal(err)
		}
		t.Chdir(wd)
		h, err := analysis.BuildHomes(r)
		if err != nil {
			t.Fatal(err)
		}
		out := map[int]string{}
		for _, c := range h.Cards {
			if c.FunctionName != "audit" || h.Problems[c.Problems[0]].File != "node/server.js" {
				continue
			}
			for _, p := range c.Problems {
				out[h.Problems[p].StartLine] = h.Problems[p].Key + " " + h.Problems[p].Worst.Key()
			}
		}
		return out
	}
	// Each repair keeps the length of its line, so that the other line stays where it is.
	const own, inside = `"SELECT id FROM users WHERE name = '" + req.query.user + "'"`, `"logger " + req.query.user`
	safe := func(line string) func(string) string {
		return func(s string) string {
			if strings.Count(s, line) != 1 {
				t.Fatalf("the fixture has no single %s", line)
			}
			return strings.Replace(s, line, `"`+strings.Repeat("x", len(line)-2)+`"`, 1)
		}
	}
	both := problems(func(s string) string { return s })
	if len(both) != 2 || both[11] == "" || both[12] == "" || both[11] == both[12] {
		t.Fatalf("problems of audit: %v", both)
	}
	if got := problems(safe(inside)); got[11] != both[11] || got[12] != "" {
		t.Errorf("after the repair in the callback: %v, want line 11 of %v", got, both)
	}
	if got := problems(safe(own)); got[12] != both[12] || got[11] != "" {
		t.Errorf("after the repair outside the callback: %v, want line 12 of %v", got, both)
	}
}
