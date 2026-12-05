# Agents and reviews

[Remediation Skills](README.md) · [Specifications](remediation-specs.md) · [Checkpoints](checkpoints.md)

| Role | Skill and responsibility |
| --- | --- |
| Committer | Owns scope, greenlight, changes to the specification, publication and merge |
| Lead | Uses `zazzles-dependency-remediation` and `zazzles-spec-builder` to plan, write specifications, coordinate agents and publish after approval |
| Spec reviewer | Uses `zazzles-spec-builder` review mode to check advisory IDs, the target, acceptance checks, scope and halt conditions |
| Implementer | Uses `zazzles-spec-driven`, the item's playbook and ecosystem file, and `zazzles-pr-builder` to implement, verify and prepare local commits and a draft body |
| PR reviewer | Uses `zazzles-pr-review` to check the draft or local branch against the target's standards, the greenlit specification and remediation evidence |

The Lead stays out of implementation. The implementer stays out of specification and PR review.
Reviewers write their own report and preserve the project files and specification. A Tier 1 batch
can use the Lead's checklist pass for spec review. PR review always goes to a separate agent.

## Start a separate session

The Lead saves a prompt per agent under `.zazzles/runs/<run-id>/items/<item-id>/prompts/`. A tool
with delegation can start a new agent from that prompt. Otherwise open a fresh session in the same
checkout and paste the prompt. It names the working directory, specification and other inputs,
allowed changes, and where to write the result. The Lead waits for that result before advancing.
For a reviewer without access to the checkout, supply the pinned inputs and save the reply at the
path named in the prompt. An implementer needs access to the checkout to leave its local commits.

## Read the review reports

`spec-review-<n>.md` records the checklist evidence and gaps before C3. The Lead addresses or explains
each finding. `review-<n>.md` records the pinned base and head, checks against repository standards
and the specification, and remediation findings such as unresolved advisories, unexpected lockfile
changes or weakened assertions. Reports classify findings as `blocking`, `should fix` or `note`.
Each review has at most two rounds before the committer decides how to handle remaining issues.

The implementer makes scoped corrections and reruns the affected checks. Contract changes return
to C4 through the Lead. At C6, review the findings, their dispositions and new evidence. Choose
whether to publish rework or a review comment on the existing draft.
