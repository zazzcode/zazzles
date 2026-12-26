package judge

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

func TestJavaRedirectRequest(t *testing.T) {
	const signature = `public void goTo(HttpServletResponse out, @RequestHeader("Next") String alias, @RequestHeader("next") String url, @RequestParam("other") String other)`
	const prefix = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RequestHeader;
import jakarta.servlet.http.HttpServletResponse;
@RestController class Demo {
 @GetMapping("/go")
 ` + signature + ` {
 `
	const suffix = `jump(out, url); }
 private void jump(HttpServletResponse response, String target) { response.sendRedirect(target); }
 private void check(String value) {}
}`
	for _, tc := range []struct{ name, prior, protection string }{
		{"plain", "", "raw"},
		{"other field", "check(other); ", "raw"},
		{"same field", "check(url); ", "unknown"},
		{"duplicate header", "check(alias); ", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, r := familyFixtureUse(t, map[string]string{"Demo.java": prefix + tc.prior + suffix}, "open_redirect_candidate")
			if len(r.Uses) != 1 || u.Components == nil || u.Redirect == nil || u.Redirect.ContractID != "java-servlet-redirect-v1" ||
				u.APIModel == nil || u.APIModel.ID != u.Redirect.ContractID || len(u.Redirect.Paths) != 1 || u.Redirect.Paths[0].Protection != tc.protection {
				t.Fatal("missing selected redirect or wrong destination protection")
			}
			request := javaRedirectPreview(t, u)
			index := javaRedirectEvidence(t, request, signature, tc.prior, tc.protection)
			checkJavaRedirectDecision(t, u, index, tc.protection, tc.name == "plain")
		})
	}
	t.Run("truncated signature", func(t *testing.T) {
		src := strings.Replace(prefix+suffix, "private void jump(", "private void jump(/*"+strings.Repeat("x", 4096)+"*/", 1)
		report, err := pipeline.Analyze(writeFixture(t, map[string]string{"Demo.java": src}), "Demo.java")
		if err != nil {
			t.Fatal(err)
		}
		if len(report.Uses) != 0 || !slices.ContainsFunc(report.Gaps, func(g analysis.Gap) bool { return g.Kind == "work_limit" }) {
			t.Fatal("truncated signature must leave a gap and no selected use")
		}
	})
}

func javaRedirectPreview(t *testing.T, u analysis.CandidateUse) []byte {
	t.Helper()
	client := Client{provider: "openai", model: "fixture-model"}
	trace, err := client.Preview(u)
	if err != nil {
		t.Fatal(err)
	}
	again, err := client.Preview(u)
	if err != nil || !bytes.Equal(trace.Request, again.Request) || trace.QuestionVersion != analysispacks.RedirectProtocol ||
		trace.RequestDigest != fmt.Sprintf("%x", sha256.Sum256(trace.Request)) || len(trace.Response) != 0 || u.Assessment.Status != "not_run" {
		t.Fatal("unexpected preview provenance", err)
	}
	var envelope struct {
		Input     string
		Questions []struct {
			Type, Name, Instructions string
			Choices                  []map[string]string
		}
	}
	if err := json.Unmarshal(trace.Request, &envelope); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"language.redirect.java", "api.java-servlet-redirect-v1", "sendRedirect"} {
		if !strings.Contains(envelope.Input, text) {
			t.Errorf("missing %q", text)
		}
	}
	// The OpenAI envelope carries the questions alongside the evidence in input.
	expected := requestQuestions(u, trace.Request)
	names := []string{"destination_control", "destination_restriction", "protection_coverage"}
	if len(envelope.Questions) != len(names) || len(envelope.Questions) != len(expected) {
		t.Fatalf("sent %d questions, decoder expects %d", len(envelope.Questions), len(expected))
	}
	for i, sent := range envelope.Questions {
		q := expected[i]
		if sent.Name != names[i] {
			t.Fatalf("question %d is %q, want %q", i, sent.Name, names[i])
		}
		if sent.Type != "choice" || sent.Name != q.name || sent.Instructions != q.instructions ||
			!slices.EqualFunc(sent.Choices, q.choices, maps.Equal[map[string]string]) {
			t.Fatalf("question %d differs from decoder: %+v", i, sent)
		}
	}
	return trace.Request
}

func javaRedirectEvidence(t *testing.T, request []byte, signature, prior, protection string) *wireIndex {
	t.Helper()
	bundle, err := requestUse(request)
	if err != nil {
		t.Fatal(err)
	}
	index, err := indexWire(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if len(index.chains) != 1 {
		t.Fatal(index.chains)
	}
	var chain []string
	for _, id := range index.chains[0] {
		chain = append(chain, index.evidence[id].text)
	}
	want := []string{`@RequestHeader("next") String url`, "url", "String target", "target", "response.sendRedirect(target)"}
	if !slices.Equal(chain, want) {
		t.Fatalf("destination chain %q, want %q", chain, want)
	}
	checkJavaRedirectWire(t, bundle, index, protection)
	roles := map[string][]string{}
	for _, raw := range bundle["evidence_coverage"].([]any) {
		row := raw.(map[string]any)
		if row["required"] != true {
			continue
		}
		name := row["role"].(string)
		if row["state"] != "supplied" {
			t.Fatal(row)
		}
		for _, ref := range row["evidence_refs"].([]any) {
			roles[name] = append(roles[name], index.evidence[ref.(string)].text)
		}
	}
	for role, expected := range map[string][]string{
		"input_source": {want[0]}, "redirect_operand": {"target"},
		"sink_binding":     {"response.sendRedirect", "HttpServletResponse out", "out", "HttpServletResponse response", "import jakarta.servlet.http.HttpServletResponse;"},
		"invoked_callable": {`@GetMapping("/go")` + "\n " + signature},
		"control_flow":     {want[4]},
	} {
		if role == "control_flow" && protection == "unknown" {
			expected = append(expected, strings.TrimSuffix(prior, "; "))
		}
		for _, text := range expected {
			if !slices.Contains(roles[role], text) {
				t.Errorf("%s: missing %q in %q", role, text, roles[role])
			}
		}
	}
	for _, text := range []string{"jump(out, url)", "private void jump(HttpServletResponse response, String target)"} {
		found := false
		for _, item := range index.evidence {
			if item.file == "Demo.java" && item.text == text {
				found = true
			}
		}
		if !found {
			t.Errorf("missing %q", text)
		}
	}
	return index
}

func checkJavaRedirectDecision(t *testing.T, u analysis.CandidateUse, index *wireIndex, protection string, plain bool) {
	t.Helper()
	if protection == "unknown" {
		foundPrior := false
		for _, g := range index.gaps {
			if g.kind == "java_redirect_prior_call" && g.file == "Demo.java" {
				foundPrior = true
			}
		}
		if !foundPrior || !slices.ContainsFunc(u.Completeness.Blockers, func(g analysis.Gap) bool { return g.Kind == "java_redirect_prior_call" }) {
			t.Fatal("prior call gap lost")
		}
		checkJavaRedirectBlocked(t, u)
	} else if len(u.Completeness.Blockers) != 0 {
		t.Fatal("unrelated field blocked destination")
	}
	if plain {
		checkJavaRedirectOrigin(t, u)
		a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.RedirectProtocol, Answers: map[string]string{"destination_control": "full_url", "destination_restriction": "none", "protection_coverage": "complete"}}
		applyPolicy(u, &a)
		if a.FindingStatus != "confirmed_vulnerability" || len(a.BlockingGaps) != 0 {
			t.Fatal(a)
		}
		gap := analysis.Gap{Kind: "source_gap", At: u.Sink.Span, Detail: "Missing destination source"}
		u.Completeness.Blockers = []analysis.Gap{gap}
		u.Completeness.Coverage = []analysis.Gap{gap}
		checkJavaRedirectBlocked(t, u)
	}
}

func checkJavaRedirectWire(t *testing.T, bundle map[string]any, index *wireIndex, protection string) {
	t.Helper()
	var wire struct {
		Invocation struct {
			Kind   string `json:"entry_kind"`
			Inputs []struct {
				Parameter, Role string
				Projection      []string
				Origin          []string `json:"origin_evidence"`
			}
		}
		Dependencies []struct {
			Slot string `json:"sink_slot"`
		}
		Redirect analysis.RedirectFacts
	}
	raw, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	if wire.Invocation.Kind != "http" || len(wire.Invocation.Inputs) != 3 || len(wire.Dependencies) != 1 || wire.Dependencies[0].Slot != "destination" {
		t.Fatal("unexpected input or slot")
	}
	header := wire.Invocation.Inputs[1]
	if header.Parameter != "url" || header.Role != "http.header" || !slices.Equal(header.Projection, []string{"next"}) || !slices.Equal(header.Origin, index.chains[0][:1]) {
		t.Fatal("wrong destination input", header)
	}
	facts := wire.Redirect
	if facts.ContractID != "java-servlet-redirect-v1" || facts.Operation != "HttpServletResponse.sendRedirect" ||
		facts.DestinationOrigin != analysis.DestinationRequest || len(facts.Paths) != 1 || facts.Paths[0].Dependency != 0 ||
		facts.Paths[0].Operand != "destination" || facts.Paths[0].Protection != protection {
		t.Fatal("wrong redirect facts", facts)
	}
}

func checkJavaRedirectBlocked(t *testing.T, u analysis.CandidateUse) {
	t.Helper()
	a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.RedirectProtocol, Answers: map[string]string{"destination_control": "full_url", "destination_restriction": "host_allowlist", "protection_coverage": "complete"}}
	applyPolicy(u, &a)
	if a.FindingStatus != "needs_evidence" || len(a.BlockingGaps) == 0 {
		t.Fatal(a)
	}
}

func TestJavaRedirectGrowth(t *testing.T) {
	const header = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import jakarta.servlet.http.HttpServletResponse;
@RestController class C {
 @GetMapping("/one") public void route(@RequestParam("target") String a, HttpServletResponse out) {
 `
	const tail = `} private void jump(HttpServletResponse out, String value){ out.sendRedirect(value); } }`
	for _, n := range []int{1, 32, 128} {
		raw := header + strings.Repeat("jump(out,a);", n) + tail
		r, err := pipeline.Analyze(writeFixture(t, map[string]string{"C.java": raw}), "C.java")
		if err != nil || len(r.Uses) != n || len(r.Gaps) > 0 {
			t.Fatalf("calls %d uses %d gaps %v err %v", n, len(r.Uses), r.Gaps, err)
		}
		seen := map[string]bool{}
		size := 0
		for i, u := range r.Uses {
			if seen[u.ID] || u.Redirect == nil || len(u.Redirect.Paths) != 1 || (u.Redirect.Paths[0].Protection == "unknown") != (i > 0) {
				t.Fatalf("call %d lost identity or prior path", i)
			}
			seen[u.ID] = true
			client := Client{provider: "openai", model: "fixture-model"}
			trace, err := client.Preview(u)
			if err != nil || len(trace.Request) == 0 || trace.RequestBytes != len(trace.Request) || trace.HTTPStatus != 0 || len(trace.Response) > 0 || client.http != nil {
				t.Fatal(i, err)
			}
			size += trace.RequestBytes
		}
		t.Logf("%d distinct calls, %d preview bytes", n, size)
	}
}

func checkJavaRedirectOrigin(t *testing.T, u analysis.CandidateUse) {
	t.Helper()
	if destinationStart(u) {
		t.Fatal("known HTTP header treated as a path")
	}
	for _, change := range []string{"missing", "caller", "entry", "field", "role", "projection", "duplicate", "unknown"} {
		v := u
		ctx := *u.InvocationFacts
		ctx.Inputs = slices.Clone(ctx.Inputs)
		v.InvocationFacts = &ctx
		switch change {
		case "missing":
			v.InvocationFacts = nil
		case "caller":
			ctx.ID += "x"
		case "entry":
			ctx.EntryID += "x"
		case "field":
			ctx.Inputs[1].Origin = ctx.Inputs[0].Origin
		case "role":
			ctx.Inputs[1].Role = "http.path"
		case "projection":
			ctx.Inputs[1].Projection = nil
		case "duplicate":
			ctx.Inputs = append(ctx.Inputs, ctx.Inputs[1])
		case "unknown":
			ctx.Inputs[1].Origin.Kind = "unknown"
		}
		if !destinationStart(v) {
			t.Errorf("%s lost the question about a possible request path", change)
		}
	}
}
