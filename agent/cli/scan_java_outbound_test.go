//go:build cgo

package cli_test

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestJavaOutboundReceipts(t *testing.T) {
	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.client.RestOperations;
@RestController class Demo {
 private final RestOperations client;
 @GetMapping("/first") public void first() { pass("https://one.invalid/"); }
 @GetMapping("/second") public void second() { pass("https://two.invalid/"); }
 @GetMapping("/direct") public void direct() { client.headForHeaders("https://three.invalid/"); }
 private void pass(/*String data*/ String data) { client.headForHeaders(/*data*/ data); }
}`
	r, m := javaHTTPBundle(t, source, []string{"--entry", "Demo.java"})
	contexts := rowsBy(r, "invocation_contexts", "entry_id")
	byEntry := rowsBy(r, "uses", "entry_id")
	uses := map[string]javaObject{}
	for _, entry := range tableRows(r, "entries") {
		id := entry["id"].(string)
		u := byEntry[id]
		if u == nil || u["invocation_context_id"] != contexts[id]["id"] || u["kind"] != "outbound_http_candidate" {
			t.Fatal("missing caller")
		}
		uses[entry["http"].(javaObject)["path"].(string)] = u
	}
	u, other, direct := uses["/first"], uses["/second"], uses["/direct"]
	if u == nil || other == nil || direct == nil || len(tableRows(r, "uses")) != 3 {
		t.Fatal("wrong routes")
	}
	f := u["outbound"].(javaObject)
	api := u["api_model"].(javaObject)
	p := f["destination_provenance"].(javaObject)
	provenance := func(row javaObject) javaObject {
		return row["outbound"].(javaObject)["destination_provenance"].(javaObject)
	}
	origin := func(row javaObject) javaObject { return tableRows(provenance(row), "origins")[0] }
	path := origin(u)
	literal := path["source"].(javaObject)
	if f["contract_id"] != "java-spring-head-observation-v1" || api["id"] != f["contract_id"] || f["operation"] != "RestOperations.headForHeaders" || f["destination_origin"] != "constant" || literal["kind"] != "destination_literal" || len(tableRows(path, "transfers")) != 2 {
		t.Fatal("lost fixed observation")
	}
	findings := rowsBy(r, "findings", "use_id")
	first, second := findings[u["id"].(string)], findings[other["id"].(string)]
	if first == nil || second == nil || first["assessment_state"] != "not_run" {
		t.Fatal("missing independent observations")
	}
	firstContext, secondContext := rowsBy(u, "context", "kind"), rowsBy(other, "context", "kind")
	formal := tableRows(path, "transfers")[1]
	t.Run("formal in comment", func(t *testing.T) {
		span := formal["span"].(javaObject)
		start := strings.Index(source, "/*String data*/") + 2
		if formal["text"] != "String data" || span["start_byte"] != float64(start+len("String data*/ ")) {
			t.Fatal("expected the parameter after the comment")
		}
		changed := maps.Clone(formal)
		shifted := maps.Clone(span)
		shifted["start_byte"], shifted["end_byte"] = start, start+len("String data")
		changed["span"] = shifted
		rejectOutboundCopies(t, r, m, changed, formal, firstContext["parameter"])
	})
	// Model-only rendering does not alter a source citation. Neither reader
	// uses that optional rendering to interpret the observation.
	t.Run("model rendering", func(t *testing.T) {
		formal["model_text"] = "rendered string"
		defer delete(formal, "model_text")
		checkJavaPair(t, writeScanPair(t, scanJSON(t, r), m), 0)
		checkStandaloneJava(t, r, 0)
	})
	t.Run("forwarded operand inside comment", func(t *testing.T) {
		operand := p["operand"].(javaObject)
		span := operand["span"].(javaObject)
		start := strings.Index(source, "/*data*/ data") + len("/*data*/ ")
		if operand["text"] != "data" || span["start_byte"] != float64(start) || span["end_byte"] != float64(start+len("data")) {
			t.Fatalf("expected the identifier after the comment: %v", operand)
		}
		shifted := maps.Clone(span)
		comment := start - len("data*/ ")
		shifted["start_byte"], shifted["end_byte"] = comment, comment+len("data")
		javaHTTPReject(t, r, m, true)(operand, "span", shifted)
	})
	t.Run("different forwarded name", func(t *testing.T) {
		// The operand and call change together. The cited parameter stays data.
		sink := u["sink"].(javaObject)
		original := sink["text"]
		defer func() { sink["text"] = original }()
		sink["text"] = "client.headForHeaders(/*data*/ item)"
		javaHTTPReject(t, r, m, true)(p["operand"].(javaObject), "text", "item")
	})
	for _, tc := range []struct {
		name  string
		row   javaObject
		key   string
		value any
	}{
		{"forwarded operand text", p["operand"].(javaObject), "text", "item"},
		{"operand newline", p["operand"].(javaObject), "text", "da\na"},
		{"outer call text", u["sink"].(javaObject), "text", "client.headForHeaders(/*data*/ item)"},
		{"outer call role", u["sink"].(javaObject), "kind", "destination_operand"},
		{"outer call width", u["sink"].(javaObject), "text", "client.headForHeaders(/*data*/ data, more)"},
		{"handler text", firstContext["invoked_callable"], "text", strings.Replace(firstContext["invoked_callable"]["text"].(string), "first", "third", 1)},
		{"forwarded literal text", literal, "text", origin(other)["source"].(javaObject)["text"]},
		{"direct literal text", origin(direct)["source"].(javaObject), "text", `"https://other.invalid/"`},
		{"formal text", formal, "text", "String else"},
		{"binding text", tableRows(p, "binding")[0], "text", "remote.headForHeaders"},
		{"handler alone", secondContext["invoked_callable"], "span", firstContext["invoked_callable"]["span"]},
		{"earlier direct handler", rowsBy(direct, "context", "kind")["invoked_callable"], "span", secondContext["invoked_callable"]["span"]},
		{"formal inside signature", formal, "span", firstContext["helper_signature"]["span"]},
		{"owner", u, "invocation_context_id", other["invocation_context_id"]},
		{"entry", u, "entry_id", other["entry_id"]},
		{"source digest", literal, "sha256", strings.Repeat("a", 64)},
		{"API", api, "id", "python-http-v1"},
		{"library", api, "library", "requests"},
		{"operation", f, "operation", "requests.head"},
		{"contract", f, "contract_id", "python-http-v1"},
		{"missing facts", u, "outbound", nil},
		{"missing provenance", f, "destination_provenance", nil},
		{"origin", f, "destination_origin", "environment"},
		{"path origin", path, "origin", "configuration"},
		{"storage", path, "storage_key", "dest"},
		{"receiver", p, "binding", provenance(direct)["binding"]},
		{"field", tableRows(p, "binding")[1], "kind", "java_import"},
		{"operand", p, "operand", provenance(direct)["operand"]},
		{"path", p, "origins", provenance(other)["origins"]},
		{"literal", path, "source", origin(other)["source"]},
		{"transfers", path, "transfers", origin(other)["transfers"]},
		{"direct", origin(direct), "source", literal},
		{"status", u["assessment"].(javaObject), "status", "assessed"},
		{"protocol", u["assessment"].(javaObject), "question_version", "ssrf-v1"},
		{"grouping", first, "grouped_into", second["id"]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, exists := tc.row[tc.key]; !exists {
				defer delete(tc.row, tc.key)
			}
			javaHTTPReject(t, r, m, true)(tc.row, tc.key, tc.value)
		})
	}
}

const javaOutboundHelpers = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.client.RestOperations;
@RestController class Demo {
 private final RestOperations client;
 @GetMapping("/one") public void route() { a("x"); b("y"); }
 private void a(String unused) { client.headForHeaders("one"); }
 private void b(String unused) { client.headForHeaders("two"); }
}`

func TestJavaOutboundReceiptCallIdentity(t *testing.T) {
	r, m := javaHTTPBundle(t, javaOutboundHelpers, []string{"--entry", "Demo.java"})
	uses := tableRows(r, "uses")
	if len(uses) != 2 {
		t.Fatal("need two observations")
	}
	a, b := rowsBy(uses[0], "context", "kind"), rowsBy(uses[1], "context", "kind")
	if a["helper_call"]["text"] == b["helper_call"]["text"] {
		t.Fatal("need distinct helpers")
	}
	reject := javaHTTPReject(t, r, m, true)
	for _, kind := range []string{"helper_call", "helper_signature"} {
		t.Run(kind, func(t *testing.T) { reject(b[kind], "span", a[kind]["span"]) })
	}
	origin := uses[1]["outbound"].(javaObject)["destination_provenance"].(javaObject)
	binding := rowsBy(origin, "binding", "kind")
	if binding["helper_call"] == nil {
		t.Fatal("missing helper at the destination")
	}
	reject(binding["helper_call"], "span", a["helper_call"]["span"])
	t.Run("exchanged calls", func(t *testing.T) {
		rejectOutboundCopies(t, r, m, a["helper_call"], b["helper_call"], binding["helper_call"])
	})
}

func TestJavaOutboundReceiptVisits(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		sameHelper   bool
	}{
		{"duplicate visit", strings.Replace(javaOutboundHelpers, `b("y")`, `a("y")`, 1), true},
		{"wrong enclosing method", javaOutboundHelpers, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, m := javaHTTPBundle(t, tc.source, []string{"--entry", "Demo.java"})
			uses := tableRows(r, "uses")
			if len(uses) != 2 || uses[0]["id"] == uses[1]["id"] ||
				uses[0]["invocation_context_id"] != uses[1]["invocation_context_id"] {
				t.Fatal("expected two uses in one invocation")
			}
			// Use the earlier declaration so it also precedes the second sink.
			first := uses[0]["sink"].(javaObject)["span"].(javaObject)
			second := uses[1]["sink"].(javaObject)["span"].(javaObject)
			if first["start_byte"].(float64) > second["start_byte"].(float64) {
				slices.Reverse(uses)
			}
			a, b := rowsBy(uses[0], "context", "kind"), rowsBy(uses[1], "context", "kind")
			sameSink := maps.Equal(first, second)
			sameMethod := uses[0]["function_id"] == uses[1]["function_id"]
			if a["helper_call"]["text"] == b["helper_call"]["text"] ||
				sameMethod != tc.sameHelper || sameSink != tc.sameHelper {
				t.Fatal("unexpected calls or enclosing methods")
			}
			functions := rowsBy(r, "functions", "id")
			for i, use := range uses {
				fn := functions[use["function_id"].(string)]["span"].(javaObject)
				signature := rowsBy(use, "context", "kind")["helper_signature"]["span"].(javaObject)
				if fn["start_byte"] != signature["start_byte"] {
					t.Fatalf("use %d has the wrong signature", i)
				}
			}
			p := uses[1]["outbound"].(javaObject)["destination_provenance"].(javaObject)
			binding := rowsBy(p, "binding", "kind")
			// Preserve both copies of the helper relationship. Only the visit
			// or its enclosing method can expose the substitution.
			if !tc.sameHelper {
				maps.Copy(b["helper_signature"], a["helper_signature"])
				maps.Copy(binding["helper_signature"], a["helper_signature"])
			}
			rejectOutboundCopies(t, r, m, a["helper_call"], b["helper_call"], binding["helper_call"])
		})
	}
}

