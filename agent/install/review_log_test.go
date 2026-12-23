package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/agent/internal/review"
)

const reviewSection = "## Limit attempts and report to the owner"

// reviewRules are the rules of spec 04 that both installed copies of
// sources.md hold, folded to single spaces. Removing one fails
// TestInstallReviewGuidance.
var reviewRules = map[string]string{
	"check before":       "Call `review check` before any work on an item.",
	"start before edit":  "Call `review start` before the first edit of application code for an item",
	"protected stays":    "Protected code is not changed.",
	"rescan not judge":   "A rescan that still reports a repair is evidence, not a reason to change the code again.",
	"when to stop":       "Stop after three failed attempts for an item, over all runs and agents.",
	"revert from copies": "Revert this item's own changes with the copies taken at `start`",
	"lead decides again": "The lead decides again, for the group and for each item, before a second one.",
	"only the owner":     "Only the owner answers a question.",
	"owner's own words":  "Enter an answer only with the owner's own words for that item.",
	"report at the end":  "At the end of every unattended run the lead writes `review report`, also when nothing is waiting.",
	"lost log":           "When a log is damaged, or existed and is missing, stop the Code Scan work, put the question in the overview and continue other work.",
	"never first_log":    "Never start a new one as `first_log` then.",
	"answer per item":    "A question needs an answer per item, or one sentence that names several",
	"verifier records":   "The verifier records each result with `review record` and `verified`",
	"verifier compares":  "compares the files the branch changed since its base with the files the log's `start` lines name.",
	"settle matches":     "Settle every possible match before `review report`.",
}

// reviewCardRules are what the installed review-log card must hold.
var reviewCardRules = []string{
	"`.zazzles/runs/review`", "a fresh clone does not have it", "restore the whole directory before any agent starts", "`previous_log_lost`",
	"`finish` and `failed`", "`files`: every file the attempt edits", "a neighbor's change in the same file stays.",
	"the copy that the failed attempt's start took", "needs no `start` when it is restored in the same step",
	"`.env`, key and certificate files are never copied", "It keeps the operation's lines", "`scope: \"log\"`",
	"\"result\": \"failed\"", "\"outcome\": {\"outcome\": \"repaired\"", "`corrects`", "\"outcome_seq\": 41", "\"unlisted_files\"",
	"\"failing_tests\": [", "Settle every `possible` before `report`.", "Start one repair at a shared place for all its items together.",
	"`review move DIR REQUEST.json`", "\"reason\": \"first_log\"", "\"files\": [\"src/files.js\"]",
	"The verifier uses the engineer's packet, because a rescan after the repair gives new IDs.",
	"compares the branch with the base it started from", "the other directory is a copy", "`more_attempts` also later findings, never a scan to be left", "A new answer for that scan replaces it.", "two moved copies, or an original that returns, count apart", "Never merge their lines.",
}

func reviewGuidanceProblems(sources string) []string {
	_, section, ok := strings.Cut(sources, "\n"+reviewSection+"\n")
	if !ok {
		return []string{"missing section"}
	}
	section, _, _ = strings.Cut(section, "\n## ")
	flat := strings.Join(strings.Fields(section), " ")
	var problems []string
	for name, rule := range reviewRules {
		if !strings.Contains(flat, rule) {
			problems = append(problems, "missing rule "+name)
		}
	}
	return problems
}

