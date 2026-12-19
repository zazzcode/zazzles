# One HTML detail view per project

A project owner chooses how readers inspect findings. Code Scan uses that choice when generating
HTML. Dependency Audit adopts the same setting and visual components in its next reporting change.
The project can change the view without rebuilding tools or repeating analysis. Each HTML file
stands alone and keeps the layout it had when generated.

## What the owner configures

Keep **one** value in the target application's `.zazzles/settings.yaml`. Commit it with the
application so local runs, CI and the framework use the same preference. For an existing version 1
file, add only the `reports` mapping and preserve the project's logging marker and comments.

```yaml
version: 1
logging:
  redaction_marker: "[REDACTED]"
reports:
  detail_view: cards
```

| Value | Label | What opens inside an entry |
| --- | --- | --- |
| `cards` (default) | Report cards | All results open. Read the assessment and checks first, then the observed operation. Collapse individual cards to focus. |
| `rows` | Expandable rows | Compact summaries. Open any number independently to compare operations. Show the operation before the assessment. |
| `split` | Split view | Keep a selectable list beside one detail pane. Start at the linked result or the first visible one. Show position, Previous and Next. |

Start with the [four-section comparison](report-shared-code-middleware/mockups/section-layouts.html)
and the [section walkthrough](report-shared-code-middleware/350-repair-impact.md#compare-all-four-sections).
The [single-route comparison](report-shared-code-middleware/mockups/route-layouts.html) isolates
the six-result example. Both open on Report cards. The [full report](report-shared-code-middleware/mockups/juice-shop-report.html)
uses rows to illustrate navigation. Only the Scan comparisons and the [Audit comparison mockup](audit/20-html-report/juice-shop-audit.html)
offer a layout picker.

Generate one layout per report without a switch, hidden alternative
copies, per-user storage or a separate Scan or Audit override. A single choice prevents conflicts
between feature flags and keeps the shared report consistent for every reader.

## Installer and binary distribution

The [installer](../../agent/install/specs.go) embeds a [starter](../../agent/install/settings.yaml)
and seeds missing files in the [target layout](../../docs/agent/installing.md#check-the-target-layout).
The Zazzles development file `.zazz/settings.yaml` configures repository tools. Keep it out of
project lookup. The current installer builds Remediation and Audit from source. This contract also
applies to a packaged installer and independently distributed binaries, wherever they are installed.

Proposed fresh installation from a trusted checkout, using the same arguments for a packaged installer.

```sh
agent/install/install.sh install --target ./my-application --report-detail-view split
```

1. Accept the optional flag once on `install`, with either `--target` or `--detected`. Validate
   the three exact lowercase values before writes. Reject lists, empty or repeated flags and use
   on other actions. Keep unattended installs noninteractive. Dry run shows the planned choice
   and whether it comes from the starter, project or default, without writing.
2. If the file is absent, seed the existing version and logging policy. Write an explicit choice
   when requested. With no flag leave the key absent and document the default in a starter comment.
   The framework installer owns seeding. Standalone Scan and Audit never create settings.
3. Preserve existing project settings byte for byte on install, refresh, verify, rollback and removal.
   Accept a matching flag on refresh. If the flag conflicts with the effective value, stop before
   mutation and tell the owner to edit `reports.detail_view` in the target. A missing key means
   `cards` even on refresh. Owners can change that one field and regenerate HTML at any time.
4. Upgrade the strict [logging policy reader](../../agent/internal/codescan/logging_policy.go)
   before emitting a new key. Older readers reject unknown fields. Document that an owner reverting
   to such a reader must first remove the optional mapping or use a compatible binary. The installer
   never removes it automatically. Keep logging checks and marker validation intact.

## Resolving a view

Use one typed settings reader for installer, Remediation, Scan and later Audit. Reuse the bounded,
strict [YAML decoder](../../internal/sensitivefields/read.go). Keep the version 1 schema, unknown
field checks, file limits and link restrictions. Validate logging requirements in the logging
consumer. The HTML default must never supply a missing logging policy to Remediation.

| Input at HTML generation | Result |
| --- | --- |
| An application root is known | Read only `.zazzles/settings.yaml` below that root once. Pass the resolved view to the renderer. |
| No project root for detached HTML export | Use `cards`. Allow an explicit `--report-project DIR` for detached HTML only, including a saved Scan report with a run manifest. Reject an invalid explicit root. |
| Target has no `.zazzles` directory, no settings file, no `reports` or no `detail_view` | Use `cards` without warning, network access or writes. An empty `reports: {}` also qualifies. |
| A valid explicit value exists | Use exactly that layout across the report. Re-read on the next generation. |
| File exists but is unreadable, unsafe, malformed or wrong version, or key is duplicated, null, empty, unknown or the wrong type | Fail before publishing HTML. Identify the settings path and relevant field, list valid choices for a bad view and omit raw contents. Preserve prior outputs. |

Use the application root supplied to the command. Never search the binary's directory, installer
source, process working directory, home, ancestor trees, saved evidence paths or output bucket.
A detached export needs only settings access when a project is explicitly selected. Never reopen
application source to enrich saved evidence. Resolve before writing stdout or staging a bundle.
Keep non-HTML exports independent of presentation settings.

## Shared presentation

Use the [HTML report standard](../standards/html-reports.md) for the shared styling and interaction rules.

- Apply [Coverage & limitations and Run settings](../standards/html-reports.md#coverage-and-run-settings)
  to both full reports. Keep them outside the result lists, in the same positions for cards, rows
  and split. For V3, V4 and V6 verify each label occurs once, the limits remain visible when
  collapsed, and Evidence opens the recorded settings via a keyboard-accessible link. Exercise
  absent fields, disabled options, redaction, offline links, narrow screens and print.
- Reuse one set of embedded styles and controls for the header, green Z favicon, typography,
  spacing, badges, focus, responsive widths and print. Keep product-specific labels, counts and
  evidence. Render one result model through the selected layout. Preserve stable IDs, deep links,
  order, filters, navigation, gap notices and access to all evidence in every view.
- For Scan, retain the [counting and filter rules](report-shared-code-middleware/350-repair-impact.md#html-navigation-for-a-shared-fix).
  Apply the choice within result lists in settings, shared code, Server / API and browser entries.
  A shared finding still has one home. Opening a caller preserves the return path and filter.
  Keep status, title and repository-relative operation path and line range visible before selection.
  Distinguish the entry declaration from the operation. Missing locations stay explicitly unknown.
- Show the full numbered operation, including multiline spans. Offer **Show surrounding code** only
  for matching, contiguous saved context from the same record and file. Limit to three lines on
  either side, highlight the operation and provide **Show operation only**. Escape text and redact
  sensitive data in every line. Omit the control when context is missing or ambiguous.
  Keep this interaction in all three Scan layouts. Update `aria-expanded` and the button label,
  keep keyboard focus on the control and preserve each result's choice independently.
  Expanding one excerpt must leave its neighbors, selection, filters and counts unchanged.
- Rows and cards support keyboard disclosure and expand or collapse all within the open entry.
  Split view keeps one current selection, scrolls it into view and disables navigation at the ends.
  With one result, use the full width and omit the redundant list and Previous and Next controls.
  A filter that leaves one result follows the same rule. Restore the list when more results return.
  Stack the list above the detail on narrow screens with a way back to the selected item. When a
  filter hides it, select the first visible result or clear the pane and announce the empty state.
  Keep focus visible and indicate selection with text or semantics independently of color.
- Deep links open the containing entry and reveal the requested result. Provide readable offline
  HTML without scripts. Print each in-scope result once with its details, including closed rows and
  unselected split items. Avoid clipping and duplicated panes.
- Audit later maps package, version, advisory, affected dependency path and remediation evidence
  into these same interactions. Retain its severity labels, provenance, review decisions and
  advisory links. Keep Scan's route concepts and six outcome columns specific to Scan.

## Delivery and scope

Follow the [Code Scan plan](scan/result-outcomes/README.md) through its checkpoint and documentation
slices. Use rows as the reference interaction in B and P. Deliver the configurable views in the
following work, keeping the original checkpoint and paid sample decisions independent.
Apply the [slice rules](../standards/pr-slices.md#plan-the-slices-before-implementation).

| Branch | Base | Estimated counted files | Prerequisite and boundary check |
| --- | --- | ---: | --- |
| `report-project-settings` | `stage` | 6 | After the 350 work above. Own the schema and reader. V1 passes and old starters remain usable. No new key emitted. |
| `scan-report-views` | `report-project-settings` | 20 | V1. Deliver all three Scan layouts together, including standalone and saved export. V2–V4 pass. |
| `install-report-view` | `scan-report-views` | 9 | Compatible readers and Scan available. V5 passes. Expose install selection and upgrade instructions. |
| `audit-report-views` | `stage` | 26–30 | [Audit 20](audit/20-html-report/README.md) follows V1–V5. Verify V6 against the same projects and check static comparison evidence. |

If a parent has merged, base its successor on updated `stage`. Between merges, the new reader
accepts old settings, then Scan honors manual edits, then install can seed the choice. Audit keeps
its prior rendering until its own adoption. Do not advertise Audit support before V6.

Limit implementation changes to the following paths and their adjacent focused tests.

| Scope | Files and purpose |
| --- | --- |
| Reader | Add `internal/projectsettings/{settings.go,settings_test.go}` for version, enum, absence and errors. Update `agent/internal/codescan/logging_policy.go` and `agent/cli/logging_policy_test.go` to consume and verify it. |
| Scan | Add shared presentation assets and embedding code under `internal/reportview/`. Update `scan/cli/{main,analysis,export}.go` and `scan/internal/report/{bundle,run,html,html_types}.go`, `report.html` and `report-sort.js` for selection, markup and interaction. Update `docs/scan/{running-scans,interpreting-results}.md`. |
| Installer | Update `agent/install/{main.go,specs.go,settings.yaml}` for arguments and starter planning, `docs/agent/installing.md` and `agent/assets/remediate/references/project-settings.md` for owner instructions. |
| Audit | Follow the [Audit 20 file map and checks](audit/20-html-report/README.md#6-implementation-and-verification) for CLI resolution, the five result lists, static comparison pages, renderer tests and user guidance. |

Exclude release packaging, generation of new evidence, rescans, classification changes, storage
provisioning, changes to the Agent data package and a preference editor inside the report.
Preserve saved data, identifiers and repair ranking. Only HTML and its own derived file metadata
may vary with the view.

## Acceptance

Write failing tests first. Use saved, sanitized fixtures and record the commands and results in each PR.

| ID | Evidence required | Planned verification |
| --- | --- | --- |
| V1 | Table-test each valid value, missing cases, malformed input, version, duplicate fields and unsafe paths. Run logging checks with a legacy file and all three layouts. An invalid marker still fails. | `TestProjectDetailView` and `TestLoggingPolicyWithReports` |
| V2 | Run one Scan binary from an unrelated working directory against two targets choosing different views. Place a conflicting file beside the binary. Verify each target wins, an unconfigured target uses cards and the binary needs no source checkout or framework install. | `TestScanProjectViewIsolation` |
| V3 | Compare fresh, saved and manifest-based HTML for every choice. Check detached defaults, explicit project, rejection before output and regeneration after editing the key. Verify identical underlying counts, IDs, rankings, packet and non-HTML exports. Confirm each HTML has one view and no layout picker. | `TestReportViewExportParity` |
| V4 | Exercise [all 12 section and layout combinations](report-shared-code-middleware/350-repair-impact.md#compare-all-four-sections), including single-result and multi-result views. Repeat the [middleware walkthrough](report-shared-code-middleware/350-repair-impact.md#middleware-filter-walkthrough) in each layout. Verify six results, eight evidence records and three gaps on the reference route, browser parity, multiline detail, context presence and absence, keyboard, narrow screen, zoom, print and offline reading. Test repeated titles, deep links and an empty filter. | `TestScanDetailViews` and the [350.24 browser walkthrough](report-shared-code-middleware/350-result-columns.md#6-acceptance-criteria) for each view |
| V5 | Exercise fresh install, detected target, default, explicit selection, dry run, refresh, conflict, invalid and repeated flags, verify, rollback and removal. Compare existing file bytes including comments. Verify the installed logging check and a standalone report agree on the same file. | `TestReportViewInstallLifecycle` |
| V6 | Generate Audit reports in the same three configured targets and an unconfigured target. Repeat the layout, accessibility, saved export and print checks. Verify advisory identity, severity, links, evidence integrity and review decisions across layouts. | `TestAuditReportViewParity` and the V4 browser checks on advisory details |