func TestJavaOutboundReceiptVisitControls(t *testing.T) {
	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.client.RestOperations;
@RestController class Demo {
 private final RestOperations client;
 @GetMapping("/one") public void route() { a("x"); a("x"); }
 private void a(String unused) { client.headForHeaders("one"); client.headForHeaders("two"); }
}`
	for _, tc := range []struct {
		name, source                 string
		uses, invocations, functions int
	}{
		{"two sinks per visit", source, 4, 1, 1},
		{"distinct invocations", strings.Replace(source, `a("x"); }`, `}
 @GetMapping("/two") public void other() { a("x"); }`, 1), 4, 2, 1},
		{"no saved function for long name", strings.ReplaceAll(source, "a(", strings.Repeat("a", 120)+"("), 4, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, m := javaHTTPBundle(t, tc.source, []string{"--entry", "Demo.java"})
			if len(tableRows(r, "uses")) != tc.uses || len(tableRows(r, "invocation_contexts")) != tc.invocations ||
				len(tableRows(r, "functions")) != tc.functions {
				t.Fatal("unexpected visits or enclosing methods")
			}
			for _, u := range tableRows(r, "uses") {
				_, linked := u["function_id"]
				if linked != (tc.functions != 0) {
					t.Fatal("unexpected function reference")
				}
			}
			slices.Reverse(r["uses"].([]any))
			slices.Reverse(r["findings"].([]any))
			checkJavaPair(t, writeScanPair(t, scanJSON(t, r), m), 0)
			checkStandaloneJava(t, r, 0)
		})
	}
}

func TestJavaOutboundReceiptLines(t *testing.T) {
	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.client.RestOperations;
@RestController class Demo {
 private final RestOperations client;
 @GetMapping("/one")
 public void route() { pass(
   "café/*x*///y"); }
 private void pass(
 String data) { client. /* 出 */ headForHeaders(
 data` + " " + `
 ); }
}`
	r, m := javaHTTPBundle(t, source, []string{"--entry", "Demo.java"})
	uses := tableRows(r, "uses")
	if len(uses) != 1 {
		t.Fatal("missing multiline destination")
	}
	u := uses[0]
	p := u["outbound"].(javaObject)["destination_provenance"].(javaObject)
	operand := p["operand"].(javaObject)
	span := operand["span"].(javaObject)

	shifted := maps.Clone(span)
	shifted["start_line"], shifted["end_line"] = 10, 10

	javaHTTPReject(t, r, m, true)(operand, "span", shifted)

	for _, tc := range []struct {
		name          string
		before, after string
	}{
		{"leading space", " ", ""},
		{"leading newline", "\n ", ""},
		{"trailing space", "", " "},
		{"trailing newline", "", " \n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := int(span["start_byte"].(float64)) - len(tc.before)
			end := int(span["end_byte"].(float64)) + len(tc.after)
			text := tc.before + "data" + tc.after
			if source[start:end] != text {
				t.Fatalf("unexpected source slice %q", source[start:end])
			}
			wider := maps.Clone(span)
			wider["start_byte"], wider["end_byte"] = start, end
			wider["start_line"] = strings.Count(source[:start], "\n") + 1
			wider["end_line"] = strings.Count(source[:end], "\n") + 1
			changed := maps.Clone(operand)
			changed["span"], changed["text"] = wider, text
			javaHTTPReject(t, r, m, true)(p, "operand", changed)
		})
	}
}

