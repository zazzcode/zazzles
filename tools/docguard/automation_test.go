package docguard

import (
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"gopkg.in/yaml.v3"
)

// automationGuide is the guide to running Audit and Code Scan in CI or on a
// schedule. automationPages are it and the pages that link it or that it
// changed. Flags, environment variables and the coverage check step are tested
// against the tools in scan/cli and audit/cli.
const automationGuide = "../../docs/automation.md"

var automationPages = []string{
	automationGuide, "../../README.md", "../../docs/README.md", "../../docs/scan/ci.md",
	"../../docs/audit/README.md", "../../docs/scan/running-scans.md",
}

type fencedBlock struct{ lang, body string }

// fencedBlocks returns the fenced code blocks of a Markdown page in order.
func fencedBlocks(text string) []fencedBlock {
	var out []fencedBlock
	var current *fencedBlock
	for _, line := range strings.SplitAfter(text, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case current == nil && strings.HasPrefix(trimmed, "```"):
			current = &fencedBlock{lang: strings.TrimPrefix(trimmed, "```")}
		case current != nil && trimmed == "```":
			out = append(out, *current)
			current = nil
		case current != nil:
			current.body += line
		}
	}
	return out
}

func readPage(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// automationWorkflows parses the guide's two GitHub Actions examples.
func automationWorkflows(t *testing.T) (schedule, pullRequest map[string]any) {
	t.Helper()
	for _, block := range fencedBlocks(readPage(t, automationGuide)) {
		if block.lang != "yaml" {
			continue
		}
		var workflow map[string]any
		if err := yaml.Unmarshal([]byte(block.body), &workflow); err != nil {
			t.Fatalf("a workflow does not parse: %v\n%s", err, block.body)
		}
		switch workflow["name"] {
		case "security-maintenance":
			schedule = workflow
		case "security-pull-request":
			pullRequest = workflow
		default:
			t.Fatalf("unexpected workflow %v", workflow["name"])
		}
	}
	if schedule == nil || pullRequest == nil {
		t.Fatal("the guide lost its scheduled or pull-request workflow")
	}
	return schedule, pullRequest
}

func workflowSteps(t *testing.T, workflow map[string]any) []map[string]any {
	t.Helper()
	jobs, _ := workflow["jobs"].(map[string]any)
	job, _ := jobs["audit-and-scan"].(map[string]any)
	raw, _ := job["steps"].([]any)
	var steps []map[string]any
	for _, step := range raw {
		m, ok := step.(map[string]any)
		if !ok {
			t.Fatalf("step %v is not a mapping", step)
		}
		steps = append(steps, m)
	}
	if len(steps) < 8 {
		t.Fatalf("workflow %v has %d steps", workflow["name"], len(steps))
	}
	return steps
}

// TestAutomationGuideWorkflows holds what the guide says about its two
// workflows: the pull-request file differs from the scheduled one only in the
// trigger, the concurrency, the Scan condition and the step that says the scan
// was skipped. The provider key reaches only the Scan step, from the secret
// store, and nothing is uploaded unless the repository opted in.
func TestAutomationGuideWorkflows(t *testing.T) {
	schedule, pullRequest := automationWorkflows(t)
	for _, workflow := range []map[string]any{schedule, pullRequest} {
		if !reflect.DeepEqual(workflow["permissions"], map[string]any{"contents": "read"}) {
			t.Errorf("%v permissions = %v, want contents: read only", workflow["name"], workflow["permissions"])
		}
		on, _ := workflow["on"].(map[string]any)
		if _, found := on["pull_request_target"]; found {
			t.Errorf("%v runs on pull_request_target", workflow["name"])
		}
	}
	if c, _ := schedule["concurrency"].(map[string]any); c["cancel-in-progress"] != false {
		t.Error("the scheduled workflow must never cancel a run in progress")
	}
	if c, _ := pullRequest["concurrency"].(map[string]any); c["cancel-in-progress"] != true || !strings.Contains(c["group"].(string), "github.ref") {
		t.Error("the pull-request workflow must keep one run per ref")
	}

	scheduled, pr := workflowSteps(t, schedule), workflowSteps(t, pullRequest)
	const skippedStep = "Say that Code Scan was skipped"
	var prWithoutSkip []map[string]any
	for _, step := range pr {
		if step["name"] != skippedStep {
			prWithoutSkip = append(prWithoutSkip, step)
		}
	}
	if len(prWithoutSkip) != len(pr)-1 || len(prWithoutSkip) != len(scheduled) {
		t.Fatalf("the pull-request workflow should add exactly the step %q", skippedStep)
	}
	for i := range scheduled {
		a, b := scheduled[i], prWithoutSkip[i]
		if a["name"] == "Scan" && b["name"] == "Scan" {
			a, b = without(a, "if"), without(b, "if")
			if !strings.Contains(prWithoutSkip[i]["if"].(string), "github.event.pull_request.head.repo.full_name == github.repository") ||
				!strings.Contains(prWithoutSkip[i]["if"].(string), "dependabot[bot]") {
				t.Error("the pull-request Scan step must skip forks and Dependabot")
			}
		}
		if !reflect.DeepEqual(a, b) {
			t.Errorf("step %d (%v) differs between the workflows:\n%v\n%v", i, scheduled[i]["name"], a, b)
		}
	}

	ci := fencedBlocks(readPage(t, "../../docs/scan/ci.md"))
	var ciSteps []map[string]any
	for _, block := range ci {
		if block.lang == "yaml" {
			if err := yaml.Unmarshal([]byte(block.body), &ciSteps); err != nil {
				t.Fatalf("the ci.md example does not parse: %v", err)
			}
		}
	}
	if len(ciSteps) != 2 {
		t.Fatalf("ci.md example has %d steps, want 2", len(ciSteps))
	}
	for _, steps := range [][]map[string]any{scheduled, pr, ciSteps} {
		for _, step := range steps {
			uses, _ := step["uses"].(string)
			if strings.HasPrefix(uses, "actions/upload-artifact@") &&
				step["if"] != "${{ always() && vars.ZAZZLES_PRIVATE_ARTIFACTS == 'true' }}" {
				t.Errorf("step %v uploads reports on %v, not exactly on the private-repository opt-in", step["name"], step["if"])
			}
			if want, ok := exactConditions[stringValue(step["name"])]; ok && step["if"] != want {
				t.Errorf("step %v runs on %v, want %s", step["name"], step["if"], want)
			}
			if strings.HasPrefix(uses, "actions/checkout@") {
				with, _ := step["with"].(map[string]any)
				if with["persist-credentials"] != false {
					t.Errorf("checkout %v keeps credentials", with)
				}
			}
			env, _ := step["env"].(map[string]any)
			for name, value := range env {
				if strings.HasSuffix(name, "_API_KEY") {
					if value != "${{ secrets."+name+" }}" {
						t.Errorf("%s comes from %v, not the secret store", name, value)
					}
					if run := stringValue(step["run"]); !strings.Contains(run, "/scan\" --analyze") && !strings.Contains(run, "/scan --analyze") {
						t.Errorf("step %v gets %s but runs no scan", step["name"], name)
					}
				}
			}
		}
	}
}

// exactConditions are the conditions the guide's text explains: the check runs
// whenever the scan ran, also after a failed scan, and the notice appears
// exactly when nothing was uploaded.
var exactConditions = map[string]string{
	"Check that Code Scan covered the application": "${{ !cancelled() && steps.scan.outcome != 'skipped' }}",
	"Say that reports were not kept":               "${{ always() && vars.ZAZZLES_PRIVATE_ARTIFACTS != 'true' }}",
	"Say that Code Scan was skipped":               "${{ !cancelled() && steps.scan.outcome == 'skipped' }}",
}

func without(m map[string]any, key string) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		if k != key {
			out[k] = v
		}
	}
	return out
}

