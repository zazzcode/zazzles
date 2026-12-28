# Database injection analysis

[Analysis index](README.md) · [Input validation](input-validation.md) · [Calibration](calibration.md) · [SQL coverage](../detection-capabilities/sql-injection.md) · [NoSQL coverage](../detection-capabilities/nosql-injection.md)

## Three independent questions

Scan separates **business validation**, **construction practice**, and **injection protection**.
An executable query string can deserve refactoring even if a numeric conversion prevents injection.
A parameterized query can prevent injection while accepting values that violate business policy.
A query category label by itself answers neither question.

## Evidence before judgment

Analysis MUST identify the request field, its transfers into the actual operation slot, the bound
library/API, relevant guard and middleware behavior, and a supported source-to-operation path.
Names such as `query` or `find` alone MUST NOT establish a database API. An array's `find` is not a
NoSQL sink. Unresolved applicable checks, dynamic bindings, or missing helper bodies remain blockers.

The bounded automatic adapters currently include verified Sequelize raw-query usage, sql.js statements
and MarsDB collection construction/imports (namespace imports, ES named and aliased imports, export-clause aliases and `export { x } from` re-exports; a name exported more than once or reassigned is not followed), and Sequelize model finders. A sql.js claim needs a verified `sql.js` import and a receiver
assigned from `new <module>.Database(...)`, with request data in the SQL text argument of `run`, `exec` or
`prepare`, directly or through a local helper. Values in a bound array are not a claim. MarsDB has Mongo-style matching semantics; this does not make it
a MongoDB server or establish support for every MongoDB driver. Unsupported bindings remain Review.

## SQL rules

- Values interpolated or concatenated into executable SQL are a construction-practice finding.
- Actual query argument roles matter. Binding parameters or replacements preserve data separately
  from SQL structure; `model` or `plain` options do not protect an already-built SQL string.
- Interpolated ORM search values are not automatically executable SQL. Verify the library slot.
- A Sequelize finder (`findAll`, `findOne`, `findAndCountAll`, `count`, `findOrCreate`) on a class that
  extends the `sequelize` `Model` binds its `where` values, including `Op.like` operands
  (`sequelize-model-finder-v1`). An injection answer is inconsistent unless the same call contains raw SQL
  (`Sequelize.literal`, `sequelize.literal`, `Op.literal`). Unescaped `%` and `_` in a LIKE pattern are a
  wildcard concern (`like_pattern_interpolated`), not SQL syntax control. A call that only contains a
  nested function with a finder, such as a tool or callback registration, is not itself a SQL candidate.
- A `try` body does not guard its query; `catch` is an exceptional successor. `finally` stays unresolved.
- In Prisma raw SQL, an operand passed through single-quote doubling (`.replace(/'/g, "''")`) inside a
  single-quoted literal is recorded per operand (`sql_literal_quote_doubling`) for SQLite, PostgreSQL
  and CockroachDB providers only. MySQL, SQL Server and unknown providers get no fact. The fact marks
  only the escaped operands; a raw sibling operand keeps the record eligible for Confirmed vulnerability.
- A string merely constructed or logged without a database call is not an executed SQL sink.
- A vulnerability verdict requires request-controlled syntax on a supported path, independently of
  the construction-practice answer. Missing field validation alone does not prove SQL injection.

## Database-specific NoSQL scope