func TestJavaOutboundReceiptReceiver(t *testing.T) {
	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.client.RestOperations;
@RestController class Demo {
 private final RestOperations client;
 @GetMapping("/direct") public void direct() {
   client.headForHeaders(/* client.headForHeaders */ "https://one.invalid/");
 }
 @GetMapping("/forwarded") public void forwarded() { pass("https://two.invalid/"); }
 private void pass(String data) {
   client . /* (出) */ headForHeaders( // client . /* (出) */ headForHeaders
     data /* end */ );
 }
}`
	r, m := javaHTTPBundle(t, source, []string{"--entry", "Demo.java"})
	uses := tableRows(r, "uses")
	if len(uses) != 2 {
		t.Fatal("need both observations")
	}
	for _, u := range uses {
		p := u["outbound"].(javaObject)["destination_provenance"].(javaObject)
		name := "direct"
		if p["operand"].(javaObject)["text"] == "data" {
			name = "forwarded"
		}
		t.Run(name, func(t *testing.T) {
			sink := u["sink"].(javaObject)
			call := sink["text"].(string)
			start := int(sink["span"].(javaObject)["start_byte"].(float64))
			receiver := tableRows(p, "binding")[0]
			context := rowsBy(u, "context", "kind")["sink_binding"]
			text := receiver["text"].(string)
			span := receiver["span"].(javaObject)
			comment := strings.LastIndex(call, text)
			if !strings.HasPrefix(call, text+"(") || comment <= len(text) || source[start+comment:start+comment+len(text)] != text ||
				span["start_byte"] != float64(start) || span["end_byte"] != float64(start+len(text)) || context["text"] != text || !maps.Equal(context["span"].(javaObject), span) {
				t.Fatalf("expected the receiver at the start of %q and again inside a comment", call)
			}
			for _, tc := range []struct {
				name     string
				offset   int
				receiver string
				call     string
			}{
				{"comment", comment, text, call},
				{"prefix", 0, "client", call},
				{"other receiver", 0, strings.Replace(text, "client", "remote", 1), strings.Replace(call, "client", "remote", 1)},
				{"other method", 0, strings.Replace(text, "headForHeaders", "readForHeaders", 1), strings.Replace(call, "headForHeaders", "readForHeaders", 1)},
			} {
				t.Run(tc.name, func(t *testing.T) {
					defer func() { sink["text"] = call }()
					sink["text"] = tc.call
					loc := maps.Clone(span)
					loc["start_byte"], loc["end_byte"] = start+tc.offset, start+tc.offset+len(tc.receiver)
					changed := maps.Clone(receiver)
					changed["text"], changed["span"] = tc.receiver, loc
					rejectOutboundCopies(t, r, m, changed, context, receiver)
				})
			}
		})
	}
}

// The copies can agree with each other and still contradict the cited source.
func rejectOutboundCopies(t *testing.T, report, manifest, changed javaObject, copies ...javaObject) {
	t.Helper()
	for _, ref := range copies {
		old := maps.Clone(ref)
		defer maps.Copy(ref, old)
		maps.Copy(ref, changed)
	}
	t.Run("pair", func(t *testing.T) { checkJavaPair(t, writeScanPair(t, scanJSON(t, report), manifest), 1) })
	t.Run("standalone", func(t *testing.T) { checkStandaloneJava(t, report, 1) })
}

func TestJavaOutboundReceiptDeclarations(t *testing.T) {
	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.client.RestOperations;
@RestController class Demo {
 @Tag("client") private final RestOperations spare, /*client*/ client;
 @GetMapping("/one") public void route() { this.pass("one"); }
 @Tag("pass") private void pass(/*String data*/ String data) {
   this.client.headForHeaders(data);
 }
}`
	r, m := javaHTTPBundle(t, source, []string{"--entry", "Demo.java"})
	uses := tableRows(r, "uses")
	if len(uses) != 1 {
		t.Fatal("need the qualified forwarded observation")
	}
	u := uses[0]
	p := u["outbound"].(javaObject)["destination_provenance"].(javaObject)
	context, binding := rowsBy(u, "context", "kind"), rowsBy(p, "binding", "kind")
	for _, tc := range []struct {
		name, kind, old, replacement string
	}{
		{"field name", "java_field", "*/ client;", "*/ remote;"},
		{"field type", "java_field", "RestOperations", "RestTransports"},
		{"nonfinal field", "java_field", "final ", "      "},
		{"static field", "java_field", "private", "static "},
		{"foreign import", "java_import", "org.", "com."},
		{"helper target", "helper_call", "this.pass", "this.send"},
		{"helper qualifier", "helper_call", "this.pass", "that.pass"},
		{"helper visibility", "helper_signature", "private", "public "},
		{"helper name", "helper_signature", "void pass", "void send"},
		{"extra slot", "helper_signature", "/*String data*/", "String extra,  "},
		{"formal type", "helper_signature", "String data)", "Object data)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := maps.Clone(context[tc.kind])
			text := changed["text"].(string)
			if len(tc.old) != len(tc.replacement) || !strings.Contains(text, tc.old) {
				t.Fatalf("invalid substitution in %q", text)
			}
			changed["text"] = strings.Replace(text, tc.old, tc.replacement, 1)
			if tc.name == "formal type" {
				formal := tableRows(tableRows(p, "origins")[0], "transfers")[1]
				for _, ref := range []javaObject{formal, context["parameter"]} {
					old := ref["text"]
					defer func() { ref["text"] = old }()
					ref["text"] = "Object data"
				}
			}
			rejectOutboundCopies(t, r, m, changed, context[tc.kind], binding[tc.kind])
		})
	}
}

