# Gate evidence rules

Load this guide when a playbook, `process/06-verify.md` or `process/09-closeout.md` names one of its
sections, or when a phase needs a test disposition, a baseline runbook with services or a combined
candidate re-audit. A planning session does not load it: the phase document skeleton and
`process/03-plan.md` carry what a phase needs. These rules came from the earlier plan templates
and keep their section names, so references by name still resolve.

## Required future evidence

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
For release-line evidence, use the runtime row of the digest (`guides/audit-digest.md`). Record the qualifying support source
and the Dependency Audit classification and cutoff if reported for the applicable scope.
Hold the route or name an authorized alternative when support evidence falls short. Before
freezing, trace each conditional item or decision to an actionable producer before its gate.

## Test dispositions

In a phase plan the baseline phase's Verify table lists the checks, and `evidence/kept-for-code-phase.md`
lists the tests kept for a code phase (`process/03-plan.md`); this table is the full form.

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
(code phase)`, record it in `.zazzles/runs/<run-id>/carry-forward.md` (seeded from
`evidence/kept-for-code-phase.md` when a code phase is requested, one row per such check: ID, path,
vulnerability; Phase 2 extends it), and let the code-fix phase start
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

## Test disposition review at plan approval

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

**One owner per fact.** Starts: the phase document's `## Depends on` and `## Steps`. Lock digests and counts per
start: the item's preview report (rows state the pass condition and link the value). Closing-grep
patterns and hit counts: the path report. Baseline commands and results: the baseline phase
document (rows cite check IDs; no baseline block here).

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
equals the one recorded in the plan's `## Run` section.

Specify baseline comparisons, native or enriched audit and scan scopes, test dispositions and
functional checks. For an external report with no reproducible command, record its validation
check and missing coverage. Keep a known bundle with unverified patch status open.

## Exact preview evidence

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

## Structural and advisory expectations by gate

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

## Candidate re-audit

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

## Gate evidence identity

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


## W00 setup and exit

The approved Baseline section is the W00 execution contract. Give the W00 owner an ordered
runbook on the pinned starting checkout and unchanged lockfile. Render each stage and gate as
an ordered row or equivalent structured record:

| Stage and owner | Exact command, directory and bindings, or named pending producer | Observable and expected value | Continue or hold condition | Baseline evidence path |
| --- | --- | --- | --- | --- |

Resolve evidence paths under `.zazzles/runs/<run-id>/evidence/run/phase-00/` using Gate evidence identity
in this guide. Use a disposable runtime and fixture data when needed.
Assign a resource lane with isolation, time and applicable CPU, memory, disk and concurrency
limits under `guides/parallel-work.md`. Keep existing resource ceilings. Mark an inapplicable
step with its reason.

1. **Preflight.** Before any install, build or start, give exact read-only commands to resolve
   the effective provision and build configuration using the same files, variables and working
   directory as the planned commands. Compare actual ingress settings, including host addresses,
   interfaces and ports, with the permitted bindings. A client URL proves no listening address.
   Verify clean, pinned build inputs isolated from install and runtime writes. List the resolved
   names and locations of disposable resources, and verify their namespace is fresh, unique to
   this run and free of pre-existing resources or state. Run these checks in the resource lane
   and recheck availability before provisioning. Record expected and observed results. Hold
   setup if any binding, input or ownership check fails or cannot be verified. To prove
   resource absence at preflight or teardown, use each kind's supported listing command
   and require its own zero exit before interpreting an empty list. For a generated
   absence check, cover failed enumeration with a benign control.
2. **Install.** Bind the approved locked install, runtime and package-manager versions, execution
   environment, and install policy. Record the actual tool versions, input digests and exit result.
3. **Build, when applicable.** Render the context checks, build and artifact inventory checks
   from Packaging inputs and artifact identity before provisioning consumes the artifact.
4. **Provision.** Bind the config, service versions or images, disposable state, scoped environment
   and endpoints. Record the resources the commands actually create. Set a startup deadline and
   confirm observed ingress and resource identity before fixture or application checks. Prefer
   no host publishing when the probe can run inside the isolated environment. If the configured
   host binding cannot be observed, hold that route and have an independent reviewer verify an
   equivalent internal probe before use. Apply the same functional assertions, ingress and
   ownership checks, and readiness limits to that route.
