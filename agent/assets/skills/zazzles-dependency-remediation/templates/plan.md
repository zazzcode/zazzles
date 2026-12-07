# Dependency remediation plan

Copy a digest whole or shorten it with a command; never retype one. An ID cited in prose must exist.
Write `pending implementation approval` for a specification, branch or PR that does not exist yet.

This is the run's full ledger. The plan set in `.zazzles/runs/<run-id>/plan/` is built from it:
the overview from `templates/plan-overview.md`, briefs from `templates/plan-phase.md`, one
track document per track, and the integration spec. Keep the ledger and the plan set consistent; each change gets a **Revisions** row here and a
change-log entry in the affected plan document.

## Summary

Open the generated plan with the agreed scope and expected result, including residual findings
while work is held. Give one short row per item. For dependency changes, name the package and
exact installed and proposed versions, including distinct installed versions in a batch. For a
removal, replacement or unresolved candidate, state the actual disposition. Identify each hold
and the decision or evidence that releases it. Use the ledger and retained previews as sources.

| Item | Change (installed → proposed) | Expected result or hold |
| --- | --- | --- |

Summarize what runs first, what can proceed in parallel and where work rejoins for review or
integration. Link the integration document for exact starts and apply order.

## Table of contents for assignments

| Role and assigned items | Documents to use | Item specification status |
| --- | --- | --- |

Fill this table with relative Markdown links to the actual documents or sections each role
receives. Group items that share an assignment and name their IDs. Route the baseline owner to
the W00 runbook here, implementers and reviewers to their phase brief and track, and the Lead
to the overview and integration document. Include other assigned runbooks or reports where
applicable. At plan approval mark a future item spec `pending implementation approval` in
plain text. Link the actual spec in the live plan when available and identify its approval
state. Keep procedures and acceptance commands in their owning sections or documents.

## Run

| Input | Value |
| --- | --- |
| Run ID | `<run-id>` |
| Input path | `<findings location>` |
| Input copy and SHA-256 | `.zazzles/runs/<run-id>/findings.json`, `<digest>` |
| Companion | `<relative path, schema, declared and verified SHA-256 or absence>` |
| Schema | `zazzles.audit/v1` |
| Generated at | `<findings timestamp>` |
| Target revision | `<current revision and findings revision>` |
| Audit scope | `<scope, projects and all intended workspaces>` |
| Code Scan inputs, if requested | `<path, schema, scope, scanned SHA and digest>` |
| Audit command | `<exact command line, or inferred options marked as inferred>` |
| Audit tool | `<absolute path, SHA-256, reported version, tool versions it used, fallback if unavailable>` |
| Release-age policy | `<effective minimum, source and applicable exclusions for each package manager>` |
| Planner | `<identity as reported by the harness, or not recorded>` |
| Run mode and draft grant | `<just do it or review the plan first; draft pull requests granted or not; the committer's own words quoted>` |
| First plan | `.zazzles/runs/<run-id>/plan-first.md` and `.zazzles/runs/<run-id>/plan-first/`, digests in `.zazzles/runs/<run-id>/plan-first.sha256` (linked; no digest embedded here) |
| Program phase | `<phase number and name, phases in this engagement, whether a code scan follows>` |
| Training app | `<signals found with sources, or none>`; preservation `<no (default) or the committer's exception>` |
| Comparison run | `<prior framework and app revisions, audit digest, milestones and evidence; or none, or exists and not read>` |

| Project | Lockfile | Input SHA-256 | Current SHA-256 | Freshness |
| --- | --- | --- | --- | --- |

## Objective

| Objective | Success condition | Publication | Delegation |
| --- | --- | --- | --- |

Record the committer's objective in their words, the measurable condition closeout will test, the
draft publication and review follow-up answers given in advance if any, and any delegation grant quoted with its limits.

## Coverage

List unverifiable bundled coverage (no version metadata) here, apart from lockfile totals, with
count, parent package and version and how found, and the method that will check it or the statement
that it closes as an acknowledged residual. A parent upgrade replaces the bundled copies of the
old parent; unverifiable copies inside the new parent remain and are acknowledged at closeout.
Never describe them as cleared or as leaving.

List audited npm and pnpm project and record/member counts, non-audited supported projects with
status and reason, and discovery or audit limits. State each count with its unit: the audit tool's advisory-ID count and, when the data allows, the
distinct GHSA or CVE count, each labeled. List other
ecosystems separately with project directory, ecosystem, original audit status and reason, and
supplied library count. These projects are visible when setting scope and outside the current planner. Record
whether the findings report runtime lifecycle, service lifecycle and container image results, or
`coverage unknown`, and the service and image declarations found in the repository per
environment. Cite the audit and prior investigations for reused facts. List only the missing or
conflicting facts requiring further work, with the affected decision and evidence needed. Include
the build and test commands, command working directories and sources in the plan presented at plan approval.

## Baseline

| Check | Command and working directory | Reaches | Real service or test double | What it compares (generated-file checks) | Result |
| --- | --- | --- | --- | --- | --- |

