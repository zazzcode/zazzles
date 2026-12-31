package cli

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/testprogram"
	"gopkg.in/yaml.v3"
)

// The guide to running Audit and Code Scan in CI or on a schedule, and the
// README section that repeats its comparison command. tools/docguard holds
// their links and workflow shape; scan/cli holds the scanner's part.
var automationAuditPages = []string{"../../docs/automation.md", "../../README.md"}

// automationAuditScripts returns the guide's shell: each workflow step's run
// script by name, and the sh blocks.
func automationAuditScripts(t *testing.T) (steps map[string]string, sh []string) {
	t.Helper()
	steps = map[string]string{}
	inFence, lang, body := false, "", ""
	for _, line := range strings.SplitAfter(string(get(t, automationAuditPages[0])), "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case !inFence && strings.HasPrefix(trimmed, "```"):
			inFence, lang, body = true, strings.TrimPrefix(trimmed, "```"), ""
		case inFence && trimmed == "```":
			inFence = false
			if lang == "sh" {
				sh = append(sh, body)
			}
			if lang != "yaml" {
				continue
			}
			var workflow struct {
				Jobs map[string]struct {
					Steps []struct{ Name, Run string } `yaml:"steps"`
				} `yaml:"jobs"`
			}
			if err := yaml.Unmarshal([]byte(body), &workflow); err != nil {
				t.Fatal(err)
			}
			for _, job := range workflow.Jobs {
				for _, step := range job.Steps {
					if step.Name != "" && step.Run != "" {
						steps[step.Name] = step.Run // docguard holds both workflows' steps equal
					}
				}
			}
		case inFence:
			body += line
		}
	}
	return steps, sh
}

// auditCommands returns the arguments of every audit invocation in a script or
// command line: a command word that is audit or a path ending in /audit.
func auditCommands(script string) [][]string {
	var out [][]string
	script = strings.ReplaceAll(script, "\\\n", " ")
	word := regexp.MustCompile(`"[^"]*"|'[^']*'|[^\s;|&<>]+|[;|&<>]`)
	for _, line := range strings.Split(script, "\n") {
		words := word.FindAllString(line, -1)
		start := true
		for i := 0; i < len(words); i++ {
			w := strings.Trim(words[i], `"'`)
			switch {
			case strings.ContainsAny(words[i], ";|&") || words[i] == "!" || words[i] == "then":
				start = true
			case start && regexp.MustCompile(`^[A-Z_][A-Z0-9_]*=`).MatchString(w):
			case start && (w == "audit" || strings.HasSuffix(w, "/audit")):
				var args []string
				for i++; i < len(words) && !strings.ContainsAny(words[i], ";|&<>"); i++ {
					args = append(args, strings.Trim(words[i], `"'`))
				}
				i--
				out = append(out, args)
				start = false
			default:
				start = false
			}
		}
	}
	return out
}

