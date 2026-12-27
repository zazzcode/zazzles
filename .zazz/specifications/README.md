# Specifications

[Browse the dated index](index.md) · [Choose an implementation contract](../standards/spec-hygiene.md#where-the-contract-lives) · [See the delivery cycle](../docs/zazz-methodology.md#specification-driven-delivery-cycle)

This directory holds the tracked specifications, initiative plans and supporting material
for work on Zazzles. The [roadmap](../project/implementation-plan.md) owns product direction
and delivery targets. The [history](index.md) shows when work was first recorded.

## Where to start

| Work | Entry point | Skill |
| --- | --- | --- |
| A bug or small enhancement with a sufficient issue | The issue itself | Use `spec-driven` when authorized to implement |
| A single deliverable needing more detail | `standalone/<slug>.md` | `spec-builder` |
| An initiative and its work bundle | `initiatives/<slug>/index.md` | `initiative-builder` |
| The initiative's sequence and combined checks | `initiatives/<slug>/implementation-plan.md` | `implementation-planner` |
| One deliverable in that plan | `initiatives/<slug>/<slice>.md` | `spec-builder` |

See the [layout](../standards/implementation-planning.md#where-to-put-the-work)
for an example with specifications, HTML mockups and sample data.

## Storage policy

Specifications are tracked in Git on the deliverable's branch and reviewed with the change.
For authorization, local working notes, run logs, QA findings and handoffs, follow
[agent execution](../standards/agent-execution.md). Keep raw results and private captures
in the locations defined by [run artifacts](../standards/run-artifacts.md).

## Folders by module

Existing [Audit](audit/README.md), [Remediation](agent/README.md), [Code Scan](scan/)
and repository-wide paths remain valid. New initiative indexes link to earlier plans
and contracts where they were written.

## Specification index

Use [the index](index.md) to open an initiative, a standalone specification or a specific
document within an initiative. Follow [catalog maintenance](../standards/spec-hygiene.md#maintaining-the-specification-index)
when adding or changing an entry. The [earlier module record](spec-index.md) preserves
delivery order, workflow history, PR numbers and planning notes.

## Wire bundle v7

[Wire bundle v7 and catalog synchronization](scan/wire-bundle-v7.md) is the original
protocol contract linked from earlier references to this section.
