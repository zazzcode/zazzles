package docguard

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// livingDocuments are what a person or agent reads to work today. None of them
// may pass the judge limit parameter, name the retired variable or tell anyone
// to limit, cap or restrict judged requests. docs/contributing.md documents the
// test parameter and is the one allowed page.
var livingDocuments = []string{
	"../../docs", "../../README.md", "../../scan/README.md", "../../AGENTS.md", "../../.agents/skills",
	"../../agent/assets", "../../agent/install", "../../.env.sample", "../../.zazz/docs",
	"../../.zazz/standards", "../../.zazz/architecture", "../../.zazz/project",
}

// livingDocumentExceptions are pages these rules do not cover: the guide that
// documents the parameter and a dated proposal that records the commands of its
// time beneath the dated-record notice.
var livingDocumentExceptions = map[string]bool{
	"../../docs/contributing.md": true,
	"../../.zazz/project/analyzer-hardening-and-wire-efficiency-proposal.md": true,
}

// allowedJudgingRule is the installed rule that an agent never limits judging.
const allowedJudgingRule = "Never limit how many findings are judged; to scan less, scan one route, GraphQL resolver or entry."

// judgeLimitPatterns are the one source of the guard's rules. They catch the
// parameter and variable in any spelling, and cap, limit, restrict or budget
// wording for judge or model requests, calls, judged findings and
// assessments. Rate pacing, request size and discovery wording is allowed.
var judgeLimitPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)judge[-_]limit`),
	regexp.MustCompile(`(?i)\b(limit|cap|restrict|budget)(s|ed|ing)?(\s+on)?\s+(the\s+number\s+of\s+|how\s+many\s+)?(primary\s+)?(model|judge|judged|judging|judgment|assessment)\s+(requests?|calls?|findings?|assessments?|slots?)\b`),
	regexp.MustCompile(`(?i)\b(cap|limit|restrict)(s|ed|ing)?\s+(the\s+)?(judge|judging|judgment|assessments?)\b`),
	regexp.MustCompile(`(?i)\b(judge|judging|judgment|assessment)\s+(request\s+|call\s+)?(caps?|limits?|budgets?)\b`),
	regexp.MustCompile(`(?i)\b(model\s+)?(requests?|calls?)\s+(caps?|budgets?)\b|\bmodel\s+(request\s+|call\s+)?(caps?|budgets?)\b`),
	regexp.MustCompile(`(?i)\buncapped\b|\bdefault\s+no\s+cap\b`),
}

// judgeLimitMatches returns every phrase of text that tells a reader to limit judging.
func judgeLimitMatches(text string) []string {
	text = strings.ReplaceAll(strings.Join(strings.Fields(text), " "), allowedJudgingRule, "")
	var out []string
	for _, pattern := range judgeLimitPatterns {
		out = append(out, pattern.FindAllString(text, -1)...)
	}
	return out
}

func TestJudgeLimitPatterns(t *testing.T) {
	for _, text := range []string{
		"--judge-limit 5", "-judge-limit 5", "judge_limit: 5", "JUDGE_LIMIT=5",
		"Cap the number of model requests at 50", "Limit the number of judge calls", "Set a request budget",
		"Cap judged findings at 25", "Use a judging budget of 40 requests", "Set the assessment cap to 5",
		"Cap the judge at 10 requests", "Primary assessment requests are uncapped.",
		"The cap limits primary assessment requests.", "Optional cap on primary assessment requests.",
	} {
		if len(judgeLimitMatches(text)) == 0 {
			t.Errorf("not caught: %q", text)
		}
	}
	for _, text := range []string{
		"Set JUDGE_RPM and JUDGE_TPM just under the account's request and token limits.",
		"RPM and TPM pacing still apply to every request, so a low RPM limits throughput more than concurrency does.",
		"Pacing limits requests per minute.",
		"A record whose required evidence alone is over the request limit (`evidence_too_large`) is kept.",
		"The request size limit is 64 KiB.",
		"`--discovery-limit` bounds additional discovery attempts independently of security judgments.",
		"Each record gets at most one follow-up; discovery has its own allowance.",
		"The `Decision-model limits` line in the report counts every attempt.",
		"Missing required material, conflicting selection or size limits prevent a model request.",
		"A record with an unresolved judged limit is never Protected.",
		"What the request size budget shed to fit it.",
		allowedJudgingRule,
	} {
		if m := judgeLimitMatches(text); len(m) != 0 {
			t.Errorf("caught %q in %q", m, text)
		}
	}
}

func TestLivingDocumentsHaveNoJudgeLimit(t *testing.T) {
	checked := 0
	for _, root := range livingDocuments {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			slash := filepath.ToSlash(path)
			// Sample run records keep the commands their runs used; their READMEs guide readers.
			sampleRecord := strings.HasPrefix(slash, "../../docs/samples/") && d.Name() != "README.md"
			if sampleRecord || livingDocumentExceptions[slash] || !livingDocumentText(path) {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			checked++
			for _, m := range judgeLimitMatches(string(data)) {
				t.Errorf("%s: %q tells a reader to limit judging; scans judge every finding that needs it", filepath.ToSlash(path), m)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if checked < 50 {
		t.Fatalf("checked %d documents; the walk lost its roots", checked)
	}
}

// livingDocumentText selects prose and installed text, not Go sources or tests.
func livingDocumentText(path string) bool {
	if filepath.Base(path) == ".env.sample" {
		return true
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".yaml", ".yml", ".sh", ".txt":
		return true
	}
	return false
}
