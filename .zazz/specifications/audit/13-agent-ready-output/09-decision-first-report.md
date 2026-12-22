# Audit 13.09 — Decision-first HTML report and reduced summary

**Drafted:** 2026-12-07; revised 2026-12-08 after the fourth review. **Branch:**
audit-13-09-report, on audit-12-release-age. **Depends on:** 03, 05, 08, Audit 12. **Size:**
medium. **Evaluator change:** none.

## 0. Capability

The existing `report.html` opens on the decision: verdict, run conditions, the same
per-dependency action table as the digest, and what stays open in one table.
`summary.md` becomes that first screen in Markdown, small enough for a pull-request comment and
free of HTML entities.

## 1. Required reading

- [Initiative plan and contract](README.md), sections 3, 4, 6 and 9.
- [Specification 03](03-per-dependency-digest.md) (records and Markdown renderer),
  [05](05-audit-query.md) (`audit query advisories --id`, which each advisory block names) and
  [08](08-vendored-copy-routes.md) (owner groups).
- [Audit 12](../12-npm-release-age-settings.md), its decision 2 and acceptance criterion AC3:
  the normalized policy `findings.json` `projects[].release_age_policy` (`declared`,
  `floor_minutes`, `effective`), rendered in HTML inside `data-section="run-conditions"` and in
  Markdown under the run-conditions heading, `not captured` when a bundle has no policy. Audit 12
  also owns the digest's release-age line.
