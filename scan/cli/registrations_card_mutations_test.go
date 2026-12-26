package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// rule5Cases are the cases of rule 5: a placement of any kind leaves the places
// and cards of a report as they are, and a card holds the entries that reach its places. A
// card for a function that only a registration gives entries is refused.
func rule5Cases(t *testing.T, set func(any, ...any) registrationEdit) (valid, invalid []registrationMutation) {
	t.Helper()
	py, err := analysis.ReadSaved(registrationCaptureBytes(t, "py"))
	if err != nil {
		t.Fatal(err)
	}
	row := func(name string) int {
		n := slices.IndexFunc(py.SharedCode.Registrations, func(g analysis.Registration) bool { return g.Name != nil && *g.Name == name })
		if n < 0 {
			t.Fatalf("the Python capture lacks the row of %s", name)
		}
		return n
	}
	model := func(runs, reach string, group map[string]any) map[string]any {
		return map[string]any{"source": "model", "runs": runs, "reach": reach, "group": group, "order": nil}
	}
	placed := func(name string, value map[string]any) registrationEdit {
		return set(value, "registrations", row(name), "placement")
	}
	group := func(by string, path any) map[string]any {
		return map[string]any{"by": by, "object_id": nil, "path": path, "kind": "http"}
	}
	py5 := func(name string, edits ...registrationEdit) registrationMutation {
		return registrationMutation{Name: "rule 5: " + name, Capture: "py", Edits: edits}
	}
	audit := placed("audit_request", model("before_the_handler", "these_entries", nil))
	valid = []registrationMutation{
		py5("a model answer before these entries gives no card", audit),
		py5("a model answer for the folder group of the scan root gives no card", placed("rate_limit", model("after_the_handler", "group", group("folder", ".")))),
		py5("model answers for two functions give no card", audit, placed("rate_limit", model("before_the_handler", "group", group("object", nil)))),
		py5("a model answer called inside the handlers gives no card", placed("audit_request", model("called_inside_handlers", "these_entries", nil))),
		py5("a model answer for unmatched requests gives no card", placed("audit_request", model("answers_unmatched_requests", "these_entries", nil))),
		{Name: "rule 5: one card per function", Capture: "functions"},
		{Name: "rule 5: functions written in the call", Capture: "inline"},
		{Name: "rule 5: a callback on the card of the function around it", Capture: "blocks"},
		{Name: "rule 5: no entry from a registration", Capture: "handed"},
		{Name: "rule 5: a function of an included page that its own function entry reaches too", Capture: "pages"},
	}
	placedCard := forgedCard(t, set, "a card for a function that a model answer places before its object's routes", "py", "audit_request")
	placedCard.Edits = append([]registrationEdit{audit}, placedCard.Edits...)
	// alone is a place of a function that one entry reaches, listed without a card.
	alone := forgedCard(t, set, "a place that one entry reaches on no card", "functions", "archive")
	alone.Edits = alone.Edits[:1]
	invalid = []registrationMutation{
		placedCard,
		alone,
		{Name: "rule 5: a function of an included page that its own function entry reaches too, on no card", Capture: "pages",
			Edits: []registrationEdit{set([]any{}, "cards")}},
		forgedCard(t, set, "a card for a function that only its object ties", "py", "audit_request"),
		forgedCard(t, set, "a card for a function that the lines of its routes name", "functions", "check_token"),
		forgedCard(t, set, "a card for a helper of a registered function", "functions", "read_session"),
		forgedCard(t, set, "a card for a method of a class that is handed over", "blocks", "Guard.export"),
		forgedCard(t, set, "a card for a function that a called one returns", "blocks", "hit"),
		forgedCard(t, set, "a card for a function without a name that a line hands over", "inline", "function (no name) (node/server.js:5)"),
		forgedCard(t, set, "a card for the function that the call of a line returns", "handed", "mark"),
		forgedCard(t, set, "a card for a function that another one drops", "handed", "screen"),
	}
	for _, runs := range []string{"called_inside_handlers", "answers_unmatched_requests"} {
		reader := model(runs, "these_entries", nil)
		reader["source"] = "reader"
		invalid = append(invalid, py5("a placement "+runs+" from a reader", placed("audit_request", reader)))
	}
	return valid, slices.Concat(invalid, functionCardCases(t, set), inlineCardCases(t, set), blockCardCases(t, set))
}

