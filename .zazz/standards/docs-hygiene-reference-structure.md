---
last_updated_at: 2026-12-27
---

# Docs hygiene reference structure

This standard governs exclusions, citations, section ordering, and worked structure for standards and agent guides.

## What standards docs do not contain

Standards documents are reference material, not essays and not checklists. The following do not appear:

- Severity gradings on individual items (`MUST` / `SHOULD` / `MAY` annotations as item-level metadata). RFC-2119
  keywords appear inside the prose of a rule, not as a per-item header. Use the [voice rules](docs-hygiene.md#voice) for
  the force of each directive.
- Tags grading rules (`[boulder]` / `[pebble]` / `[sand]` / `[std-pattern]`). Those tags belong to PR-review
  communication. A process standard can define their use in reviews.
- Reviewer-checklist sections with bracketed items inside the standard. The standard states the rule; the reviewer
  applies it.
- "Rationale" as a separate per-item header. Rationale, when needed, is one sentence woven into the prose.
- [Numbered test cases](docs-hygiene.md#test-case-lists-in-guides) or
  [transient identifiers](docs-hygiene.md#working-doc-identifiers-do-not-appear-in-committed-files).
- Tool names and workflow jargon unrelated to the rule. Keep portable rules independent
  of the local workflow. Where a project rule governs a particular skill or process,
  identify it precisely, as in [Zazz framework skill validation](zazz-framework-skill-authoring.md#validation).
- Padding. Sentences that restate the section heading, preface the next sentence, or repeat a point made earlier are
  cut.

## Citations

Every convention in a standards doc should be traceable to durable evidence: a sibling standard, a repo-relative source
example, a public issue or PR, or a short provenance note such as "review precedent" when the originating discussion is
not public. Public baseline standards MUST NOT require readers to open restricted PRs, restricted repos, local
worktrees, or machine-specific paths to understand the rule.

Prefer relative Markdown links to durable documents. Source paths in examples MUST be
repository-relative. External links MUST be public. Attach the source at the end of the
sentence or paragraph, or name it in the sentence. Group sources together when several
support one decision.

### Desired ✅

The [test protection rule](testing.md#protect-existing-tests-during-a-repair) explains
when a repair needs a separate decision about an existing test.

### Not desired ❌

```text
HTTP routes return 422 for validation, not 400 (because a reviewer said so).
# No traceable source, docs-hygiene-reference-structure.md at a292a47c1, Citations
```

## Section ordering

Sections in a standards doc are grouped by sub-topic, not by severity or by source PR. Within a topic, place the
broader conventions (voice, structure, examples) before narrower conventions (specific tools, specific identifiers).
End with what the document does not contain — readers who reach the bottom have absorbed the positive shape of the
standard and can hold the exclusions against it.

A standard does not need a section per source PR. A single section may consolidate three PR comments that all converge
on the same convention; a single PR comment may motivate two sections if it touched two distinct sub-topics. Group by
what the reader needs to look up, not by where the rule came from. Use [YAML front matter](markdown-structure.md#yaml-front-matter)
for document metadata and citations for the source of a rule. Local findings can help an author
trace a decision. Keep the evidence a reviewer needs in the tracked text or a linked decision.

## Worked example: a well-formed section

Use the [example sourcing rule](docs-hygiene.md#sourcing-real-not-desired-examples).
Here is a section about writing a guide. The table and query are illustrative.

#### References to database tables

An author MUST give the exact columns and common lookup values when directing an agent to
read a table ([database references](docs-hygiene.md#references-to-database-tables)).

##### Desired ✅

Use the `sqlserver` MCP server to run the following query. A uniqueness violation
with error number 2627 or 2601 maps to `gcDuplicateData`.

```sql
SELECT ErrorID, ErrorCode, ErrorMessage FROM dbo.Error
```

##### Not desired ❌

```text
Look up the error in the Error table.
# Missing columns and values, docs-hygiene.md at a292a47c1, References to database tables
```
