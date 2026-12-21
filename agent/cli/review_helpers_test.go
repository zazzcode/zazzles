package cli_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/zazzcode/zazzles/agent/cli"
)

const reviewSchemaID = "zazzles.agent.review/v1"

var (
	engineer      = map[string]any{"role": "engineer", "branch": "fix/review", "commit": strings.Repeat("a", 40)}
	verifier      = map[string]any{"role": "verifier", "branch": "fix/review", "commit": strings.Repeat("b", 40)}
	namedVerifier = map[string]any{"role": "verifier", "name": "second reviewer", "branch": "fix/review", "commit": strings.Repeat("b", 40)}
	owner         = map[string]any{"role": "owner", "branch": "fix/review", "commit": strings.Repeat("c", 40)}
)

// reviewRequests collects every request a test sent, with its command, so
// the schema test can validate them. Tests that run in parallel append under
// reviewRequestsLock; the scenario and the schema test that reads the list are
// not parallel, so they run before any parallel test resumes.
var (
	reviewRequests     []map[string]any
	reviewRequestsLock sync.Mutex
)

// runReview runs one review command with a request object and checks the
// exit code. A failing command must leave stdout empty.
func runReview(t *testing.T, want int, cmd, dir string, request map[string]any) (map[string]any, string) {
	t.Helper()
	args := []string{"review", cmd, dir}
	if v, ok := request["verified"].(map[string]any); ok && cmd == "record" && v["outcome_seq"] == nil {
		own := maps.Clone(v)
		own["outcome_seq"] = standingOutcome(t, dir, request)
		request["verified"] = own
	}
	if request != nil {
		request["schema"] = reviewSchemaID
		path := filepath.Join(t.TempDir(), "request.json")
		if err := os.WriteFile(path, scanJSON(t, request), 0o600); err != nil {
			t.Fatal(err)
		}
		args = append(args, path)
	}
	var stdout, stderr bytes.Buffer
	code := cli.Run(args, strings.NewReader(""), &stdout, &stderr)
	if code != want {
		t.Fatalf("review %s exit = %d, want %d: %s", cmd, code, want, &stderr)
	}
	if want != 0 {
		if stdout.Len() != 0 {
			t.Fatalf("failed review %s emitted %d bytes", cmd, stdout.Len())
		}
		return nil, strings.TrimSpace(stderr.String())
	}
	if request != nil {
		reviewRequestsLock.Lock()
		reviewRequests = append(reviewRequests, map[string]any{"command": cmd, "request": request})
		reviewRequestsLock.Unlock()
	}
	var result map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result, ""
}

// newReviewLog creates a log under a fresh private parent and returns its path.
func newReviewLog(t *testing.T, reason string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "review")
	runReview(t, 0, "init", dir, map[string]any{"reason": reason, "by": engineer})
	return dir
}

// synthItem is one synthetic packet item.
type synthItem struct {
	work, finding, kind, status, method, route, file string
	line                                             int
}

// writeSynthPacket writes a saved scan-packet response with the fields the
// review log reads. The operation's digest is the file's when it exists.
func writeSynthPacket(t *testing.T, app string, items ...synthItem) string {
	t.Helper()
	return writeScanPacket(t, app, strings.Repeat("f", 64), items...)
}

// writeScanPacket writes a saved packet of the scan whose findings digest is given.
func writeScanPacket(t *testing.T, app, findings string, items ...synthItem) string {
	t.Helper()
	var packets []any
	for _, it := range items {
		var sha any
		if raw, err := os.ReadFile(filepath.Join(app, it.file)); err == nil {
			sha = sha256Hex(raw)
		}
		packets = append(packets, map[string]any{
			"work_id": it.work, "finding_id": it.finding, "kind": it.kind, "status": it.status,
			"entry": map[string]any{"kind": "http", "method": it.method, "path": it.route, "source_path": nil},
			"operation": map[string]any{"name": "exec", "location": map[string]any{"path": it.file, "file_id": "sf-x",
				"start_line": it.line, "end_line": it.line, "sha256": sha}},
			"finding":       map[string]any{"title": synthTitles[it.kind], "strategy": map[string]any{"primary": "constrain-the-process-call", "also": []any{}, "basis": "kind", "matched": map[string]any{}, "established": false, "reason": nil}},
			"model_answers": []any{map[string]any{"question": "input_control", "answer": "external"}},
		})
	}
	doc := map[string]any{"schema": "zazzles.agent.scan-packet/v1", "kind": "packet", "packets": packets,
		"pins": map[string]any{"findings_sha256": findings, "scanner_sha256": nil}}
	path := filepath.Join(t.TempDir(), "packet.json")
	if err := os.WriteFile(path, scanJSON(t, doc), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func sha256Hex(b []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// synthApp writes an application with the given files.
func synthApp(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func itemsOf(result map[string]any) []map[string]any {
	var out []map[string]any
	for _, v := range result["items"].([]any) {
		out = append(out, v.(map[string]any))
	}
	return out
}

func startRequest(packet, app string, work ...string) map[string]any {
	return map[string]any{"packet": packet, "work_ids": work, "application": app, "files": []any{"src/app.js"},
		"approach": "Pass the arguments as a list", "by": engineer}
}

func finishRequest(packet, result string, work ...string) map[string]any {
	return map[string]any{"packet": packet, "work_ids": work, "result": result, "by": engineer,
		"attempt": map[string]any{"changed": "src/app.js", "approach": "Pass the arguments as a list", "test": "rejects a shell operator"}}
}

// reviewCode runs a review command and returns its exit code and stderr. It
// is safe to call from several goroutines.
func reviewCode(t *testing.T, cmd, dir string, request map[string]any) (int, string) {
	request["schema"] = reviewSchemaID
	path := filepath.Join(t.TempDir(), "request.json")
	if err := os.WriteFile(path, scanJSON(t, request), 0o600); err != nil {
		t.Error(err)
		return -1, ""
	}
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"review", cmd, dir, path}, strings.NewReader(""), &stdout, &stderr)
	return code, stderr.String()
}

var timestamp = regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z`)

// synthTitles are scanner-style titles of the synthetic findings.
var synthTitles = map[string]any{
	"command_execution_candidate": "Command injection supported by source analysis",
	"path_traversal_candidate":    "Path traversal supported by source analysis",
	"code_injection_candidate":    "Code injection supported by source analysis",
	"open_redirect_candidate":     "Open redirect needs review",
	"xss_candidate":               "Cross-site scripting supported by source analysis",
	"ssrf_candidate":              "Server-side request forgery is poor practice",
	"sql_injection_candidate":     "SQL injection supported by source analysis",
}

// standingOutcome asks check for the sequence number of the outcome that
// stands, as a verifier does before recording a verification.
func standingOutcome(t *testing.T, dir string, request map[string]any) any {
	t.Helper()
	result, _ := runReview(t, 0, "check", dir, map[string]any{"packet": request["packet"], "work_ids": request["work_ids"], "application": request["application"]})
	return itemsOf(result)[0]["outcome_seq"]
}
