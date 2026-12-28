# Decide and verify stack boundaries

## Stacked mode — additional concerns

### When stacked is the right choice

Use stacked branches when dependent PRs make the work easier to review or sequence than
one combined branch. Good reasons include:

1. A single logical change has meaningful internal review boundaries.
2. A lower-layer contract needs to land or be reviewed before upper-layer behavior.
3. Several deliverables are tightly related but easier for a human to comprehend as a
   stack of focused PRs.

**Stacked is NOT the answer when:**

- You have multiple specifications but one PR should review the milestone as a whole.
  Use a milestone branch instead.
- You have multiple independent specifications that can be reviewed separately without a stack.
  Use sibling branches/PRs instead.
- You want parallelism in review. Multiple regular PRs from sibling worktrees give the
  same parallelism without the stack-rebase overhead.

Stacked review must be approved in the specification before implementation starts. Do
not convert an oversized or drifting implementation into a stack during PR cleanup
without revising the specification and getting Deliverable Owner sign-off.

### Stack reviewability

Do not enforce a universal branch-count or changed-file limit. Instead, make each PR in
the stack comprehensible on its own terms: clear dependency, focused purpose, concrete
acceptance criteria, and a PR body that explains what the human reviewer should evaluate.
If the stack shape makes the review harder to understand during specification review,
split, flatten, or convert it to sibling branches or a milestone branch before
implementation starts.

### How stacked work runs (single lane, with upstack propagation)

Stack branches run in **one worktree lane**. The lower-branch contract in the
specification is the upper branch's load-bearing assumption.

- **Review order.** Complete the lower review before building its dependent
  branch. Merge in order through human review.
- **Updates.** Follow the [branch update rule](../stacked-branch-workflow.md#branch-updates)
  when a parent changes or lands. Preserve published history.
- **Ownership.** Verify the branch and staged paths, including mixed hunks,
  before committing. Propagate contract amendments in order.

A concrete contract keeps rework contained. The specification's job is to describe the
lower-to-upper contract well enough that these incidents stay rare.

### Calibration check before presenting (stacked)

For stacked specifications, self-check before showing a draft:

- **Seam** — locked symbols are concrete (type names, field counts, return-code
  mapping), not vague.
- **Per-branch ACs** — each branch has its own acceptance criteria.
- **Scope verification** — `git diff` recipes have actual paths, not templated placeholders.
- **Decisions** — each answers "why this over the alternative."

If any fall short, refine before presenting.
