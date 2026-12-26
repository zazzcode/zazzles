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

const (
	javaDecoderImport = "import com.thoughtworks.xstream.XStream;"
	javaDecoderField  = "private final XStream reader;"
	javaDecoderHelper = "private void relay(String data)"
	javaDecoderSink   = "this.reader.fromXML(data)"
	javaDecoderQuery  = `@RequestParam("q") String clé`
	javaDecoderRoute  = `@GetMapping("/one") public void route(` + javaDecoderQuery + `, @RequestHeader("Name") String nom)`
	javaDecoderPrefix = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RequestHeader;
` + javaDecoderImport + "\n@RestController class C {\n" + javaDecoderField + "\n" + javaDecoderHelper + " { " + javaDecoderSink + "; }\n" + javaDecoderRoute + " {\n"
	javaDecoderCall = "relay(clé)"
)

func TestJavaDeserializationRequest(t *testing.T) {
	for _, tc := range []struct{ name, prior, protection string }{
		{"query", "", "raw"},
		{"other field", "check(nom)", "raw"},
		{"same field", "check(clé)", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := javaDecoderPrefix
			if tc.prior != "" {
				src += tc.prior + ";\n"
			}
			src += javaDecoderCall + "; } private void check(String value) {} }"
			u, r := familyFixtureUse(t, map[string]string{"C.java": src}, analysis.DeserializationKind)
			if len(r.Uses) != 1 || u.Components == nil || u.Components.Failure != "" || u.Completeness == nil || u.APIModel == nil || u.APIModel.ID != "java-xstream-string-v1" || u.APIModel.Library != "com.thoughtworks.xstream.XStream" {
				t.Fatal("wrong decoder selection", u.Components)
			}
			request := javaDecoderPreview(t, u)
			if !bytes.Equal(request, javaDecoderPreview(t, u)) {
				t.Fatal("unstable preview")
			}
			bundle := checkJavaDecoderQuestions(t, request, u)
			checkJavaDecoderEvidence(t, bundle, u, tc.prior, tc.protection)
			for _, answers := range []map[string]string{
				{"deserialization_exposure": "vulnerable", "integrity_control": "none", "class_restriction": "none", "protection_coverage": "incomplete"},
				{"deserialization_exposure": "protected", "integrity_control": "verified_before_decode", "class_restriction": "adequate", "protection_coverage": "complete"},
			} {
				a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.DeserializationProtocol, Answers: answers}
				applyPolicy(u, &a)
				if a.FindingStatus != "needs_evidence" || a.Protection != "uncertain" || len(a.BlockingGaps) == 0 {
					t.Fatal(a)
				}
				if !slices.ContainsFunc(a.BlockingGaps, func(g analysis.Gap) bool {
					if answers["deserialization_exposure"] == "vulnerable" {
						return g.Kind == "deserialization_capability_unresolved" && strings.Contains(g.Detail, "version_unknown")
					}
					return g.Kind == "deserialization_answers_inconsistent"
				}) {
					t.Fatal("missing blocker", a)
				}
			}
		})
	}
}

func javaDecoderPreview(t *testing.T, u analysis.CandidateUse) []byte {
	t.Helper()
	client := Client{provider: "openai", model: "fixture-model"}
	trace, err := client.Preview(u)
	if err != nil || trace.QuestionVersion != "deserialization-components-v1" || trace.RequestBytes != len(trace.Request) || len(trace.Request) == 0 || trace.RequestDigest != fmt.Sprintf("%x", sha256.Sum256(trace.Request)) || len(trace.EvidenceOmissions) != 0 || len(trace.Response) != 0 || trace.HTTPStatus != 0 || u.Assessment.Status != "not_run" {
		t.Fatal("invalid preview", err)
	}
	return trace.Request
}

func checkJavaDecoderQuestions(t *testing.T, request []byte, u analysis.CandidateUse) map[string]any {
	t.Helper()
	var envelope struct {
		Input     string
		Questions []struct {
			Type, Name, Instructions string
			Choices                  []map[string]string
		}
	}
	if err := json.Unmarshal(request, &envelope); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"language.deserialization.java", "api." + u.APIModel.ID, u.APIModel.Library, u.APIModel.Semantics, "XStream.fromXML"} {
		if text == "" || !strings.Contains(envelope.Input, text) {
			t.Errorf("missing %q", text)
		}
	}
	names := []string{"deserialization_exposure", "integrity_control", "class_restriction", "protection_coverage"}
	expected := interpreterComponentQuestions("deserialization")
	if len(envelope.Questions) != len(names) || len(expected) != len(names) {
		t.Fatal("wrong question count")
	}
	for i, sent := range envelope.Questions {
		q := expected[i]
		if sent.Type != "choice" || sent.Name != names[i] || sent.Name != q.name || sent.Instructions != q.instructions || !slices.EqualFunc(sent.Choices, q.choices, maps.Equal[map[string]string]) {
			t.Fatalf("question %d differs: %+v", i, sent)
		}
	}
	bundle, err := requestUse(request)
	if err != nil {
		t.Fatal(err)
	}
	return bundle
}

func checkJavaDecoderEvidence(t *testing.T, bundle map[string]any, u analysis.CandidateUse, prior, protection string) {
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
		Deserialization analysis.DeserializationFacts
		API             *analysis.APIModel `json:"api_model"`
	}
	raw, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	f := wire.Deserialization
	if wire.API == nil || wire.API.ID != u.APIModel.ID || wire.API.Library != u.APIModel.Library || wire.API.Reference != u.APIModel.Reference {
		t.Fatal("wrong API binding", wire.API)
	}
	if f.Operation != "XStream.fromXML" || f.ContractID != u.APIModel.ID || f.Capability != analysis.DeserializationUnresolved || f.OptionGap != "version_unknown" || f.Option != "" || f.Version != "" || len(f.Controls) != 0 || len(f.Paths) != 1 || f.Paths[0].Dependency != 0 || f.Paths[0].Operand != "data" || f.Paths[0].Protection != protection || len(f.Paths[0].Controls) != 0 {
		t.Fatal("wrong decoder facts", f)
	}
	index, err := indexWire(bundle)
	if err != nil {
		t.Fatal(err)
	}
	deps := wire.Dependencies
	if len(deps) != 1 || deps[0].Slot != "data" || len(index.chains) != 1 {
		t.Fatal("wrong dependency", deps)
	}
	chain := index.chains[0]
	var texts []string
	for _, ref := range chain {
		texts = append(texts, index.evidence[ref].text)
	}
	if !slices.Equal(texts, []string{javaDecoderQuery, "clé", "String data", "data", javaDecoderSink}) || chain[4] != index.sink || index.evidence[chain[3]].kind != "deserialization_operand" {
		t.Fatal("wrong transfer", texts)
	}
	inv := wire.Invocation
	if inv.Kind != "http" || len(inv.Inputs) != 2 {
		t.Fatal("wrong invocation", inv)
	}
	input := inv.Inputs[0]
	if input.Parameter != "clé" || input.Role != "http.query" || !slices.Equal(input.Projection, []string{"q"}) || !slices.Equal(input.Origin, chain[:1]) {
		t.Fatal("wrong request origin", input)
	}
	roles := map[string][]string{
		"input_source": {javaDecoderQuery}, "sink_binding": {"this.reader.fromXML", javaDecoderField, javaDecoderImport},
		"invoked_callable": {javaDecoderRoute}, "control_flow": {javaDecoderSink, javaDecoderCall, javaDecoderHelper}, "deserialization_operand": {"data"},
	}
	gaps := map[string]analysis.Span{"java_deserialization_type_policy": u.Sink.Span}
	if protection == "unknown" {
		roles["control_flow"] = append(roles["control_flow"], prior)
		idx := slices.IndexFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == "prior_call" && e.Text == prior })
		if idx < 0 {
			t.Fatal("missing prior call")
		}
		gaps["java_deserialization_prior_call"] = u.Context[idx].Span
	}
	for _, raw := range bundle["evidence_coverage"].([]any) {
		row := raw.(map[string]any)
		if row["required"] != true {
			continue
		}
		role := row["role"].(string)
		if row["state"] != "supplied" {
			t.Fatal(row)
		}
		want, ok := roles[role]
		if !ok {
			continue
		}
		var got []string
		for _, ref := range row["evidence_refs"].([]any) {
			item := index.evidence[ref.(string)]
			if item.file != "C.java" {
				t.Fatal(item)
			}
			got = append(got, item.text)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s got %q want %q", role, got, want)
		}
		delete(roles, role)
	}
	if len(roles) != 0 {
		t.Fatal("missing roles", roles)
	}
	for kind, span := range gaps {
		if !slices.ContainsFunc(u.Completeness.Blockers, func(g analysis.Gap) bool { return g.Kind == kind && g.At == span }) ||
			!slices.ContainsFunc(slices.Collect(maps.Values(index.gaps)), func(g wireItem) bool {
				return g.kind == kind && g.file == span.File && g.start == span.StartLine && g.end == span.EndLine
			}) {
			t.Errorf("missing %s", kind)
		}
	}
}

func TestJavaDeserializationRequestGrowth(t *testing.T) {
	for _, n := range []int{1, 32, 128} {
		src := javaDecoderPrefix + strings.Repeat(javaDecoderCall+";\n", n) + "} }"
		r, err := pipeline.Analyze(writeFixture(t, map[string]string{"C.java": src}), "C.java")
		if err != nil || len(r.Uses) != n || len(r.Gaps) != 0 {
			t.Fatalf("%d calls: %d uses, %v gaps, %v", n, len(r.Uses), r.Gaps, err)
		}
		seen := map[string]bool{}
		size := 0
		for i, u := range r.Uses {
			if seen[u.ID] || u.Deserialization == nil || len(u.Deserialization.Paths) != 1 || (u.Deserialization.Paths[0].Protection == "unknown") != (i > 0) {
				t.Fatal("wrong identity or path", i)
			}
			seen[u.ID] = true
			size += len(javaDecoderPreview(t, u))
		}
		t.Logf("%d calls, %d preview bytes", n, size)
	}
}
