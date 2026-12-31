# AGENTS.md — zazzles

## Start here

This file owns agent startup and context-loading policy.

At session start, agents MUST read this file, the [design principles](.zazz/standards/design-principles.md)
and the [agent execution standard](.zazz/standards/agent-execution.md), then open the
[orientation introduction and contents](.zazz/docs/zazzles-agent-orientation.md#contents).
The execution standard is mandatory even for a short task. Its local authority and worktree rules
take precedence over older guides and skills.
Agents MUST use that table of contents to select and read the sections relevant to the current task.
Reading every orientation section is not required. Agents MUST load additional sections when the task
expands into those topics.

Links are references, not automatic includes. Agents MUST NOT recursively load every linked guide,
skill, standard or evaluation record. Use the task table below and the orientation's topic maps to
load only the relevant sections before acting. In particular, load the worktree setup guide for
worktree operations, and from the terminal cheat sheet only the section for the command you look up, such
as `wt`, plain Git or disk space; routine edits or builds in an already verified checkout do not require
either guide. Match paths and activities in the [standards index](.zazz/standards/index.yaml) as scope changes.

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

For Go navigation, follow the [LSP and fallback rules](.zazz/standards/agent-execution.md#scope-and-concurrent-work).

| Task | Load |
|---|---|
| Run zazzles or configure a decision provider | [README](README.md), then [decision-model user guide](docs/scan/decision-models.md) when needed |
| Lead a Code Scan remediation pilot | [Build, evidence, repair and repeat workflow](.zazz/docs/scan-remediation-iterative-improvement-guide.md) and [record boundaries](.zazz/standards/agent-execution.md#execution-records). |
| Improve zazzles itself from runs on several sample applications: find gaps in the framework, Audit or Code Scan, discuss the recommendations with the owner, build the accepted ones | `zazzles-improvement-loop` skill |
| Product, scope, or architecture decisions | Orientation's [documentation map](.zazz/docs/zazzles-agent-orientation.md#documentation-map); select the document that owns the topic |
| Support a framework, library or driver, or extend its support, in any language | **[Frameworks and libraries: the general rule first](.zazz/standards/general-detection.md#frameworks-and-libraries-the-general-rule-first).** Read it before any code that names one |
| Change how Code Scan detects, records, asks the model, saves results or recommends repairs | [Scan design](.zazz/standards/scan-design.md); [tracing](.zazz/standards/tracing.md) when code is followed; for what the model is sent or asked, [requests to the decision model](.zazz/standards/decision-model-requests.md); [analyzers](.zazz/standards/analyzers.md) to change, extend or create one; then the matching [analysis guide](docs/scan/analysis/README.md); [project preferences](.zazz/standards/project-preferences.md) for how work is planned, recorded, reviewed and measured |
| Find the code that decides a status, confidence, answer meaning or repair strategy | [How a status is decided](.zazz/architecture/decisions.md) |
| Change a saved field, a report reader, the run manifest, HTML or SARIF | [Saved results](.zazz/architecture/saved-results.md) |
| Graph structure or outbound service paths | [Repository graph design](.zazz/architecture/repository-graph.md), then relevant architecture sections |
| Compare approaches, revise a proposal or record an owner decision | `proposal-builder` and the [proposal index](.zazz/proposals/proposals.imdex.md). Keep proposals in the [proposal directory](.zazz/proposals/) and update that index for saved work. |
| Start from a proposal or issue, choose a contract or find prior work | [Issue, standalone specification or initiative](.zazz/standards/spec-hygiene.md#where-the-contract-lives) and [dated history](.zazz/specifications/index.md) |
| Organize an initiative and its work bundle | [Implementation planning](.zazz/standards/implementation-planning.md) and `initiative-builder` |
| Sequence deliverables or revise an initiative plan | [Implementation planning](.zazz/standards/implementation-planning.md) and `implementation-planner` |
| Author or refine a spec | Relevant [plan](.zazz/project/implementation-plan.md) and contract, `spec-builder`, and [spec hygiene](.zazz/standards/spec-hygiene.md) |
| Take, resume, review or close a Zazzles bug | `bug-intake` to triage and start; [Bug fixes](.zazz/standards/bug-fixes.md), starting with the issue and any prior comments |
| Implement, test, resume, or verify work | Assigned contract and local run log, [execution guide](.zazz/docs/agent-execution-discipline.md), `spec-driven`, and matched [standards](.zazz/standards/index.yaml) |
| Create or manage a worktree | [Worktree setup](.zazz/docs/worktree-setup.md); [Worktrunk commands](.zazz/docs/terminal-cheat-sheet.md#worktrees-with-worktrunk) only when using Worktrunk |
| Look up a terminal command: worktrees, branches, build and test, disk space, pull requests | The matching section of the [terminal cheat sheet](.zazz/docs/terminal-cheat-sheet.md) |
| Set up or troubleshoot Go navigation in Claude Code, Codex or Antigravity | [gopls setup](.zazz/docs/gopls-setup.md) |
| Use a coding tool that can create its own worktrees, branches, sessions or subagents | [Agent tool integrations](.zazz/docs/agent-tool-integrations.md) |
| Refine the delivery process or ownership | [Zazz methodology](.zazz/docs/zazz-methodology.md#section-guide) and the standard that owns the decision |
| Maintain or copy development skills | [Authoring](.zazz/standards/zazz-framework-skill-authoring.md) and [skill groups](.zazz/docs/zazz-methodology.md#choose-skills-by-task) |
| Edit documentation or standards | Matched [standards](.zazz/standards/index.yaml) and `doc-check` |
| Prepare, review, or resolve feedback on a PR | [PR process](.zazz/standards/pr-process.md) including [local checks](.zazz/standards/pr-process.md#zazzles-checks-for-the-pr-skills), [sizing](.zazz/standards/pr-slices.md) and [role models](.zazz/standards/project-preferences.md#models-for-each-role). Use `pr-builder`, `pr-review` or `pr-fix-findings` for one task. Start [pr-review-fix-loop](.agents/skills/pr-review-fix-loop/SKILL.md) on every draft. |

Load only the matching `.agents/skills/` entry point and the companions it calls for at this step.
Use local standards and the assigned contract for project rules and evidence.

## Authorization and delivery

An explicit implementation request authorizes the assigned work. Follow the
[contract and authority rules](.zazz/standards/agent-execution.md#authorization-and-delivery).

## Keep this file small; keep no separate notes

Keep this file for startup and routing. Follow the
[records and memory rules](.zazz/standards/agent-execution.md#execution-records).

## Worktree location

Before editing, follow the [assigned checkout checks](.zazz/standards/agent-execution.md#worktree-location).
The [setup guide](.zazz/docs/worktree-setup.md) gives commands.

## Delegated agents

Use the [shared checkout, model and reporting rules](.zazz/standards/agent-execution.md#delegated-agents)
and [role table](.zazz/standards/project-preferences.md#models-for-each-role).

## Branch model

Integration is `stage`. Release promotion to `main` is human-operated. Check
[identity and checkout scope](.zazz/standards/agent-execution.md#worktree-location),
[draft and merge rules](.zazz/standards/pr-process.md#draft-first-human-merge) and
[stack bases](.zazz/standards/pr-slices.md#stacks).

## Document model

**Internal DOCS_ROOT: `.zazz/`**. Public guides live under `docs/`. Specifications are
[tracked in Git](.zazz/specifications/README.md#storage-policy) and scratch stays in
[ignored local records](.zazz/standards/agent-execution.md#execution-records). Zazz Board
is unused. See the [documentation map](.zazz/docs/zazzles-agent-orientation.md#documentation-map).

## Credentials and live model calls

Apply the [secrets, provider, authorization and retry rules](.zazz/standards/agent-execution.md#credentials-and-live-model-calls)
before handling credentials or using a live model.

## Verification

Use the [verification rules](.zazz/standards/agent-execution.md#verification),
[contributor commands](docs/contributing.md#verification) and [evidence standard](.zazz/standards/testing.md).
