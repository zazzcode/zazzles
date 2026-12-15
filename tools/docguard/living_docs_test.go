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
var judgeLimitPatterns = func() []*regexp.Regexp {
	const (
		verb    = `(limit|cap|restrict|budget)(s|ed|ing)?`
		judge   = `(model|decision[- ]model|llm|judge|judged|judging|judgment|assessment)`
		counted = `(requests?|calls?|findings?|assessments?|slots?)`
	)
	var out []*regexp.Regexp
	for _, p := range []string{
		`judge[-_]limit`,
		// "Cap the number of model requests", "Limit LLM calls"
		`\b` + verb + `(\s+on)?\s+(the\s+number\s+of\s+|how\s+many\s+)?(primary\s+)?` + judge + `\s+` + counted + `\b`,
		// "Cap the judge at 10", "Restrict the decision model to 30 requests"
		`\b(cap|limit|restrict)(s|ed|ing)?\s+(the\s+)?(judge|judging|judgment|assessments?|decision[- ]model|llm)\b`,
		// "Limit how many findings the judge assesses"
		`\b(cap|limit|restrict)(s|ed|ing)?\s+how\s+many\s+(findings|requests|calls)\b`,
		// "a budget of 20 judged findings", "Limit the scan to 40 judged requests"
		`\b(limit|cap|budget)\b[^.]{0,30}?\b\d+\s+` + judge + `\s+` + counted + `\b`,
		// "Set max judge requests to 10", "Keep model calls under 20 per scan"
		`\bmax(imum)?\s+` + judge + `\s+` + counted + `\b`,
		`\bkeep\s+` + judge + `\s+` + counted + `\s+(under|below)\s+\d+`,
		// "judging budget", "assessment cap", "request budget", "model call budgets"
		`\b(judge|judging|judgment|assessment)\s+(request\s+|call\s+)?(caps?|limits?|budgets?)\b`,
		`\b(model\s+)?(requests?|calls?)\s+(caps?|budgets?)\b`,
		`\buncapped\b|\bdefault\s+no\s+cap\b`,
	} {
		out = append(out, regexp.MustCompile(`(?i)`+p))
	}
	return out
}()

// pacingSentence marks a sentence about rate pacing, concurrency or a feature
// that is not used; such a sentence limits no judging.
var pacingSentence = regexp.MustCompile(`(?i)per minute|at once|in flight|\brate limits?\b|\bare not used\b`)

// judgeLimitMatches returns every phrase of text that tells a reader to limit judging.
func judgeLimitMatches(text string) []string {
	text = strings.ReplaceAll(strings.Join(strings.Fields(text), " "), allowedJudgingRule, "")
	var out []string
	for _, sentence := range regexp.MustCompile(`[.;!?](\s|$)`).Split(text, -1) {
		if pacingSentence.MatchString(sentence) {
			continue
		}
		for _, pattern := range judgeLimitPatterns {
			out = append(out, pattern.FindAllString(sentence, -1)...)
		}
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
		"Set a budget of 20 judged findings per scan.", "Limit how many findings the judge assesses.",
		"Restrict the decision model to 30 requests.", "Cap decision-model requests at 10.", "Limit LLM calls per run.",
		"Limit the scan to 40 judged requests.", "Set max judge requests to 10.", "Keep model calls under 20 per scan.",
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
		"The provider enforces a rate limit on model requests.", "JUDGE_RPM limits judge requests per minute.",
		"Pacing caps model calls per minute; it never skips one.", "Concurrency limits how many judge requests run at once.",
		"Model call budgets are not used.",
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
