# Code Scan remediation 04: specification, yes, fix

[Initiative](index.md) · [Shared rules](implementation-plan.md#shared-rules) · **Needs:** [03](03-plan-page.md), and the owner's approval of each changed text

[Capability](#capability) · [Decisions](#decisions) · [Scope](#scope) · [Acceptance](#acceptance) · [Stop and ask](#stop-and-ask)

## Capability

An Agent in the target application takes one phase: the one that the owner names, or else the first that is not completed (`show --phase next`). It writes the specifications, waits for the owner's yes to each, and opens the fix on top of it. The page follows.

## Decisions

### D-1: The specification of an item

One page of Markdown in `.zazzles/specs/` of the target, without a folder below it. The name says what it is, such as `post-login.md`. An example:

```markdown
# POST /login

Record of 2027-01-04 for one repair. It is not kept up to date after the merge.

## Decisions needed from the owner
1. May a redirect leave this site, for example to `https://app.example.com`?

## Who may call it and what it takes in
Anyone, before sign-in. `email` and `password` as text, `next` as a path.

## Findings and Review items
| ID | What | Where | Answer |
|---|---|---|---|
| F-7 | NoSQL injection, Vulnerable | `login.ts:28` | Repair: take only text, and compare with equality |
| F-8 | Open redirect, Vulnerable | `login.ts:41` | Left open: waits for the new sign-in |
| F-9 | Password in a log, Exposed | `login.ts:19` | Repair: remove the field from the log line |
| R-14 | Input validation, Review | `login.ts:22` | Real. Repaired with F-7 |
| R-15 | No limit of tries, Review | `login.ts:12` | No change: `rateLimiter` in `server.ts:44` runs first. A test holds it |

## Repairs, rework and tests
Rework: none expected. Users notice: an email that is no text gets status 400.
```

- **Every finding and Review item of the item has a row.** One place that many routes reach is one row. For shared code the second part lists each route and job that runs through it, also those that the scan did not find.
- **A team can [keep its designs in a private place](../../../../docs/remediation/shared/before-a-change.md#write-a-design-for-a-large-change).** Then there is no pull request for it, and its entry is `not_made` with that note. The owner's yes is still needed.

### D-2: The way of one item

| Step | The Agent does | And then `set` |
|---:|---|---|
| 1 | Asks `check --source`. When the code of the item changed, it stops and asks the owner for a scan of that route alone, which costs a little. The result goes into the same work file ([05](05-phases-scans-and-decisions.md)) | |
| 2 | Reads the code of each finding and Review item, writes the specification, opens its pull request with the Markdown file alone | `specification`, `answers`, `decision`, and `fix` with `fix-1` as `planned` when there will be one |
| 3 | Changes it after each comment, with new commits | The same |
| 4 | Waits. The yes is the owner's comment or approval on that pull request, or their words in the conversation | `decision` with the answer, then `approve` |
| 5 | Writes a failing test, then the repair, one commit for each. Opens the fix on the branch of the specification | `fix` is `open` |
| 6 | Runs the tests and has an independent review, as the [handoff](../../../../agent/assets/remediate/references/sources.md) asks | `fix` is `ready`, with the tests |
| 7 | After the owner's merge: reads the state of each open pull request at the start of a session and before a scan | `specification` or `fix` is `merged` or `closed` |

- **The specifications of a phase are written at the same time.** An item that stands on another waits only with its fix.
- **A comment of somebody else is no yes.** Neither is silence.
- **When the specification changes after the yes,** the Agent asks again, because the yes counts for one text only. Then it merges the change into the fix, tests again, and sets `approve` again.
- **Nothing to repair:** there is no fix. A Review item that is not real needs a test that holds its protection, unless the specification names one that is there already. After the yes the Agent adds that test to the pull request of the specification, as a commit of its own, runs the tests, and sets `specification` to `ready` with the result. The item is done when that one is merged. When the specification lies in a private place, the test alone is the fix, and it is set as `planned` before the yes.
- **A repair that did not work:** the item is `look`, and the page shows what is still there. The Agent opens another pull request, as the next entry of `fixes`. The yes still counts while the specification is the same.
- **Two releases:** the specification says so, and `fix-2` is set at once as `planned`, so that nobody forgets it.
- **An item on shared code:** the owner merges its specification first, because it changes no code. Then its fix stands on one branch alone, the fix of the shared code.
- No force-push. The Agent merges nothing.

### D-3: The pull request of a phase

1. **Before the work** the leading Agent opens one small pull request with the plan and the phases. The owner merges it, so every checkout has them.
2. **When a phase starts** it opens the pull request of that phase. It carries the work file, the page, changed phases and, for each specification, its row in `specs-index.md`. Each `set` is a commit there.
3. **The owner merges it last,** after the release, the scan and the [look at what it misses](05-phases-scans-and-decisions.md#d-1-the-end-of-a-phase), so the results are in it.

**Agents in other worktrees** get their item from the leading one, as the answer of `show --item`, and report back to it. They never write the plan files. The commands take `--plans DIR` for a checkout where the progress is not merged yet.
**Why:** ten specifications that each change the index would conflict ten times.
**Before the first commit** the Agent says that plan and specifications name weaknesses that are not repaired, and whether the repository is public. It waits for a yes.

### D-4: Where the texts go

A new card `agent/assets/remediate/references/scan-plan.md` has steps and commands. `SKILL.md`, `sources.md` and the `zazzles-spec-builder` skill get a pointer to it, and only what would contradict it is changed. The installed `specs/README.md` is one of these: it asks for no specification for a local fix, and lets the Agent build without a yes.
The exact words stand in a page beside this one, as for the dependency plan (`04-card-texts.md` in [#933](https://github.com/zazzcode/zazzles/pull/933)), and the owner approves them before the build.

## Scope

**In:** the texts of D-4, the tests of the installer that read them, and [the guide of a remediation](../../../../docs/agent/running-a-remediation.md).
**Out:** new scans, phases after the first, standing answers (05), strategy cards and starter files (06).

## Acceptance

| # | What holds | Test |
|---:|---|---|
| 1 | A new and an updated installation have the card, and `remediate` has the commands that it names | `TestInstalledScanPlanCard` (new) |
| 2 | The commands of the card, run as they stand there for one item, are accepted, and the page shows each step | `TestScanPlanCardRuns` (new) |
| 3 | The texts keep the rules: no code before the yes, one commit for each repair, a row for each finding, no force-push, no merge | Read by the reviewer against the approved texts |
| 4 | The cards stay inside the limits of the [authoring standard](../../../standards/remediation-skill-authoring.md) | The existing tests of the installer, and `mdlint` |
| 5 | A fresh Agent takes one item of nodejs-goof through both pull requests | [Trial A](07-trials.md#the-trials) |

## Stop and ask

- A text needs a change that the owner did not approve.
- An installed rule contradicts R4, such as one that lets the Agent start a repair at once.
