# Stacked Branch Workflow (spec-builder)

Use this workflow only when the specification-time review decision is that the artifact
needs multiple dependent PRs.

Stacked work is implemented as **multiple branches inside one lane worktree** using
`gh-stack` or explicitly based draft PRs. Do not create stacked worktrees; that topology is too difficult to manage
after even two worktrees.

Do not use this workflow as PR-time cleanup for an oversized implementation. If coding
has already started and a stack now seems necessary, stop for Deliverable Owner sign-off, update the
affected specification sections in place, and record the change in the Implementation
And Review Change Log before continuing.

Agents may push stack branches and create/update PRs when instructed, but they never
merge directly to the repo's confirmed integration branch. Lower branches reach the
integration branch only after human PR review and the PR lands.

For command-level stack guidance, prefer the separate `gh-stack` skill when available.
If that skill is not available, use the summary in this file and ask the Deliverable Owner to
review command details before implementation.

Mental model:

- **One worktree** = one isolated agent lane; a gh-stack lane is the deliberate
  exception containing multiple dependent deliverables.
- **One stack inside that worktree** = one review branch and PR per dependent deliverable.
- **One branch** = one deliverable review unit, represented by commits, not by a remembered
  file list.
- The worktree has one working directory, one index, and one checked-out branch at a
  time. `gh stack bottom/top/up/down` are controlled branch checkouts inside the same
  directory.

See [stack criteria](references/stack.md) for the decision and calibration.

## Naming and location

- **Stacked specification**: `<DOCS_ROOT>/specifications/<slug>.md` unless the repo
  declares a more specific naming policy. The operating model determines whether
  `specifications/` is tracked, ignored, mirrored, or promoted elsewhere.
- **Lane worktree dir**: repo-conventional flat worktree name, usually matching the
  initiative slug where practical (for example, `my-feature`).
- **Stacked branch names**: recommended, not required: use the lane name plus dependency
  order (`my-feature-1`, `my-feature-2`, `my-feature-3`). Keep names flat; avoid `/` so
  they remain easy to associate with the lane worktree and tooling.
- **Run log**: follow the repo's declared storage policy; use sections per branch or per
  deliverable when useful.

No separate execution document is created. Branch-specific execution phases, ACs, halt conditions, and
implementation prompts live in the stacked specification and run log.

## Required specification contents beyond the standard quality bar

The `stacked-specification-template.md` enforces these. Fill the template; don't reinvent the
section list.

1. **Stacked-branch model section** — why branches are stacked, the branch update rule,
   single-lane topology, why separate PR review is needed, and which alternatives were
   rejected.
2. **End-to-end execution flow** — sequence diagram + slice-ownership diagram showing
   where the seam falls.
3. **Per-branch scope, decisions, ACs** — one section per branch. Each branch numbers
   its own ACs.
4. **No-drift AC for upper branches** — verifies the upper branch does not accidentally
   modify lower-branch-owned files.
5. **Integration & shared concerns** — locked public symbols crossing the seam, data
   shape, shared decimal/rounding rules, fixture ownership, case matrix.
6. **Cross-branch acceptance bar** — the stacked PRs together satisfy all per-branch
   ACs plus the seam/no-drift rule.

## Workflow

1. Confirm `<slug>` (kebab-case; used in lane worktree, branch names, specification, and run log).
2. Confirm that stacked review is actually needed. If one PR can review the milestone,
   use a milestone branch instead. If independent PRs can review the work, use sibling
   branches instead.
3. Resolve the specification path or external specification record.
4. Read this skill's bundled `references/spec-driven-development-methodology.md`.
5. Read the `gh-stack` skill if present; use its lane and command rules for stack setup examples.
6. Read a project-local prior stacked specification if the Deliverable Owner points to one for calibration.
7. If no `gh-stack` skill is available, continue with this workflow's summary and flag
   command-level stack guidance for Deliverable Owner review.
8. Read `<DOCS_ROOT>/standards/index.yaml` when available. Load only relevant
   standards.
9. Copy `stacked-specification-template.md` to the specification path or external record and fill placeholders
   interactively with the Deliverable Owner.
10. Iterate until the seam contract is concrete. Upper branches build on lower branches
   through the stack; vague seams create expensive upstack propagation.
11. Run the calibration check from [stack criteria](references/stack.md) before presenting.

## gh-stack rules to preserve in specifications

For the stack tool, include these non-interactive rules in the specification
and implementation prompts. Only publish when authorized.

- Always provide branch names to `gh stack init`, `gh stack add`, and
  `gh stack checkout`.
- Always use `gh stack view --json`; plain `gh stack view` opens an interactive TUI.
- Always use `gh stack submit --auto` when creating PRs. Current gh-stack creates drafts
  by default; older extensions may require `--draft`. Check `gh stack submit --help`.
- Name the verified remote when needed. Check the branches that submission
  will push and the bases it will update. Keep repository configuration intact
  unless a change is authorized.
- Verify the active branch, stage only its files and inspect the staged diff.
  Prefer separate `git add` and `git commit` steps.

Without stack tooling, specify one draft per layer with its immediate parent
as `--base` and the branch itself as `--head`. The bottom targets integration.
Before retrying an uncertain publication inspect remote branches and PRs.

## Branch updates

Finish review of the parent before starting the child. A changed parent
requires checking every dependent diff and rerunning affected checks.
Merge the parent into a published child in order. Only rebase unpublished
branches if permitted. Never force-push. Avoid stack-wide rebase or sync
when a published branch could change. Stop on unexpected divergence.

After a parent lands through human review, verify the new base of its direct
child and the remaining diff against the integration branch. Preserve the
immediate parent for higher layers. Recheck scope and ownership manually.
