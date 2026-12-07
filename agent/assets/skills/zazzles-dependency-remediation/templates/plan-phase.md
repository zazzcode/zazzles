# <phase number and name>

State the phase goal, owner, status, exact starting revision and deliverable. Save as
`.zazzles/runs/<run-id>/plan/phases/<number>-<phase>.md`. Use this brief while implementing
or reviewing the assigned phase. Use the overview for program authority and the ledger for
record-level evidence.

## Entry inputs and prerequisites

| Input or prerequisite | Pinned revision, path, scope or digest | Status and evidence |
| --- | --- | --- |

Link the input pins in the overview. Dependency work consumes Dependency Audit findings and the
digest-linked companion. Code phases consume findings from the configured Code Scan at the
relevant revision and reconcile independently supported known in-scope scenarios.

## Ordered work

| Work and owned records | Owner | Track or item spec | Expected deliverable |
| --- | --- | --- | --- |

Link ledger rows and track and item documents. Apply order and starts live in the overview's
Integration section and prerequisites in the ledger's Requires column; link, do not restate.
Account for each finding and affected path. Name the owner and next action for residuals and
uncovered inputs.

### Evidence steps

A step that produces evidence for a checkpoint decision (a disposable-copy build, install or lint
run, reading upgrade guides) is a named step with its own ID `<item-id>-E<n>`, listed in that
item's **Requires**. It never lives only inside question text.

| Step ID | Owner | Exact start it runs on | Where it runs | Command block | Result that selects each route | Evidence path | Checkpoint it precedes |
| --- | --- | --- | --- | --- | --- | --- | --- |

The evidence path is `.zazzles/ephemeral/<run-id>/<item-id>/evidence-E<n>/`, distinct from the
item's later verification evidence. When a step reuses the item's check matrix in a disposable copy,
state the expected result of each check in that copy, including a repository generated-file check
that must fail there until regenerated (or have the block regenerate it in the copy first); a route
is "green" only for that stated list, never an unqualified "full matrix green". A step's block has
the same server hygiene as an item block (free-port pre-check, never kill a process the block did
not start), and every lettered route is reachable by the block as written or names the follow-up
step that produces it. A step's lane here equals its lane in the overview's concurrency table;
steps whose starts are successive integration heads run serially. List every plausible outcome, not only pass or fail; include
"passes with new diagnostics or rules" and "passes on a fallback target", each with its route. When
a step can select a fallback target, per-item expected values are re-previewed for that target
before the item's checkpoint. A step runs every check the item's acceptance depends on that the
change could break, not only the build. A declared peer range that excludes the target while the
publisher states compatibility is settled by an evidence step, not by the planner. After each
item, any temporarily mismatched pairing is named with the acceptance row that covers it; a track
must not claim "no interim mismatch" when one exists.

## Checkpoints and authority

| Checkpoint | Decision and owner | Evidence to review | Authority and state |
| --- | --- | --- | --- |

Record test dispositions at plan approval and link the specifications for implementation approval. Link applicable plan change, draft publication and review follow-up decisions.

### Required future evidence

Render one record for every future input on which an item, decision or acceptance claim
depends. Link each record from its consuming item or decision, and identify every consumer
in the record. Split records by package or scope when the source, expected evidence or
failure route differs.

| Evidence ID and subject | Consuming item and checkpoint | Producing step and owner | Exact source, query or command and applicable base | Result required to pass | Run-local destination | Failure or hold route |
| --- | --- | --- | --- | --- | --- | --- |

Name the resource lane and disposable checkout for a preview, outside the audited target.
For replay, resolve each input directory, including any cache or materialized tool. Pin the
expected artifact identities and retained digests, or give a repeatable producer with its
exact acquisition command or source, working directory, destination and identity check.
Put acquisition before the consumers in the replay sequence. Retain evidence under the run
directory or the run's ignored audit evidence directory.

