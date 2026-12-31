# Audit remediation planner 04a — A query for the plan

**Feature:** [Audit remediation planner](index.md), slice 04a · **Branch of the build:** `planner-04a-plan-query` · **Base:** `stage`, merged by a person
**Drafted:** 2026-12-31 (model: Claude Opus 5.6) · **State:** built on 2026-12-31, draft [#1060](https://github.com/zazzcode/zazzles/pull/1060), in review
**Follows:** [O8, two files](implementation-plan.md#two-files-each-with-one-job), [02, the proof](02-record-in-the-bundle.md#d-4--how-validate-proves-it) · **Needed by:** [04](04-agent-reads-the-record.md), whose cards name this command

[Capability](#capability) · [Decisions](#decisions) · [Output](#output) · [States and errors](#states-and-errors) · [Files](#files) ·
[Existing tests](#existing-tests-and-saved-outputs) · [Five questions](#the-five-questions) · [Acceptance](#acceptance) · [Not verified](#not-verified)

## Capability

`audit query plan` proves the saved `remediation-plan.json` and prints its planned pull requests, or one of them with its steps. So the
remediation Agent reads one pull request at a time. It never needs the whole file or the HTML page.

The owner, 2026-12-31: "also we will need to provide the remediation agent the schema and how to read the json. should this juist be the agent
reading the file or do we need a query tool for. the agent to use in its skill?" On Go inside the installed `audit` program: "ok. sould good --go
and in the audit bin". And: "make sure the query tool is added to the initative implementation plan".

**One real example,** juice-shop. Its plan file has 121 KB, with 37 planned pull requests in two projects. The list of them has 17 KB, and
one major upgrade 1.3 KB.

| In | Not in |
|---|---|
| The subcommand, its errors, and the guides for who uses `audit query` | Any text under `agent/`: [04](04-agent-reads-the-record.md) |
| One read of the file for proof and answer ([D-3](#d-3--proof-first-and-one-read)) | The state of the work, `remediation-work.json`: [04b-2](04b-plan-and-work-files.md#slices) |
| | A change of the plan, its schema, its `algorithm`, the page, or `audit query validate` |

## Decisions

### D-1 — A subcommand of `audit`, in Go

**Why:** the proof builds the plan again with Audit's own code. `audit` is already installed for the Agent, and the published schema is in it
(`audit query schema remediation-plan`, exists today). So there is one reader of the file and nothing more to install.

| Rejected | Why |
|---|---|
| The Agent reads the raw file | It is up to 124 KB in the samples, and reading it proves nothing |
| A Python script beside the cards | It needs Python on each machine. It is a second reader that can differ from the first, and it cannot prove the file without calling `audit` |
| `inspect` and `coverage` return the plan | They print it whole, for all projects at once, and from a second copy that they built. The owner's page can then show another plan than the Agent follows |

### D-2 — Two calls

| Call | Prints |
|---|---|
| `audit query plan --bundle DIR [--project FOLDER]` | For each project: a `project` line, each `unit` in the plan's order, then each `stays_open` |
| `audit query plan --bundle DIR [--project FOLDER] --unit ID` | That `unit`, the `runtime` that it changes if it has one, then each `step` in the unit's order |

- **Every line has `kind`, `dir` and `ecosystem`.** One folder can hold two projects, such as npm and PHP. The work file names a project by the same two.
- **A unit ID is unique only in its project.** `tests` and `common` stand in both projects of juice-shop. If an ID fits several, each is printed.
- **A step is found by its place and its ID.** Option A and Option B can have a step with the same ID.
- **Values are printed as they are saved.** No field is renamed, cut or summed up, so the schema explains them. *Rejected:* a shorter form
  of its own. It would need its own description, and a new field of the plan could be lost without notice.
- **JSON lines only.** `--format table` is a usage error, as for `runtime`. Nobody asked for a table, and the page is the view for people.

**Fields of the plan that no line has:** `identity`, `run`, `ends`, `parts`, `affected`, `written_by_both` and the rest of `beside`. No pull request is
made from them, and the page shows what a person needs. Two were checked against the cards: the Composer card already has what `following` says, and
the audit after the change settles the releases in `undecided`. A slice that needs one adds it, such as 06 for two options.

### D-3 — Proof first, and one read

Each call proves the file with the check of `audit query validate`, `validatePlan` in `audit/cli/query_plan.go`. If the file is absent or not
proven, nothing of the plan is printed. There is no flag to go on without the proof, because then page and work could differ without notice.

**Today that check gives no plan back.** The query would have to read the file a second time, and `audit report` can replace it in between. So the check
is split: one inner function reads, proves and returns the decoded plan with the hash of the same bytes. `validatePlan` keeps its form and calls it.

- **Another build of Audit is no obstacle.** Equal bytes are the proof, whichever build wrote them.
- **What the proof covers** stands in [02, D-4](02-record-in-the-bundle.md#d-4--how-validate-proves-it): the plan follows from the saved evidence. A fault in a file that the
  plan is not made from, such as `evidence.json`, does not stop the query. `audit query validate` reports it.

### D-4 — No limit on a unit

The largest unit of the samples has 55 lines and 55 KB: `common` of capital's `frontend`. **It is printed whole.** A unit is applied as a whole, and a
cut one can be taken for a complete one. Each step is a line of its own, so a reader can take them in parts. The `unit` line comes first and lists the
IDs of all steps, so a reader whose own tool cuts long output sees what is missing. *Rejected:* `--limit`, which then needs a way to ask for the rest.

## Output

From the saved audits of vuln-nextjs, vuln-symfony and capital. `…` marks what is left out here; the command leaves nothing out.

```text
{"kind":"project","dir":".","ecosystem":"pnpm","plan_sha256":"1e9f4c41…","shape":"migration_on_top","open":[]}
{"kind":"unit","dir":".","ecosystem":"pnpm","unit":{"id":"major:option_b:dep:package.json:next","kind":"steps","place":"option_b","parent":"common","steps":["dep:package.json:next"],"marks":["migration"]}}
{"kind":"step","dir":".","ecosystem":"pnpm","step":{"id":"dep:package.json:next","place":"option_b","kind":"change","name":"next",…,"edits":[{"file":"package.json","value":"next",…,"before":"13.4.19","target":"16.5.3"}],…}}
{"kind":"runtime","dir":".","ecosystem":"php","runtime":{"id":"php","name":"php","change":"raise","upgrade":"ended","line":"8.1.x",…,"target_line":"8.3.x",…}}
{"kind":"stays_open","dir":".","ecosystem":"python","stays_open":{"source":"passlib@1.7.4",…,"severity":"moderate",…,"reason":{"code":"no_fix_found","text":"no release with a fix was found"},…}}
```

`plan_sha256` is the SHA-256 of the file's bytes, in the form that `remediation-work.json` needs. A project without an order has `no_plan` on its `project`
line, and no `unit`. No published sample is without an order today. From the made record
`N.json`: `"shape":"none","no_plan":{"about":"plan","reason":"evidence_incomplete","look":"remediation.json, the reasons of the project tides"}`.

## States and errors

An error is one JSON object on standard error, and standard output stays empty.

| State | Answer | Exit |
|---|---|---:|
| Proven, also when another build wrote the same bytes | The lines | 0 |
| No plan file | `{"error":"plan_absent","fix":"audit report --out DIR"}` | 3 |
| Not proven: changed, damaged, stale, of another run, or made by other rules | `{"error":"plan_not_proven","plan":{…}}`. Inside is the line of `validate`, with its `reason` or `notice` | 3 |
| No `raw/run.json` | `{"error":"missing","file":"raw/run.json"}`, as `validate` says. Without this check the answer is `plan_stale` with a fix that does not help | 3 |
| Unknown project, unknown unit | `unknown_project` as today; `{"error":"unknown_unit","unit":"…"}` | 2 |
| `--unit` with another subcommand; `--format table`, `--limit` or `--member` with `plan` | `usage`, as today | 2 |

**A notice of `validate` is a refusal here.** `validate` calls a stale plan "valid" with a notice, because the folder is sound. But the plan is not proven.

**When `audit report` does not help:** the work has begun on a plan of older rules. `audit report` then leaves that plan alone, and the query keeps
refusing. The way on is a new audit in a new folder. The text of the notice, "audit report writes it again", is wrong in this one case. It stays, because it belongs to `validate`.

## Files

About 11 counted files, the estimate before the build. The code and guides have 7, in [#1060](https://github.com/zazzcode/zazzles/pull/1060). These pages have their own pull request.

| Path | | Change |
|---|---|---|
| `audit/cli/query.go` | Modified | The subcommand, the flag `--unit`, the usage text |
| `audit/cli/query_plan.go` | Modified | The split of D-3 |
| `audit/cli/query_plan_units.go`, `query_plan_units_test.go` | New | The query and its tests |
| `docs/audit/query.md` | Modified | The section `plan`, the flag, the errors |
| `docs/audit/reference/records.md`, `docs/audit/agents/README.md` | Modified | How a program reads the plan |
| This page, the [plan](implementation-plan.md), the two indexes | Modified | State |

## Existing tests and saved outputs

**None changes.** Checked on 2026-12-31 with the build: none of the 692 earlier tests of `audit/cli` fails, and none of
`tools`, `audit/cmd`, `audit/internal/schema` and `internal/remediationplan` does. Two tests read the usage text, `TestHelp` and `TestJavaOpenLevelInText`, and only parts that
stay. The list of subcommands in `TestQueryIsOfflineAndReadOnly` stays without `plan`; row 7 below covers it.

## The five questions

1. **Pattern:** a reader needs a part of a saved record, and must know that the record is right.
2. **Rule:** prove the whole file, then print the asked part as it is saved. Cases: npm with two projects and forced versions, PHP with a runtime, a made plan without an order.
3. **Every language:** yes. `audit/cli` owns it. `ecosystem` is printed and never asked, so there is no language-specific conditional.
4. **Simplest version:** this one. Without `--unit` the Agent would read the whole plan again. Without the list it would not know the IDs.
5. **How it fails:** nothing is printed as a plan, exit 3 or 2, and one object says why.

## Acceptance

The tests are in `audit/cli/query_plan_units_test.go`, in [#1060](https://github.com/zazzcode/zazzles/pull/1060). "Fails when" is the mutation check: each change was made once, and the named test failed.

| # | What holds | Test | Fails when |
|---:|---|---|---|
| 1 | The list has each project of the file, its units in order and each entry of `beside.stays_open`. `plan_sha256` is the hash of the file | `TestQueryPlanList` | `stays_open` is left out; the units are sorted |
| 2 | Each value after `unit`, `runtime`, `step` and `stays_open` stands in the file with the same bytes. Over all units, each step of the file is printed exactly once | `TestQueryPlanAsSaved` | A field is dropped or renamed |
| 3 | A runtime unit gives its runtime. Steps come in the unit's order, and one ID in two places gives the step of the unit's place | `TestQueryPlanUnit` | The place is not compared |
| 4 | npm and PHP in one folder: an ID that both have gives both, and each line says which. `--project` leaves out the other folders | `TestQueryPlanSameFolder` | `ecosystem` is left out; `--project` is ignored |
| 5 | Each refusal of the [table](#states-and-errors) has its error and its exit code, and an empty standard output. Cases: absent, a changed target, cut file, stale, other rules, no `raw/`. Equal bytes of another build are printed | `TestQueryPlanRefuses` | A notice is accepted; the check for `raw/` is left out |
| 6 | An unknown project, an unknown unit and each wrong flag are exit 2 and named. A project without an order prints its `no_plan` and is no error | `TestQueryPlanUsage` | An unknown unit gives an empty answer with exit 0 |
| 7 | No file of the folder changes, no network is used, and the plan file is read once | `TestQueryPlanReadsOnly` | The file is read a second time |
| 8 | The guides name both calls, each `kind` and each error, and the commands in them run | Read by the reviewer | — |

## Not verified

**Measured** on 2026-12-31 with two throwaway prototypes on `stage` at `fb9db22e3`, on five saved audits (juice-shop, capital, vuln-nextjs, vuln-symfony,
Damn-Vulnerable-GraphQL-Application): all five plans proven; the sizes on this page; about 1 second for a call on juice-shop; every printed value with the bytes of the file; each of the
208 steps printed once; the states of the table but "stale" and "of another run"; npm and PHP in one folder. After `audit report` an absent, a changed and a cut plan were proven again.

- **In the build:** 700 tests of `audit/cli`, 688 pass and 12 are skipped, because they need data that is not in the repository. 17 changes on purpose were each caught.
- No Agent has used the command. That is the round of 04.
- A plan with two options. No sample has one before 07, so a step ID in two places is known from the code only.
