package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/judge"
	"gopkg.in/yaml.v3"
)

// The guide to running Audit and Code Scan in CI or on a schedule, and the CI
// page whose example it extends. tools/docguard holds their links, workflow
// shape and shell syntax; this file holds them to the scanner itself.
const (
	automationGuidePath = "../../docs/automation.md"
	scanCIGuidePath     = "../../docs/scan/ci.md"
	runManifestSchema   = "../../docs/scan/schema/zazzles.scan.run.v1.schema.json"
)

type guideBlock struct{ lang, body string }

func guideBlocks(t *testing.T, name string) []guideBlock {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var out []guideBlock
	var current *guideBlock
	for _, line := range strings.SplitAfter(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case current == nil && strings.HasPrefix(trimmed, "```"):
			current = &guideBlock{lang: strings.TrimPrefix(trimmed, "```")}
		case current != nil && trimmed == "```":
			out = append(out, *current)
			current = nil
		case current != nil:
			current.body += line
		}
	}
	return out
}

// guideStep is one GitHub Actions step of a guide example.
type guideStep struct {
	Name string            `yaml:"name"`
	Run  string            `yaml:"run"`
	Env  map[string]string `yaml:"env"`
}

// guideSteps returns the steps of every YAML example of a page: a whole
// workflow or a list of steps.
func guideSteps(t *testing.T, name string) [][]guideStep {
	t.Helper()
	var out [][]guideStep
	for _, block := range guideBlocks(t, name) {
		if block.lang != "yaml" {
			continue
		}
		var workflow struct {
			Jobs map[string]struct {
				Steps []guideStep `yaml:"steps"`
			} `yaml:"jobs"`
		}
		if err := yaml.Unmarshal([]byte(block.body), &workflow); err == nil && len(workflow.Jobs) > 0 {
			for _, job := range workflow.Jobs {
				out = append(out, job.Steps)
			}
			continue
		}
		var steps []guideStep
		if err := yaml.Unmarshal([]byte(block.body), &steps); err != nil {
			t.Fatalf("%s: example does not parse: %v", name, err)
		}
		out = append(out, steps)
	}
	return out
}

func stepNamed(t *testing.T, steps []guideStep, name string) guideStep {
	t.Helper()
	for _, step := range steps {
		if step.Name == name {
			return step
		}
	}
	t.Fatalf("no step %q", name)
	return guideStep{}
}

// shellWords splits one shell line into words, removing quotes, and keeps
// control operators and redirections as their own words.
func shellWords(line string) []string {
	var words []string
	var word strings.Builder
	quote := rune(0)
	inWord := false
	flush := func() {
		if inWord {
			words = append(words, word.String())
			word.Reset()
			inWord = false
		}
	}
	for _, r := range line {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			word.WriteRune(r)
		case r == '"' || r == '\'':
			quote, inWord = r, true
		case r == ' ' || r == '\t':
			flush()
		case r == ';' || r == '|' || r == '&' || r == '>' || r == '<':
			flush()
			words = append(words, string(r))
		default:
			word.WriteRune(r)
			inWord = true
		}
	}
	flush()
	return words
}

// toolCommand is one invocation of a Zazzles tool in an example: the variables
// assigned before it and its arguments up to the next operator.
type toolCommand struct {
	env  []string
	args []string
}