func stringValue(v any) string {
	s, _ := v.(string)
	return s
}

// TestAutomationGuideShellParses checks the syntax of every script the guide
// shows: run.sh with sh, and each workflow step with bash, the shell GitHub
// Actions uses for run steps.
func TestAutomationGuideShellParses(t *testing.T) {
	schedule, pullRequest := automationWorkflows(t)
	scripts := 0
	for _, workflow := range []map[string]any{schedule, pullRequest} {
		for _, step := range workflowSteps(t, workflow) {
			if run := stringValue(step["run"]); run != "" {
				shellSyntax(t, "bash", run)
				scripts++
			}
		}
	}
	runScripts := 0
	for _, block := range fencedBlocks(readPage(t, automationGuide)) {
		if block.lang == "sh" && strings.HasPrefix(block.body, "#!/bin/sh\n") {
			shellSyntax(t, "sh", block.body)
			runScripts++
		}
	}
	if scripts < 10 || runScripts != 1 {
		t.Fatalf("checked %d step scripts and %d run.sh scripts", scripts, runScripts)
	}
}

func shellSyntax(t *testing.T, shell, script string) {
	t.Helper()
	cmd := exec.Command(shell, "-n")
	cmd.Stdin = strings.NewReader(script)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("%s -n: %v\n%s\n%s", shell, err, out, script)
	}
}

// commandPattern finds an invocation of a Zazzles tool in a code block: the
// tool's name as a word or the last element of a path, followed by an argument.
var commandPattern = regexp.MustCompile(`(?m)(?:^|[\s"/])(scan|audit|remediate)"?\s+-`)

