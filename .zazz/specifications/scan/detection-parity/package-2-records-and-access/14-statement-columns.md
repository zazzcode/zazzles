# 14 Which column a value meets in a SQL statement

Branch `scan-statement-columns`, base `stage` after package 1. Package 2, wave 1, lane B. Part of patterns 17, 19, 20 and 21.
Parent: [package 2](README.md) · [shared contract](../contract.md)

## 1. Capability

For a SQL statement that Code Scan can read, one shared reader says for each value put into it: which table, which column, whether the column is compared or written, and with which operator. It works for text with the value inside and for bound
parameters, in JavaScript, Python and PHP, for any driver.

## 2. Why

Three private readers exist: a template reader in JavaScript (`langjs/account.go:279-304`), regular expressions in PHP (`langphp/account_plain.go:124-238`, `authorization_plain.go:13-82`) and others in Python (`langpy/sql.go:112-147`). Each knows some forms, none reads bound parameters in `WHERE`, and each
family that needs a column has to write a fourth. Access to a record, written fields, weak password storage and account lookup all need the same fact.

## 3. Required reading

[Shared contract](../contract.md) · [scan design, facts](../../../../standards/scan-design.md#facts-are-true-of-the-lines-they-cite) · [SQL calls with no driver contract](../../../../../docs/scan/analysis/database-injection.md#sql-calls-with-no-driver-contract) · [when a fact may be sent](../../../../standards/decision-model-requests.md#keep-proven-facts-in-the-record). Code: `parse/sql_text.go` (whole file: pieces, recognition, placement), `langjs/sql_text_pieces.go`, `langpy/sql_text_follow.go`, `langphp/sql_text_follow.go`, and the three readers above.

## 4. Behavior

### 4.1 The reader

`parse.ReadStatement(pieces []SQLTextPiece) StatementFacts`. It takes the same pieces that the SQL text recognizer takes, so the three languages already have the input.

| Fact | Content |
| --- | --- |
| `Kind` | `select`, `insert`, `update`, `delete`, or empty |
| `Table` | Name of the one table, lower case, without quotes. Empty when there are several, or when it is a value |
| `Slots` | One for each hole and each placeholder, in order |
| `WhereComplete` | True when every part of the `WHERE` clause was read |
| `Conditions` | The parts of `WHERE` that are joined by `AND` at the top level: column, operator, slot number or constant. A part with `OR`, a function or a subquery is one condition with `unread` |
| `Selected` | Column names after `SELECT`, or `*` |

One slot:

| Field | Content |
| --- | --- |
| `Source` | Hole number, or placeholder with its position or name (`?`, `$1`, `%s`, `:name`, `%(name)s`, `@p1`) |
| `Role` | `compared`, `written`, `value_list` (inside `IN (…)`), `limit`, `identifier`, `text`, `unknown` |
| `Column` | The column, without its table prefix. Empty when not read |
| `Operator` | `=`, `<>`, `<`, `<=`, `>`, `>=`, `like`, `in`, `is`, or empty |
| `InQuotes` | Open. The placement reader that this named was [removed on 2026-12-28](../../../../learnings/detection-generalization/facts-in-requests.md#where-the-value-lands-in-sql-text-2026-11-26-removed-2026-12-28), because it was false for ordinary programs. Decide before the build whether this field is needed |

### 4.2 How it reads

- A tokenizer, not regular expressions: words, quoted names, text literals, numbers, placeholders, holes, symbols, comments. Then a small reader for the four statement kinds. It is linear in the length of the text.
- Keywords and quoting as the common SQL dialects agree. Where dialects differ, such as a backslash in a literal, the reader stops and reports `unknown`.
- A hole that can hold more than one value, such as a joined list of conditions, is `text`. Everything after it keeps its facts only when the quoting state is certain.
- **Placeholders to values.** Each language binds its own call form: the second argument as list, tuple, array or object; `bindParam`, `bindValue` and `bind_param`; `execute([...])`. This exists for the parameter slot of today's records. The new part is the position or name of each item. A list built at run time gives "position unknown".
- Nothing is concluded. The reader does not say that a condition limits anything, or that a column is sensitive.

### 4.3 Moving the three readers

`compareColumn`, `plainWrites`, `plainCompared`, `sqlWriteWhere` and the Python `storageWrite` patterns use `ReadStatement`, and their own patterns are removed. Results stay equal for what they read today. Where the new reader reads more, such as bound parameters in the PHP account check, the extra
result is **not** used in this change. Each family opens it in its own specification, with its measurement.

## 5. Design decisions

- **D-1. Tokenizer and four statements, no SQL library.** *Why:* the pieces have holes, which a real parser rejects, and a dependency for each dialect would be the upkeep this plan wants to avoid.
- **D-2. Conditions as a list, without a conclusion.** *Why:* three specifications that derived "limited" from syntax failed review. The model weighs the list.
- **D-3. Move the old readers now.** *Why:* otherwise there are four.

## 6. Cost and bounds

Linear in the text. At most 16 KB of text, 200 slots and 100 conditions; above that all facts are `unknown`, and no partial list is given. Nested parentheses up to 32. One read for each statement, kept with it.

## 7. Tests

- A table of statements in `parse`: each kind; schema prefix; quoted names in three styles; alias; `JOIN` (several tables: column read, table empty); `WHERE` with `AND`, `OR`, parentheses, `IN`, `LIKE`, `BETWEEN`, `IS NULL`; `INSERT … SELECT`; several rows; `ON CONFLICT … DO UPDATE SET`; `RETURNING`; `LIMIT ?`; comments; two statements in one text.
- The same forty statements written in JavaScript, Python and PHP with a hole and with each placeholder style: equal facts in the three languages.
- Hostile: 16 KB of open parentheses, of quotes, of `OR`; a statement cut in the middle; only holes.
- No crash on any input: a fuzz test of the Go tool chain with the statements as seeds, run for 30 seconds in the pull request and as a normal test on the seeds.
- Moved readers: their tests of today stay unchanged and green.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Equal facts for the same statement in the three languages | `TestStatementFactsParity` |
| AC-2 | What is not certain is `unknown`; no test statement gets a wrong column or table | `TestReadStatement` |
| AC-3 | Each old reader whose results are equal is gone; a reader whose result differs stays, with the difference listed | Their tests, `recorddiff` with zero differences |
| AC-4 | No request changes | `recorddiff --requests` |
| AC-5 | The read is linear: doubling the text at most doubles the steps, plus a fixed part | Step test |

## 9. Measurement

None. No record and no request changes.

## 10. Documents

[Code structure](../../../../standards/code-structure.md) if a new file rule is needed; a comment block in `parse/statement_facts.go` states what is read and what is not.

## 11. What stays specific, and why

No driver. The placeholder styles are those of SQL texts, not of drivers. The binding methods of PHP (`bindParam`, `bind_param`) belong to extensions that ship with the language. For an unknown driver with a bind call of its own, the position is unknown, and the record says so.

## 12. Out of scope

Using the facts in a family; schema files; stored procedures; query builders.

## 13. Size and change log

About 18 counted files.

- 2026-12-15 · Drafted.
- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
