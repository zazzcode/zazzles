# Audit remediation planner 09a — The page after the work

**Worktree / branch:** `audit-remediation-planner` · `planner-page-after-work` · **Base:** `planner-audit-data-evaluator`
([03d-2](03d-audit-data.md#03d-2--what-audit-knew-and-did-not-save), unmerged, which changes no page and no saved record)
**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted:** 2026-12-29 (model: Claude Opus 5.6) · **State:** built, not reviewed. The mockups wait for the owner ([step 6](#order-of-work)). The owner gave the go on 2026-12-29
**Belongs to:** [slice 09](implementation-plan.md#the-page-after-the-work). 09a is its page. The Agent writes the record in 04b-2. [04b-1](04b-plan-and-work-files.md) replaces the keys of D-1

[Capability](#capability) · [Scope](#scope) · [Decisions](#decisions) · [Sentences](#the-sentences-that-change) ·
[Bundle](#what-the-audit-bundle-needs) · [Mockups](#the-check-against-the-mockups) · [Five questions](#the-five-questions) ·
[Acceptance](#acceptance) · [Files](#files-and-size) · [Order](#order-of-work) · [For the owner](#for-the-owner)

## Capability

When the remediation has made its pull requests, `audit report` draws `remediation-plan.html` again. Each box then has the
link "PR #123", its state and the result of its tests. With two options the owner chooses one on the page and sees which pull
requests to merge, which to close and what stays open.

The owner, 2026-12-29: "let's get the Go code generating this mockup, and you can self-QA the Go code output based on the mockups".
The approved pages are [two options](mockups/two-options-java-verademo-after-the-work.html),
[two phases](mockups/two-phases-juice-shop-after-the-work.html) and [one phase](mockups/one-phase-vuln-symfony-after-the-work.html).
The binding rules are in the [standard, "After the work"](../../../standards/remediation-plan-page.md#after-the-work).

## Scope

| In | Not in |
|---|---|
| The record of the work: its type, its reader, its checks | Audit's plan record, its schema and `algorithm`. They do not change |
| The page drawn from both records | A second template |
| `audit report` finds the record beside the plan | Reading the states from GitHub or another host |
| Three fixtures and the check against the mockups | The Agent that writes the record, and all text under `agent/assets` |
| The guide and the reference of the records | What each pull request really fixed. A new audit says that |

Until the Agent writes the record, a person can write it by hand ([D-1](#d-1--a-record-of-its-own)).

## Decisions

### D-1 — A record of its own

`remediation-work.json`, type `Work` in `internal/remediationplan`:

```json
{"schema": "zazzles.remediation.plan-work/v1",
 "plan_sha256": "<SHA-256 of remediation-plan.json>",
 "read_at": "2026-12-29T10:59:00Z",
 "projects": [{"dir": "app", "ecosystem": "maven", "requests": [
   {"unit": "tests", "state": "merged", "number": 123, "url": "https://git.example/verademo/pull/123", "tests": "passed"},
   {"unit": "option_b-on-runtime", "state": "not_made", "reason": "The application does not start on Java 21."}]}]}
```

| Field | Meaning |
|---|---|
| `plan_sha256` | The bytes of the plan that the work follows |
| `read_at` | When the states were read, RFC 3339 in UTC |
| `dir`, `ecosystem` | The project, as in the plan. Two projects can stand in one directory |
| `unit` | The ID of the planned pull request in the plan |
| `state` | `open`, `ready`, `merged`, `closed` or `not_made`, with the meaning in the [standard](../../../standards/remediation-plan-page.md#after-the-work) |
| `number`, `url` | The real pull request. `url` can be left out. The page then prints the number as text |
| `tests` | `passed`, `failed` or `not_run` |
| `reason` | Why it was not made. One line, at most 500 characters |

The reader refuses:

| Refused | Why |
|---|---|
| Over 1 MiB, not one JSON document, a key twice, an unknown key, another schema | As for the plan. It uses the same reader of keys |
| `plan_sha256` of another file | It is about another plan |
| A project or unit that the plan does not have, or two entries for one | Nobody could say which box it belongs to |
| One number or one address for two units | A pull request MUST NOT take the box of another one |
| `not_made` without a reason, or with a number, address or tests. Any other state with a reason, without a number or without `tests` | Each state has its own fields |
| `ready` with other tests than `passed` | The standard: "ready for your decision" means that its tests passed |
| An address that is not plain HTTPS, or has a user, query or fragment | A query can hold a token. It is the rule of `--source-url` |
| A control character in the reason | It could break the marks of the page |

- **A unit without an entry is no error.** The remediation has not begun it.
- **No field says "finished".** A project is finished when each of its units has an entry and none is `open`. A saved word could
  contradict the entries.
- **The run ID of [03e](03e-audit-run-identity.md) does not go in.** The hash names one plan, and that plan names its run.
  *Rejected:* both, because two names for one thing can disagree.
- **By hand:** `shasum -a 256 remediation-plan.json` gives the hash, and
  `jq '.projects[] | {dir, ecosystem, units: [.units[] | {id, steps}]}' remediation-plan.json` gives the IDs. The guide says so.

### D-2 — One function, one template

- `planpage.Write(w, record)` stays. `planpage.WriteWork(w, record, work)` is new. Both call one function; `Write` gives it no work.
- **Without the work the bytes are those of today.** So the new styles stand in a file of their own, `work.css`, which only a page
  with the work has. A second reason: `TestPageColorsAreReadable` refuses `display:none` in `page.css`, and the choice needs it.
- A box without an entry is drawn as today: "planned", with the tests that it will have.
- `WriteWork` asks both records again whether they hold and fit, as `Write` does. The hash is asked by the command, which has the bytes.

**In a box**, in place of "planned" and the kind of tests:

| State | Label | Tests | Also |
|---|---|---|---|
| `open` | "open" | "tests passed", "tests failed" or "tests not run" | |
| `ready` | "ready for your decision", or [what the choice says](#d-3--the-choice) | "tests passed" | |
| `merged`, `closed` | "merged", "closed" | As for `open` | |
| `not_made` | "not made", without a number | None | A line "Not made: ", then the reason |

- "tests failed" is amber. The words say it too.
- **A pull request below it was closed.** [03c](03c-one-upgrade-one-request.md#d-4--the-words-of-the-page) and [D-8 of 04b](04b-plan-and-work-files.md#d-8--one-that-was-not-made-has-no-branch) have today's words. At first an `open` or `ready` box had the line "Stands on pull request 2 of 16,
  which was closed. Check whether it still holds without it.". The page follows `parent` down to the
  first such one. It does not say "close it", because the remediation can have put it on another base.

### D-3 — The choice

**It stands** in a fork when the project is finished and each option has at least one pull request. Until then the mark of the
plan stays: "Choose one option. Merge its pull requests, and close those of the other." When an option has no pull request, the
mark says "Option B has no pull request, so there is nothing to choose."

| Part | Rule |
|---|---|
| What is chosen at first | The option of which a pull request is merged, when that is exactly one. Else "Not decided yet". So a page that is drawn again after the first merge does not ask again |
| "Review and merge, in this order" | Those with `ready`, common and of the option, in the order of the page |
| "Check first, because one below was closed" | A `ready` one that stands on such a one. It is not in the list above, and its label stays "ready for your decision" |
| "Close without merging" | Those with `ready` of the other option |
| A list without an entry | Left out |
| "Each forced version and the Java change is still a decision of its own" | The words name what is there: forced versions, the change of a runtime, or both. Left out when none is `ready` |

**How it works.** Three radio inputs in a `fieldset` with a `legend`, and `:has()` in `work.css`.

- One `<div class="choice">` for each project holds the path and "What stays open". Each rule begins at that element, so the
  choice in one project changes no other one. The inputs need no ID. Their name has the ID of the project, `p1-option`.
- `autocomplete="off"`, because some browsers keep a choice over a reload, and the page says that it is not saved.
- **A browser without `:has()`** shows the page without the choice: the mark of the plan, "ready for your decision", and all lists. The
  rules stand in `@supports selector(:has(*))`. In the mockup such a browser shows inputs that do nothing.
- **Keyboard:** Tab and the arrow keys, by the browser. The focus stays visible.
- **Screen readers:** a hidden part is `display:none`, so it is not read. The name of a table of what stays open comes from its
  visible caption (`aria-labelledby`), because the caption follows the choice.
- **Print** shows the page as it was chosen.
- **Grey text:** the grey of the mockup has 3.1 to 1 on its ground, and white on it 3.0 to 1. WCAG AA asks for 4.5. The page
  takes `#5a666b`: 5.1 on the grey ground, 5.9 on white. Links and "close this one" keep their color.

**Tried** on 2026-12-29 with a scratch page of the mockup, two forks on it and these styles, in one Chromium browser: each choice
changed only its own project, the arrow keys moved it, the worst text had 4.8 to 1, and the page without `:has()` was right. The
last was tried with a condition that the browser does not know, not with an old browser.

### D-4 — What stays open follows the choice

The owner, 2026-12-29: "this should also update based on the option selected: what remains open".

| Chosen | Lists |
|---|---|
| Nothing yet | All, as on the plan |
| One option | What both leave open, and what only this one leaves open. The list of the other option goes |

**The caption of the common list** is "Open after Option A and after Option B" while the chosen option has a list of its own, and
else "Open after Option B". This is one rule for both options and gives the captions of the mockup. Lines that begin with
"Option A: " go with the lists of that option.

**The line above the lists,** by the end of the chosen option:

| End | Sentence |
|---|---|
| Its count is known and not 0 | "You chose Option B. These stay open after all its pull requests are merged: 2 (1 high and 1 of unknown severity)." The number is that of its card |
| The same, but the record has no list | "You chose Option B. After all its pull requests are merged, so many stay open: 2." The line why there is no list stays |
| Nothing stays open | "You chose Option B. Nothing of what Audit found stays open after all its pull requests are merged. Run Audit again to confirm." |
| Its count is not known | "You chose Option B. How much stays open after all its pull requests are merged is not known: how much the plan fixes was not worked out." The part after the colon is the reason that the card gives |

An unknown end and a list cannot stand together: the check of the record then leaves out all that stands beside the plan
(`staysOpenProblem` in `beside.go`). So no rule is needed for that case.

**A pull request that is missing.** When one was closed or not made, the number is no longer right. This line follows:

> 1 pull request of Option B was closed or not made, so more can stay open than this list shows. Run Audit again for the exact number.

- It counts those on the way to that end, common ones too, that have a step whose credit is not 0. Closing the optional change of
  a runtime does not count.
- It stands for each end that misses one, also in a plan without a fork ("of the plan", "of Phase 1"). Before a choice both
  options can have it.
- The page does not name what stays open more. Audit saved no such list ([the bundle](#what-the-audit-bundle-needs)).

**Nothing else follows the choice.** The two cards, the bars, the recommendation and the warning about exploited packages stand
above it and help to choose. "What Option A and Option B write differently" compares them. The table of pull requests and the
warnings name the option in each line and are folded.

### D-5 — `audit report` finds the record

| | A: `audit report --out DIR` finds `remediation-work.json` beside the plan | B: `audit report --out DIR --work FILE` |
|---|---|---|
| New for a person | Nothing | A flag |
| A later `report` without the flag | Has the links | Loses them, and says "no pull request exists yet" |
| Where the record can stand | In the folder of the audit | Anywhere |

**Chosen: A.** Forgetting a flag would make a wrong page. A refresh after a merge is: write the states, run `audit report`. That
answers the first half of [Q11](implementation-plan.md#the-list).

**With the record there, `report` does not write the plan again.** Today it does, and it puts its own build into
`identity.build`. So a newer Audit would change the bytes, and the work would no longer fit its plan.

1. `report` reads the plan and the record of the work from the folder, checks them and draws the page.
2. It replaces the page and leaves `remediation-plan.json` as it is. All else that it writes is as today.
3. When anything does not hold, it leaves the plan **and** the page as they are, prints one line and ends with exit 3:
   `work: remediation-work.json was not used: it is about plan 1a2b3c4d5e6f, and remediation-plan.json is 6f5e4d3c2b1a`.

This also covers a plan of an older `algorithm`, which the new Audit cannot read: the page of the work stays.

- `run`, `ingest` and `enrich` do not read the record and do not delete it. With `--replace` they write a new plan, and the next
  `report` then says that the record is about another one. The guide says: put the new audit into a new folder.
- `audit query validate` does not change. A plan from another build is the known notice `plan_other_build`.

*Rejected:* a command of its own. It would be a second way to draw one page. *Rejected:* a hash without `identity.build`. A person could
not compute it.

## The sentences that change

Every new sentence that depends on the plan or the work stands in `words.go`. Fixed text of the choice stands in `page.html`, as the
[standard](../../../standards/remediation-plan-page.md#the-words-of-the-page) has it.

### At the top

| Sentence of the plan | After the work |
|---|---|
| "This is a plan: nothing has been installed or tested, and no pull request exists yet." | The first that fits, of the whole page: |
| · no pull request was made | "No pull request of this plan was made. The boxes say why.", and nothing added |
| · a unit has no entry, or is `open` | "The remediation still works on this plan: 7 of 16 pull requests are finished." |
| · all are made, with tests `passed` or `failed` | "Every pull request of this plan was made and tested." |
| · else | "The work on this plan is finished: 14 of 16 pull requests were made." With "The boxes of the others say why." when some are not made |
| · added to the last two | "You decide which ones to merge." while one is `ready`, else "Each of them is decided." |
| — | New: "The states were read on 2026-12-29 10:59 UTC, and this page does not follow the pull requests by itself. All counts are planned, and “today” is the day of the audit. Run Audit again to see what is fixed." |

"The remediation still works" also when it stopped halfway: the record does not know that, and `read_at` shows its age.

### In a part

| Sentence of the plan | When it is false | After the work |
|---|---|---|
| "planned", "existing tests", "new tests", "new tests if code changes", "tests of the application" | The unit has an entry | [The labels of D-2](#d-2--one-function-one-template) |
| "Phase 2 builds on Phase 1. All pull requests are prepared. You decide how far to merge." | The project is not finished, or one is not made | "Phase 2 builds on Phase 1. You decide how far to merge." |
| "Two separate plans. Both are prepared, and you merge one of them." | The same | "Two separate plans. You merge one of them." |
| "Recommended: …" with its trade | Each pull request of the project is decided, or an option of a finished fork has none | Left out |
| "End of the plan: 51 of 58 fixed", "9 of 20 fixed" for Phase 1, "fixed" in the bar | Always. Nobody knows that it is fixed | "51 of 58 planned to be fixed", "9 of 20 planned to be fixed", "planned" |
| The same marks, and "You can stop here: 36 of the plan's 51 fixes" | One on the way to that end was closed or not made | Added: "1 of its pull requests was closed or not made, so fewer can be fixed." |
| "Decision required" at a step and on a card | Each pull request of it is merged, closed or not made | "Nothing left to decide" |
| "Merge: fixed, and the tests passed.", "… is in place, and the tests passed. …" | A pull request of the step has tests that are not `passed` | "the forced version is in place. Its box shows the result of its tests." |
| The answers for merge and close, and "Merge or close?" | No pull request of the step was made | Left out |
| "Both options fix it.", "The plan fixes it.", "The fix is in Phase 1: …" on an exploited package | A pull request on the way to that end was closed or not made | Added: "At least one pull request of Phase 1 was closed or not made, so it may not be fixed there." |
| "Choose one option. …" | The choice stands | [The choice](#d-3--the-choice) |
| "Details" | Always: sizes "not known at this stage", "no test ran" | One line below the heading: "This is the plan as Audit wrote it before the work. The pull requests show what became of it." No sentence in the details changes |
| "Audit's saved data alone. Nothing was installed, built or tested." | Always | "Audit's saved data alone. Audit itself installed, built and tested nothing." And a new row "The pull requests": "`remediation-work.json`, read on 2026-12-29 10:59 UTC. The remediation wrote it, and Audit did not check it." |

**What the counts are called.** The bars and cards keep their numbers and words, such as "Fixes 17 of 33" and "36 of the plan's 51
fixes": they say what the plan does. The line at the top calls them planned. "Fixed" as a result stands nowhere. "Merged" never becomes "fixed".

**Not false, so not changed:** "The tests of the application run on every pull request, …", "Another library asks for the old
version. …", "Close without merging: …", "Rework: Likely. …", "What the whole plan leaves open", and "Nothing of what Audit
found, when every planned pull request is merged and holds. …". They give a rule or a condition.

### Several parts

The opening sentence counts the pull requests of all parts. All else is decided for each part: a finished fork has its choice while
another part is still being worked on. A part without an ordered plan has no boxes and stays as it is. A record of the work for a plan
without any planned pull request is refused.

## What the audit bundle needs

**For the three approved pages: nothing new.** The Java plan needs the Java planner, which is not built; its record is a fixture.

| | What | For these pages |
|---|---|---|
| **a. Planned already** | [03d](03d-audit-data.md): which library asks for the old version, whether today's runtime is enough, "no release with a fix" | Better boxes and lists on both pages. No part of 09a waits for it |
| | [03e](03e-audit-run-identity.md): the ID, time and data hash of the run | The header names the run. The tie of the work to the plan is the hash of D-1 |
| **b. New** | What stays open **by name** when one pull request is closed. The record has only a number for each step | Not needed: the page says "more can stay open". A new audit gives the exact answer. Nothing is proposed now |
| | A plan that keeps its bytes when a newer Audit runs `report` | Solved in D-5, without a new field |
| **c. Only from the remediation** | Number, address, state, result of the tests, why one was not made, when the states were read | The record of the work. Audit MUST NOT state or check any of it |

**What the later slices need from this one.** The Agent MUST write the unit ID of the plan for each pull request, keep the hash of the plan that it
read, and leave `remediation-plan.json` unchanged. The reader of the states MUST change only `state`, `tests` and `read_at`. Reading them needs an
account of the host, so it stays outside `audit report`, which uses no network.

## The check against the mockups

`TestApprovedPagesAfterTheWork` in `internal/planpage` draws the three plans before and after the work and reads the six mockups.

**It compares the change, not the whole page.** The mockups of the plan are already some lines behind the Go page: on 2026-12-29 juice-shop
differed in about 8 lines that 03b's repairs changed, such as "No step is known to need it." So the test takes the lines that differ between the two
mockups of a plan, and the lines that differ between the two Go pages, and compares these two lists.

- A line is the text of one block: a paragraph, an entry, a cell, a caption, a label. Between the two mockups of a plan 6 lines (one phase) to 36 lines (two options) differ.
- **Boxes** are compared one by one: name, number, state, tests and the words for each choice, and the class of each label.
- For the fork the lines are compared three times: nothing chosen, Option A, Option B. The test reads the classes `when-…`, `not-…` and `side-…`
  and does not need a browser.
- Allowed differences stand in one table of the test. Each MUST be used, so a stale one fails.

| Allowed difference | Why |
|---|---|
| The paragraph "Example after the work. …" and "The pull requests are made up." | They speak of the mockup |
| `#example` and its title, in place of an address | Example links |
| The line about when the states were read | The standard asks for it; the mockup lacks it |
| "planned to be fixed" and "planned" | The standard: the counts are then called "planned" |
| The line below "Details", and the two rows under "Where the plan came from" | Their sentences were false |
| The mark for a browser without `:has()` | D-3 |
| "It is not saved, and it changes no pull request: you merge and close them yourself." | It names no host (owner, 2026-12-29) |

The styles are not compared as text. A person looks at the pages: choose A and B, by mouse and keyboard, at 375 pixels, and in print.

**How it stays useful.** After the owner approves the Go pages, `-update` of this test writes them over the three mockups, with the paragraph
that says what is made up. The table then shrinks to that paragraph. From then on a change of these pages fails the test and shows the
lines. The owner approves, and `-update` runs again. The mockups of the plan are replaced by the same step.

### The fixtures

| File in `internal/planpage/testdata/work/` | Content |
|---|---|
| `verademo.json` | The plan record behind the Java mockup. **Partly made up:** its steps come from a trial of the paused Java planner. Its limits say so. It was read: no home path, private name or secret |
| `verademo.work.json`, `juice-shop.work.json`, `vuln-symfony.work.json` | The numbers, states and results of the mockups. Made up, with addresses under `https://git.example/` |
| `README.md` | Says what is real and what is made up |

The plans of juice-shop and vuln-symfony are the saved records that the tests have. **A slice that raises `algorithm` changes `verademo.json` and the
hash in the three files of the work.** 03c also changes the units of juice-shop, and so its page and its mockup.

## Language-specific conditionals

None. No rule reads the name of a language, ecosystem, library or runtime. `ecosystem` is compared for equality only, to find the project that an
entry names. "The Java change" prints the name of the runtime as [03b](03b-page-form.md#language-specific-conditionals) does. A test gives each
project another label in both records and compares the pages.

## The five questions

1. **Pattern:** a plan of many changes is carried out one by one by somebody else, and its page must show both what was planned and what became of it.
2. **Rule and cases:** one entry for each planned unit, and all else follows from the entries. One plan in one phase, two phases in two parts, a
   fork, work that is half done, a closed one below others.
3. **Every language:** yes. `remediationplan` owns the record, `planpage` the page. No reading of a language is needed.
4. **Simplest version:** links and states in the boxes alone. Lost would be the choice, and sentences would stay that are false.
5. **Failure:** a record that does not fit is named with its reason and exit 3, and the last good page stays. A forgotten refresh shows as an old time.

## Acceptance

| # | Criterion | Evidence |
|---:|---|---|
| 1 | Each row of the table of refusals in D-1 is refused with its reason, and the example is read | `TestWorkRecord` in `remediationplan`, one row for each |
| 2 | Without the work each page has the bytes of the base branch | `TestPagesForALook` writes all pages with both builds, and `diff -r` is empty. All existing tests of `planpage` pass unchanged |
| 3 | The changes of the three pages are those of the mockups, but for the table | `TestApprovedPagesAfterTheWork` |
| 4 | As many boxes as units. Each entry stands in the box of its unit and in no other, for records made at random with work made at random | `TestWorkStandsInItsBox` |
| 5 | A number has a link only with an address, and the link is underlined and names the number | The same |
| 6 | Each sentence of [the tables](#the-sentences-that-change) appears in its case and in no other. The sentences that are false after the work are absent | `TestSentencesAfterTheWork`, one row for each |
| 7 | "Fixed" stands on no page after the work as a result, and "merged" only as a state | The same, over all pages with work |
| 8 | The choice stands only as in D-3. Its lists have each `ready` pull request once, and none stands before one that it stands on | `TestChoice`: half done, an option not made, one option begun, all decided |
| 9 | Each row of the tables in D-4: a list that only A, only B or both leave open, nothing open, a count not known, no list, one closed, one not made | `TestOpenFollowsTheChoice`, both options in turn |
| 10 | Two forks on one page do not change each other. IDs and names are unique. The page loads nothing and has no script | `TestChoiceIsOfOneProject`, with the helper of `TestPageLoadsNothing` |
| 11 | Each text in `work.css`, the grey ones too, has 4.5 to 1. Without `:has()` no rule hides a list, and the choice is hidden | `TestWorkColors`, which reads the file |
| 12 | A hostile reason and address are shown as text or refused | `TestWorkHostileText` |
| 13 | `audit report` with the record draws the page and leaves the plan's bytes, also with another build. Each fault leaves both files, prints one line and gives exit 3 | `TestReportDrawsTheWork` in `audit/cli` |
| 14 | A folder without the record gives the output of today | The tests of `audit/cli` pass unchanged |
| 15 | `TestWordsStandInTheCatalog` holds with its list of machine words unchanged | It runs unchanged. New class names stand in the template |
| 16 | The page works by keyboard, in print, at 375 pixels, and is read in the right order by a screen reader | By hand in Safari, Firefox and Chrome, with VoiceOver, in the run log |

## Files and size

One pull request: **27 counted files** and 5 fixtures, counted by hand from this table.

| Part | Files |
|---|---:|
| `internal/remediationplan`: `work.go` and its test, new | 2 |
| `internal/planpage`, new: `work.go` (rules), `work.css`, and four tests: the mockups, sentences and boxes, choice and what stays open, colors and hostile texts | 6 |
| `internal/planpage`, changed: `page.go`, `page.html`, `words.go`, `view.go`, `path.go`, `decide.go`, `stays.go` | 7 |
| `audit/cli`: `plan_work.go` and its test, new; `plan_output.go`, which gives `report` its file names | 3 |
| `docs/audit`: `reference/records.md`, `reference/commands.md`, `guides/remediation-plan.md` | 3 |
| `.zazz`: the standard, this file, the implementation plan, the two indexes, `mockups/README.md` | 6 |
| `internal/planpage/testdata/work/`: the files above | 5 fixtures |
| `.zazz/ephemeral` run log | Not tracked |
| The three mockups, after the owner approved the Go pages | In a commit of their own: 3 more, so 30 in all with the README counted once |

A diff outside these paths needs a new decision. No schema is published in this slice: the slice in which the Agent writes the record adds it.

**Existing tests and saved outputs: none changes.** This was read and not tried with a build. When one must change, the implementer stops and lists it.

## Order of work

| Step | What | Needs |
|---:|---|---|
| 1 | `Work`, its reader and checks. The fixtures | The end of the repairs of 03b |
| 2 | `audit report` with the record. Its tests replace the function that draws | 1. **In parallel** with 3 |
| 3 | The boxes, the top and the other sentences | 1 |
| 4 | The choice and what stays open, `work.css` | 3 |
| 5 | The check against the mockups | 1. The reading of the mockups can be written **in parallel** with 3 and 4 |
| 6 | The three pages for the owner, with the table of differences. Then `-update` | 2 to 5 |
| 7 | Guide, reference and standard, read against the pages | 4. **In parallel** with 5 |

**Before 03c, 03d and 03e.** 09a needs only 03b. 03c changes the pull requests of juice-shop, and the approved page could then not be compared.
03c, 03d and 03e all change `planpage` or the record, so each is built after 09a and not beside it.

## Review

At most [four passes](../../../standards/pr-process.md#review-passes-run-in-series), each by a fresh Opus reviewer.

**Stop and ask** when an existing test or saved output must change, when a page without the work gets other bytes, or when a sentence of an approved
mockup must change that is not in the table of differences.

## For the owner

| # | Decision | Recommendation |
|---:|---|---|
| 1 | May the Go pages differ from the approved mockups as in [the table](#the-check-against-the-mockups), and with a darker grey? | Yes. The standard asks for "planned" and the time, and the grey of the mockup is too pale to read. The owner sees the pages in step 6 |
| 2 | May `audit report` keep the plan as it is while a record of the work stands beside it? | Yes. Else a newer Audit cuts the links to the pull requests |
| 3 | Is 09a built before 03c, 03d and 03e? | Yes. It needs none of them, and 03c changes a page that was approved |
