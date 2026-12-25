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
	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
@RestController class Demo {
 ` + field + `
 @GetMapping("/blue")
 public void blue(@RequestParam("color") String shade, @RequestParam("token") String label) {
  save(shade, /* second */ label);
 }
 private void save(String first, String message) { this.LOG.info(message); }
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
	want := []string{`@RequestParam("token") String label`, "label", "String message", "message", "this.LOG.info(message)"}
	if !slices.Equal(chain, want) {
		t.Fatalf("ordered source chain %q, want %q", chain, want)
	}
	for kind, text := range map[string]string{"logger_binding": field, "logger_receiver": "this.LOG", "logger_callee": "this.LOG.info"} {
		found := false
		for _, item := range index.evidence {
			if item.kind == kind && item.file == "Demo.java" && item.text == text {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing evidence %q", text)
		}
	}
}
