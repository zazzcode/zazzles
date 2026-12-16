# 04 Visible stops

Branch `scan-visible-stops`, base `scan-loop-elements`. Package 1, wave 4, first. Pattern 8.
Parent: [package 1](README.md) · [shared contract](../contract.md)

## 1. Capability

Where the scanner stops following code, the report says where, why, and which operations lie behind that point. And it stops later:
helpers are followed as deep as the allowance of the work budget for new following allows.

## 2. Why

Python and PHP drop a command behind a fourth or fifth helper call without a word
([pattern 8](../01-patterns.md#8-behind-the-helper-limit)). In the first round six known misses had this or a similar cause, and the
report of the entry looked clean. JavaScript shows a limit and does not say that a query sits behind it. A reader cannot tell
"nothing there" from "not read".

## 3. Required reading

[Shared contract](../contract.md) · [03](03-work-budget.md) ·
[scan design, facts](../../../../standards/scan-design.md#facts-are-true-of-the-lines-they-cite) ·
[saved records](../../../../standards/scan-design.md#saved-records-are-contracts). Code: `langjs/helper_flow.go:39-197`,
`langjs/js_summary_witness.go`, `langjs/call_index.go`; `langpy/calls.go:222-249`, `langpy/summary_witness.go:44-140`;
`langphp/calls.go:727-760`, `langphp/summary_witness.go`; `judge/entry_context.go:33`; `analysis/report_entries.go`;
`report/report.html:84`; the readers in `agent/internal/codescan`.

## 4. Behavior

### 4.1 Depth follows the budget

- Helpers are followed up to eight calls deep and up to 256 calls for each entry, in all three languages. Recursion is still not
  entered twice.
- **A call that today's walk does not enter is new following**, whatever the reason today: depth (3 in JavaScript and Python, 4 in
  PHP), call count (24 in JavaScript and Python, `langpy/calls.go:229`), or the prepared plan used instead. It is entered only inside a
  followed region of [03](03-work-budget.md), for the records inside it. Its value stays what it is today: the prepared plan or
  summary where one applies, else the arguments combined, `unknown`, with the gap `work_limit`
  ([contract, rule 1.2](../contract.md#1-invariants)). Calls that today's walk enters do not change.

### 4.2 Operation index

For every function of the repository, the index holds the operations written directly in its body and the functions it calls by a
resolvable name. It is built from syntax, once for each function, when the first stop asks for it.

- **Operation**: a call that the language package already recognizes as an operation, found by the callee and its import, without
  values. Each language lists its recognizers in one function `operationSites(module, fn)`. It reuses the tables of command, path, SQL
  text, outbound, deserialization, code, template, output, log and document database calls. It adds no list.
- **Behind a function**: its own operations and those of the functions it calls, up to eight calls deep and at most 50 operations.

### 4.3 The stop record

`analysis.EntryPoint` gets an optional list `unfollowed`:

| Field | Content |
| --- | --- |
| `reason` | `call_depth`, `call_count`, `work_limit`, `recursion`, `function_value`, `unresolved_method`, `unknown_package`, `unsupported_statement` |
| `at` | Position of the call or statement where reading stopped |
| `operations` | Up to 50 items: kind, position. Empty means: none recognized there |
| `package` | For `unknown_package`: the package name and member path. No operation kind |
| `truncated` | True when more were found |

- A stop without operations is kept only when the call receives a value that depends on the request. Otherwise it would be noise.
- At most 100 stops for each entry; the rest are counted in one item.
- Every later specification that skips new code because the allowance of 03 is used up writes a stop with reason `work_limit`.
- **It is not an entry gap.** `judge/entry_context.go:33` sends entry gaps with every record of the entry, so a new entry gap would
  change every request. `unfollowed` is saved and shown, not sent.
- The gaps that exist today, such as `helper_call_limit`, stay where they are.
- The HTML report shows a section "Not followed" in the entry, with the reason in plain words and the operations as locations. The
  report header counts entries with operations that were not followed. SARIF gets nothing new.
- The Agent reader accepts and keeps the field. The work item packet shows it for the entry of the item. It creates no work item.

## 5. Design decisions

- **D-1. A saved field, not a finding.** *Why:* an operation that was not reached has no source, value or guard. A record without them
  could not be judged and would fill Review. *Rejected:* one Review record for each operation.
- **D-2. The index comes from syntax.** *Why:* it must work exactly where the value flow stopped.
- **D-3. Depth eight.** *Why:* plain chains beyond eight were not seen. The budget, not the depth, is the real limit.

## 6. Cost

| Walk | Cost | Bound | At the bound |
| --- | --- | --- | --- |
| Index of one function | its syntax nodes, once | files of at most 2 MiB, as today | the file is skipped as today |
| Operations behind a function | functions reached, each once for a question | 8 levels, 200 functions, 50 operations | `truncated` |
| Deeper helpers | the allowance of 03 | the allowance | stop record `work_limit` |

Requests: none for the stop records. Deeper helpers add records of existing kinds; the offline comparison counts them.

## 7. Tests

| Form | JavaScript/TypeScript | Python | PHP |
| --- | --- | --- | --- |
| Command, SQL and file read behind 4, 6 and 8 helpers, with a branch, a loop and a `with` or `try` in the last one | record | record | record |
| The same behind 12 helpers | `unfollowed` with the operation | same | same |
| A helper chain whose result the caller ignores | `unfollowed` or record, never nothing | same | same |
| 30 sibling helper calls, each with a command inside | records for all 30; values of calls 25 to 30 as today | same | same |
| A handler whose deep helpers use up the allowance, with a direct command at its end | the command's record as today; `unfollowed` with `work_limit` | same | same |
| Recursion with a command in the body | record from the first round | same | same |
| A chain without operation and without request value | no stop record | same | same |
| Safe: the chain passes a number conversion | not a finding for a wrong reason; the gap shows | same | same |
| A call into an invented package that receives a request value | stop `unknown_package` with the package name | same | same |

Also: saved reports without the field load in both readers; a report with it loads in both; digests of all requests of entries with
stops equal those before when the record itself did not change.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | The rows of pattern 8 in the parity table have no `now` | `TestParity` |
| AC-2 | An operation behind a stop is named with kind and position in JSON and HTML, in three languages | Package and report tests |
| AC-3 | `unfollowed` is not in any request | Test on the built request |
| AC-4 | Both readers accept old and new reports | Reader tests in `scan/internal/analysis` and `agent/internal/codescan` |
| AC-5 | No record is lost, and none moves toward Protected | Test with the change off and on, `recorddiff` |
| AC-6 | Records added by deeper helpers on all saved applications: at most 5% for each application, or each one explained | `recorddiff` |
| AC-7 | The allowance of 03 is not used up on any saved application; time and size limits of the [contract](../contract.md#2-performance) hold | Steps, times, sizes |
| AC-8 | 30 sibling helper calls at depth 1, each returning a request value: the 25th to 30th keep today's value; records inside them are added | Package tests, three languages |

## 9. Measurement

New judged records: at most 30 requests, standard pass rule. If AC-6 fails because of repeated records for one operation, lower the
depth to six and record it; do not filter records.

## 10. Documents

[Interpreting results](../../../../../docs/scan/interpreting-results.md): what "Not followed" means. Findings schema page and JSON
schema. [Python](../../../../../docs/scan/python-support.md) and [PHP support](../../../../../docs/scan/php-support.md): depth and
budget. [Code Scan evidence for agents](../../../../../docs/agent/code-scan-evidence.md): how to read the field, with the installed copy
and its install test.

## 11. Size

About 40 counted files, with the two readers, the schema and the documents. If it passes the warning limit, split the report part and
the Agent reader into a second pull request on top; the saved field and both validations stay together.

## 12. What stays specific, and why

Nothing new. The operation index reuses the tables of the language packages.

## 13. Out of scope

Following functions as values and methods: [06](06-functions-and-elements.md), [07](07-bindings-and-objects.md). One rule for limits
that lie away from the operand, such as a loop before a PHP deserialization call (pattern 37): cut from this plan.

## 14. Change log

- 2026-12-15 · Drafted.
- 2026-12-15 · Review 1: deeper helpers spend from the reserve only; the PHP deserialization rule is cut; base is 06a.
- 2026-12-15 · Review 2: every call that today's walk does not enter is new following, also by call count.
