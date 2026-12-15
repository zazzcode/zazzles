# 04 — Visible stops

Branch `scan-visible-stops`, base `scan-work-budget`. Wave 1, third. Patterns 8 and 37.
Parent: [plan](README.md) · [shared contract](contract.md)

## 1. Capability

Where the scanner stops following code, the report says where, why, and which operations lie behind that point. And it stops later:
helpers are followed as deep as the work budget allows.

## 2. Why

Python and PHP drop a command behind a fourth or fifth helper call without a word
([pattern 8](01-patterns.md#8-behind-the-helper-limit)). In the first round six known misses had this or a similar cause, and the report of the entry looked
clean. JavaScript shows a limit and does not say that a query sits behind it. A reader cannot tell "nothing there" from "not read".

## 3. Required reading

[Shared contract](contract.md) · [03](03-work-budget.md) · [scan design, facts](../../../standards/scan-design.md#facts-are-true-of-the-lines-they-cite) ·
[saved records](../../../standards/scan-design.md#saved-records-are-contracts). Code: `langjs/helper_flow.go:39-197`, `langjs/js_summary_witness.go`,
`langjs/call_index.go`; `langpy/calls.go:222-249`, `langpy/summary_witness.go:44-140`; `langphp/calls.go:727-760`, `langphp/summary_witness.go`,
`langphp/deserialization.go:108-130`; `judge/entry_context.go:33`; `analysis/report_entries.go`; `report/report.html:84`; the readers in
`agent/internal/codescan`.

## 4. Behavior

### 4.1 Depth follows the budget

- Helpers are followed up to eight calls deep in all three languages, as long as the budget of 03 and the limit on helper calls allow. The call
  limit becomes 256 for each entry in all three. Recursion is still not entered twice.
- A prepared plan or a closed summary is used at the limit, as today.
- Going deeper only adds. A call beyond today's depth is entered for the records inside it. Its value stays what it is today: the arguments combined, `unknown`, with the gap `work_limit`
  ([contract, rule 2](contract.md#1-invariants)). Calls within today's depth do not change.

### 4.2 Operation index

For every function of the repository, the index holds the operations written directly in its body and the functions it calls by a resolvable
name. It is built from syntax, once for each function, when the first stop asks for it.

- **Operation**: a call that the language package already recognizes as an operation, found by the callee and its import, without
  values. Each language lists its recognizers in one function `operationSites(module, fn)`. It reuses the tables of command, path, SQL text,
  outbound, deserialization, code, template, output, log and document database calls. It adds no new list.
- **Behind a function**: its own operations and those of the functions it calls, up to eight calls deep and at most 50 operations.

### 4.3 The stop record

`analysis.EntryPoint` gets an optional list `unfollowed`:

| Field | Content |
| --- | --- |
| `reason` | `call_depth`, `call_count`, `work_limit`, `recursion`, `function_value`, `unresolved_method`, `unknown_package`, `unsupported_statement` |
| `at` | Position of the call or statement where reading stopped |
| `operations` | Up to 50 items: kind, position. Empty means: none recognized there |
| `truncated` | True when more were found |

- A stop without operations is kept only when the call receives a value that depends on the request. Otherwise it would be noise.
- At most 100 stops for each entry; the rest are counted in one item.
- **It is not an entry gap.** `judge/entry_context.go:33` sends entry gaps with every record of the entry, so a new entry gap would
  change every request. `unfollowed` is saved and shown and is not sent.
- The gaps that exist today, such as `helper_call_limit`, stay where they are.
- The HTML report shows a section "Not followed" in the entry, with the reason in plain words and the operations as locations. The report header
  counts entries with operations that were not followed. SARIF gets nothing new.
- The Agent reader accepts and keeps the field. The work item packet shows it for the entry of the item. It creates no work item.

### 4.4 What a limit blocks

One rule for every family and language: a limit blocks a claim only when it lies on the way of the operand: on the value itself, on a helper
the value passes, or on a guard that the claim relies on. A limit elsewhere in the handler is listed and blocks only a Protected
outcome. The PHP deserialization reader therefore drops `php_loop_unresolved` from its unconditional list and uses
`parse.GapTouchesDependency`, as it does for calls (`langphp/deserialization.go:110-124`). No other family changes; the pull request shows
the table of families that was checked.

## 5. Design decisions

- **D-1. A saved field, not a finding.** *Why:* an operation that was not reached has no source, no value and no guard. A record without
  them could not be judged and would fill Review. *Rejected:* one Review record for each operation.
- **D-2. The index comes from syntax.** *Why:* it must work exactly where the value flow stopped.
- **D-3. Depth eight.** *Why:* plain chains beyond eight were not seen. The budget, not the depth, is the real limit.

## 6. Cost

| Walk | Cost | Bound | At the bound |
| --- | --- | --- | --- |
| Index of one function | its syntax nodes, once | files of at most 2 MiB, as today | the file is skipped as today |
| Operations behind a function | functions reached, each once for a question | 8 levels, 200 functions, 50 operations | `truncated` |
| Deeper helpers | the budget of 03 | the budget | stop record `work_limit` |

Requests to the model: none for the stop records. Deeper helpers add records of existing kinds; the offline comparison counts them.

## 7. Tests

| Form | JavaScript/TypeScript | Python | PHP |
| --- | --- | --- | --- |
| Command, SQL and file read behind 4, 6 and 8 helpers, with a branch, a loop and a `with` or `try` in the last one | record | record | record |
| The same behind 12 helpers | `unfollowed` with the operation | same | same |
| A helper chain whose result the caller ignores | `unfollowed` or record, never nothing | same | same |
| Recursion with a command in the body | record from the first round | same | same |
| A chain without operation and without request value | no stop record | same | same |
| Safe: the chain passes a number conversion | not a finding for a wrong reason; the gap shows | same | same |
| A loop that does not touch the operand, before a deserialization call | no such block today; unchanged | unchanged | claim is judged |
| A loop that builds the operand | limit on the record | same | same |

Also: saved reports without the field load in both readers; a report with it loads in both; digests of all requests of entries with stops equal
those before, when the record itself did not change.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | The rows of pattern 8 in the parity table have no `now` | `TestParity` |
| AC-2 | An operation behind a stop is named with kind and position in JSON and HTML, in three languages | Package and report tests |
| AC-3 | `unfollowed` is not in any request | Test on the built request |
| AC-4 | Both readers accept old and new reports | Reader tests in `scan/internal/analysis` and `agent/internal/codescan` |
| AC-5 | No record is lost, and none moves toward Protected | Test with the change off and on, `recorddiff` |
| AC-6 | Records added by deeper helpers on all saved applications: at most 5% for each application, or explained one by one | `recorddiff` |
| AC-7 | Limits of the [contract](contract.md#2-performance) hold | Steps, times, sizes |

## 9. Measurement

New judged records and the changed PHP deserialization records are judged once; at most 60 requests. Standard pass rule.
If AC-6 fails because of repeated records for one operation, lower the depth to six and record it; do not filter records.

## 10. Documents

[Interpreting results](../../../../docs/scan/interpreting-results.md): what "Not followed" means. Findings schema page and JSON schema.
[Python](../../../../docs/scan/python-support.md) and [PHP support](../../../../docs/scan/php-support.md): depth and budget.
[Code Scan evidence for agents](../../../../docs/agent/code-scan-evidence.md): how to read the field, with the installed copy and its install test.

## 11. Size

About 45 counted files, with the two readers, the schema and the documents. If it passes the warning limit, split the
report part and the Agent reader into a second pull request on top; the saved field and both validations stay together.

## 12. What stays specific, and why

Nothing new. The operation index reuses the tables of the language packages. For a call into an unknown package that receives a request value, the
stop says `unknown_package` with the package name and no operation kind, so the reader sees it. That reason is added to the list in 4.3; such stops
count toward the same limits.

## 13. Out of scope

Following functions as values, loops and methods: [06](06-functions-and-elements.md), [07](07-bindings-and-objects.md).

## 14. Change log

- 2026-12-15 · Drafted.
