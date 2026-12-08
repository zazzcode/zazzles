# Audit 13.09 — Decision-first HTML report and reduced summary

**Drafted:** 2026-12-07. **State:** draft for owner review. **Branch:** `audit-13-09-report`,
on `audit-13-08-vendored`, after Audit 12 has merged to `stage`. **Size:** medium.
**Evaluator change:** none.

## 0. Capability

The existing `report.html` opens on the decision: verdict, run conditions, the same
per-dependency action table as the digest, and what stays open grouped by controller.
`summary.md` becomes that first screen in Markdown, small enough for a pull-request comment and
free of HTML entities.

## 1. Required reading

- [Initiative plan and contract](README.md), sections 3, 4, 6 and 9.
- [Specification 03](03-per-dependency-digest.md) (records and Markdown renderer) and
  [08](08-vendored-copy-routes.md) (owner groups).
- [Audit 12](../12-npm-release-age-settings.md), its decision 2 and acceptance criterion AC3:
  release-age settings in the run overview before findings, in HTML and Markdown.
- [Audit 01 D-16](../01-node.md#d-16--any-repository-shape-reported-in-an-organized-way) for
  the report's overview and per-project sections.
- Code to trace: `audit/internal/report/report.html` (the embedded template),
  `html.go` (`summarize`, `WriteHTMLWithSource`), `recommendations.go` (the consolidated-plan
  view), `summary.go` (`WriteSummary`, `summarizeCandidates`, `summarizeAdvisories`, `markdown`),
  `advisories.go`, `report-sort.js`, `report_test.go`; `renderAt` in `audit/cli/output.go`;
  `projectCandidateView` in `audit/cli/recommendation_report.go`;
  `audit/internal/digest/markdown.go`.

**Evidence.** On NodeGoat, `report.html` is 3.15 MB and 13,487 lines; the remediation plan
starts at byte 2.72 MB, after 2.66 MB of advisory detail rendered once per library occurrence
(1.65 times repetition); the consolidated-plan section is 401 KB because each controller block
repeats the residual list; the first screen shows four counting units and no action.
`summary.md` is 347 KB, of which 297 KB is per-controller detail, 15.8 KB a list of bare CVE
IDs, and 90.7 KB numeric HTML entities produced by `markdown()`; it has no single residual
list and exceeds the 65,536-character limit of a pull-request comment.

## 2. Invariants

- One self-contained HTML file: no external request, font, script or style.
- The first screen is complete with scripts disabled.
- The report and the summary show the same rows, order, classes, targets and counts as
  `digest.md` for the same bundle, because all three render the records of 03.
- Every fact visible today remains reachable in the report, below the first screen, except
  advisory detail, which is reduced as "Report: advisory content" sets out and stays complete in
  `findings.json`.
- Text from package and advisory metadata is escaped by `html/template` in HTML and confined to
  code spans in Markdown.
- `audit report --out <bundle>` re-renders both files from a saved bundle offline.

## 3. Scope

| Path | New or modified | Reason |
| --- | --- | --- |
| `audit/internal/report/report.html` | Modified | New first screen; section index; advisory section rendered once per advisory; consolidated-plan section replaced |
| `audit/internal/report/html.go` | Modified | View model for the first screen from digest records |
| `audit/internal/report/decisions.go` | New | Builds the verdict, run-condition, action-table and residual views |
| `audit/internal/report/recommendations.go` | Modified | Per-controller detail kept as collapsed sections opened from an action row; residual list printed once |
| `audit/internal/report/advisories.go` | Modified | One block per advisory ID with the libraries it affects; library rows link by anchor |
| `audit/internal/report/summary.go` | Modified | Reduced content; `markdown()` removed in favour of the digest's code-span writer |
| `audit/internal/report/report-sort.js` | Modified | Filter inputs for the action table, beside the existing sort |
| `audit/cli/output.go`, `report.go` | Modified | Pass digest records to the renderers |
| `audit/internal/digest/markdown.go` | Modified | The release-age run condition reads the policy Audit 12 captured; layout unchanged |
| `audit/testdata/golden/*.report.html`, `*.summary.md`, `audit/testdata/enrich/*` | Modified | Regenerated goldens |
| `docs/audit/README.md`, `docs/audit/how-it-works.md` | Modified | How to read the report and the summary; the comment-size limit |

### Report: document order

1. **Header.** Target, revision, generation time, audit version.
2. **Verdict.** The affected-copy total with its scope split; planned, left and code-change-likely counts;
   the scope-by-band table. No other unit appears here.
3. **Run conditions.** The digest's conditions as a definition list. Audit 12's release-age
   block (declared, source, effective, per project when they differ) is rendered here, unchanged
   in content. A condition that limits trust (incomplete coverage, offline, sources skipped,
   usage scan incomplete, vendored contents not inspected, digest over cap) is marked.
4. **Actions.** One table per project with the digest's columns, in the digest's order. Each
   row's subject links to its detail section. The command is shown in the row's expandable
   detail together with usage locations, code-change pointers as links, alternatives, and the
   copies it clears and leaves.
5. **Left open.** The digest's `Left open` lines, in three blocks: lines of one dependency's
   `residual[]` (controller, reason, copies, worst band, route), shared-package groups (package,
   controllers, copies, route), then vendored owner groups (owner, controller, copies, route) and
   the unattributed group. Each left copy is listed once, inside its line's collapsed detail.
6. **Section index** to everything below: per-dependency detail, advisories, maintenance and
   runtime lifecycle, services and images, coverage and limits, other counting units, run
   provenance.
7. The existing sections, in that order.

Items 1 to 5 are the first screen. They are emitted before any advisory or library section and
must be complete within the first 60 KB of the file for a project of 30 dependency rows; the
stylesheet stays inline in `<head>` and counts toward that budget.

### Report: size rules

- No open list longer than 30 rows; longer lists render the first 30 and a collapsed remainder
  with its count.
- An advisory's detail is rendered once, under its primary ID, with the content the next
  section allows. A library row shows ID, band and title and links to it.
- Dependency paths are shown as the shortest path with a path count; the full list is in the
  collapsed detail, cut at 20 with a count.
- Per-controller blocks no longer repeat the residual list; they link to the group.
- The "other counting units" section holds records, advisories by band and tool severity,
  occurrences and the native tool count, each labelled with its definition.

### Report: advisory content

The advisory section exists for two things: to give a person the background on a vulnerability,
and to confirm the version needed to patch it. An advisory block shows only what serves those,
in this order:

1. Primary ID, aliases, title, severity band, the CVSS score with its source and version, and
   the known-exploited and EPSS markers when present.
2. Description, chosen by rule and never by a model call:
   - The advisory title is always shown whole. It is the one-line statement of the flaw.
   - Under it, text from the advisory database's stored description (`mechanism.text`); NVD's is
     used only when the advisory database has none, and is taken from the first CVE in alias
     order.
   - Preparation: a leading Markdown heading or label (`Impact`, `Summary`, `Overview`,
     `Description`, `Details`, with or without `#` marks or a colon) is dropped; reading stops at
     the next heading; Markdown emphasis and link marks are removed and link text kept. From
     NVD text, a first sentence of the form "<product> is a ..." that names no flaw is skipped.
   - Selection: leading sentences are added while the total stays at or under 300 characters,
     always ending at a sentence boundary. A sentence ends at `.`, `!` or `?` followed by a space
     and an upper-case letter, except when the mark follows a digit or a single letter (as in
     `e.g.` or `U.S.`). A first sentence longer than 300 characters is cut at a word boundary with
     an ellipsis.
   - Nothing is added when the prepared text is empty or only repeats the title.
   - A fixed version is never taken from this prose; item 4 uses the structured fields.
3. Weakness: each CWE ID linked to its definition page; and named affected functions, when
   present.
4. **Version to patch.** The affected range and the first fixed version, one line per source
   that states one (advisory database, NVD fixed release), and a confirmation line for each
   affected copy: the version the plan installs for the advisory's package, which is the
   dependency's `action.target` when the package is the dependency itself and otherwise the `to`
   of its package record in a set. The line states whether that version is at or above every
   stated fixed version. A copy left open shows `left open (<reason>)`; a copy cleared by a row
   that predicts no version for the package shows `cleared by <row ID>; version not predicted`.
   A disagreement between sources, or a version below a stated fixed version, is shown as a
   warning and is never collapsed.
5. The libraries the advisory affects, as links to their rows.
6. At most five links: the advisory database record, the NVD record for each CVE (at most two),
   then references typed as a fix, patch or release, in source order.
7. One line of source status (which sources answered) only when a source failed or was skipped.

Removed from the HTML: the full reference list, the per-source evidence blocks with their
repeated mechanism, symbol and CVSS tables, the NVD analysis status and per-CVE status lines when
every source answered, and CVSS vector strings. All of it stays in `findings.json`. Each block
ends with `audit query advisories --id <ID>`, which prints the advisory's summary fields
([05](05-audit-query.md)).

**Evidence for the description rule.** Sampled on 2026-12-08 from the saved start audits of
NodeGoat, vuln-nextjs and vulnerable-node: 286 distinct advisories.

| Measure | Advisory database text | NVD text |
| --- | ---: | ---: |
| Advisories with text | 278 | 255 |
| Median length, characters | 696 | 447 |
| Longer than 600 | 153 | 72 |
| Already cut at the stored 1,000-character bound | 106 | 22 |
| Starts with a heading or label such as `### Impact` | 143 | 2 |
| Contains Markdown marks | 208 | 6 |
| First sentence, median length | 171 | 81 |
| First sentence longer than 300 | 38 | 6 |

Every advisory has a title: median 62 characters, longest 154. Eight advisories have no
description from either source: all 8 advisories without advisory database text also had no NVD
text, so the NVD fallback is untested by the sample. A cut at 600 characters would end more than half of the advisory
database texts mid-thought and show the heading marks; the first sentence after a dropped
heading is the statement of the flaw in the sampled texts. NVD first sentences are short because
many are a product introduction, which is why NVD is the fallback and that sentence is skipped.
Stored text is already flattened to one line, so headings appear inline as `### Impact When ...`
and the preparation step matches them there.

### Report: filter

Three controls above the action table: scope, action class and a text box. With scripts
disabled the controls are hidden by a `noscript` style and the full table shows. The script
stays inline, adds no dependency and reads only `data-` attributes on the rows.

### `summary.md`

Content, in order:

1. Title and one line naming the target, revision and generation time.
2. The digest's `## Verdict` and `## Run conditions`, including Audit 12's release-age lines.
3. The threshold result when `--fail-on` was given: the threshold, whether it was reached, and
   the count of affected copies at or above it by scope.
4. The digest's order line and action table per project, without `### Commands and notes`.
5. The digest's `## Left open` table.
6. Coverage lines that exist today for projects that were not audited or are incomplete.
7. A closing line naming `digest.md`, `report.html` and `audit query`.

Removed from the summary: the per-advisory list, the EPSS and known-exploited list, the group
lines, the 41-step plan listing and every per-controller block. Hard cap 60,000 bytes: when the
content exceeds it, development rows collapse by the digest's overflow rules 1 and 2, then
development rows with commands collapse to a count; the closing line states what was omitted.

The summary writer calls the functions of `audit/internal/digest/markdown.go` for the shared
sections, so the two files cannot drift. `markdown()` and its entity escaping are deleted; no
`&#` sequence is written.

## 4. Out of scope

- A second report, a multi-file report, embedded JSON data rendered by script, charts.
- Changing `findings.json`, `remediation.json`, the digest or the records.
- A print stylesheet beyond keeping collapsed sections collapsed.
- Reading or changing release-age policy (Audit 12 owns it).

## 5. Decisions

1. **Server-rendered template, no embedded data.** The first screen must work with scripts off
   and golden tests compare HTML. Rejected: an embedded JSON block rendered by script, which
   would shrink the file further but fail both requirements.
2. **`summary.md` is reduced, not removed.** CI guides, the run-folder list and the audit
   specifications' "Running locally and in CI" section name it. Its new content is a strict
   subset of the digest plus the threshold result, which the digest does not carry.
3. **One rendering source.** Report, summary and digest all render 03's records.
4. **Audit 12 keeps its acceptance criterion.** This specification moves the block into the
   run-conditions section and must keep 12's test passing. Audit 12 also edits `summary.go`; the
   rebase onto `stage` before this branch starts will conflict with this rewrite of that file,
   which is expected: 12's captured policy is kept and its rendering is re-expressed here.

## 6. Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | In the HTML for the two-controller fixture and the synthetic large graph, the verdict, run conditions, action table and left-open groups appear in that order and before the first advisory or library section; the byte offset of the end of the left-open section is at most 60,000 for the 30-dependency graph. | `TestReportFirstScreenOrderAndBudget` in `audit/internal/report/report_test.go` |
| AC2 | The action table's rows, order, classes, targets, `Clears`, `Leaves` and `Open` equal the records' values for the same bundle; the verdict shows only the affected-copy unit. | `TestReportTableMatchesRecords` |
| AC3 | With the script element removed from the output, the first screen's text content is unchanged and the filter controls are hidden. | `TestReportFirstScreenWithoutScript` |
| AC4 | Each advisory's detail block appears exactly once in the document regardless of how many libraries it affects; each library row links to an existing anchor; each left copy appears in exactly one group's detail. | `TestReportRendersOnce` |
| AC5 | Audit 12's `TestReleaseAgeReportOverview` passes unchanged, and the release-age block is inside the run-conditions section in both formats. | `TestReleaseAgeReportOverview`, `TestReleaseAgeInsideRunConditions` |
| AC6 | No list in the rendered HTML has more than 30 visible rows outside a collapsed element; a 45-row fixture list shows 30 and a remainder labelled 15. | `TestReportListCap` |
| AC7 | `summary.md` contains the sections of section 3 in order, no `&#` sequence, every name, version, path and command in a code span, and none of the removed sections; its shared sections are byte-equal to the corresponding sections of `digest.md`. | `TestSummaryContentAndSharedSections` |
| AC8 | `summary.md` is at most 60,000 bytes for the synthetic large graph and for a 120-dependency graph, where the closing line states the omitted count; production rows are all present. | `TestSummaryCap` |
| AC9 | A package name, advisory title or repository value containing HTML, Markdown, a backtick or a newline is escaped in HTML and confined to a code span in Markdown. | `TestReportAndSummaryUntrustedText` (table) |
| AC10 | Size: `report.html` for the synthetic large graph (30 dependencies, 190 affected copies, 220 advisories with 1.65 occurrences each and 38 references each) is at most 1.2 MB. | `TestReportSizeBudget` |
| AC11 | `audit report --out <bundle>` regenerates both files offline and byte-identically to the run's own output. | Existing report replay tests, with updated goldens |
| AC12 | Saved bundles after replay (environment variable of 02): NodeGoat `report.html` at most 1.2 MB and `summary.md` at most 60,000 bytes; vuln-nextjs `summary.md` at most 12,000 bytes. Skipped by default because the bundles are not in the repository. | `TestSavedBundleReports`; measured values in the run log |
| AC13 | Advisory content: an advisory block holds the items of "Report: advisory content" in order and nothing else; the title is whole and the added description is at most 300 characters and ends at a sentence boundary as defined there (no split after `e.g.` or a version number), except a single longer sentence, which is cut at a word boundary with an ellipsis; each CWE ID links to its definition page; a description that repeats the title is not shown; a leading heading or label is dropped and reading stops at the next heading; Markdown marks do not appear; NVD text is used only when the advisory database has none, is taken from the first CVE in alias order, and its product-introduction sentence is skipped; at most five links appear and the advisory database and NVD records come first; a fixture advisory with 38 references and two NVD records renders no source-evidence block and no vector string; the version-to-patch lines name each source's fixed version and one confirmation line per affected copy; for an advisory on a transitive package, the confirmation uses the `to` of that package's set record, not the declared dependency's target, a copy left open shows `left open (<reason>)`, and a copy cleared by a row that predicts no version for the package shows `cleared by <row ID>; version not predicted`; a version below a stated fixed version, and two sources that disagree, each render the warning outside any collapsed element; each block ends with `audit query advisories --id <ID>`. | `TestReportAdvisoryContent` (table) |

## 7. Verification scenarios

1. A reviewer opens the report from a CI artifact and, without scrolling past the first screen,
   can say how many copies are affected, what will be done in which order, and which rows
   are likely to need code changes.
2. The summary is posted as a pull-request comment for a 190-copy project without truncation.
3. A reader copies a path and a command out of `summary.md` and pastes them into a shell
   unchanged.
4. A report with scripts blocked by policy still shows the full action table.

Checks are golden and structural tests over rendered output; no browser automation is required.
A manual look in a browser at both fixtures is recorded in the run log.

## 8. Backward compatibility and migration

- `report.html` and `summary.md` have no schema; their content changes. Nothing in
  `agent/assets/skills/` reads either file.
- CI users who grep the summary for the old advisory lines must read `findings.json` or use
  `audit query advisories`; `docs/audit/README.md` says so in its CI section.
- `--fail-on` behaviour and exit codes are unchanged; only where the result is printed in the
  summary changes.
- Old bundles re-render with the new layout; records are built in memory when
  `dependencies.jsonl` is absent.

## 9. What the implementer must not change

Any JSON output; the digest layout; `recommendationEvaluator`; Audit 12's captured policy and
its test; the facts shown in sections below the first screen other than the advisory section
(only their placement and de-duplication); the single-file property; anything under `agent/` or `scan/`.

## 10. Implementation rules, sequence and definition of done

Start with AC1 and AC2 on the two-controller fixture, then the residual groups, advisory
de-duplication, the list cap, the filter, and the summary last. Regenerate goldens in one
commit and explain the diff. Run `go test -count=1 ./audit/...`, `go vet ./audit/...`,
`CGO_ENABLED=0 go build ./audit/...` and the Markdown lint.

- [ ] AC1 to AC11 and AC13 pass; AC12 measured or reported as not run.
- [ ] `docs/audit/` pages updated in the same pull request.
- [ ] A browser check of both fixtures is recorded.

## 11. Open questions

| Question | Decision owner | Default |
| --- | --- | --- |
| If Audit 12 has not merged when this starts | Project owner | Wait; this branch does not implement 12's capture. Run conditions print `candidates[].release_age` as 03 does |

## 12. Implementation prompt

Rework the existing report template and the summary writer so both open with the verdict, run
conditions, the per-dependency action table and the residual groups rendered from the digest
records. Keep one self-contained file that works without scripts, render each advisory once,
and delete the entity escaper. Do not change any JSON output.

## 13. Implementation and review change log

- 2026-12-08: the description rule was set from a sample of 286 advisories in three saved
  audits; the figures are in "Report: advisory content".
- 2026-12-08, owner direction before implementation: the advisory section is reduced to
  background on the vulnerability and confirmation of the version to patch. Added "Report:
  advisory content" and AC13; narrowed the "every fact remains reachable" invariant; lowered the
  size budgets of AC10 and AC12 from 1.8 MB to 1.2 MB. The 1.2 MB figure is an estimate, not a
  measurement; the implementer confirms it on the synthetic graph and records the result.
- 2026-12-08, second review of those additions: R7 (definition of done covers AC13), R8 (the
  confirmation line uses the version the plan installs for the advisory's own package, per
  affected copy), R9 (each block ends with `audit query advisories --id <ID>`), R10 (CWE IDs
  linked, no CWE names) and R25 (sentence-end rule, NVD text from the first CVE in alias order,
  NVD fallback untested by the sample) applied.

No implementation changes recorded.
