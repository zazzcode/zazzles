package judge

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

func TestJavaLoggingRequest(t *testing.T) {
	const field = `final java.util.logging.Logger LOG = java.util.logging.Logger.getLogger("blue");`
	formalComment := "/* FORMAL_MARK " + strings.Repeat("x", 128) + " */"
	source := `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
@RestController class Demo {
 ` + field + `
 @GetMapping("/blue")
 public void blue(@RequestParam("token") String label, @RequestParam("color") String shade) {
  save(shade, /* second */ label);
 }
 private void save(String first, String ` + formalComment + ` message) { this.LOG.info(message); }
}`
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "Demo.java"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	report, err := pipeline.Analyze(root, "Demo.java")
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Uses) != 1 {
		t.Fatalf("expected one use, got %d", len(report.Uses))
	}
	use := report.Uses[0]
	if use.Kind != "log_sink_candidate" || !slices.Equal(use.SensitiveFieldEntries, []string{"*token"}) {
		t.Fatalf("unexpected field identity: %s %q", use.Kind, use.SensitiveFieldEntries)
	}
	before, err := analysispacks.Select(use)
	if err != nil {
		t.Fatal(err)
	}
	// Preview needs only the envelope format and model label. No transport or credentials.
	preview := Client{provider: "openai", model: "fixture-model"}
	trace, err := preview.Preview(use)
	if err != nil {
		t.Fatal(err)
	}
	if trace.QuestionVersion != analysispacks.LoggingProtocol || trace.RequestDigest != fmt.Sprintf("%x", sha256.Sum256(trace.Request)) ||
		!reflect.DeepEqual(trace.Components, before) || !reflect.DeepEqual(use.Components, before) ||
		before.Pack.ID != "pack.logging" || before.Pack.Digest == "" || before.Digest == "" {
		t.Fatal("missing request or component provenance")
	}
	if !slices.ContainsFunc(before.Components, func(ref analysis.ComponentRef) bool { return ref.ID == "language.logging.java" && ref.Digest != "" }) {
		t.Fatal("missing Java component")
	}
	if report.Uses[0].Assessment.Status != "not_run" || len(trace.Response) != 0 || trace.HTTPStatus != 0 {
		t.Fatal("preview changed the assessment")
	}
	var envelope struct{ Input string }
	if err := json.Unmarshal(trace.Request, &envelope); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(envelope.Input, "language.logging.java") || !strings.Contains(envelope.Input, "Check the final logger field") || strings.Contains(envelope.Input, before.Digest) || strings.Contains(envelope.Input, "sensitive_field_entries") {
		t.Fatal("unexpected Java guidance or local metadata")
	}
	bundle, err := requestUse(trace.Request)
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
	if strings.Contains(string(trace.Request), "FORMAL_MARK") || strings.Contains(string(trace.Request), "/* second */") {
		t.Fatal("helper comments reached the request")
	}
	want := []string{`@RequestParam("token") String label`, "label", "String message", "message", "this.LOG.info(message)"}
	if !slices.Equal(chain, want) {
		t.Fatalf("ordered source chain %q, want %q", chain, want)
	}
	for kind, text := range map[string]string{
		"helper_call":      "save(shade, label)",
		"helper_signature": "private void save(String first, String message)",
		"logger_binding":   field, "logger_receiver": "this.LOG", "logger_callee": "this.LOG.info"} {
		found := false
		for _, item := range index.evidence {
			if item.kind == kind && item.file == "Demo.java" && item.text == text {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing evidence %q", text)
		}
	}
}

func TestJavaLoggingPreviewEvidence(t *testing.T) {
	const imports = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
`
	for _, tc := range []struct{ name, padding string }{
		{"comments", ""}, {"long field", strings.Repeat("x", 300)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := imports + `@RestController class Demo {
 final Logger LOG = /* FIELD_MARK ` + tc.padding + ` */ LoggerFactory.getLogger(Demo.class);
 @GetMapping(/* MAPPING_MARK */ "/blue")
 public void blue(@RequestParam(/* PARAMETER_MARK */ "token") String label) {
  this.LOG /* CALLEE_MARK */ .info(/* CALL_MARK */ label);
 }
}`
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "Demo.java"), []byte(src), 0600); err != nil {
				t.Fatal(err)
			}
			report, err := pipeline.Analyze(root, "Demo.java")
			if err != nil {
				t.Fatal(err)
			}
			if len(report.Uses) != 1 {
				t.Fatalf("uses: %d", len(report.Uses))
			}
			use := report.Uses[0]
			if !strings.Contains(use.Sink.Text, "CALL_MARK") {
				t.Fatal("original call evidence missing")
			}
			preview := Client{provider: "openai", model: "fixture-model"}
			trace, err := preview.Preview(use)
			if err != nil {
				t.Fatal(err)
			}
			for _, mark := range []string{"MAPPING_MARK", "PARAMETER_MARK", "FIELD_MARK", "CALLEE_MARK", "CALL_MARK"} {
				if strings.Contains(string(trace.Request), mark) {
					t.Errorf("comment leaked: %s", mark)
				}
			}
			for _, text := range []string{"import org.slf4j.Logger;", "import org.slf4j.LoggerFactory;", "LoggerFactory.getLogger(Demo.class)"} {
				if !strings.Contains(string(trace.Request), text) {
					t.Errorf("missing evidence: %s", text)
				}
			}
		})
	}
}
