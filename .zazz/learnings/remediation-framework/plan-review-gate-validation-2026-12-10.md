# Plan review gate validation, Part A (2026-12-10)

NodeGoat and Juice Shop were planned and reviewed again under the plan review gate
([Framework 09](../../specifications/agent/09-plan-review-gate.md)), to compare with the
[end-to-end test of the same day](end-to-end-2026-12-10.md). Planning and review only: nothing
was executed, pushed or opened on a delivery repository.

Firmness: one run per application, two applications, both read during development. Planner on
Claude Fable 5.2, reviewers on Claude Opus 5.5, a fresh reviewer every round. The two planners
ran at the same time on one machine, so planner minutes are an upper bound.

## Verdict

- **The gate worked.** Both plans ended `ready` in round 3 with no material finding accepted.
  The earlier run signed both off at `revise` with one material finding each.
- **The self-check and the lint removed the three mechanical kinds, not the material count.**
  Round 1 had 4 material findings on NodeGoat (3 before) and 2 on Juice Shop (2 before). None
  was a literal tool version as a deciding line, a scrub that does not gate the push, or a
  retired scenario's test left active. Juice Shop's self-check caught the last of those itself.
- **Every material finding rests on a rule the installed skills already state.** As before, the
  findings are rules missed, not rules missing.
- **A fresh reviewer each round earned its cost.** NodeGoat's round 2 reviewer rated material
  what round 1's reviewer rated minor. Juice Shop's round 2 reviewer found a defect the first
  revision had introduced.

## Measures

Minutes are wall-clock. Tokens are the harness's count for the agent, cumulative for a planner.

| Application | Step | Result | Material | Minor | Fix class | Minutes | Tokens |
| --- | --- | --- | ---: | ---: | --- | ---: | ---: |
| NodeGoat | Plan | lint exit 0; self-check "18 corrected" | | | | 154 | 782,358 |
| NodeGoat | Review 1 | `revise` | 4 | 13 | all `text` | 12 | 310,784 |
| NodeGoat | Revision 1 | 4 of 4 changed; no prediction of an applied phase changed | | | | 21 | 841,767 |
| NodeGoat | Review 2 | `revise` | 1 | 10 | `text` | 8 | 247,563 |
| NodeGoat | Revision 2 | changed; nothing rerun | | | | 6 | 870,861 |
| NodeGoat | Review 3 | `ready` | 0 | 8 | | 11 | 313,460 |
| Juice Shop | Plan | lint exit 0; self-check "8 corrected" | | | | 176 | 826,416 |
| Juice Shop | Review 1 | `revise` | 2 | 9 | both `dry-run` | 11 | 288,983 |
| Juice Shop | Revision 1 | 2 of 2 changed; dry run repeated from phase 11, Verify of 01 to 10 | | | | 33 | 922,210 |
| Juice Shop | Review 2 | `revise` | 1 | 7 | `text` | 7 | 251,663 |
| Juice Shop | Revision 2 | changed; nothing rerun | | | | 1 | 934,557 |
| Juice Shop | Review 3 | `ready` | 0 | 8 | | 9 | 291,417 |

Beside the earlier run:

| | Earlier run | This run |
| --- | --- | --- |
| NodeGoat review 1 | `revise`, 3 material | `revise`, 4 material |
| NodeGoat after one revision | `revise`, 1 material (accepted at sign-off) | `revise`, 1 material |
| NodeGoat end | signed off at `revise` | `ready` in round 3 |
| NodeGoat planner | 2 h 26 min, revision 25 min | 2 h 34 min, revisions 21 and 6 min |
| Juice Shop review 1 | `revise`, 2 material | `revise`, 2 material |
| Juice Shop after one revision | `revise`, 1 material (accepted at sign-off) | `revise`, 1 material |
| Juice Shop end | signed off at `revise` | `ready` in round 3 |
| Juice Shop planner | 2 h 01 min, revision 7 min | 2 h 56 min, revisions 33 and 1 min |
| A review | 6 to 10 min | 7 to 12 min |

The gate cost, per application: three reviews (31 and 27 minutes) and two revisions (27 and 34
minutes), against 154 and 176 minutes of planning. In tokens the three reviews are about as
large as the plan itself (872,000 and 832,000 against 782,000 and 826,000).

Plans: NodeGoat 19 phase documents, 189 affected copies to 29 with two phases waiting on a
specification (none in production); two owner questions after revision. Juice Shop 17 phase
documents, 58 to 6 (`marsdb` held for a specification); one owner question.

## Material findings

"Rule stated" is the installed file the reviewer cited. Mechanical means a lint or script could
have caught it; judgment means a reader had to.

