# zazzles — agent orientation

Use this map for the code layout, local paths and document owners.
[AGENTS.md](../../AGENTS.md#start-here) gives the startup sequence.
[Agent execution](../standards/agent-execution.md) owns session guardrails.

Current delivery status and capabilities live in the [implementation plan](../project/implementation-plan.md) and
[detection capabilities](../../docs/scan/detection-capabilities.md).

<a id="current-work"></a>

## Contents

| Section | Consult for |
| --- | --- |
| [Code structure](#code-structure) | Top-level layout (`audit/`, `agent/`, `scan/`) and links to package maps |
| [Portable workspace and DEV_ROOT](#portable-workspace-and-dev_root) | Resolving local checkout and sample paths |
| [Branches and worktrees](#branches-and-worktrees) | Worktree operational guides and `_test-findings/` output location |
| [Working protocol](#working-protocol) | Pointers to execution, verification, and PR guides |
| [Available vulnerable sample apps](#available-vulnerable-sample-apps) | Local checkout paths under `<DEV_ROOT>` and link to handling rules |
| [Task reading paths](#task-reading-paths) | Focused starting sections for scanner engineering tasks |
| [Documentation map](#documentation-map) | Single owning document for each topic |

## Code structure

Zazzles uses a single root Go module (`go.mod` and `go.sum`). The
[project workflow](../../README.md#modules) starts with an audit and continues
through remediation, source review and recurring verification.

| Area | Source and guides |
| --- | --- |
| Dependency Audit | `audit/` with the CLI in `audit/cmd/audit/`. See the [Audit guide](../../docs/audit/README.md). |
| Remediation Framework | `agent/` with the `remediate` CLI in `agent/cmd/remediate/` and the installer and skills for application checkouts. See the [Remediation Framework guide](../../docs/agent/README.md). |
| Code Scan | `scan/` with the canonical CLI in `scan/cmd/scan/`. Root `cmd/scan/` is a compatibility entry point. Both call `scan/cli.Run`. Go enforces the package boundary through `scan/internal/`. See the [Code Scan guide](../../docs/scan/README.md). |
| Recurring security maintenance | The [operator workflow](../../README.md#recurring-security-maintenance) reuses Audit and the Remediation Framework. |

Shared user guides and curated sample reports live under `docs/`.
See the [documentation index](../../docs/README.md) to follow the user workflow.

Package-level responsibilities and rules live in their owning docs:

- [Implemented package boundaries](../architecture/README.md#11-implemented-package-boundaries) —
  authoritative Go package map, analyzer terminology, and evidence validation model.
- [Contributor repository layout](../../docs/contributing.md#repository-layout) — directory map and
  build/test/format commands.
- [Code structure standard](../standards/code-structure.md#1-package-layout) — package rules and
  splitting thresholds.

## Portable workspace and DEV_ROOT

`<DEV_ROOT>` means this computer's development directory (usually `~/Dev`). It is a
placeholder, independent of environment variables. The usual repository container is
`<DEV_ROOT>/zazzcode/zazzles`. See [portable paths](../standards/run-artifacts.md#paths-in-tracked-pages).

## Branches and worktrees

For the assigned checkout see [worktree location](../standards/agent-execution.md#worktree-location).
For the output directory, including `_test-findings/`, see
[run artifacts](../standards/run-artifacts.md#raw-output-stays-outside-every-worktree).
Use these guides when needed.

- [Worktree setup](worktree-setup.md) — `.bare/` sibling-worktree layout, creation, repair, and
  [linked-computer toolchain](worktree-setup.md#linked-computer-agent-toolchain).
- [Using gh-stack](using-gh-stack.md) and the [gh-stack skill](../../.agents/skills/gh-stack/SKILL.md) —
  commands for [dependent branches](../standards/pr-slices.md#stacks).
- [Terminal cheat sheet](terminal-cheat-sheet.md) — commands by purpose; load only the matching section:
  [Worktrunk](terminal-cheat-sheet.md#worktrees-with-worktrunk) when using `wt` or configuring its hooks,
  plain Git, build and test, [disk space](terminal-cheat-sheet.md#disk-space) or pull requests.
- [Getting started](../../docs/scan/getting-started.md#local-environment-file) &
  [decision models](../../docs/scan/decision-models.md#credentials-and-local-environment) — local
  `.env`, `direnv`, and provider configuration.

## Working protocol

| Task | Standard | Procedure or reference |
| --- | --- | --- |
| Start or resume | [Authorization and scope](../standards/agent-execution.md#authorization-and-delivery) | [Execution guide](agent-execution-discipline.md) |
| Resolve an open decision | [Contract choices](../standards/spec-hygiene.md#where-the-contract-lives) | [Proposal builder](../../.agents/skills/proposal-builder/SKILL.md) and [previous decisions](../proposals/proposals.imdex.md) |
| Investigate a bug | [Issue checkpoints](../standards/bug-fixes.md#issue-checkpoints) | [Contract selection](human-in-loop-pr-review-strategy.md#simple-bugs-and-tasks) |
| Verify and record work | [Verification](../standards/agent-execution.md#verification), [evidence](../standards/testing.md#9-evidence-expected-on-a-pr) | [Contributor checks](../../docs/contributing.md#verification), [handoff example](agent-execution-discipline.md#execution-records) |
| Prepare a draft | [PR process](../standards/pr-process.md), [PR slices](../standards/pr-slices.md) | [Pull request commands](terminal-cheat-sheet.md#pull-requests) |
| Review a draft or respond to findings | [Roles and evidence](../standards/pr-process.md#who-reviews-and-who-fixes) | [Run or resume the review loop](../../.agents/skills/pr-review-fix-loop/SKILL.md) |
| Adapt development skills | [Skill authoring](../standards/zazz-framework-skill-authoring.md) | [Choose folders](zazz-methodology.md#choose-skills-by-task) and [check local rules](zazz-methodology.md#adapt-a-receiving-project) |
| Handle credentials or paid work | [Live permissions](../standards/agent-execution.md#credentials-and-live-model-calls) | [Provider setup](../../docs/scan/decision-models.md#credentials-and-local-environment) |

## Available vulnerable sample apps

The [vulnerable sample apps catalog](../project/vulnerable-sample-apps.md#applications) owns pinned
revisions, stacks, and expected findings (with older Python targets under
[other evaluated apps](../project/vulnerable-sample-apps.md#other-evaluated-applications) and PHP
DVWA under [PHP evaluation](../evaluation/php-support-results.md)).

Before using a checkout, read the [reference sample rules](../standards/run-artifacts.md#reference-samples).
Expected locations under `<DEV_ROOT>` follow.

- Under `<DEV_ROOT>/zazzcode/`: `vuln-nextjs` (owner-maintained Next.js lab; full app + prototype
  pollution fixtures), `DVWA` (PHP), `vuln-symfony` (PHP), `vuln-drupal` (PHP),
  `vuln-django-play-plus` (owner-maintained Django lab, source export only)
- Under `<DEV_ROOT>/`: `oss-oopssec-store`, `juice-shop`, `nodejs-goof`, `vuln-demo-app`,
  `vulnerable-typescript-app`, `vulnpy`, `ThreatByte`, `python-insecure-app`, `vulnerable-flask-app`
- Under `<DEV_ROOT>/vulnerable/`: `capital`, `vulnapp-python`. Its `juice-shop` is a newer revision than the pin

For repairs see [working on an independent copy](../../docs/samples/reference-policy.md#remediate-a-copy).

## Task reading paths

For general startup, worktree, spec, and PR tasks, see the
[AGENTS.md task table](../../AGENTS.md#load-context-by-task). For Code Scan engineering tasks:

| Task | Start here | Expand only for |
| --- | --- | --- |
| Configure/run a judge | [Credentials](../../docs/scan/decision-models.md#credentials-and-local-environment), [live scope](../../docs/scan/decision-models.md#scope-a-live-run) | [Live permissions](../standards/agent-execution.md#credentials-and-live-model-calls) and API-specific diagnosis |
| Change a Scan reader, runner, call binding or report assembly | [Where a change belongs](../architecture/README.md#changing-a-language-reader-or-analyzer), [package layout](../standards/code-structure.md#1-package-layout) and the assigned contract | [Pipeline](../architecture/README.md#pipeline) and [entry model](../architecture/common-entry-dispatch.md#the-records) |
| Change, extend or add an analyzer, or bind a language | [Analyzer standard](../standards/analyzers.md), assigned contract, [analyzer table](../architecture/analysis-packs.md#current-implementation-status), matching [analysis guide](../../docs/scan/analysis/README.md) | [Component ownership](../architecture/analysis-packs.md#boundary-and-ownership); exact operand/flow/parser models required by its tests |
| Change evidence or gates | [Claim completeness](../architecture/evidence-and-claims.md#claim-specific-completeness-and-outcomes), [calibration pairs](../../docs/scan/analysis/calibration.md#regression-pairs) | Relevant graph/trace/API sections |
| Change a policy, status, question, answer meaning or repair strategy | [How a status is decided](../architecture/decisions.md#the-steps-and-their-code), [what must not break](../architecture/decisions.md#what-must-not-break) | [Requests and answers](../architecture/trace-judgment.md), [request standard](../standards/decision-model-requests.md) |
| Change a saved field, a reader, the run manifest, HTML or SARIF | [Saved results](../architecture/saved-results.md), [the two readers](../architecture/saved-results.md#the-two-readers) | [Saved findings contract](../../docs/scan/findings-schema.md) |
| Change entries/dispatch | [Entry model](../architecture/common-entry-dispatch.md#the-records), [graph design](../architecture/repository-graph.md) | Specific HTTP/browser/GraphQL/gRPC contract |

## Documentation map

| Topic | Owning document |
| --- | --- |
| Product goals, status, and roadmap | [Implementation plan](../project/implementation-plan.md) |
| What Code Scan detects in which language | [Detection capabilities](../../docs/scan/detection-capabilities.md) |
| Architecture & package map | [Architecture README](../architecture/README.md), with [which page explains what](../architecture/README.md#which-page-explains-what) |
| How a record becomes a Confirmed vulnerability, a Confirmed data exposure, Protected or Review; confidence, answer meanings, strategies | [How a status is decided](../architecture/decisions.md); for users, [interpreting results](../../docs/scan/interpreting-results.md#how-a-result-is-decided) |
| Saved reports, run manifest, shared code, HTML and SARIF | [Saved results](../architecture/saved-results.md); fields in [saved findings](../../docs/scan/findings-schema.md) |
| Rules for detection and for requests to the model | [Scan design](../standards/scan-design.md), [requests to the decision model](../standards/decision-model-requests.md) |
| Analyzers: which exist, when and how to change or add one | [Analyzer table](../architecture/analysis-packs.md#current-implementation-status), [analyzer standard](../standards/analyzers.md) |
| Product analysis rules | [Analysis rules index](../../docs/scan/analysis/README.md) |
| Symfony analysis | [User guide](../../docs/scan/symfony-support.md), [implementation contract](../specifications/scan/php-symfony-support.md), [application-security lane](../specifications/scan/symfony-more-analyzers.md), [configuration design](../architecture/configuration-analysis.md), [evaluation results](../evaluation/symfony-results.md) |
| User workflow and module guides | [User docs index](../../docs/README.md) · [Dependency Audit](../../docs/audit/README.md) · [Remediation Framework](../../docs/agent/README.md) · [Remediation rules](../../docs/remediation/README.md) · [Code Scan](../../docs/scan/README.md) · [Recurring maintenance](../../docs/README.md#recurring-security-maintenance) |
| Contracts, standards, and process | [Contract selection](../standards/spec-hygiene.md#where-the-contract-lives), [dated history](../specifications/index.md), [standards index](../standards/index.yaml), [agent execution](../standards/agent-execution.md), [methodology](zazz-methodology.md#section-guide) |
| Learnings from research and experiments | [Learnings index](../learnings/README.md), by topic; start with a topic's `README.md` |
| Go language-server tooling for agents | [gopls setup](gopls-setup.md) |
| Per-tool session and worktree settings for coding agents | [Agent tool integrations](agent-tool-integrations.md) |
| Sample handling and raw output | [Run artifacts](../standards/run-artifacts.md) |
| Sample pins and published reports | [Sample catalog](../project/vulnerable-sample-apps.md#applications), [published samples](../../docs/samples/README.md), [reference policy](../../docs/samples/reference-policy.md) |
