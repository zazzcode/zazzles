# Audit remediation planner: results of step 0

[Initiative](../specifications/initiatives/audit-remediation-planner/index.md) ·
[Implementation plan](../specifications/initiatives/audit-remediation-planner/implementation-plan.md) · 2026-12-28 ·
Dependency Audit

This record holds what step 0 of the
[outline](../specifications/initiatives/audit-remediation-planner/series-outline.md) measured on
saved audit bundles: whether Option A and Option B of a remediation plan can be made from what a run saves, how often
the two differ, and what a page could state. No product code was written.

- **Reviewed in part.** One agent (model: Opus) measured. In review pass 1 of pull request #879 (2026-12-28) one
  independent reviewer (model: Opus), who had not measured, read the page.
  - **Derived again, and equal:** the *read* numbers of all seven plans (actions, covered, remaining, steps that leave
    their line, `refactor_required`, Option A read off) and the alternatives of `next`, with a script of its own; the
    derived against the evaluated Option A on the rows, from the saved outputs; the costs that the plan quotes.
  - **Replayed again, and equal byte for byte** (`remediation.json`, `dependencies.jsonl`): vuln-nextjs and juice-shop,
    each with today's code and with Option A. The scratch change was read.
  - **Not checked again:** "clears the most" and "A strict"; the replays of capital, both vuln-yarn, vuln-symfony and
    NodeGoat; the refused trials of Q5; the table of Q6.
  - **Review pass 2** (2026-12-28; a fresh reviewer, model: Opus) counted the forks again from the saved rows and found the
    same 0, 3 and 5 of 7 projects, and a [fourth count, 2 of 7](#forks-on-the-rows-with-nodegoat), that this page lacked. It
    ran `validate`, `report` and the replay on copies of the bundles of vuln-symfony and vuln-yarn-berry, and
    [corrected the consequence](#the-three-refused-bundles). It made no replay with Option A or "clears the most" again.
  - What review pass 1 found was corrected on the same day by a fixer (model: Opus). Where the text of the measuring
    agent was wrong or incomplete, the correction is marked "**Corrected in review pass 1**" or stands in the [added
    part](#added-when-this-page-was-written).
- **Marks.** *Read* is a field of a published sample. *Evaluated* comes from a replay with a changed copy of Audit.
  An assumption is named as one.
- **"I" is the agent that measured.** The sections from [In short](#in-short) to
  [How it was measured](#how-it-was-measured) are its text. Only paths, links and line breaks were changed.
  [Added when this page was written](#added-when-this-page-was-written) is by the planner of the series (model: Opus).
- **The scratch change of Audit is not tracked.** [What it changed](#the-scratch-change-of-audit) is below. The raw
  outputs, the scripts and the built program are in `<container>/_test-findings/audit-remediation-planner/step-0/`,
  beside the worktrees and outside Git. The changed source is not kept; `scripts/build.sh` makes it again.

[In short](#in-short) · [What was measured](#what-was-measured) · [The projects](#the-projects) ·
[The second layer](#the-second-layer-audits-digest) ·
[Q1 both options](#q1-can-both-options-be-produced-without-a-new-search-and-without-the-network) ·
[Q2 leaving a line](#q2-which-field-says-that-a-step-leaves-its-line) ·
[Q3 dependent steps](#q3-can-the-data-tell-which-steps-depend-on-which) · [Q4 Python](#q4-python) · [Q5 PHP](#q5-php) ·
[Units](#units-and-several-projects) · [The runtime](#the-runtime) · [Q6 the page](#q6-what-a-page-at-stage-1-can-state) ·
[Q7 the specifications](#q7-what-this-means-for-the-first-two-specifications) ·
[Q8 age of the samples](#q8-are-the-samples-older-than-the-code) · [Not shown](#what-this-does-not-show) ·
[How](#how-it-was-measured) · [Added](#added-when-this-page-was-written)

## In short

- **Q1.** From the **published sample** alone: no. Option A can be read off it here, but not proven. Option B by
  "clears the most" cannot be read off it.
  From a **full bundle** (with `raw/`): yes in part, offline. But it takes a **new evaluation**: today's code never
  makes a second plan.
- **Offline is not complete.** Today's own replay already lacks 16 packages in juice-shop and 23 in capital, and marks what
  depends on them as unknown. Option A asks for none more. "Clears the most" asks for one more in juice-shop and one in
  vuln-nextjs. (**Corrected in review pass 1:** the first sentence was missing.)
- **Forks: 1 of 7 projects** (`vuln-nextjs`) writes two versions into one value, and only if Option B "clears the
  most". With "the nearest line" it is **0 of 7**.
  By the proposal's table (something only in A, something only in B) `capital/frontend` is a second one. The two tests
  disagree.
- **"The plan" has two layers.** `candidates[].plan` covers 24 of 94 copies in `capital/frontend`; Audit's digest
  plans 90. All counts above are for the first layer.
- **Q2.** Neither field alone. Rule: `change_size` is `major`, or `minor` when the current major number is 0.
  `refactor_required` misses 4 of the 12 actions that leave their line.
- **Specification 02 needs a new evaluation in Audit.** By the outline that goes to the owner.

## What was measured

Two sources, kept apart in every table:

- **Read:** a field of the published sample under `docs/samples/dependency-audit/`.
- **Evaluated:** a replay of the full bundle behind the sample, with a changed scratch copy of Audit and the network
  blocked. The full bundles are on this machine
  in `<container>/_test-findings/audit20-fresh/runs/`; their `remediation.json` and `findings.json` are byte for byte
  the published ones. They stand in for the "new run" that the outline asks for.
  **No new live run was made.**

| Name | Meaning here |
|---|---|
| A | No declared value, forced version or parent moves outside its line. A child that its parent's range moves may cross. Built as: keep today's recommendation when its own target is in line, else search again inside the line |
| A strict | No location at all crosses, children included |
| B nearest | Today's plan, from unchanged code |
| B most | For each declared dependency the release that clears the most copies; the nearest line on a tie. A refused release (`introduces_affected`, `advisory_scope_partial`) is never taken |

**Assumptions of mine:** the reading of "A" against "A strict", and "clears the most" applied to each dependency and
not to the whole plan. The definitions do not decide either.

## The projects

Plan layer: `candidates[].plan`. "Steps" leave out the runtime action. "Covered" is `plan.covered`. All columns are
*evaluated* with today's code (evaluator 14).

| Project | Ecosystem | Affected | A: steps, covered | B nearest | B most | Shape, A and B nearest | Shape, A and B most |
|---|---|---:|---|---|---|---|---|
| juice-shop `.` | npm | 58 copies | 29, 29 | 34, 33 | 35, 35 | One stack, migration on top | One stack, migration on top |
| juice-shop `frontend` | npm | 11 copies | 4, 4 | 6, 5 | 6, 5 | One stack, migration on top | One stack, migration on top |
| vuln-nextjs | pnpm | 10 copies | 4, 4 | 8, 7 | 10, 8 | One stack, migration on top | **Fork** |
| capital `frontend` | Yarn | 94 copies | 24, 24 | 24, 24 | 24, 32 | One stack | **Fork by the table, not by the value** |
| vuln-symfony | PHP | 29 packages | 22, 22 | 22, 22 | 22, 22 | One stack | One stack |
| vuln-yarn-berry | Yarn | 7 copies | 6, 5 | 6, 5 | 6, 5 | One stack | One stack |
| vuln-yarn-classic | Yarn | 6 copies | 5, 4 | 5, 4 | 5, 4 | One stack | One stack |
| capital `.`, ThreatByte, Damn-Vulnerable-GraphQL-Application, python-lockfiles (5) | Python | — | — | — | — | No ordered plan | No ordered plan |

Two more full bundles on this machine, not in the outline's list: NodeGoat (npm, 182 copies: A 32, B nearest 46, B
most 48) is a migration on top both ways.
A second Symfony run (20 of 29) is one stack.

**Places.** `common`, only A, only B, counted in steps:

| Project | A and B nearest | A and B most |
|---|---|---|
| juice-shop `.` | 29, 0, 5 | 29, 0, 6 |
| juice-shop `frontend` | 4, 0, 2 | 4, 0, 2 |
| vuln-nextjs | 4, 0, 4 | 2, 2, 8 |
| capital `frontend` | 24, 0, 0 | 22, 2, 2 |
| vuln-symfony | 22, 0, 0 | 22, 0, 0 |
| vuln-yarn-berry / classic | 6, 0, 0 / 5, 0, 0 | the same |

The common steps were also evaluated alone. In every project all copies that they clear are also cleared in A and in B.
Against B most they clear 29, 4, 2, 22, 22, 5 and 4. This was a check of whole recommendations, not of each single step.

**"The same edits" is not enough for a common step.** `sharp` 0.33.5 → 0.35.5 is in A and in B most with the same
text, but it exists only through
`next`, whose target differs. So it stands in each option. `shape.txt` compares text only and prints 3, 1, 7 for
vuln-nextjs; the table above corrects it.

### The declared values that differ (evaluated)

| Project | Value | Today | A | B nearest | B most |
|---|---|---|---|---|---|
| vuln-nextjs | `next` in `targets/react2shell/package.json` | 15.0.4 | **15.5.31** | 15.5.31 | **16.4.6** |
| vuln-nextjs | `next` in `package.json` | 13.4.19 | no step | 15.5.31 | 16.4.6 |
| vuln-nextjs | `mongodb-memory-server` | 11.4.0 | no step | 12.0.0 | 12.0.0 |
| capital `frontend` | `cypress` | 7.7.0 | stays; `tmp` 0.2.7 beneath it | the same | 16.6.0 |
| capital `frontend` | `superagent` | 7.1.2 | stays; `cookiejar` 2.1.4 beneath it | the same | 10.4.2 |
| juice-shop `.` | `express-jwt` | 0.1.3 | no step | 6.1.2 | 7.7.8 |
| juice-shop `.` | `sanitize-html`, `file-type`, `jsonwebtoken`, `pdfkit` | 1.4.2, 16.5.4, 0.4.0, 0.11.0 | no step | 2.19.0, 21.3.4, 9.0.0, 0.18.0 | the same |
| juice-shop `frontend` | `ethers` | 5.8.0 | no step | 6.18.0 | 6.18.0 |

- The sample itself says the `full_coverage` targets 16.4.6, 16.6.0, 10.4.2 and 7.7.8 (*read*). That they work
  together in one plan is *evaluated*.
- `next` is declared twice in one project. A place belongs to a declared value, not to a package name.

### What is saved, by example (read)

| Sample | Rows of `plan.actions` |
|---|---|
| juice-shop `.`: 35 actions, 34 covered, 24 remaining | `direct-upgrade sanitize-html 1.4.2 → 2.19.0`, `major`, `refactor_required`, `basis: runtime`, `prerequisite: runtime-upgrade` · `parent-upgrade pdfkit 0.11.0 → 0.18.0`, `major` |
| juice-shop `frontend`: 7, 5, 6 | `parent-upgrade ethers 5.8.0 → 6.18.0`, `major` · `child-refresh ws 8.18.0 → 8.23.1`, `minor` |
| vuln-nextjs: 8, 7, 3 | `child-refresh sharp 0.33.5 → 0.35.5`, `major`, **not** `refactor_required` · `intermediate-refresh mongodb-memory-server-core 11.4.0 → 12.0.0`, the same |
| capital `frontend`: 25, 24, 70 | `child-refresh tmp 0.2.1 → 0.2.7`, `prerequisite_reason: current_runtime_unknown` |
| vuln-symfony: 23, 22, 7 | `child-refresh symfony/polyfill-intl-idn v1.32.0 → v1.38.1`, `prerequisite_reason: release_requirement_unknown` |

An action does not say what it clears. It names its `recommendations`, and each of those has `covered`.
Alternatives save a target, a size and a **count** of copies, not which copies and not which other steps come with it.
So does `evaluated`.

### The other bundles

| Bundle | Adds |
|---|---|
| vuln-yarn-berry, vuln-yarn-classic | A patch of a parent (`cookie-parser` 1.4.6 → 1.4.7) that moves a child across a line (`cookie` 0.4.1 → 0.7.2). It decides between "A" and "A strict" |
| candidate-recommendations | Nothing. Made-up packages, evaluator 10, no step across a line |
| fresh-2026-12-11 | Nothing. No `candidates` in any `remediation.json` |

## The second layer: Audit's digest

`dependencies.jsonl` also turns the next steps of copies that stay open into rows: overrides, and parents moved across
a line. The published samples do not hold this file or `digest.md`; the saved next steps are in
`plan.remaining[].next_steps`.

| Project (copies) | `plan.covered`, B nearest | Rows clear: A | B nearest | B most |
|---|---:|---:|---:|---:|
| juice-shop `.` (58) | 33 | 36 | 51 | 53 |
| juice-shop `frontend` (11) | 5 | 9 | 10 | 10 |
| vuln-nextjs (10) | 7 | 7 | 10 | **9** |
| capital `frontend` (94) | 24 | 71 | 90 | 91 |
| vuln-yarn-berry (7) / classic (6) | 5 / 4 | 7 / 6 | 7 / 6 | 7 / 6 |
| vuln-symfony | 22 | no rows for PHP | no rows | no rows |

- **The shapes change on this layer.** capital `frontend` gets a migration on top even with B nearest: `cypress`
  13.0.0 and `start-server-and-test` 2.0.3 are rows, not plan actions.
  By the table's test, 2 of 6 projects are a fork with B nearest and 4 of 6 with B most. By the same value written
  differently: 1 and 2. (**Corrected in review pass 1:** NodeGoat is left out here. With it, it is 3 of 7 and 5 of 7,
  [below](#forks-on-the-rows-with-nodegoat).)
- One of those is trivial: `ws` 8.18.0 is forced to 8.23.4 in A and refreshed to 8.23.1 in B (juice-shop `frontend`).
- A holds forced versions that B does not need. In vuln-nextjs, A forces `postcss` and `mongodb`, which B moves
  through their parents.
- **"Clears the most" can clear less.** In vuln-nextjs, B most clears 9 by rows and B nearest 10. `zod` 3.21.4 becomes
  `requires_resolution`: not known, not proven open.

## Q1. Can both options be produced without a new search and without the network?

**From a published sample**

| Part | Answer |
|---|---|
| B nearest | Yes. It is the saved plan |
| A: steps | Read off by leaving out each recommendation whose own action leaves its line. Equal to the evaluated A in 7 of 7 projects, action for action |
| A: count | The union of `covered` of the recommendations that stay. Equal in 6 of 7. vuln-symfony gives 21, not 22: one copy is covered only through `plan.reconciled` |
| A: certain? | **No.** 7 of 7 is an observation. The new search inside the line found nothing extra here. In another project it can find a smaller step |
| B most: targets | Yes, from `full_coverage` |
| B most: count | **No.** Counted from the sample 35, 5, 9, 30; evaluated 35, 5, 8, 32 (juice-shop `.` and `frontend`, vuln-nextjs, capital) |
| B most: side steps | **No.** The two `postcss` refreshes of vuln-nextjs are in no saved row |
| What the common steps clear | Only as a union of `covered`. Not a saved number |

**From a full bundle:** `ingest --raw … --reevaluate` runs the search again from `raw/remediation-inputs.json.gz`,
with no request.
It is a new search over saved data. The product has no option for a bound or a preference; I changed a scratch copy.

| Bundle | Packages missing for today's own replay | Extra for A | Extra for B most |
|---|---:|---:|---|
| juice-shop | 16 | 0 | 1: `undici-types` |
| vuln-nextjs | 0 | 0 | 1: `nanoid` |
| capital | 23 | 0 | 0 |
| vuln-symfony, both vuln-yarn | 0 | 0 | 0 |

- A missing package is answered `metadata_limit`, and the plan marks what depends on it as unknown. I saw it leave
  copies open. I did not check that it can never clear one wrongly.
- `nanoid` may be why `zod` is unknown in vuln-nextjs. **I could not tell.**
- "A strict" asked for 16 more in capital.
- Three bundles (vuln-symfony, both vuln-yarn) are **refused** by today's unchanged code: "enrichment replay evidence
  does not match". The difference is one advisory title or link ([traced below](#the-three-refused-bundles)).
  I switched that check off in the scratch copy for them.

## Q2. Which field says that a step leaves its line?

Read from the samples: 105 package actions in 7 plans.

| | `refactor_required` | not |
|---|---:|---:|
| Leaves its line by the rule below | 8 | **4** |
| Stays | 0 | 93 |

The four: `sharp` 0.33.5 → 0.35.5, `mongodb-memory-server-core` 11.4.0 → 12.0.0, and `cookie` 0.4.1 → 0.7.2 in both
vuln-yarn samples. All are children. The field is set only for a declared dependency, by design.

**Proposed rule, for every ecosystem:** an action leaves its line when `change_size` is `major`, or `minor` while the
major number of `current` is 0. `unknown` means "not stated". The step's place then follows the action on the
**declared value**; a child that crosses is shown as a warning and does not move the step.

What it gets wrong or leaves open:

- **`change_size` has two meanings below 1.0.** For npm, 0.33 → 0.35 is `major`. For Python, `fastapi` 0.79.0 →
  0.109.1 is `minor`; Composer's function also compares number by number. The second half of the rule repairs that. No
  PHP plan here has such a step, so for PHP it is not tested.
- **Composer's fourth number** gives `revision`. Audit's own `compatible` treats that as leaving the line, and
  `refactorChange` as staying. No sample has one.
- **Below 0.1** the rule calls 0.0.6 → 0.0.7 in line, although a caret range does not admit it.
- **Python** has a `change_size` too, but Audit says itself that it means nothing there (`versioning_not_semantic`, in
  the digest code). The rule needs "this ecosystem states a line" as a fact beside the version.
- **The package manager can go further than the target.** `resolves_to` differs from `target` (`sharp`: 0.35.6). In no
  sample does that cross a line that the target does not.
- **The runtime step** writes Node.js 22 → 26 or PHP 8.1 → 8.6 and has no `change_size`. The definition of Option A
  does not say whether it counts.

**The definition does not decide the child case.** "No step writes a version outside the line": read strictly, A loses
the patch of `cookie-parser`, and `cookie` stays open. vuln-nextjs then loses `sharp`, and its `next` goes to 15.5.29
instead of 15.5.31. `shape.txt` prints that as a fork with B nearest; both are in line, so it is the trap named under
Q7 and no real choice. I recommend the declared-value reading; it needs a decision.

## Q3. Can the data tell which steps depend on which?

**Mostly.** Two links are saved:

1. **`actions[].recommendations`.** Actions with one shared recommendation were worked out together. An action leaves
   the plan when every recommendation that it names leaves. This gave the right A in 7 of 7.
2. **`actions[].selectors[].from`** names the parent. `mongodb-memory-server-core` 12.0.0 is asked for by
   `mongodb-memory-server`, and `mongodb` 7.9.0 by `mongodb-memory-server-core`.

- The second link alone is not enough. `ws` 8.23.1 in juice-shop `frontend` exists only through `ethers`, and its
  action has no `selectors`.
- It also shows links that are not needed: `brace-expansion` names `minimatch` in capital.
- The first link is coarse: it does not say whether the child could move alone.

## Q4. Python

- **No published Python project has a plan.** Three applications and the five test projects of python-lockfiles: 0
  recommendations and 0 plans. One made-up project in candidate-recommendations has a recommendation and no plan
  either. What exists is `candidates[].groups`: 2 for capital, 3 for ThreatByte, 12 for
  Damn-Vulnerable-GraphQL-Application, none for the five of python-lockfiles.
- A group is one pinned package with a published fix, such as `flask` 2.2.5 → 3.1.3. It has no order and no link to
  other groups.
- **The one ordered plan is made up** (`audit/testdata/agent-intake/python-eol-plan`): a runtime step, `zz-easy`
  1.0.1, and two steps that wait for the runtime (`basis: projected`). `zz-tool` goes 1.0.0 → 3.0.0 as a
  `range-refresh` with `major` and no `refactor_required`.
- The digest says for Python: "This report has no step-by-step plan for Python."
- `versioning_not_semantic` is **not in any sample**. It is a hint in the digest's code. `remediation.json` still
  gives a `change_size`, once `unknown` (`gevent`).

## Q5. PHP

- The same reading works. A, B nearest and B most are the same plan: 22 steps, 22 of 29 packages, none across a line.
- **No alternative crosses a line.** The sample has `minimum` and `within_line` only, and no `full_coverage`.
- Later lines were tried and refused. Most trials were held by `flex_require_excludes` (320), `range_excludes` (176)
  and `conflicting_dependency` (56). Only `doctrine-migrations-bundle` 4.0.x was possible, with no gain (6 against 6).
- Composer Flex pins the Symfony line in this project, so it cannot show a fork. **One project does not show that PHP
  has none.**
- 7 packages stay open: 5 by a Composer conflict, 1 by `runtime_unbound:composer-runtime-api`, 1 by a route that was
  not verified.
- There are no digest rows, so the second layer does not exist for PHP.

## Units, and several projects

- npm, pnpm, Yarn: affected copies. PHP: `plan.covered` holds one location for each package, so it counts packages.
  `projects[].copies` is empty for PHP and Python.
- **Plans of one repository are not related in the data.** juice-shop has two plans, each with its own
  `runtime-upgrade` for the same Node.js. capital has one Yarn plan and one Python project without a plan. Nothing
  saved says that the two runtime steps are one change.
- vuln-nextjs is one project with two workspace members, and one plan.

## The runtime

| Project | Project row in `findings.runtimes.summary` | Runtime step | Steps that wait | Where the unit stands |
|---|---|---|---|---|
| juice-shop `.` | Node.js 22, floor, `ending` | → 26.x | 1: `sanitize-html` | Below B only. No step of A waits |
| juice-shop `frontend` | the same | → 26.x | 0 | Beside the plan; nothing needs it |
| vuln-nextjs | 24, floor, `supported` | none | 0 | — |
| capital `frontend` | `unknown`, `no_declaration` | → 26.x | 15 of 24, `current_runtime_unknown` | Below the common steps, only because the runtime is not declared |
| vuln-symfony | PHP 8.1, floor, `eol` | → 8.6.x | 1: `polyfill-intl-idn`, `release_requirement_unknown` | Below that step, or open |
| both vuln-yarn | 24, floor, `supported` | none | 0 | — |

- For capital the file `frontend/dockerfile` states Node.js 18, `eol`, in another row of the same table. The plan does
  not use it.
- In juice-shop, capital and vuln-symfony the plan was worked out on the **target** runtime. Whether A holds on
  today's runtime is stated for each step only by a missing `prerequisite`.

## Q6. What a page at stage 1 can state

"Yes" means that the sample holds it. Rows of `java-requirements.md`:

| Row | npm, pnpm, Yarn | PHP | Python |
|---:|---|---|---|
| 9 · what each part clears | B nearest: yes. A and common: derivable, not certain. B most: **not known** | The same; all are equal here | **Not known** |
| 10 · age | The minimum: yes (`release_age`: 1,440 minutes, 4,320 in vuln-yarn-berry). A release held as too new: yes, in juice-shop. The age of each target: **not in the sample**; the raw inputs hold npm publish times, by the guide | **Not known**: no minimum | **Not known** |
| 11 · another version than asked | `unmet_peers` exists; no plan action of a sample has one | Conflicts: yes, 5 packages | **Not known** |
| 12 · new advisories | Only that a release was refused: `introduces_affected` for `nyc` 18.0.0, `@wagmi/core` 0.8.19, `start-server-and-test` 1.15.4. **Which advisories: not saved** | **Not known** | **Not known** |
| 13 · A leads to B | **Not checked** | Nothing to check here | — |
| 14 · what was checked | Yes, in fixed words: judged on one combined graph, nothing installed | Yes | "No plan was made" |
| 15 · size in the code | "Not known". Usage counts exist in the full bundle only | **Not known** | **Not known** |
| 16 · links | Registry address by rule: yes. Runtime schedule source: its identifier and digest. Publisher pages: not checked | The same | The same |

Known-exploited marks are in `findings.json` for all of them.

## Q7. What this means for the first two specifications

**01, the record and the order**

- **Can rest on:** the saved actions, their recommendations, `covered`, the rule of Q2, `prerequisite`, and the links
  of Q3. That gives a place to every step of the saved plan, with "B nearest".
- **Must add:** a place for each declared value, not for each package name; the runtime of two projects as one change
  or two; the unit.
- **Must mark open:** the count of any part of the plan, a step alone, a step that waits only because the runtime is
  unknown, and everything for Python.
- **Must decide first:**
  1. Which layer is "the plan": `candidates[].plan` or the digest's rows. The rows hold most of the repair for
     capital. PHP has none.
  2. The child case and the runtime case of Option A.
  3. What makes a fork: the table's test or "one value, two versions". capital `frontend` is a fork by the first only.
     There, merging A does not exclude B.

**02, two plans**

- **It needs a new evaluation in Audit** for a proven A, for every B most, and for each part's count. So it goes to
  the owner.
- With "B nearest" the need is smaller: B exists, and only A and the common part are evaluated. With "clears the most"
  both are new.
- **Where in the code** (`audit/internal/facts/`):
  - `recommendations.go`: `chooseOnce` (the loop over releases, and the rule that prefers the own line) and `recommend`;
  - `projection_trial.go`: `releaseLines` and `selectProjection`;
  - `recommendation_next_steps.go` and `recommendation_after.go`: steps for parents, edits and overrides;
  - `recommendation_consolidate.go`: `consolidatePlan`, to judge a chosen part of the recommendations;
  - `candidates.go`, where the one plan is made and would become more.
- My experiment is one new file and about ten changed places. It is a probe, not a design.
- **A trap that it found.** A bound alone gave `next` 15.0.4 → 15.5.29 where today's plan gives 15.5.31. When no later
  line exists and coverage is partial, today's code keeps the first release and not the highest of the line, which the
  guide promises. That would make a false fork. Take today's recommendation first, and search again only when it
  leaves the line.
- A live run would have to fetch the few extra packages, or the plan marks them unknown.
- Every replayed bundle would need a new evaluator version, or the second plan would be missing in old bundles.

## Q8. Are the samples older than the code?

Yes: evaluator 13, today's is 14.

| Sample | Same actions | Same covered copies |
|---|---|---|
| juice-shop `.` | Yes, 35 | **No: 34 in the sample, 33 today.** `jsonwebtoken` 0.4.0 comes back (`selected_again`), so its step across a line clears nothing |
| All six others | Yes | Yes |

- New fields: `plan.unconfirmed` (3 entries in juice-shop `.`, 1 in `frontend`), `undated_dependencies` on next steps,
  `release_age.new_packages_unchecked`. No field was removed.
- A record made from the samples would miss `unconfirmed`, so it would state counts as sure that are not. Make fresh
  fixtures for specification 01.
- python-lockfiles and candidate-recommendations are from evaluator 10.

## What this does not show

- Whether anything installs, builds or passes a test. All counts are Audit's forecast.
- How often a fork is met in general. Seven projects, most of them built to be vulnerable.
- Whether a live run today gives the same plan. Registries and advisories change.
- A complete Option B. Each dependency was improved on its own; no search over the whole plan was made.
- Whether A leads to B. No plan was made on top of A.
- Whether "clears the most" is better where counts are unknown (`zod`).
- Any PHP project that is free to change its line, and any real Python plan.
- Anything about Java.

## How it was measured

- **Checkout:** `audit-remediation-planner`, code at `7029efe24`. The branch moved to `5a26543a7` during the work;
  only documents of the initiative, the proposal and the index changed. The checkout was only read.
- **No network:** every replay ran under `sandbox-exec` with `deny network*`.
- **Scratch copy:** `git archive` into the step-0 folder, changed by `scripts/patch.py`. With no mode set, the changed
  program gives the same `remediation.json` as the unchanged one for juice-shop, vuln-nextjs and capital.
- **Repeated:** the scratch copy was deleted and built again once; `shape.txt` came out equal.

| Script (in `scripts/`) | Output | Gives |
|---|---|---|
| `build.sh`, `run-modes.sh`, `patch.py`, `env.sh` | `out/today`, `out/Ad`, `out/As`, `out/Bmost` | The replays. Run `zsh scripts/build.sh` |
| `shape.py`, `shape-extra.py` | `shape.txt`, `shape-detail.txt`, `shape-extra.txt` | Places, shapes, both layers |
| `common.py` | `common.txt`, `out/common-*` | The common steps alone |
| `lines.py` | `lines.txt` | Q2 and Q3, from the samples |
| `q.py` | `q.txt` | A and B read off the sample against evaluated; fields for Q6 |
| `cmp.py`, `fields.py` | `fields.txt` | Q8 |
| `missing.py` | `missing.txt` | Packages that the saved inputs lack |
| `bundles.py` | `bundles.txt` | The full bundles on this machine |
| `places.py`, and its first form `derive.py` | Printed only | The tables [read off the rows](#option-a-read-off-the-digests-rows) and [forced versions](#how-much-of-the-rows-is-a-forced-version) |

`Ad` is A, `As` is A strict, `today` is B nearest. The two extra bundles were replayed by hand from
the scratch folder of another worktree, which is not kept as evidence; `build.sh` does not repeat them. Their outputs
are
in `out/`.

### The scratch change of Audit

`scripts/patch.py` adds one file, `step0.go`, to `audit/internal/facts/` and changes about ten places. An environment
variable selects the mode:

- `Ad` and `As`: the loops over releases of a controller, a parent and a grandparent skip a release outside the line.
  Today's recommendation is kept when its own target is in line. `As` also holds children inside their line.
- `Bmost`: the rule that prefers the nearer line is switched off, and the release that covers the most copies is taken.
- A list of recommendation IDs limits the plan to these, to judge the common steps alone.
- A switch turns off the check that refuses a bundle whose replayed findings differ. It was used for three bundles.

It is a probe. The series does not start from it.

## Added when this page was written

**By the planner of the series, 2026-12-28 (model: Opus).** Nothing above was changed because of it. Review pass 1 derived
the first two tables of this part again and found them equal; the corrections that it asked for are marked.

### The read numbers, derived again

From the published samples alone, with a script written for this check and without the scripts of step 0. Two projects
were asked for. All seven were done, because the same script reads them.

| Project | Actions, covered, remaining | Package actions | Leave their line, by the rule of Q2 | `refactor_required` | A read off: steps, union of `covered` |
|---|---|---:|---:|---:|---|
| juice-shop `.` | 35, 34, 24 | 34 | 5 | 5 | 29, 29 |
| juice-shop `frontend` | 7, 5, 6 | 6 | 1 | 1 | 4, 4 |
| vuln-nextjs | 8, 7, 3 | 8 | 4 | 2 | 4, 4 |
| capital `frontend` | 25, 24, 70 | 24 | 0 | 0 | 24, 24 |
| vuln-symfony | 23, 22, 7 | 22 | 0 | 0 | 22, 21 |
| vuln-yarn-berry | 6, 5, 2 | 6 | 1 | 0 | 6, 5 |
| vuln-yarn-classic | 5, 4, 2 | 5 | 1 | 0 | 5, 4 |
| **Together** | | **105** | **12** | **8** | |

**Every number matches the text above:** 105 package actions, 8 of 12 that leave their line are marked, and the four
that are not marked are the ones it names. The alternatives of `next`, `cypress` and `superagent` match too. One detail
is not in the text: both steps for `next` list a second `full_coverage` release, 16.5.3, which also covers 3 copies.

The *evaluated* numbers were not measured again. The row counts of the second layer were added up again from the saved
`out/today` and `out/Ad`, and match.

### Option A read off the digest's rows

The text above says that Option A read off the saved plan equals the evaluated one in 7 of 7 projects. That holds for
the first layer, `candidates[].plan`. For the second layer it did not make the comparison. Here it is, from the saved
`out/today` and `out/Ad`: the copies credited to today's rows, without each row and each forced version that leaves its
line, and without each refresh that belongs to the same recommendation as a declared step that leaves it.

| Project | Today's rows clear | Read off without the steps that leave their line | Evaluated A |
|---|---:|---:|---:|
| juice-shop `.` | 51 | 36 | 36 |
| juice-shop `frontend` | 10 | **8** | **9** |
| vuln-nextjs | 10 | **6** | **7** |
| capital `frontend` | 90 | 71 | 71 |
| vuln-yarn-berry, vuln-yarn-classic | 7, 6 | 7, 6 | 7, 6 |
| NodeGoat | 110 | **52** | **68** |

So on this layer the reading gives fewer copies in 3 of 7 projects. The evaluated A holds steps there that today's plan
does not have. In vuln-nextjs it forces `mongodb` 7.10.1, where today's plan raises `mongodb-memory-server` across a
line. In juice-shop `frontend` it forces `ws` 8.23.4, where today's plan gets `ws` 8.23.1 through `ethers`. An equal
count does not show equal steps; only the counts were compared here.

### Forks on the rows, with NodeGoat

**Corrected in review pass 1.** Seven projects have rows. By the table's test, with Option B as today's plan, three are a
fork: vuln-nextjs, juice-shop `frontend` and NodeGoat. **In all three, every step that only Option A has is a forced
version.** With "clears the most" it is five: juice-shop `.` and capital `frontend` too. From `shape.txt` and
`shape-extra.txt`. When forced versions do not count, no project is a fork while Option B is today's plan.

**Added in review pass 2.** With "clears the most" two projects are a fork also when forced versions do not count:
vuln-nextjs (`next` 15.0.4 to 15.5.31 in A, to 16.4.6 in B) and capital `frontend` (in A the four refreshes of `tmp`,
`cookiejar`, `form-data` and `qs`; in B `cypress` 16.6.0, `superagent` 10.4.2 and `start-server-and-test` 2.0.3). Only the
first writes two versions into one value.

| Option B | Forks, forced versions counted | Forks, ordinary steps only |
|---|---:|---:|
| Today's plan | 3 of 7 | 0 of 7 |
| "Clears the most" | 5 of 7 | 2 of 7 |

`forks.py` in `<container>/_test-findings/audit-lane-reviews/planner-plan/pass2/scripts-plan/` prints this table's numbers
and the steps from the saved `out/today`, `out/Ad` and `out/Bmost`.

### How much of the rows is a forced version

The override set holds versions that Audit forces over what the parents ask for. Copies credited to today's rows:

| Project | Removal | Ordinary, in line | Ordinary, across a line | Forced, in line | Forced, across a line |
|---|---:|---:|---:|---:|---:|
| juice-shop `.` | 0 | 33 | 5 | 3 | 10 |
| juice-shop `frontend` | 0 | 5 | 1 | 3 | 1 |
| vuln-nextjs | 0 | 4 | 3 | 2 | 1 |
| capital `frontend` | 0 | 62 | 3 | 9 | 16 |
| vuln-yarn-berry | 1 | 5 | 0 | 1 | 0 |
| vuln-yarn-classic | 1 | 4 | 0 | 1 | 0 |
| NodeGoat | 3 | 40 | 16 | 9 | 42 |

A refresh counts as "across" when it belongs to the same recommendation as a declared step that crosses. The credit
holds in Audit's own order of the rows only. It is not what a part clears when it stands alone.

### The three refused bundles

The unchanged code at `5a26543a7` was run once more on the six full bundles, with `ingest --raw … --reevaluate` and
the network blocked. It replayed juice-shop, vuln-nextjs and capital, and refused vuln-symfony, vuln-yarn-berry and
vuln-yarn-classic with "enrichment replay evidence does not match the tool evidence" (exit 3). **The refusal is
confirmed.**

**The cause, traced in review pass 1.** No file was damaged. Each time a reader of Audit was repaired after the bundle was
made, so today's reading of the same raw file differs in one text from the saved one. Compared:
`out/skip/*.want.json` (today's reading) with `*.got.json` (saved).

| Bundle | The one difference | Cause |
|---|---|---|
| vuln-symfony | One advisory title. Saved: "`join`[local path]…"; today: "`join`/`replace` …" | Commit `18f2d1de3` changed one regular expression, `filePathToken` in `audit/internal/model/clean.go`. The bundle was made by build `255e5e5`, before it. **Proven:** with that one line put back and the check active, the bundle replays |
| vuln-yarn-berry, vuln-yarn-classic | The saved advisory of `path-to-regexp` (GHSA-37ch-88jc-xwx2) has no `url`; today's reading gives one | **Not traced to a commit.** The line above does not repair them |

So a new run is enough for a fixture. An old bundle of a user stays refused by a replay; `audit report` still reads it.
(**Corrected in review pass 2:** `audit query validate` and `audit report` accept the bundles of vuln-symfony and
vuln-yarn-berry with exit 0. Only `ingest --raw --reevaluate` refuses them, with exit 3.)

### What is saved, and what is not

**Corrected in review pass 1;** this page said that the two scripts were not saved.

- The tables "Option A read off the digest's rows" and "How much of the rows is a forced version" come from
  `scripts/places.py`, a second form of `scripts/derive.py`.
- The script of "The read numbers, derived again" is **not saved**. The reviewer wrote its own, `rederive.py`, in
  `<container>/_test-findings/audit-lane-reviews/planner-plan/pass1/scripts-plan/`, beside `rows.py` and `replay.sh`.
- The replays of "The three refused bundles" at `5a26543a7` are not saved. The refusal can be seen again with the command above.
