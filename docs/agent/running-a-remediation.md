# Run a remediation from objective to closeout

[Zazzles Remediation Agent Framework](README.md) · [Tiers](remediation-tiers.md) ·
[Checkpoints](checkpoints.md) · [Agents and reviews](agents-and-reviews.md)

This page follows one run in the order it happens. Your coding agent does the work by following
the installed skills. You decide at the checkpoints. A run is Phases 0 to 2 of the
[remediation program](remediation-program.md): dependency audit, intake and dependency remediation.

## 1. Audit the checkout

Step zero of every run is a [Dependency Audit](../audit/README.md) of the code as it is now. The
agent finds the `audit` command, checks that it really is Zazzles Dependency Audit, and runs it
over production and development dependencies. Before the first audit it adds
`.zazzles/ephemeral/` to the repository's root `.gitignore`, commits that on a local working
branch and audits that clean commit. The output goes to a fresh folder such as
`.zazzles/ephemeral/dependency-audit-<date>/audit-start/`, which Git ignores, with the exact
command saved beside it. Every later audit in the run reuses that command with a new folder under
`.zazzles/ephemeral/`, so before and after results are comparable. For a supplied report, give
the path to the original `findings.json` and retain its referenced companion at the same relative
path. The agent checks the current lockfile, the companion's schema and digest, and records any
missing evidence. It reuses verified audit facts and investigates gaps that affect a decision.

## 2. State the objective and answer C1