// forgedCard is a capture with a card for a function that has none, as a reader that counted
// the entries of a registration would write it: the places of its operations, each with the
// entries that reach it, and the card that holds them.
func forgedCard(t *testing.T, set func(any, ...any) registrationEdit, name, capture, function string) registrationMutation {
	t.Helper()
	r, err := analysis.ReadSaved(registrationCaptureBytes(t, capture))
	if err != nil {
		t.Fatal(err)
	}
	n := slices.IndexFunc(r.Functions, func(f analysis.EnclosingFunction) bool { return f.Name == function })
	if n < 0 {
		t.Fatalf("the capture %s has no row of %s", capture, function)
	}
	status := map[string]string{}
	for _, f := range r.Findings {
		status[f.UseID] = f.Status
	}
	card := analysis.SharedCard{ID: analysis.CardID(r.Functions[n].ID, ""), FunctionID: r.Functions[n].ID}
	places := slices.Clone(r.SharedCode.Places)
	for _, u := range r.Uses {
		if u.FunctionID != card.FunctionID || status[u.ID] == "" {
			continue
		}
		p := analysis.SharedPlace{ID: analysis.SharedPlaceID(analysis.SharedRoleOperation, u.Sink.Span, u.Sink.SHA256), Role: analysis.SharedRoleOperation,
			EvidenceKind: u.Sink.Kind, Location: u.Sink.Span, SHA256: u.Sink.SHA256, Title: analysis.SharedTitle(u.Sink.Text), SiblingsWithout: []string{},
			Entries: []analysis.SharedPlaceEntry{{EntryID: u.EntryID, UseIDs: []string{u.ID}, Statuses: []string{status[u.ID]}}}}
		if slices.Contains(card.PlaceIDs, p.ID) {
			t.Fatalf("%s: two uses at %s:%d", function, p.Location.File, p.Location.StartLine)
		}
		p.Counts = analysis.SharedCountsOf(p.Entries, status)
		card.PlaceIDs, places = append(card.PlaceIDs, p.ID), append(places, p)
	}
	if len(card.PlaceIDs) == 0 || slices.ContainsFunc(r.SharedCode.Cards, func(c analysis.SharedCard) bool { return c.ID == card.ID }) {
		t.Fatalf("%s of the capture %s: %d operations, or a card of its own", function, capture, len(card.PlaceIDs))
	}
	slices.Sort(card.PlaceIDs)
	analysis.SortSharedPlaces(places)
	cards := append(slices.Clone(r.SharedCode.Cards), card)
	slices.SortFunc(cards, func(a, b analysis.SharedCard) int { return strings.Compare(a.ID, b.ID) })
	return registrationMutation{Name: "rule 5: " + name, Capture: capture, Edits: []registrationEdit{set(places, "places"), set(cards, "cards")}}
}

// functionCardCases are the forged cards of functions that both readers refuse.
func functionCardCases(t *testing.T, set func(any, ...any) registrationEdit) []registrationMutation {
	t.Helper()
	r, at := functionCards(t)
	lookup := at["lookup"]
	saved := r.SharedCode.Cards
	without := func(n int) []analysis.SharedCard { return slices.Delete(slices.Clone(saved), n, n+1) }
	one := func(name string, edits ...registrationEdit) registrationMutation {
		return registrationMutation{Name: "rule 5: " + name, Capture: "functions", Edits: edits}
	}
	split := saved[lookup]
	split.PlaceIDs = split.PlaceIDs[:1]
	// alone puts one place of the function on a card of its own, as rule 4 did for a line
	// without a function.
	alone := analysis.SharedCard{ID: analysis.CardID("", saved[lookup].PlaceIDs[1]), PlaceIDs: saved[lookup].PlaceIDs[1:]}
	two := without(lookup)
	two = append(two, split, alone)
	slices.SortFunc(two, func(a, b analysis.SharedCard) int { return strings.Compare(a.ID, b.ID) })
	return []registrationMutation{
		one("a place of one entry left off the card of its function", set(split.PlaceIDs, "cards", lookup, "place_ids")),
		one("a place of a function on a card of its own", set(two, "cards")),
		one("a function that two entries reach without a card", set(without(lookup), "cards")),
	}
}