For a planned offline install, bind the pinned installer and resolution context, including
its registry and install policy. Acquire exact artifacts and any required resolver metadata
through a trusted source that supplies the cache keys and response variants that installer
requests. A verified artifact can still lack the resolver metadata required for installation.
Before relying on the cache, verify an unchanged-lock install with network disabled and only
the named cache available under the same installer and settings. Plan this check only when
the route relies on offline installation.
For release-line evidence, use `process/02-triage.md`. Record the qualifying support source
and the Dependency Audit classification and cutoff if reported for the applicable scope.
Hold the route or name an authorized alternative when support evidence falls short. Before
freezing, trace each conditional item or decision to an actionable producer before its gate.

## Test dispositions

| Check ID | Existing test path and assertion purpose, or coverage gap | Scenario | Kind | Disposition | Behavior or protection to prove | Owner and required replacement or added test | Acceptance criterion ID |
| --- | --- | --- | --- | --- | --- | --- | --- |

Number dispositions `TD-<nn>` and acceptance criteria `AC-<item-id>-<n>`, unique in the run.
Classify checks as ordinary behavior, defensive protection, exploit-positive teaching, or
mixed. Rows that are not tests take these kinds: `ground-truth snapshot` (a check comparing a
committed expectation with current state), `aggregate wrapper` (a script that runs other checks)
and `statement` (a script comment or documentation line about a pin or scenario); their
dispositions are `keep` or `revise`. At plan approval decide each affected check: `keep`, `revise`, `replace`, `add`,
`disable (comment out)` or `retire (delete)`. A test carrying an attack payload (its pass condition
is a successful exploit) always gets `disable (comment out)`, never deletion: comment it out in the
pull request that updates that item's tests, with a short comment naming the retired scenario and
the item. Ordinary assertions in the same file stay active, and a defensive or ordinary replacement
check is added where the behavior still needs proof. `retire (delete)` is only for a file or
fixture that cannot stay, with the reason stated. Classify an exploit-positive assertion by the vulnerability it proves. One proving an in-scope
dependency vulnerability is dispositioned in the item that clears it (`disable (comment out)`).
One proving a code-level vulnerability is not edited in a dependency phase: list it once as `keep
(code phase)`, record it in `.zazzles/runs/<run-id>/carry-forward.md` (seeded at planning with one
row per such check: ID, path, vulnerability; Phase 2 extends it), and let the code-fix phase start
with a test-update item. Also list each coverage gap that has no existing
test: `add` with owner and pass criterion, or an accepted-gap row with the reason.
Every test file in the repository has a row or is covered by a named group row, including files no
script runs ("not run by any check"). When a unit's readiness is `partial`, either a test item
precedes the item that changes that unit, or an accepted-gap row names the unit and the reason. A
conditional or shared test item names every unit it serves and is ordered before the first of
them. Carry-forward seed rows may group code-level exploit checks by file with a describe block
when there are many. Preserve ordinary behavior and unrelated assertions, including those in mixed tests. Add a
test when existing checks lack proof. Each item specifies any edited assertions and cites
the applicable check IDs.

An assertion that requires a repaired flaw to remain open cannot measure success on the fixed
fork. Follow `playbooks/teaching-scenario-retirement.md` to disable or replace it in the repair
item. Regenerate required expectations and verify ordinary behavior or intended protection.
For example, for the retired SCA-001 App Router fixture the payload test is commented out and an
ordinary replacement is added at the same entry point, verifying that an ordinary GET returns HTTP
200 and the expected benign form on the loopback fixture. The phase criterion then names
`pnpm test:react2shell` from the target root and the exact smoke log path.

### Test disposition review at plan approval

Name each relevant test, CI or smoke wrapper by script, job or command and source file.
Trace each proposed invocation to its actual actions, including optional and fallback
commands, fixture setup, runner hooks and delegated helpers. A named test filter is evidence
of isolation only when the full call chain stays within the permitted actions. If any path
reaches an excluded action, remove the invocation from the runnable plan and name an
independent benign producer or check, or record an explicit hold.

