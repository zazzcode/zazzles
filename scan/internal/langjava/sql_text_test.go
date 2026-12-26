package langjava

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

const sqlHandler = httpImports + `@RestController class C {
 @GetMapping("/rows")
 public void show(@RequestParam("key") String clé, @RequestParam("tag") String tag) {
`

func TestJavaSQLTextSlots(t *testing.T) {
	const operand = `("SELECT * FROM shelf WHERE id = '" + /* é */ clé + ("' AND tag = " + clé))`
	const shape = "SELECT * FROM shelf WHERE id = '{1}' AND tag = {2}"
	for _, tc := range []struct {
		callee, param string
	}{
		{"store.send", "tag"},
		{"remote.forward", "clé"},
		{"printer.print", "clé"},
	} {
		t.Run(tc.callee, func(t *testing.T) {
			call := tc.callee + "(" + operand + ", " + tc.param + ")"
			src := sqlHandler + call + "; }}"
			report := loggingReport(t, src)
			if len(report.Uses) != 1 {
				t.Fatalf("got %d uses, want one, gaps %v", len(report.Uses), report.Gaps)
			}
			u := report.Uses[0]
			if u.Kind != "sql_query_candidate" || u.APIModel == nil || u.APIModel.ID != analysispacks.SQLTextContract || u.APIModel.Library != analysispacks.SQLTextLibrary || len(u.CallPath) != 0 {
				t.Fatalf("unexpected contract or path: %+v", u)
			}
			if len(u.Dependencies) != 3 || u.Completeness == nil {
				t.Fatalf("missing dependencies or completeness: %+v", u)
			}
			check := func(e analysis.Evidence, want string, start int) {
				t.Helper()
				if e.Text != want || e.Span.StartByte != start || e.Span.EndByte != start+len(want) || e.SHA256 != report.Files[0].SHA256 {
					t.Fatalf("got %+v, want %q at %d", e, want, start)
				}
			}
			check(u.Sink, call, len(sqlHandler))
			if !parse.SQLTextCovered(u.Context, u.Sink.Span) {
				t.Fatal("missing sink excerpt")
			}
			for _, e := range u.Context {
				if e.Kind == parse.SQLTextSourceExcerptKind && e.Text != "" {
					check(e, src[e.Span.StartByte:e.Span.EndByte], e.Span.StartByte)
					if strings.Contains(e.ModelText, "/*") || !strings.Contains(e.ModelText, "clé") {
						t.Fatal("missing excerpt comment projection")
					}
				}
			}
			evidence := u.Completeness.Evidence
			for _, role := range []string{"input_source", "sink_binding", "invoked_callable", "control_flow", "query_text", "bound_parameters", parse.SQLTextPlacementKind} {
				if len(evidence[role]) == 0 {
					t.Fatalf("missing %s", role)
				}
			}
			check(evidence["sink_binding"][0], tc.callee, len(sqlHandler))
			query := evidence["query_text"][0]
			check(query, operand, strings.Index(src, operand))
			if strings.Contains(query.ModelText, "/*") || !strings.Contains(query.ModelText, "clé") {
				t.Fatal("missing comment projection")
			}
			check(evidence["bound_parameters"][0], tc.param, strings.LastIndex(src, tc.param))
			placement := evidence[parse.SQLTextPlacementKind][0]
			if placement.Span != query.Span || placement.Text != shape || placement.ModelText != "{1}: inside a single-quoted literal\n{2}: outside quotes" {
				t.Fatalf("wrong statement pieces: %+v", placement)
			}
			offset := len(sqlHandler)
			for i, name := range []string{"clé", "clé", tc.param} {
				d := u.Dependencies[i]
				slot := parse.SQLTextSlot
				if i == 2 {
					slot = parse.SQLTextParametersSlot
				}
				if d.SinkSlot != slot || len(d.Transfers) != 1 || !slices.Contains(evidence["input_source"], d.Source) {
					t.Fatalf("wrong dependency %d: %+v", i, d)
				}
				formal := `@RequestParam("key") String clé`
				if name == "tag" {
					formal = `@RequestParam("tag") String tag`
				}
				check(d.Source, formal, strings.Index(src, formal))
				offset += strings.Index(src[offset:], name)
				check(d.Transfers[0], name, offset)
				offset += len(name)
			}
		})
	}
}

