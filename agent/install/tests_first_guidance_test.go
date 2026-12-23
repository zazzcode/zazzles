package main

import (
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestInstallTestsFirst holds the rule that the tests work before the first
// upgrade: the card says what to do, and every card that puts the runtime
// first names it, in both copies.
func TestInstallTestsFirst(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, tc := range []struct {
		file string
		want []string
	}{
		{"SKILL.md", []string{"only [working tests](references/tests.md) come before it", "[working tests first](references/tests.md)"}},
		{"references/dependencies.md", []string{"make the [tests work](tests.md) before the first upgrade"}},
		{"references/stack.md", []string{"put [working tests](tests.md) first", "that draft is then the base for the runtime layer"}},
		{"references/runtimes.md", []string{"after the [tests work](tests.md)"}},
		{"references/strategy.md", []string{"make the [tests work](tests.md) before the first change"}},
		{"references/behavior.md", []string{"before dependency work, make the [tests work](tests.md)", "(starter `.zazzles/standards/writing-tests.md`)"}},
		{"references/tests.md", []string{
			"`.zazzles/standards/writing-tests.md`", "succeeds with zero tests counts as no tests", "change no application code",
			"the new suite must fail", "upgrade the tool and the runtime in the same draft", "on the old version, before any upgrade",
			"cover only the code that uses a package that will change", "missing, empty and wrong-typed input",
			"what the application does today", "every later draft must be able to run these tests"}},
	} {
		for _, dir := range []string{skillDir, guidesDir} {
			t.Run(dir+"/"+tc.file, func(t *testing.T) {
				body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, target, dir+"/"+tc.file))), " ")
				for _, phrase := range tc.want {
					if !strings.Contains(body, phrase) {
						t.Errorf("%s omits %q", tc.file, phrase)
					}
				}
			})
		}
	}
}

// TestWritingTestsStandards holds the four seeded standards: the general one
// names no language's tool, each language file sends the reader to it and says
// which command can succeed without a test, and their links resolve.
func TestWritingTestsStandards(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	link := regexp.MustCompile(`\]\(([^)#]+)`)
	for file, want := range map[string][]string{
		testsStandard: {"on the old version first", "a request that must be refused", "one table of cases", "local stand-in",
			"in any order", "see the test fail", "never delete, skip or loosen a test", "when no tests run"},
		testsJavaScript: {"(writing-tests.md)", "the node.js test runner succeeds with zero tests", "await or return every one", "can skip install scripts"},
		testsPython:     {"(writing-tests.md)", "`xfail_strict = true`", "`unittest` succeeds with zero tests before python 3.12", "a mocked library call does not test"},
		testsPHP:        {"(writing-tests.md)", "`--fail-on-empty-test-suite`", "`--fail-on-warning`", "`--fail-on-risky`", "production settings"},
	} {
		t.Run(path.Base(file), func(t *testing.T) {
			text := readFixture(t, target, file)
			body := strings.Join(strings.Fields(strings.ToLower(text)), " ")
			for _, phrase := range want {
				if !strings.Contains(body, phrase) {
					t.Errorf("omits %q", phrase)
				}
			}
			if file == testsStandard {
				for _, tool := range []string{"jest", "vitest", "pytest", "phpunit", "go test"} {
					if strings.Contains(body, tool) {
						t.Errorf("the general standard names %q", tool)
					}
				}
			}
			for _, m := range link.FindAllStringSubmatch(text, -1) {
				if readFixture(t, target, path.Join(path.Dir(file), m[1])) == "" {
					t.Errorf("link %s is empty", m[1])
				}
			}
		})
	}
}
