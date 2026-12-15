# 02 — Parity table and record comparison

Branch `scan-parity-table`, base `stage`. Wave 1, first. Tests and one developer tool; no change in the scanner.
Parent: [plan](README.md) · [shared contract](contract.md)

## 1. Capability

One test table shows, for every pattern of the [catalog](01-patterns.md) and every language, what Code Scan finds today. A known loss is a
row that says so. Each later specification turns its rows green. A small tool compares the records of two scans, so that
"no record lost" is a command and not a reading exercise.

## 2. Why

Parity is a claim about three languages at once, and no test states it today. Tests live in three packages and use
different forms. The comparison that guarded the last fixes is a private script outside the repository; a separate session
cannot rely on it.

## 3. Required reading

[Shared contract §3 and §4](contract.md#3-tests) · [testing](../../../standards/testing.md) · [code structure](../../../standards/code-structure.md) ·
[patterns](01-patterns.md) · `scan/internal/pipeline/mixed_test.go` (`writeFixture`, `Analyze`) · `tools/testselect` (how CI picks tests) ·
`scan/internal/judge/trace.go:89` (`Preview`)

## 4. Behavior

1. **Table.** `scan/internal/pipeline/parity_test.go` with its rows in `parity_rows_test.go`, split by pattern group when a file grows
   past 600 lines. One row:

   | Field | Meaning |
   | --- | --- |
   | `pattern` | Number in the catalog |
   | `form` | Short name of the form, the same in each language |
   | `lang` | `js`, `ts`, `py`, `php` |
   | `files` | Synthetic sources. A helper builds the usual one-handler application around a body |
   | `case` | `vulnerable`, `safe` or `unclear` |
   | `want` | The operations: kind, sink line, source texts, and for an unclear case the gap kinds that must be on the record |
   | `now` | Set only while a loss is known: what is found today and the specification that fixes it |

2. **Meaning of `now`.** The test checks the result of today against `now` and fails when it differs, in either direction. So a later
   change that fixes a row must remove `now` in the same pull request, and an accidental fix or a new loss is noticed.
3. **Not a form.** A form that a language lacks is a row in a second small list with its reason: PHP has no promise, Python has no
   fallthrough. The test fails when a pattern has neither rows nor a reason for a language.
4. **First content.** The rows of patterns 1 to 9, 11 to 15 and 29, from the catalog's examples, each with a safe and an unclear case.
   Later specifications add the rows of their own patterns.
5. **Register of specific entries.** `scan/internal/analysispacks/testdata/specific_entries.json` holds the table of [specific code](specific-code.md): purpose,
   language, name, file, reason to stay or the specification that replaces it. A test checks three things: each entry still occurs in its file; each
   comparison of an import or package name with a literal in `scan/` outside tests is in the register; and the total equals the number in the
   file's header. A pull request that adds or removes an entry changes the number, so the reviewer sees it. Only the test reads the file. It is not
   part of the scanner.
6. **Invented names.** The table has a helper for sources whose framework, driver and ORM names exist nowhere in `scan/` outside tests, and a test
   for that condition. First rows: a SQL client, an ORM and a web framework with invented names in the three languages, with the results of today
   in `now`.
7. **Comparison tool.** `tools/recorddiff`: `go run ./tools/recorddiff OLD NEW`, where each side is a `findings.json` or a folder with
   one folder for each application. It matches records by entry name and place, kind, and sink file and span, and never by ID.
   It prints for each application: entries, records, lost, new and changed, and for a changed record the fields that differ. Options:
   `--json`, `--accept-folded` (a lost field validation record is accepted when a new or existing query record of the same entry has the
   same source) and `--max N` lines for each group. Exit code 1 when a record is lost.
8. **Request sizes.** `recorddiff --requests` compares request digests and sizes by family and language, from a preview of each record.
   It sends nothing. When the preview cannot be built outside `scan/`, the option moves to a developer flag of the scanner that is left
   out of `--help`, and this file records it.

## 5. Limits and performance

- The whole table runs in one Go test with subtests. Each row scans its own temporary folder. Budget: 60 seconds for the package on
  the reference machine without `-race`; above that the rows are split by language into parallel subtests.
- `recorddiff` reads each file once and keeps a map of records. Cost: linear in records. Files up to 512 MiB.

## 6. Code places

| Path | Change |
| --- | --- |
| `scan/internal/pipeline/parity_test.go`, `parity_rows_test.go` | New |
| `scan/internal/analysispacks/testdata/specific_entries.json`, `specific_entries_test.go` | New |
| `tools/recorddiff/` (`main.go`, `compare.go`, `compare_test.go`) | New |
| `tools/testselect` | Only if its rules need the new package; check with its own test |
| `docs/contributing.md` | How to run both |
| `.zazz/standards/testing.md` | One paragraph: a detection change updates the parity table |

## 7. Tests

- The table itself. For each of patterns 1 to 9 at least one JavaScript, Python and PHP row.
- A unit test of the table logic: a row whose `now` is wrong fails with a message that names the pattern, form and language.
- `recorddiff`: equal reports, one lost, one new, one changed field, a moved line with equal span text, a folded validation record,
  two records with equal keys, an unreadable file.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Every listed pattern has rows or a written reason for each of the three languages | `TestParityTableIsComplete` |
| AC-2 | Results of today equal the `now` values; a wrong value fails with pattern, form and language in the message | `TestParity`, `TestParityRowMismatch` |
| AC-3 | `recorddiff` reports lost, new and changed records and exits with 1 on a loss | `tools/recorddiff` tests |
| AC-6 | The register holds every specific entry. Adding an unregistered package name to a language package fails the test | `TestSpecificEntries` |
| AC-7 | Invented names do not occur in scanner code | `TestInventedNames` |
| AC-4 | No Go file under `scan/` outside `_test.go` changes | `git diff --stat` in the pull request |
| AC-5 | No fixture has a name from an application or a comment that gives the answer away | Review |

## 9. What stays specific, and why

Nothing new. The register makes the specific code visible and countable.

## 10. Measurement

None with the model. The lead runs `recorddiff` on two equal scans of every saved application and reports zero differences.

## 11. Out of scope

Changing what the scanner finds. Judged comparisons.

## 12. Change log

- 2026-12-15 · Drafted.