var assignment = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*=`)

// toolCommands returns every invocation of the named tool in a script: a
// command word that is the tool or a path ending in it.
func toolCommands(script, tool string) []toolCommand {
	var out []toolCommand
	script = strings.ReplaceAll(script, "\\\n", " ")
	for _, line := range strings.Split(script, "\n") {
		words := shellWords(line)
		commandStart := true
		var env []string
		for i := 0; i < len(words); i++ {
			w := words[i]
			switch {
			case w == ";" || w == "|" || w == "&" || w == "!" || w == "then" || w == "do" || w == "{" || w == "(":
				commandStart, env = true, nil
			case commandStart && assignment.MatchString(w):
				env = append(env, strings.SplitN(w, "=", 2)[0])
			case commandStart && (w == tool || strings.HasSuffix(w, "/"+tool)):
				command := toolCommand{env: env}
				for i++; i < len(words) && !strings.ContainsAny(words[i], ";|&<>"); i++ {
					command.args = append(command.args, words[i])
				}
				i--
				out = append(out, command)
				commandStart, env = false, nil
			default:
				commandStart = false
			}
		}
	}
	return out
}

// TestAutomationGuideScanFlags: every flag and environment variable the
// guide's examples give the scanner, and every flag the guide names in its
// text, exists in this scanner; a flag the text names that is not the
// scanner's belongs to an Audit example, which audit/cli checks.
func TestAutomationGuideScanFlags(t *testing.T) {
	var help bytes.Buffer
	if code := run([]string{"-h"}, io.Discard, &help); code != exitUsage {
		t.Fatalf("scan -h exit %d", code)
	}
	flags := map[string]bool{}
	for _, line := range strings.Split(help.String(), "\n") {
		if name, ok := strings.CutPrefix(line, "  -"); ok {
			flags[strings.Fields(name)[0]] = true
		}
	}
	if len(flags) < 20 {
		t.Fatalf("scan -h listed %d flags", len(flags))
	}

	var commands []toolCommand
	envNames := map[string]bool{}
	auditFlags := map[string]bool{}
	for _, page := range []string{automationGuidePath, scanCIGuidePath} {
		for _, steps := range guideSteps(t, page) {
			for _, step := range steps {
				found := toolCommands(step.Run, "scan")
				commands = append(commands, found...)
				if len(found) > 0 {
					for name := range step.Env {
						envNames[name] = true
					}
				}
				for _, c := range toolCommands(step.Run, "audit") {
					for _, a := range c.args {
						auditFlags[a] = true
					}
				}
			}
		}
		for _, block := range guideBlocks(t, page) {
			if block.lang == "sh" {
				commands = append(commands, toolCommands(block.body, "scan")...)
				for _, c := range toolCommands(block.body, "audit") {
					for _, a := range c.args {
						auditFlags[a] = true
					}
				}
			}
		}
	}
	if len(commands) != 4 {
		t.Fatalf("found %d scan commands in the examples, want 4 (two workflows, run.sh, ci.md)", len(commands))
	}
	for _, c := range commands {
		for _, name := range c.env {
			envNames[name] = true
		}
		for _, arg := range c.args {
			if name, ok := strings.CutPrefix(arg, "--"); ok && !flags[strings.SplitN(name, "=", 2)[0]] {
				t.Errorf("the guide passes %s, which scan does not have", arg)
			}
		}
		if !slices.Contains(c.args, "--analyze") || !slices.Contains(c.args, "--judge") {
			t.Errorf("an example scan is not a judged analysis: %v", c.args)
		}
	}

	// Flags and provider keys the guide's text names.
	guide, err := os.ReadFile(automationGuidePath)
	if err != nil {
		t.Fatal(err)
	}
	var prose strings.Builder
	inFence := false
	for _, line := range strings.SplitAfter(string(guide), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
		} else if !inFence {
			prose.WriteString(line)
		}
	}
	spans := regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(prose.String(), -1)
	for _, span := range spans {
		if strings.HasPrefix(span[1], "audit ") {
			for _, word := range strings.Fields(span[1]) {
				auditFlags[word] = true // audit/cli checks Audit commands in the text
			}
		}
	}
	for _, span := range spans {
		for _, word := range strings.Fields(span[1]) {
			if name, ok := strings.CutPrefix(word, "--"); ok && !flags[name] && !auditFlags[word] {
				t.Errorf("the guide names %s, which neither scan nor an Audit example has", word)
			}
			if strings.HasSuffix(word, "_API_KEY") {
				envNames[word] = true
			}
		}
	}

	for name := range envNames {
		if !scannerReadsEnv(t, name) {
			t.Errorf("the guide gives the scanner %s, which it does not read", name)
		}
	}
	for _, want := range []string{"OPENAI_API_KEY", "GEMINI_API_KEY", "TYPESAFE_API_KEY", "SCAN_FINDINGS_DIR", "JUDGE_DECISION_MODEL"} {
		if !envNames[want] {
			t.Errorf("expected the guide or ci.md to name %s", want)
		}
	}
}

// scannerReadsEnv proves that the scanner uses one environment variable: as a
// provider key or the model, or as the output root of a real run.
func scannerReadsEnv(t *testing.T, name string) bool {
	t.Helper()
	if name == "SCAN_FINDINGS_DIR" {
		root, out := t.TempDir(), t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "app.js"), []byte("const x = 1;\n"), 0600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("SCAN_FINDINGS_DIR", out)
		code := run([]string{"--analyze", root}, io.Discard, io.Discard)
		found, _ := filepath.Glob(filepath.Join(out, "*", "run-*", "findings.json"))
		return code == exitOK && len(found) == 1
	}
	for _, provider := range []string{"openai", "gemini", "jev"} {
		getenv := func(n string) string {
			if n == name {
				return map[string]string{"openai": "gpt-6-luna", "gemini": "gemini-decision-1", "jev": "jev-model"}[provider]
			}
			return ""
		}
		model, key, err := judgeConfiguration(provider, "", getenv)
		if err == nil && (key != "" || model != "") {
			return true
		}
	}
	return false
}

// automationCase is one scan the coverage check reads: what the application
// holds, how the decision model answers, and what the check must say.
type automationCase struct {
	name      string
	source    map[string]string
	status    func(body []byte) int // HTTP status of the stub; 200 answers every question
	env       map[string]string     // settings of the scanner's environment
	noJudge   bool                  // run the guide's command without --judge
	edit      func(uses []any)      // change the saved uses before the check reads them
	scanExit  int
	checkExit int
	says      string // the GitHub annotation the check prints, or "" for none
	runShExit int    // the scan exit code run.sh records for the same run
	runShSays string // the line run.sh prints for it, or "" for none
}

var automationRoutes = map[string]string{"app.js": `import express from 'express';import fs from 'node:fs';const app=express();` +
	`app.get('/one',(req,res)=>{fs.readFileSync(req.query.a);});` +
	`app.get('/two',(req,res)=>{fs.readFileSync(req.query.b);});` +
	`app.get('/three',(req,res)=>{fs.readFileSync(req.query.c);});`}

func always(status int) func([]byte) int { return func([]byte) int { return status } }

// TestAutomationCoverageCheck runs the guide's own Scan command on synthetic
// applications against a local decision-model stub, then the guide's check
// step and run.sh's check on each real run manifest, with jq as the guide uses
// it. The jq paths they read exist in the run manifest schema and in a real
// manifest.
func TestAutomationCoverageCheck(t *testing.T) {
	for _, tool := range []string{"jq", "bash", "sh"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Fatalf("the guide's check step needs %s: %v", tool, err)
		}
	}
	workflowSteps := guideSteps(t, automationGuidePath)
	if len(workflowSteps) != 2 {
		t.Fatalf("the guide has %d workflows", len(workflowSteps))
	}
	steps := workflowSteps[0]
	scanStep := stepNamed(t, steps, "Scan")
	check := stepNamed(t, steps, "Check that Code Scan covered the application").Run
	runSh := runShCheck(t)

	cases := []automationCase{
		{name: "complete", source: automationRoutes, status: always(http.StatusOK)},
		{name: "partly failed", source: automationRoutes, status: func(body []byte) int {
			if bytes.Contains(body, []byte("req.query.b")) {
				return http.StatusBadRequest
			}
			return http.StatusOK
		}, says: "::warning::Some Code Scan assessments are incomplete", runShSays: "app-security: some scan assessments are incomplete"},
		{name: "every request over the token window", source: automationRoutes, status: always(http.StatusOK),
			env: map[string]string{"JUDGE_TPM": "10"}, checkExit: 1, says: "::error::Code Scan judged nothing", runShExit: 4},
		{name: "no judge", source: automationRoutes, status: always(http.StatusOK), noJudge: true,
			checkExit: 1, says: "::error::Code Scan judged nothing", runShExit: 4},
		{name: "a skip reason the check does not know", source: automationRoutes, status: always(http.StatusOK),
			edit: func(uses []any) { setUse(uses[0], "skipped", "future_reason") },
			says: "::warning::Some Code Scan assessments are incomplete", runShSays: "app-security: some scan assessments are incomplete"},
		{name: "every use settled without a judgment", source: automationRoutes, status: always(http.StatusOK),
			edit: func(uses []any) {
				for _, use := range uses {
					setUse(use, "skipped", "evidence_gate")
				}
			},
			says: "::notice::Code Scan found nothing that needed a judgment", runShSays: "app-security: the scan found nothing that needed a judgment"},
		{name: "every assessment failed", source: automationRoutes, status: always(http.StatusBadRequest),
			checkExit: 1, says: "::error::Code Scan judged nothing", runShExit: 4},
		{name: "decision model unreachable", source: automationRoutes, status: always(http.StatusServiceUnavailable),
			checkExit: 1, says: "::error::Code Scan judged nothing", runShExit: 4},
		{name: "account rejected", source: automationRoutes, status: always(http.StatusUnauthorized),
			scanExit: exitError, checkExit: 1, says: "::error::Code Scan judged nothing", runShExit: exitError},
		{name: "nothing needs a judgment", source: map[string]string{"app.js": `import express from 'express';const app=express();` +
			`app.get('/ok',(req,res)=>{res.send('ok');});`}, status: always(http.StatusOK),
			says: "::notice::Code Scan found nothing that needed a judgment", runShSays: "app-security: the scan found nothing that needed a judgment"},
		{name: "empty", source: map[string]string{}, status: always(http.StatusOK),
			checkExit: 1, says: "::error::Code Scan found no entry", runShExit: 4},
		{name: "unsupported language", source: map[string]string{"app.rb": "get '/' do\n  params[:a]\nend\n"}, status: always(http.StatusOK),
			checkExit: 1, says: "::error::Code Scan found no entry", runShExit: 4},
	}
	var complete []byte
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			temp := automationScan(t, tc, scanStep)
			out, code := runGuideScript(t, "bash", check, temp)
			if code != tc.checkExit || !strings.Contains(out, tc.says) || tc.says == "" && strings.Contains(out, "::") {
				t.Fatalf("check exit %d, want %d, saying %q:\n%s", code, tc.checkExit, tc.says, out)
			}
			for _, other := range []string{"::error::", "::warning::", "::notice::"} {
				if !strings.HasPrefix(tc.says, other) && strings.Contains(out, other) {
					t.Errorf("the check also said %s:\n%s", other, out)
				}
			}
			out, _ = runGuideScript(t, "sh", "scan_exit="+strconv.Itoa(tc.scanExit)+"\n"+runSh+"echo scan_exit=$scan_exit\n", temp)
			lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
			wantLines := 1
			if tc.runShSays != "" {
				wantLines = 2
			}
			if len(lines) != wantLines || !strings.HasPrefix(lines[0], tc.runShSays) ||
				lines[len(lines)-1] != "scan_exit="+strconv.Itoa(tc.runShExit) {
				t.Errorf("run.sh printed %q, want %q and scan exit %d", out, tc.runShSays, tc.runShExit)
			}
			if tc.name == "complete" {
				manifests, _ := filepath.Glob(filepath.Join(temp, "scan", "*", "run-*", "scan-run.json"))
				var err error
				if complete, err = os.ReadFile(manifests[0]); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
	t.Run("no run folder", func(t *testing.T) {
		out, code := runGuideScript(t, "bash", check, t.TempDir())
		if code != 1 || !strings.Contains(out, "::error::Code Scan wrote no run folder") {
			t.Fatalf("check exit %d:\n%s", code, out)
		}
	})
	if complete == nil {
		t.Fatal("no complete manifest to check the jq paths against")
	}
	programs := jqProgram.FindAllStringSubmatch(check+runSh, -1)
	if len(programs) != 2 || programs[0][1] != programs[1][1] {
		t.Fatalf("the check step and run.sh must read the manifest with one jq program, found %d", len(programs))
	}
	checkJQPaths(t, check+runSh, complete)
}

// setUse gives a saved use another terminal outcome, as an older or newer
// scanner might write it.
func setUse(use any, outcome, reason string) {
	m := use.(map[string]any)
	m["outcome"], m["reason"] = outcome, reason
}

var jqProgram = regexp.MustCompile(`jq -[er] '([^']+)'`)