NoSQL names the analyzer category, with intended support for multiple database engines. The initial
implementation covers bounded MongoDB/Mongoose and MarsDB-compatible JavaScript/TypeScript operations,
and calls of the native MongoDB driver (npm `mongodb`) found by
[package origin](#native-mongodb-driver-operations). It does not provide generic NoSQL coverage. DynamoDB and every additional engine require their own
verified API/operand models, rules, guidelines, applicability gates and positive/protected/unknown
controls. Python NoSQL remains unimplemented.

Findings MUST name the actual source-supported database and driver/API in their explanation:
MongoDB through Mongoose, MarsDB for its compatible in-process queries, or an explicitly unknown
engine when identity is unresolved. Preserve the NoSQL category and existing machine IDs; database
identity is additional context. Do not rename MarsDB to MongoDB or infer DynamoDB semantics from
MongoDB selectors. Historical generic report labels remain historical; a generic category alone
does not meet this database-identification requirement for future report improvements.

## NoSQL rules

- Analyze selector keys/values, update data, and executable expressions as different slots.
- An unconstrained request object in a selector value can introduce operators when the verified
  matcher supports them. Do not assume every structured document or update value is unsafe.
- MarsDB `$where` string values are executable JavaScript predicates. Untrusted expression text
  can change behavior; truncating text or stripping newlines does not exclude expression operators.
- A positively constrained scalar selector value can be protected from operator injection.
- JSON/body parsing is transport handling. It does not establish a per-field scalar schema.

A verified, single-document MarsDB insert receives a stored-document operand. Source
assembly records `stored_document_operand` together with the verified collection binding.
The injection claim is Not applicable for that insert and uses no decision request. Selectors
and executable expressions retain their existing assessment, including where a value from the
stored document later reaches a query. Validation and authorization of what is stored are
separate checks.

### Verified scalar document operands

For a verified MarsDB lookup or update, Code Scan can establish that a fixed selector field
contains a primitive equality value. It preserves a named Express parameter's string type
through supported direct uses and immutable local aliases when the route handlers cannot
replace it. A value produced by boolean coercion is boolean at the use. Fixed `$set` data
values have their own operand evidence. The request carries the source and typed operands so
a conflicting injection answer stays in Review.

Computed keys, spread operands, unknown object values, parsing, and executable expressions
require separate evidence. A selector's scalar type says nothing about whether the caller is
authorized to select the record.

## Native MongoDB driver operations

The [specification](../../../.zazz/specifications/scan/detection-generalization/19-database-package-operations.md) owns the
detail, and the [evaluation record](../../../.zazz/evaluation/detection-generalization-results/19.md) the measurements.

- **Recording.** A call is a NoSQL record when a request value reaches it and its receiver or callee
  derives from the `mongodb` package import. The scanner follows names, members, returned values,
  parameters, callbacks, classes and module exports back to the import. It keeps no list of driver
  methods and no list of ways a client is created, cached or passed. Nothing runs unless a file of the
  target names the package.
- **Origin is a may-fact.** One definition path to the import exists. The record states that path;
  it does not claim every path leads there.
- **Additive.** These records change no other record and mark no request field as consumed.
- **Contract and protocol.** The record carries contract `mongodb-document-query-v1`, and only that
  contract selects protocol `document-operation-v3` (the questions of v2 with operand facts; reports saved with
  v2 stay readable). Mongoose and MarsDB records keep their own
  contracts and evidence.
- **What is sent.** Query-language notes, an entry note, the call, the receiver path, the request
  values, and the source with the definitions the call uses.
- **What is asked.** Two closed questions. `operation`: is the call a database query, a stored
  document, or not a database operation. `request_control`: is there an input an attacker can send
  that changes the operation beyond the choices the code itself lists. For a database query the finding
  answers are `operator`, `expression_text`, `pattern`, `name` and `written_fields`; `data_only` says that
  the request can only supply a value.
- **A stored document.** When `operation` is `stores_document`, only `written_fields` is a finding.
  `data_only`, strong or weak, gives Not applicable when there is no judged limit. Every other case is
  Review: `cannot_tell`; `data_only` with a judged limit, because the scanner did not follow code that
  could let the request choose the field names; and `operator`, `expression_text`, `pattern` or `name`,
  which do not fit the stored-document answer. Missing required evidence still gives Review, as for any
  record of this contract.
- **Scanner reading limits.** Code the flow could not model is shown to the model and listed in
  `completeness.judged_limits`. A record with such a limit is never Protected.
- **Protected** needs `operation` `database_query`, `data_only` at a probability of 0.95 or more and
  no judged limit. Below that a database query stays in Review.
- **Recommendation.** A confirmed record's actions follow its `request_control` answer (protocols v2 and
  v3): `operator` asks for keys, filters, stages and pipelines built in code from named fields, with fixed
  conditions last; `expression_text` keeps request text out of server-side JavaScript and asks for `$literal`
  or, in `$set` and `$addFields`, a number or boolean inside an expression, and a fixed list where the request chooses a field;
  `pattern` escapes regular-expression metacharacters or compares the whole value; `name` maps the value to
  a fixed list with an own-property lookup; `written_fields` copies only named fields. Every answer ends with
  the same action: each compared or stored request value has its expected type, checked before the call,
  and `$eq` protects a value only in a query filter; inside an expression the value is wrapped in `$literal` even
  after the type check, because a `$`-string is a field path there. A closing question follows: with an ordinary
  value, can the request still select, create, change, delete or confirm a record or field the caller should not
  reach, and does a comparable operation in the project, first on the same collection, show the intended
  condition to set in code. It makes no claim about the code. The actions are conditional
  and do not say that other kinds of input are absent. Review and poor-practice records, and NoSQL records of
  other contracts, keep the general advice.
- **Definitions read through a member.** A module-level constant that the handler uses only through a
  member with no definition of its own, such as `ALLOWED.has(x)` or `MAP.get(x)` on a built-in `Map`,
  `Set` or array, is sent with the source. A handler parameter used the same way never brings its handler.
