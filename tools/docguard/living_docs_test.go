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

var judgeLimitPatterns = []*regexp.Regexp{
	regexp.MustCompile(`--judge-limit`),
	regexp.MustCompile(`JUDGE_LIMIT`),
	regexp.MustCompile(`(?i)\b(limit|cap|restrict)(s|ed|ing)?\b[^.\n]{0,60}\b(judged?|judging|judgment|assessment)\s+requests?\b`),
	regexp.MustCompile(`(?i)\b(judge|judging|judgment)\s+(request\s+)?(limit|cap)s?\b`),
	regexp.MustCompile(`(?i)\brequest\s+caps?\b|\buncapped\b|\bdefault\s+no\s+cap\b`),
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
			text := strings.Join(strings.Fields(string(data)), " ")
			text = strings.ReplaceAll(text, allowedJudgingRule, "")
			for _, pattern := range judgeLimitPatterns {
				for _, m := range pattern.FindAllString(text, -1) {
					t.Errorf("%s: %q tells a reader to limit judging; scans judge every finding that needs it", filepath.ToSlash(path), m)
				}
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