- [Audit 01 D-16](../01-node.md#d-16--any-repository-shape-reported-in-an-organized-way) for
  the report's overview and per-project sections.
- Code to trace: `audit/internal/report/report.html` (the embedded template),
  `html.go` (`summarize`, `WriteHTMLWithSource`), `recommendations.go` (the consolidated-plan
  view), `summary.go` (`WriteSummary`, `summarizeCandidates`, `summarizeAdvisories`, `markdown`),
  `advisories.go`, `report-sort.js`, `report_test.go`; `renderAt` in `audit/cli/output.go`;
  `projectCandidateView` in `audit/cli/recommendation_report.go`;
  `audit/internal/digest/markdown.go` and `markdown_sections.go` (`leftLines`, `writeLeftOpen`);
  the in-memory build without trials in `audit/cli/report.go` (`digestInputWithoutTrials`) and
  `dispositions` in `audit/cli/query_bundle.go`, with `CopyState` in
  `audit/internal/digest/copystate.go`; `Build` in `audit/internal/testgraph/testgraph.go` and
  `largeGraphBundle` in `audit/cli/large_graph_test.go`.

**Evidence.** On NodeGoat, `report.html` is 3.15 MB and 13,487 lines; the remediation plan
starts at byte 2.73 MB, after 2.66 MB of advisory detail rendered once per library occurrence
(1.65 times repetition); the consolidated-plan section is 401 KB because each controller block
repeats the residual list; the first screen shows four counting units and no action.
`summary.md` is 347 KB, of which 297 KB is per-controller detail, 15.8 KB a list of bare CVE
IDs, and 90.7 KB numeric HTML entities produced by `markdown()`; it has no single residual
list and exceeds the 65,536-character limit of a pull-request comment.

## 2. Invariants

- One self-contained HTML file: no external request, font, script or style.
- The first screen is complete with scripts disabled.
- The report's first screen and the summary show the same rows, order, classes, targets and
  counts as `digest.md` for the same bundle, because all three render the stored records of 03.
  Per-copy lines (the confirmation lines of "Report: advisory content" item 4 and the left copies
  listed inside a `Left open` line's collapsed detail) come from the in-memory placement build
  without trials, as [05](05-audit-query.md) computes copy dispositions. When that build's
  `clears` differ from the stored records, the per-copy lines are replaced by the record's capped
  list and the text `audit query dep '<id>'`. The ID holds a member directory from the repository,
  so it is always in single quotes. An ID with a single quote, a backtick or an unprintable
  character gets no command; the line says so and names the replay that restores the per-copy lines.
  Every query command of the report names `--bundle`: one with an ID in the words after it, with
  the folder to use, and any other as `--bundle <this folder>`, as in `digest.md`.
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
| `audit/internal/report/decisions.go` | New | Builds the verdict, run-condition, action-table and `Left open` views; attaches per-copy lines from the in-memory placement, or the capped list when it disagrees with the stored records |
| `audit/internal/report/recommendations.go` | Modified | Per-controller detail kept as collapsed sections opened from an action row; residual list printed once |
| `audit/internal/report/advisories.go` | Modified | One block per advisory ID with the libraries it affects; library rows link by anchor |
| `audit/internal/report/summary.go` | Modified | Reduced content; `markdown()` removed in favour of the digest's code-span writer |
| `audit/internal/report/report-sort.js` | Modified | Filter inputs for the action table, beside the existing sort |
| `audit/cli/output.go`, `report.go` | Modified | Pass the stored digest records and the copy states of the in-memory build without trials to the renderers |
| `audit/internal/testgraph/testgraph.go` | Modified | `Build` extended with new parameters for advisory count (220), occurrence factor (1.65) and references per advisory (38); the existing callers keep the current shape |
| `audit/cli/large_graph_test.go` | Modified | A second shared bundle from the extended shape for AC10; the existing size-budget tests keep `testgraph.Build(30, 190, 700)` |
| `audit/cli/report_decisions_test.go` | New | First-screen, release-age placement, summary and saved-bundle report tests on the two-controller query fixture and the large graphs |
| `audit/internal/report/report_test.go` | Modified | List cap, untrusted text and advisory content tests |
| `audit/testdata/golden/*.report.html`, `*.summary.md`, `audit/testdata/enrich/*` | Modified | Regenerated goldens |
| `docs/audit/README.md`, `docs/audit/how-it-works.md` | Modified | How to read the report and the summary; the comment-size limit |

### Report: document order

1. **Header.** Target, revision, generation time, audit version.
2. **Verdict.** The affected-copy total with its scope split; planned, left and code-change-likely counts;
   the scope-by-band table; the digest's decision-set line. No other unit appears here.
3. **Run conditions.** The digest's conditions as a definition list, in the element marked
   `data-section="run-conditions"`. Audit 12's release-age block (declared, source, effective,
   per project when they differ) is rendered here, unchanged in content. A condition that limits trust (incomplete coverage, offline, sources skipped,
   usage scan incomplete, vendored contents not inspected, digest over cap) is marked.
4. **Actions.** One table per project with the digest's columns, in the digest's order. Each
   row's subject links to its detail section. The command is shown in the row's expandable
   detail together with usage locations, code-change pointers as links, alternatives, and the
   copies it clears and leaves.
5. **Left open.** The digest's `Left open` lines as one table, in the digest's order (scope,
   worst band, copies descending, ID), with the digest's columns and a kind column: dependency
   residual (a line of one dependency's `residual[]`), shared package, vendored owner or
   unattributed. Each left copy is listed once, inside its line's collapsed detail, from the
   in-memory placement of section 2; when the placement disagrees with the stored records, the
   detail holds the record's capped list and `audit query dep '<id>'`.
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
- Per-controller blocks no longer repeat the residual list; they link to their `Left open` lines.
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
   - Preparation, in this order. The listed labels are `Impact`, `Summary`, `Overview`,
     `Description` and `Details`.
     1. When the text starts with a `#` heading that is not a listed label, or with a bold
        field line (`**Name**:` or `**Name:**`), and a listed-label heading occurs later,
        reading starts after the first such listed-label heading; without one, reading starts
        at the heading's own text. Otherwise a leading listed label is dropped, with or without
        `#` marks, bold marks or a colon; a bare label without any mark is dropped only when an
        upper-case letter follows it, so prose such as "Details of …" is kept.
     2. Reading stops at the next heading or code fence.
     3. Markdown emphasis, link marks, inline code marks and HTML tags are removed; link text
        is kept. The template questions "What kind of vulnerability is it?" and "Who is
        impacted?" are dropped.
     4. From either source, a first sentence is skipped when another sentence follows, it names
        no flaw, and it has the form `<subject> is|provides|adds|turns|takes|matches|contains|
        determines ...`, where the subject is one to three words, may contain full stops
        (`Next.js`), and does not start with `When`, `If`, `This`, `It`, `There`, `The`, `A`,
        `An`, `In`, `On`, `With`, `Using`, `By`, `For` or `As`.
   - "Names a flaw" is decided by a closed word list held as data in the code and recorded
     here. A sentence names a flaw when it contains, ignoring case, any of these stems as a
     substring (`dos` only as a whole word; the apostrophe of `doesn't` matches any character):

     ```text
     vulnerab attack inject bypass denial dos redos overflow pollut travers expos leak
     execut arbitrar crash xss cross-site malicious exploit allow unauthor improper incorrect
     fail "does not" "did not" doesn't could insecure sensitive disclos spoof forg smuggl
     poison hang infinite out-of-bounds "out of bounds" memory craft unsafe flaw issue bug
     weak predictab collision backtrack exhaust untrusted escape sanitiz validat mishandl
     tamper hijack redirect ssrf csrf deserializ race panic loop incomplete missing lack
     "can be" "may be" "was found" susceptib affected "prior to" before "fixed in" patched
     ```

     A change to the list is a change to this specification.
   - Selection: leading sentences are added while the total stays at or under 400 characters,
     always ending at a sentence boundary. A sentence ends at `.`, `!` or `?` followed by a space
     and an upper-case letter, a backtick, a quote or an opening bracket, except when the mark
     follows a single letter (as in `e.g.` or `U.S.`) or a list number (one or two digits
     preceded by a space or the start of the text). A version number at the end of a sentence
     does end it. A final sentence that ends with a colon is dropped when another sentence
     precedes it. A first sentence longer than 400 characters is cut at a word boundary with an
     ellipsis.
   - Nothing is added when the prepared text is empty or only repeats the title.
   - A fixed version is never taken from this prose; item 4 uses the structured fields.
3. Weakness: each CWE ID linked to its definition page; and named affected functions, when
   present. No advisory in the three sampled bundles carries one (0 of 286 have a non-empty
   `affected_symbols`), so this line is tested on a fixture only.
4. **Version to patch.** The affected range and the first fixed version, one line per source
   that states one (advisory database, NVD fixed release), and a confirmation line for each
   affected copy, from the in-memory placement of section 2: the version the plan installs at
   that copy's location, which is the target of the move that clears that location (the
   dependency's `action.target` when the copy is the dependency itself). The line checks that
   version against every affected range the sources state for the package: inside one, the
   line names the range and is a warning; outside all of them, it says so and names the fixed
   version of the line the version is on (the highest range fix at or below it). With ranges
   `<1.0.1` and `>=2.0.0 <2.0.5`, a copy of `1.0.0` moved to `2.0.1` is a warning. Only when no
   source states a range is the version compared with the lowest stated fixed version above the
   installed one. A copy left open shows
   `left open (<reason>)`; a copy cleared by a row that predicts no version for the package
   shows `cleared by <row ID>; version not predicted`. When the placement disagrees with the
   stored records, the confirmation lines are replaced by the record's capped list and
   `audit query dep '<id>'`. A disagreement between sources, or a version below a stated fixed
   version, is shown as a warning and is never collapsed.
5. The libraries the advisory affects, as links to their rows.
6. At most five links: the advisory database record; the NVD record for each CVE (at most
   two); then references whose URL is a commit, a pull or merge request, a release tag, a
   compare view or a patch file, in that order of kind and in source order within a kind
   (advisory database references first, then NVD); then references typed or tagged as a fix,
   patch or release. Links are chosen by URL shape before reference type because the stored
   advisory database references carry no fix type (only `WEB`, `ADVISORY` and `PACKAGE`), and
   NVD `Patch` tags also sit on vendor bulletins: ordered by type alone, 134 of 286 sampled
   advisories lost every fix link and 63 of 255 filled slots went to bulletins; ordered by URL
   shape, none lost a fix link (sampling T5, 2026-12-08).
7. One line of source status (which sources answered) only when a source failed or was skipped.

Removed from the HTML: the full reference list, the per-source evidence blocks with their
repeated mechanism, symbol and CVSS tables, the NVD analysis status and per-CVE status lines when
every source answered, and CVSS vector strings. All of it stays in `findings.json`. Each block
ends with `audit query advisories --id <ID>`, which prints the advisory's summary fields
([05](05-audit-query.md)). The tool's report supplies the ID, and the readers do not check it for
shell characters. The command is printed only when the ID starts with a letter or digit and
otherwise holds only letters, digits and `: . _ -`; any other ID gets a line that says there is no
command and that the advisory's fields are in `findings.json`.

**Evidence for the description rule.** Sampled on 2026-12-08 from the saved start audits of
NodeGoat, vuln-nextjs and vulnerable-node: 286 distinct advisories.

| Measure | Advisory database text | NVD text |
| --- | ---: | ---: |
| Advisories with text | 283 | 260 |
| Median length, characters | 696 | 447 |
| Longer than 600 | 153 | 72 |
| Already cut at the stored 1,000-character bound | 106 | 22 |
| Starts with a heading or label such as `### Impact` | 143 | 2 |
| Contains Markdown marks | 208 | 6 |
| First sentence, median length | 171 | 81 |
| First sentence longer than 300 | 38 | 6 |

The first row takes the richest copy of each advisory across the three bundles; the other rows
were measured on the first sample. Every advisory has a title: median 62 characters, longest
154. Three advisories have no description from either source: all 3 advisories without
advisory database text also had no NVD text, so the NVD fallback is never exercised by the
sample. The product-introduction pattern of preparation step 4 was therefore tested on all 260
NVD texts as if each were the fallback: it skips 124 sentences, all of them introductions, and
misses 2 of 126 introductions. A cut at 600 characters would end more than half of the advisory
database texts mid-thought and show the heading marks; the first sentence after a dropped
heading is the statement of the flaw in the sampled texts. Stored text is already flattened to
one line, so headings appear inline as `### Impact When ...` and the preparation step matches
them there.

The rule was then applied to all 286 advisories (sampling T1, 2026-12-08). Hard defects (a
description that ends mid-thought, keeps a heading, label, code fence or template question, or
loses the statement of the flaw) fall from 34 under the earlier rule (bound 300, no handling of
inline code, fences, unlisted leading headings or advisory-database product sentences) to 8
under this one. Inline code marks, kept in 180 outputs before, no longer appear. Description
text grows from 58.8 KB to 74.9 KB over the 286 advisories; median length 270, p90 380. Of the
8 remaining, 2 are ellipsis cuts, 2 end at a `[local path]` scrub mark in the stored text, 1
starts with an unlisted heading, and 5 are background-only or narrative openings (2 overlap).

### Report: filter

Three controls above the action table: scope, action class and a text box. With scripts
disabled the controls are hidden by a `noscript` style and the full table shows. The script
stays inline, adds no dependency and reads only `data-` attributes on the rows.

### `summary.md`

Content, in order:

1. Title and one line naming the target, revision and generation time.
2. The digest's `## Verdict` and `## Run conditions`, including Audit 12's release-age lines.
3. The threshold result when `--fail-on` was given: the threshold; whether it was reached,
   which is the exit-code result of the advisory-severity comparison `--fail-on` makes; and, by
   scope, the count of affected copies whose band (`ordering.band`, else the tool severity) is
   at or above the threshold.
4. The digest's order line and action table per project, without `### Commands and notes`.
5. The digest's `## Left open` table.
6. Coverage lines that exist today for projects that were not audited or are incomplete.
7. A closing line naming `digest.md`, `report.html` and `audit query`.

Removed from the summary: the per-advisory list, the EPSS and known-exploited list, the group
lines, the 41-step plan listing and every per-controller block. Hard cap 60,000 bytes: when the
content exceeds it, development rows collapse by the digest's overflow rules 1 and 2, then
development rows with commands collapse to a count, then rows are cut from the end of the
digest's order, production rows last, then `Left open` lines from the end; the closing line
states how many rows or lines of which kind were omitted and that they are in `digest.md`.

The summary writer calls the functions of `audit/internal/digest/markdown.go` for the shared
sections, so the two files cannot drift. `markdown()` and its entity escaping are deleted; no
`&#` sequence is written.

## 4. Out of scope

- A second report, a multi-file report, embedded JSON data rendered by script, charts.
- Changing `findings.json`, `remediation.json`, the digest or the records.
- A print stylesheet beyond keeping collapsed sections collapsed.
- Reading or changing release-age policy, and the digest's release-age line (Audit 12 owns
  both).

## 5. Decisions

1. **Server-rendered template, no embedded data.** The first screen must work with scripts off
   and golden tests compare HTML. Rejected: an embedded JSON block rendered by script, which
   would shrink the file further but fail both requirements.
2. **`summary.md` is reduced, not removed.** CI guides, the run-folder list and the audit
   specifications' "Running locally and in CI" section name it. Its new content is sections of
   the digest plus two items the digest does not carry: the threshold result and the coverage
   lines for projects that were not audited or are incomplete.
3. **One rendering source.** Report, summary and digest all render 03's records.
4. **Audit 12 keeps its acceptance criterion.** This specification moves the block into the
   run-conditions section and must keep 12's test passing. This branch is cut from Audit 12's
   branch, so 12's captured policy and its test are already present; this specification moves
   the block's place in the document and keeps the section marker 12's test asserts.

## 6. Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | In the HTML for the two-controller query fixture (`queryTwoControllers` in `audit/cli/query_fixture_test.go`) and the synthetic large graph (`largeGraphBundle`, `testgraph.Build(30, 190, 700)`), the verdict, run conditions, action table and `Left open` table appear in that order and before the first advisory or library section; the byte offset of the end of the `Left open` section is at most `report.FirstScreenBudget(rows, lines, projects)` (11,000 bytes plus 1,400 for each action row, 1,400 for each `Left open` line, collapsed rows included, and 1,400 for each project beyond the first, in `audit/internal/report/budget.go`), and a first screen whose rows carry twice the per-row allowance in added detail (an advisory list, every location) is over that budget. | `TestReportFirstScreenOrderAndBudget` and `TestFirstScreenBudgetRejectsRowDetail` in `audit/cli/report_decisions_test.go`; CI |
| AC2 | On the two-controller query fixture (`queryTwoControllers` in `audit/cli/query_fixture_test.go`), the action table's rows, order, classes, targets, `Clears`, `Leaves` and `Open` equal the stored records' values for the same bundle; the verdict shows only the affected-copy unit and the digest's decision-set line. | `TestReportTableMatchesRecords` in `audit/cli/report_decisions_test.go`; CI |
| AC3 | On the two-controller query fixture (`queryTwoControllers` in `audit/cli/query_fixture_test.go`), a `noscript` style rule hides the filter controls, and no first-screen text is inside the script element: the first screen's text content is unchanged when the script element is removed from the output. | `TestReportFirstScreenWithoutScript` in `audit/cli/report_decisions_test.go`; CI |
| AC4 | On the two-controller query fixture (`queryTwoControllers` in `audit/cli/query_fixture_test.go`): each advisory's detail block appears exactly once in the document regardless of how many libraries it affects; each library row links to an existing anchor; the `Left open` table is one table with one row per digest `Left open` line, in the digest's order, each with its kind; each left copy of the in-memory placement appears in exactly one line's detail. With the stored records altered so that one row's `clears` differs from the in-memory build, the per-copy lines of that bundle are replaced by the record's capped list and `audit query dep <id>`. | `TestReportRendersOnce` in `audit/cli/report_decisions_test.go`; CI |
| AC5 | Audit 12's `TestReleaseAgeReportOverview` passes with its assertions unchanged (its golden inputs may be regenerated), and the release-age block is inside the run-conditions section in both formats: in HTML inside the element marked `data-section="run-conditions"`, which follows the verdict, and in Markdown under the run-conditions heading. | `TestReleaseAgeReportOverview` (Audit 12's, in `audit/internal/report`), `TestReleaseAgeInsideRunConditions` in `audit/cli/report_decisions_test.go`; CI |
| AC6 | No list in the rendered HTML has more than 30 visible rows outside a collapsed element; a 45-row fixture list shows 30 and a remainder labelled 15. | `TestReportListCap` in `audit/internal/report/report_test.go`; CI |
| AC7 | On the two-controller query fixture (`queryTwoControllers` in `audit/cli/query_fixture_test.go`), `summary.md` contains the sections of section 3 in order, no `&#` sequence, every name, version, path and command in a code span, and none of the removed sections; its shared sections are byte-equal to the corresponding sections of `digest.md` when no summary-only collapse applies, and otherwise equal line by line except the collapsed rows and the closing line. | `TestSummaryContentAndSharedSections` in `audit/cli/report_decisions_test.go`; CI |
| AC8 | `summary.md` is at most 60,000 bytes for the synthetic large graph and for a 120-dependency graph built by `testgraph.Build`, where the closing line states the omitted count; production rows are all present while they fit, and beyond that the closing line states how many were omitted. | `TestSummaryCap` in `audit/cli/report_decisions_test.go`; CI |
| AC9 | A package name, advisory title or repository value containing HTML, Markdown, a backtick or a newline is escaped in HTML and confined to a code span in Markdown. | `TestReportAndSummaryUntrustedText` (table) in `audit/internal/report/report_test.go`; CI |
| AC10 | Size: `report.html` for the extended synthetic large graph (`testgraph.Build` with its new parameters: 30 dependencies, 190 affected copies, 220 advisories with 1.65 occurrences each and 38 references each) is at most 1.2 MB. | `TestReportSizeBudget` in `audit/cli/report_decisions_test.go`; CI |
| AC11 | `audit report --out <bundle>` regenerates both files offline and byte-identically to the run's own output. | `TestReportCommand` in `audit/cli/bundle_replay_test.go` and `TestReportRerenderSkipsTrials` in `audit/cli/digest_output_test.go`, with updated goldens; CI |
| AC12 | Saved bundles after replay (`ZAZZLES_AUDIT_SAVED_BUNDLES`): NodeGoat `report.html` at most 1.2 MB, the end of its `Left open` section within `report.FirstScreenBudget` for the rows and lines shown (and over it when each row carries twice the per-row allowance, or each line four times the per-line allowance, in added detail), and `summary.md` at most 60,000 bytes; vuln-nextjs `summary.md` at most 12,000 bytes and its `Left open` end within the same budget. Skipped by default because the bundles are not in the repository. | `TestSavedBundleReports` in `audit/cli/report_decisions_test.go`; run by the lead with `ZAZZLES_AUDIT_SAVED_BUNDLES` set; measured values in the run log |
| AC13 | Advisory content: an advisory block holds the items of "Report: advisory content" in order and nothing else; the title is whole and the added description is at most 400 characters and ends at a sentence boundary as defined there (no split after `e.g.` or a list number; a version number at the end of a sentence does end it), except a single longer sentence, which is cut at a word boundary with an ellipsis; a final sentence ending in a colon is dropped when another precedes it; each CWE ID links to its definition page; a description that repeats the title is not shown; a leading heading or label is dropped and reading stops at the next heading or code fence; a text that starts with a title heading or a bold field line starts at its first listed-label heading; Markdown marks, inline code marks, code fences and HTML tags do not appear, and the two template questions are dropped; NVD text is used only when the advisory database has none and is taken from the first CVE in alias order; the product-introduction sentence is skipped for both sources, and a first sentence that contains a word of the closed flaw list is kept; at most five links appear: the advisory database record, then the NVD records, then fix-shaped URLs by kind (commit, pull or merge request, release tag, compare view, patch file), then typed or tagged fix references; a fixture whose only fix evidence is an untyped commit URL among 38 references renders that commit, and a vendor bulletin tagged `Patch` is listed after every commit, pull request and release link; a fixture advisory with 38 references and two NVD records renders no source-evidence block and no vector string; the version-to-patch lines name each source's fixed version and one confirmation line per affected copy; for an advisory on a transitive package whose set record holds several moves with different targets (as `minimist` `0.0.8` to `0.2.4` and `1.2.0` to `1.2.8`), each copy's confirmation names the target of the move that clears that copy's location in the in-memory placement, not the declared dependency's target; when the placement disagrees with the stored records the confirmation lines are replaced by the record's capped list and `audit query dep '<id>'`; a copy left open shows `left open (<reason>)`, and a copy cleared by a row that predicts no version for the package shows `cleared by <row ID>; version not predicted`; a version below a stated fixed version, and two sources that disagree, each render the warning outside any collapsed element; each block ends with `audit query advisories --id <ID>`, or with the no-command line for an ID that is not plain. | `TestReportAdvisoryContent` (table) in `audit/internal/report/report_test.go`; `TestPageQueryCommands` in `audit/internal/report/query_command_test.go`; CI |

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