// automationScan writes the case's application to <temp>/app, points the
// judge at a stub and runs the guide's Scan step with RUNNER_TEMP=<temp>.
func automationScan(t *testing.T, tc automationCase, step guideStep) string {
	t.Helper()
	for _, key := range []string{"SCAN_OPENAI_MODEL", "SCAN_FINDINGS_DIR", "JUDGE_DECISION_MODEL", "JUDGE_RPM", "JUDGE_TPM",
		"JUDGE_CONCURRENCY", "JUDGE_SKIP_FAMILY", "JUDGE_ONLY_FAMILY", "JUDGE_LIMIT"} {
		t.Setenv(key, "")
	}
	for name := range step.Env {
		t.Setenv(name, "synthetic-noncredential")
	}
	for name, value := range tc.env {
		t.Setenv(name, value)
	}
	temp := t.TempDir()
	app := filepath.Join(temp, "app")
	if err := os.Mkdir(app, 0700); err != nil {
		t.Fatal(err)
	}
	for name, source := range tc.source {
		if err := os.WriteFile(filepath.Join(app, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if status := tc.status(body); status != http.StatusOK {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(status)
			return
		}
		var request struct {
			Questions []struct {
				Name    string
				Choices []struct{ Value string }
			}
		}
		if err := json.Unmarshal(body, &request); err != nil {
			t.Error(err)
		}
		answers := []map[string]string{}
		for _, q := range request.Questions {
			answers = append(answers, map[string]string{"type": "choice", "name": q.Name, "choice": q.Choices[0].Value})
		}
		json.NewEncoder(w).Encode(map[string]any{"model": "gpt-6-luna", "answers": answers, "usage": map[string]int{"input_tokens": 10}})
	}))
	t.Cleanup(server.Close)
	old := newJudgeClient
	t.Cleanup(func() { newJudgeClient = old })
	newJudgeClient = func(provider, model, key string) (*judge.Client, error) {
		c, err := judge.New(provider, model, key)
		if err == nil {
			c.UseEndpoint(server.URL, server.Client())
		}
		return c, err
	}

	commands := toolCommands(step.Run, "scan")
	if len(commands) != 1 {
		t.Fatalf("the Scan step runs %d scans", len(commands))
	}
	vars := map[string]string{"RUNNER_TEMP": temp, "GITHUB_REPOSITORY": "example/app"}
	var args []string
	for i := 0; i < len(commands[0].args); i++ {
		arg := os.Expand(commands[0].args[i], func(name string) string { return vars[name] })
		if tc.noJudge && arg == "--judge" {
			i++
			continue
		}
		if arg == "app" {
			arg = app // the guide's checkout path, relative to the workspace
		}
		args = append(args, arg)
	}
	var stderr bytes.Buffer
	if code := run(args, io.Discard, &stderr); code != tc.scanExit {
		t.Fatalf("scan exit %d, want %d:\n%s", code, tc.scanExit, stderr.String())
	}
	if tc.edit != nil {
		manifests, _ := filepath.Glob(filepath.Join(temp, "scan", "*", "run-*", "scan-run.json"))
		data, err := os.ReadFile(manifests[0])
		if err != nil {
			t.Fatal(err)
		}
		var manifest map[string]any
		if err := json.Unmarshal(data, &manifest); err != nil {
			t.Fatal(err)
		}
		uses := manifest["judgment"].(map[string]any)["uses"].([]any)
		if len(uses) < 3 {
			t.Fatalf("the fixture saved %d uses", len(uses))
		}
		tc.edit(uses)
		if data, err = json.Marshal(manifest); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(manifests[0], data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return temp
}

// runShCheck returns run.sh's check of the scan manifest: from the line that
// finds the manifest to the end of its if block.
func runShCheck(t *testing.T) string {
	t.Helper()
	for _, block := range guideBlocks(t, automationGuidePath) {
		if block.lang != "sh" || !strings.HasPrefix(block.body, "#!/bin/sh\n") {
			continue
		}
		start := strings.Index(block.body, "m=$(ls \"$OUT\"/scan/")
		end := strings.Index(block.body[max(start, 0):], "\nfi\n")
		if start < 0 || end < 0 {
			t.Fatal("run.sh lost its manifest check")
		}
		return block.body[start : start+end+len("\nfi\n")]
	}
	t.Fatal("no run.sh in the guide")
	return ""
}

// runGuideScript runs a script as GitHub Actions or cron would, with the run's
// folder as RUNNER_TEMP for a workflow step and as OUT for run.sh.
func runGuideScript(t *testing.T, shell, script, temp string) (string, int) {
	t.Helper()
	args := []string{"-c", script}
	if shell == "bash" {
		args = []string{"-e", "-c", script} // GitHub's shell for a run step that names none
	}
	cmd := exec.Command(shell, args...)
	cmd.Env = append(os.Environ(), "RUNNER_TEMP="+temp, "OUT="+temp)
	out, err := cmd.CombinedOutput()
	if exit, ok := err.(*exec.ExitError); ok {
		return string(out), exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return string(out), 0
}

// checkJQPaths finds every field path the guide's jq programs read and checks
// that it exists in the run manifest schema and in a real manifest. A path
// read after a pipe or inside map() is resolved below the paths read before it
// in the same program.
func checkJQPaths(t *testing.T, scripts string, realManifest []byte) {
	t.Helper()
	var schema, manifest any
	data, err := os.ReadFile(runManifestSchema)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(realManifest, &manifest); err != nil {
		t.Fatal(err)
	}
	field := regexp.MustCompile(`(\.[a-z_]+)+(\[\])?`)
	checked := 0
	for _, p := range jqProgram.FindAllStringSubmatch(scripts, -1) {
		var bases [][]string
		bases = append(bases, nil)
		for _, f := range field.FindAllString(p[1], -1) {
			path := strings.Split(strings.TrimPrefix(f, "."), ".")
			resolved := false
		search:
			for _, base := range slices.Backward(bases) {
				candidates := [][]string{append(slices.Clone(base), path...)}
				if n := len(base); n > 0 && !strings.HasSuffix(base[n-1], "[]") {
					// map() and select() read each element of an array.
					items := append(slices.Clone(base[:n-1]), base[n-1]+"[]")
					candidates = append(candidates, append(items, path...))
				}
				for _, full := range candidates {
					if schemaHas(t, schema, schema, full) && valueHas(manifest, full) {
						bases = append(bases, full)
						resolved = true
						break search
					}
				}
			}
			if !resolved {
				t.Errorf("jq path %s in %q is not in the run manifest schema and a real manifest", f, p[1])
			}
			checked++
		}
	}
	if checked < 12 {
		t.Fatalf("checked %d jq paths", checked)
	}
}

// schemaHas follows a field path through a JSON schema: $ref, properties,
// items for [] and any branch of allOf, anyOf or oneOf.
func schemaHas(t *testing.T, root, node any, path []string) bool {
	m, ok := node.(map[string]any)
	if !ok {
		return false
	}
	if ref, ok := m["$ref"].(string); ok {
		target := root
		for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
			target = target.(map[string]any)[part]
		}
		if schemaHas(t, root, target, path) {
			return true
		}
	}
	if len(path) == 0 {
		return true
	}
	head, rest := path[0], path[1:]
	if head == "[]" {
		return schemaItems(t, root, m, rest)
	} else if strings.HasSuffix(head, "[]") {
		props, _ := m["properties"].(map[string]any)
		if child, ok := props[strings.TrimSuffix(head, "[]")]; ok && schemaItems(t, root, child, rest) {
			return true
		}
	} else if props, ok := m["properties"].(map[string]any); ok {
		if child, ok := props[head]; ok && schemaHas(t, root, child, rest) {
			return true
		}
	}
	for _, key := range []string{"allOf", "anyOf", "oneOf"} {
		branches, _ := m[key].([]any)
		for _, branch := range branches {
			if schemaHas(t, root, branch, path) {
				return true
			}
		}
	}
	return false
}

func schemaItems(t *testing.T, root, node any, rest []string) bool {
	m, _ := node.(map[string]any)
	if ref, ok := m["$ref"].(string); ok {
		target := root
		for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
			target = target.(map[string]any)[part]
		}
		if schemaItems(t, root, target, rest) {
			return true
		}
	}
	if items, ok := m["items"]; ok && schemaHas(t, root, items, rest) {
		return true
	}
	for _, key := range []string{"allOf", "anyOf", "oneOf"} {
		branches, _ := m[key].([]any)
		for _, branch := range branches {
			if schemaItems(t, root, branch, rest) {
				return true
			}
		}
	}
	return false
}

// valueHas follows a field path through a decoded manifest, stepping into
// every element of an array marked [].
func valueHas(value any, path []string) bool {
	if len(path) == 0 {
		return true
	}
	head, rest := path[0], path[1:]
	name, array := strings.CutSuffix(head, "[]")
	m, ok := value.(map[string]any)
	if !ok {
		return false
	}
	child, ok := m[name]
	if !ok {
		return false
	}
	if !array {
		return valueHas(child, rest)
	}
	items, _ := child.([]any)
	for _, item := range items {
		if !valueHas(item, rest) {
			return false
		}
	}
	return len(items) > 0
}
