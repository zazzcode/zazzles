# Audit remediation planner 03c — One upgrade, one pull request

**Worktree / branch:** `audit-remediation-planner` · three branches, see [the slices](#files-and-size) · **Base:** the branch before
**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted:** 2026-12-29 (model: Claude Opus 5.6) · **State:** draft, waits for the owner's word on [the table](#existing-tests-and-saved-outputs-that-change)
**Follows:** [03b](03b-page-form.md), [09a](09a-page-after-the-work.md). The shared runtime also needs [03f](03f-runtime-sources.md)

[Decisions](#decisions) · [Words of the page](#d-4--the-words-of-the-page) · [Counts](#d-6--counts) · [Before and after](#pull-requests-before-and-after) ·
[Tests that change](#existing-tests-and-saved-outputs-that-change) · [Slices](#files-and-size) · [For the owner](#for-the-owner)

## Capability

- Each major upgrade of a library has a planned pull request of its own. Upgrades that need each other share one. The owner:
  "if there are interdependencies then the same PR".
- Directories that take a runtime from the same file share one pull request for it.
- Each box says "Independent" or "Stacked on pull request N", and the page says why and what that means.

Today all major upgrades of a directory stand in one planned pull request. To refuse one, the owner must refuse all.

## Scope

| In | Not in |
|---|---|
| Which steps share a planned pull request, and on what each one stands | Which steps Audit recommends, and their versions |
| Labels, their reasons and their words, before and after the work | Making branches or pull requests. The Agent follows the plan in a later slice |
| One runtime pull request for several directories | Which file states a runtime, and when support ends too soon: [03f](03f-runtime-sources.md) |
| The guides that explain it | What the sides "Upgrade" and "Stay" hold: 03f. Here only [what they need from the labels](#d-7--a-split-at-the-runtime) |

## Decisions

### D-1 — When upgrades share a pull request

**Rule.** Take the ordinary steps of one place (`common`, `option_a`, `option_b`). Steps that need each other, directly or through others,
are one group. A group with a step that leaves its major version is a major upgrade and has its own unit. All other
ordinary steps stay together, as today. A step whose line is not known counts as leaving, in a project that states lines.

"Needs" comes from saved facts only. The adapter `plansteps` writes each of them as `needs`, so the planner has one rule:

| Fact | Saved where |
|---|---|
| Audit joined them in one recommendation | The rows, as today. New: two Composer actions of one joint recommendation. They get no `needs` today |
| Both write the same value: same file, same key | The edits of the steps |
| The planned release of A has a required peer B. The version of B today does not satisfy it, and the planned one does | `peer_dependencies` in `raw/remediation-inputs.json.gz` |
| The release of B today or of A today excludes the other's planned version in the same way | The same |

**When Audit does not know** (the release is not in the saved inputs, or a range cannot be read), the two are not joined. The later one is
stacked on the earlier one as a precaution. On the samples this happens **0 times**: each major upgrade has its saved releases.

- *Why not joined:* one unknown fact would again make one large pull request that the owner can only take whole.
- *Rejected:* a rule by name, such as `@types/x` with `x`. It is true for one ecosystem only. So `sanitize-html` and
  `@types/sanitize-html` get two pull requests when no saved fact links them.
- *Rejected:* one pull request for each ordinary update too. They have little risk, and juice-shop would get many more boxes.

### D-2 — The order, and on what each one stands

| Order | Planned pull request | Stands on |
|---:|---|---|
| 1 | Tests | Nothing |
| 2 | Removals | Tests |
| 3 | Updates that stay in their major version, together | Removals, else tests |
| 4 | A new runtime that no step needs | Tests |
| 5 | Major upgrades that need no new runtime, one each | The updates |
| 6 | Forced versions, one each | The updates, or the one that they need |
| 7 | A new runtime that a step needs | The updates |
| 8 | What needs the new runtime | The runtime |

The **trunk** is 1 to 3. **Nothing stands on a change that it does not need, except on the trunk.** What needs a major upgrade or a forced version stands on that one.
In a fork, major upgrades that both options have are part of the trunk, in one line, because an option has only one start.
The numbers of the page follow this order, so they are always a valid order to merge.

**One lockfile.** The requests of a directory all write it. After one is merged, each other open one is brought up to date with the main branch,
its lockfile is written again and its tests run again. After one is closed, only those stacked on it are built again.

**The trunk is a choice, a tree above it too.** Compared on fresh records of the samples; the counts come from the shape of the plan:

| Directory | Tree: brought up to date again until all are merged | One line: built again when the lowest refusable one is closed | Tree: the same |
|---|---:|---:|---:|
| juice-shop `.` | 17 | 18 | 1 at most |
| juice-shop `frontend` | 4 | 5 | 1 at most |
| capital `frontend` | 23 | 23 | 0 |
| vuln-nextjs | 3 | 3 | 0 |

**Recommended: the tree.** To bring one up to date is routine. To build 18 again because one forced version was refused is not,
and in one line the owner could not merge number 9 before deciding on number 4.

- *Rejected:* one line for everything, for that reason.
- *Rejected:* everything on the tests, without a trunk. The labels would mostly say "Independent", but each branch would lack the updates it is merged with, and
  its tests would run without them.

### D-3 — Two labels

A planned pull request is **Independent** when it stands on nothing, or only on the tests. Otherwise it is **Stacked on pull request N**. The
head of the part says once that pull request 1 comes first. There is no third label.

| Case | Label | Reason that the page gives |
|---|---|---|
| Tests | Independent | — |
| The updates or removals, directly on the tests | Independent | — |
| A runtime that no step needs | Independent | It can be merged before or after all others |
| On the updates, no need known | Stacked | A choice |
| On what it needs | Stacked | A need |
| On another upgrade, not known | Stacked | A precaution |

The label follows from `parent`. The reason follows from `needs`, the runtime of the step and the new field `order_unknown`.

- *Rejected:* "Stacked" for all that stands on the tests. Then juice-shop `.` has 20 stacked of 21, and the label says nothing.
- **What the owner will see:** also with this rule most boxes start as stacked: 19 of 21 in juice-shop `.`, 23 of 26 in capital. All by choice or need, none as a
  precaution. When the trunk is merged, 18 of the other 19 in juice-shop `.` are independent, and all 24 in capital.

### D-4 — The words of the page

The label is a line of its own, `<p class="order">`, directly under the name and the tags of the box. All words stand in `words.go`.

| Place | Words |
|---|---|
| Box | "Independent." |
| Box | "Stacked on pull request 2." In a fork, the name of the box: "Stacked on Option A, 2 of 5." In another directory: "Stacked on pull request 3 of `frontend`." |
| Step, a need | "It needs that one." For a runtime: "It needs the new Node version." |
| Step, a choice | "The plan chose this order. No need is known." |
| Step, a precaution | "Stacked as a precaution: Audit does not know whether it needs that one." |
| Step, nothing above | "No pull request is stacked on it. You can close it alone." For several: "… on them. You can close each one alone." |
| Step, something above | "Stacked on it: pull requests 9 and 10. When you close this one, they cannot be merged as they are." |
| Head of a part, a trunk of two | "These are stacked branches and stacked pull requests. Merge pull requests 1 and 2 first, in this order. Then merge the others in any order, each after the one that it names." |
| Head of a part, a trunk of one | "Merge pull request 1 first. …", and the first sentence only when a box is stacked |
| Head of a part, a fork | "… Then merge those of the option you choose, each after the one that it names." |

The reason stands once in the step, not in each of its boxes. "Stands on step 2.", "You can take or leave it", "You can take or leave each one" and "No later
step needs them." go, because the label and the new sentences say it.

**One explanation, once on the page**, folded under the head of the first part, titled "What stacked means":

> The branch of a stacked pull request starts from the branch of the one that it names. So it shows only its own change, and it is merged after that one.
> After you merge the lower one, point the next one at the main branch, if your host did not do it. When you close the lower one, the next one must be built again without it.
> Pull requests of one directory write the same lockfile. After each merge, bring the next one up to date and run its tests again.

The page names no host and no tool, and needs no stack feature of a host.

**After the work** ([09a](09a-page-after-the-work.md)) an open pull request takes its label from the nearest one below it that is not merged:

| Below it | Label and words |
|---|---|
| Open | "Stacked on pull request 2." with its real number, as 09a writes it |
| All merged | "Independent. Pull request 2 below it is merged. Point this one at the main branch and bring it up to date, if your host did not do it." |
| Closed, or not made | "Stacked on pull request 7, which was closed. It cannot be merged as it is: it must be built again without that one." |
| Only the choice of the plan was below, and it was closed | The same words. The branch still has the change of the closed one |

A merged or closed pull request keeps the label of the plan. `boxOnClosed` and `boxOnNotMade` get the new words.

### D-5 — A runtime that directories share

**When.** Two directories share the request when the runtime, the file that states it, the kind of change and the target are equal. The file is the
one that 03f saves (`stated_by.file`). When no file is known, they do not share.

| Case | Result |
|---|---|
| Different files | Separate requests, not linked |
| Same file, other targets | Two requests. The higher target is stacked on the lower one: they write the same line |
| Same file, one directory needs the new version and another does not | One request. It is named in both |

**On what it stands.** A pull request has one base branch, and what needs the runtime also needs the updates of its own directory. So:

1. Take the directories with a step that waits for this runtime, in the order of the record. Their trunks stand on each other: the tests of the
   second stand on the updates of the first.
2. The runtime stands on the last of these trunks. What waits stands on the runtime.
3. A directory without a waiting step keeps its own trunk on the main branch.
4. When no step waits, the runtime stands on the tests of the first directory. It is independent.

So no update waits for the runtime. Closing the runtime makes only those fall that need it. **The cost:** with rule 1 the trunk of the second directory is merged after that of
the first, by choice of the plan. With rule 4 the tests of the other directories may not work yet when it is merged. The step says so.

- *Rejected:* a field "also needs" for a second base. No branch has two bases, so the plan would promise what nobody can build.
- *Rejected:* one request for each directory. Both would change the same line of one file.

**A runtime is a normal numbered step** (owner, 2026-12-29: "Yes, a normal step"), also when no step needs it but its support ends within the limit that 03f sets. Then
it is number 4 of [the order](#d-2--the-order-and-on-what-each-one-stands), "Independent", and nothing is above it. "Optional" as a name in place of a number goes.
Whether it says "Recommended" and "Decision required" is for 03f.

**In the record.** The unit stands once, in the first directory that shares it. New optional fields:

| Field | On | Meaning |
|---|---|---|
| `stated_file` | A runtime | The file of 03f. `support[].stated_by` stands beside the plan, and no rule may read it |
| `shared_with` | A unit | The other projects, each with `dir` and `ecosystem` |
| `parent_project` | A unit | The project of `parent`, when that is another one |
| `order_unknown` | A step | The IDs of steps for which D-1 knows no answer |

`Build` places each project as today and then joins them in a second pass. `Check` does the same, so it still proves each record from its own inputs. **`algorithm` rises from 2 to 3**, because
the same evidence gives other bytes. The schema stays v1: the fields are optional.

**Unit IDs.** A single major upgrade keeps `option_b` or `option_b-on-runtime`. With more than one group in a place, each is `major:<place>:<ID of its first step>`. The kind stays
`steps`. 09a ties the record of the work to the plan by its hash, so an ID must be unique in one plan only. A shared unit is named there once, under its own directory.

### D-6 — Counts

- Fixes count by unit, as today. Each major upgrade shows its own share. A shared runtime has no fix of its own.
- "of 21" counts the units of the directory. A shared runtime is a box in each directory, with the same name in both: "Pull request 3 of `.`, also for `frontend`". It
  counts in the first one only, so the total for the repository is the number of real pull requests.
- Phases do not change. Each major upgrade is in Phase 2, and "stop after Phase 1" means what it means today.

### D-7 — A split at the runtime

The owner wants two short stacks at the runtime step, "Upgrade" and "Stay", on one common stack. 03f says what each holds.

| | Works | Needs |
|---|---|---|
| Labels | Yes. Both sides stand on the trunk, and each box names what is below it | An after-work word for the side that was not chosen, as 09a has for an option |
| Numbers | The trunk, yes | "of 21" and "merge the others in any order" are wrong when only one side is merged. The boxes need the form of a fork: "Upgrade, 1 of 3" |
| Record | A step with the same ID on both sides | A place for each side. `option_a` and `option_b` cannot serve: in a plan with two phases `option_b` is already Phase 2 |
| Shared runtime | Upgrade: one request, D-5 as it is | One choice for all directories that share the file. "Upgrade" in one and "Stay" in the other is not possible, so the page asks once |
| Empty "Stay" | Yes: then the split is only "merge or close" | No second stack is drawn. This is the case when no step needs the runtime |

A change that is equal on both sides belongs in the trunk. This contract does not build the split.

### D-8 — gh-stack

The owner uses gh-stack on GitHub. The Agent can use it there in a later slice, not specified here. The plan does not depend on it.

A gh-stack stack is [one line](../../../docs/using-gh-stack.md). A trunk with 18 children is not one line. So the trunk and one path above it can be a gh-stack stack, and the others are ordinary
pull requests with the branch of the trunk as base. **Not verified** (no network): whether gh-stack points those others at `stage` after a merge, and what GitHub shows for them.

## Pull requests before and after

Fresh records of 2026-12-29 (`<container>/_test-findings/audit-remediation-planner/slice-03d-2/fresh-2026-12-29/`), built with a throwaway version of D-1 and D-2:

| Directory | Before | After | Why |
|---|---:|---:|---|
| juice-shop `.` | 16 | 21 | Six major upgrades without a new runtime, each alone |
| juice-shop `frontend` | 8 | 8 | `ws` and `ethers` need each other |
| capital `frontend` | 25 | **26** | Two major upgrades. **Above 25.** 21 of them are forced versions, which this contract does not change |
| vuln-nextjs | 5 | 6 | Two major upgrades |
| vuln-symfony | 3 | 3 | |
| vuln-yarn-berry, vuln-yarn-classic | 4 each | 4 each | |
| DVWA `vulnerabilities/api` | 3 | 3 | |

These numbers are without 03f and without the shared runtime. In these records both directories of juice-shop have a new Node version; if they shared it, the repository would have 28 and not 29. With 03f that need
goes, and the support limit can bring the step back. Then the numbers must be measured again.

## Existing tests and saved outputs that change

The owner approves this table before any of it is touched. **Tried** means seen with throwaway builds on the commit of 09a. A test that is not here MUST NOT change; if one fails, [stop](#order-of-work-and-stop-conditions).

### Slice 03c-1, the planner

| Test or file | Exact change | Why | Tried |
|---|---|---|---|
| `internal/remediationplan/testdata/records/F1.json` | billing, `runtime:engine`: parent `option_b` → `common`, mark `migration` goes | D-2 | Yes |
| `…/records/M1.json` | web, `forced:option_b:row-6/matcher`: parent `option_b` → `common`, mark `migration` goes | D-2 | Yes |
| `TestRecordsWrittenByHand` | Code unchanged. Reads the two files | | Yes |
| `TestUnitsStandInOrder` | `forced:option_b:bf` stands on `common`, mark `migration` goes | D-2 | Yes |
| `TestRuntimeStandsBelowWhatNeedsIt` | The tree of F1. The raise stands on `common`. `w1` and `w2` are each `major:option_b:…` on `runtime:engine` | D-1, D-2 | Yes |
| `TestUnneededRuntimeStandsBeside` | With removals, `runtime:engine` stands on `tests` and not on `removals` | D-2, 4 | Yes |
| `TestForcedVersionsStandApart` in `units_test.go` | `forced:option_b:g` stands on `common`. The last case, refused today, gets a plan. The cases after it were not reached | D-2 | In part |
| `internal/planpage/testdata/records/`, 7 files | `algorithm` 3. Units of capital, juice-shop and vuln-nextjs | D-1, D-2 | Yes |
| `internal/planpage/testdata/work/`: `verademo.json` and three `*.work.json` | `algorithm` or the hash of the plan. `juice-shop.work.json` gets one entry for each new unit in place of `option_b` | 09a ties by hash | Yes |
| `audit/internal/plansteps/testdata/{capital,juice-shop,vuln-nextjs}/plan.jsonl` (`TestSamplePlans`) | Units | D-1, D-2 | Yes |
| `TestSamplesShowTheirFacts/juice-shop` | The raise stands on `common` | D-2 | Yes |
| `TestSampleRecords`, 7 cases | Code unchanged. Reads the seven records | | Yes |
| `audit/testdata/remediation-plan/expected/3/` | **New:** `DVWA.json`, `ThreatByte.json`, `node-ordering.json`. Folders 1 and 2 stay | `TestPlanBytesChangeOnlyWithAlgorithm` asks for them | The failure |
| `internal/planpage/recount_test.go`, `retell_test.go` (helpers) | Order of the steps: major upgrades before forced versions, the unneeded runtime after the updates and with a number | D-2, D-5 | Order: yes. Number: no |
| `TestForcedVersionsStandApart` in `states_test.go` | "of 16" → "of 20", the numbers of the steps | D-1 | Yes |
| `TestRuntimeStandsWhereTheRecordSays` | The step numbers in "Steps 8, 9 and 10 need it.". The unneeded runtime is not last and not "Optional" | D-2, D-5 | Numbers: yes |
| Page tests that look for "Optional" as the head of a runtime, and `numbers_test.go` with "is optional. No step is known to need it." | The step has a number. **The names of all such tests are not known: 03f decides the words** | D-5 | No |
| The two juice-shop mockups in `mockups/` | Other boxes and numbers | D-1, D-2 | Yes |

### Slice 03c-2, the labels

| Test or file | Exact change | Tried |
|---|---|---|
| All 7 HTML files in `mockups/` | A label in each box, new sentences in the steps, the head line, the explanation. Read by `TestChoice` and `TestApprovedPagesAfterTheWork` | Label: yes |
| `recount_test.go`, `retell_test.go` | They tell the label and the new sentences from the record. They serve `TestWholePageIsRetold`, `TestCasesThatNoOtherRecordShows`, `TestForkSaysWhatANewRuntimeBrings`, `TestWorkStandsInItsBox` | Label: yes |
| `numbers_test.go`, the list of phrases | "Stands on step", "Stands on pull request", "each one: no later step", "No later step needs them.", "no step is known to need it." go; the phrases of D-4 come | No |
| `TestForcedVersionsStandApart` in `states_test.go`, `TestRuntimeStandsWhereTheRecordSays`, `TestForkNamesItsQuestion`, `TestTestsOfEachPullRequest`, `TestAForcedVersionUnderAnotherOne`, `TestAPageSaysNoMoreThanTheRecord` | The label in the text of the box. "Stands on step 2." and "Stands on pull request 3 of 4." become the label; "You can take or leave" goes | Label: yes |
| `TestWorkOfAnotherLabel` | The label in the box | Yes |
| `work_test.go`, the case with a closed one below | The sentence of `boxOnClosed` | No |

### Slice 03c-3, the shared runtime

| Test or file | Exact change | Tried |
|---|---|---|
| The schema of the plan in `audit/schema/`, its copy in `docs/audit/schema/`, the draft in `internal/remediationplan/testdata/` | The optional fields of D-5. `order_unknown` comes already with 03c-1 | No |
| Records whose directories share a runtime | None of the samples after 03f, as far as 03f measured. If one changes, it is added here first | No |
| New record `internal/remediationplan/testdata/records/`, made up | Two directories, one file | No |

**What the trial did not have:** the peers, `order_unknown`, the two Composer actions, the new fields, and most new sentences. For the samples the peers
were compared by hand, with the releases of today and the planned ones: no two major upgrades name each other. The peers become part of what `facts_sha256` covers, so
that hash changes in new records. Tests that hold it as text were not found, but that is read and not tried.

**Not in the table on purpose:** `audit/cli` had one failing test, `TestPlanBytesChangeOnlyWithAlgorithm`. `agent` and `tools` had none.
09a was still being changed when this was written. Its new tests MUST be run against this table before the build starts.

## Files and size

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check |
|---|---|---|---:|---|---|
| 03c-1 | `planner-one-upgrade` | The last slice of 09a | 16, about 17 fixtures, 1 mirror | The owner's word on the table | Each major upgrade is alone, unless a fact links it |
| 03c-2 | `planner-stack-labels` | 03c-1 | 19, 8 fixtures | 03c-1, the mockups approved | Each box has one of two labels |
| 03c-3 | `planner-shared-runtime` | 03c-2 and 03f-2 | 14, 2 fixtures, 1 mirror | `stated_by` of 03f | One runtime request for two directories |

**03c-1 goes first:** the labels depend on what stands on what. The shared runtime stands better alone, because it needs 03f and joins projects, which nothing does today. The numbers are estimates, not a count of a trial diff.
All are under the limits of [PR slices](../../../standards/pr-slices.md).

| Slice | Files |
|---|---|
| 03c-1 | `internal/remediationplan/units.go`, `record.go`, `check.go`, `units_test.go` · `audit/internal/plansteps/plansteps.go`, `samples_test.go` · `audit/cli/plan_output.go`, which passes the peers on · `internal/planpage/groups.go`, `path.go`, four tests · the schema · [records](../../../../docs/audit/reference/records.md) |
| 03c-2 | `internal/planpage/words.go`, `path.go`, `rows.go`, `work.go`, `decide.go`, `page.html`, `work.css`, eight tests · the documents below |
| 03c-3 | `internal/remediationplan/build.go`, `check.go`, `record.go`, a new test · `plansteps.go` · `internal/planpage/path.go`, `groups.go`, `words.go`, tests · the schema · the documents below |

**Documents that the build brings up to date:**

| Document | What |
|---|---|
| [The guide of the plan](../../../../docs/audit/guides/remediation-plan.md) | What "independent" and "stacked" mean. Why stacking can be necessary: a release that runs only on the new runtime, one lockfile. How to merge a stack on a host that does not point the next one at the main branch. What to do when one in the middle is closed. Its parts on the path and on "Decision required" |
| [How Audit works](../../../../docs/audit/how-it-works.md#the-dependency-remediation-plan) | The table of the order: rows 4 to 7 become those of D-2. "A new runtime version that no step is known to need stands apart and is optional" goes. The two reasons get the third, the precaution. The shared runtime |
| [Standard of the page](../../../standards/remediation-plan-page.md#independent-or-stacked) | The sentences in [the next part](#the-standard-of-the-page) |
| [Implementation plan](implementation-plan.md), [index](index.md) | Three slices in place of one |

### The standard of the page

These sentences of "Independent or stacked" do not hold as written:

- "It can be merged or closed in any order": not for the tests, on which all stand, and a later one must still be brought up to date.
- "Its branch starts from the branch of N": also true of an independent one that stands on the tests.
- "each planned pull request MUST have one of these two labels": it needs a word for merged and closed ones. Here they keep the label of the plan.
- "The page MUST NOT call it independent", for a precaution: holds until the lower one is merged.

## Language-specific conditionals

**None.** Peers are read from one saved field, which is empty where an ecosystem has none. Ranges go through `RangeMatcher` of the ecosystem table, as today. A line is a field of the step. With the same facts,
another name of the language gives the same units.

## The five questions

1. **Pattern:** changes that can be decided alone should be delivered alone, and order comes only from need or from a shared base.
2. **Rule and cases:** D-1. juice-shop `.` (six apart), juice-shop `frontend` (two linked), a made plan with two that are not known.
3. **Every language:** yes. The planner owns it. `plansteps` reads the facts. No form needs reading by language.
4. **Simplest version:** each major step alone, without groups. It would split `ws` from `ethers`, and neither could be installed.
5. **How it fails:** a plan that cannot be placed is refused with `plan_not_placed` and the names of the steps. A missing link gives a request whose own tests fail. A missing fact is said on the page.

**A known limit.** Of 200,000 random plans 101,038 have a place today. With D-1 and D-2, 55 more get one and 38 lose it. All 38 are forks in which
an upgrade of the common part that waits for the runtime and one that does not are both needed by a third step. No sample has this.

## Acceptance

| # | Slice | Criterion | Evidence |
|---:|---|---|---|
| 1 | 03c-1 | Two major upgrades without a link have two units. With each fact of D-1 they have one | `units_test.go`, `plansteps` tests, one case for each fact |
| 2 | 03c-1 | An unknown peer stacks the later one on the earlier one and writes `order_unknown` | A made project |
| 3 | 03c-1 | A forced version or a runtime stands on a major upgrade only when it, or what waits for it, needs that one | A random test over made plans |
| 4 | 03c-1 | In random plans, two major steps of one unit are always linked by `needs` | The same test |
| 5 | 03c-1 | The units of the samples are those of [the table](#pull-requests-before-and-after) | `TestSamplePlans` |
| 6 | 03c-1 | The order of the page is always a valid order to merge: no box stands on a later one | A random test in `planpage` |
| 7 | 03c-1 | A runtime that nobody needs has a number and stands on the tests | `units_test.go`, `states_test.go` |
| 8 | 03c-1 | Records of algorithm 1 and 2 are read as before | The saved folders 1 and 2 |
| 9 | 03c-2 | Each box has exactly one label, and it agrees with `parent` | `TestWholePageIsRetold` |
| 10 | 03c-2 | Need, choice and precaution each give their own words | One made plan for each |
| 11 | 03c-2 | After the work, the three cases of D-4 give their words | `work_test.go` |
| 12 | 03c-2 | The page names no host and no tool, and explains "stacked" once | A test of the words |
| 13 | 03c-3 | Same file and target: one unit, a box in both directories, counted once | A made record with two directories |
| 14 | 03c-3 | Other file, or no file known: two units. Other target: two, stacked | The same |
| 15 | 03c-3 | No update stands on the runtime. Without the runtime only what waits for it falls | The same |
| 16 | 03c-3 | A record with a wrong `shared_with` or `parent_project` is refused | `check_test.go` |
| 17 | All | Another ecosystem name with equal facts gives equal units | A table test over the ecosystems |

## Order of work and stop conditions

1. The owner approves the table. Then the tests and files of 03c-1 change, then its code.
2. The coordinator shows the mockups with labels. After approval they are written with `-update`, and 03c-2 is built.
3. 03c-3 after 03f-2. First its table is measured again.

**Stop and ask when:**

- a test or saved output changes that is not in the table
- a sample gets another number of pull requests than the table says
- the precaution stacks a request in any sample
- a sample or a hand-written record gets `plan_not_placed`
- the second pass of D-5 needs more than one parent for a unit
- 03f saves no file for a runtime, or builds the split of D-7 before the labels exist

## For the owner

| # | Question | Recommendation |
|---:|---|---|
| 1 | May the tests and saved outputs of [the table](#existing-tests-and-saved-outputs-that-change) change? | Yes, slice by slice |
| 2 | A tree on one trunk, or one line of all? | The tree: a refused change then costs almost nothing |
| 3 | Is a request "Independent" when it stands only on the tests? | Yes, with one line at the head: merge pull request 1 first |
| 4 | capital gets 26 pull requests, 21 of them forced versions. Is that acceptable? | Yes for now. Fewer would mean forced versions together, which is another decision |
| 5 | `sanitize-html` and its types package get two pull requests. Is that acceptable? | Yes. No saved fact links them |
| 6 | May the trunk of a second directory wait for that of the first, when both need the shared runtime? | Yes. One branch has one base |