// TestAutomationGuideExamples holds the examples to the rules every page
// follows: no judge limit, and a provider key only from the environment, set
// from the CI secret store or the host's credential store. The guide shows no
// remediate command until its remediation section, which brings a test for
// them.
func TestAutomationGuideExamples(t *testing.T) {
	keyLiteral := regexp.MustCompile(`\b(sk-[A-Za-z0-9_-]{8,}|AIza[0-9A-Za-z_-]{20,})`)
	keyArgument := regexp.MustCompile(`--[a-z-]*key[a-z-]*[ =]`)
	for _, page := range []string{automationGuide, "../../docs/scan/ci.md"} {
		for _, block := range fencedBlocks(readPage(t, page)) {
			if m := judgeLimitMatches(block.body); len(m) != 0 {
				t.Errorf("%s: an example limits judging: %q", page, m)
			}
			if keyLiteral.MatchString(block.body) || keyArgument.MatchString(block.body) {
				t.Errorf("%s: an example puts a key on a command line or in the text:\n%s", page, block.body)
			}
			for _, m := range commandPattern.FindAllStringSubmatch(block.body, -1) {
				if m[1] == "remediate" {
					t.Errorf("%s: a remediate command has no flag test yet: %q", page, m[0])
				}
			}
			for _, line := range strings.Split(block.body, "\n") {
				if i := strings.Index(line, "_API_KEY="); i >= 0 && !strings.HasPrefix(line[i+len("_API_KEY="):], "$key ") {
					t.Errorf("%s: a key is set from something other than the credential store: %q", page, line)
				}
			}
		}
	}
}

// TestAutomationGuideLinksResolve: every relative link of the guide and the
// pages that link it names a file that exists and, with a fragment, a heading
// or an explicit anchor of that file.
func TestAutomationGuideLinksResolve(t *testing.T) {
	links := 0
	for _, page := range automationPages {
		links += checkLinks(t, page)
	}
	if links < 100 {
		t.Fatalf("checked %d links; the pages lost their links", links)
	}
}

var inlineLink = regexp.MustCompile(`\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)

// checkLinks reports every relative link of a page that names no file, heading or
// anchor, and returns how many links it checked.
func checkLinks(t *testing.T, page string) (links int) {
	t.Helper()
	for _, m := range inlineLink.FindAllStringSubmatch(withoutCode(readPage(t, page)), -1) {
		target := m[1]
		if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
			continue
		}
		links++
		file, fragment, _ := strings.Cut(target, "#")
		resolved := page
		if file != "" {
			resolved = path.Join(path.Dir(page), file)
		}
		info, err := os.Stat(filepath.FromSlash(resolved))
		if err != nil {
			t.Errorf("%s: link %s: %v", page, target, err)
			continue
		}
		if fragment == "" {
			continue
		}
		if info.IsDir() || !strings.HasSuffix(resolved, ".md") {
			t.Errorf("%s: link %s has a fragment but no Markdown file", page, target)
			continue
		}
		if !markdownAnchors(readPage(t, resolved))[fragment] {
			t.Errorf("%s: link %s names no heading or anchor of %s", page, target, resolved)
		}
	}
	return links
}

// withoutCode blanks fenced code blocks, whose text is not rendered as links.
func withoutCode(text string) string {
	var b strings.Builder
	inside := false
	for _, line := range strings.SplitAfter(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inside = !inside
			b.WriteString("\n")
			continue
		}
		if inside {
			b.WriteString("\n")
		} else {
			b.WriteString(line)
		}
	}
	return b.String()
}

var explicitAnchor = regexp.MustCompile(`<a\s+(?:id|name)="([^"]+)"`)
var headingLink = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)

// markdownAnchors returns the fragments a page answers to, as GitHub renders
// them: explicit anchors and heading slugs, with -1, -2 for repeated headings.
func markdownAnchors(text string) map[string]bool {
	anchors := map[string]bool{}
	for _, m := range explicitAnchor.FindAllStringSubmatch(text, -1) {
		anchors[m[1]] = true
	}
	seen := map[string]int{}
	for _, line := range strings.Split(withoutCode(text), "\n") {
		trimmed := strings.TrimLeft(line, "#")
		if len(trimmed) == len(line) || len(line)-len(trimmed) > 6 || !strings.HasPrefix(trimmed, " ") {
			continue
		}
		heading := headingLink.ReplaceAllString(strings.TrimSpace(trimmed), "$1")
		var slug strings.Builder
		for _, r := range strings.ToLower(heading) {
			switch {
			case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
				slug.WriteRune(r)
			case r == ' ':
				slug.WriteRune('-')
			}
		}
		s := slug.String()
		if n := seen[s]; n > 0 {
			anchors[s+"-"+strconv.Itoa(n)] = true
		} else {
			anchors[s] = true
		}
		seen[s]++
	}
	return anchors
}
