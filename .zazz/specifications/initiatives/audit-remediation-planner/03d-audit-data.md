# Audit remediation planner 03d — The facts that the page is missing

**Worktree / branch:** `audit-remediation-planner` · two branches, see [the slices](#the-slices) · **Base:** the branch before
each in the [implementation plan](implementation-plan.md)
**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted:** 2026-12-29 (model: Claude Opus 5.6) · **State:** both slices are built and reviewed (Claude Opus 5.6). The owner
allowed [five more test files](#more-test-files-that-changed). The owner gave the go for the work on 2026-12-29, and on the same
day the word for [the nine saved files that change](#existing-tests-and-saved-outputs-that-change). **Order:** 03d-2 was built
first, because it touches neither the page nor the number of the record (lead, 2026-12-29)
**Belongs to:** the [improvements of Audit's data](implementation-plan.md#the-data-that-the-page-is-missing)

## Capability

A reader of `remediation-plan.html` sees five facts that Audit knows, or could save, and does not pass on today:

1. which library asks for the old version of a forced package, and what it asks for;
2. for pinned Python packages, the package without a complete fix, by name;
3. for pinned Python packages, what must move together with a fix;
4. that a package has no release with a fix, also when the plan changes its route;
5. whether today's runtime is enough for each update and each forced version.

Where a fact is not known, the record says why, and the page says no more than the record.

## Scope

| In | Not in |
|---|---|
| The record of the plan: new optional fields in `beside`, its schema, its number | The rules that place and order the steps ([01](01-plan-record-and-order.md)) |
| The adapter `audit/internal/plansteps` | The evaluator of recommendations. Its version stays 14 |
| One new optional field in the `package` rows of `dependencies.jsonl` | `remediation.json`, `findings.json`, `digest.md`, `report.html` |
| The page, its catalog of words, the user guide and the reference of the records | An ordered plan for pinned Python packages ([D-4](#d-4--no-ordered-plan-for-pinned-python-packages)) |
| | Maven and Gradle code. What Phase 1 fixes by itself ([slice 07](implementation-plan.md#the-specifications)). Which run it is ([03e](03e-audit-run-identity.md)) |

Nothing here calls a model, needs an account or costs money.

## What the saved data had before

Measured on 2026-12-29 on the saved runs of nine sample applications (evaluator 14, `algorithm` 2), and with a throwaway build of
D-1, D-2, D-5 and D-6 on the same runs.

| Fact | Measured |
|---|---|
| 1 | 39 forced versions in 6 projects: 20 in capital `frontend`, 11 in juice-shop, 4 in juice-shop `frontend`, 2 in vuln-nextjs, 1 in each of the two Yarn samples. **For 39 of 39 the library and its range are saved** in the selectors of the next step. `dependents` has the library for 39 too, but no range for the 2 of vuln-nextjs (pnpm). The throwaway build named a library for all 39: 59 entries, at most 5 for one version |
| 2 | One package in each of the three Python samples, always `pyjwt` (2.0.1, 2.8.0 and 2.4.0). `findings.json` has all that is needed: `fix.target` 2.15.0 and `fix.unresolved` `["CVE-2025-45768"]`. The record drops it, because the evaluator makes a group only for a complete fix |
| 3 | `requires_moves` is in none of the nine samples, and `raw/remediation-inputs.json.gz` has no `target_requirements`. The runs are from before that request existed, so a replay cannot add it. A new run can |
| 4 | Two entries of all plans have the reason `requires_resolution`: `elliptic` 6.6.1 in juice-shop `frontend`, which has no release with a fix, and `lodash` 2.4.2 in juice-shop, which nobody looked up |
| 5 | 88 steps do not say whether today's runtime is enough: 67 of 74 in capital `frontend`, 13 of 35 in juice-shop, 5 of 11 in juice-shop `frontend`, 2 of 23 in vuln-symfony, 1 of 1 in DVWA. None in the other three |

### Fact 4 is not what the plan said it is

The [implementation plan](implementation-plan.md#the-data-that-the-page-is-missing) read `releases_exhausted` as "no release with
a fix". It does not mean that. `evaluate` in `audit/internal/facts/candidates.go` sets it when no release **on the route of
today** clears the copy. In capital, `cookie` 0.4.2 has it, and 0.7.2 is offered as a forced version. The page MUST NOT say "no
release with a fix" for it.

The fact is `no_clearing_release`. `clearingReleases` in `audit/internal/facts/recommendation_next_steps.go` gives it after it
read every newer release. It is lost here:

1. The plan upgrades `ethers` to 6.18.0, which drops the route to `elliptic`. `resolvedMember` in `recommendation_plan.go` then
   gives the reason `requires_resolution`: which version the package manager installs is not known. That reason is right.
2. `requires_resolution` stands in `nextStepSkipped`, so `searched` in `recommendation_reconcile_steps.go` does not look at the
   releases again.
3. The answer is still saved. Another recommendation of the same project, the one for `@wagmi/core`, leaves the same copy open and
   says `no_clearing_release`.

### Fact 5 has three causes

| Cause | Steps | Where |
|---|---:|---|
| A step that Audit found after the plan. Its release was judged on the suggested runtime, and what it needs was not saved | 68 | `laterNeed` in `plansteps/rows.go` |
| A step of the plan, and the project states no runtime | 18 | `linkPrerequisites` in `audit/cli/recommendation_runtime_evidence.go`, then `need` in `plansteps/actions.go`. For 2 declared major upgrades `rowNeed` in `plansteps/rows.go` |
| A step of the plan, and the requirement of the release was saved and not read | 2 | The same. `egulias/email-validator` and `symfony/polyfill-intl-idn` in vuln-symfony |

For the npm, pnpm and Yarn samples the requirement of each such release is in the saved inputs of the run. The digest reads those
inputs already and has the rule that compares them (`runtimeStatus` in `audit/internal/digest/targets.go`). It uses the rule for
declared dependencies only.

## Decisions

### D-1 — Fact 1: `beside.asked_by`

```json
"asked_by": [{"place": "common", "step": "pkg:.:override:handlebars", "library": "hbs", "range": "4.7.9"}]
```

| Field | Meaning |
|---|---|
| `place`, `step` | The forced step, as in `targets` |
| `library` | The package that asks |
| `range` | What it asks for, without an alias prefix, as `facts.SelectorRange` gives it |

- **Source:** the edges in `copyMove.asked` that `excludes` finds to refuse the forced release. One function gives them and
  decides `forced: yes`.
- **Which edges are left out:** a library that accepts the forced version, and a declaration of the project itself. A linked
  member of the workspace is the project too. It is known by its location (`importer:`) or because a saved copy names it in
  `members`. `forced` stays as it is, so a step that only a member keeps out is forced and has no entry.
- **Limit:** where Audit could not tell which members reach a copy, an npm lockfile gives only the folder of the member. The folder
  then stands there as a library.
- **Two releases of one version in one step** (lead, 2026-12-29): two copies of one version can go to two releases. A library is
  named only when it refuses the release of its own copy. `forced`, its reasons and the step stay as they are: `forced` still asks
  about both releases. No sample has the case.
- **Known limit:** such a step stands as forced without a named library when every library accepts the release of its own copy, or
  when only a member of the workspace refuses. The page then has no line on who asks.
- **Two copies of one library with one range** are one entry. Two ranges are two entries.
- **The name** is that of the saved copy at that location. Else a new function `facts.PackageAt(location)` reads it: the text after
  the last `node_modules/`, else the text before the first `(` and up to the first `@` that is not its first character, else the
  whole text. The draft said "before the last `@`", which reads a scope without a version, and an alias such as `a@npm:b@1`,
  wrongly. It gave the right name for all 59 entries. An npm alias that is not a saved copy has the name under which it is installed.
- **Not known:** a step with `forced: not_known` has the reason `range_not_read` today. It gets no entry.
- **The check of the record** refuses an entry whose step is not there or is not `forced: yes`.

**On the page:** a line in the box of the forced version and in its details, one for each library.

| Constant in `words.go` | Statement |
|---|---|
| `asksFor` | "%s asks for %s." With two ranges: "`css-select` asks for `^3.2.1` and `^6.0.1`." |

**Why in `beside` and not in the step:** no rule reads it, and it is there for the reader only. A field of the step would also
change the table in `TestEveryFactOfACommonStepIsComparedOrPlacesNothing`. **Rejected:** `dependents` as the source, because pnpm
copies have no range there and it also lists libraries that accept the new version.

### D-2 — Fact 2: `beside.pins_open`

```json
"pins_open": [{"package": "pyjwt", "today": "2.8.0", "release": "2.15.0",
  "advisories": [{"id": "CVE-2025-45768", "url": null}], "reason": {"code": "fix_incomplete", "text": "…"}}]
```

An entry is an affected package of a project with the reason `pins_without_order` that has no entry in `pins`. The key is name and
version. `release` is the best release that Audit names, or `null`. `advisories` are those that it leaves open, or all of them
without a release.

| `reason.code`, the first that fits | When | Statement of the page |
|---|---|---|
| `fix_too_young` | `fix.too_new` has an entry | `pinTooYoung`: "A release that fixes more is younger than the minimum age." **Cannot occur today:** Audit saves `fix.too_new` for Maven and Gradle only, and only pinned Python files lead to this list |
| `no_fix_found` | No `fix.target`, or it is a release of another package | `pinNoFix`: "Audit found no release with a fix." |
| `fix_incomplete` | `fix.unresolved` has an entry | `pinIncomplete`: "%s fixes the others. It is not known to fix:", then the linked advisories |
| `fix_not_confirmed` | Else | `pinNotConfirmed`: "Audit names %s as the fix and could not confirm it." |

- **Source:** `libraries[].fix` in `findings.json`. `plansteps.FoundPackage` gets an optional `fix` with the target, whether a
  release was too young, and the open advisories. It is left out when the finding has neither a target nor a release that was too
  young. So `facts_sha256` covers it.
- **On the page:** a second table, "Without a complete fix", below "Releases with a fix": package, pinned today, what is known.
- `fix.unresolved` says that the named release does not fix an advisory, and not that no release does. The page says only that.
- **Equal versions are one pin.** The findings have one package for `3.0` and `3.0.0`, so `pins`, `pins_open` and `pin_needs` compare
  versions with the same rule (`recordKey`), and name the first spelling.
- "A release with a fix for 2 of 3 vulnerable packages" stands there only when both tables together name no more packages than there
  are. Else the page gives the number of pins alone.
- "1 more has no release with a fix in this list" is printed only while a package is still without a name, as in an older record.
- This answers note H-1 of [03](03-page-stage-1.md): an affected package without a fixed release is now in the record.

**Why no severity:** a field with a closed set of words needs a change of two existing tests that try every such field. The
advisory is linked, and the audit report has its severity.

### D-3 — Fact 3: `beside.pin_needs`

```json
"pin_needs": [{"package": "flask", "today": "2.2.5", "release": "3.1.3",
  "moves": [{"package": "werkzeug", "today": "3.0.6", "range": ">=3.1.0"}], "open": []}]
```

- **Source:** `projects[].requires_moves` of `findings.json` ([specification 33](../../audit/33-python-pins-to-move.md)), one
  entry for each package, version and target. Answers for several input files are put together: all moves, all reasons,
  sorted, so that the order of the files changes nothing. A move that is decided for one file and not for another has both lines.
- `today` of a move is `null` when the line has no exact version. A move has an optional `open`, a code with its text, when nobody
  could decide whether the pin must move. The `open` of the entry says why the answer is not complete, such as
  `metadata_unavailable` or `not_public`.
- **Not asked:** the field is left out, and the page says as today "What must move together is not known."

| Constant in `words.go` | Statement |
|---|---|
| `pinsNoOrder` | "Audit found fixed releases for single pinned packages and no order for them." It takes the place of the longer reason when `pin_needs` is there |
| `needsMove` | "%s needs %s. The pin of today is %s." As in "`flask 3.1.3` needs `werkzeug >=3.1.0`. The pin of today is `3.0.6`." |
| `needsNoVersion` | "%s asks for %s. The line of today has no exact version." |
| `needsUndecided` | "%s asks for %s. Whether the pin must move is not known: %s." |
| `needsNone` | "For these no other pin must move:", then the releases |
| `needsNotKnown` | "Whether other pins must move with these is not known, because %s:", then the releases. One line for each reason |
| `needsNoOrder` | "This is no order. Audit did not ask what the moved packages need in turn, or whether the other pins accept the new releases." |

The draft had "What %s needs of the other pins is not known: %s." for each release. The new run of
Damn-Vulnerable-GraphQL-Application showed two faults: it stood below "`flask 3.1.3` needs `werkzeug >=3.1.0`", which it seemed to
deny, and it gave one reason eleven times.

They stand under the heading "What must move together". In `beside.checks`, "What must move together." moves from `not_done` to
`done` only when every pin has an answer without a reason. Then `not_done` has "In which order they can move." instead.

**Real data:** a run with `--remediation-facts` asks PyPI once for each recommended release, at most 100 times, and needs no
account. The page of an old run stays as it is.

**Limit:** when Audit could judge no release at all, the project has the reason `evidence_incomplete` and not
`pins_without_order`. It then gets neither `pins_open` nor `pin_needs`, also when `findings.json` has the answers.

### D-4 — No ordered plan for pinned Python packages

Fact 3 is **not** enough for an ordered plan. The page keeps "No ordered plan" and shows what must move together.

The numbers are from new runs of Audit on 2026-12-29:

| Sample | Moves | To a package whose own fix fits | To a package for which no release is named |
|---|---:|---:|---:|
| ThreatByte | 1 (`flask` moves `werkzeug`) | 1 | 0 |
| Damn-Vulnerable-GraphQL-Application | 7 | 3: `werkzeug`, `python-engineio`, `certifi` | 4: `greenlet`, `pluggy`, `simple-websocket`, `itsdangerous` |
| capital | 0 | 0 | 0 |

They are those of the scratch program of the draft. For `greenlet` Audit does not know whether the pin must move, because its
condition was not decided. All 13 answers of Damn-Vulnerable-GraphQL-Application have a gap: a line of its file that Audit cannot
read, or a release for which PyPI states no list.

**Why:** a move gives a range and no release, so 4 of 8 have nothing that a step could write. Nobody asked what the moved packages
need in turn, or whether another pin refuses the new release. A flat file does not say which package brought in which. A plan
would have to guess, and the page may not. **What would be enough:** an answer of a resolver for the whole file. That is work of
its own and is not proposed here.

### D-5 — Fact 4: `no_fix` in `beside.stays_open`

```json
"reason": {"code": "requires_resolution", "text": "requires resolution"},
"no_fix": {"code": "no_clearing_release", "text": "no clearing release"}
```

- **Rule:** an entry gets `no_fix` when each of its packages has the answer `no_clearing_release` or
  `no_clearing_release_deprecated` at every place where the plan leaves it open. The answer is taken from the plan's own next
  step, else from the next step of any recommendation of the project for the same location, version and advisories.
- **Why that is sound:** the answer comes from the releases and the advisories of the package and not from the route. In all
  samples no location had two different answers.
- It is left out when the reason says it already, when the list of packages is cut, or when one package has no answer. The page
  then says no more than today.
- `reason` stays as it is. It is true, and the numbers of the rows do not change.
- **On the page:** the sentences of both codes, which exist: "The package has no release with a fix. Which version the package
  manager then installs is not known."

Measured: `elliptic` in juice-shop `frontend` gets it, and no other entry. `lodash` has no answer in any recommendation and keeps
its sentence.

**Rejected:** to look the releases up again in the evaluator. It would also answer `lodash`, but needs evaluator 15, and with it
every saved run evaluated again and the fixtures of Audit and the Agent written again. When a sample shows that the answer is
missing often, this is the next step.

### D-6 — Fact 5: `releases` in the `package` rows

```json
"package": {"name": "vite", "to": "8.4.5", "releases": [
  {"version": "8.4.5", "runtime": {"node": "^20.19.0 || >=22.12.0"}, "runtime_status": "needs_recommended"}]}
```

- **Source:** the saved inputs of the run, which the digest reads already, and its rule `runtimeStatus`, unchanged. The words of
  `runtime_status` are those that `target` has in a declared row.
- One entry for each different target release that has saved evidence, also when it states no requirement: then `runtime` is left
  out and the status is `met_by_current`. Without evidence there is no entry.
- When a row is over its size limit, `releases` is left out as a whole, before anything else.
- **In the adapter:** a member of a set reads its need from `releases` by the release of each copy. `rowNeed` and the members
  share one function. Without an entry the answer is that of today, with its reason.
- A requirement that nobody can compare because the project states no runtime has the reason `runtime_not_stated`, and `requires`
  has the text.

| Project | Not known today | After | What is left |
|---|---:|---:|---|
| capital `frontend` | 67 | 52 | The project states no Node version. 15 more steps are met: their releases state no requirement, or one that every released line meets |
| juice-shop | 13 | 0 | |
| juice-shop `frontend` | 5 | 0 | 4 are met. **`vite` 8.4.5 needs a newer Node than 22.0.0** |
| vuln-symfony | 2 | 2 | The run saved the requirement of both releases, among the answers of the registries. The step reads another place, where they are not. [03f-0](03f-runtime-sources.md#what-a-release-needs-two-repairs) reads them: 0 |
| DVWA | 1 | 1 | The project states no PHP version |
| **Sum** | **88** | **55** | |

- **One plan changes its order**, and rightly so: in juice-shop `frontend` the forced `vite` now stands on the change of Node,
  which stood beside the plan before.
- 60 of 74 steps in capital `frontend` name the requirement, 2 today. The page prints it with the statement that it has,
  `asksForRuntime`.
- No new statement is needed. `dependencies.jsonl` grows by 7% in capital and by 3% in juice-shop.

**Why the digest and not the evaluator:** the rule and the data are there, and the evaluator would need a new version.
**Rejected:** to read the inputs in the adapter. The record is made from four named files and evaluates nothing
([02](02-record-in-the-bundle.md)).

### D-7 — Form, number and reading of the record

- The schema stays `v1`. All new fields are optional, and an older record without them is read as before.
- `missingList` in `check.go` accepts an optional list that is not there. `readWhole` refuses an optional key that is written as
  `null` or as an empty list, so that the reader and the schema agree. For the empty list the schema needs `minItems`, which
  Audit's own reader of schemas did not know. It knows it now.
- **`algorithm` goes up by one in 03d-1**, because the same saved evidence gives other bytes. The number is the next free one
  at the merge. It is 3. 03c raises it too. D-6 alone needs no new number: a row without `releases` gives the bytes of today
  (checked with the three folders of `TestPlanBytesChangeOnlyWithAlgorithm` and the seven samples of `TestSamplePlans`).
- A new sentence of the page is a constant in `internal/planpage/words.go`. It does not go into the tables `openWords`,
  `noPlanWords` or `reasonWords`, which existing tests compare entry by entry.

### Language-specific conditionals

No rule compares the name of a language or an ecosystem. Five places depend on what only some of them have:

| Place | What it asks | Why it is right |
|---|---|---|
| `facts.PackageAt` | The form of a location: `node_modules/`, `@`, `(` | The managers write locations in these forms, and the evaluator saves them as they are. Each form is read by its text. A location in no such form is a name already, as in Composer |
| `pin_needs` | Whether the findings have `requires_moves`. Audit fills it for Python only (specification 33) | The adapter asks for the field and for no name. A second ecosystem that fills it needs no change here |
| `pins_open` | The reason `pins_without_order`. Today only pinned Python files lead to it | The rule compares the affected packages with the pins. It holds for every project with that reason |
| `Source.SameVersion` | Whether two spellings are one version. The caller fills it with `recordKey`, which exists and knows PEP 440 for Python | The findings count the affected packages with the same function. Another rule here would make "2 of 2" wrong. The adapter gets a function and no name |
| `isMember` | The mark `importer:` before a location | pnpm's reader and Yarn's write it for a member, and npm's reader writes the folder alone. Both are read as text, and the folder is compared with the members that Audit saved |

`runtimeStatus` treats Python lines in its own way today. This work does not change that, and package rows exist only where Audit
computed the installed copies.

## The slices

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
|---|---|---|---:|---|---|
| 03d-1 | `planner-audit-data-record` | `planner-audit-data-evaluator` | 29, 11 fixtures, 1 mirror | 03b, 03d-2 | Facts 1 to 4 in the record and on the page |
| 03d-2 | `planner-audit-data-evaluator` | `planner-page-form` | 12, 2 fixtures, 1 mirror | 03b | Fact 5. A replay of each sample gives the table of D-6 |

The numbers are counted by hand from the lists below.

**Fact 4 is in 03d-1** (lead, 2026-12-29). It needs only the adapter and the page, so the record gets one new number and not two.
03d-2 changes no field of the plan's record.

### 03d-1 — record and page

| File | Change |
|---|---|
| `internal/remediationplan/beside.go`, `check.go`, `record.go` | The types of D-1 to D-3 and D-5, their checks, D-7, the number |
| `audit/schema/zazzles.audit.remediation-plan.v1.schema.json`, its copy in `docs/audit/schema/`, the draft in `internal/remediationplan/testdata/` | The same fields. The three files stay equal |
| `audit/internal/facts/copies.go` | `PackageAt` |
| `audit/internal/plansteps/rows.go`, `asked.go` (new) | Fact 1 |
| `audit/internal/plansteps/found.go`, `beside.go`, `pins.go` (new) | Facts 2 and 3, the sentence in `checks` |
| `audit/internal/plansteps/beside.go`, `nofix.go` (new), `internal/planpage/stays.go` | Fact 4 |
| `internal/planpage/words.go`, `view.go`, `path.go`, `rows.go`, `page.html` | The statements and the two new parts of a project without an order |
| New tests: `asked_test.go` and `pins_test.go` in `plansteps`, `package_at_test.go` in `facts`, `nofix_test.go` in `plansteps` and in `planpage`, `optional_test.go` in `remediationplan`, `plan_facts_test.go` in `audit/cli`, `facts_test.go` in `planpage` | The evidence below |
| `docs/audit/reference/records.md`, `docs/audit/guides/remediation-plan.md` | The fields, the new parts of the page |
| This contract, the implementation plan, the index | State, and the corrected sentence on fact 4 |

**Built on 2026-12-29** (model: Claude Opus 5.6). These files are not in the list above:

| File | Why |
|---|---|
| `audit/internal/plansteps/plansteps.go` | Fact 1: a move keeps the ranges that refuse its release |
| `audit/internal/model/target_needs.go` | The words of a reason get an exported function, `NeedsReasonText`, so that the report and the record have the same ones |
| `audit/cli/plan_output.go` | Gives the adapter the rule for equal versions (D-2) |
| `audit/internal/schema/validate.go`, new test `min_items_test.go`, `docs/audit/findings-schema.md` | `minItems` (D-7) |
| `.zazz/standards/remediation-plan-page.md` | It said that the library of a forced version comes with this slice |

**What the new runs show** (evaluator 14, capital, juice-shop, ThreatByte and Damn-Vulnerable-GraphQL-Application):

- Every forced version names who asks: 21 in capital `frontend`, 11 in juice-shop and 4 in its `frontend`.
- `elliptic` 6.6.1 in juice-shop `frontend` says that it has no release with a fix. No other entry changed.
- **`pyjwt` has a complete fix in a new run**, in all three Python samples. Audit now reads the last affected version of
  `CVE-2025-45768`, 2.10.1, from the record of its alias, and 2.15.0 is above it. So `pyjwt` stands under "Releases with a fix", and
  no sample shows "Without a complete fix" today. The saved bundles still do.
- `gevent` has the release 23.9.0 in `findings.json` and 23.9.0.post1 among the recommendations. So the table of the page and "What
  must move together" name two releases. This was there before and is not repaired here.

**Order:** first the types, the schema and the number, by one person. Then three parts in parallel, which share no file: fact 1 in
the adapter; facts 2 to 4 in the adapter; the page, on records made by hand. Last the guide and the saved bytes of the new
number.

### 03d-2 — what Audit knew and did not save

| File | Change |
|---|---|
| `audit/internal/digest/types.go`, `records.go`, `caps.go` | `releases` and its place in the size limit |
| `audit/schema/zazzles.audit.dependency.v1.schema.json` and its copy in `docs/audit/schema/` | The same field |
| `audit/internal/plansteps/rows.go` | Reads it |
| New tests: `release_need_test.go` in `digest`, `member_need_test.go` in `plansteps` | The evidence below |
| `docs/audit/reference/records.md`, this contract, the implementation plan | The fields, the state |

**Order:** the digest and the schema of its rows first, then the adapter.

**What it does not cover** (found in the review): Composer and Python projects have no `package` rows, so this helps npm, pnpm and Yarn
only. And a declared row whose requirement was not read was still called `met_by_current` (`audit/internal/digest/targets.go`), as
before this slice. Both are repaired with [03f-0](03f-runtime-sources.md#what-a-release-needs-two-repairs).

**Built on 2026-12-29** (model: Opus). The table of D-6 holds: 88 became 55. Three things differ from the list:

- `audit/cli/digest_output.go` changes too. It gave the digest the same empty value for "states no requirement" and "was not read",
  and the second would have become "met". A requirement that was not read now has no entry.
- `waits` in `plansteps.go` names the requirement of the release that decides the state, and not the first one that was read.
- A third new test, `audit/cli/release_need_test.go`, replays the samples.

## Existing tests and saved outputs that change

A throwaway build of D-1, D-2, D-3, D-5 and D-6 without the page ran all tests under `audit/`, `internal/` and `tools/`. Only the
tests named in this table failed. **No existing test function has to change.** The owner
allowed these changes and no others on 2026-12-29:

| File | Slice | Why | Smallest change |
|---|---|---|---|
| `internal/planpage/testdata/records/`: `capital.json`, `juice-shop.json`, `python-eol-plan.json`, `vuln-nextjs.json`, `vuln-symfony.json`, `vuln-yarn-berry.json`, `vuln-yarn-classic.json` | 03d-1 | A record of another `algorithm` is refused. 52 tests of the page and `TestSampleRecords` need these files | The number after `"algorithm":` and nothing else. **03c needs the same** |
| `audit/testdata/recommendations/bundle/dependencies.jsonl` and `raw/run.json` | 03d-2 | `TestRecommendationFixtureBundle` compares a new run with the folder. Its one `package` row gets `releases`, and the manifest has the digest of the file | `-update` of that test: one field in one row, one digest |

New and no change of an old output: `audit/testdata/remediation-plan/expected/<number>/` for each new number. The files of older
numbers stay. The page was not part of the trial. Its new parts are drawn only from new fields, so the page of a saved record MUST
stay equal; a test holds it. When one of the page's tests still has to change, the implementer stops and lists it.

### More test files that changed

03d-1 found these. The owner allowed exactly these changes on 2026-12-29: "Yes, update them".

| File | Why | Change |
|---|---|---|
| `internal/planpage/testdata/work/verademo.json` | It is a record with the number, and is refused. It came with [09a](09a-page-after-the-work.md), after this table | The number after `"algorithm":` |
| `verademo.work.json`, `juice-shop.work.json`, `vuln-symfony.work.json` in the same folder | Each has the SHA-256 of the plan file that it follows | That hash |
| `TestSampleRecords` in `audit/internal/plansteps/beside_test.go`, only with `AUDIT_PLAN_BUNDLES` | It compares each saved record with a new one, byte for byte. Five of the seven new ones have the new facts: capital, juice-shop, vuln-nextjs and both Yarn samples. Without those fields they are equal | Compare without the four new fields. To save the full records would also change four test functions of the page |

## Decisions for the owner

| # | Decision | Recommendation |
|---:|---|---|
| 1 | May the number in the seven saved records change with each new `algorithm`? | Yes, for this number only and in every slice that raises it. Else no slice that changes the record can be built |
| 2 | May the two files of the fixture bundle be written again in 03d-2? | Yes. The other way is to save the field for some rows only, which would need a rule that nobody can explain |

All else is decided above. The new run of the three Python samples costs nothing and is part of the work.

## The five questions

1. **Pattern:** a result leaves out what its source knew, so the reader sees "not known" or nothing.
2. **Rule and cases:** pass the saved fact on with its source, and else the reason. A forced version in npm, pnpm and Yarn; a
   pinned package without a complete fix; a copy whose route the plan drops; a release judged on another runtime.
3. **Every language:** yes. The five places that depend on what only some have are [named
   above](#language-specific-conditionals). The digest and the adapter own the rules. No new reading of a language is needed.
4. **Simplest version:** the name of the library and of the open package alone. Lost would be what must move together, and 33
   answers on the runtime.
5. **Failure:** a missing fact has its reason in the record. A value that does not fit the plan costs what stands beside the plan
   and not the plan (`beside_not_balanced`), and the page says so.

## Acceptance

| # | Slice | Criterion | Evidence |
|---:|---|---|---|
| 1 | 03d-1 | Every step with `forced: yes` in the samples has an entry in `asked_by` (the limit is in D-1), and none has an entry for a library that accepts the version | A test over the committed samples: 39 steps, 59 entries. Made-up edges with an alias, two copies of one library, a range that cannot be read, a member of the workspace, two releases of one version |
| 2 | 03d-1 | `PackageAt` gives the name for the locations of npm, pnpm, Yarn and Composer | A table test: a scope, nested folders, a peer suffix, a name without a version |
| 3 | 03d-1 | The affected packages of a project with pins stand in `pins` or in `pins_open`, each once | A test on the saved ThreatByte bundle: 3 and 1. A made-up project for each of the four reasons. One version in two spellings, made up and in a run |
| 4 | 03d-1 | `pin_needs` has each answer of `requires_moves`, and is left out when nobody asked | `plan_facts_test.go`: runs against a registry stub, known and unknown, and an older bundle. `pins_test.go`: also partial, and two input files in both orders |
| 5 | 03d-1 | An optional key as `null` or as an empty list is refused by the reader and by the schema | A test on a saved record |
| 6 | 03d-1 | The page of a record without the new fields is equal, byte for byte, to the page before | Compared for the seven saved records, before and after |
| 7 | 03d-1 | The page says each new statement for its case and for no other | `facts_test.go`: each statement, its absence without the fact, and the counts that cannot be compared |
| 8 | 03d-1 | A new run of the three Python samples shows `pyjwt` by name and what must move together | The lead reads the three pages. The numbers of D-4 are replaced by Audit's own |
| 9 | 03d-1 | `elliptic` in juice-shop `frontend` says that it has no release with a fix. An entry with one unanswered package, or with a cut list, does not | A made-up project for each case, and a replay of juice-shop |
| 10 | 03d-2 | The runtime is known as in the table of D-6 | Replays of the samples, compared by a test that runs where the sample bundles are |
| 11 | 03d-2 | A forced version that needs a newer runtime stands on the change of that runtime | A made-up project with the values of `vite` |
| 12 | 03d-2 | A row without `releases` gives the same steps as before, and a row over its limit loses only that field | `TestSamplePlans` unchanged, and a new test on the limit |
| 13 | Both | A replay gives the same bytes, and changing the label of the ecosystem changes no step | `TestPlanRecordReplays`, `TestSwappingTheEcosystemLabelChangesNoResult` |
| 14 | Both | Only the files of [the list](#existing-tests-and-saved-outputs-that-change) change among the existing tests and saved outputs | The diff, read by the reviewer |

## Review

At most [four passes](../../../standards/pr-process.md#review-passes-run-in-series) for each slice, each by a fresh Opus reviewer.

**Stop and ask** when an existing test or saved output that is not in the list has to change, when a fact needs a new version of
the evaluator, or when a step is placed differently in a sample other than juice-shop `frontend`.
