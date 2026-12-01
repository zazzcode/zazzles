# Documentation improvement

Improve the README, the user documentation in `docs/`, the module landing pages and the
architecture design documents so that a new reader can see what Zazzles does, try it, and find
the right depth of detail without reading the same material twice. Work happens in the
`docs-updates` worktree, one commit per phase, and ships as one draft PR against `stage`.

## Principles

- **Zazzles is a modular system of four modules.** Code Scan, Dependency Audit, Remediation Skills
  and Endpoint Probe are presented as peers that work alone or together, in any order. Code Scan,
  Dependency Audit and Endpoint Probe produce findings. Remediation Skills are skills, playbooks,
  guides and agent definitions that the user's own coding agent follows; they are not a separate
  agent and run no model of their own. They work with findings from any source: those modules, other scanners' SARIF files or a
  SAST tool's API. Entry pages MUST NOT present Zazzles as Code Scan alone or describe other sources
  as a later input (owner, 2026-12-01).
- **Module names carry no "Zazzles" prefix.** Zazzles is the project; the modules are Code Scan,
  Dependency Audit, Remediation Skills and Endpoint Probe. "Zazzles Agent" and "Fix" appear only as
  former names (owner, 2026-12-01).
- **Remediation fixes everything.** Remediation Skills fix every finding, upgrading every vulnerable
  dependency rather than assessing reachability. Splitting the work into pull requests, for example
  one per CVE severity level, is the user's choice, not a fixed rule (owner, 2026-12-01).
- **Status words.** User-facing pages call Remediation Skills and Endpoint Probe "in work", without
  a delivery order (owner, 2026-12-01).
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

A system-level opening, a module nav bar, a table and diagram showing how the four modules fit
together, and the points that set Zazzles apart across modules. Each module then has its own
section: Code Scan with its SAST contrast, decision-model explanation, coverage, quick start and
comparison; Dependency Audit with what it adds to the ecosystem audit tools; and fuller planned
sections for Remediation Skills and Endpoint Probe. The rename from Zazzles Agent, the any-source
input and the fix-everything approach are reflected in the module landing pages, the user pages, the
docs index, the project overview, the implementation plan and the architecture documents.

### Phase 2: Entry points and topic ownership

- Rewrite [docs/README.md](../../docs/README.md) as a reader landing page organized by goal: try a
  tool, read a report, look up coverage, understand the approach, contribute. Remove the guide
  tables it duplicates from the module indexes.
- Make the module landing pages ([scan](../../scan/README.md), [audit](../../audit/README.md),
  [agent](../../agent/README.md), [probe](../../probe/README.md)) short code-directory pages: what
  the directory contains, the package map link and the user-docs link. Product prose moves to or
  already lives in `docs/<module>/README.md`.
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
- Phase 3's technical-approach alignment and phase 5's architecture overview delivered in the
  following commit.
- Remaining: the architecture topic documents' openings (phase 5, second bullet) and the
  duplicated build commands in the language support pages, which should link to getting-started.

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
