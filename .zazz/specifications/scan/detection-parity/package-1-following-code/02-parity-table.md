# 02 Parity table and record comparison

Branch `scan-parity-table`, base `stage`. Package 1, wave 1. Tests and one developer tool; no change in the scanner.
Parent: [package 1](README.md) · [shared contract](../contract.md)

## 1. Capability

One test table shows, for every pattern of the [catalog](../01-patterns.md) and every language, what Code Scan finds today. A known
loss is a row that says so. Each later specification turns its rows green. A small tool compares the records of two scans, so that
"no record lost" is a command and not a reading exercise.

## 2. Why

Parity is a claim about three languages at once, and no test states it today. The comparison that guarded the last fixes is a private
script outside the repository; a separate session cannot rely on it.

## 3. Required reading

[Shared contract, sections 3 and 4](../contract.md#3-tests) · [testing](../../../../standards/testing.md) ·
[code structure](../../../../standards/code-structure.md) · [patterns](../01-patterns.md) · `scan/internal/pipeline/mixed_test.go`
(`writeFixture`, `Analyze`) · `tools/testselect` (how CI picks tests) · `scan/internal/judge/trace.go:89` (`Preview`)

## 4. Behavior

1. **Table.** `scan/internal/pipeline/parity_test.go`, rows in `parity_rows_test.go`, split by pattern group when a file passes 600
   lines. One row:

   | Field | Meaning |
   | --- | --- |
   | `pattern` | Number in the catalog |
   | `form` | Short name of the form, the same in each language |
   | `lang` | `js`, `ts`, `py`, `php` |
   | `files` | Synthetic sources. A helper builds the usual one-handler application around a body |
   | `case` | `vulnerable`, `safe` or `unclear` |
   | `want` | The operations: kind, sink line, source texts, and for an unclear case the gap kinds that must be on the record |
   | `now` | Set only while a loss is known: what is found today and the specification that fixes it |

2. **Meaning of `now`.** The test compares today's result with `now` and fails when they differ, in either direction. A change that
   fixes a row removes `now` in the same pull request, and an accidental fix or a new loss is noticed.
3. **Not a form.** A form that a language lacks is a row in a second small list with its reason: PHP has no promise, Python has no
   fallthrough. The test fails when a pattern has neither rows nor a reason for a language.
4. **First content.** Rows of patterns 1 to 9, 12 to 15, 29, 38 and 39 from the catalog's examples, each with a safe and an unclear
   case. Pattern 11 gets rows of the `if` form with at most 16 optional filters, which finish today in every language. Other forms
   take up to 12 seconds at 16 today (`try`, a loop, an unresolved call before unrelated `if`; see the table of
   [03](03-work-budget.md#times-of-the-forms-today)); they and the hostile sizes belong to 03. Later specifications add the rows of their own patterns.
5. **Register of specific entries.** `scan/internal/analysispacks/testdata/specific_entries.json` holds the table of
   [specific code](../specific-code.md): purpose, language, name, file, the literal that names it, and the reason to stay or the
   specification that replaces it. The header holds the total. Only the test reads the file; it is not part of the scanner.
   `TestSpecificEntries` checks three things:
   - Each entry's literal still occurs in its file.
   - The total equals the header.
   - **Unregistered names.** The test parses the non-test Go files of `scan/internal/langjs`, `langpy`, `langphp` and `analysispacks`
     with `go/ast`. It collects every string literal that is compared with `==` or `!=`, used as a `case` label, or passed to
     `strings.HasPrefix`, `TrimPrefix` or `Cut`, together with an expression whose last name is in a list written in the test. The
     list holds the names that carry an import or a qualified callee today (for example `module`, `q`, `qualified`, `pkg`); the
     implementer completes it by reading the code and states it in the pull request. Literals of the standard library of each
     language (a list in the test, from the language reference) and syntax words are removed. Every remaining literal must be in the
     register.
   - Limit, stated in the test's comment: a comparison through a name outside the list is not seen. The reviewer reads new
     comparisons in each pull request.
6. **Invented names.** A helper builds sources whose framework, driver and ORM names occur nowhere in `scan/` outside tests, and a
   test checks that condition. First rows: a SQL client, an ORM and a web framework with invented names in the three languages, with
   today's results in `now`.
7. **Comparison tool.** `go run ./tools/recorddiff OLD NEW`, where each side is a `findings.json` or a folder with one folder for each
   application. It matches records by entry name and place, kind, and sink file and span, never by ID. It prints for each application:
   entries, records, lost, new and changed, and for a changed record the fields that differ. Options: `--json`; `--accept-folded` (a
   lost field validation record is accepted when a new or existing query record of the same entry has the same source);
   `--match-handler` (entries are matched by the position of their handler, for the renamed entries of 13a;
   entries that share a handler are paired in report order, and the pairing is printed); `--max N`
   lines for each group. Exit code 1 when a record is lost.
8. **Request sizes.** `recorddiff --requests` compares request digests and sizes by family and language, from a preview of each
   record. It sends nothing. `tools/` cannot import `scan/internal`, so the preview (`Preview`, `judge/trace.go:89`) is a developer flag of
   the scanner that is left out of `--help`.

## 5. Limits and performance

- The table runs in one Go test with subtests; each row scans its own temporary folder. Budget: 60 seconds for the package without
  `-race`; above that the rows split by language into parallel subtests.
- `recorddiff` reads each file once and keeps a map of records. Linear in records. Files up to 512 MiB.

## 6. Code places

| Path | Change |
| --- | --- |
| `scan/internal/pipeline/parity_test.go`, `parity_rows_test.go` | New |
| `scan/internal/analysispacks/testdata/specific_entries.json`, `specific_entries_test.go` | New |
| `tools/recorddiff/` (`main.go`, `compare.go`, `compare_test.go`) | New |
| `tools/testselect` | Only if its rules need the new package; check with its own test |
| `docs/contributing.md` | How to run both |
| `.zazz/standards/testing.md` | One paragraph: a detection change updates the parity table |

## 7. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Every pattern of section 4.4 has rows or a written reason for each of the three languages | `TestParityTableIsComplete` |
| AC-2 | Today's results equal the `now` values; a wrong value fails with pattern, form and language in the message | `TestParity`, `TestParityRowMismatch` |
| AC-3 | The pull request lists the slowest ten rows with their times; no test asserts on time ([testing, section 6](../../../../standards/testing.md#6-concurrency)). From 03 on, each row also asserts a step bound | Pull request; step assertions added by 03 |
| AC-4 | `recorddiff` reports lost, new and changed records and exits with 1 on a loss: equal reports, one lost, one new, one changed field, a moved line with equal span text, a folded validation record, two records with equal keys, a renamed entry with `--match-handler`, an unreadable file | `tools/recorddiff` tests |
| AC-5 | The register holds every name the test of 4.5 finds, and its total matches | `TestSpecificEntries` |
| AC-6 | Invented names do not occur in scanner code | `TestInventedNames` |
| AC-7 | No Go file under `scan/` outside `_test.go` changes, apart from the developer flag for request previews (section 4, point 8) | `git diff --stat` in the pull request |
| AC-8 | No fixture has a name from an application or a comment that gives the answer away | Review |

## 8. What stays specific, and why

Nothing new. The register makes the specific code visible and countable.

## 9. Measurement

None with the model. The lead runs `recorddiff` on two equal scans of every saved application. Pass: zero differences.

## 10. Out of scope

Changing what the scanner finds. Judged comparisons.

## 11. Change log

- 2026-12-15 · Drafted.
- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