func TestJavaOutboundReceiptHelperLiteral(t *testing.T) {
	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
@RestController class Demo {
 private final org.springframework.web.client.RestOperations spare, client;
 @GetMapping("/one") public void route() { this.send("x", "y"); }
 final void send(String first, String second) { this.client.headForHeaders("fixed"); }
}`
	r, m := javaHTTPBundle(t, source, []string{"--entry", "Demo.java"})
	uses := tableRows(r, "uses")
	if len(uses) != 1 {
		t.Fatal("need the helper's own literal")
	}
	u := uses[0]
	p := u["outbound"].(javaObject)["destination_provenance"].(javaObject)
	origin := tableRows(p, "origins")[0]
	if origin["source"].(javaObject)["text"] != `"fixed"` || origin["transfers"] != nil || len(tableRows(p, "binding")) != 4 {
		t.Fatal("unexpected origin or binding")
	}
	context, binding := rowsBy(u, "context", "kind"), rowsBy(p, "binding", "kind")
	for _, tc := range []struct{ name, kind, text string }{
		{"qualified field", "java_field", "private final com.springframework.web.client.RestOperations spare, client;"},
		{"helper target", "helper_call", `this.pass("x", "y")`},
		{"helper qualifier", "helper_call", `that.send("x", "y")`},
		{"helper arity", "helper_call", `this.send("x"     )`},
		{"unused parameter", "helper_signature", "final void send(String first, Object second)"},
		{"missing caller input", "helper_call", `this.send(foo, "y")`},
		{"duplicate parameter", "helper_signature", "final void send(String second,String second)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := maps.Clone(context[tc.kind])
			if len(changed["text"].(string)) != len(tc.text) {
				t.Fatal("substitution changed width")
			}
			changed["text"] = tc.text
			rejectOutboundCopies(t, r, m, changed, context[tc.kind], binding[tc.kind])
		})
	}
}
