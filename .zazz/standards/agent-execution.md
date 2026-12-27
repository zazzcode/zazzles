---
last_updated_at: 2026-12-27
---

# Agent execution

These rules apply to every Zazzles session, including reviews and handoffs. They collect the
repository's [entry instructions](../../AGENTS.md#start-here) and execution rules as of
2026-12-27. The [execution guide](../docs/agent-execution-discipline.md) gives worked steps.

## Authorization and delivery

An explicit user request to implement authorizes the requested work in the assigned isolated feature
worktree. Agents MUST NOT require a separate Deliverable Owner ceremony or repeated confirmation.
Agents MUST record bounded implementation scope and acceptance evidence in a tracked implementation
contract and refine it as the user steers the work. A backlog entry alone is not an implementation request.
The human user owns scope and review decisions. This is the meaning of Deliverable Owner in older guides.

Agents MUST use the assigned worktree for related architecture, documentation, implementation, and tests.
Independent future deliverables MAY be split when useful. Agents MUST NOT create extra worktrees or PRs
merely for steps of the active task. These authorization rules take precedence over stricter
greenlight/topology wording in the methodology, execution discipline, and skills.

The owner decides product and architecture direction, subjective behavior, acceptance,
sign-off and readiness. A lead coordinates contributors and integrates their evidence.
A verifier or QA agent checks independently and MUST NOT change the implementation unless
explicitly reassigned. See [delegation](#delegated-agents).

Before implementation the lead MUST record the contract and review shape. Use the
[specification standard](spec-hygiene.md) for features, architecture, refactoring or work
across layers. Link the applicable feature and architecture decisions. A narrow
[bug](bug-fixes.md#define-the-contract) or simple task can use a tracked issue. A task
MUST specify the change, constraints, pass criteria and validation evidence. Move broader
work to a specification before continuing. For a planned deliverable, identify the project
and deliverable owners, relevant feature and project milestone or state that none applies.

When accepted steering or review changes the contract, update it in place, record why and
repeat affected checks under the [change protocol](../../.agents/skills/spec-driven/SKILL.md#change-protocol).
A change to scope, acceptance or review shape needs the owner's decision.

### Evidence for bugs and simple tasks

The issue SHOULD show the observed and expected behavior, reproduction or diagnostic
evidence, acceptance criteria, test layer and command, realistic edge cases and the proof
required in the PR. For operational risk, include rollback or mitigation steps. When no
automated regression is added, document the exception, approver, alternative evidence and
remaining risk. This does not waive [required regression coverage for code repairs](testing.md#protect-existing-tests-during-a-repair).

For example, a task correcting a guide link can name the old destination, the intended
heading, the command that checks the link and the result a reviewer should see.

## Worktree location

This repository uses one bare Git directory, `<container>/.bare/`, with sibling worktrees such as
`<container>/stage/` and `<container>/nextjs-support-mvp/`. Agents MUST view, edit, build and test in
the user-assigned sibling worktree. The container and `.bare/` are not source checkouts.

Agents MUST NOT create or use worktrees outside this structure, including `.claude/worktrees/`,
other tool-specific nested checkouts, temporary clones or alternate repository copies. Any authorized
new worktree MUST be registered with the existing `.bare/` repository and placed directly under the
same container. In an existing workspace, never rerun setup or conversion.
Reuse the assigned checkout for the current deliverable. A session that finds itself
in a checkout outside this structure, or on a branch that a coding tool created by itself instead of
the assigned branch, MUST stop and ask the owner. It MUST NOT work around a guard that blocks edits
there.

Before editing, agents MUST verify `pwd`, `git branch --show-current`, `git status --short --branch`
and `git worktree list`. The active user's assigned path takes precedence over paths in older
handoffs. If a handoff points at another checkout, resolve it against the assigned worktree before
continuing. Do not silently switch to the handoff's path. See [worktree setup](../docs/worktree-setup.md).

Confirm the common Git directory with
`git rev-parse --path-format=absolute --git-common-dir`. Use flat, descriptive branch names
with hyphens and no slash. Match the worktree name when practical. Use the assigned
worktree for an authorized series of branches, one active branch at a time. For a stack,
follow [slice order](pr-slices.md#stacks) and [review before stacking](pr-process.md#review-before-stacking).

Keep the integration checkout clean. Apart from synchronization, only explicitly assigned
concept, architecture or methodology documentation may be edited in `stage/`. This exception
excludes specifications, implementation and scratch work. Before committing or pushing, agents
MUST verify the checkout and branch, `git config user.name` (**zazzcode**) and the zazzcode
Git and `gh` authentication profile. [PR process](pr-process.md#draft-first-human-merge)
governs publication, integration and human release authority. Agents MUST NOT use
`wt merge` or `wt step push` to integrate into `stage` or `main`.

### Desired ✅

Use the assigned sibling even if an older handoff names a different checkout. Compare the
committed state and recover the records needed to resume before making changes.

### Not desired ❌

```text
Each spec has its own branch and worktree.
# This would force extra worktrees for related work. Earlier .zazz/docs/worktree-setup.md at a292a47c1.
```

## Scope and concurrent work

- At start or resume, read the assigned contract and latest execution record. For bugs,
  follow the [issue checkpoints](bug-fixes.md#issue-checkpoints) and compare the last tested
  revision and open questions with the actual diff.
- Check the path and branch before edits, tests, commits and pushes. Inspect the diff
  against the intended base before editing, broad linting or automatic fixes. Stay within
  the contract. For a stack, limit checks and fixes to the active slice. Do not format,
  lint or fix parent files unless assigned to that lower branch.
- Preserve unrelated work, including ignored files. If a file changes unexpectedly, ask
  whether the developer edited it. Work around concurrent edits. Agents MUST NOT revert
  another person's changes without an explicit request.
- Read known lines directly. To trace Go entry points or list callers, use Go LSP.
  In a shell, use `gopls definition FILE:LINE:COLUMN` on each call or
  `gopls references -d FILE:LINE:COLUMN` on the declaration. Use one-based positions.
  Stop on a wrong root. For errors or empty results, verify imports and test callers with
  scoped search and report the fallback.
- Prefer declared commands and wrappers. Keep arguments and order stable on repeat runs,
  group related read-only checks when practical, use `rg` when available and check state
  with `git status --short --branch`.

## Delegated agents

These rules apply to every coding tool that starts subagents or separate sessions:

- No subagent gets its own worktree, clone or other copy of the repository. Subagents share the
  assigned checkout and own disjoint files.
- Subagents on lower-cost models are acceptable for scoped implementation. The lead reviews their
  diffs and runs the gates. [Models for each role](project-preferences.md#models-for-each-role)
  says which model leads, reviews and builds.
- Every agent's model is visible. Pass an explicit model when starting a subagent or session, because
  an agent started without one can inherit the parent's model. Begin each agent's description with its
  model, for example `[opus] plan review r1` or `[sonnet] phase 03 implementer`. Show an agent, role and
  model table when starting agents and in every progress or final report. A brief for an agent that can
  start its own agents requires the same labeling and asks it to report the models it used.

The lead MUST serialize overlapping edits, integrate the results and arrange independent
verification where required. See [tool settings](../docs/agent-tool-integrations.md).

## Execution records

Use the ignored `.zazz/ephemeral/<slug>-run-log.md`. A milestone or stack can share one
log organized by deliverable. Append entries. Do not rewrite earlier entries without an
explicit user request. Record question resolutions, standards checked, phase results,
commands and outcomes, deviations and owner decisions, manual evidence locations, QA
findings, rework, verifier summaries and handoff details. Required issue updates still
belong on the issue.

Agents MUST NOT commit scratch files or save project notes in tool-specific memory.
Promote durable outcomes to the [owning document](../docs/zazzles-agent-orientation.md#documentation-map)
when product, feature, architecture, plan, milestone, proposal or engineering rules change.
Keep lasting development rules in standards. Keep pilot instructions and evaluation
records out of target applications. Update an installed remediation instruction
in `agent/` only after the owner approves the text. Follow [artifact retention](run-artifacts.md)
for outputs and [documentation hygiene](docs-hygiene.md) for tracked changes. Edit the
owning document in place, mark resolved work Implemented, Done, Rejected or Deferred,
and remove obsolete recommendations or record the completed action.

## Credentials and live model calls

Agents MUST NOT print `.env` contents or credentials, include secrets in tracked files, or pass keys
in command arguments. Agents MUST pass only the selected provider's key to the scanner child process.
Offline checks need no key. An existing local key is configuration, not authorization for paid calls.
When the owner asks for a live sample check, the standing authorization covers **one**
judged scan with `--judge gemini --judge-model gemini-decision-1`
([model choice, 2026-12-16](../learnings/detection-generalization/judge-model-comparison.md)).
Judge every finding that needs it without asking for a limit. To reduce scope, scan one route
or entry and judge every applicable finding in that scope. Larger runs or a different provider
or model need the owner's approval. Follow active provider and model restrictions, keep
request counts small and explicit, and never fall back automatically. Funding information
does not authorize spending the balance. Alternative adapters MAY use local HTTP stubs.

The judge retries only transient failures (HTTP 408/429/500/502/503/504/529, timeouts and
dropped connections) up to three times. It stops a scan only for an account failure or an
unresponsive model. Agents MUST NOT add retries or stop conditions without an owner-approved
specification. See [measurement](scan-design.md#experiments-and-measurement) for separate probes.

## Verification

Agents MUST run the assigned contract's scoped checks using the worktree's declared Go toolchain.
The [contributor guide](../../docs/contributing.md) owns build, test, vet, and format commands.
[Evidence conventions](testing.md) define the required validation record.
Agents MUST format only changed Go files and keep documentation changes within the requested scope.
A linked-computer session runs checks with the shared `.tools/` toolchain described in
[worktree setup](../docs/worktree-setup.md#linked-computer-agent-toolchain).

Verify the working state and match evidence to acceptance criteria and risk. Use deterministic
checks wherever a rule can be tested reliably. Record the exact commands and outcomes. Explain
each unrun check and remaining risk. Treat failures as caused by the branch until evidence shows
otherwise, including failures in unedited files that use a shared dependency. Document known
integration failures or disabled checks in the verification section of [AGENTS.md](../../AGENTS.md#verification).

Agents MAY prepare drafts, update evidence and address feedback within scope. They MUST NOT
approve their work, bypass human review, merge locally into integration, merge PRs, push directly
to integration or tag a release. Follow [review passes](pr-process.md#review-passes-run-in-series).

## Halt conditions

Stop the affected work and tell the owner when a question blocks implementation, a material
change is needed, a required file or service is outside scope, an applicable standard was
missed in the contract, required data or access is missing, the same test fails repeatedly
without a clear next step, or a merge, rebase or conflict resolution is unsafe or uncertain.

For shared environments and databases, start with logs, configuration, connection checks
or read-only queries. Agents MUST NOT drop, recreate, truncate, bulk-delete, reset or rebuild
shared state as a troubleshooting shortcut. If recovery may be destructive, stop and ask
the owner before taking that action.
