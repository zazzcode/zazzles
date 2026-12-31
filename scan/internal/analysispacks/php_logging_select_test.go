package analysispacks

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func phpLogSelectionUse(file, framework string) analysis.CandidateUse {
	loc := analysis.Evidence{
		Kind:   "entry",
		Text:   "entry",
		SHA256: "deadbeef",
		Span:   analysis.Span{File: file, StartLine: 1, EndLine: 1, StartByte: 0, EndByte: 5},
	}
	src := analysis.Evidence{
		Kind: "input_source",
		Text: "$_POST['password']",
		Span: analysis.Span{File: file, StartLine: 2, EndLine: 2, StartByte: 10, EndByte: 28},
	}
	return analysis.CandidateUse{
		ID:        "use:php-log",
		EntryKind: "http",
		Kind:      "log_sink_candidate",
		Sink:      analysis.Evidence{Kind: "log_sink_candidate", Text: "error_log($p)", Span: analysis.Span{File: file, StartLine: 2, EndLine: 2, StartByte: 0, EndByte: 30}},
		EntryFacts: &analysis.EntryPoint{
			Kind:     "http",
			Location: loc,
			HTTP:     &analysis.HTTPEntryMetadata{Framework: framework},
		},
		Dependencies: []analysis.Dependency{{Source: src}},
		InputFacts: &analysis.InputFacts{
			Version:     1,
			Acquisition: "http",
			Framework:   framework,
			Binding:     loc,
			Values: []analysis.InputValueFact{{
				Dependency:  0,
				Origin:      "http.form",
				InitialType: "unknown",
				SinkType:    "unknown",
				Source:      src,
			}},
		},
	}
}

func TestPHPLoggingComponentSelection(t *testing.T) {
	for _, tc := range []struct {
		name      string
		file      string
		framework string
		wantInput string
		wantErr   string
	}{
		{name: "plain PHP", file: "index.php", framework: "php", wantInput: "source.php-input-logging-v1"},
		{name: "form-discovered PHP route", file: "routes.php", framework: "unknown", wantInput: "source.php-input-logging-v1"},
		{name: "Symfony control", file: "Controller.php", framework: "symfony", wantInput: "source.symfony-input-v1"},
		{name: "unsupported PHP framework rejected", file: "index.php", framework: "laravel", wantErr: "invalid PHP HTTP input binding"},
		{name: "Node control unaffected", file: "server.js", framework: "express", wantInput: "source.node-input-v2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := phpLogSelectionUse(tc.file, tc.framework)
			sel, err := Select(u)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("Select error = %v, want substring %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Select failed: %v", err)
			}
			ids := make([]string, len(sel.Components))
			for i, ref := range sel.Components {
				ids[i] = ref.ID
			}
			if !slices.Contains(ids, tc.wantInput) {
				t.Fatalf("selected components %v missing %s", ids, tc.wantInput)
			}
			if tc.wantInput == "source.php-input-logging-v1" && slices.Contains(ids, "source.php-input-v1") {
				t.Fatalf("plain/unknown PHP logging must not select shared source.php-input-v1: %v", ids)
			}
			if tc.file != "server.js" && !slices.Contains(ids, "language.logging.php") {
				t.Fatalf("PHP logging missing language.logging.php: %v", ids)
			}
			u.Components = sel
			mat, err := ForUse(u)
			if err != nil {
				t.Fatalf("ForUse failed: %v", err)
			}
			if len(mat.Questions) != len(LoggingQuestions()) {
				t.Fatalf("got %d logging questions, want %d", len(mat.Questions), len(LoggingQuestions()))
			}
			if tc.wantInput == "source.php-input-logging-v1" && !strings.Contains(mat.Guidelines.Body, "PHP input facts separate acquisition origin") {
				t.Fatalf("selected guidelines missing PHP input interpretation material")
			}
		})
	}

	t.Run("configured logging selects configured questions", func(t *testing.T) {
		u := phpLogSelectionUse("index.php", "php")
		cfgSrc := analysis.Evidence{Kind: analysis.ConfigurationSource, Text: "getenv('API_KEY')", Span: analysis.Span{File: "index.php", StartLine: 1, EndLine: 1, StartByte: 0, EndByte: 17}}
		u.Dependencies = []analysis.Dependency{
			{SinkSlot: analysis.ConfiguredContent, Source: cfgSrc, Transfers: []analysis.Evidence{{Kind: "log_argument", Text: "$k", Span: cfgSrc.Span}}},
			{SinkSlot: analysis.ConfiguredSigningKey, Source: cfgSrc, Transfers: []analysis.Evidence{{Kind: "credential_role_operand", Text: "$k", Span: cfgSrc.Span}}},
		}
		u.InputFacts.Values = []analysis.InputValueFact{
			{Dependency: 0, Origin: "unknown", InitialType: "unknown", SinkType: "unknown", Source: cfgSrc, Transfers: u.Dependencies[0].Transfers},
			{Dependency: 1, Origin: "unknown", InitialType: "unknown", SinkType: "unknown", Source: cfgSrc, Transfers: u.Dependencies[1].Transfers},
		}
		sel, err := Select(u)
		if err != nil {
			t.Fatalf("Select failed for configured PHP log: %v", err)
		}
		u.Components = sel
		mat, err := ForUse(u)
		if err != nil {
			t.Fatalf("ForUse failed for configured PHP log: %v", err)
		}
		if len(mat.Questions) != len(ConfiguredLoggingQuestions()) || mat.Choices["data_class"][0]["value"] != "configured_secret" {
			t.Fatalf("expected configured logging questions/choices, got %+v", mat.Choices["data_class"])
		}
	})

	t.Run("shared source.php-input-v1 applicability stays unchanged for other PHP families", func(t *testing.T) {
		shared := phpInputComponent()
		if slices.Contains(shared.Applicability, "log_sink_candidate") {
			t.Fatalf("source.php-input-v1 applicability was widened; use source.php-input-logging-v1 to preserve existing digests")
		}
		u := phpLogSelectionUse("index.php", "php")
		u.Kind = "sql_query_candidate"
		u.APIModel = SQLContract("php-pdo-v1")
		u.Completeness = &analysis.Completeness{Evidence: map[string][]analysis.Evidence{"sink_binding": {{Kind: "sink_binding"}}}}
		sel, err := Select(u)
		if err != nil {
			t.Fatalf("SQL Select failed: %v", err)
		}
		hasShared := slices.ContainsFunc(sel.Components, func(ref analysis.ComponentRef) bool { return ref.ID == "source.php-input-v1" })
		if !hasShared {
			t.Fatalf("PHP SQL use should retain source.php-input-v1: %+v", sel.Components)
		}
	})
}
