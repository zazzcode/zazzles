---
last_updated_at: 2026-12-27
---

# Spec hygiene

This standard covers the quality of a Zazzles implementation contract. Use
[docs hygiene](docs-hygiene.md) for writing and [reference structure](docs-hygiene-reference-structure.md)
for citations. Follow [Markdown structure](markdown-structure.md#proposals-specifications-and-implementation-plans)
for long specifications and their length exemption.

## Where the contract lives

Zazzles tracks specifications in [`.zazz/specifications/`](../specifications/README.md#storage-policy).
A branch can carry a contract before it lands. Record its entry in the
[specification index](../specifications/spec-index.md#maintaining-this-index).

A sufficiently detailed [bug report](bug-fixes.md#define-the-contract) or
[simple task](../docs/human-in-loop-pr-review-strategy.md#simple-bugs-and-tasks) can serve as
the tracked contract for narrow work. A run log is working history. Reviewers must be able
to verify the contract from a different checkout.

For a **work bundle**, link each specification to the relevant part of its
[implementation plan](implementation-planning.md#one-plan-per-outcome). Name the
slice and the [supporting material](implementation-planning.md#supporting-material)
that informs its acceptance checks. Keep shared decisions in the plan.

## Paths are repository-relative, never absolute

Use repository-relative paths in prose, required reading and prompts. Markdown links MUST
resolve from the containing file. Absolute machine paths and links into another checkout
MUST NOT appear. See [portable paths](run-artifacts.md#paths-in-tracked-pages).

### Desired ✅

```markdown
Select the applicable rules from [the index](../standards/index.yaml).
```

### Not desired ❌

```text
Open <absolute-checkout-path>/docs/standards/index.yaml
# Machine-specific path, spec-hygiene.md at a292a47c1, Paths
```

## Link to standards and prior specifications; do not inline them

Cite the owning section of a standard, earlier specification or implementation pattern by
relative link and section number where available. State only the constraint the deliverable
needs. A superseded contract provides history. Copying it forward can reinstate obsolete rules.

### Desired ✅

```markdown
Use [document length](markdown-structure.md#document-length)
when splitting the reference guide.
```

### Not desired ❌

```text
1.d Pathfinder pattern — INLINED (this SPEC stands alone)
The prior PR shipped the viewer + hook + state-machine + registry...
# Copied contract, spec-hygiene.md at a292a47c1, prior specifications
```

## Reference unmerged work by relative path, annotated

For an in-flight dependency, name its expected repository-relative path, say it is unmerged
and include the PR number. The reader can inspect the dependency even if the eventual link
does not yet resolve on the integration branch.

### Desired ✅

```text
The change depends on .zazz/standards/pr-slices.md (unmerged, PR <number>).
```

### Not desired ❌

```text
../sibling-worktree/docs/standards/
# Depends on another checkout, spec-hygiene.md at a292a47c1, unmerged work
```

## Acceptance criteria are testable from the criterion alone

Each acceptance criterion is detailed enough that a test can be written from it without re-asking the author, and each
names the test or command that verifies it. A criterion that restates the goal ("the page works") gives the implementer
nothing to write a test against and gives the reviewer nothing to check.

### Desired ✅

```markdown
The report URL keys off the api slug when the registry entry supplies one,
otherwise the page slug, and appends query extras after the three core
keys in insertion order. Verified by the slug-precedence and
extras-ordering cases in `tests/unit/api/v1/reports.test.ts`.
```

### Not desired ❌

```markdown
The report endpoint works correctly for both report modes.
# No observable result or verifying test (review precedent)
```

## Test strategy is high-signal and proportional

The test strategy proves the acceptance criteria and the realistic edge cases with the smallest meaningful set of tests —
not a coverage quota. Prefer table-driven matrices when several realistic cases share one behavior boundary; prefer one
integrated behavior test over several that only confirm a collaborator was called. When a case is intentionally omitted
because nearby coverage already proves it, the test strategy says so in one line, so the omission reads as a decision
rather than a gap.

### Desired ✅

```markdown
- One table-driven case per registry entry asserting menu href + enabled
  state, so a new report adds a row rather than a copied block.
- Extras-ordering asserted once against a two-key input; single-key
  ordering is implied and not separately re-tested.
```

### Not desired ❌

```markdown
- Test the by-month link renders.
- Test the YTD link renders.
- Test the by-month link is enabled.
- Test the YTD link is enabled.
# These cases share a single behavior and fit in a table (review precedent)
```

## Decisions carry a rationale; rejected alternatives only when weighed

Each decision states the choice and a one-line reason it was made. Record a rejected alternative only when a viable one
was actually weighed in the authoring dialog; do not invent strawmen to fill a template. A decision written as a
neutral description with no "because" is incomplete.

### Desired ✅

```markdown
**Decision.** Distinguish the two reports with a registry query extra on a
shared backend route, not two routes.
**Why.** The backend already exposes one route for both period modes;
splitting on the frontend would fork code with no contract benefit today.
**Rejected alternative.** Two frontend endpoints — lost because it
duplicates the fetch path for no observable difference.
```

### Not desired ❌

```markdown
**Decision.** Use a registry query extra to distinguish the reports.
# The reviewer cannot see why this option won (review precedent)
```

## Scope and exclusions are explicit

A specification names the files it changes (path + new/modified + reason), the directory its diff is allowed to touch,
and an explicit out-of-scope list. Speculative future work is either in scope or out of scope — never a "we might want
to" aside. A specification that plans more than one pull request MUST carry the slice table
[pr-slices.md](./pr-slices.md#plan-the-slices-before-implementation) defines, with each slice's branch,
base, estimated counted files, prerequisites and boundary checks. Status fields (Draft/Approved) and verbatim copies of standards text do not belong in the document; workflow
state lives in the tracker and standards are cited, not restated.

## Halt conditions and contract changes

Name the conditions that stop work and the decision or evidence needed to resume. If feedback
changes scope, behavior, acceptance, tests or review shape, pause the affected work. Obtain
the owner's decision, update the affected sections in place, append the change and its reason
to the contract history, and repeat any invalidated checks. Routine progress goes in the run log
([change protocol](../../.agents/skills/spec-driven/SKILL.md#change-protocol)).

### Desired ✅

A review changes the definition of success. The author records the owner's decision, revises
the acceptance criterion and repeats the check against the new expectation.

## What this standard does not contain

- A reviewer checklist. Per
  [reference exclusions](docs-hygiene-reference-structure.md#what-standards-docs-do-not-contain), a
  standard states the rule; the reviewer (or the review skill) applies it. The rules above are what a spec review
  checks.
- The full list of sections a specification must contain. That belongs to the spec-authoring workflow; this standard
  governs the quality and portability of whatever sections a specification carries.
- General markdown conventions — voice, examples, cross-linking, working-doc identifiers in code. Those live in
  [docs-hygiene.md](./docs-hygiene.md) and
  [docs-hygiene-reference-structure.md](./docs-hygiene-reference-structure.md).

## Related standards

- [docs-hygiene.md](./docs-hygiene.md) — voice, paired examples, relative-path cross-linking, cleanup discipline, and
  working-doc identifiers in committed code.
- [docs-hygiene-reference-structure.md](./docs-hygiene-reference-structure.md) — citation formats, section ordering,
  and standards-doc exclusions.
- [pr-process.md](./pr-process.md) — one logical change per PR; the scope discipline a specification's scope section
  encodes.