Use [W00 setup and exit](#w00-setup-and-exit) to put the
ordered setup, verification, capture and teardown runbook in this section before plan approval. Use the
table to record install policy, tool and service versions by environment, known gaps, and map each check to the unit or group it exercises and fill the result from the baseline
record after W00 runs. Link the per-item check schedule in the phase brief. Record observed
check times when selecting a faster verification schedule.

### W00 setup and exit

The approved Baseline section is the W00 execution contract. Give the W00 owner an ordered
runbook on the pinned starting checkout and unchanged lockfile. Render each stage and gate as
an ordered row or equivalent structured record:

| Stage and owner | Exact command, directory and bindings, or named pending producer | Observable and expected value | Continue or hold condition | Baseline evidence path |
| --- | --- | --- | --- | --- |

Resolve evidence paths under `.zazzles/runs/<run-id>/baseline/` using Gate evidence identity
in `templates/plan-phase.md`. Use a disposable runtime and fixture data when needed.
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

### Packaging inputs and artifact identity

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

## Decisions

| Checkpoint | Question | Answer | Decided by | Time |
| --- | --- | --- | --- | --- |

## Open questions

Number questions `Q-<n>`. Any audit option or evidence a next action needs (for example artifact
inspection) is a numbered question. Each is either "decided by the Lead (default, reason)", with no "blocks" entry and not in any list
of things the committer must answer, or "exception: needs the committer" (the exceptions in
`guides/run-authority.md`), which states what it blocks (a checkpoint or an item) or "deferrable
until <point>". A planning-only plan lists what the committer must do next in one place, the run
state (`templates/run-state.md`). No question asks for blanket approval of acceptance
rows or dispositions "as written"; Plan approval covers the rows it presents.

| Checkpoint | Question | Blocks, or deferrable until | Default | Effect |
| --- | --- | --- | --- | --- |

## Units

| ID | Project | Workspace | Change | Size | Tier | Members | Worst severity | Scope | Usage | Readiness | Work items |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |

For each unit, include its fix mechanism, tier reason, release evidence (registry metadata saved
for the exact selected version: engines, peers, publish date and deprecation status; and for
neighbors considered), affected call sites and
readiness rationale. Support evidence applies to lines the plan keeps as well as lines it moves to: an in-range
refresh on an older major records that line's status (dist-tags or the publisher's statement, citing
its policy) or names an evidence step. A support line is the unit the publisher's policy uses (a
major, a minor train or an LTS line). Keep the decision record for each item current when a scope or approach
changes. Record what changes, why, the effect on the verification, and the owner of any
residual path. For each proposed item, record the audit candidate and which installed
paths it applies to. Cite the controlling declaration or advisory evidence when changing the
recommendation. Identify members by library, installed version and workspace. Keep unresolved
units visible and mark each unit based on stale inputs.

| Record or affected path | Phase | Track | Work item and owner | Planned disposition or blocker |
| --- | --- | --- | --- | --- |

Assign each record and affected path. When the report samples paths, reference the full evidence.
A residual, unsupported scope or withheld route has a named owner and next action.

## Parent groups

| ID | Controlling package and range | Mechanism | Units and installed paths | Worst severity | Scope | Investigation | Candidate | State |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |

One row for each change to an application-declared package that would clear paths a plain refresh
cannot. Use `open` until an investigation report exists, then set **Candidate** to the route (`candidate`, `needs-migration`, `none-available` or
`rejected`) and **State** to the evidence level (`open`, `previewed` or `verified`); definitions in
`process/02-triage.md`. Keep paths the group will not clear listed with their owners.

## Replacement items

| ID | Project | Workspace | Members and paths | Severity and scope | Upgrade evidence | Behavior to preserve | Options or design | Work items and next action |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |

## Deferred

| Project | Workspace | Members | Committer's reason | Decision |
| --- | --- | --- | --- | --- |

## Work items

| ID | Kind | Units | Runs after | Requires | Specification | Branch | PR | State |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |

**Kind** is one primary kind plus an optional secondary: `baseline`, `test`, `upgrade`,
`replacement`, `refactor`, `retirement` (a teaching scenario or pin) or `migration` (a runtime,
service or toolchain change); a tier follows the dependency change, and retirement edits do not
raise it.

**Runs after** is the item's position in the serial order (the integration document owns the
order). **Requires** is the only place real prerequisites are listed: items, investigations,
evidence steps (`<item-id>-E<n>`, defined in the phase brief) and every `Q-<n>` exception
question. The held-items table must agree: an item that can run when its predecessor is held does
not list that predecessor in **Requires**. Tracks, briefs and prompts link here.

After the table, name each item's track and link its track document. Record "clears on its start:
yes or no" by link to its preview evidence (preview digests and counts live only in the
investigation or preview report), and mark held items. Explain each planned
PR boundary (independent or stacked, with the reason), its highest cleared severity and why it is a
batch or stands alone. Starts and bases live only in the integration document; link it for waves,
order and starts, and `.zazzles/runs/<run-id>/run-state.md` for blockers.
Link test and design prerequisites to the work they unblock. When comparing
runs, record elapsed times from a named start event to the same checkpoints. Compare audit
coverage, first ready unit, baseline outcomes, audit deltas and review rework. Mark milestones
without evidence pending and carry the comparison forward as each is reached. Set up the
wave and clearance ledger by copying `templates/phase-timing.md` to
`.zazzles/runs/<run-id>/phase-timing.md`.

## Agents

Model tiers: the most capable available for the Lead, investigators and reviewers; lower-cost for
greenlit implementers (more capable for a migration or application-code item).

| Role | Item or group | Model | Prompt | Result | State |
| --- | --- | --- | --- | --- | --- |

## Revisions

| Time | Changed | Reason and evidence |
| --- | --- | --- |
