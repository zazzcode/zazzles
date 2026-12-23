# Working tests before the first upgrade

## 1. Capability

Six remediation runs on 2026-12-22 showed that "all tests pass" often proved little: two applications had no tests,
one test command succeeded with zero tests, and one browser suite could not start on six of eleven pull requests,
because its tool was upgraded after the runtime. The owner accepted on 2026-12-23 that tests come before upgrades, and
asked for default standards for writing them, one for each supported language.

The work comes after [step 0](prepare-project-text.md), which prepares the project's text. This deliverable adds the
card `tests.md` to the installed `remediate` skill and four starters to the target's `.zazzles/standards/`. The card
says when tests are needed and what they must prove. The standards say how they are written, and the team can change
them.

## 2. Required reading

- [Target application standards](target-preferences.md): the seed-only-missing behavior that the starters reuse.
- [Skill organization](skill-organization.md), [testing](../../standards/testing.md) and
  [docs hygiene](../../standards/docs-hygiene.md).

## 3. Rules

| Rule | Place |
|---|---|
| Check which tests exist, whether they run and whether a wrong value fails them; zero tests count as none | `tests.md` |
| Upgrade the test tool before the runtime, without application changes; in the same draft when the new tool cannot run on the old runtime | `tests.md` |
| Add missing tests on the old version, only for code that uses a package that will change | `tests.md` |
| Repair a suite that does not run today without changing application code | `tests.md` |
| Before a required runtime upgrade come only working tests, with their tool, and a compatibility slice when one is needed | `SKILL.md`, `dependencies.md`, `stack.md`, `runtimes.md`, `strategy.md` |
| Tests get a draft of their own when they are more than a few files or siblings follow; it is the base of the runtime layer and the independent units | `tests.md`, `stack.md`, `strategy.md`, `dependencies.md`, `runtimes.md`, `recommendations.md` |
| When tool and runtime share a draft, it is the tests draft and also carries the independent units | `tests.md`, `stack.md` |
| Once there is a tests draft, it replaces "the base" in every card as the place to plan, branch and trial; comparisons keep the original baseline | `tests.md` |
| Tests for any repair follow the seeded standard | `behavior.md` |
| The public guides put the tests first too | `running-a-remediation.md`, `planning-review-units.md` |
| General rules for writing tests name no language's tool | `writing-tests.md` |
| A language file adds only what differs | `writing-tests-javascript.md`, `writing-tests-python.md`, `writing-tests-php.md` |

## 4. Decisions

**Decision.** One general standard and one file per language. **Why.** The rules hold everywhere, but tools and false
green results differ, and an agent loads only what matches. All files are seeded in every target, as the other
starters are; the installer does not look at the application's language.

**Decision.** The index routes each language file by activity, not by path. **Why.** The index takes folders and files,
not file endings.

**Decision.** `project-preferences.md` stays unchanged. **Why.** "How are tests written and run?" is the team's short
answer. An agent proposes it in its report and never fills it in.

**Tested facts** (2026-12-23), each the behavior that a language file states:

| Tool | Result |
|---|---|
| Node.js 24.21 test runner, no matching file | exit 0 |
| Node.js 24.21 test runner, a file without a test | exit 0, reported as one passed test |
| Node.js 10.24, 12.22 and 14.21 | have no test runner; the Node.js documentation gives 16.17 as its first 16.x version |
| Mocha 12.0.3, a file without a test, or `.only` beside a failing test | exit 0; exit 1 with `--fail-zero --forbid-only` |
| Mocha 2.5.3 and 5.2.0; 8.4.0 and 9.0.3; 9.1.0 and 9.2.2 | reject `--fail-zero`; ignore it and exit 0; honor it |
| PHPUnit 8.5.52; 9.6.39 and 10.5.67 | reject `--fail-on-empty-test-suite`; honor it |
| Vitest 5.1.2, Jest 30.5.2, no tests | exit 1; exit 0 with `passWithNoTests` |
| Vitest 5.1.2, promise neither awaited nor returned | passes although its check fails later |
| Jest and Vitest, `.only` beside a failing test | exit 0 locally; Vitest fails when `CI` is set |
| pytest 9.2.0, no tests | exit 5; an `xfail` test that passes exits 0, and 1 with `xfail_strict` |
| `unittest`, no tests | exit 0 on Python 3.11, exit 5 on 3.12 and 3.14 |
| PHPUnit 13.5.5, no tests, warning or risky test | exit 0; exit 1 with the matching `--fail-on-...` option |

## 5. Acceptance criteria

1. Both installed copies hold `tests.md`, and every card that puts the runtime first names it. `TestInstallTestsFirst`.
   The public guides agree. `TestGuidesPutTestsFirst`.
2. A fresh install seeds the four standards, the index routes each, the links resolve, the general file names no
   language's tool, and each language file names its false green result. `TestWritingTestsStandards`,
   `TestInstallRemediationStandards`.
3. A team's edited copy survives install, refresh, verify, rollback and remove, and a symbolic link at its path is
   refused. `TestOwnerStandardsSurviveInstallation`, `TestStandardsRejectUnsafePaths`.
4. An upgraded target keeps its own index and is asked to review the routes. `TestPreferencesRefreshKeepsProjectIndex`
   covers this path; the code is the same for every starter.

Not proved here: that an agent follows the card. The first run to show it is a new remediation of NodeGoat, where the
test tool must be upgraded at or before the runtime.

## 6. Out of scope

Rules for one test framework, languages other than the three, and the other recommendations of the same runs.
