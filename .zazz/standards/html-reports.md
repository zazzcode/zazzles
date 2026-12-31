---
last_updated_at: 2026-12-30
---

# HTML report styling and interaction

This standard governs changes to Code Scan and Dependency Audit HTML reports and their visual
references. Both renderers already embed their templates, styles and sorting scripts. The
[project detail views](../specifications/report-detail-views.md#delivery-and-scope) define when
each product adopts the shared controls. The [Scan template](../../scan/internal/report/report.html)
and [Audit template](../../audit/internal/report/report.html) establish the common palette.

## Page hierarchy and typography

The first screen MUST identify the product, project, run and scope. It MUST keep coverage limits
visible alongside the summary. The white header MUST use the green Zazzles mark and a matching
embedded favicon. Section links MUST identify their destination and the unit of any count.
A **Previous report** link MUST identify a known predecessor for the same project and repository
under the [report history rules](../specifications/report-shared-code-middleware/350-repair-impact.md#previous-report).

Use the [full report](../specifications/report-shared-code-middleware/mockups/juice-shop-report.html)
as the visual reference. Shared CSS variables MUST carry the same roles across products.

| Role | Reference treatment |
| --- | --- |
| Page and panels | `--bg` #f1f5f4, `--paper` #ffffff, `--line` #d5e0e4, 8–10 px corner radius |
| Text | `--ink` #182d38 for primary text, `--muted` #536971 for captions and secondary details |
| Brand and links | `--green` #165f52 on light surfaces, underlined actions and a visible focus outline |
| Reading order | System sans serif for prose, 14 px body at 1.5 line height, larger section headings and prominent summary values |
| Technical identity | Monospace for methods, paths, versions, identifiers and code. Wrap long values without losing a suffix or line number. |
| Evidence | Dark code panel with a distinct heading, numbered gutter and highlighted operation span |

Summary headers and values MUST align on the same grid. At narrow widths, each stacked value
MUST retain a visible label. Sticky navigation and filter bars MUST leave the focused item visible.
A zoomed or narrow page MUST keep actions reachable without horizontal scrolling of the whole page.

## Coverage and run settings

Full Code Scan and Dependency Audit reports MUST use the same two disclosures in every detail view.
The [Scan preview](../specifications/report-shared-code-middleware/mockups/juice-shop-report.html#coverage)
and [Audit preview](../specifications/audit/20-html-report/juice-shop-audit.html#coverage) show placement.

- **Coverage & limitations** (`#coverage`) MUST follow the summary and precede the recommended work.
  Its closed state MUST identify material limits. Expand to show what was checked, what was skipped
  or incomplete and how that affects interpretation. Distinguish unavailable evidence from zero.
- **Evidence** (`#evidence`) MUST be reachable from navigation. Place **Run settings**
  (`#run-settings`) beneath that heading near the end of the report. Show read-only, recorded
  values for the run, including scope, versions, time, sources and relevant options where available.
  Distinguish a disabled option from an unrecorded value. Never infer past settings from current
  defaults. Use an allowlist of display fields. Omit sensitive values, raw command lines, environment
  dumps, credentials and private paths.
- Use matching typography, spacing, disclosure markers and keyboard behavior. Cross-link the
  disclosures. Keep them readable offline and in print. Neither disclosure changes counts, filters
  or the selected result. Preserve machine field names and evidence semantics.

## Meaning and counts

A badge MUST have a text label and readable contrast. Color alone MUST NOT carry status, selection
or sort direction. Normal text MUST have at least 4.5 to 1 contrast against its background.
The [Scan outcome definitions](scan-design.md#one-outcome-for-each-claim) govern the six labels.
The following text and background pairs come from the approved [detail comparison](../specifications/report-shared-code-middleware/mockups/section-layouts.html).

| Scan outcome | Text | Background |
| --- | --- | --- |
| Vulnerable | `#993235` | `#fff0f0` |
| Exposed | `#922060` | `#fff0f7` |
| Poor practice | `#805314` | `#fff5e5` |
| Review | `#315d88` | `#eff6ff` |
| Protected | `#2d6544` | `#edf7f0` |
| Not applicable | `#475961` | `#f0f2f2` |

Scan MUST distinguish distinct repair findings, grouped results, evidence records and affected
entries. **Shared findings** link back to the owning problem. **Entry-specific findings** count
repairs owned by the entry. Review, Protected and Not applicable stay outside the repair total.
[One problem has one home](../specifications/report-shared-code-middleware/350-repair-impact.md#one-problem-has-one-home)
defines the counting rule.

Audit MUST retain its own advisory severity, dependency paths and maintenance terms. Runtime support
belongs in Audit’s [Runtime lifecycle](../../docs/audit/how-it-works.md#runtime-lifecycle) section.
A Node.js end-of-life declaration MUST NOT increase a Scan count or an Audit advisory count.

## Flags and notes

A flag is a short label that qualifies the line, row or term beside it. Every Dependency Audit
flag MUST use the amber flag palette: `#8c401d` text on `#fff1e8`, a contrast of 6.6 to 1.
Audit's [`.flag` style](../../audit/internal/report/report.css) is the reference, and its
`.maintenance-flag` labels, such as **Update overdue** and **Deprecated**, share the palette.
Code Scan has no flag today; the rule binds it when it adds a flag. Scan's outcome labels, such
as **Poor practice**, are badges, not flags. The palette is shared, so the text label MUST
carry the meaning.

| Label | Marks | Effect on counts |
| --- | --- | --- |
| **Coverage gap** | A limit on what was checked | May make a count incomplete |
| **known exploited** | An advisory listed in CISA's Known Exploited Vulnerabilities catalog | Changes no count or severity |
| **binding_not_bound** | A comparison clear on a pair that is not bound | Changes no count; the comparison claim becomes partial |
| **Note** | How the tool read the project | Changes no count |

A flag never replaces or recolours a severity band or an outcome badge; those keep their own
colours.

### Note callout

A note says how the tool read the project and changes no count. A limit uses the **Coverage
gap** flag instead, and severity keeps its own colours. Each note MUST be a block of its own
directly under the line or heading it explains, never inline after a line break, and MUST open
with the **Note** chip. Above a table, it sits under the table's heading.

| Property | Value |
| --- | --- |
| Margin | `8px 0 6px` |
| Padding | `7px 12px` |
| Left border | `3px solid #d9a47e` |
| Background | `#fffaf5` |
| Corner radius | `0 6px 6px 0` |
| Line height | `1.5` |

Every note MUST use the one shared class, Audit's `.note-callout`, and never an inline style.
`--ink` text on `#fffaf5` has a contrast of 13.8 to 1. A note appears once per project in each
section and never in the report header or verdict. For example, a Yarn project's sections note
that Audit, not the lockfile, separated its production and development packages. The rule binds
Code Scan and Dependency Audit. Scan has its own stylesheet and no notes today; a Scan note
uses these same values.

## Detail views and evidence

Full Code Scan and Dependency Audit reports MUST offer one [view selector](../specifications/report-detail-views.md#switching-views)
for the entire page. The target's `reports.default_view` sets the starting view with `rows`
as the fallback. Readers MUST be able to switch among Expandable rows, Report cards and Split
view offline. Preserve filters, selection, context and return navigation. A change applies only
to the open page. Render one set of records. Hide the selector in print and without scripts.
Static Audit comparison and lookup evidence pages MUST retain their script-free reading order.

Report cards open with the assessment. Expandable rows support independent inspection of
multiple operations. Split view pairs a list with one selection and stacks them on narrow
screens. A single result MUST use the full detail width without redundant list navigation.

A result MUST preserve its identity, status, scope and evidence in every view. A source location
MUST identify the observed operation separately from an entry declaration. Missing evidence MUST
remain explicit. **Show surrounding code** MUST use only matching saved, redacted context and
highlight the entire operation. **Show operation only** MUST restore the compact excerpt and
keep focus on the control. The [interaction contract](../specifications/report-detail-views.md#shared-presentation)
defines context limits, controls and behavior when no result remains.

## The remediation plan's page

`remediation-plan.html` helps an owner decide what to merge. It is not a full report
(owner decision, 2026-12-28). Its form and its differences from this page are in
[the page of a remediation plan](remediation-plan-page.md).

## Audit's report has only findings

`report.html` of Dependency Audit MUST say what is wrong and never what to do about it, for every project
and every ecosystem, with or without a plan page (owner decision, 2026-12-30). For each line, ask:
**would it still be true, and complete, if nobody ever repaired anything?** A line that fails the question
belongs to the plan page, `digest.md` or `remediation.json`.

- What an advisory states is a fact, also a fixed version. So are the recorded **Lowest fix**, the end of support of a
  runtime and what Audit could not check.
- The version that Audit proposes, an order, a command, a decision and what stays open after a plan are advice.
- One sentence in **Overview** MUST link the plan page, or say why there is no link.
- A fact about a finding MUST NOT leave the page together with the advice beside it.

[`TestReportShowsOnlyFindings` and `TestReportShowsEveryFinding`](../../audit/cli/report_findings_test.go) check both sides.

## Navigation, filtering and offline use

Links MUST target real, stable destinations, including when scripts are disabled. Buttons MUST
expose their action and state to keyboard and assistive technology users. A selected filter MUST
identify its source, the visible count and the total, with distinct clear and return actions.
Filtering and sorting MUST preserve the report totals, problem identities and repair order.
Print output MUST retain the filter scope and each included result's details once.

### Desired ✅

**View 10 routes** leads to a roster of ten anchored entries without scripts. With scripts it
filters the Server / API table. **Return to middleware** restores focus to the shared item.
A ranked repair link reaches the same entry after changing the table sort.
See the [middleware walkthrough](../specifications/report-shared-code-middleware/350-repair-impact.md#middleware-filter-walkthrough).

### Not desired ❌

Selecting a ranked repair by its current table position breaks the link when the visible order changes.

```js
const first=one('#server .record:not([hidden])');
// .zazz/specifications/report-shared-code-middleware/mockups/juice-shop-report.html at 3eac1df8
```

## Rendering and review evidence

Reports MUST open offline without network requests for scripts, fonts, icons or styles.
Renderers MUST escape report values and allow only the bundled script under the existing content
security policy. Redaction MUST apply to hidden and expanded content alike. See the
[Scan renderer](../../scan/internal/report/html.go) and [Audit renderer](../../audit/internal/report/html.go).

A presentation change MUST include evidence from the affected renderer tests and a rendered
example showing the changed behavior. Review evidence MUST cover applicable keyboard actions,
narrow widths, zoom, print, offline use and script-free reading. The [Scan tests](../../scan/internal/report/html_test.go)
and [Audit tests](../../audit/internal/report/report_test.go) cover escaping, resources and count
integrity. The [view acceptance criteria](../specifications/report-detail-views.md#acceptance)
cover the shared interactions. A mismatch between the displayed totals and saved evidence MUST
be resolved before publication. Styling MUST NOT change a saved result or an Agent decision.