For a seed or reset, link the fixture status receipt from
`playbooks/regression-baseline.md` (Fixture status). Name the active hook and inner producer,
and bind fresh expected state, a failing producer control through that hook, sanitized evidence
and the stop condition. If the checked hook requires a tracked change, link its refactor and
the applicable test dispositions before any dependent check or upgrade.

Record each wrapper's disposition and rationale, or group named wrappers that share both.
Link wrappers to the affected test dispositions and coverage gaps to their item and criterion.

At the actual item base, name the ordinary observable the check must prove, including the
fixture or input and exact expected value or outcome. For a suite, give its named cases or
assertions and a nonzero count required to pass. For a new check, record the expected result
against unchanged dependencies and the evidence it will produce after implementation.
Label a prediction and its validating step when a prerequisite prevents observation at plan approval.

Each ordinary check must distinguish the intended behavior from a plausible default,
fallback or unfiltered result at that base. State the exact assertion that would fail for
that alternative. Use a benign control or a discriminating result, such as an exact
structured result or a required match paired with an exclusion. Cite static evidence for
the alternative behavior and name the reviewed control and its expected outcome where
feasible. A passing baseline and a nonzero assertion count alone cannot establish this.

Map each promised behavior or output surface to a check and the assertion that distinguishes
its intended result. For promised linked or emitted artifacts, verify the intended reference
and expected shipped bytes or metadata as applicable. Mark any promised surface without a
check as an explicit coverage gap.

For request or round-trip checks, trace the ordinary input through the actual consumer and any
upstream parsing or validation. Bind the encoding, required input shape and effective parser
options on the base and candidate. State which shapes the positive fixture accepts and which
the benign control rejects, with the observable outcomes. Use inputs the exercised path
actually accepts for positive checks.

For a new direct library or host mock or probe, prefer a public boundary or a benign fixture
created by the real framework. Check the called export, required input shape and any delegated
adapter or fixture contract against implementation or supported documentation for the pinned
base and target. Cite the static evidence and pin the fixture revision and concrete expected
result. If the contract cannot be established at plan approval, name the prerequisite evidence producer
and hold the dependent check until that evidence is available.

## Acceptance criteria and verification

| Criterion ID | Outcome | Command block ID | Expected result | Evidence path and verification owner |
| --- | --- | --- | --- | --- |

Below the table give each command block, headed by its ID (`CMD-<criterion ID>`) and its working
directory, in a code block and not a table cell. One block may serve several criteria; head it with
all their IDs. This brief owns each item's check matrix, acceptance rows and exact per-item
commands; investigation reports and evidence READMEs cite the criterion ID.

**One owner per fact.** Starts: the integration table linked from each track. Lock digests and counts per
start: the item's preview report (rows state the pass condition and link the value). Closing-grep
patterns and hit counts: the path report. Baseline commands and results: the ledger's Baseline
table (rows cite check IDs; no baseline block here).

**Gates.** The baseline and any other gate that is neither item nor track has its own command
block ID, not only table rows. Keep raw evidence under
`.zazzles/ephemeral/<run-id>/` and link it from the separate gate receipts described under Gate evidence identity. Every "same result as the
baseline" row names the command that compares the item's recorded results with the baseline's and
lists the differences allowed for that item.

**Helper scripts.** Reusable check logic may live in `helpers/` inside the run folder: read-only,
no network, listed in the plan-set manifest, named by each command block that calls it, and frozen
with the plan.