Tell the agent what you want, in your first request or at C1. The agent sends C1 after the audit
and opens it with the audit's counts: records, dependency paths, production and development,
distinct advisories and occurrences. If you say nothing, it proposes to clear every reported
finding in the audited npm and pnpm projects, in production and development dependencies, and to
prepare a draft pull request for each fix. You confirm this at C1. You can also say in advance whether drafts may be opened (C5) and whether
review rework may be pushed (C6), and you can [delegate C1 through C4](checkpoints.md#letting-the-agent-decide-for-one-run)
for the run.

At C1 the agent also asks the program questions together: which removals of tooling, tests and
supervisors are acceptable, whether runtime and database majors are, whether reviewed overrides
and "not affected" exceptions are, whether drafts will merge in order or a combined branch is the
deliverable, whether a code scan follows, and exactly what it may publish. If your app is an
[intentionally vulnerable training app](remediation-program.md#intentionally-vulnerable-training-apps),
it says so and asks only whether to preserve the teaching vulnerabilities. The default is no. The
agent writes your answers, and every later instruction you give, into the run's `context.md`.

## 3. Review the plan

The plan in `.zazzles/runs/<run-id>/plan.md` lists every vulnerable library. For each installed
copy it shows the package you control that decides its version. It also shows:

- **Baseline checks.** How your project is installed, built and tested, which services the tests
  need, and which ordinary operation exercises each dependency being changed.
- **Parent groups.** Copies that only a change to a parent can clear, with the releases an
  investigator examined, rejected and has not yet examined.
- **Coverage.** Whether the audit reported runtime, database service and container image
  results. When it did not, the plan says `coverage unknown` and lists the versions declared in
  your Compose, CI and container files. A proposed driver or runtime upgrade is checked against
  them.
- **Planned pull requests.** What each would carry and what it would be based on.

The agent plans to zero first: it decides for each controlling package whether to remove,
replace, upgrade, override or except it, and checks with a lockfile-only preview that the whole
set reaches zero findings before writing any specification. It then writes the
[plan set](remediation-program.md#the-plan-set): an overview with the track map and merge order,
and one document per parallel group or stacked series. You approve the plan set at C2.

The first plan shown to you is saved unchanged as `plan-first.md` with a copy of the plan set and
their digests, so you can later compare what was planned with what was done.

## 4. Capture the regression baseline

Before any dependency changes, a separate agent installs from your unchanged lockfile, runs your
build and tests, exercises the ordinary operations and saves the results under
`.zazzles/runs/<run-id>/baseline/`. It records test names and counts, service versions and the
seed check. A suite that finds no tests or continues past a failed seed is recorded as a gap, not
as a pass. The helper scripts are frozen with checksums and reused for each approved comparison.

If the install or a service cannot run, the agent records the exact failure and asks you at C4.
When you fix the environment, ask it to recheck blocked work. Start with ordinary checks at
the affected boundary, such as a direct HTTP or command check. Plan per-batch checks and
broader suite triggers at C2. Keep required CI checks and verify combined changes at the
agreed integration gates. Add an early tests-only item for missing or unnecessarily slow
coverage. Verify the new assertions on unchanged dependencies and record how long they take.
Stack an upgrade on the test item if it needs those checks before they merge.

## How fast it goes

The agent plans in two speeds. Fixes that need no research, such as refreshes inside your
declared ranges and plain patch or minor batches, are planned and started first, right after the
baseline. Copies that are pinned, bundled or need a breaking change are researched in parallel
and added to the plan as their reports arrive. Expect the first draft pull request early and the
harder groups later. The closeout report records the time each phase and item took.

If you set the objective to everything that needs no breaking change, each major upgrade, runtime
change or database migration is planned and held with its evidence and next step, not attempted.

## What the audit does and what the agent does

Dependency Audit is deterministic, fast and free to rerun. It supplies the facts: what is
vulnerable, where every copy is installed, which package you control for each, and which release
clears it. The agent verifies a sample of those facts and then spends its effort on what only it
can do: reading how your application uses each package, checking your tests, agreeing the grouping
with you, and making and verifying each change. It researches only what the audit could not
establish.

## 5. Fix the items, one agent per track

For each item the Lead writes a specification, has it reviewed, and asks for your greenlight at
C3. One implementer per track then works through the track's items: it makes each change with the
package manager, repeats the approved checks, re-audits, and later applies review fixes, rebases
and repairs CI for its own drafts. Parallel tracks run at the same time on separate branches from
one base, while browser and integration suites take turns. A separate reviewer checks each result.
See [tiers](remediation-tiers.md) for Tier 1 batches and parent-led upgrades.

The Lead keeps only the plan overview, the context file and `run-state.md` in view, rewrites the
run state after every event, and hands off to a fresh session at a wave boundary or before its
context fills. A new session can resume from those files alone.

## 6. Draft pull requests and stacks

Each approved work item can become a draft pull request. Compatible changes can share an item
when the combined preview and verification support the batch. An item targets the integration
branch when it builds and passes there on its own. Two items that touch the same lockfile can
still be independent. Each draft body opens with a title line, **Summary**, **What was done**,
**Why (justification)** and **Incidental security effects**, before the evidence tables, so you
can understand the change and its reasons from those sections alone. See
[pull request bodies](remediation-program.md#pull-request-bodies).

A pull request is stacked on another only when it needs something that has not merged yet, such
as safety tests or a qualified runtime. The plan and the pull request body then name the parent
branch, its commit and the reason, and the evidence says it was tested on top of that parent. If
the GitHub CLI stack extension (`gh stack`) is installed, the `zazzles-stacked-prs` skill uses it
to manage the layers. Otherwise it sets each pull request's base to its parent branch. Install
the extension yourself with `gh extension install github/gh-stack`. The agent never installs it.
The `pull_requests.stacking` setting in `.zazzles/config.json` selects `gh-stack`,
`explicit-bases` or `off`, and the run keeps a stack map in `.zazzles/runs/<run-id>/stack.md`. When a lower layer
changes, the layers above are rebuilt and re-verified. Your C5 and C6 answers apply to each layer.

The agent opens drafts only. It never marks a pull request ready and never merges.

## 7. Read the closeout

Every run that changed something ends with `.zazzles/runs/<run-id>/closeout.md`. Its first page
answers three separate questions:

| Question | Answer |
| --- | --- |
| Was your objective met? | `met`, `partial` or `unmet`, measured on a fresh audit of the final lockfile in both production and all-dependency scope |
| Is every original finding accounted for? | Each has one of: `fixed`, `partially fixed`, `blocked with evidence`, `open`, `deferred by scope` |
| Which work items passed? | The items that met their own acceptance checks |

A run in which every approved item passed can still be `partial`. The report lists each remaining
package copy, the parent that controls it, what was tried, and the next step or the decision that
is missing. Findings that appeared during the run are listed as `newly introduced`. Counts are
labeled with what they count, because the package manager's audit and Dependency Audit count
different things.

The closeout also lists items verified only on the combined candidate and not yet their own
draft, and the carry-forward list of code-level weaknesses the dependency changes already fixed,
for the code scan that follows.

A separate closeout reviewer rechecks the report against your original findings and objective and
writes `closeout-review-<n>.md`. If it disagrees with the verdict, you see both positions.

## Run it again later

Keep the installed framework committed. When a later audit or scan reports new findings, start a
new run from the new `findings.json`. It gets its own run folder, baseline and closeout, and the
specifications from earlier runs stay in the repository as the history of each change.

### Test a framework update in a fresh round

Keep a pilot on its installed revision until the first approved fix has been verified and
re-audited, or until a reproducible framework blocker is documented. A new round is useful when
a reviewed and tested framework change addresses that observation. Record which result should
improve, such as audit coverage reconciled, elapsed time to the first reviewable plan and fix,
review rework, or the time spent on an investigation the audit already covered.

Start the next round from a pristine app baseline and install the exact new framework revision.
Reuse the same audit only when it still matches the lockfile and supports the same comparison.
Preserve both runs. Record timestamps and compare the same checkpoints, audit coverage,
candidate and preview scope, named test outcomes, audit delta and review rework. Identify
milestones that a round has yet to reach. Use a different app or ecosystem to test portability after the revised workflow works on
the original baseline. When the first app exposes each route, record verified examples of
a compatible upgrade, parent-led change and behavior-preserving replacement. Review the
remaining record and path dispositions before choosing the next sample.

## Where your files go

| Folder | Contents | In Git |
| --- | --- | --- |
| `.zazzles/runs/` | Plan ledger and plan set, context, run state and handoffs, baseline, investigations, prompts, logs, readable audit reports and archives, closeout, carry-forward list | Ignored |
| `.zazzles/ephemeral/` | Audit output, the recorded audit command, and your own exports and notes | Ignored, also by a root `.gitignore` rule |
| `.zazzles/specs/` | Work-item specifications, unless your repository has its own place | Tracked |