// TestInstallReviewGuidance is AC-8: both installed copies say when to stop,
// that protected code is not changed, to call check and start before and
// report at the end, and that only the owner answers; removing one rule fails;
// SKILL.md and control.md route to the review log card.
func TestInstallReviewGuidance(t *testing.T) {
	source := readFixture(t, filepath.Join("..", "assets", "remediate"), "references/sources.md")
	if problems := reviewGuidanceProblems(source); len(problems) > 0 {
		t.Fatalf("source guide: %v", problems)
	}
	folded := strings.Join(strings.Fields(source), " ")
	for name, rule := range reviewRules {
		removed := strings.Replace(folded, rule, "", 1)
		removed = strings.Replace(removed, " "+reviewSection[3:]+" ", "\n"+reviewSection+"\n", 1)
		if len(reviewGuidanceProblems(removed)) == 0 {
			t.Errorf("removing %s fails no check", name)
		}
	}
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		if problems := reviewGuidanceProblems(readFixture(t, target, dir+"/references/sources.md")); len(problems) > 0 {
			t.Errorf("%s: %v", dir, problems)
		}
		card := readFixture(t, target, dir+"/references/review-log.md")
		if n := strings.Count(card, "\n"); n > 120 {
			t.Errorf("%s/references/review-log.md has %d lines, at most 120", dir, n)
		}
		for _, want := range reviewCardRules {
			if !strings.Contains(strings.Join(strings.Fields(card), " "), want) {
				t.Errorf("%s/references/review-log.md omits %s", dir, want)
			}
		}
		for file, want := range map[string]string{"SKILL.md": "](references/review-log.md)", "references/control.md": "](review-log.md)"} {
			if !strings.Contains(readFixture(t, target, dir+"/"+file), want) {
				t.Errorf("%s/%s does not route to the review log card", dir, file)
			}
		}
	}
}

// reviewCall runs one command of the installed tool with a request and
// decodes its result.
func reviewCall(t *testing.T, target, cmd, dir string, request map[string]any) map[string]any {
	t.Helper()
	request["schema"] = "zazzles.agent.review/v1"
	var out map[string]any
	decodeTool(t, installedTool(t, target, "review", cmd, dir, requestFile(t, request)), &out)
	return out
}

var reviewBy = map[string]any{"role": "engineer", "branch": "fix/review", "commit": strings.Repeat("a", 40)}

// TestInstalledReview is AC-9: in a fresh JavaScript, Python and PHP
// application the installed tool runs init, check, start, finish, record,
// report and schema without a Zazzles checkout, with the log in the default
// place.
func TestInstalledReview(t *testing.T) {
	captures := filepath.Join("..", "..", "scan", "cli", "testdata", "strategy-capture")
	files := map[string]string{"javascript": "findings.json", "python": "python/findings.json", "php": "php/findings.json"}
	for _, app := range emptyApplications {
		t.Run(app.kind, func(t *testing.T) {
			target := emptyApplication(t, app.manifest, app.body)
			if err := run([]string{"install", "--detected"}, filepath.Join("..", ".."), target, build, io.Discard); err != nil {
				t.Fatal(err)
			}
			bundle := t.TempDir()
			writeFixture(t, bundle, "findings.json", readFixture(t, ".", filepath.Join(captures, files[app.kind])), 0o600)
			capture := map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": bundle}
			var intake struct {
				Items []struct {
					WorkID string `json:"work_id"`
				} `json:"items"`
			}
			decodeTool(t, installedTool(t, target, "scan-inspect", requestFile(t, capture)), &intake)
			var ids []string
			for _, item := range intake.Items {
				ids = append(ids, item.WorkID)
			}
			slices.Sort(ids)
			packet := filepath.Join(t.TempDir(), "packet.json")
			out := installedTool(t, target, "scan-packet", requestFile(t, map[string]any{"schema": "zazzles.agent.scan-packet/v1", "capture": capture, "work_ids": ids}))
			if err := os.WriteFile(packet, []byte(out), 0o600); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(target, ".zazzles", "runs", "review")
			reviewCall(t, target, "init", dir, map[string]any{"reason": "first_log", "by": reviewBy})
			item := map[string]any{"packet": packet, "work_ids": []any{ids[0]}, "application": target}
			with := func(kv ...any) map[string]any {
				m := map[string]any{}
				for k, v := range item {
					m[k] = v
				}
				for i := 0; i < len(kv); i += 2 {
					m[kv[i].(string)] = kv[i+1]
				}
				return m
			}
			if got := reviewCall(t, target, "check", dir, with())["items"].([]any)[0].(map[string]any); got["next"] != "work" {
				t.Fatalf("check = %v", got)
			}
			reviewCall(t, target, "start", dir, with("files", []any{app.manifest}, "approach", "Bind the value", "by", reviewBy))
			finish := map[string]any{"packet": packet, "work_ids": []any{ids[0]}, "result": "failed", "by": reviewBy,
				"attempt": map[string]any{"changed": app.manifest, "approach": "Bind the value", "test": "keeps ordinary input"}}
			if got := reviewCall(t, target, "finish", dir, finish)["items"].([]any)[0].(map[string]any); got["failed"] != float64(1) {
				t.Fatalf("finish = %v", got)
			}
			reviewCall(t, target, "record", dir, with("by", reviewBy, "outcome", map[string]any{"outcome": "needs_owner", "reachable": "unknown",
				"question": "Which records may a user read?", "options": []any{"Only their own"}, "recommendation": "Only their own"}))
			reviewCall(t, target, "report", dir, map[string]any{"packets": []any{map[string]any{"packet": packet}}})
			if report := readFixture(t, dir, "REPORT.md"); !strings.Contains(report, "Which records may a user read?") {
				t.Fatalf("report:\n%s", report)
			}
			if schema := installedTool(t, target, "review", "schema"); schema != readFixture(t, filepath.Join("..", ".."), "docs/agent/schema/zazzles.agent.review.v1.schema.json") {
				t.Fatal("the installed schema differs from the published copy")
			}
		})
	}
}

