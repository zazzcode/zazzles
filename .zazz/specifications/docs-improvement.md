# Documentation improvement

**Historical contract.** This completed delivery organized user guides, module landing pages
and architecture references. The [December 1, 2026 contract](https://github.com/zazzcode/zazzles/blob/2ba73d57e83a9c5c2a4820d440b7c0de72e29757/.zazz/specifications/docs-improvement.md)
records the original scope and status wording. See the [current module overview](../../README.md#modules).

Improve the README, the user documentation in `docs/`, the module landing pages and the
architecture design documents so that a new reader can see what Zazzles does, try it, and find
the right depth of detail without reading the same material twice. Work happens in the
`docs-updates` worktree, one commit per phase, and ships as one draft PR against `stage`.

## Principles

- **Introduce the whole toolkit.** Present each tool's role, evidence and relationship to
  the coding agent's review workflow. Explain how tools can run independently or together.
- **Use consistent names.** The delivery standardized the project and module names used in
  the landing pages. “Zazzles Agent” and “Fix” were earlier names for the remediation work.
- **Explain the remediation scope.** The original guidance emphasized upgrading affected
  dependencies and letting the user choose reviewable pull-request groups. The
  [current framework guide](../../docs/agent/README.md) defines its supported evidence and workflow.
- **Label capability status.** Use the [current implementation plan](../project/implementation-plan.md)
  for available and planned capabilities.
- **One owner per topic.** Each fact lives in one document. Others link to it with one sentence of
  context. The [documentation map](../docs/zazzles-agent-orientation.md#documentation-map) and
  [contributor documentation ownership](../../docs/contributing.md#documentation-ownership) name
  the owners and are updated when ownership moves.
- **Lead with the reader's task.** User guides open with what to do and what you get. Engine
  internals, wire formats and compatibility notes go to the end of a page or to `.zazz/`.
- **Plain language first, precision second.** A page's opening paragraph is readable without the
  project's internal vocabulary. Exact terms follow and link to the glossary.
- **Claims match evidence.** Numbers and coverage statements cite the comparison page, an
  evaluation record or the code. Status words (available, planned) match the implementation plan.
- **Keep links working.** Renamed headings keep their old anchor with an explicit `<a id>`.

## Phases

### Phase 1: README

The README gained a project opening, navigation, a module overview diagram and steps for
reading results. Sections explained Code Scan's decision model, coverage, setup and
comparisons, and the evidence Dependency Audit adds to package-manager results. The
documentation also reflected the remediation naming and module scope at the time.

### Phase 2: Entry points and topic ownership

- Rewrite [docs/README.md](../../docs/README.md) as a reader landing page organized by goal: try a
  tool, read a report, look up coverage, understand the approach, contribute. Remove the guide
  tables it duplicates from the module indexes.
- Keep module landing pages short, with a summary, package-map link and link to user
  documentation. The planned modules of the original delivery also had landing pages.
  Product prose belongs in `docs/<module>/README.md`.
- Settle setup ownership: [getting-started](../../docs/scan/getting-started.md) owns build and
  environment loading, [decision-models](../../docs/scan/decision-models.md) owns providers and
  credentials, and the README quick start keeps only the minimal commands with links.

### Phase 3: Code Scan user guides

- [running-scans.md](../../docs/scan/running-scans.md) (410 lines): lead with running a judged scan,
  scope, output, speed and rate controls. Move route-graph internals, bounded Apollo and gRPC
  analysis and naming compatibility into a reference section at the end or into a new
  `docs/scan/entry-analysis.md` reference page.
- [interpreting-results.md](../../docs/scan/interpreting-results.md): open with a walkthrough of one
  report record (outcome, evidence, controls, what to do). Move wire versions, historical judgments
  and completion compatibility to a reference section at the end.
- [decision-models.md](../../docs/scan/decision-models.md): plain-language title and opening,
  providers and setup first, then reliability, rate controls, request size and replay.
- [glossary.md](../../docs/scan/glossary.md): add decision model, candidate, claim, blocker, Review,
  Protected, model-resolved and evidence validation, each linking to its owning section.
- [technical-approach.md](../../docs/technical-approach.md): align its SAST discussion with the README
  table, tighten the opening and fix stale module wording.

### Phase 4: Dependency Audit guides

- [docs/audit/README.md](../../docs/audit/README.md): confirm the npm, pnpm, Python and PHP paths read
  in the same order as the README.
- [rules.md](../../docs/audit/rules.md) (813 lines): add a short summary table at the top linking each
  rule; keep the What / Recommend / Why body as reference.

### Phase 5: Architecture design documents

- [Architecture README](../architecture/README.md) (634 lines): add a one-page overview at the top
  with a Mermaid pipeline diagram (entry discovery, source index, flow tracing, evidence bundle,
  decision model, evidence validation, reports). Move dated "engine direction" banners into the
  owning section or an evaluation record. Correct stale statuses, for example the SSRF analyzer
  described as future. Keep numbered section anchors stable.
- Check each topic document's opening states what it owns and its status, and link back to the
  overview.

### Phase 6: Standards cleanup

- [docs-hygiene.md](../standards/docs-hygiene.md): replace `docs/standards/` paths with
  `.zazz/standards/` and drop references to files that do not exist in this repository. Keep the
  rules themselves unchanged.

## Progress

- Phase 1 delivered in `f87a9ea` and `ace51ae`.
- Phase 2 delivered in `e7869e0`.
- Phases 3, 4 and 6 and the consistency-sweep corrections delivered in `0f973ae`.
- Phase 3's technical-approach alignment and phase 5's architecture overview delivered in `d75a92d`.
- Architecture topic-document openings (phase 5, second bullet) and the language support pages'
  build links to getting-started delivered in the following commit. All phases are complete.

## Out of scope

Product code, CLI behavior, sample report regeneration and paid model runs. Specifications,
evaluation records and learnings keep their historical wording. Proofreading pages not named
above beyond fixing broken links or stale status words.

## Acceptance evidence

- Every changed Markdown file passes `go run ./tools/mdlint -base "$(git merge-base stage HEAD)"`.
- A relative-link and anchor check over `README.md`, the module landing pages, `docs/` (excluding
  sample report folders), `.zazz/architecture/` and `.zazz/docs/` reports no broken targets.
- Each moved section keeps an explicit anchor for its old heading, verified by the link check.
- Every number or coverage claim added or changed cites its source page, and status words match the
  [implementation plan](../project/implementation-plan.md).
- The owner reviews the README and `docs/README.md` rendered on GitHub before the PR leaves draft.