- **Operand facts** (`scanner_facts`, role `document_operand_facts`). Recall comes first: a fact only exposes a possible weakness; none leans toward `data_only` or Protected. A record with no
  fact keeps its request byte for byte.
- **The rule for observations.** Each sentence is one of: (a) what the cited lines
  contain, checkable word for word by a person who sees only those lines; (b) where a value comes from, when
  the scanner traced every step and lists them; (c) a rule of JavaScript, JSON or MongoDB that is true in
  every program, from a fixed list in the code that a test pins; or (d) what the statement does not cover.
  No sentence says what this program does as a result. Tests reject consequence words ("stops the request",
  "still holds", "only if", "unless" and others) in (a) and (b), after the rules of (c) are taken out. A
  line in another file than the fact's own is named with its file. A long quote keeps the part that names
  the value and puts the ellipsis outside the backticks. A sentence that cannot be stated truthfully is
  dropped or replaced by a true one; the fact about the value itself stays. No record may lose its facts:
  the operand tests compare each record's fact count with a stored baseline. The facts:
  - a check of a value with no `else` whose branch contains no `return`, `throw`, `break` or `continue`
    statement outside nested functions and calls only response methods by name (`res.status(400)`): "The `if`
    statement at line N tests `<condition>`; its branch contains no `return`, `throw`, `break` or `continue`
    statement." (with "outside nested functions" when one contains such a statement), then the rule "When the
    branch runs to its end, the statements after the `if` statement run next.";
  - a check whose test has no identifier outside native conversion calls (`String(x).length > 9`, an
    unshadowed conversion), when the traced steps of the value apply no conversion: "The check `<test>` (line
    N) tests `String(x)`, not `x` itself." It names what is inside the conversion. "The steps the scanner
    traced from `x` to the call contain no conversion." follows only when that is the value's own name and
    every traced step is a read or an assignment. When a read statement assigns the value again, this
    sentence is withheld; the converted copy still selects the value for its source sentence;
  - a `try` whose block writes a value's name, with a catch block that contains no write of the name
    outside nested functions (assignments, updates, declarations, `for … of`/`in` targets, catch and
    function parameters all count) and either no `return` or `throw` statement: "The catch block at line N
    contains no `return` or `throw` statement and no assignment to `x`.", then the rule "When the block and
    any `finally` block run to their end, the statements after the try statement run next."; or each one
    only inside an `if` with no `else`: "The catch block at line N contains a `return` only inside the `if`
    statement at line M, which tests `<condition>`, and no assignment to `x`.", then "When that condition is
    false and the block and any `finally` block run to their end, the statements after the try statement run
    next." (several `if` statements are named in order, "When those conditions are false"). An exit under an
    `else`, or a `finally` block that contains a `return` or `throw`, gets no catch sentence; the value keeps
    its source sentence. Nothing is said about what `x` holds;
  - a value in the call's own literal arguments inside `$expr` in the first argument (the filter or the
    pipeline; not in options), or in an expression stage (`$set`, `$addFields`, `$project`, `$group`,
    `$replaceWith`, `$replaceRoot`) of an update or aggregation pipeline, not under `$literal` and not a
    number or boolean conversion, named by a variable of the function that holds the call, then the rule
    that there a string that begins with `$` is read as a field path. A stage is the top-level key of an
    element of a pipeline array (the call's own, a `$lookup` or `$unionWith` pipeline, or a `$facet`
    output); `{ $match: { x: { $set: b } } }` is not a `$set` stage;
  - a request-body value (`req.body`, or `await request.json()`), or a `JSON.parse` result with no reviver,
    whose traced steps are each a read, an assignment, an await, an argument or return, a `??` or `||`
    default, a choice between the value and null or between two objects, or a literal that holds it (not
    under a comparison operator, `$in`, `$nin` or `$literal`): "`x` is read from the request body (line N).
    The steps the scanner traced from there to the call contain no conversion: each is …". The sentence
    speaks about the traced steps, never about every run of the program. Every other assignment to the
    value's names in the handler body, nested and hoisted functions included (assignments, compound
    assignments, updates, `var` declarations, `for (var x …)` targets), is listed: "Line M also assigns
    `x`: `<statement>`." (five at most, then the line numbers). A variable of the same name bound below the
    handler body (a nested function's parameter or variable, a block or catch binding) is another variable:
    it is not listed and does not count as a reassignment. A write to the source path or a prefix of it
    before the value is read (`req.body.email = …` before `const { email } = req.body`) is listed the same way. Then a sentence on which handler lines were
    read (from the first handler statement to the end of the one with the call) and that they contain no
    `typeof` test of the value, calls there that take it or its source object and were not read (the list
    stops at five items and counts the rest), whether the function that holds the call and route
    middleware are not covered, and the rule that a field of a JSON request body, or a `JSON.parse` result,
    can hold any JSON value. A step read by a computed key of the value itself (`req.body?.[field]` in a
    loop, or `body[k]` where `body` holds the body) is a read; a lookup by the value in another object
    (`TABLE[value]`) is not. The sentence about the lines is checked against every node on those lines,
    parameters and code after the call on the same line included. When it is not true there, each `typeof`
    the lines contain is quoted instead ("A `typeof` test is at line N: `<statement>`."), with nothing
    about whether it covers the value. A `typeof` whose operand is spelled as a name or dot path of the
    value, outside an `if` with no `else` whose branch has no `return` or `throw` and only calls response
    methods, withholds the fact when the handler itself holds the call; a
    `typeof` by another spelling (`req.body["name"]`) or before a call in another function is quoted;
    then, directly before the general rule, each `if` statement in the handler lines before the call whose
    condition tests the value is quoted: "The handler also tests `x` at line N: `<if statement>`." (the
    name as it appears in the condition; at most five, then "Lines …, … also test it."). It is a quote: it
    never says that the check stops the request, covers the value or is enough. The value counts when it is,
    in the handler's scope, an operand of a comparison, `in` or `instanceof`, under a negation, a truth test
    of the condition or of a `&&` or `||` operand, the object of a property or method access that is itself
    tested, or the argument of a call whose result is compared, negated or the whole condition (so
    `if (save(x))` is quoted). An index (`cache[x]`) or a call inside a `&&` or `||` operand
    (`other === 1 && log(x)`) is not. An `if` is quoted only when the statement list that directly holds it
    (the handler body or a statement block, not a `switch` case) also holds, later, the statement with the
    database call, or the handler statement that reaches it when the call is in another function: whatever
    skips the check (a throw caught around it, an outer condition, a `break`) then skips the call too. An
    `if` in a nested function, an `if` with a `typeof` in its condition, and one that another fact names are
    left out. Known limits: checks in nested functions, in a block that does not hold the call, and of
    block-scoped values (a `const` declared inside a loop or block) are not quoted, nor are a ternary, a `&&` guard statement, a
    `switch` or an assertion call;
  - for a value of known origin (request body, query, route parameters or `JSON.parse`) that a selection
    rule chose (a check, catch, converted-copy or position fact names it, or a prior `if` with no `else`,
    no direct exit and only response calls tests it) but whose own sentence was not stated, one sentence
    per value: "`x` is read from the request body at line N: `<statement>`." when every traced step keeps
    the value, else "`x` is traced back to the request body, read at line N: `<statement>`."; then "A step
    the scanner does not count as unchanged is at line N: `<text>`." and the other assignments as above;
  - a helper whose every return is `Object.fromEntries(Object.entries(p).filter(([k]) => !k.startsWith('$')))`
    on its parameter, without a self-call on the remaining values: it removes such keys only at that level;
  - a `JSON.parse` call passed a reviver function that contains the expression `new RegExp(...)`, as text:
    "`JSON.parse` at line N is passed `revive`; the function at line M contains the expression
    `new RegExp(...)`.", then the rule "What a reviver returns replaces the parsed value, and MongoDB
    matches a regular expression object in a query filter as a pattern."
  Scope rules keep the sentences about the lines literal. The value is named only by names bound in the
  handler's own scope and by its source path with each field projection (`req.body.name`); a listed call must
  take that whole name or path, not rebound below the handler. The absence sentence is withheld when the
  handler statements read contain any `typeof`, nested functions included, except two. One tests a sibling:
  a bare identifier that resolves to another plain property of the same flat `const` object pattern that
  binds the value, under the guard of the [contract](../../../.zazz/specifications/scan/sql-nosql-judgment.md);
  the sentence then says the lines "apply `typeof` to `a`, another property of the object pattern at line N
  that binds `b`, and not to `b`" ("`a`, bound by another property (`x`)" for a renamed binding). The other
  is in the condition of an `if` with no `else` whose branch contains no `return`, `throw`, `break` or
  `continue` statement outside nested functions, which is named instead ("outside the condition of the if
  statement at line N"). Whether a check stops the request for every harmful value is left to the model.
  No fact states the following, because it would lean safe: a number or JSON placed in JavaScript text, the output of a closed schema,
  `$in`/`$nin` and comparison operands, constant-table lookups, literal computed keys, recursive key filters,
  revivers that remove keys, and the comparison of type-limited and unlimited sibling values.
- **No scanner rule decides a verdict** for these records; the facts change no policy. A fact stays only when a
  measured run shows that it helps, because a fact can change unrelated answers.
- **Accuracy.** The model can report a safe call as a finding, and its answer can change with the wording of the request.
  Accuracy is below the goal for this kind of record. [Measurements](../../../.zazz/evaluation/detection-generalization-results/19.md)

## SQL calls with no driver contract

The [specification](../../../.zazz/specifications/scan/detection-generalization/21-sql-text-records.md) owns the detail and the
measurements.

- **Recording.** A call that no driver contract records becomes a SQL record when one argument is SQL statement text
  and a request, stored or session value reaches the call. The scanner names no driver, package or method. One shared
  test decides what statement text is: `SELECT … FROM`, `INSERT INTO`, `UPDATE … SET`, `DELETE FROM`, `WITH … AS (`,
  table DDL, `EXEC` and `CALL`, and the clauses `WHERE` with a comparison, `ORDER BY` and `VALUES (`. Ordinary prose
  that begins with such a word does not match.
- **Slots.** A value that reaches the text argument has slot `sql_text`. A value in another argument of the call, or in
  a bind call on a statement prepared from the text, has slot `sql_parameters`. A call with SQL text and no such value
  is not recorded.
- **Java.** In a [supported HTTP handler](../detection-capabilities/sql-injection.md#java-handlers)
  the reader follows a request string through local variables, assignments, `+`, branches, `try` blocks,
  loops and methods of the same class to a depth of three. The receiver of the call decides nothing. The
  statement text is read from ordinary unescaped string literals, parentheses and concatenation. A call on
  the text that the reader does not know, such as `trim`, `concat` or `String.format`, loses the statement
  text: the call that takes the result has no record, and the report has a gap `java_call_unread`. A call
  with two matching statements is ambiguous. Text blocks, prepared objects, fields, collections,
  `StringBuilder.append`, and methods of another class or a superclass are not followed. A call in or after
  a loop that changes a value which the call uses carries a gap `java_loop_unresolved`; a request value that
  reaches the statement only in a later round of the loop is not seen. When
  literals, and local variables that are declared from literals and never assigned again, fix the answer of a test of an `if`, `?:` or `switch`,
  the branch that cannot run is not followed: it makes no record and leaves a gap `java_branch_not_walked`. A value that
  reaches the call only by a way that the reader does not follow can then have no record. Large excerpts can leave
  a coverage gap.
- **Contracts keep their records.** A call a contract records is unchanged and gains no second record. In JavaScript a
  record made only because the method is named `query`, with no contract, takes this contract when its argument is SQL
  statement text; otherwise it stays as it was.
- **Contract and protocol.** The record carries contract `sql-text-v1`, and only that contract selects protocol
  `sql-text-operation-v1`.
- **What is sent.** Notes on SQL as a query language, an entry note, the call, the request values, stored values under
  their own name, and source: the handler, the functions the values pass through, and the file of the call. In PHP that file is whole up
  to 16,000 bytes, else 60 lines on each side of the call. In JavaScript, TypeScript and Python each file is a slice of its top-level statements, whatever its size, with
  comments blanked. Whole: what holds the call or the path to it, what that reads by name, what runs when the file is loaded, and another route that the same request
  can reach. The file that registers the route is included, and the file that mounts its router when the scanner has the mount as evidence. When the registration or the mount is a statement
  of a function's own block, that function is sent in part: its first lines, what runs before it, what that reads, and the registration or mount. The rest is one line with the names,
  `[not shown in full in this file: clean, Item, app.use( ×3, GET /y, … +12]`, where `×3` counts statements with the same label. A slice that exceeds 16,000 bytes is cut further and the record says so (`evidence_omitted_for_size`). The judge reads no file; the record carries the excerpts.
- **What is asked.** Two closed questions. `operation`: does the call run SQL, or is it not a database operation (a log
  or print call that takes SQL text is recorded, and answered here). `request_control`: is there an input an attacker
  can send that changes the statement beyond the choices the code lists. The finding answers are `statement_text` and
  `name`; `data_only` says that the request can only supply a value.
- **Scanner reading limits** are shown as code and bar only Protected, whether they are on the text and its values
  or elsewhere in the entry flow.
- **Protected** needs `data_only` at 0.95 or more, no reading limit and at least one request value.
- **Recommendation.** A confirmed record names no driver: `statement_text` asks for each request value to be
  passed apart from the statement text through a placeholder or bind API, and notes that `%` and `_` in a bound
  `LIKE` value still widen the match and are escaped, with an `ESCAPE` clause where needed, for a literal match; `name` says that a name, ordering or keyword cannot be bound and must come
  from a fixed list held in code.
- **Review by scanner evidence.** A finding answer for a record whose request values are all in slot `sql_parameters`,
  beside a statement text the scanner resolved whole, is Review (`bound_parameters_only`), as for a contract record. A
  record with only stored values is Review.
- **Where the text comes from.** The hook reads the text through concatenation, interpolation and formatting, a
  `join` or `implode` of a list, the returns of one helper defined in the scanned source, and a constant or helper of
  another scanned file. Definitions it read through travel with the record as source.
- **Where a value lands.** When the text has parts that are not literal, the record carries the scanner's reading of
  the literal text: each such part numbered, and whether it sits inside a quoted literal or outside quotes
  (`statement_shape`). The request sends it as `statement`. It states nothing about the value itself. It is not given
  when a backslash sits inside a quoted literal, because databases disagree on what that does.
- **A value bound in another call (JavaScript).** A method call on a name that was assigned from a call whose argument
  is SQL statement text with no request value is one record per statement object, slot `sql_parameters`.
- **Tagged templates (JavaScript).** A tagged template whose literal text is SQL statement text and whose substitution
  carries a request value is recorded with the mark `template_tag`; the scanner does not decide what the tag does and
  the request says it is a tagged template. A finding needs the tag function in the scanned source
  (`template_tag_definition`); without it a finding answer is Review (`template_tag_unresolved`).
- **A part of a statement (PHP).** A call of a query builder of any package that puts a part into its SQL as it stands
  is recorded when its name has `raw`, or is a clause word (`where`, `having`, `order`, `group`, `join`, `select`) and
  the text compares: `whereRaw('a = ' . $x)`, `DB::raw("count($x)")`, `where("a = '$x'")`. Such a record has the gap
  `operation_from_name`; the `operation` question lets the model say that the call is no database operation.
- **Not followed.** A helper called by a helper; a list built by a comprehension, `map` or `filter`; a statement
  prepared and run in one chained expression; a variable assigned in an included PHP file; statements outside the
  list above.
- **Accuracy** was measured mostly on forms that were written for this check, so it is not known for other code.
  [Measurements](../../../.zazz/specifications/scan/detection-generalization/21-sql-text-records.md)

<a id="bounded-express-and-mongoose-context"></a>

## Node acquisition and Mongoose context

Immutable direct imports of default method-override/upload adapters and literal-data session options
can supply transport contracts. Custom callbacks/stores, dynamic options, mutation or escaped bindings
remain unresolved. JSON parsing does not impose a scalar schema. A verified `validator.isEmail` call
constrains its argument only; it cannot validate a sibling password selector.

Mongoose query claims require the selected model's actual schema. The adapter follows the sink and
registration modules' direct static imports/requires, with a 24-module bound, and accepts one verified
`mongoose.model` registration with a literal/default schema constructor. It does not borrow unrelated
same-name schemas. Ambiguous/missing schemas, unsupported constructors and custom hooks, callbacks,
mutations or escapes retain blockers or missing required evidence. This is bounded module context,
not complete model/plugin analysis.

An exact root dependency pin matching the lock-derived version can supply the
[Mongoose 4.2.4 casting contract](https://github.com/Automattic/mongoose/blob/4.2.4/lib/cast.js).
Its String paths retain recognized conditional operators such as `$ne`; persistence validation does
not force scalar equality in query filters. `findById` and ObjectId casting remain distinct from
String selector fields. Declared dependency evidence does not verify an installed runtime.

Fresh default-ObjectId lookups use the framework-independent `mongoose-find-by-id-objectid-v1`
contract. It requires the exact 4.2.4 dependency pin and a verified literal schema with default
ObjectId `_id`. `findById` builds `{_id: value}` and casts scalar strings to ObjectId or raises a
cast error; object-valued operands can still carry recognized query operators. Source acquisition,
initial type, transformations, supplied controls and type at the actual sink are separate
[shared Node input facts](node-inputs.md), usable by HTTP, GraphQL and unary gRPC acquisitions.

The judge assesses the complete supplied path; policy requires consistent source/binding/coverage
answers and positive scalar facts or source-present enforcing controls. Plain route/logging options
are not value controls. A schema declaration alone never establishes protection, and unavailable
hook/helper bodies remain blockers. The historical Express-coupled contract remains readable for
saved reports, without being selected for fresh lookups. Protection says nothing about authorization,
valid-ID error handling, business validation or stored-content rendering.

A supplied `typeof` guard is evidence to assess against its enforcing branch and subsequent writes.
The bounded policy conservatively keeps a vulnerable model answer in Review when a relevant selected
field has preceding type-guard evidence that needs independent bypass review. It does not turn the
witness into a Protected result. This can leave real vulnerabilities inconclusive when another field
or path is unsafe; current controls expose that limit explicitly.

## Conditional values and conversions

Analysis MUST evaluate each output alternative separately. A conversion's guarantee applies only
to that output. For example, these actual calibration-control forms have different constraints:

```typescript
// No raw-text alternative: injection protection can hold; construction practice remains.
const id = req.query.mode === 'numeric' ? Number(req.query.id) : 0;
store.find({ $where: 'this.id == ' + id });

// The unconverted alternative still permits request text in the expression.
const id = req.query.mode === 'numeric' ? Number(req.query.id) : req.query.id;
store.find({ $where: 'this.id == ' + id });
```

The scanner verifies the unshadowed native `Number` binding and records bounded per-alternative
facts, including nested ternaries. It does not infer native semantics for a locally redefined
`Number`. Numeric output may include NaN/Infinity or conversion may throw; this does not establish
business validity. Unmodeled alternatives MUST remain explicit rather than inheriting a sibling's
constraint. The current numeric fact adapter recognizes numeric literals and native Number calls;
it does not claim arbitrary arithmetic/alias/heap reasoning.

Protection requires all relevant feasible alternatives to be protected. A vulnerability can be
scoped to one supported unsafe alternative, with its configuration precondition stated. Supplied
source proving a branch impossible excludes it; an unknown necessary path fact remains Inconclusive.
Do not require runtime exploitation to judge a source-supported path, or assume every configuration
is vulnerable merely because one unsafe path exists.

### Native hexadecimal digest output

A verified immutable namespace/default `crypto` or `node:crypto` import can model the exact chained
`createHash(literal).update(value[, 'utf8']).digest('hex')` result. The bounded algorithms are md5,
sha1, sha256, sha384 and sha512. The output on normal completion is hexadecimal text; errors may throw.
The contract follows helper-return dependencies, with exact import and expression witnesses. It does
not endorse a hash for password storage. Unknown encodings, constructors, mutation and unsupported
chains remain unmodeled. See the [Node Hash API](https://nodejs.org/api/crypto.html#hashdigestencoding).

A raw sibling alternative never inherits the digest's alphabet. If every SQL-text dependency carries
that verified hex transfer, a contradictory vulnerable model answer is conservatively kept in Review
with `injection_constraint_review`; construction practice and raw answers remain visible. This gate
cannot establish protection and is not a general proof of final output constraints after arbitrary
transformations. Fresh calibration found that the current judge can overcall both hex-only SQL and
scalar-guarded NoSQL, so model agreement alone is not an accuracy pass.

## Outcomes

- **Confirmed vulnerability:** an injection-specific vulnerable judgment, required evidence and API
  contract, no claim blockers, and consistent path/coverage answers support a static vulnerability.
- **Poor practice:** established executable-string construction practice to remediate. At
  least one built-in value must have an external origin (request, storage, file, fetched, browser or
  API response); a construction from constants, environment values or no resolved dependency is
  Review with `external_origin_not_established`.
- **Review:** the problem or sufficient protection is Inconclusive.
- **Protected:** protection supported for the named injection claim.

Poor practice can remain alongside a protected injection facet. A definitive injection
finding upgrades the same operation record rather than duplicating its construction concern.
Input-validation status does not inherit the injection verdict. Raw answers stay in JSON.
These bounded judgments still require calibration: consistent model answers can be wrong.

## Library contracts

[Sequelize raw queries](https://sequelize.org/docs/v6/core-concepts/raw-queries/) describes query
arguments and value binding. [MarsDB DocumentMatcher](https://github.com/c58/marsdb/blob/master/lib/DocumentMatcher.js)
is the primary implementation reference for executable predicates and operator matching.

## Python adapter

[Python analysis](../python-support.md) verifies sqlite3 connection/cursor provenance and keeps
SQL text separate from the parameter operand. Percent/f-string/format/concatenation construction
remains a practice concern; bound values do not protect dynamic identifiers. Unknown pre-use calls
on the SQL value block an injection claim; transformations of unrelated bound values do not turn
literal SQL into executable interpolation. Python NoSQL is unimplemented and out of the current corpus.

Verified Python connection/cursor bindings also include Psycopg 2/3, PyMySQL and MySQL Connector.
Driver-specific placeholder contracts are supplied to the judge; a parameter operand does not
repair SQL text interpolated earlier. SQLite storage correlation is not extended to those drivers.
Contract references: [Psycopg 3](https://www.psycopg.org/psycopg3/docs/basic/params.html),
[Psycopg 2](https://www.psycopg.org/docs/usage.html#passing-parameters-to-sql-queries),
[PyMySQL](https://pymysql.readthedocs.io/en/latest/modules/cursors.html), and
[MySQL Connector](https://dev.mysql.com/doc/connector-python/en/connector-python-api-mysqlcursor-execute.html).

Generated Python handlers can now retain source-derived registry selection, captured request values,
local callback arguments and helper-returned SQLite connection/cursor provenance. A callback call by
itself is not value flow: the report includes the captured input and actual cursor/SQL-slot witnesses.
Unresolved or mutated registry/callback bindings remain gaps; schema setup and constant SELECT text
are not request-derived SQL findings. See the [bounded Python subset](../how-it-works/entries.md#python-generated-routes).

## PHP adapter

[PHP analysis](../php-support.md) verifies mysqli (OO and procedural, including the
`$GLOBALS["___mysqli_ston"]` converter idiom), PDO and SQLite3 connection handle provenance and
supplies driver-specific contracts (`php-mysqli-v1`, `php-pdo-v1`, `php-sqlite3-v1`).
Interpolated SQL text — encapsed strings and concatenation with the raw template preserved — is
a construction claim; `prepare`+`bindParam`/`bindValue`+`execute` records binding controls on
the same claim so the judge can assess the actual binding. A shadowed SQL function name stays
negative. INSERT column attribution is exact-count-or-skip and feeds `php-sql:<table>.<column>`
storage keys; SELECT headers resolve string and numeric `fetch_row` access for stored links. An
UPDATE/INSERT whose interpolation count does not match its column list produces no invented
origin. See the [bounded PHP subset](../php-support.md).

String-built SQL is weak construction practice even when no input can change its syntax. For injection on MySQL, a PHP value
cannot end the literal it sits in when it is escaped with `mysqli_real_escape_string` on the connection that runs the statement,
stands in a single-quoted literal and is not changed afterwards. The same escape protects nothing when the value is not in quotes,
is an identifier or a number, is changed after the escape, is sent to another engine, or reaches SQL run from that literal. It also
fails when the connection's character set was changed by a statement (`SET NAMES`) and not by the client. A value converted with `(int)` or `intval`, or checked
with `preg_match` against an anchored all-digit pattern on the path that uses it, is digits with at most a sign or a final line feed;
where it stands apart as a compared or listed value it cannot change syntax either. The scanner states such
a fact, or that a value is a hexadecimal hash, only for a narrow source pattern in which it can check all of this, and only when
every operand has one. The judge decides. The exact pattern and its limits are in
[query judgment](../../../.zazz/architecture/query-judgment.md#facts-about-constructed-php-sql-operands).

## GraphQL resolver sources

The bounded Apollo Node adapter binds schema coordinates to separate resolver invocations and
reuses the existing verified SQL library/API and value-flow rules. Actual `args.email` reads can
reach SQL text or separated bind operands through aliases and supported helpers. Parent, context
and info have independent unknown provenance; they are not relabeled as args. Unknown transforms,
applicable unknown guards, mutation and unsupported projections block definite claims. A guarded
registration cannot lend protection to another registration of the same resolver. Scalar/type names
and GraphQL parsing do not parameterize SQL. See [supported source boundaries](node-inputs.md#bounded-apollo-graphql-analysis).

## Query component selection

Supported SQL and JS/TS NoSQL candidates use an internal embedded component catalog. Static assembly
associates verified language/entry/flow capabilities and database operation contracts with the claim,
selects applicable interpretation material, and preserves required evidence obligations. The judge
consumes the same selection. A declared component does not implement an adapter or establish a source
edge. Unsupported bindings and unresolved applicability retain gaps instead of borrowing another
API's contract. Library-version assumptions remain explicit. NoSQL requires a verified collection or
model contract; Python NoSQL has no adapter and gains no detector.

JSON carries selection IDs, versions and digests; assessed queries also carry request provenance.
Changed effective component content, questions, evidence or protocol cannot replay an old answer.
Historical reports preserve their original evidence and judgments. Component composition leaves
validation, construction practice and injection protection independent and does not broaden existing
SQL or NoSQL coverage.

## Symfony

Symfony Doctrine DBAL and ORM calls separate executable query text from bound parameter values. Prepared statements report at execution and retain the query construction span. Source-backed QueryBuilder text fragments remain in the SQL operand. Bound finder criteria carry storage provenance where the entity mapping is known.

[Symfony analysis coverage](../symfony-support.md)
