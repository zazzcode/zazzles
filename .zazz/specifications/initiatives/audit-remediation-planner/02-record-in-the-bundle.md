# Audit remediation planner 02 — The record in the bundle

**Worktree / branch:** `audit-remediation-planner` · `planner-02-bundle-record`
**Feature:** [Audit remediation planner](index.md), slice 02 of the
[implementation plan](implementation-plan.md#the-specifications)
**Milestone:** none assigned; the plan names release 1.0.0 as the target
**Deliverable:** `remediation-plan.json` in every run folder, its published schema, and the check that proves it
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** one deliverable, one branch, one pull request
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Opus) · **State:** built on 2026-12-28 on top of 01, which merged on 2026-12-29
([#890](https://github.com/zazzcode/zazzles/pull/890)); merged with [#903](https://github.com/zazzcode/zazzles/pull/903) on 2026-12-29
**Run log:** `.zazz/ephemeral/audit-remediation-planner-run-log.md`, section "02" · **Tracking:** the run log only
**Implementation:** one lead; [section 5](#5-agent-implementation-rules) says what it may delegate

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope) · [4 Decisions](#4-decisions): [who writes it](#d-1--who-writes-the-record-and-when) ·
[inputs](#d-2--what-it-is-made-from) · [bytes](#d-3--equal-bytes) · [proof](#d-4--how-validate-proves-it) ·
[the manifest](#d-5--runjson-does-not-name-the-record) · [the schema](#d-6--the-published-schema) ·
[States](#the-states-of-a-bundle) · [Differences](#where-the-sources-and-the-code-disagree) ·
[Five questions](#the-five-questions) · [5 Rules](#5-agent-implementation-rules) ·
[6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) · [8 Sequence](#8-execution-sequence) ·
[9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) · [11 Run log](#11-run-log) ·
[12 Prompt](#12-agent-implementation-prompt) · [13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read in the code at `6f7de7973`. *Guide*: taken from a guide, not traced.
*Trial*: [a sketch of 2026-12-28](#the-trial) did it. An assumption is named as one.

## 0. Capability

### Why we need this

After slice 01 the plan exists only in memory, and nothing calls it. A script that wants the plan of `juice-shop` still
reads two lists that differ: the rows of `dependencies.jsonl` and the actions of `remediation.json`. The page (03) and
the Agent (04) need one file that both can read, and a way to see that a copy of it is right.

### What changes

`audit run`, `ingest`, `enrich` and `report` write `remediation-plan.json` at the top level of the run folder: one file
for a repository, with a part for each project. `audit query validate` builds it again from the saved files. It refuses
one that differs from what the same build writes, and says so when another build wrote a record that differs. The schema
`zazzles.audit.remediation-plan/v1` is published. An old folder without the file reads as before. This is
[checkpoint 1](implementation-plan.md#the-checkpoints).

## 1. Required reading

- This page, then [01](01-plan-record-and-order.md): D-1, D-2, D-4, D-6 and its section 10.
- The plan: [the design](implementation-plan.md#the-design-in-a-few-rules),
  [the manifest](implementation-plan.md#why-the-manifest-does-not-name-the-record),
  [the data change trace](implementation-plan.md#data-change-trace).
- [Java requirements](java-requirements.md), rows 4, 7 and 8.
- Guides: [run evidence](../../../../docs/audit/reference/records.md#run-evidence),
  [`validate`](../../../../docs/audit/query.md#validate),
  [schemas and encoding](../../../../docs/audit/findings-schema.md#schemas-and-encoding),
  [digest availability](../../../../docs/audit/reference/manifest.md#digest-availability).

| Standard | What it governs here |
|---|---|
| [Design principles](../../../standards/design-principles.md) | One rule for every ecosystem; nothing fragile; the five questions |
| [Testing](../../../standards/testing.md) | Existing tests are protected; mutation checks; old and new saved results |
| [Code structure](../../../standards/code-structure.md) | File sizes; no unused exports; compute once |
| [Spec hygiene](../../../standards/spec-hygiene.md), [PR slices](../../../standards/pr-slices.md), [PR process](../../../standards/pr-process.md) | This contract, the count, the review |
| [Agent execution](../../../standards/agent-execution.md), [run artifacts](../../../standards/run-artifacts.md) | The session; which evidence is committed |
| [Project preferences](../../../standards/project-preferences.md) | Models and review roles |

[Saved results](../../../architecture/saved-results.md) describes Code Scan's report. Audit's own rules for saved files
stand in the guide "schemas and encoding" above and in [18A](../../audit/18a-run-evidence.md). Before writing code, look
the file list of section 3 up in the [index](../../../standards/index.yaml) again.

**Code to trace**, under `audit/cli/` unless a path is given:

| Question | Where |
|---|---|
| The precedent: a file that is built from the folder and proven by building it again | `evidence_output.go` (`writeEvidence`, `stageEvidence`), `query_release.go` (`validateEvidence`), `audit/internal/evidence/build.go` (`encode`) |
| What `run`, `ingest` and `enrich` publish | `manifest.go` (`publishWith`); `enrich.go` (`writeFindingsBundle`, a folder without `raw/`) |
| What `report` writes | `report.go` (`reportCommand`, `planReportDigest`) |
| The names that a folder owns | `output.go` (`managed`, `publishedNames`, `publish`) |
| Reading a saved folder within its digests | `query_bundle.go` (`openQuery`, `loadCompanion`, `loadRecords`) |
| Whether copies were computed | `audit/internal/digest/build.go` (`projectState`, `Build`), `header.go` (`fillHeader`) |
| The schemas | `audit/schema/`, `audit/internal/schema/schema.go`, `query.go` (`querySchema`) |

## 2. Invariants

1. **One path makes the record.** Each command and `validate` call the same function on the same saved files.
2. **Equal saved evidence gives equal bytes**, whatever the time, the folder and the command.
3. **The record never changes another file, and one that cannot be made never stops the publish.** `findings.json`,
   `run.json`, `digest.md`, `dependencies.jsonl`, `evidence.json`, `summary.md` and `report.html` keep their bytes. The exit code changes in one
   case only: the record is missing because it could not be made ([D-1](#when-it-cannot-be-made)). A disk that refuses the
   file ends the command, as for every other staged file.
4. **A folder without the record reads as before**, and `validate` prints the same lines for it.
5. **No record is better than a doubtful one, and a failure costs only what it concerns.** A project that cannot be placed
   says so in the record, and the others keep their plans. When the whole record cannot be made, none is written, the
   console says why, and the exit code is 3.
6. **No condition names an ecosystem.** This slice adds none. One branch asks for a field that only Python projects have;
   [D-2 justifies it](#the-one-branch-on-a-field-of-one-ecosystem).

## 3. Scope

**Review shape: one pull request.** The writer, the check and the schema prove each other. *Rejected:* the schema in a
slice of its own. It would publish a contract that no command writes.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks | `stage` after its merge |
|---|---|---|---:|---|---|---|
| 02 | `planner-02-bundle-record` | `stage` after 01 | 37 | 01 merged with [the rows that it took over](#where-the-sources-and-the-code-disagree); the decisions that [block 02](implementation-plan.md#answer-before) | Criteria 1 to 23 | Checkpoint 1: every run writes the record; report, digest and Agent unchanged |

**The number is from a sketch, not from the build.** `tools/prsize` counted a throwaway repository with the files below:
35 counted, 27 fixtures, 1 mirror. Added by hand since: review pass 1, one guide and four fixtures; review pass 2, one guide
and the 11 files of a copied folder. **37 counted, 42 fixtures, 1 mirror.**

| Path | | Reason |
|---|---|---|
| `internal/remediationplan/saved.go`, `saved_test.go` | New | `Encode`, `Decode`, the size limit, the errors for a key given twice and for another version |
| `internal/remediationplan/record.go` | Modified | `Encode` moved from here to `saved.go`, beside `Decode`; nothing else |
| `audit/cli/plan_output.go`, `plan_output_test.go` | New | The one function and the writer |
| `audit/cli/query_plan.go`, `query_plan_test.go` | New | `validatePlan` and the table of states |
| `audit/cli/plan_failure_test.go` | New | What a failure costs: the record that cannot be made, saved or checked, and the project that cannot be placed. Split from the two test files above, by concern |
| `audit/cli/plan_samples_test.go` | New | Rows 4, 7 and 8 on real folders; the [guard of the number](#what-guards-the-number) |
| `audit/cli/output.go`, `manifest.go`, `report.go`, `enrich.go` | Modified | The managed name; the call in each writer |
| `audit/cli/main.go`, `digest_output.go`, `run_record.go` | Modified | The notices on standard error, and exit 3 in `finishWith`; `report` and `query` get the build of the running program, which `run` has from `runBuild` today |
| `audit/cli/query.go`, `query_release.go` | Modified | `audit query schema remediation-plan`; the check in `validate` |
| `audit/internal/digest/build.go`, `affected_test.go` | Modified, new | `AffectedCopies` ([D-2](#d-2--what-it-is-made-from)) |
| `audit/internal/schema/schema.go`, `bundle.go` | Modified | The schema's name and the read limit |
| `audit/internal/schema/schema_test.go` | **Modified, existing test** | One name in one list ([OQ-1](#10-open-questions)) |
| `audit/schema/zazzles.audit.remediation-plan.v1.schema.json`, and its copy in `docs/audit/schema/` | New | The published schema |
| `audit/testdata/remediation-plan/ThreatByte/`, `DVWA/`, `README.md` | New | Two small real folders, and how they were made ([no path of a person](#rows-4-7-and-8-on-real-folders)) |
| `audit/testdata/remediation-plan/node-ordering/` | New | A copy of the folder of `agent-intake`, which [no test writes](#what-guards-the-number) |
| `audit/testdata/remediation-plan/expected/1/` | New | The record's bytes for three folders under algorithm 1 |
| Ten guides | Modified | [User guides](#user-guides) |
| `.zazz/architecture/README.md`, `sca-design.md` | Modified | The package map; the list of files of a run folder |
| This page, [`index.md`](index.md), [the root index](../../index.md) | Modified | State |
| [`01-plan-record-and-order.md`](01-plan-record-and-order.md) | Modified | Its state line only: 01 merged while 02 was built |

The diff touches these paths and nothing else.

**Out of scope**

- The page, and any change to `report.html`, `digest.md` or `summary.md` (03, 05).
- The Agent (04). It neither copies nor reads the file yet.
- `audit compare`, a new `audit query` subcommand, a signed record.
- How a step gets its place (01). Repairing the replay of vuln-symfony and the two Yarn samples.
- The published samples under `docs/samples/` (05c).

## 4. Decisions

### D-1 — Who writes the record, and when

**Decision.** The four writing commands write it, after the rows and `evidence.json` and before `renderAt` draws the
reports, in the same publish as the reports.

| Command | From | Writes |
|---|---|---|
| `run`; `ingest` with tool files; `ingest --raw`, also with `--reevaluate` | The staged folder, in `publishWith` after `stageEvidence` | Always, unless [it cannot](#when-it-cannot-be-made) |
| `enrich` on a folder with `raw/` | The same | The same. **Without `--remediation-facts` the new record has no plan**, because this command drops the saved evaluation. *Trial:* seen on juice-shop |
| `enrich` on a folder without `raw/` | `writeFindingsBundle` | None, and an older record is taken away. The command also removes `remediation.json` |
| `report` | The saved folder, and the manifest and rows that this command is about to write (`planReportDigest`) | Always when the saved files can be read. So an old folder gets a record without a new audit |
| `query`, `compare`, `tools` | — | Nothing. `validate` reads it, and nothing else does: `compare` and `query evidence --link` check a folder without its plan |

**Why before the reports:** 03 draws its page from the written file. **Why `report` too:** it is the one offline command
that repairs an old or stale folder in place, as it does for `evidence.json`.

`remediation-plan.json` joins `managed`, the names that may be absent in `publish`, and the lists of `enrich` and
`report`. Then `--replace` and a new run never leave an old plan beside new findings.

#### When it cannot be made

| Case | What happens |
|---|---|
| No `--remediation-facts`; flat Python requirements; an excluded project; a digest that was not written | **A record is written.** The project has `no_plan` with its reason ([01, D-2](01-plan-record-and-order.md#d-2--what-open-means)). The others keep their plan. The exit code stays |
| A project whose steps cannot be placed, or whose credits do not add up | **A record is written.** That project has `plan_not_placed`, with the failed check and where to look. The others keep their plan. Standard error has one line for it: `plan: project `, its folder, `: not placed: ` and the check. The exit code stays, because the record holds the fact |
| The whole record cannot be made: `Build` returns an error (one project given twice), the record is over its limit, or `Decode` refuses it | No record, and an older one is taken away. Everything else is published. Standard error has one line: `plan: not written: ` and the error. **The command ends with exit 3** |
| The record was made, and the disk refuses the file while the new folder is staged | **The command ends with exit 3 and publishes nothing:** `audit: operation failed: ` and the error, on standard error. `publish` moves no file before the staged folder is complete, and removes that folder. So an older folder stays whole, with its older record, a new one stays empty, and no half-written record is left. Every other staged file, such as `evidence.json`, behaves the same way, and a disk that refuses one file would refuse the next |
| `report` on a folder whose saved files cannot be bound: `raw/run.json` is missing, or `findings.json`, `remediation.json` or `dependencies.jsonl` fails its digest | The file is **left as it is**. When there is one, standard error says `plan: remediation-plan.json was not checked against the evidence`, with the reason. When there is none, nothing is added. The page of 03 follows the record: it is left too |

**Why exit 3, and what the commands do today.** *Code:* `run` publishes a folder in which one project failed, prints the
reason and ends with 3 (`finishWith` in `audit/cli/main.go`). The guide defines 3 as "Coverage was incomplete or an
operation failed" and says to check standard error and whether a report was made
([exit codes](../../../../docs/audit/guides/ci.md#exit-codes)). A missing file of the plan is such an operation. Exit 3
goes before the threshold's exit 1, as today. *Rejected:* the way of a digest that was not written, which prints a line
and keeps the exit code. Its gap also stands in `run.json` and in the reports, while a missing record stands in no file.
The price: a CI job that only wants the gate fails for a missing plan
([decision P](implementation-plan.md#decisions-for-the-owner)).

**What the console shows, in its order.** The lines about the plan are the last on standard error, after those of the
projects, of the threshold and of the digest. Standard output is the same with and without a record.

**Why a line on the console and no code in `run.json`:** a code there would have to be dropped at each replay, as the
digest's is, and would make the manifest speak of a file that it does not name. `audit report` can be run again at any
time and says the same.

### D-2 — What it is made from

**Decision.** `queryBundle` reads the folder, because it already checks each file against its digest and its schema.
The function takes four files and no other:

| File | Gives | Bound by |
|---|---|---|
| `raw/run.json` | Evaluator, digests, the limit codes of the digest | — |
| `findings.json` | Projects, status, manifest and lockfile paths, target, revision, affected packages | `advisory_evidence`, when recorded |
| `remediation.json` | The project's candidates and copies | `remediation` |
| `dependencies.jsonl` | The rows | `dependencies` |

It evaluates nothing and reads no lockfile, so a folder of an older evaluator gets a record that names that evaluator.
Three facts need care:

- **Whether copies were computed must not come from the digest's header.** *Code:* `Build` returns at the first project
  that it cannot balance, and `CopiesComputed` is set only after a project was balanced. In that case the flag is false
  for the failed project and for each one after it. The rule "rows, else plan actions" would then show the **smaller
  plan** that the [trace](implementation-plan.md#data-change-trace) forbids. So `digest.AffectedCopies` answers from
  `projectState` and the saved copies, before anything is placed. It returns the count and whether copies were computed.
- **What the project has today, without copies.** The header's number is 0 for ThreatByte, which has 4 affected
  packages. The record counts the packages of `findings.json` that have an advisory. *Trial:* this equals covered plus
  remaining in DVWA (1), vuln-symfony (29) and `python-eol-plan` (3).
- **Rows that were not written.** When `run.json` has `digest_unbalanced` or `digest_record_over_cap`, that is the
  reason. When it names no rows and no limit (a folder from before the digest), `report` has just built them.

**`identity`:** `target` and `revision` from `findings.json`; `evaluator` from `run.json`; `inputs` are
`remediation.json` and `dependencies.jsonl`, in this order, each when `run.json` names it, with the digest that it
names. `revision` and `evaluator` are `null` when nothing was recorded.

- **`build`** is the build that writes the record, from the function that fills `run.build` today (`runBuild` in
  `audit/cli/run_record.go`): `audit_version`, `vcs_revision`, `vcs_modified`. It is **not** copied from `run.json`, which
  names the build of the run and keeps it at a replay. Two builds are the same when the three fields are equal. A program
  that was built outside a Git checkout has no revision, and local changes show only as `vcs_modified`. Two such builds
  can look the same, so the text of `plan_mismatch` blames nobody ([D-4](#d-4--how-validate-proves-it)).
- **`facts_sha256`** is the SHA-256 of the canonical encoding (as in [D-3](#d-3--equal-bytes)) of the facts that the
  function took from `findings.json` and `run.json`, without the digests, the evaluator and the build, which stand beside
  it. The facts are at hand when the record is built. It is equal at a replay, because the record is. *Why:* new
  advisories in a folder without rows can leave `remediation.json` and `dependencies.jsonl` as they are. Without this field
  `validate` would then say that the record is wrong, when only its evidence is new.

**`findings.json` is not named in `inputs`.** The [plan](implementation-plan.md#what-the-record-holds) says the same now.
*Trial:* `ingest --raw` writes a new `generated_at`, so in four of four replays the digest of `findings.json` differed
while the two files above were equal. Named there, no replay on another day could give equal bytes. *Rejected:* the
form of `evidence.json`, which names it and therefore differs after each replay.

#### The one branch on a field of one ecosystem

`planEvidence` in `audit/cli/plan_output.go` names the file that fixes a project's installed versions. It takes
`lockfile.path` of `findings.json`, and for a project without one the `source` of its only `python_inputs` entry. Only a
Python project can have that list (`audit/internal/report/json.go` refuses it for any other), so this is a
[conditional that needs a justification](../../../standards/spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles).

- **The difference:** npm, pnpm, Yarn and Composer have one lockfile with one fixed name. In a Python project a requirements
  file or one of several locks fixes the versions, and there can be more than one. Audit saves them as a list, with `lockfile` empty.
- **Why shared code chooses:** the record has one place for the file, `installed_after.file`. A step of a Python plan would
  otherwise have an open file although the saved data names it.
- **Why no common fact does it:** none of the four files that the record is made from has one. `lockfile` is empty,
  `inputs` names raw output and not a file of the project, and the table of ecosystems has no lockfile name for Python. A
  common field would change `findings.json` and its published schema, which this slice must not do.
- **What stays the same:** the branch gives a path and nothing else. It asks for the field, never for a name. With two or
  more entries the file stays open, because the saved data does not say which one a step changes. For equal typed facts the
  steps, places and counts are equal, whatever the ecosystem is called.
- **A reader that exists already:** `audit/internal/report/package_plan.go` asks `len(project.PythonInputs) == 1` too, for
  the label that `report.html` shows as the source of a project. It takes the `source` without the folder, so the two answers
  differ for a project in a subfolder. This slice keeps both as they are: that file is outside section 3, and a change of it
  would change `report.html`. 03 draws its page from the record, and is the place to keep one.

### D-3 — Equal bytes

**Decision.** `remediationplan.Encode` writes the file as `evidence.json` is written (`encode` in
`audit/internal/evidence/build.go`): Go's `encoding/json`, compact, without HTML escaping, one line feed at the end.
Keys stand in the order of the Go fields. Every number is an integer. Lists have the order that 01 gives them and `[]`
when empty. No Go map, no time, no path of the machine. `--pretty` does not apply; it is for `findings.json` and
`remediation.json` only.

**The limit** is 16 MiB, as for `dependencies.jsonl`, from which most of the record comes. Writer and reader use the
same constant. It guards a reader against a wrong file. The largest input of 01's trial had 45 KB.

### D-4 — How `validate` proves it

**Decision.** `validatePlan` follows `validateEvidence` and runs after it. **It compares first, and asks for the build only
when the bytes differ.** This list is the one place that states the order. The first step that decides ends it:

1. No file: no line.
2. Read a regular file inside the folder and within the limit, as JSON in which
   [no object has a key twice](#a-key-given-twice).
3. `schema`. Another version of this schema: invalid, `plan_version_unsupported`.
4. `algorithm`. Another number: valid, with the notice `plan_algorithm_differs`. The closed check is skipped, because a
   later algorithm may have a new word.
5. The published schema in current mode, also in a legacy folder, since only today's code writes the file. A file that
   fails step 2 or this one: invalid, `plan_invalid`. A key counts only as it is written, at every depth. One in another
   case, such as `Algorithm`, is an unknown field ([which check finds it](#a-key-in-another-case)).
6. Build the record again, with the saved record's own `identity.build` in place of the build that runs
   (this program builds it; only that field is copied), and compare the bytes. Equal: **no line**, whichever
   build wrote it. When the building gives an error: invalid, `plan_not_rebuilt`.
7. Different, and the IDs of the audit run differ, or only one side has one: invalid, `plan_other_run`
   ([03e](03e-audit-run-identity.md#d-5--the-check)).
8. Different, and a digest in `identity.inputs` or the `data_sha256` of the run is not the folder's: valid, with the notice
   `plan_stale`.
9. Different, and `identity.build` is not the build that runs: valid, with the notice `plan_other_build`.
10. Different, and `identity.facts_sha256` differs: valid, with the notice `plan_stale`.
11. Else: invalid, `plan_mismatch`.

*Why this order.* The digests of files do not depend on code, so they are asked before the build. The facts do, so they are
asked after it. *Why the build is not asked first:* no release number is set today, so two builds are the same only at the
same commit. Each stored folder would say "not proven" after a change of documents, a stale record would not be called
stale, and a changed target would have the notice that every honest record has.

An invalid record exits 3 and the report goes to standard error, as for any invalid file. The three notices each carry
`fix`: "audit report writes it again". `plan_other_build` also carries `written_by`, the version and revision that the
record names. The schema does not bound the two texts, so the version passes `model.CleanText`, and a revision is shown only
when it has the form of one.

#### A key in another case

Go's decoder takes `"Algorithm"` for `algorithm`, and the last one of the two wins. It does so for every field, also when it
refuses unknown ones. Two checks keep such a key out:

- **`Decode` runs first.** It reads `schema` and `algorithm` by their exact keys, so another case cannot decide steps 3 and 4.
  Then it refuses each key with a character that no field has, and names the place of the first. Every reader of the record
  has this check, also one without the schema.
- **The schema runs second,** in `validate` only, and finds the same key, because it reads the JSON and not the types. Its text
  is the one that `validate` prints: `/Algorithm: unknown property`.

In a record of another version or algorithm neither such a key nor any other unknown field is refused.

#### A key given twice

JSON allows one object to have a key twice, and readers do not agree on what that says. Most take the last value, some the
first, and Go's typed decoder merges two objects. So a check that looks at a decoded document can miss what another reader takes.

**`Decode` refuses such a file before it asks for the version,** whatever the version and the algorithm are, because even those
could stand there twice. It reads the keys from the tokens of the file, where each one stands as it is written, at every
depth. The same walk finds the keys in another case. After it, every reader of the bytes has one document. The result is
`plan_invalid` with its own text, `remediation-plan.json: "/algorithm" is given twice`, and the place is that of the second one.
`validate` does not ask the schema then, because the schema would judge one of the two values only.

The size limit comes first. The walk keeps the keys of the open objects and no value, so its cost grows with the size of the
file and not with its depth.

#### What the notices say

**What a difference means.** `plan_mismatch` is said only when the same build, the same `algorithm` and the same named
evidence give other bytes. A changed target in a record of another build gives `plan_other_build`: the record differs,
and nobody can say from the bytes whether the code or a person did it. The text of `plan_mismatch` is
"remediation-plan.json differs from what this build writes from the same evidence". It never says that somebody changed
the file. One change of the evidence is called `plan_mismatch` too: another evaluator number in `raw/run.json` alone, because
the evaluator is in neither `inputs` nor the facts. No command makes that state, since `remediation.json` holds the same number
and its digest would differ. *Why:* the record's bytes rest on shared code that nobody thinks of as the plan. This has happened to the
replay check of today: commit `18f2d1de3` changed one regular expression in `audit/internal/model/clean.go`, one
advisory title came out otherwise, and since then the bundle of vuln-symfony is refused
([traced](../../../evaluation/audit-remediation-planner-step-0.md#the-three-refused-bundles)). Nobody had touched it.

#### What guards the number

The rule "`algorithm` goes up whenever the same saved evidence gives other bytes" needs a test that fails when it is
forgotten. **`TestPlanBytesChangeOnlyWithAlgorithm`** makes the record of three committed folders under
`audit/testdata/remediation-plan/` (`ThreatByte`, `DVWA` and `node-ordering`, which has rows), with a fixed build, and
compares the bytes with `expected/<algorithm>/<folder>.json`. When they differ, or when there is no file for the number,
it fails with "the bytes changed: raise `algorithm`".

- **The input of this test changes in one case only:** a repaired reader refuses a folder
  ([what to do then](#rows-4-7-and-8-on-real-folders)). `node-ordering` is a **copy** of the folder of
  `agent-intake`, and no other test writes it. The original would not do: `TestAgentIntakeBundlesCurrent` makes it again
  whenever the evaluator changes. The record holds the evaluator and two digests, so its bytes would then change though no rule of the plan did.
- `-update` writes files for a **new** number and refuses to write over an existing one. So a later slice adds a folder,
  such as `expected/2/`, and changes no saved output.
- The files of an older number stay. The case `another algorithm` reads one.
- **What it does not see:** a change of shared code that alters the bytes only for evidence that no committed folder has.
  Then the number stays. A record of an older build is still only `plan_other_build`, so nobody is told that it is wrong.
  The three folders have two steps in all, without a forced version, `needs`, a fork or steps in two places. The tests of 01
  hold more forms, and fail without a word about the number. The `README.md` of the folders says so, and the comment of the
  test names the limit.

**What the proof covers.** The record follows from the saved rows and candidates, and `run.json` binds those. That the
rows follow from the raw evidence is shown by `ingest --raw`, which the Agent runs before it plans.

**What a notice means:** the record was not proven. `validate` does not fail, because another build of Audit leaves such
a folder in ordinary use. *Trial:* `enrich` of the build at `5a26543a7` left juice-shop's record beside new evidence.
`audit report` writes it new. **A reader that plans uses the saved file only when it is proven.** With a notice or an invalid
record, such as `plan_mismatch`, it refuses ([04a](04a-plan-query.md), merged on 2026-12-31. Until then this page said that such a reader
builds a record of its own.)
*Rejected:* to fail on a stale record. It would differ from `evidence_stale`, and an existing test would have to change
([D-5](#d-5--runjson-does-not-name-the-record)).

**Without `raw/`** `validate` ends as today with `{"error":"missing","file":"raw/run.json"}` and exit 3. `report` says
"not checked against the evidence" (D-1). A reader of a later slice says the same words.

### D-5 — `run.json` does not name the record

Decision G of the plan. **It holds, and one existing test changes all the same.** The first text of the plan expected none.
*Trial:* the sketch wrote the file in every command, and the tests of `audit`, `agent`, `internal` and
`tools` ran. No saved output changed. **One existing test must change:**

| Test | Why it fails | What to do |
|---|---|---|
| `TestSchemaKeywordSubset` (`audit/internal/schema/schema_test.go`) | It holds the exact list of the published schemas. Each new schema fails it, wherever the manifest stands on the record | Add `RemediationPlan` to the list. The assertion stays exact. Commits `0e62fe221` and `1a8b04e1e` did the same for their schemas. [Approved by the owner](#10-open-questions) |
| `TestQuerySchemaAndValidate`, case "missing records are absent" | It takes `dependencies.jsonl` out of a folder and out of `run.json` and expects `validate` to pass. The first sketch called the record changed | No change. With step 7 of D-4 (step 6 in the sketch) it passes |

**What lists or walks the files of a folder**, and what a new file does there:

| Where | Effect |
|---|---|
| `managed`, `publish`, the lists of `enrich` and `report` | Must have the name (D-1). A build from before this slice does not know it and leaves the file in place |
| `schema.CheckBundle`, `digestFiles` | Read named files only. No effect |
| The Agent: `copyEvidence` (`agent/internal/intake/capture.go`), `manifestEvidence` (`agent/internal/comparison/snapshot_manifest.go`) | Copy what `run.json` names. The new file is not copied. No effect |
| `sameRun` (`maven_replay_test.go`) | Compares **every** file of a run and its replay. It passes, and now checks the record too |
| `agentEvidence` (`maven_agent_fixture_test.go`), `TestAgentIntakeBundlesCurrent`, `manifestFiles` | Select files by name or by the manifest. No effect |
| The walks for secrets (`release_age_policy_test.go`, `publisher_advisories_test.go`), `bundleSize`, `treeDigest` | Include the new file. They pass |
| `TestReplaceClearsRaw`, `TestDeterministic`, `TestReportCommand` | Named files. No effect |
| `TestGoldensValidate`, `TestLifecycleLegacyBundles`, `TestPublisherLockedEntries` | Walk `audit/testdata`; the last one reads the new `composer.lock`. They take up the three new folders by themselves and pass, because each of them [replays](#rows-4-7-and-8-on-real-folders) |
| `TestPublishedSchemasMatchEmbedded` | Compares the two schema folders. It passes when both have the file |

**Rejected:** a digest in `run.json`. It changes the run schema and saved manifests, and is the weaker proof.
**Rejected:** a schema outside `audit/schema/`, only to leave the list alone. Then `validate` and `audit query schema`
would not find it.

### D-6 — The published schema

**Decision.** The file is `zazzles.audit.remediation-plan.v1.schema.json` in `audit/schema/`, where it is embedded, with
an equal copy in `docs/audit/schema/`. `TestPublishedSchemasMatchEmbedded` keeps the two equal.
`audit query schema remediation-plan` prints it.

- **It is the draft of 01, byte for byte.** The draft stays where 01's tests read it, and
  `TestPublishedPlanSchemaIsTheDraft` keeps it equal. So no test of 01 is edited.
- **It must pass Audit's own reader of schemas.** *Code:* only the keywords listed in `validate.go` compile, a `oneOf`
  needs a `const` that tells its branches apart, and `checkDescriptions` asks for a description of every property.
- **Objects are closed.** An older Audit then refuses a newer field, as the guide says for its other files.

**When the numbers go up.** A field that is removed, renamed, newly required or changed in meaning needs `v2`.
**`algorithm` goes up whenever the same saved evidence gives other bytes, also for a new optional field.** This is
[D-6 of 01](01-plan-record-and-order.md#d-6--what-makes-a-new-version), and [a test guards it](#what-guards-the-number).

### The states of a bundle

`validate` prints for each line `file`, `schema`, `mode` and what the table shows. All cases stand in one table test,
`TestPlanStates`, unless another test is named.

| State | `audit query validate` | Exit | `audit report` | Test case |
|---|---|---:|---|---|
| Written by today's code | No line | 0 | Writes equal bytes | `current` |
| Missing, in an old folder | No line. The output is as before this slice | 0 | Writes it, from the saved rows, with their evaluator | `absent`; `TestOldBundlesGetARecord` |
| Damaged JSON, or over the limit, or a link or a directory | `invalid`, `plan_invalid`, "is not one JSON document", "exceeds its … limit", "is not a regular file …" | 3 | Writes it new. A link or a directory is refused, as for every managed file | `damaged`, `too large`, `link` |
| JSON in which an object has a key twice, whatever its version, algorithm and build | `invalid`, `plan_invalid`, "remediation-plan.json: "/algorithm" is given twice", with the place | 3 | Writes it new | `gives a key twice` |
| JSON that fails the schema, such as an unknown field or a key in another case | `invalid`, `plan_invalid`, the pointer and the rule, such as `/projects/0/shape: …` | 3 | Writes it new | `breaks the schema` |
| It names another audit run than the folder, or only one of the two names a run | `invalid`, `plan_other_run`, "remediation-plan.json belongs to another audit run" | 3 | Writes it new | `TestPlanOfAnotherRun` |
| Same build, algorithm and evidence, other bytes | `invalid`, `plan_mismatch`, "remediation-plan.json differs from what this build writes from the same evidence" | 3 | Writes it new | `changed` |
| Written by another build of the same algorithm, and equal but for the build that it names | No line | 0 | Writes it with its own build | `another build, equal bytes` |
| Written by another build of the same algorithm, other bytes, also with a changed target | `valid`, notice `plan_other_build`, with `written_by` and `fix` | 0 | Writes it new | `another build, other bytes` |
| Future version | `invalid`, `plan_version_unsupported`, "remediation-plan.json has schema zazzles.audit.remediation-plan/v2; this build reads zazzles.audit.remediation-plan/v1" | 3 | Writes it new, as `v1` | `future version` |
| Another algorithm | `valid`, notice `plan_algorithm_differs` | 0 | Writes it new | `another algorithm` |
| Made from other evidence: another digest in `inputs` or another `data_sha256`, whichever build wrote it, or other facts with equal `inputs` and the same build | `valid`, notice `plan_stale` | 0 | Writes it new | `stale`, `stale, another build`, `stale facts` |
| Rebuilding gives an error | `invalid`, `plan_not_rebuilt`, the error | 3 | Takes it away, says why, and ends with 3 | `cannot be rebuilt` |
| One project cannot be placed | No line. The record says `plan_not_placed` for it | 0 | Equal bytes | `TestOnePlanMissingIsSaid` |
| No `raw/` | The error `missing` for `raw/run.json`, as today | 3 | Leaves it: "not checked against the evidence" | `TestPlanWithoutRawIsNotChecked` |
| Run without `--remediation-facts` | No line. The record says `recommendations_not_computed` | 0 | Equal bytes | `TestNoPlanIsARecord` |
| Run with it, for a project whose saved candidate status is `unsupported` | No line. The record says `evaluation_unsupported` | 0 | Equal bytes | `TestNoPlanIsARecord` |
| Digest not written | No line. The record says `digest_unbalanced` | 0 | Tries the digest again | `TestUnwrittenDigestShowsNoSmallerPlan` |

A version is printed only when it has the form `zazzles.audit.remediation-plan/v` and a number. Any other text in
`schema` is a break of the schema, so no text of the file reaches the console.

### Where the sources and the code disagree

**The plan, 01 and 03 took over their rows on 2026-12-28.** "Says" is the text before that. The table keeps the reasons.

| # | Source | Says | Found | Resolution |
|---:|---|---|---|---|
| 1 | Plan, tests; its row for 02 | No existing test or output changes in 02 | *Trial:* one list in one test (D-5) | OQ-1 |
| 2 | Plan, "What the record holds" | `identity` has the digest of `findings.json` | *Trial:* it differs after every replay, so run and replay could not be equal | `inputs` as in D-2 |
| 3 | 01, D-6 | A new optional field does not raise `algorithm` | Older records would fail as `plan_mismatch` | D-6 here. 01 and 03 have the same sentence. The author of 03 found the same |
| 4 | 01, D-4: facts "of its header" | The adapter takes `CopiesComputed` and the affected count from the digest's header | *Code:* both are missing after an unbalanced digest, and the count is 0 for ThreatByte | 02 fills them as in D-2. The fields of `plansteps.Source` stay, and 01 defines them; `Affected` means packages when copies were not computed |
| 5 | 01, D-1 | `revision` and `evaluator` are required values | Folders without them exist: every `agent-intake` folder has no revision, `inventory-bundle` no evaluator | They can be `null`, in 01 too |
| 6 | 01, D-2 | `recommendations_not_computed` for a run without the option | *Code, trial:* a Maven project has no evaluation even **with** the option (`candidates: "unsupported"` in `findings.json`). The advice "run with `--remediation-facts`" would be wrong there | 01 has the reason `evaluation_unsupported`, read from the saved status, and 03 has its sentence |
| 7 | Plan, trace | A record changed by hand fails | Only when nothing in its `identity` and `algorithm` was changed. One whose build, `algorithm`, `inputs` or facts were changed too gets a notice | D-4: a reader that plans uses the record that it built itself. The plan's trace has the rows |
| 8 | Plan, user guides | Four pages | `manifest.md`, `commands.md`, `rules/evidence.md` and `troubleshooting.md` also speak of the files or of what the commands write | Eight pages; for the exit code review pass 1 added `guides/ci.md`, and review pass 2 `docs/automation.md` |
| 9 | Draft of 03, D-2 | The record gets `run.generated_at` | It changes at each replay, like row 2 | 03 has `run.assessed_at` from `candidate_assessed_at` in `run.json`. *Trial:* equal in four of four replays |
| 10 | Plan | About 25 counted files | 35 in the sketch, 36 after review pass 1, 37 after review pass 2 | The slice table, here and in the plan |

### The five questions

1. **Which pattern?** A file that is derived from other saved files, and a reader who did not make it
   must believe it.
2. **Which rule, and which three cases?** Build it again and compare the bytes. An npm folder with rows, a PHP folder
   with plan actions, a Python folder without an order.
3. **Every language, and which package owns it?** Yes. `internal/remediationplan` owns the bytes, `audit/cli` the
   reading. No condition on a name is added. One form needs its own reading: the list of Python inputs, which
   takes the place of the one lockfile ([D-2](#the-one-branch-on-a-field-of-one-ecosystem)).
4. **The simplest version?** Write it and check only the schema. Lost: a changed target would pass, and that is the case
   that the Agent must refuse.
5. **How does it fail?** One project says in the record why it has no plan. A missing record is a line on the console and
   exit 3, and everything else is published. A record that is not proven is a line of `validate`: three states are only a
   notice, and the table says which.

## 5. Agent implementation rules

- Work in the worktree `audit-remediation-planner`, on `planner-02-bundle-record`. Push that branch only; never merge.
- **May be adapted:** helper names, the layout of tests, the wording after the fixed part of a message. **May not:** the
  invariants, the reasons and notices, the exit codes, the order of steps in D-4, the scope, the meaning of a test.
- The lead writes the writer and the check. A second agent (Sonnet) may write the guides after the code is green. Every
  agent has an explicit model, shown in the run log.
- One coherent green commit, or more at green points. Count with `tools/prsize` before the draft is opened.
- The pull request begins with "🚨 Existing tests changed — additional review required" and names the one list.

**Halt, and tell the owner, when:**

1. A decision that [blocks 02](implementation-plan.md#answer-before) has no answer, or 01 merged without rows 3 and 5 of
   the table of differences.
2. Any other existing test or saved output changes, or a file outside section 3 is needed.
3. A replay of unchanged evidence gives other bytes, or a condition on an ecosystem seems necessary.
4. A real folder gives an error of `Build` or `plan_not_placed`. Report the folder; do not add a case for it.
5. The same test fails three times without a clear next step, or a standard matches that section 1 does not name.

## 6. Acceptance criteria

| # | Criterion | Test or check |
|---:|---|---|
| 1 | `run`, external `ingest`, `ingest --raw`, `enrich` and `report` each write a record that is valid against the published schema, before `renderAt`. `enrich` without `raw/` writes none and takes an older one away | `TestEveryCommandWritesThePlan` |
| 2 | A run at one time and its `ingest --raw` at another give equal records, while `findings.json` differs. A moved folder and `report` give the same bytes | `TestPlanRecordReplays` |
| 3 | The bytes follow D-3: compact, no HTML escape, one line feed, `[]` for an empty list. `--pretty` does not change the form. It indents `remediation.json`, so the digest of that file in `inputs` is another one, and nothing else differs. `Decode` of `Encode` gives the same record | `TestSavedForm` (shared package); case in `TestPlanRecordReplays` |
| 4 | Each state of [the table](#the-states-of-a-bundle) has the result, reason or notice, text and exit code that stand there. No changed value of a record passes for the record of the folder | `TestPlanStates` and the tests named there; `TestPlanDamageIsSeen`, `TestPlanRebuildNamesTheFile`, `TestPlanNoticeShowsNoOtherText`, `TestPlanAndEvidenceAreBothChecked`, `TestPlanIsReadByValidateOnly` |
| 5 | An old folder prints the same `validate` output as before; `report` then gives it a record with the evaluator that it names (10 for `legacy10`, 11 for `pre-target`) and the build that runs, and changes no byte of `dependencies.jsonl` | `TestOldBundlesGetARecord` |
| 6 | **Two consumers disagree.** One target is changed in the saved record: `validate` refuses it. One target is changed in a row, with its digest in `run.json` corrected and the old record kept: it is `plan_stale`. With the digest in `inputs` corrected too: `plan_mismatch`. The stale case holds also when another build wrote the record. `report` repairs each | `TestPlanReadersDisagree` |
| 7 | When `Build` returns an error, no record is there, an older one is gone, standard error has one line `plan: not written: …`, the command ends with 3, and all other files are those of the same run without the failure. In a run whose threshold is met it is 3 too. When the made record cannot be saved, the command ends with 3 and the folder is as it was | `TestPlanNotWrittenIsSaid`, `TestPlanWriteFails` |
| 8 | With `digest_unbalanced` in a repository with an npm and a PHP project, npm has the reason and no steps, also when it is not the project that failed. PHP keeps its plan | `TestUnwrittenDigestShowsNoSmallerPlan` |
| 9 | `AffectedCopies` equals the header's flag and count for each project whose digest was written, in every folder under `audit/testdata` that has one | `TestAffectedCopiesEqualTheHeader` |
| 10 | `report` without `raw/` leaves the record's bytes and prints "not checked against the evidence". Without a record it prints what it printed before | `TestPlanWithoutRawIsNotChecked` |
| 11 | A run with `--replace` over a folder with a changed record leaves only the new one | Case in `TestEveryCommandWritesThePlan` |
| 12 | The published schema, its embedded copy and 01's draft are equal. `audit query schema remediation-plan` prints it byte for byte, and the message for an unknown kind names it | `TestPublishedSchemasMatchEmbedded` (exists), `TestPublishedPlanSchemaIsTheDraft`, `TestQueryPlanSchema` |
| 13 | **Row 4.** Each step of DVWA has the form `lockfile`, the path `vulnerabilities/api/composer.lock` and an open digest | `TestPlanOnRealBundles` |
| 14 | **Row 7.** DVWA counts 1 of `packages`. A repository made of an npm and a Python fixture has one record with two projects and a unit named at every count | `TestPlanOnRealBundles`, `TestTwoUnitsInOneRecord` |
| 15 | **Row 8.** ThreatByte has no steps, shape `none`, the reason `pins_without_order` with its place to look, and `affected` 4 packages | `TestPlanOnRealBundles` |
| 16 | On the full folders the facts of [the table below](#rows-4-7-and-8-on-real-folders) hold, and each replay gives equal records | `TestPlanOnSavedBundles`, run by the lead; its output in the pull request |
| 17 | With the typed facts of [01, D-5](01-plan-record-and-order.md#d-5--where-versions-state-a-line-is-set) held constant, another ecosystem label changes only the label. `planFacts` is the one place that reads them, and the manifest's name, by the ecosystem's name, and has no condition on one | 01's test holds the function and the adapter. Review of the diff for a condition on a name |
| 18 | `git diff --name-status` against the base shows no existing file under a `testdata/` folder and one existing test file, `schema_test.go`, with one changed line | Command in the pull request |
| 19 | The guides say what [the table](#user-guides) lists, and a reader who did not write them follows them on real output | The check described there |
| 20 | `go test ./... -count=1`, `go test -race ./audit/cli ./internal/remediationplan`, vet, format, `docguard` and `mdlint` are clean | Commands |
| 21 | **One of two projects cannot be placed.** The record is written, that project says `plan_not_placed`, the other has the plan that it has alone, standard error names the project, and the exit code is that of the run without the failure | `TestOnePlanMissingIsSaid` |
| 22 | The bytes of three committed folders equal `expected/<algorithm>/`. With one byte changed and the same number the test fails with "the bytes changed: raise `algorithm`", and `-update` writes over no file | `TestPlanBytesChangeOnlyWithAlgorithm` |
| 23 | No file under `audit/testdata/remediation-plan/`, a compressed one after it is unpacked, holds `/Users/`, `/home/`, a Windows user folder or the home folder of who runs the test. **Each of the three folders there replays** with `ingest --raw` | `TestPlanFixturesNameNobody`; `TestLifecycleLegacyBundles` (exists), whose output names the three folders |

## 7. Test strategy

`TestPlanStates` is one table that changes a copy of one real small run, as `TestEvidenceValidate` does. States that
need another folder have their own test.

**What 02 can say of "the consumers agree".** Its consumers are the writer, the replay, `report` and `validate`;
criterion 6 holds them together. The [full test](implementation-plan.md#data-change-trace) with the page, `inspect` and
the report's summary line belongs to 04, and grows in 05 and 07.

**Mutation checks.** Each is switched off once, alone, and the named test must fail for that reason:

| Switched off | Must fail |
|---|---|
| The comparison with the rebuilt bytes | `TestPlanStates`, `TestPlanReadersDisagree` |
| The comparison of `inputs` · of `facts_sha256` | `TestPlanStates` (`stale`, `stale facts`), and the existing `TestQuerySchemaAndValidate` |
| The comparison of the build | `TestPlanStates` (`another build, other bytes`) |
| The saved `identity.build` is copied into the rebuilt record before the comparison | `TestPlanStates` (`another build, equal bytes`) |
| The digests of `inputs` are asked before the build | `TestPlanStates` (`stale, another build`) |
| The algorithm is read before the closed schema | `TestPlanStates` (`another algorithm`, which also has an unknown word) |
| The version check | `TestPlanStates` (`future version`) |
| The digest of `findings.json` stays out of `inputs` | `TestPlanRecordReplays` |
| `AffectedCopies` instead of the header | `TestUnwrittenDigestShowsNoSmallerPlan` |
| The name in `managed`, and in the list of `enrich` | `TestEveryCommandWritesThePlan` |
| The notice of a failed build · its exit code | `TestPlanNotWrittenIsSaid` |
| The number stays while one text of the record changes | `TestPlanBytesChangeOnlyWithAlgorithm` |
| One of the three fields of a build is not compared, or only one is | `TestPlanStates` (`another build, other bytes`, one case for each field) |
| The folder in front of a Python input | `TestTwoUnitsInOneRecord` |
| The folder, or the ecosystem, when a project takes its rows, candidates or reasons | `TestProjectsOfOneFolderKeepTheirFacts` |
| A limit that `run.json` names is asked before the damaged raw evidence | `TestUnwrittenDigestShowsNoSmallerPlan` |
| The line, or the schema, in the mode of the folder | `TestOldBundlesGetARecord` |
| The exact keys of the head · of the rest of the record | `TestDecodeRefuses`, `TestPlanStates` · `TestDecodeReadsExactKeys` |
| A key given twice · below the top · asked before the version | `TestDecodeRefuses`, `TestPlanStates` (`gives a key twice`) |
| A refused write ends the command · the staged folder is removed | `TestPlanWriteFails` |

### Rows 4, 7 and 8 on real folders

**In Git:** two real run folders, re-evaluated with evaluator 14 from the saved runs of the published samples, without
their reports: `ThreatByte` (Python, flat requirements) and `DVWA` (PHP). Together 27 files and about 400 KB. The
reader is `TestPlanOnRealBundles`. A third folder, the copy of `node-ordering` (11 files, about 80 KB, made up), serves
[the guard](#what-guards-the-number). Larger ones are not committed; capital's `raw/` alone has 5 MB. The committed folders
hold no record: the tests write one, and `expected/` holds the bytes.

**No path of a person.** The saved output of ThreatByte's audit tool (`raw/projects/1/python/1/stdout.json`) quotes a
published advisory, and that text has a local path of a stranger's machine twice. DVWA has none. A fixture must not carry
it. So the folder is made in one of two ways, and its `README.md` says which:

1. from a flat Python project whose saved text has no such path; or
2. from ThreatByte. After the replay, each such path is replaced by `[local path]`, the text of Audit's own cleaning
   (`filePathToken` in `audit/internal/model/clean.go`). Then **every digest that depends on the file is corrected:** in
   `findings.json`, in `raw/comparison-context.json`, and in `raw/run.json` for all three. An `evidence.json`, which the
   fixture does not have, would hold one too.

**What the `README.md` also says:** "In way 2 the folder is an edited copy and not the output of a run. When a repaired
reader refuses a folder, the folder and its file under the current number are made again in one pull request, with the test
change alert. The number stays, because no rule of the plan changed." The old file under the number is deleted first, because
`-update` writes over none.

*Tried on 2026-12-28* (reviewer of pass 2, and again by its fixer): `validate` accepts the folder, `ingest --raw` replays it
with an equal `remediation.json`, and the tests of `audit`, `agent` and `internal` pass with the folders added. With only the
digest of the changed file corrected in `run.json`, `ingest --raw` refuses the folder. The existing
`TestLifecycleLegacyBundles` replays every folder under `audit/testdata`, so a folder that cannot be replayed is no fixture.
Criterion 23 checks all three folders. The script is `clean_fixture.py` in
`<container>/_test-findings/audit-lane-reviews/planner-plan/pass2/scripts-specs/`.

**Outside Git:** `TestPlanOnSavedBundles` reads the folders that `AUDIT_PLAN_BUNDLES` names, the variable of 01, and is
skipped without it, as `TestSavedBundleDigests` is.

| Folder | Row 4: after each step | Row 7: units | Row 8: no order |
|---|---|---|---|
| `juice-shop` | `package-lock.json` in `.` and in `frontend` | Two projects with a plan, 58 and 11 copies | — |
| `vuln-nextjs` | `pnpm-lock.yaml` | 10 copies | — |
| `capital` | `frontend/yarn.lock` | **94 copies in `frontend`, 3 packages in `.`** | `.`: `pins_without_order` |
| `DVWA` | `vulnerabilities/api/composer.lock` | 1 package | — |
| `ThreatByte`, `Damn-Vulnerable-GraphQL-Application` | — | 4 and 13 packages | `pins_without_order` |
| `vuln-symfony`, both `vuln-yarn` | From 01's [fresh evidence](01-plan-record-and-order.md#fresh-evidence) | 29 packages in the saved run | — |

**What no real folder shows:** two projects in one repository that both have an ordered plan in different units (M1 of
01 holds it by hand, and criterion 14 has a made-up repository), and the form `package_digest` (F2 of 01).

### User guides

| Page | What it will say |
|---|---|
| `docs/audit/reference/records.md` | New section "Remediation plan": what the file is, its parts, that it is built from two files and names them, the closed reasons, and "Can I trust a copy?": run `validate`; exit 0 and no line means proven, a notice means not proven, exit 3 without a line for the record means not checked, and without `raw/` nobody can check it |
| `docs/audit/findings-schema.md` | One row in the table of files and schemas |
| `docs/audit/query.md` | `validate`: the reasons, the three notices and what to do. That a difference does not say that somebody changed the file. `schema`: the new kind |
| `docs/audit/how-it-works.md` | One row in "Files in a run" |
| `docs/audit/reference/manifest.md` | One sentence: `run.json` names neither `evidence.json` nor `remediation-plan.json`; both are built again to check them |
| `docs/audit/reference/commands.md` | `report` also writes the plan record. `enrich` without `--remediation-facts` leaves a record without a plan |
| `docs/audit/reference/rules/evidence.md` | The name in the list that `--replace` owns |
| `docs/audit/guides/troubleshooting.md` | One row: the plan file is missing, stale, from another build or refused |
| `docs/audit/guides/ci.md` | Exit 3 also when the plan's record could not be made, with the other files published |
| `docs/automation.md` | "When the job is red", the row of exit 3: also when the plan's file could not be made; the log then has the line `plan: not written`. A project that cannot be placed keeps exit 0, or 1 at the threshold |

`guides/results.md` stays: it does not list the files of a folder, and 03 changes it with the page. Every page says that
the reports still show the plan. What is true of each: `report.html` shows it for every project that has one. `digest.md` lists
steps only for a project whose installed copies Audit counts (npm, pnpm, Yarn), and says for a Composer or Python project
that it has no step-by-step plan. `summary.md` follows the digest. For flat Python requirements `report.html` numbers its
recommendations, although no order is saved and the record has none, and a package can be without one. `records.md` says this in full.

**The check that follows a guide.** An agent (Sonnet) that did not write the guides gets the pages and the folders of
capital and DVWA. It answers from them alone: which file holds the plan, which project has none and why, whether this
copy can be trusted, and what to do after one target was changed. It lists each place where the output and the text
differ. The list and its repair stand in the pull request.

### The trial

A sketch in `<container>/_test-findings/audit-remediation-planner/spec-02/` (`sketch.patch`, the changed copy, the test
output, `prsize-trial.sh`): a changed copy of `6f7de7973` that writes a **placeholder** record (projects, counts, row
IDs) through the real commands.

| What was tried | Result |
|---|---|
| The tests of `audit`, `agent`, `internal`, `tools` with the file written by every command | The two failures of D-5. With step 6 and the one list entry, only the placeholder schema failed, for missing descriptions; with those added, that package passes |
| `ingest --raw` with the clock of the machine on juice-shop, vuln-nextjs, capital, ThreatByte | The record, `remediation.json` and `dependencies.jsonl` equal; `findings.json`, `evidence.json`, `digest.md`, `run.json` and the two reports differ |
| `report` on `legacy10`, `recommendations/bundle`, one `pre-target` folder, `node-ordering` and `python-eol-plan` of `agent-intake`, `inventory-bundle` | Each got a record that `validate` proves |
| Time of `validate` with and without the record, three times each | Up to 0.13 s more, of 0.3 to 1.2 s. The sketch built the digest again; D-2 does not |

**It did not run:** 01's function, `report` writing before the reports, the failure of `Build`, the version check, or
the texts of the table. The build does not start from the sketch.

**Left out on purpose:** tests of places, units and counts (01), and a test of the form of `evidence.json` (exists).

## 8. Execution sequence

**First failing test:** `TestPlanRecordReplays`, a run and a replay with two clocks.

1. **The saved form.** Why: writer and reader must share one form. `saved.go`, the schema in both folders, the entry in
   `schema.go` and the one list. Run: `go test ./internal/remediationplan ./audit/internal/schema -count=1`.
2. **The one function and the writer.** Why: everything else compares with it. `AffectedCopies` first, then
   `plan_output.go`, then the calls in `publishWith`, `enrich.go` and `report.go`.
3. **The check.** Why: a file that nobody can prove is no contract. `query_plan.go` and the table of states.
4. **Real folders.** Cut the two fixtures, without a path of a person and with every digest corrected; copy
   `node-ordering`; run `go test ./audit/cli -run TestLifecycleLegacyBundles -v -count=1`, which must name and pass the
   three folders; write `expected/1/`, and read the three files; run `TestPlanOnSavedBundles` on the full ones.
5. **Guides,** their check, the mutation checks, the architecture pages, the indexes, the full test run, the count.

```go
// internal/remediationplan/saved.go
const FileLimit = 16 << 20

type OtherVersionError struct{ Found string } // the text of the table
type OtherAlgorithmError struct{ Found int }
type DoubledKeyError struct{ Place string }

func Encode(r Record) ([]byte, error)
// Decode refuses a key given twice. Then it reads the version, then the algorithm, then the whole record, and refuses an
// unknown field, also one that differs from a field only in its case.
func Decode(data []byte) (Record, error)

// audit/internal/digest/build.go
// AffectedCopies is the number of affected copies of a project, and whether its copies were computed.
func AffectedCopies(in Input, p model.Project) (int, bool)

// audit/cli/plan_output.go
const planName = "remediation-plan.json"

var buildPlan = remediationplan.Build // tests replace it to reach the failure

// planFacts reads an ecosystem's manifest name and typed facts. It is the one lookup by name, and it has no condition.
func planFacts(ecosystem string) (manifest string, lines bool, versions *model.VersionScheme, ranges model.RangeMatcher)

// plan makes the record from the saved files. rows are those that the manifest names.
func (q *queryBundle) plan(rows []depdigest.Record, build model.RunBuild) ([]byte, error)
// writePlan writes it into the staged folder. notices are the lines for standard error, and missing says that there is no
// record, which makes the exit code 3.
func writePlan(q *queryBundle, rows []depdigest.Record, stage string) (notices []string, missing bool, err error)

// audit/cli/query_plan.go
func (q *queryBundle) validatePlan() (object, bool, error)
```

`report` gives `writePlan` the manifest that it is about to write and the rows of `planReportDigest`, because
`raw/run.json` is replaced only after the publish. **What 03 and 04 use from here:** `Decode`, the file in the staged
folder before `renderAt`, the words "not checked against the evidence", and the same function through a replay.

**One case, settled with [03, D-1](03-page-stage-1.md#d-1--who-writes-the-page-and-from-what):** `report` without `raw/`
leaves the record where it is and puts none into the staged folder. The page is then left where it is too, because it was
drawn from that record. The name of the record, and later that of the page, is therefore not in the list that `report`
gives to `publish` in this case; `publish` takes away every listed name that is not staged.

## 9. Definition of done

- [ ] The reading of section 1 is done, and the standards were looked up again for the final file list.
- [ ] Every decision that [blocks 02](implementation-plan.md#answer-before) is answered, and the answers are in the run log.
- [ ] Criteria 1 to 23 hold, each with its evidence in the pull request.
- [ ] Every mutation check of section 7 was made and is listed.
- [ ] The diff has the files of section 3 only. The count of `tools/prsize` stands in the pull request beside 37.
- [ ] A verifier that did not write the code checked every criterion. No finding is open.
- [ ] Both indexes name the state. The pull request is a draft, links this page and begins with the test change alert.

## 10. Open questions

The [list in the plan](implementation-plan.md#decisions-for-the-owner) has every decision for the owner once, and its column
"Blocks" says [what must be answered before 02](implementation-plan.md#answer-before). OQ-1 is its row L and OQ-2 its row G.

**Answered: every decision that blocks this slice, and those that block 03.** On 2026-12-28 the owner was asked and chose
"Confirm all (Recommended)". That confirms rows G, L, M (2), N, O, S, Q5, Q6, Q9 and Q10, each as the plan's list
recommends. The question named three approvals:

| Row | What the owner approved | Used by |
|---|---|---|
| L | One added line in the existing test `TestSchemaKeywordSubset` | This slice |
| O | A section in the [HTML report standard](../../../standards/html-reports.md) | 03 |
| M (2) | The added optional fields in 01's draft schema under `testdata/` | 03 |

**OQ-1, answered: one changed line in an existing test.** `TestSchemaKeywordSubset` lists every published schema. The new
schema is added to that list, and nothing else in the test changes. *Approved* with row L.

**OQ-2, answered: decision G of the plan.** The record is not named in `run.json`. Checked here (D-5). *Confirmed* with
row G. Row R of the list says what a difference means and what guards the number. A digest there would have taken steps 8
and 10 from D-4, and changed the run schema, both snapshot readers of the Agent and saved manifests.

**One more approval, which this slice did not need.** Also on 2026-12-28 the owner approved, for 02 and 03, that a missing name
may be added to a list that an existing test asserts ("Yes, names in lists"). It covers no other change of an existing test
and no saved output.

**Inherited from [01](01-plan-record-and-order.md#10-open-questions).** None of them changes a file of 02:

| Question of 01 | What an answer changes here |
|---|---|
| OQ-1: decisions A, B, D, E, F, I and Q1 | The content of records, so the expected facts of criteria 13 to 16. No rule of this page |
| OQ-1: decision C, the rows are the plan | If only plan actions count, `dependencies.jsonl` leaves `inputs`, criterion 8 falls away, and capital's plan covers 24 copies |
| OQ-2, one unit for each forced version; OQ-3, where such a unit stands | The units in the file. After 02 merged, a change also raises `algorithm`, and older records get the notice |

Rows P (a failure costs only what it concerns, and exit 3) and R (the build in the record) are the lead's answers to review
pass 1, and are built in here. *Answered:* the owner confirmed both on 2026-12-28, with
[the decisions that block 01](01-plan-record-and-order.md#10-open-questions). Row V names the fixture's path, for information.

Decision H (`summary.md`) belongs to 05 and changes nothing here. Decision M, on 01's draft schema and hand records,
concerns 01 and 03; `TestPublishedPlanSchemaIsTheDraft` is the reason why 03 must change the draft together with the
published schema.

## 11. Run log

`.zazz/ephemeral/audit-remediation-planner-run-log.md`, section "02", appended and never rewritten: standards checked,
answers to section 10, the folders used with their commits, phase results, deviations, mutation checks, the walk through
the guides, the verifier's report, each agent with its model. A session starts by reading this page and that section.

## 12. Agent implementation prompt

```text
You are the lead (model: Opus) for slice 02 of the Audit remediation planner in the Zazzles repository.
Worktree: audit-remediation-planner. Branch: planner-02-bundle-record, from stage after 01 merged. Verify both, and
git status, first.

Contract: .zazz/specifications/initiatives/audit-remediation-planner/02-record-in-the-bundle.md. Read it end to end,
then sections "01" and "02" of .zazz/ephemeral/audit-remediation-planner-run-log.md, then what section 1 names.

1. Stop if a row of the plan's list whose column "Blocks" names 02 has no answer, or if 01 merged without rows 3 and 5 of the table of differences. Log the answers.
2. Look the file list of section 3 up in .zazz/standards/index.yaml.
3. Work through section 8 in order, test first. Tracking is the run log only.
4. You may give the guides to one agent (model: Sonnet) after the code is green. Put the model in brackets at the start
   of its description. Another agent (model: Sonnet) follows the guides on real output, as section 7 says.
5. No condition on an ecosystem's name. One line of one existing test changes, and no saved output.
6. Halt on any condition of section 5.
7. Run the mutation checks of section 7 and the checks of section 9.
8. Start a verifier (model: Opus) that did not write the code:
   "Verify slice 02 against its specification, section 6. Run the test or command of each criterion yourself. Change one
   target in a saved record and run validate. Compare the diff with section 3. Change nothing in the checkout. Return
   PASS or FAIL for each criterion with evidence."
9. Open a draft pull request to stage. Begin it with the test change alert. Give the evidence for each criterion and the
   count. Do not merge.
```

## 13. Implementation and review change log

**2026-12-28, before approval and before any build** (editor, model: Opus). 02 was brought into agreement with 01, 03 and
the plan.

| Section | Change | Reason |
|---|---|---|
| D-1, 8 | `report` without `raw/` leaves the page of 03 too | 03 would have removed the page and kept the record |
| D-6 | The sentence on `algorithm` is the one of 01 and 03 | One rule, one wording |
| States | A row for `evaluation_unsupported` | 01 has the new reason |
| Disagreements | Resolutions say what the plan, 01 and 03 took over | The rows were requests, and are done |
| 3, 10 | The plan has the count of the sketch; pointer to the one list of decisions | One list for the owner |

**2026-12-28, review pass 1** (two independent reviewers, model: Opus; repaired by a fixer, model: Opus, that is neither
reviewer nor author). Before approval and before any build.

| Finding | Section | Change | Reason |
|---|---|---|---|
| Plan rock 3 | D-2, D-4, the states, criteria 5 and 22 | `identity.build`; the notice `plan_other_build`; `plan_mismatch` only for the same build, with a text that blames nobody; `plan_invalid` and `plan_not_rebuilt` for what is no comparison; a test that guards `algorithm` | An honest record of an older build was called changed. The lead's decision R |
| 01-C, 03-A | Invariants 3 and 5, D-1, criteria 7 and 21 | One project's failure stands in the record. A missing record ends with exit 3 | The lead's decision P. The invariant "never an exit code" is given up |
| 01-D | Criterion 17, section 8 | `planFacts` gives the typed facts | The adapter no longer looks anything up by name |
| 02-A | D-2, D-4 step 7, `stale facts` | `identity.facts_sha256` | New findings alone looked like a wrong record |
| 02-B | Real folders, criterion 23 | No path of a person in a fixture | A stranger's path was about to be committed |
| 02-C | D-4 | As plan rock 3 | The same gap |
| 02-D | D-5, disagreement 7 | One more test that walks the folders; the row names the build and `algorithm` too | Complete |
| — | 3, user guides | 36 counted, 31 fixtures; `guides/ci.md` | Follows from the rows above |

**2026-12-28, review pass 2** (two fresh independent reviewers, model: Opus; repaired by a fixer, model: Opus, that is no
reviewer and not the fixer of pass 1). Before approval and before any build.

| Finding | Section | Change | Reason |
|---|---|---|---|
| Plan 1 | D-4, the states, criterion 6, mutation checks | The record is built again first, with the build that it names. The build is asked only when the bytes differ, and after the digests of `inputs` | Every other build gave "not proven", also for equal bytes. That hid a stale record and a changed one |
| 02-E | D-5, real folders, criterion 23, sequence | Every digest that depends on the cleaned file is corrected, and each folder replays | The folder of pass 1 made the existing `TestLifecycleLegacyBundles` fail |
| Plan 7 | 3, "What guards the number", 42 fixtures | The third folder is a copy that no test writes | Each new evaluator would have raised `algorithm` for a wrong reason |
| Plan 4 | 3, user guides, 37 counted | `docs/automation.md` | It explains exit 3 to who runs a job |
| Plan 3 | 3, 5, 9, 10, 12 | What blocks 02 stands in the plan's list only | It stood in several places, and they differed |

**2026-12-28, review pass 3** (one fresh independent reviewer, model: Opus; repaired by a fixer, model: Opus, that is neither
the reviewer nor an earlier fixer). Before approval and before any build. The number is that of the finding.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 3 | Criterion 23 | A compressed file is unpacked before the search for a person's path | Each folder has `raw/remediation-inputs.json.gz`, and a search of its bytes finds nothing |
| 5 | D-4 step 6, mutation checks, section 8 | This program builds the record, and only the field `identity.build` is copied. `plan` is given the build | It could be read as if an older program were needed, and the function had no way to get the build |
| 7 | "What guards the number", real folders | What an edited folder is, and what to do when a repaired reader refuses one | The page said that the input never changes |

**2026-12-28, the build** (builders A and B, model: Opus). Readings where the page was silent or differed from the code. No
reason, notice, exit code or order of steps changed.

| Section | Reading or change | Reason |
|---|---|---|
| 3 | `record.go` is in the table | `Encode` moved out of it |
| D-1 | `compare` and `evidence --link` do not check the plan, although they use the code of `validate` | They judge what a folder found. A plan of a later version would otherwise stop a comparison |
| D-1 | A named `dependencies.jsonl` that fails its digest leaves the record, although `report` can build the rows again | The table of D-1 names this case |
| D-2 | A folder that names neither rows nor a limit, and whose rows `report` cannot build, has the reason `digest_unbalanced` | The page has a reason for a limit only |
| D-2 | A failed project with findings has a plan; without findings it is not audited | One lockfile of two can fail |
| D-2 | With several Python inputs the lockfile of a step is open | The saved data does not say which one a step changes |
| D-4 | `inputs` are compared as a whole list: another path, a missing or an added file is other evidence too | A folder that lost or got its rows has other evidence, and no digest differs |
| D-4 | The schema does not give the revision its form, as the page said; the code does | The published schema is 01's draft byte for byte |
| D-4 | A wrong `evidence.json` does not hide a wrong record: both have their line | One command shows every fault that it can |
| D-4 | A break of the schema is said in the words of the schema's reader; what only the types refuse, such as `1.0` for the algorithm, in those of `Decode` | Only the first names the place |
| What guards the number | The case `another algorithm` changes the number of a record. No file of an older number exists yet | This is the first number |
| 7 | `vuln-symfony` counts 30 packages in the fresh run, and 29 in the older one | New advisories |
| 7 | `README.md` also names the owner's approval for a changed fixture | The last review of this page asked for it |
| 8 | `writePlan` is given the build. `reportCommand` is `reportWith` and has the environment, and `plan_output_test.go` keeps the old form | `report` needs the build, and an existing test calls the old form |

**2026-12-29, verification and the guides followed** (verifier, model: Opus; guide follower, model: Sonnet; repaired by a
fixer, model: Opus, that is neither a builder, the guide writer, the verifier nor the follower). No byte of a record changed.

| Finding | Section | Change | Reason |
|---|---|---|---|
| V-1 | Invariant 6, D-2, the five questions | [The justification](#the-one-branch-on-a-field-of-one-ecosystem) of the branch on `python_inputs`. The branch stays | Only one ecosystem can set the field. No common fact in the saved files names the file |
| V-2 | Criterion 3 | `--pretty` changes one digest in `inputs`, and nothing else | It indents `remediation.json`, whose digest D-2 puts into the record |
| V-3 | 3 | `01-plan-record-and-order.md` is in the table | Its state line says that 01 merged |
| V-4 | `index.md` | 01 is merged, and 02 has its draft, in "Documents by date" too | The rows were out of date |
| V-5 | User guides, `query.md` | What each report shows, by ecosystem; one sentence in `query.md` | "Still in `digest.md`" is not true for Composer and Python |
| V-6 | Criterion 17, section 8 | `planFacts` also gives the manifest's name | A second lookup by name stood beside "the one lookup" |
| G-1 | User guides, `records.md`, `query.md` | "Proven" needs exit 0 too. Exit 3 without a line for the record means not checked | `validate` ends at an invalid file before it reaches the record. Only a fault of `evidence.json` does not stop it |
| G-2 | `records.md`, `how-it-works.md` | Where the plan of a Composer or Python project is shown, and what to use when `digest.md` has none | No page said it |
| G-3 | `query.md` | `report` refuses the folder for a directory or another special file too | The list named only a link |
| G-4 | `query.md` | The example holds for a record of the running build; another build's gives `plan_other_build` | The condition was missing |
| G-5 | `troubleshooting.md` | When `report` leaves an old record; nothing is printed for an absent one | The row did not say it |
| G-6 | `records.md` | `source` and its values, `versions_state_lines`, `option_a`, `written_by_both`, `facts_sha256` | The example printed a field that the page did not explain |
| G-7 | `records.md` | What to do after `plan_not_placed` and after `plan: not written` | The page named the lines only |
| G-8 | `guides/ci.md` | "Exit 3 also covers" | It could be read as every exit 3 |
| G-9 | `records.md` | The build that the record names may differ | The bytes are equal but for that field |
| G-10 | None | None here. `docs/audit/README.md` gets its pointer in 03 | The plan gives that page to 03 |

**2026-12-29, review pass 1 of the build** (two fresh reviewers, model: Opus; repaired by a fixer, model: Opus, that is neither
builder, guide writer, verifier, follower nor reviewer). No byte of a record changed.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 1a-1 | 7, 3 | Tests for five rules that could be switched off: each field of a build, the folder of a Python input, two projects in one folder, a named limit, the current mode in an older folder. `plan_failure_test.go` is split off | The code was right, and no test held it |
| 1a-2 | D-4, the states, 8 | [A key in another case](#a-key-in-another-case) is an unknown field, at every depth | `"Algorithm":2` at the end of a sound record gave a notice and exit 0 |
| 1a-3 | Invariant 3, D-1, criterion 7, `records.md`, `automation.md` | A record that cannot be made does not stop the publish. One that the disk refuses ends the command and leaves the older folder. The code is as it was | The page said "never", and the code treats every file alike. Row P of the plan says "cannot be written" and is read as "cannot be made" |
| 1a-4 | D-4 | One sentence on a changed evaluator number in `raw/run.json` alone | The state was not named |
| 1a-5 | None | `written_by` keeps the version and the revision, also when only `vcs_modified` differs | D-4 names these two fields, and a third would change the line that the tests hold |
| 1a-6 | D-2 | The justification names the reader in `package_plan.go` | It asks for the same field |
| 1b-1 | `records.md`, user guides | The report numbers its recommendations for flat Python requirements. No order is saved for them, and a package can have none | The page said the opposite of what three reports show |
| 1b-2 | 10, D-5 | The owner's answers, with date and scope | The page still asked |
| 1b-3 | None | None here: the description of the pull request, corrected by the lead | It names the runs and their commits |
| 1b-4 | "What guards the number", `README.md` of the folders, the test's comment | What a green result does not cover, and when else the number goes up | A maintainer meets the guard there. The tests of 01 are not edited |

**2026-12-29, review pass 2** (two fresh reviewers, model: Opus; repaired by a fixer, model: Opus, that is neither builder,
guide writer, verifier, follower, earlier fixer nor reviewer). No byte of a record changed.

| Finding | Section | Change | Reason |
|---|---|---|---|
| 2a-1 | D-4, the states, 7, 8, `query.md` | [A key given twice](#a-key-given-twice) is refused, at every depth and before the version. `Decode` reads the keys from the tokens of the file, no longer from a decoded value | The second of two equal keys hid the first with all it held, so a key in another case reached the record. `"algorithm":2` gave another answer at the start than at the end |
| 2a-2 | None | Tests only: a clean project whose copies were computed, and a text in front of a version. The rules of D-1 to D-4 and the states were compared with the tests one by one, and cases were added for those that had none | The code was right, and no test held it |
| 2a-3, 2b-1 | User guides, two code comments | "Made" in place of "written" | D-1 has two cases: a record that cannot be made, and a file that the disk refuses |
| 2a-4 | D-1 | The order of the lines on the console, and a test of it | The page did not state it |
| 2b-2 | None | None here: the description of the pull request, corrected by the lead | It had an old count, and left out a file |
| 2b-3 | `README.md` of the folders | The command stands under the sentence that names it | Another paragraph stood between them |
| 2b-4 | `rules/evidence.md` | `report` exits 3 when it fails or cannot make the record | The page said that it always gives the saved exit code |

**2026-12-29, the number of the rules in seven tests** (lead, model: Opus). The owner approved it on 2026-12-29 ("Yes, split
them"). No product code and no byte of a record changed.

| Section | Change | Reason |
|---|---|---|
| 7 | `TestSavedForm`, `TestDecodeRefuses`, `TestDecodeReadsExactKeys`, `TestSavedFormHasOneLimit`, `TestPlanStates`, `TestOldBundlesGetARecord` and `TestPlanNotWrittenIsSaid` take the number from `Algorithm`, and another number is `Algorithm+1`. Each case stays | [03](03-page-stage-1.md) raises the number. The tests held it as a literal, and each later number would have changed them again |
| 7 | `TestPlanNotWrittenIsSaid` also expects no `remediation-plan.html` where there is no record | 03 writes that page from the record. Until then no command writes the file, and the line has no effect |

**Open, outside this slice's files:** `audit query validate --format table` has fixed columns (`audit/cli/query_table.go`) and
shows no notice, neither these three nor those of `evidence.json`. Such a line says `valid` and nothing more.
