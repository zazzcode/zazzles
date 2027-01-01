---
last_updated_at: 2026-12-31
---

# Docs hygiene

## Overview

The [voice](#voice), example and tool conventions here apply to internal standards and
agent guides. Use the [reference structure](docs-hygiene-reference-structure.md) when shaping
a standard. For topic boundaries, YAML front matter, navigation and length rules, use
[Markdown structure](markdown-structure.md). For user guides, READMEs and shipped guidance,
apply the linking, cleanup and working-document rules below. Write plainly for the reader.

A durable engineering or process rule MUST have one home in the [standards catalog](README.md#types).
Keep its scope, exceptions and source together. A guide can explain a task, a skill can carry
out a procedure, and either can link to the rule. When moving guidance, check inbound links,
update task routes and preserve any still-used entry points. Product analysis guidance belongs
in the [analysis guides](../../docs/scan/analysis/README.md).

### How agents consume these docs

Agents use [path and activity matches](contextual-split.md) to find the relevant standards.
Make the scope clear at the start. There is no implicit include order or shared prelude.
The prose states the requirements. The examples show how to apply them.

### How humans consume these docs

Edit the owning document in place. Use short, descriptive headings. A reviewer should be able to find a rule, see a concrete
example and follow the [citation](docs-hygiene-reference-structure.md#citations) to the decision.
Remove obsolete advice or record its outcome as Implemented, Done, Rejected or Deferred.
Include paths, commands, revisions and results where they let a reader verify the claim.

## Voice

Write requirements in active, direct language. Use uppercase requirement words in the
sentence. `MUST` and `MUST NOT` mark obligations and prohibitions. `SHOULD` and
`SHOULD NOT` give the expected practice. `MAY` grants a choice. State the condition for
an exception. Use `ONLY USE` for an exclusive choice. Avoid hedges such as “we try to”
or “usually” in a requirement (review precedent).

A quote of the owner stands in correct spelling and grammar, with the same meaning (owner, 2026-12-31). Typing mistakes
from a chat MUST NOT be copied into a tracked file, a pull request or a comment.

### Desired ✅

> A reference to another project document MUST use a relative Markdown link.

See [cross-document linking](#cross-document-linking).

### Not desired ❌

```text
We will normally use ALTER TABLE … ADD CONSTRAINT … UNIQUE to enforce column uniqueness.
# Hedged requirement, docs-hygiene.md at a292a47c1, Voice (formatting shortened)
```

## Paired Desired and Not-desired examples

Include a **Desired ✅** example for each directive. Pair it with a real **Not desired ❌**
example when one exists. Several related rules can share an example that shows them together.

### Sourcing real Not-desired examples

Use the rejected form from the public review that established the rule, then pre-fix repository
history, then existing integration code the rule rejects, in that order. Attach the source as a
trailing comment inside the example so it travels with the excerpt. Use visible text compatible
with the [Markdown checks](../../docs/markdown-linting.md#html-comments-and-generated-lists).
When no real counterexample exists, omit it. Authors MUST NOT manufacture one by inverting the rule.
See the [worked example](docs-hygiene-reference-structure.md#worked-example-a-well-formed-section).

## References to MCP servers and their tools

Agent guides name MCP servers and their tools explicitly, using backticks. Write "the `sqlserver` MCP server" and "the
`ping` tool exposed by the `sqlserver` MCP server" — not "the MCP server" or "the SQL Server tool." When a guide
directs the agent to perform a connectivity or capability check, name the specific tool and state the fallback behavior
so the agent knows what to invoke and what to do when the tool is unavailable
(review precedent).

### Desired ✅

```markdown
Use the `ping` tool exposed by the `sqlserver` MCP server to determine
if you have access. If you do not have access, stop and request it as
input for the table(s) being modified.
```

### Not desired ❌

```markdown
Use the MCP server to verify access.
# "the MCP server" is ambiguous when multiple MCP servers are configured; "verify access" gives no concrete tool name (review precedent)
```

## References to database tables

When an agent guide directs the agent to consult a database table for context, include a copy-pasteable `SELECT` query
that names exact columns. Where the same lookup commonly resolves to a small set of values (e.g., specific error codes
mapped to specific situations), name those values inline. A prose direction like "look up the error in the Error table"
forces the agent to guess column names and query shape, and increases the chance the agent picks a less-appropriate
value that happens to match a substring (review precedent).

### Desired ✅

````markdown
Look up the error code in `dbo.Error` via the `sqlserver` MCP server:

```sql
select ErrorID, ErrorCode, ErrorMessage from dbo.Error
```

Common situations:

- Unique Index violations: SQLServer error_number 2627, 2601 → `gcDuplicateData`
- Foreign Key violations: SQLServer error_number 547 → `gcNoParentRecord`
````

### Not desired ❌

```markdown
Look up the error in the Error table.
# no column list, no query shape, no mapping from common SQLServer error numbers to the application error codes the agent should return (review precedent)
```

## Cross-document linking

Outside `CLAUDE.md`, documents MUST use relative Markdown links for other repository
documents. Only the `CLAUDE.md` runtime processes `@include`. Elsewhere it renders as literal
text and the reader misses the referenced document (review precedent).

### Desired ✅

```markdown
See [pr-process.md](./pr-process.md)
for the canonical patterns.
```

### Not desired ❌

```markdown
@include .zazz/standards/pr-process.md
# Outside CLAUDE.md the runtime never loads the content (review precedent)
```

## Cleanup discipline

Guides for migrations, schema changes, stored procedures and other work that invites
adjacent cleanup MUST explicitly put unrelated cleanup in a separate PR. Follow
[PR scope](pr-process.md#pr-scope--one-logical-change-per-pr) and remove
[temporary migration code](pr-process.md#no-transitional-cruft-on-merge) in the change that
makes it obsolete (review precedent).

### Desired ✅

```markdown
Any cleanup of <thing> MUST be done in a separate PR. Do not assume
cleanup should happen as part of this operation.
```

### Not desired ❌

```markdown
Clean up old <thing> when you're done.
# ambiguous wording — the agent will bundle cleanup with the feature change and the PR drifts past its intended scope (review precedent)
```

## Test case lists in guides

Numbered test-case lists (`1. Test X`, `2. Test Y`, `3. Test Z`) do not appear in standards or guide documents. Use
prose sections, descriptive headings, or unnumbered bullet points instead. Inserting a new scenario in the middle of a
numbered list forces renumbering every subsequent entry, which discourages additions and causes merge conflicts when
multiple contributors add scenarios at the same time
(review precedent).

### Desired ✅

```markdown
### Test cases

- Verifies that `gcNoParentRecord` is returned on a missing FK target.
- Verifies that `gcDuplicateData` is returned on a unique-index
  violation.
- Verifies that `gcOK` is returned on a clean insert.
```

### Not desired ❌

```markdown
### Test cases

1. Verifies that `gcNoParentRecord` is returned on a missing FK target.
2. Verifies that `gcDuplicateData` is returned on a unique-index
   violation.
3. Verifies that `gcOK` is returned on a clean insert.
# inserting a new scenario between 1 and 2 renumbers every subsequent entry and produces a noisy merge-conflict diff (review precedent)
```

## Working-doc identifiers do not appear in committed files

A reader of committed work MUST be able to resolve a reference without the author's scratch
files. Keep transient identifiers out of source, tests, docstrings, comments, Postman request
descriptions, standards and other durable text. The patterns below illustrate this rule.
Architecture and specification documents under `.zazz/architecture/` and `.zazz/specifications/`
may retain narrative identifiers. Ignored execution notes can use them freely (review precedent).

### Desired ✅

```python
def _validate_params(report_name, params):
    """Defensive gate for non-public callers; primary type validation
    runs upstream in the route handler."""
```

### Not desired ❌

```python
def _validate_params(report_name, params):
    """Defensive gate (INVARIANT 1). See SPEC AC-3."""
    # the (INVARIANT 1) and AC-3 anchors point at uncommitted execution
    # docs; after merge they read as orphaned tokens
```

Concrete patterns the rule excludes from committed paths outside `.zazz/architecture/` and `.zazz/specifications/`:

- `SPEC` followed by an identifier (`SPEC AC-3`, `SPEC INVARIANT-2`)
- `INVARIANT` followed by a number (`INVARIANT 1`, `(INVARIANT 4)`)
- `D-` followed by a digit (deliverable identifiers like `D-2`, `D-12`)
- `AC-` followed by a digit (acceptance-criterion identifiers like `AC-1`, `AC-7`)
- `OQ-` followed by a digit (open-question identifiers like `OQ-3`)
- `PR-finding` followed by an identifier

Sweep these from docstrings, inline comments, test class and method names, test docstrings, and Postman collection
request descriptions before committing.

## Related standards

- [pr-process.md](./pr-process.md) — one logical change per PR; cleanup-discipline cross-link.
- [Reference structure](docs-hygiene-reference-structure.md) owns citations, ordering and exclusions.