| Application, round | Finding | Fix class | Kind | Rule stated |
| --- | --- | --- | --- | --- |
| NodeGoat, 1 | A high copy's route names a refresh step that no phase holds | `text` | judgment | Yes: review "Critical and high"; `guides/audit-digest.md`, Left open |
| NodeGoat, 1 | The smoke harness serves the vulnerable application on every interface | `text` | judgment | Yes: `process/03-plan.md`, Dry run (loopback) |
| NodeGoat, 1 | The push gate checks fewer patterns than the run's `context.md` records | `text` | mechanical | Yes: `guides/phase-writing.md`, "Nothing machine-local is published"; review "Push gate" |
| NodeGoat, 1 | An owner question offers a prerelease and retiring a suite, which are not refactor sizes | `text` | judgment | Yes: review "Owner input"; `process/03-plan.md`, Decision policy |
| NodeGoat, 2 | An owner question asks for a target line the target-line rule already decides | `text` | judgment | Yes: `process/03-plan.md`; `guides/target-line.md`, Choose |
| Juice Shop, 1 | A copy left open whose own override was dry-run only together with another that fails | `dry-run` | judgment | Yes: `process/03-plan.md`, Decision policy; `guides/audit-digest.md`, Left open |
| Juice Shop, 1 | The deciding API check is not deterministic and its retry is looser than the project's | `dry-run` | judgment | Yes: `playbooks/regression-baseline.md` |
| Juice Shop, 2 | Verify expectations of ten phases begin with a `tee:` error line a real run never prints | `text` | mechanical | Yes: `guides/phase-writing.md`, expected results are copied from the dry run |

Two of eight are mechanical. The second was introduced by a revision: it reran Verify in a clone
where the phase's first step had not created the evidence folder.

## Self-check and lint

- **Self-check.** Both planners opened the reviewer's check table only after finishing the plan
  and corrected 18 and 8 things. It caught, on Juice Shop, the retired scenario's Cypress test
  left active (the finding the earlier sign-off accepted, and the cause of a red check on its
  pull request). It did not catch any of the six round 1 material findings.
- **The three new lint checks** (`deciding-line`, `push-gate`, `retirement-hits`) never failed on
  a returned plan, and no reviewer reported their defect kinds. No false positive was seen.
- **One lint failure before review, the same on both plans:** `target-line`, "the section is
  neither a table nor one of the two sentences", for a line of prose in `### Target line`.
  Cause: the lint requires a table-only section and neither the template nor
  `process/03-plan.md` says so. The planners moved the prose to a decisions row. Recorded as a
  rule the lint enforces and no guide states, not as a false positive.
- **`blocks-depends`** (NodeGoat): the lint assumes blocked phases form a chain. Three
  independent owner questions cannot satisfy it honestly; the planner passed it with explicit
  "does not depend on phase NN" sentences. Cause: a lint assumption.

## Gaps, by cause

Patterns any application can show. Each was reported by a planner or a reviewer.

**A rule the guides state and a planner still missed** (every material finding above). The
gate, not more rule text, is what closed them.

**Rules that conflict or are silent:**

- Order: "phases follow the digest's printed order" has no case for a route every later phase's
  verification needs (a host package manager that refuses a URL dependency until its parent is
  replaced). Both plans departed from the order and recorded it.
- Host tool stricter than the project's: the only rule is in the escalation part of the
  regression-baseline playbook, below the line where a planning session stops reading. Both
  planners needed it.
- Release age: "add no flag" against a plain update that selects releases younger than the
  audit's floor. One planner put `--before` on every resolving command; all three reviewers
  left it as a recorded departure.
