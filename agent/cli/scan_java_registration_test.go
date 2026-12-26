//go:build cgo

package cli_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/cli"
	scancli "github.com/zazzcode/zazzles/scan/cli"
)

const javaRegistrationSource = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;

 @RestController class C {
 @GetMapping("/x") public void run(@RequestParam("color") String tint) {}
 }
 class Hooks {
 private void observe() {}
 void assign() {
 final Bus bus = new Bus();
 bus.install(this::observe);
 }
 }
 class Bus { void install(Runnable task) {} }`

const (
	javaRegistrationBinding = "final Bus bus = new Bus();"
	javaRegistrationHandoff = "bus.install(this::observe)"
)

func TestJavaRegistrationReceipts(t *testing.T) {
	direct := strings.Replace(javaRegistrationSource, javaRegistrationHandoff+";", javaRegistrationHandoff+";\nthis.observe();", 1)
	unbound := strings.Replace(javaRegistrationSource, " "+javaRegistrationBinding+"\n", "", 1)
	for _, tc := range []struct {
		name, source        string
		want, withoutObject int
	}{
		{"handoff", javaRegistrationSource, 1, 0},
		{"direct", direct, 0, 0},
		{"unbound", unbound, 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report, manifest := javaRegistrationBundle(t, map[string]string{"C.java": tc.source})
			shared := report["shared_code"].(javaObject)
			rows := tableRows(shared, "registrations")
			objects := tableRows(shared, "objects")
			if len(rows) != tc.want || len(objects) != tc.want {
				t.Fatalf("saved registrations %d, objects %d, want %d of each", len(rows), len(objects), tc.want)
			}
			requireField(t, "untied without object", shared["untied_without_object"], float64(tc.withoutObject))
			requireField(t, "untied left out", shared["untied_left_out"], float64(0))
			if tc.want == 1 {
				checkJavaRegistration(t, report, rows[0], objects[0])
				rejectJavaRegistrationMutations(t, report, manifest)
			}
		})
	}
	t.Run("limits", checkJavaRegistrationLimits)
	t.Run("independent invocation", checkJavaRegistrationInvocation)
}

func javaRegistrationBundle(t *testing.T, sources map[string]string) (javaObject, javaObject) {
	t.Helper()
	root, out := synthApp(t, sources), t.TempDir()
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
	_, report := savedScanObject(t, dir, "findings.json")
	_, manifest := savedScanObject(t, dir, "scan-run.json")
	checkStandaloneJava(t, report, 0)
	entries := tableRows(report, "entries")
	if len(entries) != 1 || entries[0]["http"].(javaObject)["path"] != "/x" {
		t.Fatalf("expected only GET /x, got %v", entries)
	}
	return report, manifest
}

func javaRegistrationObjectID(sha string) string {
	start := strings.Index(javaRegistrationSource, javaRegistrationBinding)
	return prefixedHash("obj:v1:", "object", "C.java", sha, start, start+len(javaRegistrationBinding))
}

func checkJavaRegistration(t *testing.T, report, row, object javaObject) {
	t.Helper()
	location := func(text string) string {
		start := strings.Index(javaRegistrationSource, text)
		line := 1 + strings.Count(javaRegistrationSource[:start], "\n")
		return fmt.Sprintf("%d-%d@%d-%d", line, line, start, start+len(text))
	}
	sha := fmt.Sprintf("%x", sha256.Sum256([]byte(javaRegistrationSource)))
	id := javaRegistrationObjectID(sha)
	requireField(t, "source digest", tableRows(report, "files")[0]["sha256"], sha)
	requireField(t, "method name", row["name"], "observe")
	requireField(t, "definition", row["definition"], location("private void observe() {}"))
	requireField(t, "handoff", row["site"], "C.java:"+location(javaRegistrationHandoff))
	requireField(t, "site kind", row["site_kind"], "value")
	requireField(t, "result handed", row["result_handed"], false)
	requireField(t, "registration object ID", row["object_id"], id)
	requireField(t, "object tie", row["object_tie"], "none")
	requireField(t, "tied entries", row["entry_ids"], []any{})
	requireField(t, "placement", row["placement"], nil)
	requireField(t, "binding", object["binding"], "C.java:"+location(javaRegistrationBinding))
	requireField(t, "object ID", object["id"], id)
	requireField(t, "object label", object["label"], "bus")
	requireField(t, "object entries", object["entry_ids"], []any{})
	requireField(t, "limits", row["limits"], []any{})
	requireField(t, "omitted lines", row["lines_left_out"], float64(0))
}

func rejectJavaRegistrationMutations(t *testing.T, report, manifest javaObject) {
	t.Helper()
	for _, tc := range []struct {
		name, scanner, agent string
	}{
		{"wrong digest", "invalid binding", "ID must derive from its binding"},
		{"outside file", "invalid site or definition", "registration site needs a valid location"},
		{"false object tie", "object_tie: reaches no entry", "object_tie reaches no entry"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := decodeSaved(t, scanJSON(t, report))
			shared := changed["shared_code"].(javaObject)
			row := tableRows(shared, "registrations")[0]
			switch tc.name {
			case "wrong digest":
				// Keep the reference intact, but derive the ID from another revision.
				id := javaRegistrationObjectID(strings.Repeat("a", 64))
				row["object_id"] = id
				tableRows(shared, "objects")[0]["id"] = id
			case "outside file":
				site := row["site"].(string)
				site = site[:strings.LastIndexByte(site, '-')]
				row["site"] = fmt.Sprintf("%s-%d", site, len(javaRegistrationSource)+1)
			case "false object tie":
				row["object_tie"] = "all_entries"
			}
			// Refresh the artifact hash so each reader has to inspect the row.
			dir := writeScanPair(t, scanJSON(t, changed), manifest)
			var log bytes.Buffer
			if code := scancli.Run([]string{"--validate-run", dir}, &log, &log); code != 1 || !strings.Contains(log.String(), tc.scanner) {
				t.Errorf("scanner exit %d, want rejection for %q: %s", code, tc.scanner, &log)
			}
			path := filepath.Join(t.TempDir(), "request.json")
			if err := os.WriteFile(path, scanJSON(t, intakeRequest(dir)), 0600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			if code := cli.Run([]string{"scan-inspect", path}, strings.NewReader(""), &stdout, &stderr); code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), tc.agent) {
				t.Errorf("Agent exit %d, stdout %d bytes, want rejection for %q: %s", code, stdout.Len(), tc.agent, &stderr)
			}
		})
	}
}

func checkJavaRegistrationLimits(t *testing.T) {
	// One definition with 66 distinct sites reaches the 64-line limit before the file budget.
	source := strings.Replace(javaRegistrationSource, javaRegistrationHandoff+";", strings.Repeat(javaRegistrationHandoff+";\n", 66), 1)
	report, _ := javaRegistrationBundle(t, map[string]string{"C.java": source, "Broken.java": "class Broken {"})
	shared := report["shared_code"].(javaObject)
	rows := tableRows(shared, "registrations")
	if len(rows) != 64 || len(tableRows(shared, "objects")) != 1 || shared["untied_left_out"] != float64(0) {
		t.Fatalf("unexpected bounded totals: %d rows, %d objects, %v untied omitted", len(rows), len(tableRows(shared, "objects")), shared["untied_left_out"])
	}
	start := strings.Index(source, javaRegistrationHandoff)
	line := strings.Count(source[:start], "\n") + 1
	for i, row := range rows {
		// Each retained call appears once, in source order.
		site := fmt.Sprintf("C.java:%d-%d@%d-%d", line+i, line+i, start, start+len(javaRegistrationHandoff))
		requireField(t, "handoff", row["site"], site)
		start += len(javaRegistrationHandoff + ";\n")
		limits, omitted := []any{"files_unread"}, 0
		if i == 63 {
			limits, omitted = append(limits, "lines_left_out"), 2
		}
		requireField(t, "limits", row["limits"], limits)
		requireField(t, "omitted lines", row["lines_left_out"], float64(omitted))
	}
}

func checkJavaRegistrationInvocation(t *testing.T) {
	// Keep a real operation on the independent entry so the comparison has a finding.
	source := strings.Replace(javaRegistrationSource, "@RestController class C {", `import java.util.logging.Logger;
 @RestController class C {
 private static final Logger LOG = Logger.getLogger("demo");`, 1)
	source = strings.Replace(source, `"color") String tint) {}`, `"token") String tint) { LOG.info(tint); }`, 1)
	report, manifest := javaRegistrationBundle(t, map[string]string{"C.java": source})
	shared := report["shared_code"].(javaObject)
	uses, contexts := tableRows(report, "uses"), tableRows(report, "invocation_contexts")
	if len(tableRows(shared, "registrations")) != 1 || len(uses) != 1 || len(contexts) != 1 {
		t.Fatal("expected one handoff, one use and one invocation")
	}
	requireField(t, "operation", uses[0]["sink"].(javaObject)["text"], "LOG.info(tint)")
	requireField(t, "invocation", uses[0]["invocation_context_id"], contexts[0]["id"])
	// The exact same source and invocation, with only the handoff evidence removed.
	without := decodeSaved(t, scanJSON(t, report))
	other := without["shared_code"].(javaObject)
	other["registrations"], other["objects"] = []any{}, []any{}
	packet := func(r javaObject) javaObject {
		dir := writeScanPair(t, scanJSON(t, r), manifest)
		checkJavaPair(t, dir, 0)
		ids := sortedValues(intakeWorkIDs(t, dir))
		if len(ids) != 1 {
			t.Fatalf("expected one work item, got %v", ids)
		}
		return tableRows(askPacketV2(t, dir, "work_ids", ids...), "packets")[0]
	}
	with, plain := packet(report), packet(without)
	requireField(t, "caller", with["caller"].(javaObject)["name"], "run")
	requireField(t, "status", with["status"], "needs_review")
	for _, key := range []string{"finding_id", "use_id", "entry_id", "status", "judgment", "claim", "evidence", "caller", "operation", "finding", "protection_answer", "saved_protection", "blockers"} {
		requireField(t, key, with[key], plain[key])
	}
	if with["registered_in"] != nil || with["caller"].(javaObject)["invocation_context_id"] != contexts[0]["id"] {
		t.Fatal("unexpected controller registration or invocation")
	}
}
