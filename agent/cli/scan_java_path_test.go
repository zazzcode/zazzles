//go:build cgo

package cli_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	scancli "github.com/zazzcode/zazzles/scan/cli"
)

const javaPathSource = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import java.nio.file.Files;
import java.nio.file.Path;
@RestController public class Reader {
    @GetMapping("/read") public void read(@RequestParam("name") String file) throws java.io.IOException {
        Files.readString(Path.of(file));
    }
    @GetMapping("/fixed") public void fixed(@RequestParam("other") String file) throws java.io.IOException {
        Files.readString(Path.of("notice.txt"));
    }
}
`

func TestJavaPathReceipts(t *testing.T) {
	root, out := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "Reader.java"), []byte(javaPathSource), 0600); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	if scancli.Run([]string{"--analyze", "--run-manifest", "--output-dir", out, root}, &log, &log) != 0 {
		t.Fatal(log.String())
	}
	files, err := filepath.Glob(filepath.Join(out, "*", "*", "findings.json"))
	if err != nil || len(files) != 1 {
		t.Fatal(err, files)
	}
	dir := filepath.Dir(files[0])
	checkJavaPair(t, dir, 0)
	_, r := savedScanObject(t, dir, "findings.json")
	uses := tableRows(r, "uses")
	if len(uses) != 1 || uses[0]["kind"] != "path_traversal_candidate" {
		t.Fatalf("want one path use from /read and none from /fixed, got %v", uses)
	}
	coverage := rowsBy(r, "finding_types", "id")["path-traversal"]["coverage"].(string)
	if strings.Count(coverage, "Java Files.readString(Path.of(value)) reads") != 1 || strings.Contains(coverage, "Java writes") {
		t.Fatalf("unexpected file coverage %q", coverage)
	}
	checkStandaloneJava(t, r, 0)
	_, m := savedScanObject(t, dir, "scan-run.json")
	owners := map[string]javaObject{}
	contexts := rowsBy(r, "invocation_contexts", "entry_id")
	for _, entry := range tableRows(r, "entries") {
		owners[entry["http"].(javaObject)["path"].(string)] = contexts[entry["id"].(string)]
	}
	read, fixed := owners["/read"], owners["/fixed"]
	if read == nil || fixed == nil || read["id"] == fixed["id"] {
		t.Fatalf("want distinct invocations for both routes, got %v", owners)
	}
	use := uses[0]
	if use["entry_id"] != read["entry_id"] || use["invocation_context_id"] != read["id"] {
		t.Fatalf("path use belongs to another invocation: %v", use)
	}
	source, operand := checkJavaPathEvidence(t, use, read)
	for _, tc := range []struct {
		name        string
		row         javaObject
		field       string
		value       any
		scan, agent string
	}{
		{"owner", use, "invocation_context_id", fixed["id"],
			"findings[0].invocation_context_id: does not match associated use", "final finding/use join is inconsistent"},
		{"source digest", source, "sha256", strings.Repeat("a", 64),
			"source.sha256: disagrees with another whole-file digest", "saved source evidence disagrees with file inventory"},
		{"operand context", operand, "context", []int{len(tableRows(use, "context"))},
			"path.operands[0].context: evidence index out of bounds", "invalid path operand or guard reference"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := tc.row[tc.field]
			defer func() { tc.row[tc.field] = old }()
			tc.row[tc.field] = tc.value
			// Refresh the artifact pin so each reader reaches the changed evidence.
			dir := writeScanPair(t, scanJSON(t, r), m)
			var log bytes.Buffer
			if code := scancli.Run([]string{"--validate-run", dir}, &log, &log); code != 1 || !strings.Contains(log.String(), tc.scan) {
				t.Errorf("Scan exit %d, want rejection for %q, got %s", code, tc.scan, &log)
			}
			code, stdout, stderr := runAgentRequest(t, []string{"scan-inspect"}, intakeRequest(dir))
			if code != 1 || len(stdout) != 0 || !strings.Contains(stderr, "invalid_reference: "+tc.agent) {
				t.Errorf("Agent exit %d, stdout %d bytes, want rejection for %q, got %s", code, len(stdout), tc.agent, stderr)
			}
		})
	}
}

func checkJavaPathEvidence(t *testing.T, use, read javaObject) (javaObject, javaObject) {
	t.Helper()
	path := use["path"].(javaObject)
	if path["contract_id"] != "java-nio-read-string-v1" || use["api_model"].(javaObject)["id"] != path["contract_id"] ||
		path["operation"] != "Files.readString" ||
		path["platform"] != "posix" || path["role"] != "read" {
		t.Fatalf("unexpected path contract %v", path)
	}
	operands, flows := tableRows(path, "operands"), tableRows(path, "paths")
	deps := tableRows(use, "dependencies")
	if len(operands) != 1 || len(flows) != 1 || len(deps) != 1 {
		t.Fatalf("want one operand, flow and dependency, got %v and %v", path, deps)
	}
	operand, flow, dep := operands[0], flows[0], deps[0]
	context := tableRows(use, "context")
	indices := indexList(operand["context"])
	if operand["slot"] != "path" || operand["dynamic"] != true || !slices.Equal(indexList(operand["dependencies"]), []int{0}) ||
		len(indices) != 1 || indices[0] < 0 || indices[0] >= len(context) ||
		flow["dependency"] != float64(0) || flow["operand"] != "path" || flow["protection"] != "raw" ||
		!slices.Equal(flow["transforms"].([]any), []any{"path_object"}) || dep["sink_slot"] != "path" {
		t.Fatalf("inconsistent path evidence %v and %v", path, deps)
	}
	inputs := tableRows(read, "inputs")
	if len(inputs) != 1 || inputs[0]["parameter"] != "file" || inputs[0]["role"] != "http.query" ||
		!slices.Equal(inputs[0]["projection"].([]any), []any{"name"}) {
		t.Fatalf("unexpected request input %v", inputs)
	}
	source := dep["source"].(javaObject)
	origin := inputs[0]["origin"].(javaObject)
	if source["kind"] != "input_source" || origin["kind"] != "external" || !bytes.Equal(scanJSON(t, origin["evidence"]), scanJSON(t, []javaObject{source})) {
		t.Fatalf("dependency differs from invocation input %v", origin)
	}
	transfers := tableRows(dep, "transfers")
	if len(transfers) != 1 || transfers[0]["kind"] != "path_argument" {
		t.Fatalf("unexpected transfers %v", transfers)
	}
	checkJavaPathSpan(t, source, `@RequestParam("name") String file`)
	checkJavaPathSpan(t, use["sink"].(javaObject), "Files.readString(Path.of(file))")
	if context[indices[0]]["kind"] != "path_operand" {
		t.Fatal("operand index does not name path evidence")
	}
	checkJavaPathSpan(t, context[indices[0]], "Path.of(file)")
	checkJavaPathSpan(t, transfers[0], "file")
	return source, operand
}

func checkJavaPathSpan(t *testing.T, evidence javaObject, text string) {
	t.Helper()
	start := strings.Index(javaPathSource, text)
	if text == "file" {
		start = strings.Index(javaPathSource, "Path.of(file)") + len("Path.of(")
	}
	span := evidence["span"].(javaObject)
	if evidence["text"] != text || evidence["sha256"] != fmt.Sprintf("%x", sha256.Sum256([]byte(javaPathSource))) ||
		span["file"] != "Reader.java" || span["start_byte"] != float64(start) || span["end_byte"] != float64(start+len(text)) {
		t.Fatalf("want exact %q evidence, got %v", text, evidence)
	}
}