func TestJavaSQLTextControls(t *testing.T) {
	for _, tc := range []struct {
		name, body string
	}{
		{"fixed", `desk.pop("SELECT * FROM shelf");`},
		{"prose", `desk.pop("Select a file from the list", clé);`},
		{"ordinary printing", `printer.print("hello " + clé);`},
		{"ambiguous", `desk.pop("SELECT * FROM shelf", "DELETE FROM shelf", clé);`},
		{"escaped", `desk.pop("SELECT * FROM shelf\n" + clé);`},
		{"nested receiver", `this.desk.pop("SELECT * FROM shelf", clé);`},
		{"nested call", `desk.pop("SELECT * FROM shelf " + tweak(clé));`},
		{"text block", `desk.pop("""
 SELECT * FROM shelf
 """ + clé);`},
		{"non-string addition", `desk.pop("SELECT * FROM shelf " + (1 + 2), clé);`},
		{"unknown sibling", `desk.pop("SELECT * FROM shelf " + clé, tweak(tag));`},
		{"unbound", `desk.pop("SELECT * FROM shelf " + field, clé);`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := loggingReport(t, sqlHandler+tc.body+"}}")
			if len(report.Uses) != 0 {
				t.Fatalf("unexpected record: %+v", report.Uses)
			}
			if tc.name == "ambiguous" && !slices.ContainsFunc(report.Gaps, func(g analysis.Gap) bool {
				return g.Kind == "java_sql_text_ambiguous"
			}) {
				t.Fatal("missing ambiguity gap")
			}
		})
	}
}

func TestJavaSQLTextCallers(t *testing.T) {
	const helper = `private void save(String first, String second) {
 store.send("SELECT * FROM boxes WHERE id = " + first, second);
 printer.print(second, ("DELETE FROM boxes WHERE name = '" + second + "'"), first);
 }`
	for _, reverse := range []bool{false, true} {
		for _, swap := range []bool{false, true} {
			first, second := "left", "right"
			if swap {
				first, second = second, first
			}
			a := `@GetMapping("/a") public void alpha(@RequestParam("l") String left, @RequestParam("r") String right) {
 save(` + first + `, right); save(` + second + `, left); }`
			b := `@GetMapping("/b") public void beta(@RequestParam("z") String other) { save(other, other); }`
			methods := a + b
			if reverse {
				methods = b + a
			}
			src := httpImports + "@RestController class C {\n" + methods + helper + "}"
			report := loggingReport(t, src)
			if len(report.Uses) != 6 {
				t.Fatalf("got %d uses, gaps %v", len(report.Uses), report.Gaps)
			}
			seen := make(map[string]bool)
			ids := make(map[string]bool)
			for _, u := range report.Uses {
				if len(u.CallPath) != 1 || u.CallPath[0].Kind != "helper_call" || u.EntryFacts.HTTP == nil || u.InvocationFacts.ID != u.InvocationContextID || u.InvocationFacts.EntryID != u.EntryID {
					t.Fatal("lost caller")
				}
				call := u.CallPath[0]
				if call.SHA256 != report.Files[0].SHA256 || !slices.Contains(u.Context, call) || !parse.SQLTextCovered(u.Context, call.Span) {
					t.Fatal("missing incoming evidence")
				}
				key := analysis.CallPathKey(u.CallPath) + u.Sink.Text
				if seen[key] || ids[u.ID] {
					t.Fatal("duplicate operation")
				}
				seen[key], ids[u.ID] = true, true
				route, actuals := "/b", []string{"other", "other"}
				if call.Span.StartByte == strings.Index(src, "save("+first+", right)") {
					route, actuals = "/a", []string{first, "right"}
				} else if call.Span.StartByte == strings.Index(src, "save("+second+", left)") {
					route, actuals = "/a", []string{second, "left"}
				}
				if call.Text != "save("+strings.Join(actuals, ", ")+")" || call.Span.StartByte != strings.Index(src, call.Text) || u.EntryFacts.HTTP.Path != route {
					t.Fatalf("wrong route or call: %s %+v", route, call)
				}
				if !matchesJavaSQLTuple(src, u, actuals) {
					t.Fatalf("wrong caller tuple: %+v", u)
				}
				if matchesJavaSQLTuple(src, u, []string{"wrong", actuals[1]}) {
					t.Fatal("accepted a changed actual at the same call")
				}
			}
		}
	}
}

