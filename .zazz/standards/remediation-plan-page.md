---
last_updated_at: 2026-12-30
---

# The page of a remediation plan

This standard governs `remediation-plan.html`, the page on which an owner decides what to merge.
The owner set its form on 2026-12-29 from a draft for juice-shop. The general rules for
[HTML reports](html-reports.md) hold too, with [the differences below](#style). The plan's
[record](../../docs/audit/reference/records.md) holds the data.

## Who makes it, and from what

- Dependency Audit writes the record and the page together with its report. The page MUST be drawn
  from saved records alone, with Go code and a template, and MUST NOT ask a model.
- The record of the plan MUST NOT change after Audit wrote it, because `audit query validate`
  builds it again and compares. What the remediation did is [a record of its own](#after-the-work).
- A sentence MUST NOT say more than the record holds. What is not known is said in words.

## The words of the page

The owner, 2026-12-29: "this can't have statements and words scattered throughout the code".

| File in `internal/planpage` | What it has |
|---|---|
| `page.html` | The template: the order of the page, and the headings and sentences that do not depend on the plan |
| `words.go` | The catalog: every statement that depends on the plan. It has no function |
| `text.go` | The mechanics: one or several, a list of names, a capital letter. The marks between the names of a list stand here |
| `page.css`, `work.css` | The styles. `work.css` stands only on a page [after the work](#after-the-work), so a plan's page does not change with it |
| `list.js` | The one script. It shows the [list of pull requests](#the-list-of-pull-requests). Its words stand in a `template` of `page.html` |
| The other Go files | The rules. They choose a statement and give the names and numbers for its places |

- A new statement MUST go into the catalog. `TestWordsStandInTheCatalog` refuses words in any other Go file.
  `TestTheTemplateGluesNoSentence` refuses a sentence in `page.html` that has a value of the plan in it, and
  `TestTheCatalogHasOnlyStatements` refuses a statement that nothing uses.
- A statement MUST be a whole sentence, or a name or phrase that fills a place of one. A sentence MUST NOT be
  glued together from pieces of grammar. One and several are two forms of one statement.
- This also makes a later translation possible. None is planned, and nothing is built for it now.

## The order of the page

| Part | Content |
|---|---|
| Header | Zazzles and "Dependency Remediation Plan" in green on one line. The repository's name. Revision, date and scope. Below them the audit run: its ID, its time and the state of the checkout. A plan of a run without an ID has no such line |
| Opening line | Only when several directories have dependencies: that it is a monorepo, and what it contains |
| For each directory | The plan in short, the recommendation, the path, what stays open |
| Details | Folded: the steps with their commands, the warnings, the sources, the references |

- **A project is the whole repository.** A part of it is named by its directory, such as
  "Root directory" or `frontend`. A role such as "backend" is used only when saved evidence says it.
- **An exploited package** stands above the plan, with the phase that fixes it. It MUST be matched
  by name and version.

## Phases and options

- **One plan is shown as one plan.** With major upgrades it has Phase 1, updates only, and Phase 2,
  major upgrades. Without them it has no phases.
- "Option A" and "Option B" MUST be used only for two separate plans of which one is merged.
- Each phase or option says in the same order: what it fixes, rework, runtime, pull requests,
  decisions, and what stays open.
- **Rework** is "None expected", "Likely" or "Not known". When the versions do not say whether a step
  is a major upgrade, it is "Not known".
- **Runtime** gives the reason for a change: the end of support when that is why the plan has it, and then the packages that need it too.
- **Runtime** says for how many steps it is not known whether the runtime of today is enough. "No change needed" stands
  only when it is known for every step.
- **Counts are exact** (owner, 2026-12-29: "we need to be more definitive"). No "about". A phase or a step has a share
  of the plan's fixes, such as "4 of the plan's 51 fixes". It is shown only when the shares add up to the count at the
  end of the plan. "At least 4" MUST NOT stand there: Audit counts with the whole plan merged, so a step
  that is merged alone can fix fewer. The page says so once, and that a new audit gives the exact number.
- **The large number of a card stands alone** (owner, 2026-12-30: "this lay out is a little ugly"). What the number takes for
  granted, such as "1 planned version not decided" or "If the package manager accepts the set", MUST stand in a small line below it.
- **Two options are shown like one plan** (owner, 2026-12-29: "apply all those learnings and tweaks"). Each has its bar, card,
  numbered steps, boxes and decisions. A step has a share of its own option, such as "3 of Option A's 9 fixes", and a step that both
  have says "5 fixes in both options". Before the options stands: "Choose one option. Merge its pull requests, and close those
  of the other."
- One sentence says what the owner trades by going on to the next phase, or by taking the other option.
- **Easier maintenance** (owner, 2026-12-29: "only if true"). The trade says that a phase or an option makes future upgrades and
  maintenance easier only when the record shows it: a runtime leaves a line whose support ended or ends soon, for a
  supported one. The sentence names both lines and dates.

## The path

The path is a flowchart from today to the end of the plan, also for a simple sequence.

- Each phase has numbered steps. Tests, removals, updates, forced versions, a change of the runtime
  and major upgrades are separate steps.
- **Each planned pull request MUST have a box of its own** inside its step. The number of boxes MUST
  equal the number of planned pull requests in the record, and a test compares them.
- A box has its name, its state and what it changes. Before the work the name is "Pull request 3 of 16"
  and the state is "planned". A box with one step also shows its versions, such as "2.3.1 → 4.2.1".
- A change of the runtime that no step needs has a box and a number too.
- A change of the runtime that is due because of its end of support is marked "recommended" until it is decided. Its step has the end of
  support and the whole months until then, counted from the day on which Audit looked and never from the day of reading.
- The lowest version that a project allows is not its version of today. When the record has only that one, the page MUST say that it is
  not known which version runs. The upgrade has no mark "recommended", and its step says what to do first.
- "You can stop here" stands after a phase that can be merged alone.

## Independent or stacked

Decided by the owner on 2026-12-29. [Slice 03c](../specifications/initiatives/audit-remediation-planner/03c-one-upgrade-one-request.md#d-4--the-words-of-the-page)
has the exact words. "independent OR stacked": each planned pull request MUST have one of these two labels, and there is no third one.

| Label | What it means for the owner |
|---|---|
| **Independent** | It stands on no other pull request, so it can be merged at any time. When it is closed, those stacked on it must be built again without it, or closed too when they need it |
| **Stacked** on pull request N | Its branch starts from the branch of N. N is merged first. When N is closed, this one must be built again without it, or closed too when it needs N |

**Why the plan stacks.** The page MUST say which reason holds, because only the first is a need. Removals and updates get no reason in their step: the head of the path says that they come first.

| Reason | Example |
|---|---|
| The change needs the one below it | A release that runs only on the new runtime stands on the pull request that raises the runtime. Without it the application does not install or start |
| The plan chooses the order | Updates of one directory write the same lockfile. As independent pull requests each must be brought up to date after every merge. In a stack each branch already has the changes below it, so its tests ran with them |
| Audit does not know whether they need each other | It is stacked as a precaution. The page MUST NOT call it independent |

- **What it costs:** when one in the middle is closed, those above it must be built again without it, or closed too when they need it. So a change that the owner may
  well refuse, such as a forced version, SHOULD NOT stand below changes that do not need it.
- **A change of the runtime** has a pull request of its own, and only those that need it stand on it. An update that does not need
  the new runtime MUST NOT wait for it. Directories that take the runtime from one file, to one
  version, share that pull request. Each of them MUST show its box, under one name, and it MUST count once. What follows from closing it MUST
  be said for every directory that shares it. The page MUST NOT tell a reader to close it because one directory chose another option.
- **A file that states a runtime changes it for every directory that takes it from there.** So each pull request that changes the file MUST name
  the other directories. A card without that change MUST say that the version changes here too when the pull request is merged. Closing a higher version leaves
  the lower one where that is merged, and the page MUST say so.
- **A merged, closed or not made pull request** keeps the label of the plan. An open one takes its label from the nearest one below it that was made and is not merged.
- **The page MUST say plainly that these are stacked branches and stacked pull requests,** and explain once what that means.
- **It MUST work on every host.** GitHub can point the next pull request at the main branch after a merge. On Azure DevOps a person
  does it, or a tool. So the page says what to do on any host, and names none.

## A decision

**The work does not wait for a decision** (owner, 2026-12-29). The remediation prepares and tests every planned
pull request first, also forced versions, changes of the runtime and major upgrades. The owner then decides on the
trade by merging the pull request or by closing it without a merge. The page MUST NOT say that work waits for an answer.

"Decision required" marks a step with a trade that a normal update does not have: a forced version or a
change of the runtime. It MUST open and show:

1. The trade, in plain words and at most three short sentences. A term such as "forced version" is explained by them.
2. What follows from a merge. For a runtime: until when the new line gets security fixes, and the newest line with its date when that is another one.
3. What follows from closing it: what stays open, and which later pull requests must be closed with it.

**New tests go where the risk is** (owner, 2026-12-29). The tests of the application run on every pull request, before and
after the change, and it shows the result. What it adds depends on the change:

| Change | Tests that it adds |
|---|---|
| An update inside the version range that its users ask for, or a removal of an unused package | None |
| A forced version, which the library that uses it did not ask for | New tests of the code that uses it |
| A major upgrade or a change of the runtime | New tests where code must change; none if no code changes |

The first pull request makes the tests of the application work. Each box names its case before the work: "existing tests",
"new tests" or "new tests if code changes". After the work it says "tests passed" or "tests failed".

**Only a tested pull request is offered** (owner, 2026-12-29). The remediation first looks for an upgrade of the library
that asks for the old version. It forces a version only when that does not fix it, and only when tests that run the
affected code pass. The [rules for the proof](../../agent/assets/remediate/references/dependencies.md#prove-an-override) belong to the
remediation. When the tests fail there is nothing to merge: the package stays open, with the reason and what else
could be done. The page MUST NOT offer a fix with a general warning in place of a test result.

- Before the work, the page says that the pull request of a forced version comes only if its tests pass.
- Each forced version names the library that asks for the old one and what it asks for, such as "`hbs` asks for `4.7.9`."
  A record made before [slice 03d](../specifications/initiatives/audit-remediation-planner/03d-audit-data.md) does not have
  it, and then the box leaves it out.
- The page says that its counts assume that every planned pull request passes.

A major upgrade has no such mark. Its phase or option already states the trade.

## The list of pull requests

The owner decided on 2026-12-30 that the links and states stand in "a JSON object in the beginning of the HTML", "all in one place".
[09b](../specifications/initiatives/audit-remediation-planner/09b-pull-request-list.md) has how it is read and kept. On the same day the owner
decided on [two files, each with one job](../specifications/initiatives/audit-remediation-planner/implementation-plan.md#two-files-each-with-one-job).

- The list MUST be a [record of the work](../../docs/audit/reference/records.md#the-record-of-the-work) with an entry for each planned pull request.
  It MUST NOT get a form or rules of its own.
- The page MUST have one list of all planned pull requests, before its styles. What changes over time MUST be written only there.
- Only `state`, `url`, `tests` and `note` may be changed, and `number` added. A planned pull request has "not created yet" in place of an address, as plain text.
- The script MUST check everything that a box shows before it shows a value. With a mistake it uses none, and one message at the top names each wrong
  entry by words that stand in the list. What changes no box is left to `audit report`, which checks the whole list.
- When an entry is `closed` or `not_made`, the script MUST say at the top that fewer packages can be fixed than the page says below.
- A value of the list MUST become text or a checked address, never markup.
- Without a script the page MUST show the whole plan, and say that the states need a script.
- `audit report` MUST NOT lose what was written: it keeps it for the same plan, and leaves the page of another plan as it is.
- With a [record of the work](#after-the-work) that record fills the list, and the script only compares.

## After the work

These rules hold when a [record of the work](../../docs/audit/reference/records.md#the-record-of-the-work) stands beside the
plan. The page is that of [09a](../specifications/initiatives/audit-remediation-planner/09a-page-after-the-work.md). The
remediation writes the record since
[slice 04b-2](../specifications/initiatives/audit-remediation-planner/04b-plan-and-work-files.md).

- The remediation writes which planned pull request became which real one, in a record of its own. The
  page is then drawn again from both records.
- **The label "planned" becomes the real number, "PR #123"** (owner decision, 2026-12-29). It is a link to the pull
  request and is underlined, so that a reader sees that it can be clicked. The [approved page](../specifications/initiatives/audit-remediation-planner/mockups/two-options-java-verademo-after-the-work.html)
  shows it.
- **Its state stands beside it** (owner decision, 2026-12-29). The remediation prepares every pull request, those of both
  options too, and the owner decides by merging or closing.

  | State | When |
  |---|---|
  | "open" | The remediation still works on it: the pull request is a draft |
  | "ready for your decision" | The remediation has finished it, and its tests passed |
  | "merged" or "closed" | The owner decided |
  | "not made" | There is no pull request: the work failed, the remediation holds it, or there was nothing to do. The box says which |

  A planned pull request that the record does not name was not begun and keeps "planned".
- **With two options the owner can choose one on the page** (owner decision, 2026-12-29). The choice stands there only when
  the work is finished and the pull requests exist, never on a plan. After it, each pull request says what to do:
  "review and merge" for those of the chosen option and of both, "close this one" for those of the other. The page lists
  both in order. That list MUST also have each undecided pull request of another directory that stands below one of them, with its directory, and before it. The choice stands where the path splits, directly above the two options. The other option turns grey, but
  its links and "close this one" keep their color, and a line above it says to close its pull requests, to clean up.
  "What stays open" follows the choice: it shows only what stays open with the chosen option, with its number. It MUST work without a script, and it MUST say that the choice is not saved and changes no pull request. The sentence names no host.
- Only a plain HTTPS address is a link. A number without a saved address is text.
- A planned pull request is "not made" when its work failed, is held or was not needed, never for a missing answer of the
  owner. It keeps its box and says why. It has no branch, so the page MUST NOT say that one above it has to be built again or
  closed because of it.
- A pull request MUST NOT take the box of another one. One real pull request can stand for several planned ones. Each of
  them then keeps its box, with the same number, state and tests, and a list names it once.
- The counts of the plan are then called "planned". The page MUST NOT say that something is fixed whose pull request was
  not made or was closed. What is fixed is known from a new audit.
- The page says when the states were read, because a file does not follow the pull requests.
- **Pull requests of an earlier plan** that this plan does not have stand in a list of their own, above the directories: the title, the number with its link, the state, and the
  reason in words. They MUST NOT take a box or count as planned. The page MUST say that Audit closes none of them and that the owner decides.
- **Without `:has()` in the browser** the choice MUST be hidden and both options stay in full. No rule may hide a list there.
- **The approved pages are checked by a test.** `TestApprovedPagesAfterTheWork` compares what the work changes on the three
  approved plans with the [mockups](../specifications/initiatives/audit-remediation-planner/mockups/README.md). Its table names each allowed
  difference. `go test ./internal/planpage -run TestApprovedPages -update` writes them anew. You MUST NOT run it before the owner approved the pages.

## Style

- The page MUST load nothing. It MUST have only its one embedded script, which the content security policy allows by its hash, and
  which loads, stores and sends nothing (owner, 2026-12-30; before that the page had no script). Long lists and decisions use `details`, and print
  shows what they hold.
- It has neither the **Coverage & limitations** nor the **Evidence** disclosure. Its warnings and
  sources MUST state the limits.
- Phase 1 and Option A are green. Phase 2 and Option B are violet. Amber marks a warning and
  "Decision required". Color MUST NOT be the only sign.
- Every label of a severity MUST name it in words.

A plan made from Code Scan would use the same header with "Code Scan Remediation Plan". Its content is
not decided.

### Desired ✅

```text
Step 3  3 forced versions   Decision required
  [ Pull request 3 of 16 · planned · handlebars 4.7.9 → 4.7.10 ]
  [ Pull request 4 of 16 · planned · moment 2.0.0 → 2.31.0 ]
  [ Pull request 5 of 16 · planned · ws 8.21.0 → 8.23.4 ]
```

### Not desired ❌

```text
18 updates in one pull request | 3 forced versions, each its own pull request
# One box for four pull requests. A reader cannot tell which need a decision, or link them later.
```
