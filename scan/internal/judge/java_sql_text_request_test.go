package judge

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const javaSQLHeader = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
@RestController class Demo {
final java.util.logging.Logger LOG = java.util.logging.Logger.getLogger("demo");
// café 文
`
const javaSQLFirst = `@GetMapping("/a") public void first(@RequestParam("token") String left, @RequestParam("token") String right) {
 save(left); save(right); save(left);
}
`
const javaSQLSecond = `@GetMapping("/b") public void second(@RequestParam("token") String other) { save(other); }
`
const javaSQLHelper = `private void save(String value) {
 LOG.info(value);
 port.emit(("SELECT * FROM items WHERE name = '" + value + "'"), value);
 printer.show("SELECT * FROM items WHERE id = " + value, value);
}
}
`

func javaSQLUses(t *testing.T, body string) (string, []analysis.CandidateUse, []analysis.CandidateUse) {
	t.Helper()
	src := strings.ReplaceAll(javaSQLHeader+body+javaSQLHelper, "\n", "\r\n")
	root := writeFixture(t, map[string]string{"Demo.java": src})
	report, err := pipeline.Analyze(root, "Demo.java")
	if err != nil {
		t.Fatal(err)
	}
	var logs, queries []analysis.CandidateUse
	for _, u := range report.Uses {
		switch u.Kind {
		case "log_sink_candidate":
			logs = append(logs, u)
		case "sql_query_candidate":
			queries = append(queries, u)
		default:
			t.Fatal(u.Kind)
		}
	}
	return src, logs, queries
}

type javaSQLCaller struct {
	route                        string
	source, call, actual, formal analysis.Evidence
}

func (w javaSQLCaller) matches(u analysis.CandidateUse) bool {
	if u.EntryFacts == nil || u.EntryFacts.HTTP == nil || u.EntryFacts.HTTP.Path != w.route ||
		u.InvocationFacts == nil || u.InvocationFacts.EntryID != u.EntryID || u.InvocationFacts.ID != u.InvocationContextID || len(u.Dependencies) == 0 {
		return false
	}
	for _, d := range u.Dependencies {
		if d.Source != w.source || len(d.Transfers) < 2 || d.Transfers[0] != w.actual || d.Transfers[1] != w.formal {
			return false
		}
	}
	return true
}

type javaSQLFixture struct {
	src, hash string
}

func (f javaSQLFixture) evidence(t *testing.T, kind, text string, start int) analysis.Evidence {
	t.Helper()
	if start < 0 || !strings.HasPrefix(f.src[start:], text) {
		t.Fatalf("fixture missing %q at %d", text, start)
	}
	line := 1 + strings.Count(f.src[:start], "\n")
	return analysis.Evidence{Kind: kind, Text: text, SHA256: f.hash, Span: analysis.Span{File: "Demo.java", StartByte: start, EndByte: start + len(text), StartLine: line, EndLine: line}}
}

func (f javaSQLFixture) unique(t *testing.T, kind, text string) analysis.Evidence {
	t.Helper()
	if strings.Count(f.src, text) != 1 {
		t.Fatalf("ambiguous fixture %q", text)
	}
	return f.evidence(t, kind, text, strings.Index(f.src, text))
}

func (f javaSQLFixture) callers(t *testing.T, names []string) []javaSQLCaller {
	t.Helper()
	var callers []javaSQLCaller
	next := 0
	for _, name := range names {
		route := "/a"
		if name == "other" {
			route = "/b"
		}
		text := "save(" + name + ")"
		pos := strings.Index(f.src[next:], text)
		if pos < 0 {
			t.Fatalf("missing %s after %d", text, next)
		}
		call := f.evidence(t, "helper_call", text, next+pos)
		callers = append(callers, javaSQLCaller{
			route: route, source: f.unique(t, "input_source", `@RequestParam("token") String `+name), call: call,
			actual: f.evidence(t, "argument", name, call.Span.StartByte+len("save(")), formal: f.unique(t, "parameter", "String value"),
		})
		next = call.Span.EndByte
	}
	return callers
}

type javaSQLSite struct {
	call, operand, statement, placement string
}

var javaSQLSites = []javaSQLSite{
	{`port.emit(("SELECT * FROM items WHERE name = '" + value + "'"), value)`, `("SELECT * FROM items WHERE name = '" + value + "'")`, "SELECT * FROM items WHERE name = '{1}'", "{1}: inside a single-quoted literal"},
	{`printer.show("SELECT * FROM items WHERE id = " + value, value)`, `"SELECT * FROM items WHERE id = " + value`, "SELECT * FROM items WHERE id = {1}", "{1}: outside quotes"},
}

func (f javaSQLFixture) checkUse(t *testing.T, u, log analysis.CandidateUse, w javaSQLCaller, site javaSQLSite) {
	t.Helper()
	sink := f.unique(t, "sql_query_candidate", site.call)
	query := f.unique(t, "query_text", site.operand)
	arg := f.evidence(t, "bound_parameters", "value", sink.Span.EndByte-len("value)"))
	if !w.matches(u) || u.EntryID == "" || u.InvocationContextID == "" || u.EntryID != log.EntryID || u.InvocationContextID != log.InvocationContextID || !slices.Equal(u.CallPath, []analysis.Evidence{w.call}) || u.Sink != sink {
		t.Fatalf("wrong SQL caller or sink for %s at %d: %+v", w.call.Text, w.call.Span.StartByte, u.Dependencies)
	}
	if u.APIModel == nil || u.APIModel.ID != analysispacks.SQLTextContract || u.Completeness == nil || len(u.Dependencies) != 2 {
		t.Fatalf("wrong SQL contract or dependency count: %+v", u.APIModel)
	}
	for i, slot := range []string{parse.SQLTextSlot, parse.SQLTextParametersSlot} {
		d := u.Dependencies[i]
		at := arg.Span.StartByte
		if i == 0 {
			at = query.Span.StartByte + strings.Index(site.operand, "value")
		}
		transfer := f.evidence(t, "sql_argument", "value", at)
		if d.SinkSlot != slot || !slices.Equal(d.Transfers, []analysis.Evidence{w.actual, w.formal, transfer}) {
			t.Fatalf("wrong %s transfers: %+v", slot, d)
		}
	}
	evidence := u.Completeness.Evidence
	shape := evidence[parse.SQLTextPlacementKind]
	if len(shape) != 1 || shape[0].Span != query.Span || shape[0].Text != site.statement || shape[0].ModelText != site.placement {
		t.Fatal("recorded statement placement changed")
	}
	if !slices.Equal(evidence["query_text"], []analysis.Evidence{query}) || !slices.Equal(evidence["bound_parameters"], []analysis.Evidence{arg}) {
		t.Fatal("statement and parameter evidence changed")
	}
	for _, e := range []analysis.Evidence{sink, w.call, w.source, w.actual, w.formal, query, arg} {
		if !parse.SQLTextCovered(u.Context, e.Span) {
			t.Fatalf("request source misses %s at %d", e.Kind, e.Span.StartByte)
		}
	}
}

type javaSQLInput struct {
	Task      string
	Language  string `json:"query_language"`
	Call      documentSpan
	Reached   []documentSpan `json:"reached_through"`
	Values    []string       `json:"request_values"`
	Statement sqlTextStatement
	Source    []sqlTextExcerpt
}

func javaSQLPreview(t *testing.T, u analysis.CandidateUse) (javaSQLInput, DecisionTrace) {
	t.Helper()
	client := Client{provider: "openai", model: "fixture-model"}
	trace, err := client.Preview(u)
	if err != nil {
		t.Fatal(err)
	}
	sig, err := client.EquivalenceSignature(u)
	if err != nil || sig != trace.RequestDigest || sig != fmt.Sprintf("%x", sha256.Sum256(trace.Request)) || trace.RequestBytes != len(trace.Request) {
		t.Fatalf("request identity: %s %s %v", sig, trace.RequestDigest, err)
	}
	selected, err := analysispacks.Select(u)
	if err != nil || !reflect.DeepEqual(u.Components, selected) || !reflect.DeepEqual(trace.Components, selected) || selected.Digest == "" || selected.Failure != "" || !slices.ContainsFunc(selected.Components, func(ref analysis.ComponentRef) bool { return ref.ID == "language.java" && ref.Digest != "" }) {
		t.Fatalf("Java SQL components: %+v, %v", selected, err)
	}
	if trace.QuestionVersion != analysispacks.SQLTextOperationProtocol || !AssessableUse(u) || u.Assessment.Status != "not_run" || len(trace.Response) != 0 || len(trace.EvidenceOmissions) != 0 {
		t.Fatal("unexpected SQL protocol, assessment or preview omissions")
	}
	var request sqlTextRequest
	if err := json.Unmarshal(trace.Request, &request); err != nil {
		t.Fatal(err)
	}
	if len(request.Questions) != 2 || request.Questions[0].Name != "operation" || request.Questions[1].Name != "request_control" {
		t.Fatalf("unexpected questions: %+v", request.Questions)
	}
	var input javaSQLInput
	if err := json.Unmarshal([]byte(request.Input), &input); err != nil {
		t.Fatal(err)
	}
	return input, trace
}

func (f javaSQLFixture) checkSource(t *testing.T, u analysis.CandidateUse, input javaSQLInput) {
	t.Helper()
	cut := len(f.src) > parse.SQLTextExcerptWholeFileLimit
	gap := func(g analysis.Gap) bool { return g.Kind == "evidence_omitted_for_size" }
	if slices.ContainsFunc(u.Completeness.Coverage, gap) != cut || slices.ContainsFunc(u.Completeness.Judged, gap) != cut || strings.Contains(input.Task, parse.SQLTextNotShown) != cut {
		t.Fatalf("source limit lost: %+v", u.Completeness)
	}
	const comment = "// café 文"
	clean := strings.Replace(f.src, comment, strings.Repeat(" ", len(comment)), 1)
	var excerpts []sqlTextExcerpt
	for _, e := range u.Context {
		if e.Kind != parse.SQLTextSourceExcerptKind {
			continue
		}
		sp := e.Span
		if sp.File != "Demo.java" || e.SHA256 != f.hash || sp.StartLine != 1+strings.Count(f.src[:sp.StartByte], "\n") || e.Text != f.src[sp.StartByte:sp.EndByte] {
			t.Fatalf("source snapshot mismatch: %+v", sp)
		}
		text := clean[sp.StartByte:sp.EndByte]
		if sp.StartByte == sp.EndByte {
			if !cut || !strings.HasPrefix(e.ModelText, parse.SQLTextNotShown) {
				t.Fatal("unexpected non-code excerpt")
			}
			text = e.ModelText
		}
		excerpts = append(excerpts, sqlTextExcerpt{sp.File, sp.StartLine, text})
	}
	slices.SortStableFunc(excerpts, func(a, b sqlTextExcerpt) int { return a.StartLine - b.StartLine })
	if !slices.Equal(input.Source, excerpts) || len(excerpts) == 0 {
		t.Fatal("request source differs from original bytes with comments blanked")
	}
}

var javaSQLPadding = "void unused() {\n" + strings.Repeat(" mark();\n", 2200) + "}\n"

func TestJavaSQLTextRequest(t *testing.T) {
	swapped := strings.Replace(javaSQLFirst, "save(left); save(right)", "save(right); save(left)", 1)
	padding := javaSQLPadding
	for _, tc := range []struct {
		name, body string
		names      []string
	}{
		{"original", javaSQLFirst + javaSQLSecond, []string{"left", "right", "left", "other"}},
		{"reversed", javaSQLSecond + javaSQLFirst, []string{"other", "left", "right", "left"}},
		{"swapped", swapped + javaSQLSecond, []string{"right", "left", "left", "other"}},
		{"truncated", javaSQLFirst + javaSQLSecond + padding, []string{"left", "right", "left", "other"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, logs, queries := javaSQLUses(t, tc.body)
			f := javaSQLFixture{src, fmt.Sprintf("%x", sha256.Sum256([]byte(src)))}
			callers := f.callers(t, tc.names)
			if len(logs) != len(callers) || len(queries) != len(callers)*len(javaSQLSites) {
				t.Fatalf("logs %d, queries %d", len(logs), len(queries))
			}
			ids := map[string]bool{}
			digests := map[documentSpan]map[string]string{}
			for i, w := range callers {
				log := logs[i]
				if !w.matches(log) || len(log.Dependencies) != 1 || log.Sink != f.unique(t, "log_sink_candidate", "LOG.info(value)") || !slices.Contains(log.Context, w.call) || !slices.Equal(log.SensitiveFieldEntries, []string{"*token"}) {
					t.Fatalf("logging changed at %d", w.call.Span.StartByte)
				}
				for j, site := range javaSQLSites {
					u := queries[i*len(javaSQLSites)+j]
					f.checkUse(t, u, log, w, site)
					if u.ID == "" || ids[u.ID] {
						t.Fatal("repeated SQL record ID")
					}
					ids[u.ID] = true
					input, trace := javaSQLPreview(t, u)
					if input.Language != analysispacks.SQLTextLanguage || input.Call != documentRef(u.Sink) || !slices.Equal(input.Reached, []documentSpan{documentRef(w.call)}) ||
						!slices.Equal(input.Values, []string{w.source.Text}) || input.Statement.Text != site.statement || !slices.Equal(input.Statement.Parts, []string{site.placement}) {
						t.Fatalf("wrong wire tuple for %s at %d", w.call.Text, w.call.Span.StartByte)
					}
					f.checkSource(t, u, input)
					// The wire identifies a call by file, line and text. Repeated identical calls
					// on one line keep their own record IDs but have the same question.
					if digests[input.Call] == nil {
						digests[input.Call] = map[string]string{}
					}
					byCaller := digests[input.Call]
					for name, digest := range byCaller {
						if (name == w.source.Text) != (digest == trace.RequestDigest) {
							t.Fatal("wrong caller equivalence")
						}
					}
					byCaller[w.source.Text] = trace.RequestDigest
				}
			}
		})
	}
}

func TestJavaSQLTextRequestControls(t *testing.T) {
	src, _, queries := javaSQLUses(t, javaSQLFirst+javaSQLSecond+javaSQLPadding)
	if len(queries) != 8 {
		t.Fatal(len(queries))
	}
	use := queries[0]
	client := Client{provider: "openai", model: "fixture-model"}
	bad := use
	bad.Context = nil
	if _, err := client.Preview(bad); err == nil {
		t.Fatal("accepted a request with no source holding the sink")
	}
	fallback, ok := parse.SQLTextExcerptEvidence([]byte(src), use.Sink.Span)
	bad.Context = []analysis.Evidence{fallback}
	if !ok || !parse.SQLTextCovered(bad.Context, use.Sink.Span) || parse.SQLTextCovered(bad.Context, use.CallPath[0].Span) {
		t.Fatal("expected only the sink in the fallback window")
	}
	trace, err := client.Preview(bad)
	if err != nil || strings.Contains(string(trace.Request), "reached_through") {
		t.Fatal("named an uncovered caller", err)
	}
	bad = use
	bad.CallPath = nil
	direct, err := client.Preview(bad)
	if err != nil || strings.Contains(string(direct.Request), "reached_through") {
		t.Fatal("named a caller for a direct operation", err)
	}
	_, full := javaSQLPreview(t, use)
	if full.RequestDigest == direct.RequestDigest {
		t.Fatal("caller omitted from request identity")
	}
	bad = use
	bad.APIModel = analysispacks.SQLContract("python-sqlite3-dbapi-v1")
	if bad.APIModel == nil {
		t.Fatal("missing negative control contract")
	}
	if _, err := analysispacks.Select(bad); err == nil {
		t.Fatal("accepted a Python driver for Java statement text")
	}
	bad = use
	bad.EntryKind = "graphql"
	bad.EntryFacts = nil
	if _, err := analysispacks.Select(bad); err == nil {
		t.Fatal("accepted an unsupported Java entry")
	}
}

func TestJavaSQLTextRequestCallerIdentity(t *testing.T) {
	body := strings.Replace(javaSQLFirst, "save(right); save(left)", "save(right);\n save(left)", 1)
	src, _, queries := javaSQLUses(t, body)
	if len(queries) != 6 {
		t.Fatal(len(queries))
	}
	f := javaSQLFixture{src, fmt.Sprintf("%x", sha256.Sum256([]byte(src)))}
	callers := f.callers(t, []string{"left", "right", "left"})
	first, last := queries[0], queries[4]
	if !callers[0].matches(first) || !callers[2].matches(last) || callers[1].matches(first) || callers[2].matches(first) {
		t.Fatal("a changed actual or invocation position matched the first caller")
	}
	if analysis.SameCallPath(first.CallPath, last.CallPath) || first.ID == last.ID {
		t.Fatal("repeated calls share record identity")
	}
	_, one := javaSQLPreview(t, first)
	_, two := javaSQLPreview(t, last)
	if one.RequestDigest == two.RequestDigest {
		t.Fatal("separate caller lines share request identity")
	}
}