// TestAutomationGuideAuditCommands: every Audit command the guide and the
// README show uses a subcommand and flags this Audit has, and the Audit step
// keeps Audit's exit code while it prints only Audit's status lines: the
// projects it could not audit and why, and its own audit: and digest: lines,
// never the threshold lines that name vulnerable packages.
func TestAutomationGuideAuditCommands(t *testing.T) {
	steps, sh := automationAuditScripts(t)
	var commands [][]string
	for _, script := range steps {
		commands = append(commands, auditCommands(script)...)
	}
	for _, script := range sh {
		commands = append(commands, auditCommands(script)...)
	}
	for _, page := range automationAuditPages {
		for _, span := range regexp.MustCompile("`(audit [^`]+)`").FindAllStringSubmatch(string(get(t, page)), -1) {
			placeholders := regexp.MustCompile(`<[^>]+>`) // <previous run>
			commands = append(commands, auditCommands(placeholders.ReplaceAllString(span[1], "DIR"))...)
		}
	}
	subcommands := map[string]int{}
	for _, args := range commands {
		if len(args) == 0 {
			t.Fatal("an audit command without a subcommand")
		}
		help := invoke(testEnv(), args[0], "-h")
		flags := map[string]bool{}
		for _, line := range strings.Split(help.stderr+help.stdout, "\n") {
			if name, ok := strings.CutPrefix(line, "  -"); ok {
				flags[strings.Fields(name)[0]] = true
			}
		}
		if len(flags) == 0 {
			t.Fatalf("audit %s -h lists no flags:\n%s", args[0], help.stderr)
		}
		subcommands[args[0]]++
		for _, arg := range args[1:] {
			if name, ok := strings.CutPrefix(arg, "--"); ok && !flags[name] {
				t.Errorf("the guide passes %s to audit %s, which does not have it", arg, args[0])
			}
		}
	}
	// The two workflows' Audit steps are one entry; run.sh adds run and compare;
	// the guide's text names `audit run` and shows compare, and the README shows compare.
	if subcommands["run"] != 3 || subcommands["compare"] != 3 {
		t.Fatalf("found audit commands %v", subcommands)
	}

	step, found := steps["Audit"]
	if !found {
		t.Fatal("the guide lost its Audit step")
	}
	runnerTemp := t.TempDir()
	app := filepath.Join(runnerTemp, "app")
	shellPath := os.Getenv("PATH") // the step's bash and grep; fakeTools narrows PATH to a fake npm
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	fakeTools(t, "npm")
	put(t, filepath.Join(app, "package.json"), []byte(`{"name":"fixture","version":"1.0.0","dependencies":{"a":"1.0.0"}}`))
	args := auditCommands(step)[0]
	for i, arg := range args {
		args[i] = strings.ReplaceAll(arg, "$RUNNER_TEMP", runnerTemp)
		if arg == "app" {
			args[i] = app
		}
	}
	missingLock := invoke(testEnv(), args...)
	if missingLock.code != exitNotClean || !strings.Contains(missingLock.stderr, "(npm): missing package-lock.json") {
		t.Fatalf("audit of a project without a lockfile: exit %d\n%s\n%s", missingLock.code, missingLock.stderr, missingLock.stdout)
	}

	var threshold bytes.Buffer
	findings := model.Findings{FailOn: "high", Projects: []model.Project{
		{Dir: "web", Ecosystem: "npm", Status: "audited", Libraries: []model.Library{
			{Name: "fixture-package", Version: "1.0.0", Advisories: []model.Advisory{{IDs: []string{"GHSA-fixture"}, Severity: "high"}}},
		}},
		{Dir: "api", Ecosystem: "python", Status: "failed", Reason: "fixture reason"},
	}}
	thresholdCode := finishWith(findings, runnerTemp, digestSummary{notice: "digest: not written: fixture"}, io.Discard, &threshold)
	if !strings.Contains(threshold.String(), "threshold met: web (npm) · fixture-package") {
		t.Fatalf("no threshold line to filter:\n%s", threshold.String())
	}

	for _, tc := range []struct {
		name, stderr string
		code         int
		shown        []string
	}{
		{"missing lockfile", missingLock.stderr, missingLock.code, []string{"(npm): missing package-lock.json", "audit: completed with incomplete project coverage"}},
		{"threshold met", threshold.String(), thresholdCode, []string{"api (python): fixture reason", "audit: completed with incomplete project coverage", "digest: not written: fixture"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.code == 0 {
				t.Fatalf("fixture %s should fail the gate", tc.name)
			}
			temp := t.TempDir()
			put(t, filepath.Join(temp, "stderr"), []byte(tc.stderr))
			stub := "#!/bin/sh\ncat \"" + filepath.Join(temp, "stderr") + "\" >&2\nexit " + strconv.Itoa(tc.code) + "\n"
			if err := os.Mkdir(filepath.Join(temp, "bin"), 0o755); err != nil {
				t.Fatal(err)
			}
			testprogram.Write(t, filepath.Join(temp, "bin", "audit"), []byte(stub))
			cmd := exec.Command(bash, "-e", "-c", step) // GitHub's shell for a run step that names none
			cmd.Env = append(os.Environ(), "RUNNER_TEMP="+temp, "PATH="+shellPath)
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			code := 0
			if exit, ok := err.(*exec.ExitError); ok {
				code = exit.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			shown := strings.Split(strings.TrimSuffix(stderr.String(), "\n"), "\n")
			if code != tc.code || stdout.Len() != 0 || len(shown) != len(tc.shown) {
				t.Fatalf("Audit step exit %d (want %d), printed:\n%s%s", code, tc.code, stdout.String(), stderr.String())
			}
			for i, want := range tc.shown {
				if !strings.Contains(shown[i], want) {
					t.Errorf("line %d = %q, want %q", i, shown[i], want)
				}
			}
			if strings.Contains(stderr.String(), "threshold met") || strings.Contains(stderr.String(), "fixture-package") {
				t.Errorf("the Audit step printed a vulnerable package:\n%s", stderr.String())
			}
		})
	}
}