5. **Confirm readiness, fixtures and identity.** Name the checks for readiness and actual running
   service identity. When orchestrator health cannot establish application readiness, bind a
   bounded application-level readiness check with its interval, deadline and expected response.
   Require readiness before fixture assertions and tests. Bind fixture initialization and a
   positive seed assertion. On failure or timeout, capture diagnostics and hold dependent checks.
6. **Verify.** List the allowed build, ordinary behavior and defensive checks. Give each suite
   a minimum nonzero assertion or case count and each direct check an observable result.
7. **Capture.** Before teardown, retain command and test logs, preflight, readiness, seed and
   identity evidence, named case results and counts, exits and harness checksums. Pin the files
   that contain each result, including output from failed or skipped steps. Capture partial
   evidence before cleaning up a failed setup.
8. **Tear down.** Bind teardown commands and expected resource removal after evidence capture,
   including on failure. Remove only resources proven to belong to this run. Record teardown
   results separately from the checks.

Before freezing the plan, trace the actual command sequence against each declared constraint.
Put each check and its pass or hold condition before the command that consumes its result.
If a safe exact command is unavailable, name the producer and mark the dependent branch held.
Exclude the blocked operation from the runnable sequence until the check passes.

Before running a check that handles credentials or tokens, review the invoked source and
effective logging configuration. Bind a credential-safe capture path that suppresses or
filters sensitive output before any runner or service persists it, including failure output.
Retain only safe observations and the actual command exit result. If the upstream capture
cannot be made safe, hold the invocation and name a benign evidence producer.

If an input, binding or command is unsafe or unavailable, name the missing prerequisite, its
pre-gate owner, evidence and due point before W00 runs the affected step. The Lead resolves it
before dependent implementation approvals. The Lead records the authorized safe substitute with a testable
acceptance criterion, or an explicit blocker with the checks and work it leaves pending.
Use the run's plan change authority for any narrower baseline or pre-existing failure decision before
greenlighting affected work. Record the W00 exit with evidence for each completed step and the
disposition of each unmet check with dependent item IDs. Work with satisfied prerequisites may
continue after the Lead records that exit.

## Packaging inputs and artifact identity

Where a build packages the application, preserve the normal build's semantics and full
effective tracked context by default. Use a clean candidate export or equivalent snapshot
with the repository's declared input selectors and ignore rules. Keep ephemeral files, caches
and host installs out of the build inputs unless the repository declares them as packaging
inputs. Bind exact pre-build checks for the resolved context inventory and exclusions, and
record the Git revision or dirty candidate derivation and input digests. Record how any
required generated inputs are derived from that same candidate.

When a preauthorization check needs prospective changes, bind a separate disposable
candidate tree or commit, or a verified complete export with only the allowed changes
overlaid. Record the clean reviewed base separately, the permitted changed paths, candidate
tree or diff, and input digests. Verify candidate source, archive and install receipts
against that staged tree. An export of the base represents only the unchanged inputs.

If a narrower context is necessary, derive it from the repository's declared artifact inputs
and its runtime-read, static and generated resources. Cite the source and evidence for each
additional exclusion. Reconcile every exclusion pattern with the actual pinned tracked
inventory. Keep tracked sentinels or metadata selected by the normal build distinct from
generated artifacts in those locations. Verify the required resource inventory in the
produced artifact and make the affected ordinary consumer behavior an acceptance check when
exclusions change.

Before freezing, validate planner-authored inventory or comparison helpers on disposable
exports of the pinned input and on a benign fixture that should fail. Use static inputs and
helpers that only read and compare data. If safe validation is unavailable, name the
evidence producer and hold the dependent gate until it verifies the helper.

After the build, bind the command that records the artifact ID or digest. Where the package
ships dependencies, bind the command that inventories them and the comparison to the pinned
candidate lockfile digest and declared install scope, including production-only scope when
used. Record the expected match and evidence path for the actual inventory and comparison.
At provisioning, record the running service identity and verify that it uses the verified
artifact and declared runtime before dependent checks run. When repeating or comparing the
gate, verify the inputs again and use separate disposable locations as needed.
Keep candidate source inputs unchanged and prevent one install, build or run from supplying
undeclared inputs to the next.

