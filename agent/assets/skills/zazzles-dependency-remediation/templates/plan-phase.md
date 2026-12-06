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

Link ledger rows and track and item documents. Apply order lives in the overview's Integration
section and prerequisites in the ledger's Depends on column; link, do not restate. Account for each finding and affected path.
Name the owner and next action for residuals and uncovered inputs.

## Checkpoints and authority

| Checkpoint | Decision and owner | Evidence to review | Authority and state |
| --- | --- | --- | --- |

Record C2 test dispositions and link C3 specifications. Link applicable C4, C5 and C6 decisions.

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
mixed. At C2 decide each affected check: `keep`, `revise`, `replace`, `add`,
`disable (comment out)` or `retire (delete)`. A test carrying an attack payload (its pass condition
is a successful exploit) always gets `disable (comment out)`, never deletion: comment it out in the
pull request that updates that item's tests, with a short comment naming the retired scenario and
the item. Ordinary assertions in the same file stay active, and a defensive or ordinary replacement
check is added where the behavior still needs proof. `retire (delete)` is only for a file or
fixture that cannot stay, with the reason stated. Classify an exploit-positive assertion by the vulnerability it proves. One proving an in-scope
dependency vulnerability is dispositioned in the item that clears it (`disable (comment out)`).
One proving a code-level vulnerability is not edited in a dependency phase: list it once as `keep
(code phase)`, record it in `carry-forward.md`, and let the code-fix phase start with a test-update
item. Also list each coverage gap that has no existing
test: `add` with owner and pass criterion, or an accepted-gap row with the reason.
Preserve ordinary behavior and unrelated assertions, including those in mixed tests. Add a
test when existing checks lack proof. Each item specifies any edited assertions and cites
the applicable check IDs.

An assertion that requires a repaired flaw to remain open cannot measure success on the fixed
fork. Follow `playbooks/teaching-scenario-retirement.md` to disable or replace it in the repair
item. Regenerate required expectations and verify ordinary behavior or intended protection.
For example, the retired SCA-001 App Router fixture can keep its prior check entry point and
verify that an ordinary GET returns HTTP 200 and the expected benign form on the loopback fixture.
Once its test has been replaced on the fixed fork, the phase criterion can name
`pnpm test:react2shell` from the target root and the exact smoke log path.

### Test disposition review at C2

Name each relevant test, CI or smoke wrapper by script, job or command and source file.
Trace each proposed invocation to its actual actions, including optional and fallback
commands, fixture setup, runner hooks and delegated helpers. A named test filter is evidence
of isolation only when the full call chain stays within the permitted actions. If any path
reaches an excluded action, remove the invocation from the runnable plan and name an
independent benign producer or check, or record an explicit hold.

Record each wrapper's disposition and rationale, or group named wrappers that share both.
Link wrappers to the affected test dispositions and coverage gaps to their item and criterion.

At the actual item base, name the ordinary observable the check must prove, including the
fixture or input and exact expected value or outcome. For a suite, give its named cases or
assertions and a nonzero count required to pass. For a new check, record the expected result
against unchanged dependencies and the evidence it will produce after implementation.
Label a prediction and its validating step when a prerequisite prevents observation at C2.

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
result. If the contract cannot be established at C2, name the prerequisite evidence producer
and hold the dependent check until that evidence is available.

## Acceptance criteria and verification

| Criterion ID | Outcome | Exact command and working directory | Expected result | Evidence path and verification owner |
| --- | --- | --- | --- | --- |

This table owns every item's check matrix and acceptance criteria; no other document restates
them. Each row states the expected outcome on that item's actual base, including a known
pre-existing baseline failure carried from the baseline prediction. An exact lock or digest
expectation carries a registry-drift clause (if the registry moved, explain the diff). Commands are
the exact previewed commands, flags included. Use [Candidate re-audit](#candidate-re-audit)
for each item and combined gate. The combined candidate's criteria are `AC-INT-<n>`. Put commands in code blocks, not table cells. Run any
pattern or command that is read-only at planning time and record its base result. A regenerated
generated file states expected removed, modified and added entries from the preview on that base.
An enriched re-audit row gives the full command with every flag that differs from the starting
audit (for example artifact inspection, offline or cache-age effects on a later day), the tool
identity and the fallback. Baseline commands live in the ledger's Baseline table; rows cite check IDs. Every item has an "ordinary checks unchanged" row.
Specify baseline comparisons, native or enriched audit and scan scopes, test dispositions and
functional checks. For an external report with no reproducible command, record its validation
check and missing coverage. Keep a known bundle with unverified patch status open.

### Exact preview evidence

For each permitted order and base, the retained preview receipt owns the exact command and
bindings, manifest and lockfile outputs, and their digests. Link it from the acceptance row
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

At C3, record the exact expected properties of the actual reviewed start, including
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
