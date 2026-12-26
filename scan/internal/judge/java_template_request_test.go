package judge

import (
	"maps"

	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

const (
	javaTemplateImport = "import com.github.jknack.handlebars.Handlebars;"
	javaTemplateField  = "private final Handlebars pages;"
	javaTemplateSink   = "this.pages.compileInline(/* café */ texte)"
)

func javaTemplatePrefix() string {
	return strings.NewReplacer(javaCodeImport, javaTemplateImport, javaCodeField, javaTemplateField, javaCodeSink, javaTemplateSink).Replace(javaCodePrefix)
}

func TestJavaTemplateRequest(t *testing.T) {
	for _, tc := range []struct{ name, prior, protection string }{
		{"query", "", "raw"},
		{"other field", "check(nom)", "raw"},
		{"same field", "check(clé)", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := javaTemplatePrefix()
			if tc.prior != "" {
				src += tc.prior + ";\n"
			}
			src += javaCodeCall + "; } private void check(String value) {} }"
			u, r := familyFixtureUse(t, map[string]string{"C.java": src}, "template_injection_candidate")
			if len(r.Uses) != 1 || u.XSS != nil || u.Code == nil || u.Code.Operation != "Handlebars.compileInline" ||
				u.Code.ExecutionContext != "template_engine" || u.Code.ContractID != "java-handlebars-inline-v1" ||
				u.APIModel == nil || u.APIModel.ID != u.Code.ContractID || u.Components == nil ||
				len(u.Code.Paths) != 1 || u.Code.Paths[0].Protection != tc.protection {
				t.Fatal("unexpected template selection", u.Code)
			}
			request := javaCodePreview(t, u)
			bundle, index := javaCodeQuestions(t, u, request)
			api := bundle["api_model"].(map[string]any)
			if api["id"] != u.Code.ContractID || api["library"] != "com.github.jknack.handlebars.Handlebars" || api["semantics"] != u.APIModel.Semantics {
				t.Fatal("wrong compiler contract", api)
			}
			for _, term := range []string{"compileInline(String)", "template source", "named resource", "applying data", "no evidence"} {
				if !strings.Contains(u.APIModel.Semantics, term) || !bytes.Contains(request, []byte(term)) {
					t.Errorf("missing compiler distinction %q", term)
				}
			}
			if bytes.Contains(request, []byte("api.java-script-engine-v1")) || bytes.Contains(request, []byte("ScriptEngine.eval")) || bundle["xss"] != nil {
				t.Fatal("unrelated operation in compiler request")
			}
			roles := map[string][]string{
				"input_source": {javaCodeQuery}, "sink_binding": {"this.pages.compileInline", javaTemplateField, javaTemplateImport},
				"invoked_callable": {javaCodeRoute}, "control_flow": {"this.pages.compileInline( texte)"}, "code_operand": {"texte"},
			}
			if tc.protection == "unknown" {
				roles["control_flow"] = append([]string{tc.prior}, roles["control_flow"]...)
			}
			javaCodeEvidence(t, bundle, index, maps.Clone(roles), []string{javaCodeQuery, "clé", "String texte", "texte", "this.pages.compileInline( texte)"}, javaCodeCall, javaCodeHelper)
			if tc.protection == "unknown" {
				if !slices.ContainsFunc(u.Completeness.Blockers, func(g analysis.Gap) bool { return g.Kind == "java_template_prior_call" }) || !slices.ContainsFunc(slices.Collect(maps.Values(index.gaps)), func(g wireItem) bool { return g.kind == "java_template_prior_call" && g.file == "C.java" }) {
					t.Fatal("missing prior call gap")
				}
				javaCodeDecision(t, u, "none", "incomplete", "needs_evidence")
				javaCodeDecision(t, u, "allowlist_grammar", "complete", "needs_evidence")
				return
			}
			if len(u.Completeness.Blockers) != 0 || len(index.gaps) != 0 {
				t.Fatal("unexpected gap")
			}
			javaCodeDecision(t, u, "none", "incomplete", "confirmed_vulnerability")
			for role := range roles {
				missing := u
				c := *u.Completeness
				c.Evidence = maps.Clone(c.Evidence)
				delete(c.Evidence, role)
				missing.Completeness = &c
				a := javaCodeDecision(t, missing, "allowlist_grammar", "complete", "needs_evidence")
				if !slices.ContainsFunc(a.BlockingGaps, func(g analysis.Gap) bool { return g.Kind == "code_evidence_missing" && g.Detail == role }) {
					t.Errorf("missing blocker for %s", role)
				}
			}
		})
	}
}

func TestJavaTemplateRequestSibling(t *testing.T) {
	src := javaTemplateImport + "\n" + strings.Replace(javaCodePrefix, javaCodeField, javaCodeField+"\n"+javaTemplateField, 1) + javaCodeCall + "; this.pages.compileInline(nom); } }"
	script, r := familyFixtureUse(t, map[string]string{"C.java": src}, "code_execution_candidate")
	request := javaCodePreview(t, script)
	if bytes.Contains(request, []byte("api.java-handlebars-inline-v1")) || bytes.Contains(request, []byte("inline template source")) {
		t.Fatal("template contract leaked into script request")
	}
	javaCodeQuestions(t, script, request)
	if len(r.Uses) != 2 || !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool {
		return u.Kind == "template_injection_candidate" && u.InvocationContextID == script.InvocationContextID && len(u.Dependencies) == 1 && u.Dependencies[0].Source.Text == javaCodeHeader
	}) {
		t.Fatal("missing sibling")
	}
	for _, f := range r.Findings {
		if len(f.LinkedUseIDs) != 0 {
			t.Fatal("unexpected linked operation", f.LinkedUseIDs)
		}
	}
}

func TestJavaTemplateRequestGrowth(t *testing.T) {
	for _, n := range []int{1, 32, 128} {
		src := javaTemplatePrefix() + strings.Repeat(javaCodeCall+";\n", n) + "} }"
		r, err := pipeline.Analyze(writeFixture(t, map[string]string{"C.java": src}), "C.java")
		if err != nil || len(r.Uses) != n || len(r.Gaps) != 0 {
			t.Fatalf("%d calls: %d uses, %v gaps, %v", n, len(r.Uses), r.Gaps, err)
		}
		seen := map[string]bool{}
		size := 0
		for i, u := range r.Uses {
			if seen[u.ID] || u.Kind != "template_injection_candidate" || u.Code == nil || len(u.Code.Paths) != 1 || (u.Code.Paths[0].Protection == "unknown") != (i > 0) {
				t.Fatal("wrong identity or path", i)
			}
			seen[u.ID] = true
			size += len(javaCodePreview(t, u))
		}
		t.Logf("%d calls, %d preview bytes", n, size)
	}
}
