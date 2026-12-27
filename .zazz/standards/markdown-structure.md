---
last_updated_at: 2026-12-27
---

# Markdown structure

Use this standard when creating or reorganizing Markdown guides, standards and specifications,
or reviewing their length. The [writing standard](docs-hygiene.md) covers wording and links.

## One topic per standard

**A standard MUST cover one topic that an agent can load independently** (owner, 2026-12-27).
Name the decision the reader needs to make. If two sections serve different tasks and each
can be used alone, separate them even when the page is short. Give each a descriptive name
and its own [path and activity routes](contextual-split.md#maintenance-rules). Select both
only when the task needs both.

Keep each rule, its exceptions and evidence together. Preserve working links and show the
reader when to follow a reference. Split guides by task and keep one deliverable per
specification directory. Avoid arbitrary numbered parts that require loading the whole set.
An approved length exception never permits combining unrelated topics.

### Desired ✅

A reviewer counting files in a draft reads [PR slices](pr-slices.md). A reviewer checking
who may merge reads [PR process](pr-process.md#draft-first-human-merge). Each page links
to the other for decisions outside its scope.

## Document length

Aim for 300 lines and prefer fewer than 400. Look for a natural boundary as you approach
400. At 500, split by concern unless keeping a cohesive page together makes guidance
easier to find. Above 500, split or document why the page belongs together.

### When approval is required

Compare the proposed document to the PR base. Count all lines, including blank lines
and front matter. For a new document above 600 lines, or any increase that leaves an
existing document above 600, the author MUST split it by concern or record explicit human
approval. Reviewers MUST block the change without one of those outcomes. Corrections that
keep an existing long page the same length or shorten it need no new approval
(owner decision, 2026-12-27).

### Recording an exception

Put `length_exception` in the document's YAML front matter. Extend the existing block or
create one at the top. Record why the page should stay together, the human approver's
GitHub login, the approval date, a link to the explicit decision and the approved line
limit. Reviewers MUST verify that the decision covers this document, reason and limit.
A general PR approval alone is insufficient. Reuse a valid approval within its scope.
Renew it before exceeding its limit or changing the purpose of the exception.

#### Desired ✅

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
