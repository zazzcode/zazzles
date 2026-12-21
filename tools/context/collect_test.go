package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

const stream = `{"type":"thread.started","thread_id":"SECRET"}
{"type":"turn.started"}
{"type":"item.completed","item":{"type":"agent_message","text":"SECRET"}}
{"type":"turn.completed","usage":{"input_tokens":1000,"cached_input_tokens":700,"output_tokens":11,"reasoning_output_tokens":4}}`

func collectArgs() []string {
	return []string{"collect", "-task", "G1", "-revision", testHead, "-cli", "0.179.0", "-model", "gpt-6.2-sol", "-effort", "medium", "-ms", "1200", "-exit", "0", "-grade", "pass"}
}

func TestCollect(t *testing.T) {
	ids := make(map[string]bool)
	for _, task := range []string{"G1", "G2", "M1", "M2", "X1", "X2"} {
		args := collectArgs()
		args[2] = task
		for _, grade := range []string{"pass", "fail", "error"} {
			args[16] = grade
			if grade == "error" {
				args[14] = "1"
			}
			var out, diag bytes.Buffer
			code := run(args, strings.NewReader(stream), &out, &diag)
			if code != 0 || diag.Len() != 0 || strings.Contains(out.String(), "SECRET") {
				t.Fatalf("unexpected %d: %s %s", code, out.String(), diag.String())
			}
			var r attempt
			if err := json.Unmarshal(out.Bytes(), &r); err != nil {
				t.Fatal(err)
			}
			if r.ID == "" || ids[r.ID] || r.Task != task || r.Grade != grade || r.Condition != "A" || r.Revision != testHead || r.ElapsedMS != 1200 || r.Version != 1 || r.CLI != "0.179.0" || r.Model != "gpt-6.2-sol" || r.Effort != "medium" {
				t.Fatalf("invalid attempt: %+v", r)
			}
			ids[r.ID] = true
			if grade == "error" {
				if r.Usage != nil || r.Exit != 1 {
					t.Fatal("trusted output from failed client")
				}
			} else if r.Usage == nil || r.Usage.Total != 1000 || r.Usage.Reads != 700 || r.Usage.NonRead != 300 || r.Usage.Output != 11 || r.Usage.Client != "codex" || r.Exit != 0 {
				t.Fatalf("invalid accounting: %+v", r)
			}
		}
	}
}

func TestCollectDecimalMeasurements(t *testing.T) {
	args := collectArgs()
	args[12], args[14], args[16] = "01200", "010", "error"
	r, err := collect(args[1:], strings.NewReader(""))
	if err != nil || r.ElapsedMS != 1200 || r.Exit != 10 {
		t.Fatalf("expected 1200 ms and exit 10, got %+v, %v", r, err)
	}
}

func TestConflictingExitStatus(t *testing.T) {
	args := collectArgs()
	args[13], args[14] = "-exit=1", "-exit=0"
	var out, diag bytes.Buffer
	if code := run(args, strings.NewReader(stream), &out, &diag); code != 2 || out.Len() != 0 {
		t.Fatalf("conflicting status accepted: %d %s", code, out.String())
	}
}

func TestRejectCollection(t *testing.T) {
	for _, tc := range []struct {
		name        string
		index       int
		value, body string
	}{
		{"task", 2, "SECRET", stream}, {"revision", 4, "abc", stream}, {"version", 6, "0.179.0/SECRET", stream},
		{"model", 8, "other", stream}, {"effort", 10, "high", stream}, {"time", 12, "-1", stream},
		{"exit", 14, "256", stream}, {"invalid success", 14, "1", stream}, {"invalid failure", 16, "error", stream},
		{"missing grade", 16, "", stream}, {"ungraded", 16, "maybe", stream}, {"no output", 16, "pass", ""},
		{"duplicate", 16, "pass", stream + "\n" + stream}, {"truncated", 16, "pass", stream[:len(stream)-1]},
		{"read overflow", 16, "pass", strings.Replace(stream, "700", "1001", 1)},
		{"unknown option", 1, "-SECRET", stream}, {"extra argument", 17, "SECRET", stream},
		{"hex time", 12, "0x20", stream}, {"bad status", 14, "0b0", stream},
		{"time overflow", 12, "9223372036854775808", stream}, {"empty time", 12, "", stream},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := collectArgs()
			if tc.index == len(args) {
				args = append(args, tc.value)
			} else {
				args[tc.index] = tc.value
			}
			var out, diag bytes.Buffer
			if code := run(args, strings.NewReader(tc.body), &out, &diag); code != 2 || out.Len() != 0 || diag.Len() == 0 || strings.Contains(diag.String(), "SECRET") {
				t.Fatalf("unexpected %d: %s %s", code, out.String(), diag.String())
			}
		})
	}
}
