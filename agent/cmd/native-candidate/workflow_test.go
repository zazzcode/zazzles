package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/agent/internal/workflow"
)

func TestWorkflowProcess(t *testing.T) {
	for index, arg := range os.Args {
		if arg == "--" {
			os.Args = append([]string{"native-candidate"}, os.Args[index+1:]...)
			main()
			return
		}
	}
	dir := t.TempDir()
	run := filepath.Join(dir, "run")
	command := func(want int, args ...string) []byte {
		t.Helper()
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestWorkflowProcess$", "--", "workflow"}, args...)...)
		var diagnostic bytes.Buffer
		cmd.Stderr = &diagnostic
		data, err := cmd.Output()
		code := 0
		if err != nil {
			exit, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatal(err)
			}
			code = exit.ExitCode()
		}
		if code != want {
			t.Fatalf("%s exit %d, want %d: %s", args[0], code, want, diagnostic.String())
		}
		return data
	}
	write := func(name string, value any) string {
		t.Helper()
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		destination := filepath.Join(dir, name)
		if err := os.WriteFile(destination, data, 0600); err != nil {
			t.Fatal(err)
		}
		return destination
	}
	readActor := func(data []byte) workflow.Actor {
		t.Helper()
		actor, err := workflow.Decode[workflow.Actor](data)
		if err != nil {
			t.Fatal(err)
		}
		return actor
	}
	input := workflow.Input{Schema: workflow.Schema, Run: "synthetic", Base: processDigest("base"),
		Profile: "dependency", Policy: "consequential", Projects: []string{"app"},
		Findings: []workflow.Finding{{ID: "renderer", Association: processDigest("rendering advisory"), Project: "app", Owner: "lead", Routes: []string{"replace"}, Paths: []string{"package-lock.json"}}}}
	for _, role := range []string{"lead", "operator", "reviewer", "executor", "verifier"} {
		input.Actors = append(input.Actors, readActor(command(0, "actor", "--actor", role, "--role", role, "--key", filepath.Join(dir, role+".key"))))
	}
	command(3, "actor", "--actor", "other", "--role", "lead", "--key", filepath.Join(dir, "lead.key"))
	pin, err := workflow.Decode[map[string]string](command(0, "init", "--run", run, "--input", write("input.json", input)))
	if err != nil {
		t.Fatal(err)
	}
	trust := []string{"--run", run, "--pin", pin["pin"]}
	refactor, err := json.Marshal(workflow.Refactor{Impact: "public-api", Evidence: processDigest("caller")})
	if err != nil {
		t.Fatal(err)
	}
	unsigned := write("unsigned.json", workflow.Event{ID: "diagnosis", Actor: "lead", Action: "refactor",
		Finding: "renderer", Time: time.Unix(1, 0).UTC(), Data: refactor})
	signArgs := append([]string{"sign", "--head", pin["pin"], "--input", unsigned,
		"--key", filepath.Join(dir, "lead.key")}, trust...)
	signed := command(0, signArgs...)
	signedPath := filepath.Join(dir, "signed.json")
	if err := os.WriteFile(signedPath, signed, 0600); err != nil {
		t.Fatal(err)
	}
	recordArgs := append([]string{"record", "--input", signedPath}, trust...)
	first := command(0, recordArgs...)
	again := command(0, recordArgs...)
	restart := command(0, append([]string{"status"}, trust...)...)
	if !bytes.Equal(first, restart) || !bytes.Equal(first, again) {
		t.Fatal("fresh process or exact retry changed the decision")
	}
	var result struct {
		Sequence int `json:"sequence"`
		Items    []struct {
			Action string `json:"next_action"`
		} `json:"items"`
	}
	if err := json.Unmarshal(restart, &result); err != nil || result.Sequence != 1 ||
		len(result.Items) != 1 || result.Items[0].Action != "design" {
		t.Fatalf("restart lost refactor work: %s", restart)
	}
	command(3, append([]string{"status", "--head", pin["pin"]}, trust...)...)
}

func processDigest(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
