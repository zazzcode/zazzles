package main

import (
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// pastTestsDraft finds a sentence that sends independent work to the plain base,
// or to the tests draft without a word about the removals that follow it.
var pastTestsDraft = regexp.MustCompile("independent`? actions [^.]*the ((original )?base|tests draft)( when there is one)?\\.")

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
		{"SKILL.md", []string{"[working tests](references/tests.md), a needed", "come before it. no package upgrade that depends on the runtime does, except the test tool's", "[working tests first](references/tests.md)"}},
		{"references/dependencies.md", []string{"make the [tests work](tests.md) before the first upgrade", "[one rule](stack.md#what-a-draft-stands-on) says what each draft stands on"}},
		{"references/stack.md", []string{"put [working tests](tests.md) first", "or when sibling drafts follow", "that layer is the tests draft", "a draft stands on the draft of its unit's `parent`", "their draft comes right after the tests", "stands on the last of the tests and removals drafts"}},
		{"references/runtimes.md", []string{"after the [tests work](tests.md)", "[one rule](stack.md#what-a-draft-stands-on) says what each draft stands on"}},
		{"references/recommendations.md", []string{"when it needs the newer one, [move it](stack.md#what-a-draft-stands-on)"}},
		{"references/strategy.md", []string{"make the [tests work](tests.md) before the first change", "trial each step on [what its draft stands on](stack.md#what-a-draft-stands-on)"}},
		{"references/behavior.md", []string{"before dependency work, make the [tests work](tests.md)", "(starter `.zazzles/standards/writing-tests.md`)"}},
		{"references/tests.md", []string{
			"indexed standards for tests say (starters `.zazzles/standards/writing-tests.md`", "repair the setup without changing application code",
			"every later draft builds on the first one", "succeeds with zero tests counts as no tests", "change no application code",
			"the new suite must fail", "upgrade the tool and the runtime in the same draft", "[one rule](stack.md#what-a-draft-stands-on) places it and the removals of unused packages. test the removals with the old tool on the old runtime. if no test runs there, the pr says so", "on the old version, before any upgrade",
			"cover only the code that uses a package that will change", "missing, empty and wrong-typed input",
			"what the application does today", "every later draft must be able to run these tests",
			"before it removes or upgrades anything",
			"[one rule](stack.md#what-a-draft-stands-on) says what stands on it", "only when a version is forced, or when you have to change application code", "compare audit results with the original baseline"}},
	} {
		for _, dir := range []string{skillDir, guidesDir} {
			t.Run(dir+"/"+tc.file, func(t *testing.T) {
				body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, target, dir+"/"+tc.file))), " ")
				for _, phrase := range tc.want {
					if !strings.Contains(body, phrase) {
						t.Errorf("%s omits %q", tc.file, phrase)
					}
				}
				// Without the tests draft, a sibling loses the new tests.
				if m := pastTestsDraft.FindString(body); m != "" {
					t.Errorf("%s sends independent work past the tests draft: %q", tc.file, m)
				}
			})
		}
	}
}

// TestGuidesPutTestsFirst holds the same order in the public guides.
func TestGuidesPutTestsFirst(t *testing.T) {
	for file, want := range map[string]string{
		"running-a-remediation.md": "or on the last of the drafts with the [working tests](#make-the-tests-work-first) and the [removals](",
		"planning-review-units.md": "missing or broken tests come first. when they are more than a few files, or when siblings follow, they get a draft of their own and the other units build on it. a draft that removes packages that nothing uses comes next, and the other units then build on that one",
	} {
		body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, filepath.Join("..", "..", "docs", "agent"), file))), " ")
		if !strings.Contains(body, want) {
			t.Errorf("%s omits %q", file, want)
		}
		if m := pastTestsDraft.FindString(body); m != "" {
			t.Errorf("%s sends independent work past the tests draft: %q", file, m)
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
		testsStandard: {"on the old version first", "runs on both the old and the new runtime", "a request that must be refused", "one table of cases", "local stand-in",
			"in any order", "see the test fail", "never delete, skip or loosen a test", "when no tests run"},
		testsJavaScript: {"(writing-tests.md)", "it needs node.js 16.17 or later", "counts a file without any test as one passed test", "mocha 9.1 or later with `--fail-zero --forbid-only`", "await or return every one", "can skip install scripts"},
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
