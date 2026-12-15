package cli_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/cli"
)

// TestReviewWritesOnlyItsDirectory is the first part of AC-7: after every
// command the application and the packets are unchanged, the log's parent
// holds only the log, and the log is private.
func TestReviewWritesOnlyItsDirectory(t *testing.T) {
	sc := runScenario(t)
	readReport(t, sc)
	var files []string
	filepath.WalkDir(sc.app, func(name string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, name)
		}
		return err
	})
	if len(files) != 1 || readFixtureFile(t, filepath.Join(sc.app, "src", "app.js")) != scenarioSource {
		t.Errorf("the application changed: %v", files)
	}
	for _, p := range []string{sc.packet, sc.earlier} {
		var doc map[string]any
		if err := json.Unmarshal([]byte(readFixtureFile(t, p)), &doc); err != nil || doc["kind"] != "packet" {
			t.Errorf("packet %s changed", p)
		}
	}
	entries, err := os.ReadDir(filepath.Dir(sc.dir))
	if err != nil || len(entries) != 1 || entries[0].Name() != "review" {
		t.Errorf("the log's parent holds %v", entries)
	}
	err = filepath.WalkDir(sc.dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, _ := d.Info()
		want := fs.FileMode(0o600)
		if d.IsDir() {
			want = 0o700
		}
		if info.Mode().Perm() != want || info.Mode()&fs.ModeSymlink != 0 {
			t.Errorf("%s has mode %v, want %v", name, info.Mode(), want)
		}
		rel, _ := filepath.Rel(sc.dir, name)
		if top := strings.Split(rel, string(filepath.Separator))[0]; !slices.Contains([]string{".", "log.jsonl", "head", "lock", "copies", "REPORT.md"}, top) {
			t.Errorf("unexpected file %s in the log", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func readFixtureFile(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// TestReviewCopies checks the copies start takes: inside the application and
// DIR, refused for links, paths that leave and the log's own files.
func TestReviewCopies(t *testing.T) {
	parent := t.TempDir()
	app := filepath.Join(parent, "app")
	if err := os.MkdirAll(filepath.Join(app, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(app, "src", "app.js"), []byte(appSource), 0o644)
	os.WriteFile(filepath.Join(parent, "secret.txt"), []byte("outside"), 0o600)
	os.Symlink(filepath.Join(parent, "secret.txt"), filepath.Join(app, "src", "link.js"))
	os.Symlink(parent, filepath.Join(app, "up"))
	os.MkdirAll(filepath.Join(app, ".zazzles", "runs"), 0o755)
	dir := filepath.Join(app, ".zazzles", "runs", "review")
	runReview(t, 0, "init", dir, map[string]any{"reason": "first_log", "by": engineer})
	packet := writeSynthPacket(t, app,
		synthItem{"sc-one", "finding-one", "command_execution_candidate", "confirmed_vulnerability", "GET", "/run", "src/app.js", 3})
	for _, bad := range []string{"src/link.js", "up/secret.txt", "../secret.txt", "/etc/hosts", "src/../src/app.js", ".zazzles/runs/review/log.jsonl", "src/missing.js"} {
		req := startRequest(packet, app, "sc-one")
		req["files"] = []any{bad}
		if code, msg := reviewCode(t, "start", dir, req); code != 1 {
			t.Errorf("start copied %s: %s", bad, msg)
		}
	}
	stale := filepath.Join(dir, "copies", "2", "stale.txt")
	os.MkdirAll(filepath.Dir(stale), 0o700)
	os.WriteFile(stale, []byte("from a start that did not finish"), 0o600)
	result, _ := runReview(t, 0, "start", dir, startRequest(packet, app, "sc-one"))
	copies := result["copies"].(string)
	if copies != filepath.Join(dir, "copies", "2") || readFixtureFile(t, filepath.Join(copies, "src", "app.js")) != appSource {
		t.Fatalf("copies at %s", copies)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("a stale copy survived: %v", err)
	}
}

// TestReviewCrashRecovery: a line written before its head counts, so a crash
// between the two never loses an attempt, and the next write repairs the head.
func TestReviewCrashRecovery(t *testing.T) {
	dir := newReviewLog(t, "first_log")
	app := synthApp(t, map[string]string{"src/app.js": appSource})
	packet := writeSynthPacket(t, app,
		synthItem{"sc-one", "finding-one", "command_execution_candidate", "confirmed_vulnerability", "GET", "/run", "src/app.js", 3})
	runReview(t, 0, "start", dir, startRequest(packet, app, "sc-one"))
	lines := bytes.Split(bytes.TrimSuffix([]byte(readFixtureFile(t, filepath.Join(dir, "log.jsonl"))), []byte("\n")), []byte("\n"))
	behind := fmt.Sprintf("{\"seq\":%d,\"sha256\":\"%x\"}\n", len(lines)-1, sha256.Sum256(lines[len(lines)-2]))
	os.WriteFile(filepath.Join(dir, "head"), []byte(behind), 0o600)
	if next, _, item := checkNext(t, dir, packet, app, "sc-one"); next != "skip" || item["open_attempt"] == nil {
		t.Fatalf("the attempt written before its head is lost: %v", item)
	}
	runReview(t, 0, "finish", dir, finishRequest(packet, "failed", "sc-one"))
	head := readFixtureFile(t, filepath.Join(dir, "head"))
	if !strings.HasPrefix(head, fmt.Sprintf("{\"seq\":%d,", len(lines)+1)) {
		t.Fatalf("head not repaired: %s", head)
	}
	two := fmt.Sprintf("{\"seq\":%d,\"sha256\":\"%x\"}\n", len(lines)-1, sha256.Sum256(lines[len(lines)-2]))
	os.WriteFile(filepath.Join(dir, "head"), []byte(two), 0o600)
	if _, msg := runReview(t, 1, "check", dir, map[string]any{"packet": packet, "work_ids": []any{"sc-one"}, "application": app}); !strings.Contains(msg, "damaged log") {
		t.Fatalf("a head two lines behind is accepted: %s", msg)
	}
}

// TestReviewSchema is the rest of AC-7: the printed schema equals the
// published copy, and every request the scenario sent and every line of its
// log validate against it.
func TestReviewSchema(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if cli.Run([]string{"review", "schema"}, strings.NewReader(""), &stdout, &stderr) != 0 {
		t.Fatal(stderr.String())
	}
	const name = "zazzles.agent.review.v1.schema.json"
	published := filepath.Join("..", "..", "docs", "agent", "schema", name)
	if readFixtureFile(t, published) != stdout.String() {
		t.Fatalf("%s differs from the printed schema", published)
	}
	schemas := &schemaSet{t: t, dir: filepath.Dir(published), files: map[string]any{}}
	valid := func(def string, v any) bool {
		var doc any
		if err := json.Unmarshal(scanJSON(t, v), &doc); err != nil {
			t.Fatal(err)
		}
		return schemas.valid(name, map[string]any{"$ref": name + "#/$defs/" + def}, doc)
	}
	sc := runScenario(t)
	readReport(t, sc)
	commands := map[string]bool{}
	for _, r := range reviewRequests {
		cmd := r["command"].(string)
		commands[cmd] = true
		if !valid(cmd+"_request", r["request"]) {
			t.Errorf("%s request does not validate: %s", cmd, scanJSONText(t, r["request"]))
		}
	}
	if len(commands) != 7 {
		t.Errorf("the scenario sent %v", commands)
	}
	events := map[string]bool{}
	for _, raw := range strings.Split(strings.TrimSpace(readFixtureFile(t, filepath.Join(sc.dir, "log.jsonl"))), "\n") {
		var l map[string]any
		if err := json.Unmarshal([]byte(raw), &l); err != nil {
			t.Fatal(err)
		}
		events[l["event"].(string)] = true
		if !valid("line", l) {
			t.Errorf("log line does not validate: %s", raw)
		}
		delete(l, "seq")
		if valid("line", l) {
			t.Errorf("a line without seq validates")
		}
	}
	if len(events) != 9 {
		t.Errorf("the scenario wrote events %v", events)
	}
	for _, bad := range []map[string]any{
		{"schema": reviewSchemaID, "reason": "first_log"},
		{"schema": reviewSchemaID, "packet": "/p", "work_ids": []any{"w"}, "application": "/a", "outcome": safeOutcome("repaired"), "note": map[string]any{"kind": "strategy_gap", "text": "x"}, "by": engineer},
	} {
		def := "init_request"
		if _, ok := bad["packet"]; ok {
			def = "record_request"
		}
		if valid(def, bad) {
			t.Errorf("schema accepts %v", bad)
		}
	}
}