- Target line: silent when `smallest` and `latest` name the same line, and three rules meet on
  how a runtime target is chosen (target-line, the runtime move section, "use the digest's
  target").
- Ledger and Counts: no rule for copies a plan brings in, a copy that changes scope, or a dry
  run that moves copies between rows.
- Delivery: "every stack is as short as the dependencies make it" against "stack any phase not
  proven alone". Both plans are one long stack with a single alone-run; every reviewer noted it
  and none could call it a defect.
- Key check before an audit: `test -n "$NVD_API_KEY"` cannot hold when the key lives only in
  the operator's wrapper.
- Push destination: no step checks the push URL before the first push (two round 3 reviewers).
- Phase size: the 12,000 byte note is not reachable with typed-out commands and verbatim
  expected output; every change phase is 12 to 23 KB.
- No template shape for a phase that waits for a specification; the lint still requires its
  commands.

**A check that assumes a quiet machine.** Juice Shop's API and unit tests bind the wildcard
address and connect to `127.0.0.1`. Other processes listening on loopback in the ephemeral port
range answered those connections, which made the baseline fail 10 of 10. The planner found the
cause in its revision and fixed it with a preload in the run's harness, with no test, timeout or
retry changed; the baseline then passed 10 of 10. The earlier run recorded the same baseline as
intermittent and worked around it. The pattern: when a baseline check is intermittent, find
what on the host answers its ports before choosing a retry form.

**Audit against the dry run.** Each plan records 12 or 13 `Audit gap:` rows: a refresh set that
clears more and lists new copies, override entries that do not move nested copies, an override
of a direct dependency that the package manager refuses, a target that brings in affected copies
with no note, a `Used: no` on a package with commented-out references. These repeat the earlier
run's audit findings.

**Revisions.** A revision can introduce a defect (the `tee:` line). A reviewer noted that a
revision after `text` findings changed the preview figures of a waiting phase and did not class
it as a changed prediction; the rule does not say whether a preview counts.

## What the numbers support

Against the earlier record's ["What to fix first"](end-to-end-2026-12-10.md#what-to-fix-first):

1. **The plan review process: supported and working.** Keep the gate, the fresh reviewer and
   the round rule. The self-check is cheap and removed one accepted defect; it does not replace
   a review.
2. **A shipped publication gate and check harness: supported again.** Both planners rebuilt
   one. Three findings were in the rebuilt harness (the scrub's pattern list, the interface the
   application listens on, the retry form), and one round 3 minor was a scrub that passes when
   the body file is missing.
3. **Delivery at scale: supported.** Both plans collapsed into one stack with one alone-run.
4. **Target-line rule: supported**, with the same-line and runtime cases added.
5. **Audit preferences: supported** by the gap rows; not measured further here.
6. **CI job commands as baseline checks: not tested.** Nothing was pushed.
7. **Code weaknesses in touched code: not tested.** [Framework 10](../../specifications/agent/10-code-weaknesses-in-touched-code.md)
   was specified and implemented during this run, at the owner's request. Both applications
   used skills installed before it. The Juice Shop plan here leaves the data erasure route
   unchanged and lists it in its evidence kept for the code phase without the rule.

New from this run:

- Two lint candidates: an expected-output block that holds a shell error line (`tee:`,
  `No such file or directory`), and a scrub pattern list that differs from the one `context.md`
  records.
- State in the template that `### Target line` is table-only, or relax the lint.
- Say whether a waiting phase's preview figures are predictions under the `text` rule.
- The context budgets are nearly full after Framework 10 and its review fixes (3 bytes in the
  every-session set, 4 in the plan row; the plan row had 34 before the review fixes); the next
  rule needs room made first.

## Decisions taken on a default

| # | Decision | Reason |
| --- | --- | --- |
| D1 | No push of a base branch for a CI baseline | The CI failures could be classified from existing runs |
| D2 | Each clone on a local, unpushed base branch with the framework updated | Planning only; the push URL was disabled |
| D3 | Both planners at once, with separate ports | Time; planner minutes are therefore an upper bound |
| D4 | The planner brief is the earlier brief and names neither the self-check nor the lint checks | So the skills, not the brief, produce those steps |
| D5 | The earlier run's network limit, and no Cypress binary download | Comparability |
| D6 | NodeGoat's artifact-inspecting bundle offered "only as the skills allow" | As in the earlier run |
| D7 | Planner on Fable 5.2, reviewers on Opus 5.5, a fresh agent per round | The rule under test |
| D8 | A reviewer writes its report outside the clone; the lead files it unchanged | Reviewers change nothing in the repository |
| D9 | Skill source changed during the run (Framework 10), at the owner's instruction | The clones hold installed copies; their digest was the same before and after, and the audit binary was not rebuilt |
| D10 | A refresh phase the NodeGoat planner offered after round 1 (one more critical development copy cleared) was not added | It changes hashes and counts after `text` findings; the copy keeps its route |
| D11 | Round 2 and 3 reviewers were told in the launch prompt not to open an earlier review | The earlier reports are filed in the run directory the reviewer reads |

Plan approval was recorded by the lead in each run's `context.md`, for the record of a
planning-only run. Nothing is executed under it.

## Not measured

- Execution of either plan, and so whether a `ready` plan runs cleaner than the earlier ones.
- The reviewer's own miss rate. Round 3 still listed 8 minor findings on each plan.
- A run where round 2 has a `dry-run` finding or round 3 returns `revise` (the stop to the
  committer was not exercised).
- Planner time without a second planner on the same machine.
- Framework 10 on a planning run.

## Where the evidence is

Audit binary built once from `efe4e7ea`, SHA-256
`876ff4fa6a2ecc6e4b74223cac3a5dbaec578c8cc0569f5206bbfc1cddb6a05d`, the same at the end of the
run. Run ID `2026-12-10-gate`. Each application's plan, phase documents, three review reports
and approval are in its clone's `.zazzles/runs/2026-12-10-gate/`, on the owner's machine and not
published. Approved plan digests: NodeGoat `176bfea7…602b`, Juice Shop `b11a1823…509e`. The
lead's session log, briefs and the planners' reports are in the run's local scratch folder.