// olderBuild stands for the tool of a release before the review log: it
// refuses the review command.
func olderBuild(_ string, name string) ([]byte, error) {
	return []byte(fmt.Sprintf("#!/bin/sh\nif [ \"$1\" = review ]; then echo 'unknown command' >&2; exit 1; fi\nprintf '%%s %%s\\n' %s \"$1\"\n", name)), nil
}

// TestReviewLogSurvivesInstaller is AC-10: refresh, verify, rollback and
// remove keep edited standards and an existing log byte for byte, verify
// passes with a log present, and after rollback the older tool has no review
// command.
func TestReviewLogSurvivesInstaller(t *testing.T) {
	target := emptyApplication(t, emptyApplications[0].manifest, emptyApplications[0].body)
	if err := run([]string{"install", "--detected"}, olderSource(t), target, olderBuild, io.Discard); err != nil {
		t.Fatal(err)
	}
	for name, body := range projectEdits {
		writeFixture(t, target, name, body, 0o644)
	}
	dir := filepath.Join(target, ".zazzles", "runs", "review")
	request := filepath.Join(t.TempDir(), "init.json")
	raw, _ := json.Marshal(map[string]any{"schema": "zazzles.agent.review/v1", "reason": "first_log", "by": reviewBy})
	os.WriteFile(request, raw, 0o600)
	var diag bytes.Buffer
	if review.Run([]string{"init", dir, request}, io.Discard, &diag, time.Now) != 0 {
		t.Fatal(diag.String())
	}
	logFiles := func() map[string]string {
		out := map[string]string{}
		for _, name := range []string{"log.jsonl", "head", "lock"} {
			out[name] = readFixture(t, dir, name)
		}
		return out
	}
	want := logFiles()
	keep := func(step string) {
		t.Helper()
		if got := logFiles(); !maps.Equal(got, want) {
			t.Fatalf("%s changed the log", step)
		}
		assertProjectEdits(t, target)
	}
	source := filepath.Join("..", "..")
	if err := run([]string{"install", "--detected"}, source, target, build, io.Discard); err != nil {
		t.Fatal(err)
	}
	keep("refresh")
	invoke(t, source, target, "verify", "--detected")
	keep("verify")
	if !strings.Contains(installedTool(t, target, "review", "schema"), "zazzles.agent.review/v1") {
		t.Fatal("the refreshed tool has no review command")
	}
	invoke(t, source, target, "rollback", "--detected")
	keep("rollback")
	cmd := exec.Command(filepath.Join(target, binDir, "remediate"), "review", "schema")
	cmd.Dir, cmd.Env = target, []string{"PATH=/usr/bin:/bin"}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err == nil || !strings.Contains(stderr.String(), "unknown command") {
		t.Fatalf("the older tool after rollback: %v %s", err, stderr.String())
	}
	invoke(t, source, target, "verify", "--detected")
	invoke(t, source, target, "remove", "--detected")
	keep("remove")
}
