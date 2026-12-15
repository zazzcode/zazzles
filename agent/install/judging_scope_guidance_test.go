package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// judgingScopeRule is the installed rule that an agent never limits judging.
const judgingScopeRule = "Never limit how many findings are judged; to scan less, scan one route, GraphQL resolver or entry."

// Both installed copies carry the rule, and neither passes the test parameter.
func TestInstallJudgingScopeGuidance(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		path := dir + "/references/sources.md"
		body := strings.Join(strings.Fields(readFixture(t, target, path)), " ")
		if !strings.Contains(body, judgingScopeRule) {
			t.Errorf("%s lacks the judging scope rule", path)
		}
		for _, banned := range []string{"--judge-limit", "JUDGE_LIMIT"} {
			if strings.Contains(body, banned) {
				t.Errorf("%s names %s", path, banned)
			}
		}
	}
}
