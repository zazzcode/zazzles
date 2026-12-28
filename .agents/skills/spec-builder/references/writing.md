# Write the specification

## Specification content rules

### Acceptance criteria — TDD-grade detail

Implementers write tests *before* code, against the AC. Each AC must be detailed enough
that a test can be written from it alone, without re-asking the Deliverable Owner.

- ❌ "AC2 — Tests pass."
- ❌ "AC1 — The page works correctly."
- ✓ "AC2 — API validation rejects missing `customerId`, non-UUID `customerId`, and
  unauthorized tenant access with the documented status codes."
- ✓ "AC1 — Export output is byte-equal against 14 locked fixture cases in
  `tests/fixtures/<slug>/`."

### Test reference data — name the source

Tests need concrete reference data. The specification must name where it comes from:

- **Migrations or compatibility work** → the legacy system, existing behavior, prior API contract, or other
  authoritative source. Locked fixtures or baselines should cite the source and case matrix.
- **New functionality (no legacy reference)** → reference data must be **created**
  before TDD can begin. Name in the specification how: synthetic fixtures, Deliverable Owner-supplied
  golden files, manually-computed expected values, etc.
- **Locked fixtures already present in the repo** → cite the path; reuse don't
  re-create when prior locked fixtures exist for the area you're touching.

### Test strategy value bar — fewer tests, stronger signals

The specification should prevent test sprawl. Do not reward agents for adding many
shallow tests that mostly exercise mocks, implementation details, or duplicated
branches. The test strategy is a review contract, not a quota.

Tests are part of the deliverable contract. The specification defines the required test
intent, reference data, realistic edge cases, and verifying commands before
implementation starts. Implementers may adapt exact test names or local helper mechanics
to match the repo, but they must not weaken, delete, rewrite, or move the specified test
coverage just to make implementation pass. Any material change to test intent, covered
edge cases, reference data, or verification layer requires Deliverable Owner sign-off, an in-place
specification update, and a change-log entry.

Every proposed automated test must answer:

1. Which AC, invariant, public contract, regression, realistic edge case, or risk does
   this test prove?
2. Would this test fail for a meaningful bug a reviewer cares about?
3. Is this behavior already covered by an equal or stronger test nearby?
4. Does the test assert observable behavior or a stable boundary, rather than private
   mechanics that may change during refactor?
5. Is its setup proportional to the risk it covers?

Edge cases are mandatory when the field risk is real, but they should be selected from
actual boundaries users, data, integrations, permissions, time, concurrency, migration
history, or prior bugs can hit. Do not invent fanciful edge cases just to grow the test
list.

Prefer:

- one integrated contract or behavior test over several mock-heavy tests that only
  confirm collaborators were called
- table-driven case matrices when several realistic edge cases share one behavior
  boundary
- compact boundary matrices that cover representative invalid, empty, maximum/minimum,
  unauthorized, cross-tenant, missing-data, ordering, time-zone/date, idempotency, and
  concurrency cases when those risks apply
- focused regression tests for bugs with a known failure mode
- reusing existing fixtures and helpers instead of inventing parallel test worlds
- manual verification only for human-judgment surfaces such as visual fit, copy tone,
  or UAT flows that automation cannot reliably judge

Avoid specifying:

- tests whose only assertion is that a function was invoked
- duplicate happy-path tests across adjacent layers unless each layer owns a distinct
  public contract
- snapshot churn or golden files that reviewers cannot interpret
- tests coupled to temporary helper names, exact private call order, or incidental data
  shape
- unrealistic edge-case permutations that cannot occur through supported inputs or
  repo-declared data flows
- broad "coverage padding" tests added only to make a PR look safer

When a test is intentionally omitted because nearby coverage is already sufficient,
say so briefly in the Test Strategy. That gives implementers permission to keep the PR
clean and gives reviewers a concrete rationale.

If QA later finds that the specified tests are low-signal, missing realistic edge cases,
or testing the wrong boundary, that is a specification quality issue. QA should route the
finding back through the Deliverable Owner or governing workflow for test-strategy clarification,
in-place specification update, and change-log entry before the implementer proceeds.

### Acceptance criteria and test strategy come before execution