**Command blocks.** A block cites a repository all-in-one script only when the script runs exactly
the plan's check set for that row; otherwise it lists the commands, and a comment cannot make a
script conditional. Each check's output goes to its own log under the gate-specific attempt folder. A block
defines and creates the evidence folder variable, fails fast and does not chain with `;`. A block
is runnable text or a named reference to exactly one other block ID, never prose such as "same as".
An assertion proves the state it claims (file absent or present, block disabled), not the presence
of a string; `test -s file` or "file exists" does not assert content. A command must be able to fail:
compare against the item's start commit, never the index after a commit; a replacement check
asserts something about the behavior it replaces; a combined block tolerates held items by
iterating over the items actually applied. Digests are copied whole or shortened by a command,
never retyped; an item or TD ID cited in prose must exist. Expected grep counts account for lines owned by later items at that item's start; a
dated historical note that mentions a pin is `verify-no-change (historical)`.

**Per-item check set (stated once).** Give a table of item, checks run (baseline check IDs) and
when the broader suites run. No other document or row states a different schedule. An "ordinary
checks unchanged" row for each item says "same result as the baseline for every check in its set
except <check ID>: expected <result> because <change>" and never "same as baseline" where a row
expects a baseline failure to change.

Each row states the expected outcome on that item's actual start, including a known pre-existing
baseline failure carried from the baseline prediction. An exact lock or digest expectation carries
a registry-drift clause (if the registry moved, explain the diff). Commands are the exact previewed
commands, flags included; bind each item and combined audit using [Candidate re-audit](#candidate-re-audit). The combined candidate's criteria are
`AC-INT-<n>`. Run any pattern or command that is read-only at planning time and record its base
result. A regenerated generated file states expected removed, modified and added entries from the
preview on that start.

**Dependency items.** Before any build, lint or test row, an item that changes dependencies has
(1) an install row from the item's lock with the repository's frozen install command and (2) an
installed-version assertion for each package it moves.

**Generated-file checks.** Every item that changes a lockfile or a file read by a
repository-required check of a committed generated file (snapshot, expectation, hash manifest) gets
an acceptance row for that check with the expected result on its real start; the baseline records
what each compares. A claim that a generated file "matches without regeneration" is proven by
comparing the same normalized content the check compares, on the preview for that start, never from
counts. If regeneration is needed the generated file is on the item's path list with the
repository's own regenerate command.

**Server-backed or long-running checks.** The command block checks the port is free and fails fast,
waits for readiness, stops the process by recorded PID or trap, clears prior build output and uses
the same arguments as the baseline capture so comparisons are like for like. It writes evidence by
absolute path under `.zazzles/ephemeral/<run-id>/`, never to the repository root. The Lead
serializes heavy checks; a host-wide lock names its holder.

**Derived scope rows.** A combined or integration scope criterion ("no file changed outside ...")
is derived from the union of the items' path lists, never written by hand. Check it against each
item's list before freezing.

**Enriched re-audit.** A row gives the full command with every flag that differs from the starting
audit (for example artifact inspection) and the tool identity. Its command block states the
cache-age caveat (a later day can change results) and the fallback, or the plan names the
committer handoff that runs it. The baseline pre-checks the audit tool: it exists and its digest
equals the one recorded in the ledger's Run table.

Specify baseline comparisons, native or enriched audit and scan scopes, test dispositions and
functional checks. For an external report with no reproducible command, record its validation
check and missing coverage. Keep a known bundle with unverified patch status open.

### Exact preview evidence

For each permitted order and base, the retained preview receipt owns the exact command and
bindings, solver version, manifest and lockfile outputs, and their digests. Report the effective
release-age setting and source near the top of the run. Use the project's declared policy.
When the project leaves it unset, use Audit's recorded minimum or the verified default of its
pinned build. If the policy is unknown or the approved solver cannot express it, hold the affected
resolution pending the missing evidence or required decision. Link the receipt from the acceptance row
and other plan documents. Check that structural assertions agree with those bytes, including
whether a relevant property or container is absent, empty or populated. When an exact digest
is required, a normalized comparison alone cannot validate it. If the expected bytes differ
on a permitted order or base, require its own preview and link that receipt before approval.

### Structural and advisory expectations by gate

Scope each shared command and assertion to the gates where it applies. Separate invariants
checked at every gate, item-specific results on each permitted base, expected residuals while
an item is held, and final clearance checks. For an approved hold, verify that the recorded
residual paths, versions and advisories stay as expected and that no new findings or
unapproved changes appear. Apply clearance to the fixes in scope for that gate.

At implementation approval, record the exact expected properties of the actual reviewed start, including
pre-existing conditions the item will change. Check those properties on the base and verify
the intended transition in the approved preview. Apply fix and clearance predicates to the
preview or resulting candidate as appropriate.

Before freezing, trace each authorized sequence, including hold and resume, through its
applicable rows. Verify the predicted physical records and publisher advisory counts
separately for each base and resulting candidate, with scope and count units identified.

### Candidate re-audit

Bind each item and combined gate to the checkout that contains the candidate. Before auditing,
verify its resolved checkout root, starting revision and resulting revision. For a dirty preview,
record the clean base, the applied items or changes in order, and a digest of the candidate diff
or manifest of changed inputs, including any untracked audit inputs. Capture the SHA-256 of the
candidate manifests and lockfiles for each selected project. At planning time, give the checkout
selection and revision derivation when the resulting revision or digest will only exist at
execution. Name who will resolve and verify each value before running the gate.

Use the starting audit's semantic options, including scope, project selection and enrichment.
Rebind the working directory and `--target` as needed so the resolved target is the verified
candidate root, and set `--out` to a fresh ignored directory under that root, for example
`.zazzles/ephemeral/<run-id>/<gate-id>/<candidate-sha>/<attempt>/audit-after/`. Apply Gate
evidence identity below. Resolve any other path-valued arguments
against their intended inputs. Record the full invocation, working directory, concrete path or
variable bindings, tool identity, selected projects and workspaces, exit result and evidence paths.
Confirm that reported lockfile digests and project selections match the candidate. Require
audited status for each planned scope and state the measurable finding delta, such as all item
targets cleared and no new findings, or zero open in-scope findings at the combined gate.
Keep a preview labeled as such. Verify the exit gate on the actual combined revision.

The plan may allow the combined enriched-audit criterion to reuse a reviewed item audit on an
exact match. The verifier checks that the audit targeted the same verified candidate commit
as the combined head and that every candidate manifest and lockfile index digest, selected
project and workspace, scope and semantic option matches. Check the required freshness and
evidence coverage against the plan, including its tool, source and fallback constraints.
Record the audit evidence path, matched bindings and why freshness still holds in the combined
gate. Run a new enriched audit on the combined candidate if any binding differs or the required
evidence is missing or stale. The independent verifier makes the final determination.
Complete the remaining integration and closeout checks required by the plan.

### Gate evidence identity

Bind output paths for each observed run to its gate and check IDs, checked commit SHA and an
explicit `ATTEMPT` value. Keep readable receipts under the item's, baseline's or integration
gate's run directory, and raw audits under the ignored audit evidence directory. Before
writing, verify that the selected attempt directory and output paths are unused, then reserve
that attempt for the running gate. A final or independent check on an item’s existing SHA
gets its own receipt. Link item and final functional receipts to the W00 comparison.

For a wrapper with a required child, bind the child's resolved executable path and version,
platform and execution mode, and its own exit result in the receipt. Show that the wrapper
selected the intended entry and that the declared scope covers the observed behavior.

After a hold, failure or retry, allocate a new `ATTEMPT` and rebind every write path for that
execution, including logs and audit output. Retain earlier attempts and link both when
reporting a comparison or change of result. When a gate explicitly permits verified evidence
reuse, link the original receipt and record why it qualifies.

## Exit, blockers and next handoff

Name the measurable exit condition and the next owner, verified revision and evidence input.
Link blockers in `.zazzles/runs/<run-id>/run-state.md`; list approved exceptions with owners and next actions.

## Change log

| Date | Source | Sections changed | Reason | Verification impact |
| --- | --- | --- | --- | --- |
