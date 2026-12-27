//go:build cgo

package cli_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"

	scancli "github.com/zazzcode/zazzles/scan/cli"
)

const javaSQLSource = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
@RestController public class Reader {
    @GetMapping("/read") public void read(@RequestParam("name") String file) {
        lookup(file);
    }
    private void lookup(String name) {
        store.send("SELECT title FROM books WHERE name = " + name, name);
    }
    @GetMapping("/fixed") public void fixed(@RequestParam("other") String file) {
        store.send("SELECT title FROM books WHERE name = ?", "fixed");
        store.send("SELECT a FROM b", "SELECT c FROM d", file);
    }
    @GetMapping("/computed") public void computed(@RequestParam("value") String file) {
        store.send("SELECT title FROM books WHERE name = " + file.trim());
    }
}
`

func TestJavaSQLReceipts(t *testing.T) {
	// javaHTTPBundle validates the original pair and standalone findings with both readers.
	report, manifest := javaHTTPBundle(t, javaSQLSource, []string{"--entry", "Demo.java"})
	uses, findings := tableRows(report, "uses"), tableRows(report, "findings")
	// The straight-line walk reads /read and the value walk reads /computed.
	if len(uses) != 2 || uses[0]["kind"] != "sql_query_candidate" || uses[1]["kind"] != "sql_query_candidate" || len(findings) != 2 {
		t.Fatalf("want two SQL uses and two findings, got %v and %v", uses, findings)
	}
	use, finding := uses[0], findings[0]
	if finding["use_id"] != use["id"] || finding["assessment_state"] != "not_run" || finding["status"] != "needs_review" {
		t.Fatalf("unexpected structural finding: %v", finding)
	}
	gaps := tableRows(report, "gaps")
	if len(gaps) != 2 || gaps[0]["kind"] != "java_sql_text_ambiguous" || gaps[1]["kind"] != "java_call_unread" {
		t.Fatalf("want an explicit gap for the two statements and for file.trim(), got %v", gaps)
	}
	owners := map[string]javaObject{}
	contexts := rowsBy(report, "invocation_contexts", "entry_id")
	for _, entry := range tableRows(report, "entries") {
		owners[entry["http"].(javaObject)["path"].(string)] = contexts[entry["id"].(string)]
	}
	read, fixed := owners["/read"], owners["/fixed"]
	if read == nil || fixed == nil || owners["/computed"] == nil || read["id"] == fixed["id"] {
		t.Fatalf("missing distinct invocation contexts: %v", owners)
	}
	if use["entry_id"] != read["entry_id"] || use["invocation_context_id"] != read["id"] {
		t.Fatalf("SQL use belongs to another invocation: %v", use)
	}
	checkJavaSQLSource(t, use, manifest)
	rejectJavaSQLMutations(t, report, manifest, use, fixed)
}

func checkJavaSQLSource(t *testing.T, use, manifest javaObject) {
	t.Helper()
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(javaSQLSource)))
	pin := rowsBy(manifest["target"].(javaObject), "inputs", "path")["Demo.java"]
	if pin["sha256"] != digest || pin["bytes"] != float64(len(javaSQLSource)) || !slices.Contains(pin["roles"].([]any), any("java_syntax")) {
		t.Fatalf("wrong source pin: %v", pin)
	}
	selection := use["analysis_components"].(javaObject)
	if use["api_model"].(javaObject)["id"] != "sql-text-v1" || selection["failure"] != nil || selection["digest"] == "" {
		t.Fatalf("missing statement-text selection: %v", selection)
	}
	check := func(e javaObject, want string, start int) {
		t.Helper()
		span := e["span"].(javaObject)
		if e["text"] != want || e["sha256"] != digest || span["file"] != "Demo.java" ||
			span["start_byte"] != float64(start) || span["end_byte"] != float64(start+len(want)) {
			t.Fatalf("want %q at byte %d, got %v", want, start, e)
		}
	}
	const call = `store.send("SELECT title FROM books WHERE name = " + name, name)`
	check(use["sink"].(javaObject), call, strings.Index(javaSQLSource, call))
	context := rowsBy(use, "context", "kind")
	check(context["helper_call"], "lookup(file)", strings.Index(javaSQLSource, "lookup(file)"))
	const signature = "private void lookup(String name)"
	check(context["helper_signature"], signature, strings.Index(javaSQLSource, signature))
	check(context["source_excerpt"], strings.TrimSuffix(javaSQLSource, "\n"), 0)
	deps := tableRows(use, "dependencies")
	if len(deps) != 2 || deps[0]["sink_slot"] != "sql_text" || deps[1]["sink_slot"] != "sql_parameters" {
		t.Fatalf("want text and parameter slots, got %v", deps)
	}
	const input = `@RequestParam("name") String file`
	positions := []int{strings.Index(call, "+ name") + len("+ "), strings.Index(call, ", name") + len(", ")}
	for i, dep := range deps {
		check(dep["source"].(javaObject), input, strings.Index(javaSQLSource, input))
		transfers := tableRows(dep, "transfers")
		if len(transfers) != 3 {
			t.Fatalf("missing helper argument, formal or SQL operand: %v", transfers)
		}
		check(transfers[0], "file", strings.Index(javaSQLSource, "lookup(file)")+len("lookup("))
		check(transfers[1], "String name", strings.Index(javaSQLSource, "String name"))
		check(transfers[2], "name", strings.Index(javaSQLSource, call)+positions[i])
	}
}

func rejectJavaSQLMutations(t *testing.T, report, manifest, use, fixed javaObject) {
	t.Helper()
	text := tableRows(use, "dependencies")[0]
	const rescan = "this report has schema_version 3; this build reads schema_version 4: rescan the application with this build"
	for _, tc := range []struct {
		name        string
		row         javaObject
		field       string
		value       any
		scan, agent string
	}{
		{"owner", use, "invocation_context_id", fixed["id"],
			"findings[0].invocation_context_id: does not match associated use", "invalid_reference: final finding/use join is inconsistent"},
		{"source digest", text["source"].(javaObject), "sha256", strings.Repeat("a", 64),
			"source.sha256: disagrees with another whole-file digest", "invalid_reference: saved source evidence disagrees with file inventory"},
		{"operand slot", text, "sink_slot", "sql_parameters",
			"descriptor or references disagree with saved evidence", "invalid_reference: claim descriptor does not match saved facts"},
		{"schema version", report, "schema_version", 3, rescan, "invalid_schema: " + rescan},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := tc.row[tc.field]
			defer func() { tc.row[tc.field] = old }()
			tc.row[tc.field] = tc.value
			// Refresh the artifact pin so both readers reach the changed evidence.
			dir := writeScanPair(t, scanJSON(t, report), manifest)
			var log bytes.Buffer
			if code := scancli.Run([]string{"--validate-run", dir}, &log, &log); code != 1 || !strings.Contains(log.String(), tc.scan) {
				t.Errorf("Scan exit %d, want rejection for %q, got %s", code, tc.scan, &log)
			}
			code, stdout, stderr := runAgentRequest(t, []string{"scan-inspect"}, intakeRequest(dir))
			if code != 1 || len(stdout) != 0 || strings.TrimSpace(stderr) != tc.agent {
				t.Errorf("Agent exit %d, stdout %d bytes, want rejection for %q, got %s", code, len(stdout), tc.agent, stderr)
			}
		})
	}
}