Start with AC1 and AC2 on the two-controller fixture, then the `Left open` table, advisory
de-duplication, the list cap, the filter, and the summary last. Regenerate goldens in one
commit and explain the diff. Run `go test -count=1 ./audit/...`, `go vet ./audit/...`,
`CGO_ENABLED=0 go build ./audit/...` and the Markdown lint.

- [ ] AC1 to AC11 and AC13 pass; AC12 measured or reported as not run.
- [ ] The flaw word list in "Report: advisory content" and the list in the code are identical,
      and AC13's fixtures cover the revised preparation, selection and link rules.
- [ ] `docs/audit/` pages updated in the same pull request.
- [ ] A browser check of both fixtures is recorded.

## 11. Open questions

| Question | Decision owner | Default |
| --- | --- | --- |
| Audit 12's capture is present when this starts | None (stack fact) | This branch is cut from Audit 12's branch `audit-12-release-age`, so 12's captured policy, its rendering and its test are already present |
| Stored advisory text carries `[local path]` scrub marks (50 of 283 sampled texts, 15 descriptions), which cut sentences; the description rule cannot repair them | Project owner, outside this specification | Raise separately against the advisory capture; 09 renders the stored text as it is |

## 12. Implementation prompt

Rework the existing report template and the summary writer so both open with the verdict, run
conditions, the per-dependency action table and the `Left open` table rendered from the digest
records, with per-copy lines from the in-memory placement build without trials. Keep one self-contained file that works without scripts, render each advisory once,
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
- 2026-12-08, third review (independent read and bundle sampling): S44 applied — AC5 reads
  "passes with its assertions unchanged"; S13 — depends on 03, 05, 08 and Audit 12, and 05 is
  required reading; Q1 — Preparation and Selection rewritten (title and bold-field openings,
  code fences, inline code and HTML removed, template questions dropped, product sentence
  skipped from either source by a closed flaw word list recorded here, bound 400, revised
  sentence end), with the T1 figures (hard defects 34 to 8 of 286, text 58.8 KB to 74.9 KB);
  Q5 — item 6 chooses links by URL shape before reference type, with the T5 figures; evidence
  table corrected to 283, 260 and 3 with no text; T6 — no sampled advisory names an affected
  function; AC13 rewritten; the `[local path]` scrub marks recorded as an open item.
