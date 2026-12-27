---
last_updated_at: 2026-12-27
---

# Markdown structure

Use this standard to organize Markdown, explain its metadata or review its length.
The [writing standard](docs-hygiene.md) covers wording and links.

## YAML front matter

Front matter is a YAML block between two lines of `---` before the title. It lets readers
and tools find facts about this document without reading the body. Keep one block and
preserve existing fields. Add a block only when a field applies.

- On standards that use `last_updated_at`, update it when the guidance changes. Use
  `YYYY-MM-DD`. This is the date of the edit. It grants no approval.
- A guide or standard with an individual [length approval](#recording-an-exception)
  records it here. [The standards index](index.yaml) tells agents when to load a rule.
- Proposals, specifications and implementation plans need no YAML to claim their
  [exemption](#proposals-specifications-and-implementation-plans). Keep the decision,
  scope and rationale in the body. Specification state stays in the
  [specification index](../specifications/README.md#specification-index).
- `SKILL.md` has its own discovery metadata and validation rules. These document fields
  do not apply to skills.

## One topic per standard

**A standard MUST cover one topic that an agent can load independently** (owner, 2026-12-27).
Name the decision the reader needs to make. If two sections serve different tasks and each
can be used alone, separate them even when the page is short. Give each a descriptive name
and its own [path and activity routes](contextual-split.md#maintenance-rules). Select both
only when the task needs both.

Keep each rule, its exceptions and evidence together. Preserve working links and show the
reader when to follow a reference. Split guides by task.
A [work bundle](implementation-planning.md#one-plan-per-outcome)
can group several specifications. Give each deliverable a bounded contract. Avoid numbered
parts that require loading the whole set. An approved length exception never permits
combining unrelated topics.

### Desired ✅

A reviewer counting files in a draft reads [PR slices](pr-slices.md). A reviewer checking
who may merge reads [PR process](pr-process.md#draft-first-human-merge). Each page links
to the other for decisions outside its scope.

## Document length

### Proposals, specifications and implementation plans

Proposals, specifications and implementation plans, including the
[project roadmap](../project/implementation-plan.md) and plans for a work bundle,
are exempt by default from the length targets, split requirements and approval process below
(owner decision, 2026-12-27). They may grow without a `length_exception` or a separate
justification. The exemption covers the document type. A guide linked from a proposal
still follows the guide rules.

Organize each by topic under descriptive headings. Long proposals, specifications and
plans MUST include a linked table of contents near the top so a reader can load only
the relevant sections. Link to the major decisions, deliverables or milestones. Update
the links when headings change.

### Standards and guides

Aim for 300 lines and prefer fewer than 400. Look for a natural boundary as you approach
400. At 500, split by concern unless keeping a cohesive page together makes guidance
easier to find. Above 500, split or document why the page belongs together.

#### When approval is required

Compare the proposed document to the PR base. Count all lines, including blank lines
and front matter. For a new guide or standard above 600 lines, or any increase that leaves
an existing guide or standard above 600, the author MUST split it by concern or record
explicit human approval. Reviewers MUST block the change without one of those outcomes.
Corrections that keep a long page the same length or shorten it need no new approval
(owner decision, 2026-12-27).

#### Recording an exception

Put `length_exception` in the document's YAML front matter. Extend the existing block or
create one at the top. Record why the page should stay together, the human approver's
GitHub login, the approval date, a link to the explicit decision and the approved line
limit. Reviewers MUST verify that the decision covers this document, reason and limit.
A general PR approval alone is insufficient. Reuse a valid approval within its scope.
Renew it before exceeding its limit or changing the purpose of the exception.

##### Desired ✅

A guide growing from 600 to 601 lines needs a split or approval. A 650-line guide corrected
without growth needs no new approval. This example shows the record format. The placeholders
do not grant an exception.

```yaml
---
length_exception:
  reason: "Keep the command reference searchable on one page."
  approved_by: "github-login"
  approved_on: "YYYY-MM-DD"
  approval_url: "https://github.com/ORG/REPO/pull/NUMBER#issuecomment-ID"
  max_lines: 700
---
```