func matchesJavaSQLTuple(src string, u analysis.CandidateUse, actuals []string) bool {
	call := u.CallPath[0]
	sink := u.Sink
	if sink.Span.StartByte != strings.Index(src, sink.Text) || len(u.Completeness.Evidence["query_text"]) != 1 {
		return false
	}
	formals := []string{"first", "second"}
	slots := []string{parse.SQLTextSlot, parse.SQLTextParametersSlot}
	query, shape := `"SELECT * FROM boxes WHERE id = " + first`, "SELECT * FROM boxes WHERE id = {1}"
	if strings.HasPrefix(sink.Text, "printer.print(") {
		query, shape = `("DELETE FROM boxes WHERE name = '" + second + "'")`, "DELETE FROM boxes WHERE name = '{1}'"
		formals = []string{"second", "second", "first"}
		slots = []string{parse.SQLTextParametersSlot, parse.SQLTextSlot, parse.SQLTextParametersSlot}
	} else if !strings.HasPrefix(sink.Text, "store.send(") {
		return false
	}
	evidence := u.Completeness.Evidence
	if evidence["query_text"][0].Text != query || len(evidence[parse.SQLTextPlacementKind]) != 1 ||
		evidence[parse.SQLTextPlacementKind][0].Text != shape || len(u.Dependencies) != len(formals) {
		return false
	}
	at := sink.Span.StartByte
	for i, formal := range formals {
		d := u.Dependencies[i]
		index := 0
		start := call.Span.StartByte + len("save(")
		if formal == "second" {
			index = 1
			start += len(actuals[0]) + len(", ")
		}
		actual := actuals[index]
		at += strings.Index(src[at:], formal)
		if !parse.SQLTextCovered(u.Context, d.Source.Span) || d.SinkSlot != slots[i] || len(d.Transfers) != 3 || !strings.HasSuffix(d.Source.Text, "String "+actual) ||
			d.Source.Span.StartByte != strings.Index(src, d.Source.Text) || d.Transfers[0].Span.StartByte != start ||
			d.Transfers[0].Text != actual || d.Transfers[1].Text != "String "+formal ||
			d.Transfers[1].Span.StartByte != strings.Index(src, "String "+formal) ||
			d.Transfers[2].Text != formal || d.Transfers[2].Span.StartByte != at {
			return false
		}
		for _, e := range d.Transfers {
			if !parse.SQLTextCovered(u.Context, e.Span) || e.SHA256 != u.Sink.SHA256 {
				return false
			}
		}
		at += len(formal)
	}
	return true
}

func TestJavaSQLTextBoundArguments(t *testing.T) {
	for _, tc := range []struct {
		name, body, query, shape string
	}{
		{"separate", `port.submit(clé, "SELECT * FROM shelf WHERE id = ?", tag);`, `"SELECT * FROM shelf WHERE id = ?"`, ""},
		{"literal through helper", `save("SELECT * FROM shelf WHERE id = ?", clé); } private void save(String text, String value) { port.submit(text, value);`, "text", ""},
		{"fixed fragment", `save("SELECT * FROM shelf WHERE id = ", clé); } private void save(String prefix, String value) { port.submit(prefix + value);`, "prefix + value", "SELECT * FROM shelf WHERE id = {1}"},
		{"split literals", `port.submit(("SEL" + "ECT * FROM shelf WHERE id = ") + (clé));`, `("SEL" + "ECT * FROM shelf WHERE id = ") + (clé)`, "SELECT * FROM shelf WHERE id = {1}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := loggingReport(t, sqlHandler+tc.body+"}}")
			if len(report.Uses) != 1 {
				t.Fatalf("got %d uses, gaps %v", len(report.Uses), report.Gaps)
			}
			u := report.Uses[0]
			e := u.Completeness.Evidence
			if len(e["query_text"]) != 1 || e["query_text"][0].Text != tc.query {
				t.Fatal("wrong operand")
			}
			if tc.shape == "" {
				if len(e[parse.SQLTextPlacementKind]) != 0 || len(u.Dependencies) != len(e["bound_parameters"]) {
					t.Fatal("unexpected holes")
				}
				for _, d := range u.Dependencies {
					if d.SinkSlot != parse.SQLTextParametersSlot {
						t.Fatal("bound identifier in the text slot")
					}
				}
			} else if len(e[parse.SQLTextPlacementKind]) != 1 || e[parse.SQLTextPlacementKind][0].Text != tc.shape ||
				len(u.Dependencies) != 1 || u.Dependencies[0].SinkSlot != parse.SQLTextSlot {
				t.Fatal("wrong placement")
			}
		})
	}
}

