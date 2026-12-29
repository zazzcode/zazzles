# SQL and NoSQL judgment

[Architecture overview](README.md#overview) · [How a status is decided](decisions.md)

This page owns how database calls become records, which evidence goes into their requests, and where the code stands. The questions, the outcomes
and the rules for observations are in [database injection](../../docs/scan/analysis/database-injection.md). The contract is
[SQL/NoSQL judgment](../specifications/scan/sql-nosql-judgment.md). Name the database in every record and text: "MongoDB, through Mongoose",
not "NoSQL" alone ([rule](../standards/scan-design.md#name-the-database)).

## Data flow

There are three ways to a database record. Each has its own request, and the contract on the record chooses it.

| Way | Recognized by | Contract |
| --- | --- | --- |
| Driver contract | A verified binding of driver, object or model | One for each driver or API, in `analysispacks/contracts.go` and `nosql.go` |
| [Native MongoDB calls](#database-package-operations-native-mongodb-driver) | The package that the receiver comes from | `mongodb-document-query-v1` |
| [SQL statement text](#sql-statement-text-records) | An argument that is SQL text | `sql-text-v1` |

The protocol of each way is in the [analyzer table](analysis-packs.md#current-implementation-status).

For records with a driver contract:

- **Contract.** The verified import, constructor and operation choose the library contract. It is sent as `api_model`, apart from the source. An
  unknown driver never borrows the contract of another one.
- **Completeness.** The language adapter records which roles the claim needs, which evidence exists, which gaps block and which only limit the
  coverage. In JavaScript `langjs/checks.go` and `automatic_queries.go` assemble this from the source, without a requirements file.
- **Wrappers and conditions.** `langjs/query_evidence.go` decides which gaps the supplied source already answers, such as a native string operation or
  a conditional value. An unresolved wrapper and a missing definition that matters stay blockers.
- **Types.** `langjs/query_constraints.go` records each alternative of a conditional value. It calls an alternative numeric only for number literals and
  for a native `Number` call that nothing shadows. A conversion in one branch says nothing about the other one.

Raw gaps stay on the record. Source and comments are untrusted data; only the contract and the notes are written by the scanner.

### Facts about constructed PHP SQL operands

`langphp/sql_facts.go` states facts about the operands of a constructed PHP SQL text. Their codes and notes are in
`scan/internal/guidelines/facts.md`:

| Code | Stated when the operand is |
|---|---|
| `escaped_in_quoted_literal` | `mysqli_real_escape_string` on the connection of the query, alone in a single-quoted SQL literal |
| `hash_hex_result` | A one-argument `md5` or `sha1` in the same position |
| `integer_conversion_result` | `(int)` or `intval` of one argument, compared, listed or a row count, or inside a single-quoted literal |
| `digit_pattern_value` | A request element read first in a block that runs only when a native `preg_match` of `^\d+$` or `^[0-9]+$` accepted it; same positions |

- **A fact decides nothing.** The judge reads it with the code. No verdict, suppression or policy uses it.
- **A source pattern, not the flow.** A join of two branches keeps one branch's text and an unresolved call adds no dependency,
  so a fact read from the flow was false again and again. The rule reads the syntax tree and allows only what it names:
  - the sink is `mysqli_query` with two positional arguments, a direct call of the built-in: no namespace or import in the file,
    and no declaration of that name in any scanned file. The same holds for every other call the rule allows;
  - the text is written in the call, or in the statement just before it, with literals, variables and concatenation only;
  - each operand is the call itself, or a variable whose last write is one. Both stand in one unbroken run of assignments that
    run no code of the program. After the first operand is written, only operands are written;
  - every alternative of a conditional is the same kind of call, or the empty string; an integer has no alternative;
  - after the first operand only operands are written, or `true`, `false`, `null` and integers, which are safe in any position;
  - names that share a value through a reference end on the last value written to any of them, and every operand value is safe
    in quotes. So after the last write of an integer or digit operand, which may stand bare, only integers, booleans and null
    may be written. This holds whatever made the reference, so it needs no search for one;
  - escape and query use one connection: the same variable, or the same literal key of `$GLOBALS`, not written between;
  - `sql_operand_text.go` knows every token. The statement is one `SELECT`, `INSERT`, `UPDATE`, `DELETE` or `REPLACE`; each
    operand is compared, assigned or listed in `VALUES` or `IN`; a bare integer may also follow `LIMIT` or `OFFSET`, and stands apart
    from a sign, digit, point or letter. A function call, backslash, double quote, comment, variable,
    character set introducer, byte outside ASCII or second statement fails.
- **Program conditions.** No fact is stated when any file under the scanned root, whatever its extension and including
  `vendor/`, names an error handler or tick function (also as part of a longer string), declares `__destruct`, `__toString` or
  `ArrayAccess` methods, redefines a function, or holds `SET NAMES`, a character set or a change of `sql_mode`; when the tree is
  over 256 MiB; when a PHP file cannot be parsed; or when a scanned file takes one of the variables by reference with `&$name`.
- **All or nothing.** Facts are stated only when every operand has one. Never stated as unknown: in an experiment a fact that
  said `not established` made the judge doubt a true finding.
- **Text per record.** The PHP guideline and the `php-mysqli-v1` contract say that an escaped value remains a finding, and that a
  cast or type check does not make a statement safe. In the request of a record with one of these facts, and in no other,
  `guidelines/facts.go` replaces those sentences: they would contradict the fact. Every other PHP SQL request is the same as
  without this feature.

**Limits.** The rule cannot see code outside the scanned root (an extension, a library installed elsewhere, `eval` of text made
at run time), a handler or setting whose name is put together from smaller pieces, a character set or SQL mode set by the server or
by text put together at run time, or a trigger of the database. The `escaped_in_quoted_literal` note the judge reads does not repeat
these conditions. The statement is taken to run on MySQL or MariaDB. Methods (`$db->query`), PDO, SQLite3, PostgreSQL, floats and
bound parameters have no fact.

What the facts gained and what was not tested is in the [results](../evaluation/detection-generalization-results/17.md).

### Database package operations (native MongoDB driver)

A call whose receiver derives from a database client package is recorded by **package origin**, not by a list of driver forms.
`langjs/package_origin.go` searches backwards from the callee: a name to its definitions and assignments, a member to the value it
is read from, a call to what a function of the repository returns or else to the value whose method it is, a parameter to the
arguments at its calls, `this.x` to the class or constructor function, an import to the package. `storePackages` maps a package to
its query language; `mongodb` is the one entry. The result is a may-fact (one definition path exists) and it is the record's
`sink_binding` evidence.

- **Additive.** The flow treats the call as before. Class methods, loop iterables, renamed destructured properties and closure
  arguments are walked on a copy of the flow that keeps only these records. Nothing runs unless a file names a table package.
- **Limits left to the model.** For these records the scanner's reading limits move from blockers to coverage and are listed in
  `completeness.judged_limits` (`judgeStoreLimits`); such a record is never Protected. An entry chain that is not established and a walk that was cut
  stay blockers.
- **Its own request** (`judge/document_operation.go`, selected by contract
  `mongodb-document-query-v1` only). It asks two questions: what the call is, and whether an input exists that changes the operation beyond
  what the code lists. How the answers become a status is in [stored documents](decisions.md#native-mongodb-calls-and-stored-documents).
- **Entries** it relies on: a Next.js route helper that passes its parameter on; an Express app passed to another module;
  handlers that are methods of constructed objects.

What a native MongoDB request contains:

| Part | Content | Sent |
| --- | --- | --- |
| `query_language` | What MongoDB does with objects, operators, pipelines, patterns and names | Always |
| `entry` | What a request value can be when the handler reads it | For Express and Next.js |
| `call`, `receiver_path` | The call, and how its receiver is defined, from the package import on | Always |
| `request_values` | The request values that reach the call | Always |
| `source` | The handler and the functions that the values pass through, and the module-level definitions that they use. At most ten definitions and 3,000 bytes of them (`langjs/referenced_definitions.go`) | Always; definitions when there are any |
| `scanner_facts` | Observations about lines of the source, at most six | Only when the scanner could state one |

**Scanner facts.** `langjs/document_operand_facts.go` and the files next to it look for code that a model easily misreads: a check that tests another
value or does not leave the function, a converted copy, a `catch` without an exit, a value inside an aggregation expression, a value that comes
unconverted from the request body or `JSON.parse`. Each fact cites its line and says what stands there, where the value comes from, what the sentence
does not cover, or a fixed rule of JavaScript, JSON or MongoDB. It never says that the call is safe, and no policy reads it. When the scanner cannot
prove a sentence for exactly this code, it states none. A record without a fact keeps its request byte for byte. The forms and the rule for their
wording are in [database injection](../../docs/scan/analysis/database-injection.md#native-mongodb-driver-operations). The facts are saved as role
`document_operand_facts`.

MarsDB records are different: `langjs/document_operand_types.go` proves fixed equality keys with scalar values and sends that as a fact of the NoSQL
family. A vulnerable answer against it stays in Review.

The results are in [the evaluation](../evaluation/detection-generalization-results/19.md) and
[the learnings](../learnings/detection-generalization/database-package-operations.md). A wording is measured for each model.

**Limits.** JavaScript and TypeScript only. One package. A sanitizer the model misreads is still reported. PyMongo and the PHP
MongoDB library are not read.

<a id="sql-statement-text-records"></a>

### SQL statement text records (no driver contract)

A call that no SQL driver contract records is recorded when one of its arguments is SQL statement text and a request,
stored or session value reaches the call ([specification 21](../specifications/scan/detection-generalization/21-sql-text-records.md)).
No driver, package or method is named in scanner code or in the request, so a new driver needs no change.

- **One shared test.** `parse.SQLStatementText` decides whether the pieces an argument evaluates to are statement text
  (`parse/sql_text.go`). It does not say where a value lands: the model reads the quotes in the source
  ([why](../learnings/tried-and-dropped.md)). The language hooks turn syntax into `parse.SQLTextPiece` values after the contract paths run.
  JavaScript uses `langjs/sql_text_record.go` and `sql_text_pieces.go`. Python uses `langpy/sql_text.go`
  and `sql_text_follow.go`. In both, `source_file.go` gives the syntax answers from which
  `parse.AttachSQLTextSource` (`parse/sql_text_source.go`) slices the source that is sent.
  PHP reads pieces in `langphp/sql_text_pieces.go` and `sql_text_follow.go`,
  tracks statements in `sql_text_record.go` and builds records and excerpts in `sql_text_emit.go`.
- **Additive.** A record a contract makes keeps its record and request byte for byte and gains no second record. The
  JavaScript records made only because a method is named `query` take the new contract when their argument is
  statement text.
- **Record.** Kind `sql_query_candidate`, contract `sql-text-v1` (`analysispacks/sql_text.go`), slots `sql_text` and
  `sql_parameters`. The recorder attaches the source excerpts; the judge reads no file.
- **Its own request** (`judge/sql_text_operation.go`, selected only by that contract):
  SQL notes, an entry note, the call, the values, the statement reading and the source. Two closed questions,
  `operation` and `request_control`. Values read back from a session or a database are sent apart, as `stored_values`. An operation
  reached through calls of the project names them in `reached_through`, each a place in the supplied source, and its
  excerpts follow that order: two calls of one function are two questions (`CandidateUse.CallPath`). The policy is in
  [how a status is decided](decisions.md#native-mongodb-calls-and-stored-documents).

The results are in [the learnings](../learnings/detection-generalization/sql-driver-independence.md).

**Limits.** A helper called by a helper, comprehension or `map`-built lists, a statement prepared and run in one chained
expression and a variable assigned in an included PHP file are not followed. A JavaScript tagged template needs its tag
function in the scanned source for a finding.

## Questions and policy with a driver contract

SQL asks `validation`, `protection` and `injection_protection`. NoSQL also asks `all_paths_protected` and four coverage questions: for the source, the
library, the guards and the path. A missing, repeated or unlisted answer makes the assessment fail.

- **Only `injection_protection` decides injection.** The answer about construction practice stays in `assessment.answers` and cannot replace it.
- **Required:** a verified contract, and evidence for the source, the binding, the callable and the control flow. A declared blocker keeps the record
  in Review.
- **NoSQL:** every coverage answer must be `yes`. Confirmed vulnerability needs `all_paths_protected: no`, Protected needs `yes`.
- **A vulnerable answer against proven facts stays in Review:** when all SQL inputs are hexadecimal hashes, when a selector is type-checked or scalar, when
  every request value is a bound parameter, and for a Sequelize finder without raw SQL in the call.
- **These checks do not make a wrong answer right.** They only stop an answer that the evidence contradicts. Questions still need safe and vulnerable
  pairs ([calibration](../../docs/scan/analysis/calibration.md), [first measured pairs](../evaluation/juice-shop/query-judgment-calibration.md)).

A value built into SQL text or into `$where` is a poor practice by a scanner rule. A Confirmed vulnerability for the injection replaces it in the same finding; a Protected
injection answer does not remove it. Field validation is a separate question on its own record
([from the assessment to the finding](decisions.md#from-the-assessment-to-the-finding)).