- 2026-12-08, fourth review (independent read against the code as built and the replayed
  bundles): V61 — per-copy lines (confirmation lines, left copies) come from the in-memory
  placement build without trials as 05 computes dispositions, the copy's version is the target
  of the move that clears its location, and a disagreement with the stored records falls back to
  the capped list and `audit query dep <id>` (section 2, document order item 5, advisory content
  item 4, AC4, AC13); V62 — AC7 byte-equality holds only when no summary-only collapse applies;
  V63 — AC10 uses `testgraph.Build` extended with advisories, occurrence factor and references,
  named in section 3; V64 — the digest's release-age line moves to Audit 12 and the `markdown.go`
  scope row is dropped; V65 — `Left open` is one table in the digest's order with a kind column;
  V66 — the verdict carries the decision-set line; V67 — summary item 3 separates the exit-code
  result from the band-based copy count; V68 — AC12 checks the end of NodeGoat's `Left open`
  section at 60,000 bytes; V69 — plan start corrected to 2.73 MB and decision 2 reworded; V70 —
  AC3 asserts the `noscript` rule and no first-screen text in the script, and the two-controller
  query fixture is named; V58 — run conditions carry `data-section="run-conditions"`, decision 4
  and the open question state the stack (this branch is cut from Audit 12's), header revised;
  every acceptance criterion names its test, package and runner.

- 2026-12-09, implementation (branch `audit-13-09-report`). Built as specified, with these
  decisions where the text was silent or could not be built as written:
  - **Audit 12 reconciliation (AC5 with AC7).** Audit 12's `TestReleaseAgeReportOverview` renders
    findings without a digest and asserts one shared release-age line under `## Run conditions`;
    the digest prints release age inside each project's line, so a digest-backed summary that is
    byte-equal to the digest (AC7) has one line per project. Both hold because the two tests
    exercise two forms: with a digest, `summary.md`'s run conditions are the digest's bullets
    verbatim and the HTML section holds them as a definition list plus Audit 12's grouped block
    (each project's release-age sentence is not repeated in its definition); without a digest
    (findings-only bundles, a digest not written), both files state that there is no digest and
    the run conditions are Audit 12's block, the run-options notice, offline state and limits.
    Audit 12's test passes with its assertions unchanged. The `data-section` names are
    `verdict`, `run-conditions` (kept), `actions`, `left-open`, `index`, `dependency-detail`,
    `advisories`, `maintenance`, `services`, `coverage`, `units` and `provenance`.
  - **Per-copy targets.** `digest.CopyState` gains `Target`, the version the clearing row's
    own move installs at the copy's location (the set member's move for that location, or the
    dependency's own target for its own copy); in memory only, no file changes. The report path
    compares the in-memory build's `clears` per row with the stored records
    (`report.Mismatched`); the run path renders from the build it just wrote, so it never
    disagrees.
  - **Fallback query.** `audit query dep <id>` refuses a bundle whose records disagree with the
    placement (`records_mismatch`, 05). Each fallback line therefore names `--bundle` and the folder
    written by `audit ingest --raw`. Open item for 05's owner: the query the fallback names
    cannot answer until the bundle is replayed.
  - **Version to patch.** The fixed-version check uses the copy's line (rule text corrected
    above); "every stated fixed version" would flag every target on a lower line. The audit
    tool's own range is a source line only when the advisory database states no range for the
    package. Disagreement is NVD naming a fixed version the advisory database does not.
  - **Description.** Two minimal rule corrections (above): an unlisted leading heading without a
    later label starts reading at its text instead of the stop rule cutting everything, and a
    bare label is dropped only before an upper-case letter. NVD text comes from the first CVE
    in alias order (own IDs, aliases, CVEs looked up, NVD records) that has a description. The
    advisory database record link is the GitHub advisory page for a GHSA ID, else the tool's
    advisory link, else the OSV page.
  - **Lists and tables.** Lists longer than 30 collapse into `<details>`. Tables keep one table:
    rows beyond 30 sit in a `tbody class="more"` shown by a CSS-only toggle (works with scripts
    off), so `Left open` stays one table; AC6 counts those rows as collapsed. The first screen's
    action and Left open cells are written as plain text, escaped by `html/template`, in a
    monospace font instead of code elements, and per-copy lines show npm locations compactly
    (`a › b` for `node_modules/a/node_modules/b`); both keep the text and cut the first screen
    from 72 KB to 53 KB on the saved NodeGoat bundle.
  - **Report sections kept.** The consolidated plan, with its residual list printed once, opens
    the per-dependency detail, collapsed; per-controller blocks are collapsed under the row whose
    declaration they name and link to `Left open`; controllers no shown row names are listed
    after. The native tool count is each project's severity counts as the tool reports them.
  - **Summary.** The order line follows the threshold. The threshold line reads
    "reached (exit code n)" with the run's own exit code, since code 3 takes precedence. The
    closing line always states "Omitted to fit 60,000 bytes: …". AC8's 120-dependency graph has
    production rows only (19 KB), so the summary-only collapse cannot trigger there; it is
    exercised by `TestSummaryCollapse` (report package, 400 synthetic rows).
  - **Plan note on re-render** (corrected by the review, P7): `audit report` lost the "Plan:"
    note of the Lowest fix column, which this entry first called a `findings.json` change. It
    was not: the report path skipped `planTargets` over the companion's plans.
  - **Synthetic graphs.** `testgraph.BuildAdvisories(declared, affected, releases, Advisories)`
    carries the new parameters and serves OSV records (`Fixture.Advisories`); `Build` keeps its
    shape and output. AC1, AC8 and AC10 call `skipUnderRace`.
  - **Measured** (replays of the five bundles and the three live bundles, Audit 12 baselines
    `m-12F` and `lv12F`): affected, cleared and left unchanged; `remediation.json` and
    `dependencies.jsonl` byte-identical, `digest.md` identical apart from its generation time,
    `findings.json` differs only in `generated_at`; every figure of the report's and the summary's
    first screen equals the digest's. Saved NodeGoat `report.html` 3,155,510 to 948,856 bytes
    with `Left open` ending at byte 53,319 (fresh NodeGoat 57,513, live 58,440) and `summary.md`
    352,653 to 9,254; saved vuln-nextjs `report.html` 618,258 to 238,686 and `summary.md`
    28,197 to 3,664. `TestReportSizeBudget` measures 1,046,841 bytes for the extended synthetic
    graph (220 advisories, 363 occurrences, 13,794 references); the 1.2 MB estimate holds.
- 2026-12-09, independent review (PR #102 findings), each resolved with a test seen failing
  against the reviewed code first:
  - **R1** skipped or failed advisory sources were never marked. The header now carries the
    sources as structured values (`digest.SourceState`, in memory only) and every status other
    than `fetched`, `cached`, `not_applicable` or `unavailable (not_found)` limits trust:
    `unavailable (skipped)`, `unavailable (failed)`, `not fetched`, `unavailable`, `no captured
    advisory lookups`, or no source selected. `TestAdvisorySourcesLimitTrust`,
    `TestReportMarksSourcesNotFetched`. Project conditions are judged from the header fields.
  - **P1** the per-move target had no failing test. `TestCopyTargetPerMove` (digest) runs the
    placement with two moves of one package; it fails when `installs` ignores the moves or
    returns the package's highest target.
  - **P2** a target on a later affected line was called fixed. Version to patch now checks the
    target against every stated affected range (rule text corrected again in item 4);
    `TestTargetInsideAffectedRange` holds the reviewer's case.
  - **P3** the summary could exceed its cap and claim a collapse that did not happen. After the
    development collapse, rows are cut from the end of the digest's order, production rows last,
    then `Left open` lines; the closing line counts each kind and says they are in `digest.md`,
    and names the digest's own overflow only when it hid a row or line. Section 3 and AC8
    corrected; `TestSummaryProductionOverCap` (700 production rows). The level of overflow rules
    1 and 2 cannot change a summary on its own (the digest applies them first whenever the
    summary could need them), so `TestSummaryCollapseLevels` guards the command collapse, the
    reachable step, and fails when it is skipped.
  - **P4** rows were found by re-parsed Markdown cells. `digest.RenderSectionsCut` returns the
    shown rows and lines with the records' own IDs and the cells the digest's writers produce;
    displayed IDs pass through `digest.CodeText`. `TestFirstScreenKeepsAwkwardIDs`.
  - **P5** disagreement compared clears counts only. `Mismatched` now compares each row's
    clears and leaves with their capped lists and each `Left open` line's ID, copy count and
    list; a line whose copies the placement does not hold also falls back.
    `TestReportResidualIDMismatch`.
  - **P6** several lists were uncapped. Every list, table and the run-conditions definition list
    caps at 30; `TestReportListCap` walks the whole document on a fixture that overfills each.
  - **P7** re-render dropped the plan notes: fixed as above. `TestReportCommand` re-renders the
    two-controller fixture (plan notes, cleared copies, confirmation lines) and
    `TestReportRerenderSkipsTrials` compares both files.
  - **S1** tags are stripped until none is left (`TestDescriptionNestedTag`). **S2** run-condition
    terms come from `digest.Condition` (`TestConditionTermFromFields`). **S3** sorting keeps the
    collapsed rows the ones past the cap, and an action filter opens the collapsed rows so its
    matches show (checked in a browser only). **S4** the threshold line says unknown-band copies
    are included, as the gate counts them. **S5** `TestFirstScreenTextIsStatic`; it and the AC3
    test fail when a row's ID is written into a script. **S6** see P3. **S7**
    `cache_offline_test.go` asserts enrichment-only text and that the cached run says `cached`.
  - **S8, known limit** (no change): the first screen's 60,000-byte budget has a thin margin on
    NodeGoat; the replayed fresh and live bundles end `Left open` 2 to 3 KB under it.
- 2026-12-09, first-screen budget scales with content (owner-approved). The fixed 60,000-byte
  limit on where `Left open` ends in `report.html` had no outside reason (the report is a local
  file); it was set before vendored groups and notes added content, and to fit it the first
  screen's cells were written as plain text and install paths shortened. AC1 and AC12 now use
  `report.FirstScreenBudget(rows, lines)`: 11,000 bytes for the page head, verdict and run
  conditions, plus 1,400 for each action row and 1,400 for each `Left open` line. Measured on the
  code as it stands: NodeGoat live bundle (32 rows, 10 lines) ends at 57,643 against 69,800;
  saved NodeGoat 53,316; live vuln-nextjs (8, 1) 17,691 against 23,600; saved 16,286 against
  22,200; live vulnerable-node (6, 0) 14,922 against 19,400; the 30-dependency graph (31, 0)
  38,321 against 54,400; the two-controller fixture (4, 2) 13,670 against 19,400. Every
  bundle keeps 21% or more of its budget free. The purpose is unchanged and tested: the first
  screen carries no detail that belongs below it, so `TestFirstScreenBudgetRejectsRowDetail`
  (and the NodeGoat saved case) add twice the per-row allowance to each row, or four times the
  per-line allowance to each line, and require the result to be over the budget. Kept as they
  were: `summary.md` at 60,000 bytes (a pull-request comment is cut at 65,536 characters) and
  `report.html` at 1.2 MB. Judgment on the earlier compaction: plain-text cells stay, because
  the rows are already set in a monospace font, so code elements would change no glyph and add
  about 10% to each row; shortened install paths stay (`kind-of 6.0.2 · define-property › kind-of
  → 6.0.3` reads faster than `kind-of 6.0.2 · node_modules/define-property/node_modules/kind-of
  → 6.0.3` and the full location stays in the stored records and `audit query`); the
  budget allowances were therefore measured on the unchanged rendering. S8's thin margin is
  resolved by this budget.
- 2026-12-12, amendment by [Audit 18A](../18a-run-evidence.md#48-order-caps-rendering) (owner
  decision 2 of the [reviewer evidence plan](../18-reviewer-evidence.md#owner-decisions-2026-12-12)).
  Item 3 of the document order: the run conditions end with a run evidence block of at most 8
  lines, rendered from the `evidence.json` struct: affected copies by scope with the projects
  covered, excluded member locks, sources that are not final, open disagreements, inconsistent
  lock edges, completeness and a link to the new `data-section="evidence"` section, which the
  section index lists after "Other counting units". The "Native tool count" line shows the native
  tool's own total in its unit with npm's reconciliation, not Audit's recount by band. The
  `summary.md` content list gains item 6a: the same block, after the coverage lines and before the
  closing line. The cut order gains one step: after development rows collapse and before any row
  is cut, the block collapses to one line. The first-screen budget is unchanged; the vuln-nextjs
  golden ends `Left open` at 15,577 bytes against 19,400.
- 2026-12-12, amendment by [Audit 19F](../19f-lifecycle-reporting.md#4-contract). Item 3 of the
  document order: after the run evidence block, the run conditions end with a runtime lifecycle
  block of at most 4 lines (worst status per runtime with counts, the assessment marker with its
  schedule and age, the evidence not available, a link to the new `data-section="runtime"`
  section, which the section index lists before "Package and runtime maintenance"). A project
  with computed copies, runtime declarations and no runtime baseline gains a lifecycle run
  condition. `summary.md`
  gains the same block after the run evidence block, and the cut order collapses it to one line
  together with the run evidence block. The first-screen budget is unchanged; the vuln-nextjs
  golden ends `Left open` at 16,291 bytes against 19,400. A multi-project report with no action
  row was already over the fixed allowance before 19F (see 19F's change log).
- 2026-12-12, lead decision on the 19F first-screen halt (Audit 19 review of PR #148). The
  budget gains a per-project allowance: `FirstScreenBudget(rows, lines, projects)` adds
  `FirstScreenPerProject` for each project beyond the first, counted from the run conditions'
  project entries. The allowance is the existing per-line allowance (1,400 bytes), so a further
  project is held to the size of one `Left open` line; it covers the project's run conditions
  entry, release age line, workspace member rows and lifecycle condition, measured at 1,079
  bytes per project on the three-project `runtime/multi` fixture (no action row), which ends
  `Left open` at 13,086 bytes against 13,800. Single-project budgets are unchanged (the
  two-controller fixture stays at 20,800 for 5 rows and 2 lines, ending at 15,578).
  `TestRuntimeReportDisclosureAndCaps` checks `runtime/multi`.