func TestJavaSQLTextLimits(t *testing.T) {
	excess := strings.Repeat(" + clé", parse.SQLTextPlacementMaxHoles+1)
	body := `port.submit("SELECT * FROM shelf WHERE id = "` + excess + ");"
	r := loggingReport(t, sqlHandler+body+"}}")
	if len(r.Uses) != 1 || len(r.Uses[0].Dependencies) != parse.SQLTextPlacementMaxHoles+1 {
		t.Fatal("lost text occurrences at placement bound")
	}
	c := r.Uses[0].Completeness
	if len(c.Evidence[parse.SQLTextPlacementKind]) != 0 || len(c.Judged) == 0 || c.Judged[0].Kind != "work_limit" {
		t.Fatal("missing placement limit")
	}
	// Moving the statement across the argument limit must not hide the gap.
	for _, i := range []int{0, maxArguments - 1} {
		args := strings.Repeat("tag, ", i) + `"SELECT * FROM shelf"` + strings.Repeat(", tag", maxArguments-1-i)
		r := loggingReport(t, sqlHandler+"port.submit("+args+");}}")
		if len(r.Uses) != 1 || len(r.Gaps) != 0 || len(r.Uses[0].Dependencies) != maxArguments-1 {
			t.Fatalf("statement at %d within the limit: %d uses, gaps %v", i, len(r.Uses), r.Gaps)
		}
	}
	for _, body := range []string{
		"port.submit(" + strings.Repeat("tag, ", maxArguments) + `"SELECT * FROM shelf");`,
		`port.submit("SELECT * FROM shelf " + clé` + strings.Repeat(", tag", maxArguments) + ");",
		`port.submit("SELECT * FROM shelf " + clé /*` + strings.Repeat("x", maxExcerptBytes) + "*/);",
	} {
		r := loggingReport(t, sqlHandler+body+"}}")
		if len(r.Uses) != 0 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "work_limit" {
			t.Fatalf("got %d uses, gaps %v", len(r.Uses), r.Gaps)
		}
	}
}

func TestJavaSQLTextLongSource(t *testing.T) {
	var declarations strings.Builder
	for i := range 180 {
		fmt.Fprintf(&declarations, "String pending_%d = \"%s\";\n", i, strings.Repeat("x", 90))
	}
	src := sqlHandler + "save(clé); }\n" + declarations.String() +
		`private void save(String value) {
		 store.send("SELECT * FROM tags WHERE id = " + /* café */ value);
		}` + "}"
	report := loggingReport(t, src)
	if len(report.Uses) != 1 {
		t.Fatalf("got %d uses, gaps %v", len(report.Uses), report.Gaps)
	}
	u := report.Uses[0]
	if len(u.CallPath) != 1 || !parse.SQLTextCovered(u.Context, u.Sink.Span) {
		t.Fatal("lost sink or caller")
	}
	omitted := func(g analysis.Gap) bool { return g.Kind == "evidence_omitted_for_size" }
	if !slices.ContainsFunc(u.Completeness.Coverage, omitted) || !slices.ContainsFunc(u.Completeness.Judged, omitted) {
		t.Fatalf("missing source uncertainty: %+v", u.Completeness)
	}
	for _, e := range u.Context {
		if e.Kind != parse.SQLTextSourceExcerptKind || e.Text == "" {
			continue
		}
		if e.SHA256 != report.Files[0].SHA256 || e.Text != src[e.Span.StartByte:e.Span.EndByte] {
			t.Fatal("changed source bytes")
		}
		if strings.Contains(e.Text, "/* café */") && (strings.Contains(e.ModelText, "café") || !strings.Contains(e.ModelText, "value")) {
			t.Fatal("missing projected source")
		}
	}
}