// inlineCardCases are the forged cards of a function without a name that both
// readers refuse.
func inlineCardCases(t *testing.T, set func(any, ...any) registrationEdit) []registrationMutation {
	t.Helper()
	r, _ := inlineCards(t)
	saved := r.SharedCode.Cards
	n := slices.IndexFunc(saved, func(c analysis.SharedCard) bool { return len(c.PlaceIDs) == 2 })
	if n < 0 {
		t.Fatal("no card with two operations of one function without a name")
	}
	card := saved[n]
	lines := slices.Delete(slices.Clone(saved), n, n+1)
	for _, id := range card.PlaceIDs {
		lines = append(lines, analysis.SharedCard{ID: analysis.CardID("", id), PlaceIDs: []string{id}})
	}
	slices.SortFunc(lines, func(a, b analysis.SharedCard) int { return strings.Compare(a.ID, b.ID) })
	return []registrationMutation{
		{Name: "rule 5: one card for each line of a function without a name", Capture: "inline", Edits: []registrationEdit{set(lines, "cards")}},
		{Name: "rule 5: a line of a function without a name left off its card", Capture: "inline", Edits: []registrationEdit{set(card.PlaceIDs[:1], "cards", n, "place_ids")}},
	}
}

// blockCardCases are the forged cards of blocks that both readers refuse.
func blockCardCases(t *testing.T, set func(any, ...any) registrationEdit) []registrationMutation {
	t.Helper()
	r, _ := captureCards(t, "blocks")
	saved := r.SharedCode.Cards
	row := func(name string, line int) analysis.EnclosingFunction {
		n := slices.IndexFunc(r.Functions, func(f analysis.EnclosingFunction) bool { return f.Name == name && f.Span.StartLine == line })
		if n < 0 {
			t.Fatalf("no row of %s at line %d", name, line)
		}
		return r.Functions[n]
	}
	card := func(id string) int {
		return slices.IndexFunc(saved, func(c analysis.SharedCard) bool { return c.FunctionID == id })
	}
	place := func(line int, file string) string {
		n := slices.IndexFunc(r.SharedCode.Places, func(p analysis.SharedPlace) bool {
			return p.Role == analysis.SharedRoleOperation && p.Location.File == file && p.Location.StartLine == line
		})
		return r.SharedCode.Places[n].ID
	}
	audit, callback, session := row("audit", 6), row("function (no name) (guard.py:8)", 8), row("Session.open", 41)
	one := func(name string, edits ...registrationEdit) registrationMutation {
		return registrationMutation{Name: "rule 5: " + name, Capture: "blocks", Edits: edits}
	}
	sorted := func(cards ...analysis.SharedCard) registrationEdit {
		slices.SortFunc(cards, func(a, b analysis.SharedCard) int { return strings.Compare(a.ID, b.ID) })
		return set(cards, "cards")
	}
	at := card(audit.ID)
	split := slices.Clone(saved)
	split[at].PlaceIDs = []string{place(7, "guard.py")}
	alone := analysis.SharedCard{ID: analysis.CardID(callback.ID, ""), FunctionID: callback.ID, PlaceIDs: []string{place(8, "guard.py")}}
	// swapped has a place of audit on the card of Session.open and one of Session.open on that
	// of audit: each card keeps its number of places.
	swapped := slices.Clone(saved)
	swapped[at].PlaceIDs = []string{place(7, "guard.py"), place(42, session.Span.File)}
	swapped[card(session.ID)].PlaceIDs = []string{place(8, "guard.py"), place(43, session.Span.File), place(44, session.Span.File)}
	slices.Sort(swapped[at].PlaceIDs)
	slices.Sort(swapped[card(session.ID)].PlaceIDs)
	return []registrationMutation{
		one("a callback on a card of its own beside the function around it", sorted(append(split, alone)...)),
		one("a callback left off the card of the function around it", set([]string{place(7, "guard.py")}, "cards", at, "place_ids")),
		one("a place on the card of another function, and one of that function in its stead", sorted(swapped...)),
		one("the places of a method that two entries reach on no card", sorted(slices.Delete(slices.Clone(saved), card(session.ID), card(session.ID)+1)...)),
	}
}
