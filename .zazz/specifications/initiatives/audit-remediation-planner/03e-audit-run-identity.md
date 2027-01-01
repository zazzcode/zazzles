# Audit remediation planner 03e — Which audit run a plan belongs to

**Worktree / branch:** `audit-remediation-planner` · `planner-audit-run-identity` · **Base:** the branch before it in the
[implementation plan](implementation-plan.md)
**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted:** 2026-12-29 (model: Claude Opus 5.6) · **State:** built on
`planner-audit-run-identity`, not reviewed. The owner gave the go on 2026-12-29
**Belongs to:** the [improvements of Audit's data](implementation-plan.md#the-data-that-the-page-is-missing)

[Capability](#capability) · [Key data](#the-key-data-of-a-run) · [Decisions](#decisions) · [Proofs](#the-proofs) ·
[Old and new](#old-and-new-programs) · [Five questions](#the-five-questions) · [Acceptance](#acceptance) ·
[Files](#files-and-size) · [Order](#order-of-work) · [Existing tests](#existing-tests-and-saved-outputs) ·
[For the owner](#for-the-owner)

## Capability

A reader who has a plan, a report or a folder of saved data can say which audit run it is from, and can check that the
plan was made from exactly that data.

The owner, 2026-12-29: "we also need a way to explicitly tie the plan to a given audit run"; "I like UUIDv7 since it can be
sorted by most recent"; "we need the hash to confirm that the data didn't change and is the correct one".

## The key data of a run

| Field | What it answers | Today |
|---|---|---|
| Run ID, a UUIDv7 | Which run is it, and which is the newest? | Missing |
| `generated_at` of the run | When was it made? | In `raw/run.json` and `findings.json`. A replay (`ingest --raw`) replaces it with the time of the replay |
| Target repository: name and Git commit hash | What was audited? | Saved as `target`, the name of the audited folder, and `target_revision` |
| State of the checkout | Is the commit all that was audited? | Missing: nothing says that files had uncommitted changes |
| Hash of the audit data | Is this the same data, unchanged? | In parts: the plan names the digests of `remediation.json` and `dependencies.jsonl`. No page shows them |

The ID finds the run. The hash shows that the data is the same. Neither replaces the other: an ID can be copied, and a hash
does not say which run is newer.

## Decisions

### D-1 — The ID names the run that collected the data

- `run`, and `ingest` with tool files, make a new ID. `enrich`, `report` and a replay keep it, because they work on the data of that run.
- The saved `run` object gets three fields: `run.id`, `run.generated_at` and `run.worktree` ([D-2](#d-2--the-commit-hash-names-the-repository-and-a-mark-says-when-it-is-not-enough)).
  All three are there or none is. `findings.json` and `raw/run.json` hold the same object. A replay and `enrich` already keep it whole, so no code copies the fields.
- The `generated_at` at the top of the two files keeps its meaning: when these files were written.
- The ID is `uuid.NewV7()` of Go's standard library, unchanged, read right after the clock of the run. It has a time and
  random bits. It holds nothing of a user, a computer or a path.
- The program passes the maker of IDs in: `Env.NewID`, set in `audit/cmd/audit/main.go`. Without it no ID is made and none
  is saved. A test sets a function with a fixed ID, as it does today with `Env.Now`. *Why:* the tests that compare two
  runs byte for byte stay as they are ([proof](#existing-tests-and-saved-outputs)). *The risk:* a program that forgets it
  makes runs without an ID. A test of the real program guards that (criterion 1).

*Rejected:* writing Audit's clock reading into the first 48 bits. The IDs stay valid, but two runs in one millisecond lose their
order, and it is one rule more ([proof 2](#proof-2--the-id)).

### D-2 — The commit hash names the repository, and a mark says when it is not enough

The owner asked on 2026-12-29 whether the repository needs a hash of its own, "or a GH commit hash". The commit hash is that hash.
It covers every committed file, so no second hash of the repository is made.

`run.worktree` says whether the commit is all that was audited. It has the words that Code Scan saves for the same fact, and one more:

| `worktree` | When | On the pages |
|---|---|---|
| `clean` | Git reports no change, and Git tracks each file that fixes the installed versions | "no uncommitted changes" |
| `dirty` | A changed, staged, deleted or new file, or a lockfile that Git does not track, also an ignored one | "with uncommitted changes, so the revision is not all that was audited" |
| `no_git` | No `.git` in the target or in a folder above it | "the folder has no Git" |
| `unknown` | All else: no Git program, no commit yet, `.git` only in a folder above, no change found but a `.gitmodules` file, a repository inside this one, a sparse checkout or a file marked in the index, an error or a warning of Git, or 30 seconds are over | "not known whether there were uncommitted changes" |

A checkout that is not clean is audited as before. The state changes no finding, count or exit code.

**How Audit finds it.** Audit runs Git twice, after it read the project, and never with the target's own settings:

1. It makes a private, empty Git folder in the temporary directory, with a configuration of its own, the commit hash that it
   saved, and a copy of the target's `index` and `info/exclude`. The copy of the index keeps its time: with a newer one Git misses a
   change of equal size that was made in the second of the index. Only the objects are read from the target.
2. `git status --porcelain -z --untracked-files=normal --ignore-submodules=all`, with that folder as `--git-dir` and the
   target as `--work-tree`. Any output is `dirty`. The output folder of the run is left out. A warning without output is
   `unknown`: Git ends with 0 when it could not read a folder.
3. `git ls-files --stage -v -z`, the whole index. A lockfile or requirements file of the run that is missing in it is `dirty`. After that
   an entry that `git status` passes over is `unknown`: a repository of its own, also without `.gitmodules`, and each entry whose tag is not
   `H`. A sparse checkout and `--skip-worktree` give `S`, `--assume-unchanged` gives `h`, both give `s`. A change that was found stays `dirty`.

- **Safe:** a target can name programs in `.git/config` that `git status` starts. Switching off hooks and `fsmonitor` is not
  enough: a filter still runs ([proof 4](#proof-4--the-state-of-the-checkout)). With a private folder nothing of that configuration is read. Audit takes `git` from
  `PATH` by the check that it uses for npm (`trustedTool`), so never from inside the target. System and user
  settings, prompts, lazy fetches and locks are off. Nothing in the target is written.
- **Fixed settings:** `core.autocrlf=input` and `core.fileMode=false`, so that a checkout with other line ends or without
  the executable bit is not called changed.
- **What it does not see:** an ignored manifest.
- **No size limit for the copied index.** No existing limit is for a file of this kind, and Audit reads the lockfiles without one too.
- **What it calls `dirty` too often:** a file that only a personal ignore list hides, because settings of the user are off. A lockfile
  inside a submodule, because the outer index does not have it. A touched file of Git LFS can read so. All else that is unsure reads as `dirty` or `unknown`, not `clean`.

*Rejected:* plain `git status` in the target, because it can start a program of the target. *Rejected:* comparing the dependency files with the
commit in Go alone. Audit would have to read Git's packed objects, and it has no list of all files that it read.
*Rejected:* `unknown` for every run until later. It saves two files and about 220 lines, and leaves out what the owner decided.

### D-3 — One new hash, and the existing digests stay

**`data_sha256`** is the SHA-256 of `findings.json` without its top `generated_at`: the other top members, sorted by name, as compact
JSON. It is made from the bytes of the file and not from Go's types, so a later build gets the same hash from an old file.

- It covers every other value of `findings.json`: the ID, time, target, commit hash and state of the run, all findings, and by their digests
  `remediation.json`, the lockfiles and the output of the tools. So the hash belongs to one run. Two runs of
  one commit have different hashes, and it is no way to compare two runs.
- It is equal after a replay of unchanged data and after `report`. It differs after `enrich`, which adds a step to `run`.
- `dependencies.jsonl` is not named by `findings.json`. The plan names its digest in `identity.inputs`, as today.
- **`inputs` and `facts_sha256` stay as they are.** `validate` needs them to tell changed data from other code. *Rejected:* one combined
  hash of all files. It would repeat the two digests that already stand in the plan, and `findings.json` already covers one of them.
- A key that one object has twice is refused, at any depth: a reader merges the two values, and the hash has only the last. `validate` and `report`
  then name the key and exit 3. A folder without an ID is read as before.
- The name is not `evidence_sha256` or `findings_sha256`. `evidence.json` is another file, and its `findings_sha256` is the digest of the whole
  file with the time, which differs after each replay.

### D-4 — Where they stand

| Output | How |
|---|---|
| `raw/run.json`, `findings.json` | `run.id`, `run.generated_at`, `run.worktree`. Target and commit hash as today |
| `remediation-plan.json` | One optional object, `identity.audit_run`: `id`, `generated_at`, `worktree`, `data_sha256`. Target and commit hash stand beside it as today |
| `report.html`, `remediation-plan.html` | A second line in the header: "Audit run `<ID>` · made 2026-12-29 15:38 UTC · `<state>`". The hash in full, as "Data hash", under "Run provenance" of the report and in the table of "About this page" of the plan |

- `algorithm` of the plan's record stays. A folder without an ID gives the bytes of today, and no older build can read a folder with one.
- The plan's schema describes the words of `worktree` and lists them not as an `enum`, because a new list needs a new row in an
  existing test. The closed list stands in the schemas of `findings.json` and `raw/run.json`. The page has no
  sentence for another word and then refuses the record, as it does for every unknown word.
- The page's new statements go into the [catalog](../../../standards/remediation-plan-page.md#the-words-of-the-page).

### D-5 — The check

`audit query validate` builds the plan again and compares the bytes ([02, D-4](02-record-in-the-bundle.md#d-4--how-validate-proves-it)).
Equal bytes stay the proof, without a line. Only when they differ it asks, and the first answer ends it:

1. **New:** the IDs differ, or only one side has an ID: invalid, `plan_other_run`, exit 3. "remediation-plan.json belongs to another audit run".
2. A digest in `inputs` differs, or, **new**, `data_sha256` differs: valid, with the notice `plan_stale`, as today.
3. The rest of 02's list, unchanged: another build, other facts, `plan_mismatch`.

*Why invalid for another run:* no command leaves such a folder, so somebody put the file there. `plan_stale` stays a notice, because an
older build can leave one in ordinary use.

The hash finds a change. It is no signature: a person who can write the folder can change both.

### D-6 — A run without an ID

Folders from before this change stay valid. Their files and both pages keep the bytes of today: no line about the run, and
no hash. No command invents an ID for them. The guide says why the line can be missing.

## The proofs

Made on 2026-12-29 with a trial build of this design. The repository was not changed: the changed files came from a scratch folder (`go test -overlay`).

### Proof 1 — A replay changes one value

Nine saved folders of the samples, each replayed twice with `ingest --raw`: 18 of 18 with exit 0.

| File | Compared | What differs |
|---|---|---|
| `findings.json` | Value by value, between 1,042 (DVWA) and 30,038 (capital) in each | `generated_at`, and nothing else, in all nine |
| `remediation.json`, `dependencies.jsonl` | Bytes | Nothing |
| `remediation-plan.json` | Bytes of the two replays | Nothing. Against the saved one only `identity.build.vcs_revision`, the build that wrote it |
| `raw/run.json` | Value by value | `generated_at`, `advisory_evidence.sha256` and `digest.sha256` that follow from it, and the times under `timings` |

- `data_sha256` was equal in three of three files of each sample, also after the file was indented. The largest file (1.4 MB) took 4 ms.
- In four samples each value was changed alone, 7,426 in all. The hash stayed equal for one value of each: `generated_at`.
- `findings.json` names the digest of `remediation.json` in nine of nine.

### Proof 2 — The ID

Go 1.27 has the package `uuid`: `NewV4`, `NewV7`, `Parse`, `Compare`, `String`. `NewV7` takes no time and no source of random bits. It has
48 bits of milliseconds, 12 bits for the part of the millisecond, and 62 random bits.

| Trial, 10,000 IDs each | Not valid | Out of order |
|---|---:|---:|
| Clock reading written into the first 48 bits, 1 ms apart | 0 | 0 |
| The same, 0.1 ms apart | 0 | 1,232 |
| `NewV7` unchanged, 0.1 ms apart | 0 | 0 |

The third trial read the clock and then the ID: at most 0.23 ms lay between them. So the time in the ID can be one millisecond
later than `run.generated_at`. No check compares the two. Both orders are wrong when a computer's clock is set back, as for every time.

### Proof 3 — The commands

With the trial build: two runs of one target have two IDs in the order of the runs. A replay keeps the ID, the time and the hash, and the plan is
equal byte for byte. `report` keeps all, and `enrich` keeps the ID and gives another hash.

| Changed by hand in a folder with an ID | `validate` says |
|---|---|
| The plan of another run of the same commit | `plan_other_run`, exit 3 |
| The ID in the plan, or no `audit_run` in it | `plan_other_run`, exit 3 |
| A value of `findings.json` that the plan does not read | `plan_stale`, exit 0. Without the new hash it would be `plan_mismatch`. In a folder with advisory data the digest in `raw/run.json` refuses the file first |
| Only `generated_at` of `findings.json` | Nothing: the plan is proven |
| The state in the plan | `plan_mismatch`, exit 3 |

### Proof 4 — The state of the checkout

In a repository whose `.git/config` names a filter program and a monitor program, `git status` with `core.fsmonitor=false` and
`core.hooksPath=/dev/null` **ran the filter**. With a private Git folder neither ran.

| Checkout | Answer | Checkout | Answer |
|---|---|---|---|
| Clean, also with a touched file | `clean` | Clean, SHA-256 objects | `clean` |
| Changed, or staged | `dirty` | Clean, shallow clone | `clean` |
| New lockfile | `dirty` | Clean, linked worktree | `clean` |
| Lockfile ignored by `.gitignore` | `git status` says clean. Hence step 3 | CRLF checkout | `dirty`, and `clean` with the fixed setting |
| Changed submodule | `git status` says clean. Hence `.gitmodules` | Only the executable bit | `clean` with the fixed setting |

A script ran the steps of D-2 for this table before the Go code was written, and the trial build saved `unknown` for every run. `TestWorktreeState`
has these rows and more. Step 3 was tried for a tracked and an ignored file. One `git status` took 30 to 200 ms; 195 ms with 7,034 files. The target's `.git` had the same digests before and after.

## Old and new programs

| Reader | A new field in `run` or in the plan's `identity` |
|---|---|
| `raw/run.json` (`readManifest`), `findings.json` (`report.ReadFindings`), the plan (`remediationplan.Decode`) | Refused: each decoder refuses an unknown field |
| The published schemas of the three files | Refused in current mode: `additionalProperties` is false in `RunRecord` and `Identity` |
| The Agent's intake and its comparison | Their own types ignore it. Both then run the Audit that is built into the Agent, which refuses it when it is older |

- **Old program, new folder:** exit 3 with "invalid or unsupported run manifest" or "invalid or unsupported findings schema" (tried for `query validate`, `ingest --raw`
  and `report`). That is the documented rule for every new field ([data formats](../../../../docs/audit/findings-schema.md)). An installed Agent needs the new version to
  read new folders.
- **New program, old folder:** three of three samples stay valid, and their replays have the same plan byte for byte.
- **So these change together, in one pull request:** the Go types, the check `RunRecord.ValidFor`, the three schemas and their copies.

## Not in it

- A list or a store of runs. Sorting is made possible, not built.
- The address of the repository. It can hold a private name or a credential. `target` is the name of the audited folder, which a person can have renamed.
- The commit hash of a target that is a folder inside a repository. Audit does not save one today.
- The ID in `summary.md`, `digest.md`, `evidence.json`, the console or a comparison.
- What became of the plan's pull requests: [slice 09](implementation-plan.md#the-specifications) names the run by this ID.

### Language-specific conditionals

No rule reads the name of a language or an ecosystem. One place reads a field that only Python projects have: step 3 of
[D-2](#d-2--the-commit-hash-names-the-repository-and-a-mark-says-when-it-is-not-enough) asks for `lockfile.path` of each project and for every
`python_inputs[].source`. The reason is the one of [02](02-record-in-the-bundle.md#the-one-branch-on-a-field-of-one-ecosystem): Audit saves the files that fix the versions of
a Python project as a list. The list is empty for all others, and each path gets the same question and the same answer.

## The five questions

1. **Pattern:** a result that is made from other saved data must name that data and make a change of it visible.
2. **Rule and cases:** D-1 to D-3. A fresh run, a replay, an `enrich`, an `ingest` of tool files, an old folder.
3. **Every language:** yes. The rule stands in the code that saves a run, not in a reader of a language.
4. **Simplest version:** the hash alone. Lost would be the order of runs and a name that a person can use.
5. **Failure:** a plan of another run or of changed data is named as that. A missing ID is no error. A state that Audit cannot find is `unknown`.

## Acceptance

Each criterion has a new test.

| # | Criterion | Evidence |
|---|---|---|
| 1 | The real program gives each run a valid UUIDv7. Two runs of one target have different IDs, and sorting the IDs gives the order of the runs | `TestProgramNamesItsRuns` in `audit/cmd/audit`, with the environment that `main` uses |
| 2 | `run` and `ingest` of tool files make an ID. A replay, also with `--reevaluate`, `report` and `enrich` keep the ID, the time and the state | `TestAuditRunIsKept` in `audit/cli` |
| 3 | After a replay of unchanged data at a later time `data_sha256` and all bytes of the plan are equal | `TestAuditRunIsKept` |
| 4 | Each value of `findings.json` that is changed alone changes the hash, except the top `generated_at` | `TestDataHashSeesEachValue`; `TestFindingsOfARunHaveNoKeyTwice`; `TestRefuseDoubledKey` in `internal/remediationplan` |
| 5 | Each row of the table in [proof 3](#proof-3--the-commands) gives its answer and exit code | `TestPlanOfAnotherRun` |
| 6 | A folder without an ID stays valid. Its replay has no ID, and its plan and pages have no line about the run | `TestFolderWithoutRunID`; `TestPlanBytesChangeOnlyWithAlgorithm` passes unchanged |
| 7 | Each row of the tables in [D-2](#d-2--the-commit-hash-names-the-repository-and-a-mark-says-when-it-is-not-enough) and [proof 4](#proof-4--the-state-of-the-checkout) gives its state. The filter, the monitor and a hook of the target do not run, and nothing in its `.git` changes | `TestWorktreeState`, `TestWorktreeRunsNothingOfTheTarget` in `audit/internal/run` |
| 8 | `report.html` and `remediation-plan.html` show the same ID, time, state and hash as the saved data | `TestPagesNameTheRun` |
| 9 | A plan's page with a run is the page without one, plus the header line and the row of the hash. The texts of a hostile record are shown as text | `TestPageNamesTheRun` in `internal/planpage` |
| 10 | A saved `run` with an ID of another form or version, or with only a part of the three fields, is refused | `TestRunIdentityIsWhole` in `audit/internal/model` |
| 11 | No existing test and no saved output changes | The tests of `audit`, `agent`, `internal` and `tools` pass unchanged |

## Files and size

One pull request: **41 counted files**, 1 fixture and 3 mirrors, below `warn_files_per_pr`. About 450 added lines of product code, half of them in `worktree.go`. The
[plan](implementation-plan.md) guessed 25.

| Part | Files |
|---|---|
| The run | `audit/internal/model/run_record.go`, `audit/cli/main.go`, `run_record.go`, `run.go`, `ingest.go`; `audit/cmd/audit/main.go` |
| The state | **New:** `audit/internal/run/worktree.go`. `audit/cli/revision.go`: finding the Git folder moves out of it into the new file, so that both use one function. What it answers stays |
| The hash | `audit/internal/model/findings.go` (a field that is not saved, for the report); `audit/cli/query_bundle.go`, `output.go`, `manifest.go`, `enrich.go` |
| The plan and the check | `internal/remediationplan/record.go`, `saved.go` (its reader of doubled keys takes the name of the file), `audit/cli/plan_output.go`, `query_plan.go` |
| The pages | `audit/internal/report/report.html`; `internal/planpage/words.go`, `view.go`, `page.html` |
| Schemas | In `audit/schema`: findings, run, remediation plan. Copies in `docs/audit/schema`, and of the plan's schema in `internal/remediationplan/testdata` |
| New tests | One file each in `audit/cli`, `audit/cmd/audit`, `audit/internal/run`, `audit/internal/model`, `internal/planpage` and `internal/remediationplan` |
| Documents | `docs/audit/findings-schema.md`, `query.md`, `reference/records.md`, `guides/remediation-plan.md`, `guides/saved-audits.md`; the [standard of the page](../../../standards/remediation-plan-page.md) (its header); [02](02-record-in-the-bundle.md) (the order of the check); this file, the plan and the two indexes |

- `recordOrigin` keeps its signature, because an existing test calls it. The ID is set by a function of its own after it.
- A diff outside these paths needs a new decision. No Maven or Gradle code changes.

## Order of work

| Step | What | Needs |
|---:|---|---|
| 1 | Fields, their check, the two schemas, `Env.NewID`, the ID in `run` and `ingest`. The state is `unknown` | — |
| 2 | The state of the checkout, with its tests | Nothing. **In parallel** with 1 |
| 3 | The hash, `identity.audit_run`, the plan's schema, the two answers of `validate` | 1 |
| 4 | The line and the hash on `report.html` | 3. **In parallel** with 5 |
| 5 | The line and the hash on the plan's page | 3 |
| 6 | The state joined to the run. All tests, a real run of two samples, a replay of the saved ones | 2 to 5 |
| 7 | Documents, read against the output of step 6 | 6 |

Each of steps 1, 2, 4 and 5 has files of its own. When the review wants a smaller pull request, step 2 and its join can follow alone: every
run says `unknown` until then.

[03d](implementation-plan.md#the-data-that-the-page-is-missing) also changes the record, its schema and `words.go`. Build the two one after the other.

## Existing tests and saved outputs

**None changes.** All tests of `audit`, `agent`, `internal` and `tools` ran with the trial of the fields, the ID, the hash and the check. Only three failed, each because it
compares the changed schema with a copy on the disk that the trial could not replace: `TestPublishedSchemasMatchEmbedded`,
`TestPublishedPlanSchemaIsTheDraft` and `TestDraftSchemaHasTheFieldsOfTheTypes`. The build changes the copies too. The third one was run again with the
new copy and passes. With a header line on both pages (ID and time) the tests of `audit/cli`, `internal/planpage` and `audit/internal/report` ran again,
with no other failure. The sentence of the state and the row of the hash were not in the trial.

These designs would change existing tests, and that is why they were not taken:

| Design | What it would change |
|---|---|
| Every run in a test makes a random ID | At least 25 tests of `audit/cli`, such as `TestPlanStates` and `TestEnrichedGolden`. The run stopped at a panic, so there can be more |
| The words of `worktree` as an `enum` in the plan's schema | One new row in `TestDraftSchemaHasTheFieldsOfTheTypes` |
| "Audit run: not known" on the pages of an old folder | Six tests: `TestFindingsGolden`, `TestEnrichedGolden`, `TestMavenReportsGolden`, `TestAuditPlanningGallery`, `TestWholePageIsRetold`, `TestForkSaysWhatANewRuntimeBrings`; and 12 saved reports, eight of them in the gallery |

**The build confirmed it:** no existing test and no saved output changed.

## For the owner

These three are decided here as proposed, unless the owner says otherwise:

| # | Question | Proposal |
|---:|---|---|
| 1 | Is a plan of another run an error, or only a notice? | An error with exit 3, because no command makes such a folder |
| 2 | May Audit start Git, which it does not do today? | Yes, in the safe form of [D-2](#d-2--the-commit-hash-names-the-repository-and-a-mark-says-when-it-is-not-enough). Without it the mark cannot say "uncommitted changes". **The owner said yes on 2026-12-29** |
| 3 | Should the pages of an old folder say "Audit run: not known"? | No. They stay as they are, and no existing test changes |
