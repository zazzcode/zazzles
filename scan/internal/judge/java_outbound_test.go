package judge

import (
	"bytes"
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/langjava"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

func TestJavaOutboundObservation(t *testing.T) {
	const src = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.client.RestOperations;
import javax.script.ScriptEngine;
@RestController class C {
 private final RestOperations client;
 private final ScriptEngine engine;
 @GetMapping("/fixed") public void fixed() { relay("https://one.invalid/"); }
 @GetMapping("/dynamic") public void dynamic(@RequestParam("target") String input) { relay(input); }
 @GetMapping("/script") public void script(@RequestParam("code") String text) { engine.eval(text); }
 private void relay(String target) { client.headForHeaders(target); }
}`
	const kind = "outbound_http_candidate"
	script, r := familyFixtureUse(t, map[string]string{"C.java": src}, "code_execution_candidate")
	for _, tc := range []struct {
		name  string
		opts  ScheduleOptions
		calls int
	}{
		{"all", ScheduleOptions{}, 1},
		{"only outbound", ScheduleOptions{OnlyFamilies: []string{"outbound"}}, 0},
		{"skip outbound", ScheduleOptions{SkippedFamilies: []string{"outbound"}}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := &requestRecorder{}
			c := &Client{provider: "openai", model: "fixture-model", endpoint: "https://judge.invalid/", http: &http.Client{Transport: rec}}
			ctx := context.Background()
			if len(requestQuestions(script, nil)) == 0 {
				t.Fatal("missing script questions")
			}
			preview, err := c.Preview(script)
			if err != nil || preview.RequestBytes == 0 {
				t.Fatal(err)
			}
			report := &analysis.AnalysisReport{Uses: append([]analysis.CandidateUse(nil), r.Uses...)}
			tc.opts.Limit = 2
			c.AssessScheduled(ctx, report, tc.opts)
			if len(rec.sent) != tc.calls || tc.calls == 1 && !bytes.Equal(rec.sent[0], preview.Request) {
				t.Fatalf("unexpected submissions: %d", len(rec.sent))
			}
			count := 0
			for _, u := range report.Uses {
				if u.Kind != kind {
					continue
				}
				count++
				if u.EntryFacts == nil || u.EntryFacts.HTTP == nil || u.EntryFacts.HTTP.Path != "/fixed" || u.Components == nil || u.Components.Pack.ID != "pack.outbound" || u.Components.Failure != "" {
					t.Fatal(u)
				}
				checkJavaOutboundNoQuestions(t, c, u)
				a := u.Assessment
				if a.Status != "not_run" || a.QuestionVersion != "" || a.RequestDigest != "" || len(a.Answers) != 0 || (a.Reason == analysispacks.OutboundNotAssessed) != (len(tc.opts.SkippedFamilies) == 0) {
					t.Fatal(a)
				}
			}
			if len(rec.sent) != tc.calls || count != 1 || len(report.Uses) != 2 {
				t.Fatalf("observations=%d uses=%d calls=%d", count, len(report.Uses), len(rec.sent))
			}
		})
	}
}

func checkJavaOutboundNoQuestions(t *testing.T, c *Client, u analysis.CandidateUse) {
	t.Helper()
	if AssessableUse(u) || analysispacks.ProtocolFor(u.Kind) != "" {
		t.Fatal("observation exposed questions")
	}
	p, err := c.Preview(u)
	if err == nil || p.RequestBytes != 0 || len(p.Request) != 0 || p.RequestDigest != "" || p.QuestionVersion != "" {
		t.Fatal("unexpected preview", p)
	}
	a, trace := c.AssessTrace(context.Background(), u)
	if a.Status != "not_run" || a.Reason != analysispacks.OutboundNotAssessed || a.QuestionVersion != "" || a.RequestDigest != "" || len(a.Answers) != 0 || trace.RequestBytes != 0 || len(trace.Request) != 0 || trace.RequestDigest != "" || trace.QuestionVersion != "" {
		t.Fatal(a, trace)
	}
}

func TestJavaOutboundNoRequestGrowth(t *testing.T) {
	const head = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.client.RestOperations;
@RestController class C {
 private final RestOperations client;
 private void relay(String target) { client.headForHeaders(target); }
 @GetMapping("/fixed") public void fixed() { `
	for _, form := range []string{"relay", "client.headForHeaders"} {
		for _, n := range []int{1, 32, 128} {
			source := head + strings.Repeat(form+`("https://example.invalid/");`, n) + " } }"
			_, r := familyFixtureUse(t, map[string]string{"C.java": source}, "outbound_http_candidate")
			if len(r.Uses) != n {
				t.Fatal(len(r.Uses), n)
			}
			rec := &requestRecorder{}
			c := &Client{provider: "openai", model: "fixture-model", endpoint: "https://judge.invalid/", http: &http.Client{Transport: rec}}
			for _, u := range r.Uses {
				checkJavaOutboundNoQuestions(t, c, u)
			}
			c.AssessScheduled(context.Background(), r, ScheduleOptions{Limit: n})
			if len(rec.sent) != 0 {
				t.Fatal("observation submitted")
			}
			t.Logf("%s %d calls, 0 preview bytes, 0 submissions", form, n)
		}
	}
}

// A fixed destination in the same handler must leave its earlier decision intact.
func TestJavaOutboundPreservesScriptRequest(t *testing.T) {
	const src = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.client.RestOperations;
import javax.script.ScriptEngine;
@RestController class C {
 private final RestOperations client;
 private final ScriptEngine engine;
 @GetMapping("/both") public void script(@RequestParam("code") String text) {
  engine.eval(text);
  CALL("https://fixed.invalid/");
 }
 private void relay(String target) { client.headForHeaders(target); }
}`
	for _, form := range []string{"client.headForHeaders", "relay"} {
		t.Run(form, func(t *testing.T) {
			root := writeFixture(t, map[string]string{"C.java": strings.Replace(src, "CALL", form, 1)})
			before, old := javaScriptWithOutbound(t, root, false)
			after, current := javaScriptWithOutbound(t, root, true)
			if before.InvocationContextID != after.InvocationContextID || before.ID != after.ID {
				t.Errorf("invocation %s -> %s, script %s -> %s", before.InvocationContextID, after.InvocationContextID, before.ID, after.ID)
			}
			if !slices.Equal(before.InvocationFacts.Controls, after.InvocationFacts.Controls) {
				t.Errorf("shared controls changed from %d to %d", len(before.InvocationFacts.Controls), len(after.InvocationFacts.Controls))
			}
			if !bytes.Equal(old.Request, current.Request) {
				t.Errorf("script request changed from %d to %d bytes", old.RequestBytes, current.RequestBytes)
			}
		})
	}
}

func javaScriptWithOutbound(t *testing.T, root string, include bool) (analysis.CandidateUse, DecisionTrace) {
	t.Helper()
	inv := parse.Inventory{Root: root, Files: []walk.File{{Path: "C.java", Language: lang.Java}}}
	r, _, err := langjava.RunWithRegistrations(inv, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Uses) != 2 || r.Uses[0].Kind != "code_execution_candidate" || r.Uses[1].Kind != "outbound_http_candidate" {
		t.Fatal("expected a script use followed by a fixed observation")
	}
	// Use fresh reports because finalization mutates shared invocation evidence.
	if !include {
		r.Uses = r.Uses[:1]
	}
	if err := parse.FinalizeEntries(r); err != nil {
		t.Fatal(err)
	}
	script := r.Uses[0]
	if include && script.InvocationContextID != r.Uses[1].InvocationContextID {
		t.Fatal("expected both uses in the same invocation")
	}
	analysispacks.Attach(&script)
	c := &Client{provider: "openai", model: "fixture-model"}
	preview, err := c.Preview(script)
	if err != nil || len(preview.Request) == 0 {
		t.Fatalf("empty script preview: %v", err)
	}
	return script, preview
}
