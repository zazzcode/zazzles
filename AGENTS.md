# AGENTS.md — zazzles

## Start here

This file owns agent startup and context-loading policy.

At session start, agents MUST read this file and the [design principles](.zazz/standards/design-principles.md), then open the
[agent orientation introduction and contents](.zazz/docs/zazzles-agent-orientation.md#contents).
Agents MUST use that table of contents to select and read the sections relevant to the current task.
Reading every orientation section is not required. Agents MUST load additional sections when the task
expands into those topics.

Links are references, not automatic includes. Agents MUST NOT recursively load every linked guide,
skill, standard or evaluation record. Use the task table below and the orientation's topic maps to
load only the relevant sections before acting. In particular, load the worktree setup guide for
worktree operations, and from the terminal cheat sheet only the section for the command you look up, such
as `wt`, plain Git or disk space; routine edits or builds in an already verified checkout do not require
either guide. Mandatory rules in this file apply regardless of which reference sections are loaded.

The [README](README.md) introduces the project; root [user documentation](docs/README.md) owns
shared guides (`contributing.md`, `technical-approach.md`, `philosophy.md`,
`dependency-remediation-flow.md`, `samples/`) and module
user guides (`docs/audit/`, `docs/agent/`, `docs/remediation/`, `docs/scan/`). Product analysis rules and guidelines belong
in [docs/scan/analysis](docs/scan/analysis/README.md), not `.zazz/`. Agents MUST load the matching
analysis guide when changing scanner evidence or judgment.
Current assignments, progress, evaluation results, and session restrictions belong in the project
docs or local handoff, not this file. Agents MUST verify the actual worktree path, branch, and changes
before editing and MUST preserve unrelated user changes.

## Load context by task

Read known lines directly. When tracing Go entry points to their implementation or
listing callers, use Go LSP. With a shell, run `gopls definition FILE:LINE:COLUMN`
at each call or `gopls references -d FILE:LINE:COLUMN` at the declaration. Use
one-based positions from this checkout. Stop on a wrong root. On errors or empty
results, verify imports and test callers with scoped search and report the fallback.

| Task | Load |
|---|---|
| Run zazzles or configure a decision provider | [README](README.md), then [decision-model user guide](docs/scan/decision-models.md) when needed |
| Lead a Code Scan remediation pilot | [Build, evidence, repair and repeat workflow](.zazz/docs/scan-remediation-iterative-improvement-guide.md) in this repository. Keep pilot instructions and evaluation records out of target applications. |
| Improve zazzles itself from runs on several sample applications: find gaps in the framework, Audit or Code Scan, discuss the recommendations with the owner, build the accepted ones | `zazzles-improvement-loop` skill |
| Product, scope, or architecture decisions | Orientation's [documentation map](.zazz/docs/zazzles-agent-orientation.md#documentation-map); select the document that owns the topic |
| Support a framework, library or driver, or extend its support, in any language | **[Frameworks and libraries: the general rule first](.zazz/standards/general-detection.md#frameworks-and-libraries-the-general-rule-first).** Read it before any code that names one |
| Change how Code Scan detects, records, asks the model, saves results or recommends repairs | [Scan design](.zazz/standards/scan-design.md); [tracing](.zazz/standards/tracing.md) when code is followed; for what the model is sent or asked, [requests to the decision model](.zazz/standards/decision-model-requests.md); [analyzers](.zazz/standards/analyzers.md) to change, extend or create one; then the matching [analysis guide](docs/scan/analysis/README.md); [project preferences](.zazz/standards/project-preferences.md) for how work is planned, recorded, reviewed and measured |
| Find the code that decides a status, confidence, answer meaning or repair strategy | [How a status is decided](.zazz/architecture/decisions.md) |
| Change a saved field, a report reader, the run manifest, HTML or SARIF | [Saved results](.zazz/architecture/saved-results.md) |
| Graph structure or outbound service paths | [Repository graph design](.zazz/architecture/repository-graph.md), then relevant architecture sections |
| Author or refine a spec | Relevant [plan](.zazz/project/implementation-plan.md) and contract, `spec-builder`, and [spec hygiene](.zazz/standards/spec-hygiene.md) |
| Implement, test, resume, or verify work | Assigned contract and local run log, [execution discipline](.zazz/docs/agent-execution-discipline.md), `spec-driven`, and matched [standards](.zazz/standards/index.yaml) |
| Create or manage a worktree | [Worktree setup](.zazz/docs/worktree-setup.md); [Worktrunk commands](.zazz/docs/terminal-cheat-sheet.md#worktrees-with-worktrunk) only when using Worktrunk |
| Look up a terminal command: worktrees, branches, build and test, disk space, pull requests | The matching section of the [terminal cheat sheet](.zazz/docs/terminal-cheat-sheet.md) |
| Set up or troubleshoot Go navigation in Claude Code, Codex or Antigravity | [gopls setup](.zazz/docs/gopls-setup.md) |
| Use a coding tool that can create its own worktrees, branches, sessions or subagents | [Agent tool integrations](.zazz/docs/agent-tool-integrations.md) |
| Refine SDLC or ownership/process rules | [Zazz methodology](.zazz/docs/zazz-methodology.md) |
| Edit documentation or standards | Matched [standards](.zazz/standards/index.yaml) and `doc-check` |
| Prepare, review, or resolve feedback on a PR | [PR process](.zazz/standards/pr-process.md) and matching `pr-builder`/`pr-review`/`pr-fix-findings` skill, or `pr-review-fix-loop` to take a draft through all passes; [human-review guide](.zazz/docs/human-in-loop-pr-review-strategy.md) only for review policy |

Skills live in `.agents/skills/`; agents MUST load only the matching skill. Procedures belong in their
owning guides so this entry point stays small and stable.

## Authorization and delivery

An explicit user request to implement authorizes the requested work in the assigned isolated feature
worktree. Agents MUST NOT require a separate Deliverable Owner ceremony or repeated confirmation.
Agents MUST record bounded implementation scope and acceptance evidence in a tracked implementation
contract and refine it as the user steers the work. A backlog entry alone is not an implementation request.
The human user owns scope and review decisions; this is the meaning of Deliverable Owner in older guides.

Agents MUST use the assigned worktree for related architecture, documentation, implementation, and tests.
Independent future deliverables MAY be split when useful; agents MUST NOT create extra worktrees or PRs
merely for steps of the active task. These authorization rules take precedence over stricter
greenlight/topology wording in the methodology, execution discipline, and skills.

## Keep this file small; keep no separate notes

This file is only the entry point. Agents MUST NOT add rules, decisions or lessons here that belong in
another document, and MUST NOT save notes about zazzles in a tool's own memory, such as Claude memories.
Nobody else can see those, and they can contradict the repository.

- How we work on zazzles: the document in `.zazz/` that owns the topic. Find the standards for a task in
  [the standards index](.zazz/standards/index.yaml), load only those that match, and list a new one there.
- How a remediation is done in a target application: the remediation framework in `agent/`, after the
  owner approves the text.
- Notes for the current task only: `.zazz/ephemeral/`.

## Worktree location

This repository uses one bare Git directory, `<container>/.bare/`, with sibling worktrees such as
`<container>/stage/` and `<container>/nextjs-support-mvp/`. Agents MUST view, edit, build and test in
the user-assigned sibling worktree. The container and `.bare/` are not source checkouts.

Agents MUST NOT create or use worktrees outside this structure, including `.claude/worktrees/`,
other tool-specific nested checkouts, temporary clones or alternate repository copies. Any authorized
new worktree MUST be registered with the existing `.bare/` repository and placed directly under the
same container. Reuse the assigned checkout for the current deliverable. A session that finds itself
in a checkout outside this structure, or on a branch that a coding tool created by itself instead of
the assigned branch, MUST stop and ask the owner; it MUST NOT work around a guard that blocks edits
there.

Before editing, agents MUST verify `pwd`, `git branch --show-current`, `git status --short --branch`
and `git worktree list`. The active user's assigned path takes precedence over paths in older
handoffs. If a handoff points at another checkout, resolve it against the assigned worktree before
continuing; do not silently switch to the handoff's path. See [worktree setup](.zazz/docs/worktree-setup.md).

## Delegated agents

These rules apply to every coding tool that starts subagents or separate sessions:

- No subagent gets its own worktree, clone or other copy of the repository. Subagents share the
  assigned checkout and own disjoint files.
- Subagents on lower-cost models are acceptable for scoped implementation. The lead reviews their
  diffs and runs the gates. [Models for each role](.zazz/standards/project-preferences.md#models-for-each-role)
  says which model leads, reviews and builds.
- Every agent's model is visible. Pass an explicit model when starting a subagent or session, because
  an agent started without one can inherit the parent's model. Begin each agent's description with its
  model, for example `[opus] plan review r1` or `[sonnet] phase 03 implementer`. Show an agent, role and
  model table when starting agents and in every progress or final report. A brief for an agent that can
  start its own agents requires the same labeling and asks it to report the models it used.

Tool-specific session and worktree settings live in [agent tool integrations](.zazz/docs/agent-tool-integrations.md).

## Branch model

`stage` integrates reviewed work; `main` receives human-operated release promotion and version tags.
All fixes flow through `stage`. Agents MUST NOT merge PRs, merge locally into integration, tag releases,
or push directly to integration. Only explicitly assigned concept, architecture, or methodology
documentation may be edited in `stage/`; this does not permit spec work or feature implementation there.
Detailed layout and operations live in [worktree setup](.zazz/docs/worktree-setup.md).

Before committing or pushing, agents MUST verify path/branch, `git config user.name` (**zazzcode**),
and the zazzcode Git/`gh` authentication profile. Feature/deliverable PRs MUST start as drafts and target `stage`.

## Document model

**Internal DOCS_ROOT: `.zazz/`**. User-facing documentation belongs in root `docs/`. Specs are Git-tracked in `.zazz/specifications/`; execution scratch belongs in
gitignored `.zazz/ephemeral/` and MUST NOT be committed. Zazz Board is not used. See the
[documentation map](.zazz/docs/zazzles-agent-orientation.md#documentation-map) for durable document owners.

## Credentials and live model calls

Agents MUST NOT print `.env` contents or credentials, include secrets in tracked files, or pass keys
in command arguments. Agents MUST pass only the selected provider's key to the scanner child process.
Offline checks need no key. An existing local key is configuration, not authorization for paid calls.
The owner's typical live check is standing-authorized: when the owner asks for a live check of a
sample, run one judged scan with `--judge gemini --judge-model gemini-decision-1`, judging every finding
that needs it, without asking for a limit (the standard model since 2026-12-16;
[why](.zazz/learnings/detection-generalization/judge-model-comparison.md)). To scan less, scan one route or entry; every finding in that scope is judged. Anything larger or another provider/model still needs the owner's word.
Agents MUST follow the user's active provider/model restrictions, keep live request counts small and
explicit, and MUST NOT use automatic provider/model fallback. Judge transport retries only
transient failures (HTTP 408/429/500/502/503/504/529, timeouts, dropped connections; up to 3 times)
and stops a scan only for an account failure or an unresponsive model; agents MUST NOT add other
retries or stop conditions without an owner-approved spec. Funding context is not authorization to
exhaust a balance. Alternative adapters MAY be tested with local HTTP stubs.

## Verification

Agents MUST run the assigned contract's scoped checks using the worktree's declared Go toolchain.
The [contributor guide](docs/contributing.md) owns build, test, vet, and format commands;
[evidence conventions](.zazz/standards/testing.md) define the required validation record.
Agents MUST format only changed Go files and keep documentation changes within the requested scope.
A linked-computer session runs checks with the shared `.tools/` toolchain described in
[worktree setup](.zazz/docs/worktree-setup.md#linked-computer-agent-toolchain).
