# Generated lists in the Code Scan user pages

**Worktree / branch:** `scan-app-iteration` / `docs-scan-generated-lists`
**Part of:** the cleanup of the Code Scan documents, pull request 2 ("generated facts")
**Drafted:** 2026-12-15

## Problem

The user pages copied lists by hand from the code: weakness classes with their CWE, family and
languages, the analyzer family names, the flags of `scan`, the finding statuses and their labels,
and the repair strategies. The copies went stale. The class table said that weak password recovery
is read in JavaScript and TypeScript, which has no adapter for it. Three flags were missing from
`running-scans.md`, the page that owns the flags. Two other pages repeated the family names and
the status list.

## Behavior

Each list is a generated block inside a hand-written page. The block stands between two marker
lines that name the command that rewrites it, for example:

```text
<!-- begin generated scan-flags: go test ./scan/cli -run TestGeneratedFlags -update -->
<!-- end generated scan-flags -->
```

Text outside the markers stays hand-written. `scan/internal/docblock` replaces and compares a
block. `tools/mdlint` accepts the markers of these five blocks, letter for letter, and rejects every
other HTML comment: a free name could hide an instruction. A new block is added to its list, as the
[lint guide](../../../docs/markdown-linting.md#html-comments-and-generated-lists) describes.

| Block | Page | Generated from |
|---|---|---|
| `weakness-classes` | `docs/scan/detection-capabilities.md` | `weaknessClasses` in `scan/internal/report/docs_lists_test.go`, the family of each kind (`analysispacks.Families`, `FamilySlugForKind`) and its languages |
| `analyzer-families` | `docs/scan/running-scans.md` | `analysispacks.Families` under the name `--only-family` accepts, with the classes of each family |
| `scan-flags` | `docs/scan/running-scans.md` | the flags `scan -h` prints, with their type and help text |
| `finding-statuses` | `docs/scan/interpreting-results.md` | the finding status enum of the findings schema v4, the HTML label (`displayLabel`) and the column (`analysis.SharedStatusGroup`) |
| `repair-strategies` | `docs/scan/interpreting-results.md` | `analysispacks.Strategies`, and the families of the selectors and kind defaults that name each strategy |

`weaknessClasses` holds what the code does not: the class name and page, CWEs that a finding type
names but the report does not emit, OWASP references, and the languages of a class that is read in
fewer languages than its family. Credential response disclosure is read in JavaScript and
TypeScript only, and weak password recovery in PHP only.

The answer meanings stay in the Agent packet. The results page links them.

Copies on other pages became links: the family names in `running-scans.md` and
`decision-models.md`, and the status list in `findings-schema.md`.

The scanner, its reports and its help output are unchanged.

## Tests

- `TestGeneratedLists` (`scan/internal/report`) compares four blocks. It also fails when a class
  lists a CWE that neither the report emits nor its finding type names, when the report emits a
  CWE the class does not list, when a narrower language list leaves the family's, when a judged
  kind has no class, when a strategy belongs to no family, and when a saved status has no label or
  column. Each message names the file to change or the command to run.
- `TestGeneratedFlags` (`scan/cli`) compares the flag block and fails when `scan -h` prints the
  hidden `--judge-limit`.
- `-update` rewrites the blocks. `scan/internal/docblock` has its own tests.
- The documentation-only lane runs both tests when one of their pages changes
  (`tools/testselect`, `docLaneTests`).
- `tools/mdlint` tests accept the marker lines and reject prose in a marker and an instruction as a block name or path.

## Not covered

- Which languages produce a class is held by hand in `weaknessClasses`; no test reads the language
  adapters for it.
- A new configuration check needs a new record in the configuration row of `weaknessClasses`.
- OWASP references are not checked against any source.
- The class pages, the per-language pages and the protection forms keep their own lists.
- Field tables of the findings schema are not generated.
