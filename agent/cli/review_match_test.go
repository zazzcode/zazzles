//go:build cgo

package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	scancli "github.com/zazzcode/zazzles/scan/cli"
)

// reviewApps are small applications with two command calls in one function,
// and the edit that adds one comment line above them.
var reviewApps = []struct {
	language, file, source, comment string
}{
	{"javascript", "app.js", "const express=require('express');const cp=require('child_process');const app=express();\n" +
		"app.get('/run',(req,res)=>{\n  cp.exec(req.query.a);\n  cp.exec('ls '+req.query.b);\n  res.send('ok');\n});\n", "// reviewed\n"},
	{"python", "app.py", "import os, subprocess\nfrom flask import Flask, request\napp = Flask(__name__)\n\n@app.route('/run')\n" +
		"def run():\n    os.system(request.args.get('a'))\n    subprocess.call(request.args.get('b'), shell=True)\n    return 'ok'\n", "# reviewed\n"},
	{"php", "index.php", "<?php\n$a = $_GET['a'];\nsystem($a);\nexec($_GET['b']);\n", ""},
}

// scanPacket scans root offline and saves the packet of every item.
func scanPacket(t *testing.T, root string) (string, map[string]any) {
	t.Helper()
	out := t.TempDir()
	var log bytes.Buffer
	if scancli.Run([]string{"--analyze", "--output-dir", out, root}, &log, &log) != 0 {
		t.Fatal(log.String())
	}
	files, err := filepath.Glob(filepath.Join(out, "*", "*", "findings.json"))
	if err != nil || len(files) != 1 {
		t.Fatal(err, files)
	}
	dir := filepath.Dir(files[0])
	raw, _ := runScanPacketBytes(t, packetRequest(intakeRequest(dir), "work_ids", sortedValues(intakeWorkIDs(t, dir))...), 0)
	path := filepath.Join(t.TempDir(), "packet.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return path, doc
}

// commandItems returns the work IDs of the command items in line order.
func commandItems(t *testing.T, doc map[string]any) []string {
	t.Helper()
	type row struct {
		work string
		line float64
	}
	var rows []row
	for _, v := range doc["packets"].([]any) {
		p := v.(map[string]any)
		if p["kind"] == "command_execution_candidate" {
			loc := p["operation"].(map[string]any)["location"].(map[string]any)
			rows = append(rows, row{p["work_id"].(string), loc["start_line"].(float64)})
		}
	}
	slices.SortFunc(rows, func(a, b row) int { return int(a.line - b.line) })
	if len(rows) != 2 {
		t.Fatalf("want two command items, got %v", rows)
	}
	return []string{rows[0].work, rows[1].work}
}

// TestReviewFindsItemAfterEdit is AC-2: with packets of real offline scans,
// after an edit to the operation's file, after a new build and with two
// operations in one function, check never answers new for an item with
// earlier attempts, and start waits for the agent's decision.
func TestReviewFindsItemAfterEdit(t *testing.T) {
	t.Parallel()
	for _, app := range reviewApps {
		t.Run(app.language, func(t *testing.T) {
			root := synthApp(t, map[string]string{app.file: app.source})
			before, doc := scanPacket(t, root)
			first := commandItems(t, doc)
			dir := newReviewLog(t, "first_log")
			for _, work := range first {
				start := startRequest(before, root, work)
				start["files"] = []any{app.file}
				runReview(t, 0, "start", dir, start)
				runReview(t, 0, "finish", dir, finishRequest(before, "failed", work))
			}

			edited := app.source
			if app.comment == "" {
				edited = strings.Replace(edited, "<?php\n", "<?php\n// reviewed\n", 1)
			} else {
				edited = app.comment + edited
			}
			if err := os.WriteFile(filepath.Join(root, app.file), []byte(edited), 0o644); err != nil {
				t.Fatal(err)
			}
			after, doc := scanPacket(t, root)
			second := commandItems(t, doc)
			requirePossible(t, dir, after, root, second)

			rebuilt := rebuildPacket(t, before)
			requirePossible(t, dir, rebuilt, root, []string{"rebuilt-" + first[0], "rebuilt-" + first[1]})

			decide := map[string]any{"packet": after, "work_ids": []any{second[0]}, "application": root, "continues": "item-1", "by": engineer}
			result, _ := runReview(t, 0, "check", dir, decide)
			if got := itemsOf(result)[0]; got["match"] != "same" || got["item"] != "item-1" || got["failed"] != float64(1) {
				t.Fatalf("after continues: %v", got)
			}
			different := map[string]any{"packet": after, "work_ids": []any{second[1]}, "application": root, "different": true,
				"reason": "A second command call on its own line", "by": engineer}
			result, _ = runReview(t, 0, "check", dir, different)
			if got := itemsOf(result)[0]; got["match"] != "same" || got["item"] != "item-3" || got["failed"] != float64(0) {
				t.Fatalf("after different: %v", got)
			}
		})
	}
}

// requirePossible checks that every named item is a possible match for both
// earlier items with their failed attempt, and that start waits.
func requirePossible(t *testing.T, dir, packet, root string, works []string) {
	t.Helper()
	for _, work := range works {
		result, _ := runReview(t, 0, "check", dir, map[string]any{"packet": packet, "work_ids": []any{work}, "application": root})
		got := itemsOf(result)[0]
		if got["match"] != "possible" {
			t.Fatalf("%s: match %v, want possible", work, got["match"])
		}
		var items []string
		for _, c := range got["candidates"].([]any) {
			c := c.(map[string]any)
			if c["failed"] != float64(1) {
				t.Errorf("candidate %v lost its failed attempt", c)
			}
			items = append(items, c["item"].(string))
		}
		if !slices.Equal(items, []string{"item-1", "item-2"}) {
			t.Fatalf("%s: candidates %v", work, items)
		}
		start := startRequest(packet, root, work)
		start["files"] = []any{filepath.Base(packet)}
		if _, msg := runReview(t, 1, "start", dir, start); !strings.Contains(msg, "may be an earlier item") {
			t.Fatalf("start before the decision: %s", msg)
		}
	}
}

// rebuildPacket is a packet of the same code by a build that names every
// item anew: other finding and work IDs, another scanner digest and so
// another findings digest.
func rebuildPacket(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["pins"].(map[string]any)["scanner_sha256"] = strings.Repeat("e", 64)
	doc["pins"].(map[string]any)["findings_sha256"] = strings.Repeat("d", 64)
	for _, v := range doc["packets"].([]any) {
		p := v.(map[string]any)
		p["work_id"], p["finding_id"] = "rebuilt-"+p["work_id"].(string), "rebuilt-"+p["finding_id"].(string)
	}
	out := filepath.Join(t.TempDir(), "rebuilt.json")
	if err := os.WriteFile(out, scanJSON(t, doc), 0o600); err != nil {
		t.Fatal(err)
	}
	return out
}

// findingIDs scans root offline and returns the sorted finding IDs.
func findingIDs(t *testing.T, root string) []string {
	t.Helper()
	_, doc := scanPacket(t, root)
	var ids []string
	for _, v := range doc["packets"].([]any) {
		ids = append(ids, v.(map[string]any)["finding_id"].(string))
	}
	slices.Sort(ids)
	return ids
}

// TestReviewCopiesNotScanned is finding 3: with the log in its default place
// inside the checkout, a real offline scan finds the same findings before and
// after start copied the application's files.
func TestReviewCopiesNotScanned(t *testing.T) {
	t.Parallel()
	for _, app := range reviewApps {
		t.Run(app.language, func(t *testing.T) {
			root := synthApp(t, map[string]string{app.file: app.source, "lib/" + app.file: app.source})
			if err := os.MkdirAll(filepath.Join(root, ".zazzles", "runs"), 0o700); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(root, ".zazzles", "runs", "review")
			runReview(t, 0, "init", dir, map[string]any{"reason": "first_log", "by": engineer})
			packet, doc := scanPacket(t, root)
			before := findingIDs(t, root)
			start := startRequest(packet, root, doc["packets"].([]any)[0].(map[string]any)["work_id"].(string))
			start["files"] = []any{app.file, "lib/" + app.file}
			runReview(t, 0, "start", dir, start)
			copies, err := filepath.Glob(filepath.Join(dir, "copies", "*"))
			if err != nil || len(copies) != 1 {
				t.Fatalf("copies: %v %v", copies, err)
			}
			if after := findingIDs(t, root); !slices.Equal(before, after) {
				t.Fatalf("the scan reads the copies: %d findings before, %d after", len(before), len(after))
			}
		})
	}
}