The specification is test/AC-driven. Define what proves the deliverable first, then
define how the agent should implement it.

Order of thought:

1. What capability must be true?
2. What acceptance criteria prove it?
3. What realistic edge cases and boundary conditions could break this in the field?
4. What compact tests or manual checks verify each AC and those edge cases?
5. What TDD entry point should fail first?
6. What execution sequence gets from red to green safely?

Do not write an execution sequence first and retrofit ACs afterward.

### Code skeletons for non-test files

Each specification includes **starting skeletons** (function signatures, dataclass shapes, body
outlines with key control flow) for any new non-test file in scope. The implementing
agent treats the skeleton as a starting point, adjusting for real API shapes discovered
during implementation. Skeletons in the specification must be load-bearing only on shape (the
dataclass fields, the function signature, the error-class hierarchy); body details can
adapt.

### Agent autonomy — bounded, not caged

Specifications constrain outcomes, boundaries, and contracts. They do not need to prescribe every
implementation move.

Label or phrase content so implementers can distinguish:

- **Hard constraints** — scope, public contracts, invariants, standards, ACs, halt
  conditions, data-safety rules, user-visible compatibility.
- **Adaptive guidance** — skeleton bodies, helper names, exact decorator syntax, test
  organization, internal mechanics.
- **Discovery budget** — nearby code inspection, current repo patterns, and agent
  judgment inside scope.

Agents may adapt guidance when verified local evidence supports it, but they must keep
hard constraints intact, keep the diff inside scope, and log meaningful deviations.
Contract-changing deviations require Deliverable Owner sign-off, an in-place specification update,
and a change-log entry.

### Agent implementation rules section

Every specification includes a single common **Agent Implementation Rules** section so operational
behavior does not get scattered across the document. The implementation prompt should
point to that section instead of re-copying every rule.

It includes:

- team integration rule: commit/push feature branches only; never merge to the
  integration branch (value captured from Deliverable Owner during intake)
- commit/push guidance: default one coherent green commit per specification; waypoint commits
  only at green recovery points; push on specification completion or explicit handoff/backup
- scope checks against the verified base. Use `git diff <base>...HEAD --stat`
  on committed work. Use the immediate parent for a stacked child and
  integration for standalone and bottom PRs. After a parent lands verify
  the new base before repeating. Inspect staged, unstaged and untracked
  files separately. On a shared milestone branch check each approved slice.
- record working directories and the project's actual test, formatting and
  verification commands per changed area. For missing automation name the
  permitted alternative and evidence. Never skip a required gate.

- run-log maintenance requirements
- execution tracking requirements and any companion utility skills to load, such as
  `zazz-board` for Zazz Board repos or `jira` for Jira-backed repos
- Lead Agent / Contributor Agent coordination model, including task delegation boundaries
  and the Lead Agent's integration and evidence responsibilities
- single-worktree serialization rules: order overlapping phases/tasks so agents do not
  overwrite one another, and make the lead responsible for final integration
- fresh-context QA/verifier guidance when the specification calls for independent
  functionality, performance, code-hygiene, security, accessibility, or standards checks
- bounded autonomy rules: hard constraints vs adaptive guidance
- halt conditions

### Halt Conditions (non-negotiable)

Every specification's Agent Implementation Rules include explicit halt conditions. The
Contributor Agent must stop and surface to the user when any of these occur. Common
halt conditions:

1. Any Open Question unresolved before code change.
2. Same automated test fails 3 iterations in a row.
3. A required local formatting or verification check still fails after two attempts.
4. The scope check for this branch or slice finds an unexpected file.
5. Implementation surfaces a perceived need to modify outside the strict scope directory.
6. A standard not prescribed in the specification matches the file list via the
   `<DOCS_ROOT>/standards/index.yaml` lookup.
7. Reference data unavailable (e.g. local test DB lacks the named reference data/period combo).

Tailor halt conditions to the specification. The list above is the minimum.

### Definition of Done — binary checklist

Every specification includes a binary Definition of Done checklist the Contributor Agent works through.
Unchecked boxes go to the user, not self-marked. Includes:

- All §1 required reading consumed; standards-index verification performed.
- All Open Questions resolved with the user.
- All scoped tests pass. Cite the actual local commands and results.
- All manual verifications complete (cite paths to evidence).
- Required local formatting and verification checks pass.
- Scope checks above match the approved paths for this branch or slice.
- All ACs verified (cite the verifying test or command per AC).
- Run-log/tracker record for this specification up to date through final phase,
  including Contributor Agent outcomes when Contributor Agents were used.
- Verifier sub-agent dispatched and returned all-pass.
- PR draft body links to the specification or Zazz Board specification record and lists each AC's verification.

### Agent Implementation Prompt

Every specification includes a paste-ready prompt for the Contributor Agent session.
This section appears immediately before the final Implementation And Review Change Log,
so the change log remains the final audit trail. The prompt:

- Names the worktree path and the specification path or external specification record.
- Names the run-log path/location when used.
- Names the execution tracking system and required status/update behavior.
- Names companion skills to load for the selected tracking system, such as
  `zazz-board` when the repo uses Zazz Board, `jira` when the repo uses Jira, or
  repo-specific tracker guidance when another system is declared.
- Names prior specifications the agent must read (if this specification depends on others).
- States whether the Lead Agent works alone or delegates to Contributor Agents.
- If Contributor Agents are allowed, tells the Lead Agent how to divide phases or
  tasks, preserve file ownership and scope, collect evidence, reconcile outputs, and
  remain responsible for the final integrated result.
- Tells the Lead Agent to serialize overlapping file work in the single
  worktree, so delegated tasks do not overwrite each other.
- Names any fresh-context QA agents or verifier agents that should evaluate different
  quality dimensions independently.
- Restates non-negotiable rules (strict scope, halt conditions, standards verification,
  TDD discipline, run-log maintenance).
- Orders the work (read the specification; resolve OQs; execute phases; dispatch verifier).
- Includes the Verifier Agent prompt verbatim.
- Names the deliverable (working code, passing tests, run-log section populated,
  PR draft).

The prompt is paste-ready — the Deliverable Owner can copy it into a fresh agent session and the session bootstraps cleanly.

Tracking-system guidance must be conditional, not Zazz-specific by default. If the repo
uses Zazz Board, instruct the implementation session to load `zazz-board`, use the
repo-declared project/deliverable/task identifiers, and update implementation progress,
Contributor Agent task progress, notes, locks, and status through that skill. If the repo uses
Jira, instruct the implementation session to load `jira` and use repo-provided or
Deliverable Owner-provided Jira issue context; do not imply live Jira access unless the repo has
a real integration. If the repo uses another tracker, name the tracker and point to the
repo-declared workflow. If no tracker is used, rely on the run log and PR evidence.

### Implementation And Review Change Log

Every specification ends with an Implementation And Review Change Log. Initial drafts
may say "No changes recorded." After greenlight, accepted Deliverable Owner steering, QA/UAT
findings, PR review feedback, or implementation-discovered bugs that change scope, ACs,
test strategy, execution sequence, public contracts, validation, branch topology, or
user-facing behavior update the relevant specification sections in place.

The change log records the audit trail; it is not a second competing contract. Each
entry should include timestamp, source, changed section links or section numbers, short
rationale, and verification impact. If a future agent needs to understand current
requirements, the body of the specification should read as the current contract. The
change log explains how it got there.

### Sequence diagram (recommended)

A Mermaid sequence diagram showing the end-to-end execution path is recommended in
most specifications. Include for:

- **Stacked deliverables** — the lower-to-upper branch contract is the whole point; required.
- **Multi-actor flows** (CLI → service → DB → renderer; user → API → background job).
- Anything where ordering or ownership is hard to pin down in prose.

Skip for trivial config/docs changes or one-line bug fixes.

### Decisions

Each decision answers "why this over the obvious alternative?" — not neutral
description. If a decision reads like a description, it's incomplete.

### What stays OUT of the specification

- Status fields (Draft/Approved). Workflow state lives in your kanban tool (Zazz Board)
  or your head — not in the document.
- Verbatim standards or container-conventions text → cite, don't restate.
- Speculative future work ("we might want to...") → in or out, no middle.
- Execution state, which belongs in the run log or external record rather than the
  specification.
