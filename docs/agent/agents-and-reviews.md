# Agents and reviews

[Remediation Skills](README.md) · [Specifications](remediation-specs.md) · [Checkpoints](checkpoints.md)

## Review the signed workflow

In the [preview](how-it-works.md), the coding agent chooses strategy and the
controller enforces roles. Provision distinct actor keys. The Lead records the
plan. An independent reviewer checks the exact artifact. The operator records
required decisions. The executor records intent before applying a change and
the verifier checks the resulting tree. Preserve reviewer findings and fix
evidence against the revision reviewed.

Check `review_plan`, `review_design`, `review_test_spec` and `review_spec` in
status. On revision, address the finding and obtain a fresh review. If the
review limit is reached, escalate that item and continue independent work.
For a draft, check the packaged Git paths and the saved provider observation.
The local draft decision does not publish the PR.

## Default skill roles

| Role | Skill and responsibility |
| --- | --- |
| Committer | Owns scope, go-ahead (greenlight), changes to the specification, publication and merge |
| Lead | Uses `zazzles-dependency-remediation` and `zazzles-spec-builder` to plan, write specifications, coordinate agents and publish after approval |
| Investigator | Works out, on a disposable copy, which release of a package you declare removes a pinned, bundled or nested vulnerable copy. Writes a report of releases examined, rejected and not examined |
| Baseline implementer | Runs your install, build and tests on the unchanged lockfile before any change and saves the results and the frozen test harness |
| approved plan reviewer | Uses `zazzles-remediation-plan-review` to check the plan and return a ready or revise verdict. A fresh reviewer does each round |
| Spec reviewer | Uses `zazzles-spec-builder` review mode to check advisory IDs, the target, acceptance checks, scope and halt conditions |
| Implementer | Owns one phase end to end. Applies its phase document exactly, or a greenlit specification with `zazzles-spec-driven`, using the item's playbook and ecosystem file, and `zazzles-pr-builder` to implement, verify, prepare local commits and draft bodies, apply review fixes, rebase and repair CI |
| PR reviewer | Uses `zazzles-pr-review` to check the draft or local branch against the target's standards, the greenlit specification and remediation evidence |
| Closeout reviewer | Uses `zazzles-pr-review` to check the closeout report against the original findings, the first plan and your objective |

A run usually uses several agents. Agents that only read, such as investigators and reviewers,
can run at the same time. Agents that change files or install packages run one at a time in a
checkout, working through the items in sequence on one local integration branch. Browser and integration suites run one at a time, and concurrent installs are capped.
Agents report to the Lead in about 15 lines, so the Lead's context stays small.

## Which model does what

Planning and specification decide everything that follows, so run the Lead on the most capable
model you have, for example Claude Opus or Fable, or GPT Sol. Reviews also belong on a capable
model, ideally a different one from the model that wrote the work. Implementation of a greenlit
specification can usually go to a lower-cost model such as Claude Sonnet or Grok, because the
specification already names the commands, files, checks and stop conditions. Move an implementer
up a tier for migrations, application code changes, or an item it could not resolve. A lower-cost
implementer that meets something the specification does not cover stops and asks. The Lead
records which model each agent used and shows it to you: each agent is started with an explicit
model, its name begins with that model (for example `[opus] plan review r1`), and every report lists
each agent with its role and model, so you can override a choice early. If your tool cannot pick a
model per agent, start the sessions yourself with the models you prefer. Your instruction wins.

The Lead stays out of implementation. The implementer stays out of specification and PR review.
Reviewers write their own report and preserve the project files and specification. A Tier 1 batch
can use the Lead's checklist pass for spec review. A parent-led or migration specification, every
PR review and the closeout review always go to a separate agent.

## Start a separate session

The Lead saves a prompt per agent under `.zazzles/runs/<run-id>/items/<item-id>/prompts/`. A tool
with delegation can start a new agent from that prompt. Otherwise open a fresh session in the same
checkout and paste the prompt. It names the working directory, specification and other inputs,
allowed changes, and where to write the result. The Lead waits for that result before advancing.
For a reviewer without access to the checkout, supply the pinned inputs and save the reply at the
path named in the prompt. An implementer needs access to the checkout to leave its local commits.

## Read the review reports

`spec-review-<n>.md` records the checklist evidence and gaps before the implementation approval. The Lead addresses or explains
each finding. `review-<n>.md` records the pinned base and head, checks against repository standards
and the specification, and remediation findings such as unresolved advisories, unexpected lockfile
changes or weakened assertions. Reports classify findings as `blocking`, `should fix` or `note`.
Each review has at most two rounds before the committer decides how to handle remaining issues.
Findings come with exact replacement text. When a finding touches only the PR body, a separate
editor applies that wording, the Lead checks blocking items, and no second round is needed while
code, lockfile and evidence are unchanged.

The implementer makes scoped corrections and reruns the affected checks. Contract changes return
to Plan change through the Lead. Review follow-up, the Lead records the findings, their dispositions and new evidence for
your pull request review. Under your grant it pushes rework to the existing draft; it posts a
review comment only if you ask.
