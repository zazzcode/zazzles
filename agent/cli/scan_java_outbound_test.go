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
	// Model-only rendering does not alter a source citation. Neither reader
	// uses that optional rendering to interpret the observation.
	t.Run("model rendering", func(t *testing.T) {
		formal["model_text"] = "rendered string"
		defer delete(formal, "model_text")
		checkJavaPair(t, writeScanPair(t, scanJSON(t, r), m), 0)
		checkStandaloneJava(t, r, 0)
	})
	for _, tc := range []struct {
		name  string
		row   javaObject
		key   string
		value any
	}{
		{"outer call role", u["sink"].(javaObject), "kind", "destination_operand"},
		{"outer call text", u["sink"].(javaObject), "text", u["sink"].(javaObject)["text"].(string) + " "},
		{"outer call range", u["sink"].(javaObject), "span", widerSpan(u["sink"].(javaObject))},
		{"operand text", p["operand"].(javaObject), "text", "dat"},
		{"operand range", p["operand"].(javaObject), "span", widerSpan(p["operand"].(javaObject))},
		{"handler text", firstContext["invoked_callable"], "text", firstContext["invoked_callable"]["text"].(string) + " "},
		{"handler range", firstContext["invoked_callable"], "span", widerSpan(firstContext["invoked_callable"])},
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
	operand := uses[0]["outbound"].(javaObject)["destination_provenance"].(javaObject)["operand"].(javaObject)
	if operand["text"] != "data" || operand["span"].(javaObject)["start_line"] != float64(11) {
		t.Fatalf("unexpected operand: %v", operand)
	}
	acceptJavaOutbound(t, r, m)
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
		})
	}
	acceptJavaOutbound(t, r, m)
}

// Both readers accept what the Java reader wrote, as a pair and alone.
func acceptJavaOutbound(t *testing.T, report, manifest javaObject) {
	t.Helper()
	checkJavaPair(t, writeScanPair(t, scanJSON(t, report), manifest), 0)
	checkStandaloneJava(t, report, 0)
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
	acceptJavaOutbound(t, r, m)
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
	acceptJavaOutbound(t, r, m)
}

// One byte more than the excerpt of the record holds.
func widerSpan(row javaObject) javaObject {
	span := maps.Clone(row["span"].(javaObject))
	span["end_byte"] = span["end_byte"].(float64) + 1
	return span
}
