# Declared facts · Implementation plan

**A plan · 2026-12-28 · Code Scan.** Reviewed twice, reconciled with the eight contracts, and
re-planned on the same day after the owner approved a smaller core. The plan is not approved as a whole.
**Read [the core](#the-core-to-build-now) first:** where a later section differs from it, the core holds. Nothing here is built. A plan
gives no permission to implement: the owner approves the plan and the specifications first.
This page belongs to the initiative [Declared facts](index.md).

Every existing package, file, function and test that this plan names was looked up again in this
checkout, on `stage` at `fb85dfe7b`. [What moved since the proposal](#what-moved-since-the-proposal)
has the differences. Every name that the plan **proposes** is marked as new.

## Contents

- [Why we need this](#why-we-need-this)
- [The core, to build now](#the-core-to-build-now)
- [Deferred](#deferred)
- [What the owner gets, and when](#what-the-owner-gets-and-when)
- [Work bundle](#work-bundle)
- [What moved since the proposal](#what-moved-since-the-proposal)
- [Decisions for the owner](#decisions-for-the-owner)
- [Shared design and decisions](#shared-design-and-decisions)
- [Phase 1 · The table, and the proof that it binds](#phase-1--the-table-and-the-proof-that-it-binds)
- [Phase 2 · The Twig names rest on rows alone](#phase-2--the-twig-names-rest-on-rows-alone)
- [Phase 3 · The builtins of PHP](#phase-3--the-builtins-of-php)
- [Phase 4 · The first libraries in three language groups](#phase-4--the-first-libraries-in-three-language-groups)
- [Outlines](#outlines)
- [Findings metrics](#findings-metrics)
- [Centralization](#centralization)
- [The trial](#the-trial)
- [Specifications to write](#specifications-to-write)
- [Pull requests](#pull-requests)
- [User documentation](#user-documentation)
- [Verification and review](#verification-and-review)
- [The five questions](#the-five-questions)
- [Language-specific conditionals in shared code](#language-specific-conditionals-in-shared-code)
- [Scope and next decisions](#scope-and-next-decisions)

## Why we need this

**The purpose, in the owner's words, 2026-12-28:** "I also do not want any library or function
names hard coded — this is what we built this [for]", and "the idea was to centralize 'names' for
functions and libraries in the Go data structure instead of scattered through the code." And on
the layout: "we would have a file (Go data structure) for each language."

So the initiative has two measures, in this order:

1. **Centralization.** The names of libraries, frameworks and builtins leave the code of the
   readers and stand in one table, bound by where a name comes from.
   [The centralization metric](#centralization) counts it.
2. **The findings.** They must hold or improve. The owner's first words: "We want to implement
   this new piece of our scan solution to increase true positive findings and reduce false
   positives." [The findings metrics](#findings-metrics) count them.

Code Scan meets names of code that it does not read: a function of a package, a filter of a
template engine, a builtin of the language. A result depends on what that code does. Today each
reader holds such names as strings in its own Go code. The
[inventory](../../../evaluation/unread-code-facts-inventory.md) counted 1,849 occurrences at 390
places. At 150 of those places a name can move a record toward Protected.

**One example, as the code is today.** `callWrite` in `scan/internal/langphp/twig_write.go` has
this arm:

```go
case "filter date", "filter length", "filter number_format", "filter url_encode",
	"function path", "function url", "function asset", "function absolute_url", "function csrf_token", "function date":
	return twigWrite{plain: true} // always a string or a number
```

The page `{{ items|length }}<p>{{ q }}</p>` gets its credit for `q` from the spelling `length`.
Three things are wrong with that.

1. **Nobody checked the names.** The check against the real Twig found that three of the ten do
   not mean what the arm says: `path` and `url` can be written without escaping, and the function
   `date` returns an object ([what the checks found](../../../proposals/unread-code-facts-implementation.md#what-the-checks-found)).
2. **The spelling decides.** In PHP, a function of the project with the name `htmlspecialchars`
   gets the protection of the builtin ([#809](https://github.com/zazzcode/zazzles/issues/809)).
   That is a weak place reported as safe.
3. **The record does not say what it rests on.** A reader of the report cannot see that a credit
   came from a name, from which package, or at which version.

| Today | After the change | Who benefits |
| --- | --- | --- |
| A name credits by its spelling, in any project and at any version | A name credits only as a checked row, where the reader proved where the name comes from and the project locks a checked version | The owner: a wrong Protected hides a weakness |
| A project function with the name of a builtin is credited as the builtin | The project's code is read. No row applies | The owner: a miss becomes a finding |
| A credit from library code is invisible in the record | The record lists the row, the package, the version and the line of the lock file | A person who reads a report |
| A missing credit has no reason | The gap says why: no lock file, a version outside the range, two packages | A person who repairs a project |
| A new library means new reader code | A new library means a few lines of data and a recorded check | A person who extends Code Scan |

**If we leave it.** Each review of a reader finds one more name bound by its spelling. Two
standards say that code which was not read never leads to Protected, and the code does it at 169
places. The contradiction stays.

## The core, to build now

### Why the plan changed

The census of saved reports, verified independently, gave a ceiling: on seven samples the rows of
this initiative can move 33 to 61 of 985 records in Review, and about 24 of 155 Protected records
rest on a name ([the census](#the-gap-census)). The first plan built a table, a lock-file proof and
seven Twig rows that change no status, and then mostly withdrew credits. That is much work for a
small change of the metrics.

The owner approved a smaller plan on 2026-12-28: "I'm good with your recommendations". It builds
a safety core and defers the rest until a measurement justifies it.

### What the core is

Three things, and nothing that no reader uses:

1. **The baseline,** so that any later row is measured.
2. **The proof for a PHP builtin,** so that a function of the project is no longer taken for the
   builtin ([#809](https://github.com/zazzcode/zazzles/issues/809)).
3. **One checked place for names of unread code,** used by one reader from the first day: the
   builtins of PHP that credit are rows, each with a recorded check, and the PHP reader asks the
   table for them. The wrong credits of [#860](https://github.com/zazzcode/zazzles/issues/860) and
   [#861](https://github.com/zazzcode/zazzles/issues/861) are withdrawn in the same step.

| Order | Deliverable | Branch | Base | Result after merge | Proof |
| ---: | --- | --- | --- | --- | --- |
| 1 | [09 · The baseline, the census and the sample fixtures](09-findings-baseline.md) | `scan-declared-facts-09-findings-baseline` | `scan-declared-facts-plan` | The offline metrics and one judged scan of each sample at the base. The census at that revision. `TestDeclaredFactSamples` with its first cases | The script gives the same counts twice |
| 2 | [07 · The builtin proof for PHP](07-php-builtin-proof.md) | `scan-declared-facts-07-php-builtin-proof` | The branch of 09 | A project function that has the name of a builtin is read as project code. No name moves. Records move in both directions, as the classes of the contract list them | The six cases of #809. A real builtin keeps its credit |
| 3 | [01 · The table and the lookup](01-table-and-lookup.md) | `scan-declared-facts-01-table` | The branch of 07 | The row type, the kind `encodes`, the lookup for a row of the language, six checked rows of PHP, the generated page, the export, and the check script for PHP | `TestDeclaredFactsValid`, the test of the lookup, and the script on PHP 8.6.0 |
| 4 | [02 · The standard and the list of known exceptions](02-standard-and-known-exceptions.md) | `scan-declared-facts-02-standard` | The branch of 01 | The rules, the list in two parts, the two rewritten sentences. A new name that credits is a row from this day | Each place of the list is found at the base |
| 5 | [03 · The saved fields, both readers and the report](03-saved-fields-and-readers.md) | `scan-declared-facts-03-saved-fields` | The branch of 02 | Both readers accept `declared_facts` and `declared_fact_table`, and the report shows a line | The same hand-made report through both readers |
| 6 | [08 · The builtins of PHP that credit, as rows](08-php-builtin-rows.md) | `scan-declared-facts-08-php-builtin-rows` | The branch of 03. Two pull requests: [08a and 08b](#08-is-two-pull-requests) | The kinds `independent` and `carries`, 27 more rows, and the PHP reader asks the table for all 33. A record names its row. The wrong credits of #860 and #861 are withdrawn. No right credit is lost | The check script for each row. The listed repairs and no other change. One judged scan of each sample |

After step 6 the table has a consumer, a record names the row that it rests on, and one behavior
that matters for a finding is checked from end to end: `strip_tags($x, '<a>')` and `md5($x, true)`
are no longer credited, and `htmlspecialchars($x)` is credited through a checked row.

### Why this core and not another

| Candidate | For | Against | Decision |
| --- | --- | --- | --- |
| **The builtins of PHP, as rows of the language** | The proof is `language`: no lock file, no version, no download. PHP 8.6.0 is on this computer, so every row can be checked. It repairs two filed issues of wrong Protected credits. DVWA has 22 uses of `htmlspecialchars` and `htmlentities`, 22 of the hashes and 4 of `strip_tags`. The contracts 07 and 08 exist | It moves few records on the samples. It is one reader | **Chosen** |
| The one row that the census supports toward Protected: `DOMPurify.sanitize`, bound to `isomorphic-dompurify` | The only identified library that blocks a record: 2 records of vuln-nextjs | It needs the origin function of JavaScript (10), the fields `Module` and `Bound`, a package function that gives no version for a range, the package step and the version step of the lookup, and a download. The proposal left the name with the reader, because its effect depends on where the code runs. That is five parts for two records | Deferred, with 11 |
| Keep 04, the lock-file proof for Twig | Its contract exists, and it is the proposal's first slice | It changes no status. It needs `composer.lock` reading, the package and version steps, a collector of misses and the Twig packages. Its gain on the sample waits for #864 | Deferred |

### What the core changes in the contracts

The plan decides these. The contracts are corrected to agree.

| Point | In the core | Why |
| --- | --- | --- |
| The first kind and the first rows of 01 | `encodes`, with six rows of PHP: `htmlspecialchars`, `htmlentities`, `urlencode`, `rawurlencode`, `escapeshellarg`, `strip_tags`. The kind `writes` and the seven Twig rows are deferred with 04 | The first rows are those of the first consumer. `encodes` has names in three languages, so [decision 5](#decisions-for-the-owner) is no longer needed |
| What 01 builds of the lookup | Steps 1 and 2 of [S2](#s2--the-lookup): find the row, and apply a row of the language with the proof `language`. The reasons `no_row` and `no_proof`. `FactFor` has three results: the row, the origin and the reason | No row of the core has a package. The package step, the version step, the ranges, `Also`, `IfLocked`, `LockedPackage`, `PackageAt`, the function `Package` of the reference and `FactMissDetail` are built by the first deliverable that has a row of a package |
| What 01 builds of the types | The reference with the group, the namespace, the symbol and the proof. The origin with the ecosystem, the namespace, the symbol and the proof. The constants that six rows of PHP use. `FactSlot` with `Arg`, and the fields `From`, `Free` and `Contexts` | The same |
| The check of the rows | A script under `tools/factcheck/` for PHP, run on the interpreter of this computer. No package is needed | Decision 20 is not needed in the core |
| 07, what it moves | Not only away from Protected. A call that hides behind a function of the namespace or an import loses the builtin's credit (the class C-1 of the contract, which is #809). A call that PHP resolves to the builtin gets the builtin's credit in two forms that some arms refuse today (G-1). A call that is proven PHP's own no longer takes the body of an unrelated function of that name, which can move a record either way (C-4). A project that declares a global function with the name of a builtin has that function read (C-2) | Each is right by PHP's rules, but for C-2, which the owner decides |
| 08 | It builds `independent` and `carries`, and their 27 rows: 23 and 4. It makes the PHP reader ask the table for all 33 names. It takes over what 04 owned: the writer of the summary in `pipeline.go`, the constant of `version`, the helper `factstest` with the conformance test of `langphp`, and the two lines of [decision 6](#decisions-for-the-owner) with their alert. It lands the paragraph of `analyzers.md` on what Protected needs and the link to the generated page | 08 is the first writer now |
| The collector of misses | Not built. `misses` stays a member that 03 defines, and it is empty | A row of the language cannot miss for a package. The collector comes with the first row of a package |
| No right credit is lost in 08 | Where the reader cannot map the arguments of a call to the row, the arm of today answers as today: a named argument, a `...` argument. And a hash with its second argument written as `false` keeps its credit through the reader's own reading of that argument. So the entries of all 33 names stay on the list after 08, each with a note ([S9](#s9--the-standards-wording)). One wrong credit of today stays too: a hash with `binary: true` written by name, which needs the reading of a named argument. 08 files an issue for it | The owner's direction: a correct credit that is lost is new noise. So the losses L-1b and L-4 of contract 08 do not ship, and [decision 23](#decisions-for-the-owner) is not needed in the core |
| What 08 withdraws | Three things, each a repair with its row in the same pull request: a hash whose argument for raw output is `true` or cannot be read, `strip_tags` with a second argument, and `strip_tags` in a quoted attribute where the reader records that context | #861 and #860 |
| 07, its base | The branch of 09. 02 lands after it, so 02 writes the notes of its list entries | The order |
| 02 | The rules are those of the whole design. Its table of the kinds marks `encodes` as built, and the proof `language`. It says of the package rows, the lock-file proof and the other kinds that they are not built. The list is unchanged: every place stays listed | A standard must be true on the day it lands |
| 03 | The saved origin has no package, version or lock entry in the core. Those members stay optional in both readers, and no test of the core writes them | The same |

### 08 is two pull requests

Contract 08 counts 36 files. That is below `warn_files_per_pr`, so the size rule asks for no
split. It holds two review concerns all the same, and the plan splits by concern:

| Slice | Branch | Base | Est. counted | What it is | Boundary check |
| --- | --- | --- | ---: | --- | --- |
| 08a | `scan-declared-facts-08a-php-first-consumer` | `scan-declared-facts-03-saved-fields` | 24 | The PHP reader asks the table for the six rows of `encodes` that 01 has. The one place that applies a fact to a call, the entries on the record, the summary and its constant, `factstest`, `TestDeclaredFactsConformance`, `TestCompareDeclaredFacts`, the two baseline lines with their alert, and the two repairs of `strip_tags` (#860) | A record differs from the base only by its entries, or it is one of the two repairs |
| 08b | `scan-declared-facts-08-php-builtin-rows` | `scan-declared-facts-08a-php-first-consumer` | 18 | The kinds `independent` and `carries`, their 27 rows with their checks, the other consumers of the same names, and the repair of the hashes (#861) | The check script for 27 rows. A record differs only by its entries, or it is the repair |

- **Why.** 08a is the mechanism: the first writer of a saved field, an edit of an existing test,
  and a property that is easy to check, "nothing changes but the entries". 08b is data: rows that
  each can credit wrongly, and two new kinds. A reviewer judges them in different ways. Each
  withdrawal lands with the row that it belongs to.
- **One contract file, two pull requests,** as 06 has. The contract gets the slice table of two
  rows and says for each section which slice it is.
- **Which sections go where.** 08a: D-2, D-3 and D-4 for `encodes`, D-5, D-9, D-10, D-11, D-12,
  the part of D-13 for the six names, and of D-7 the classes for `strip_tags` and the comment
  before an argument. 08b: D-1, D-6, D-8, the rows, the rest of D-13, and of D-7 the classes for
  the hashes and for `carries`.
- The judged checkpoint is after 08b.

### What each contract needs rewritten

The contracts of the core were rewritten on 2026-12-28. These points remain.

| Contract | What changes |
| --- | --- |
| [08](08-php-builtin-rows.md) | The slice table has 08a and 08b, with the sections of each. The start gates name decisions 36 to 44 where they block it |
| [07](07-php-builtin-proof.md) | Its open questions G-1 and C-2 are decisions 36 and 37 |
| [01](01-table-and-lookup.md) | OQ-1 and OQ-2 are decisions 38 and 39 |
| [02](02-standard-and-known-exceptions.md) | Its three open questions are under decision 26 |
| [09](09-findings-baseline.md) | Its open questions are decisions 31, 35 and 40 to 43. DVWA is allowed if the owner follows the recommendation |
| 04, 05, 06 | Deferred. No change |

### The checkpoints

| Checkpoint | Offline | Judged, with `gemini-decision-1` |
| --- | --- | --- |
| The base, in 09 | [The metrics](#the-metrics) and the census, on the eight samples | One scan of each sample, about 980 requests. A second scan of vuln-nextjs, vuln-symfony and ThreatByte at the same revision as the control for noise, about 314 requests |
| After 07 | The records that moved, each with its class | Only the samples with a moved record |
| After 08a | The same table of moved records, for the two repairs of `strip_tags` | Only the samples with a moved record |
| After 08b, the last deliverable of the core | The same metrics, and one table with every record that moved against the base: the sample, the place, the family, the protection and the status before and after, the row or the reason | One scan of each sample, and the score against the keys by the evaluator |

**The paid scans are approved for this initiative.** The owner, 2026-12-28: "we can loosen this to
determine the possible benefit", and "the cost for paid scan with the decision model is very cheap
if we are more accurate and identify more vulnerabilities". Judged scans of the sample set with
`gemini-decision-1` are approved for the baseline and for each checkpoint. Another provider or
another model still needs the owner's word.

**The pass rule of the core.** No record is lost: a record is the same record by its identity, not
by the digest of its report. No known weakness of a key becomes Protected.
Every record that moved is listed with its class and is right against the source. No record
moves for a reason other than the classes of contract 07 and the three repairs of 08. A
difference smaller than that of the control is no result. The rule on
fewer records in Review is not a rule of the core: the core is not built to move that number.

## Deferred

Nothing here is built until the owner starts it. Each deferred contract keeps its number, its
file and its branch name. The first plan ordered them by what they move in the findings. The
purpose is centralization, so this section orders them first as a migration.

### The migration roadmap

Ordered by names that leave the readers for each pull request, and by risk. The counts are the
occurrences of the inventory, so they are upper bounds: no table moves as a whole, and each name
is classified again.

| Step | What moves | Names, as occurrences | Risk | Contract |
| --- | --- | ---: | --- | --- |
| Core | 33 PHP builtins that credit: 6 rows in 01, 27 in 08b | 33 names. They leave the reader only with decision 45 and R1 | Low | 01, 08 |
| R1 | The same 33 names at the other places of the PHP reader, and the slot by name, so that the fallback arms go | 105 occurrences in 12 files today | Low. No new credit | New, 18 |
| R2 | **The kind `operation`, for one reader and one family:** the command calls of Python. [The reasons](#the-first-step-after-the-core-the-kind-operation) are below | 28 names of one table. All 28 leave the reader | Low. An adding row cannot credit, and it needs no version. The check is that no record differs | New, 19 |
| R2b | The other operations of Python, and those of PHP | About 218 and 295 | Low, for the same reason. PHP uses the proof of 07 | New, 20 |
| R3 | The operations of JavaScript and TypeScript | 437 | Low for a function of a module. Higher for a method name, which is bound by where its receiver comes from. It needs the origin function of 10 | 10, then new, 21 |
| R4 | The operations of Java | 28 | Low | New, 22 |
| R5 | The crediting names of JavaScript | 289: `independent` 116, `carries` 73, checks and exits 69, `encodes` 17, `settled` 14 | Medium. A wrong row credits. 56 of the 116 are `jsIndependentResults`, which no kind means | 11, 15, 16 |
| R6 | The crediting names of Python | 166: `carries` 99, checks and exits 36, `settled` 16, `independent` 10, `encodes` 5 | Medium | 14 |
| R7 | The Twig names | 67 | Medium. It needs the lock-file proof, the package step and the version step | 04, 05, 06 |
| R8 | Render calls and trusted markup, in three readers | 85 and 27 | Medium. They change findings: new records, and `raw` in place of a wrong credit | 12, 13 |
| R9 | The shared table of path transformations | 28 | Medium. Shared code of every path record | 16 |
| R10 | The other crediting names of PHP: `stops`, `settled`, the rest of `carries` | About 95 | Medium | New |

- **`operation` is the largest group: 1,008 of the 1,849 occurrences.** The proposal moved it
  "last or never", because it moves no finding. Under the owner's purpose it comes first after
  the core, one family at a time.
- **The rule of 02 holds from the core on.** The roadmap only removes what is there.
- **Each step reports C1, C2 and C3** of [the centralization metric](#centralization), and its
  findings checkpoint.

### The first step after the core: the kind `operation`

The owner describes the long-term value as "language specific library and function detection so
these items will be identified and as needed sent to the judge". That is what the adding kinds
do: a row makes a call of a library a record of a family, and the record is then judged. They
are the larger group: 1,120 of the 1,849 occurrences only add a record, and `operation` alone has
1,008. The proposal said that operations "move last or never", because moving them changes no
finding. Measured against the owner's purpose that order is wrong.

**The recommendation: the first deliverable after the core is the kind `operation`, for the
command calls of Python.** It is R2 of the roadmap.

| For | The evidence |
| --- | --- |
| The names are a table already | `pythonCommandOps` in `scan/internal/langpy/command.go` maps 28 qualified names, such as `subprocess.run` and `os.system`, to a contract constant of `analysispacks`, a parameter name and one flag. That is the shape of a row: a symbol, a contract as a constant, an operand slot |
| The whole table can leave the reader | Three places read it: two in `command.go` and one in `dangerous_calls.go`. When they ask the lookup, no name of a command call stands in the Python reader. C2 is 0 for all 28 |
| The binding exists | The Python reader resolves a name through its imports (`qualifiedRaw`), and `nameAt` checks the scope since #781. The proof is `import`, and for a module of the standard library the row is a row of the language |
| A wrong row cannot hide a weakness | An adding row needs no version, no source and no check against the library. It gives a record, and the model judges it |
| It shows the owner's value end to end | One new row for one more process call gives a record that is sent to the judge, with no code in a reader |
| The contracts stay | The 91 operation contracts in `analysispacks` do not move. A row names one as a constant, so a rename breaks the build |

**What it needs.** The kind `operation` with its fields for the family, the contract and the
operand. The slot by parameter name. One fact that the table has today and a row has no field
for: whether the operand is a command string for a shell or a list of arguments. That is a field
of the kind, the same for PHP and JavaScript. The origin function of Python for a call, which is
the first part of 14. The field `Module` in the reference and in the key. The rows file
`declared_facts_python.go`. And the proof that no record differs: `TestCompareApplications` with
its equal mode, on the Python samples.

**What speaks against it, and how the plan answers.**

| Against | Answer |
| --- | --- |
| The names of operations stand at 207 places, and each reader reads the arguments in its own way | So the step is one reader and one family, where the names are one table. It is not "all operations". Each later family is a step of its own |
| Many names of JavaScript are method names, such as `findOne` and `readFile`, that are recognized on a receiver and not by an import | They need the proof of where the receiver comes from. For a package the proposal's answer is one row for the whole package, with the model's answer for the method. That is R3, and it is not first |
| It moves no finding | True, and it is the acceptance check: no record differs. The gain is the first measure, and the next library call costs one row |
| A list of the forms of a driver found 0 of 30 on other code | A row names one symbol with its origin. It never describes a form of code. The package row and the closed question cover what no symbol row names |

**The general rule stays first.** SQL is found by its statement text and needs no row. A package
that the scanner does not know still gets the closed question to the model
(`named_operation.go`), and the calls that were not followed still get theirs
(`unread_calls.go`). A row is the known answer for a name. It is never a condition for finding a
weakness: without a row the record or the gap is still there. `storePackages` in
`scan/internal/langjs/package_origin.go` is the model: one entry for a package, and the model
says what the call does.

### How far this design can go

"No hard-coded names" has a limit with the ten kinds. The inventory counted 3,492 occurrences of
names in the readers and the shared code.

| Names | Occurrences | Can they be rows? | What would move them |
| --- | ---: | --- | --- |
| The nine kinds, where a name means what its kind means | About 1,600 of 1,849 | Yes | The roadmap above |
| Names inside the nine kinds that mean something else: what a check accepts (41 of 51 places of that group), `jsIndependentResults` (56 names), `conversionCallees` (6), `phpTextFunctions` (41), a function that changes its argument, and the 10 PHP names that stay | About 250 | No. No kind states what they mean | A new kind for each meaning, decided once for every language. Or the model: what a check accepts is a question for the decision model today |
| Inputs, entries, access rules and data models of frameworks | 957 | No. The proposal leaves them as code: each kind of entry brings its input in its own way | New kinds for an entry, an input, an access rule and a model. That is a design of its own, and the largest open part of the purpose |
| Words of a language itself and of public standards | 686 | They are no library names: a header name, a method of the language | They stay with the readers |

So this design can centralize about 1,600 of 3,492 occurrences, a little under half. The 957
names of frameworks need a further design. For names that no row holds, the general method is
the decision model: it answers today for an operation that is known by its name only, and arm M
of [the trial](#the-trial) would measure whether a model that reads the source of the called
function can replace rows. That works only where the source of the package is there to read.

### The deferred contracts, and what reopens each

| Deliverable | Why it is deferred | The measurement that reopens it |
| --- | --- | --- |
| 04 · The lock-file proof in the Twig reader | It changes no status | The baseline shows Twig pages on samples, other than vuln-symfony, on which a checked row would give a field its place. Or #864 is built, and then 04 and 06 are what its gain needs |
| 05 · The seven Twig names leave the reader | It only withdraws credits, some of them right | 04 is built, and its count for decision 7 is small |
| 06 · The two Encore rows | The same, and it needs a download | 04 is built |
| 10 · The origin function of JavaScript | No sample is known to have a case of #808 | The baseline, or a user's report, shows a record that is wrongly Protected through a hidden name |
| 11 · The first rows of JavaScript | The ceiling: `Number` on 10 records in Review, `DOMPurify.sanitize` on 2 | The census of 09 at its base shows at least as many records with the callee as a blocker, and the owner finds that worth 10 and 11 together |
| 12 · Trusted markup, 13 · Render calls | They give new records and withdraw wrong credits. Their size on the samples is not measured, because neither shows as a gap | The evaluator counts, from the keys, the known weaknesses of the judged baseline that #801, #804, #819 and #300 describe. This is the likeliest next step |
| 14, 15 · The roots of Flask and of `sendFile` | They replace credits of today: 3 records of ThreatByte | A wrong credit of this kind is found |
| 16 · The receiver of a path transformation | It follows 10 and 14 | They are built |
| 17 · The rows that the census ranks | Its rows are the result of the census | The census of 09 |
| Arm M of the trial | It is a trial of the Twig rows | 04 is built. The owner has approved its requests |

## What the owner gets, and when

**Both measures, for each deliverable of the core.** The names are the 33 PHP builtins. Measured
at `fb85dfe7b`: each of the 33 stands as a quoted string in the PHP reader, 105 times in 12
files, and 4 of them also in the shared `php_effects.go`.

| After | Names in the table | Names that left the code of a reader | Findings |
| --- | --- | --- | --- |
| 09 | 0 | 0. It makes the count | The baseline |
| 07 | 0 | 0. It adds the proof of where a name comes from | Records move as the classes of the contract say |
| 01 | 6 rows of `encodes`, in `declared_facts_php.go` | 0. No reader asks the table yet | None |
| 02 | 6 | 0. From this day no new name may be added to a reader: a new name that credits is a row | None |
| 03 | 6 | 0 | None |
| 08a | 6 | **0 of 6.** The reader asks the table for the credit, but each name still stands in the `switch` of `callValues`, to select the saved word and to answer a call with a named argument | The two repairs of `strip_tags` |
| 08b | 33 rows | **0 of 33 leave the PHP reader.** 4 names leave the shared `php_effects.go`. The credit of all 33 comes from the table | The repair of the hashes |

**This is the honest state of the core against the purpose.** After 08b the table is the one
place that decides whether one of the 33 names credits, and every row has a recorded check. But
no name has left the reader's code, and a new PHP encoder would still need an arm in the reader.
[What it takes for the names to leave](#what-it-takes-for-a-name-to-leave-a-reader) is below, and
[decision 45](#decisions-for-the-owner) asks whether the core shall do it.

**What the core delivers.**

| The core gives | How it is known |
| --- | --- |
| A wrong credit by spelling can no longer be added. A new name that credits is a checked row, by the standard of 02 and the test of 01 | The rule, and `TestDeclaredFactsValid` |
| A function of the project with the name of a PHP builtin is read as project code | The six cases of #809, in 07 |
| `md5($x, true)` and `strip_tags($x, '<a>')` are no longer credited as safe | The repairs of 08, each with its row |
| A record names the row that its credit rests on | `declared_facts` on the record, in 08 |
| One checked place for the next library name, with its generated page | 01 |
| A baseline, offline and judged, that measures any later row | 09 |

**What the core does not deliver.** A large change of the metrics on the samples. The verified
numbers say why: of 985 records in Review, the rows of the whole initiative could move 33 to 61,
and about 24 of 155 Protected records rest on a name, of which those that were looked at seemed
right. The core is expected to move a handful of records on DVWA and perhaps none elsewhere. Its
value is that the scanner stops crediting by spelling in the reader that does it most plainly, and
that every later step is measured. Which meaning of "fewer false positives" the goal uses is
still open: [decision 35](#decisions-for-the-owner).

| After | Statuses that change | Measured or expected |
| --- | --- | --- |
| 09 | None | It is the measurement |
| 07 | Records leave Protected where a function of the project hides a builtin. In two forms that PHP resolves to the builtin a record moves toward Protected | Expected: few or none on the samples. The six programs of #809 are the proof |
| 01, 02, 03 | None. This is an acceptance criterion | |
| 08 | Records leave Protected for the three repairs. No right credit is lost | Expected: a handful on DVWA, which has 4 uses of `strip_tags` and 22 of the hashes. Measured at the checkpoint, record by record |

**The first plan, for the deferred part.** The rows below are unchanged. They say what each
deferred deliverable would move.

| After | Statuses that change | What that means for the goal |
| --- | --- | --- |
| 04 | None | The Twig rows and the count for decision 7 |
| 05 | Records leave Protected, in a project without a lock file or outside the checked range | The rule on locked versions holds for the seven Twig names |
| 06 | Records leave Protected in a project that requires the Encore bundle and does not lock it at a checked version. On a copy of vuln-symfony that requires and locks the bundle: 2 of 15 escaped fields, as today | With [#864](https://github.com/zazzcode/zazzles/issues/864) about 9 of 15 are expected, not measured |
| 10 | Records leave Protected where a local, a parameter or a destructured name hides a trusted name in JavaScript | True positives: the rows of [#808](https://github.com/zazzcode/zazzles/issues/808). Expected: the samples may have none |
| 11 | Toward Protected: `Number` on 10 records in Review. A fact for `JSON.parse` or an `Object` function can point toward Confirmed | Measured on saved reports |
| 12, 13 | New records from 13, and from 12 `raw` or `unknown` in place of a wrong `encoded`. Each new record is at most one more paid request for each scan | True positives: [#801](https://github.com/zazzcode/zazzles/issues/801), [#804](https://github.com/zazzcode/zazzles/issues/804), [#819](https://github.com/zazzcode/zazzles/issues/819), [#300](https://github.com/zazzcode/zazzles/issues/300). Expected |
| 14, 15 | Mostly none | The credits of today get a proof |
| 16 | Records leave Protected where a name `path` is no module | Two rows of #808. Expected |
| 17 | Toward Protected, for the names that the census ranks | Not known before 09 |

The index has the same account by kind of gain, with its sources: [where it will improve
findings](index.md#where-it-will-improve-findings).

**Said plainly, with what was measured on 2026-12-28.** The numbers are of the saved judged
reports of seven samples, of the scanner at `676776b3d`. An independent agent derived them again
([the census](#the-gap-census)).

- Moving a name that a reader credits today into a row changes no finding. The metrics move in
  three ways only: a new row for a name that gives `unknown` today, a wrong credit that is
  withdrawn, and an adding kind that gives a record that is missed today.
- **The ceiling for fewer records in Review.** The seven reports have 1,775 records, and 985 are
  in Review. 651 of those are records about input validation, outbound requests or the flow of a
  rendering, which a fact about a callee should not move. Of the other 334, 61 name a library or
  a builtin in a gap, and on 33 of them that callee is a listed blocker. So the rows of this
  initiative can move a few dozen of 985 Review records on these samples, not hundreds.
- **Where they are.** vuln-nextjs 29, vuln-django-play-plus 17, Juice Shop 11, vulnapp-python 3,
  vuln-symfony 1, DVWA and ThreatByte 0. So the JavaScript samples gain most, by a small number.
- **The libraries that the proposal identified** are nearly absent from the gaps, because the
  readers credit them already: `DOMPurify.sanitize` on 2 records, `entities.encode` on 2. Their
  rows give today's credits a proof.
- **The credits that rest on a name today** are about 24 of 155 Protected records. The ones that
  were looked at seemed right. So the withdrawals of 05, 07 and 08 are expected to move few
  records on the samples, and a correct credit that is lost for a missing lock file is new noise.
- **The larger numbers are elsewhere.** The [scanner comparison](../../../../docs/scan/scanner-comparison.md)
  counts 256 known weaknesses that are missed on nine applications, and 181 of them are of a kind
  that has no check in that language. No row repairs that.

The plan does not promise a size before 09 has measured it at its base.

## Work bundle

The initiative [index](index.md) names the outcome and the owner. The owner asked for this work on
2026-12-28. No milestone is assigned in the [roadmap](../../../project/implementation-plan.md).

| Review question | Where to look |
| --- | --- |
| What do we know today? | The [inventory](../../../evaluation/unread-code-facts-inventory.md), counted at `f726a044b`. [What moved since the proposal](#what-moved-since-the-proposal) |
| What does the owner decide? | The [proposal](../../../proposals/unread-code-facts.md), and [decisions for the owner](#decisions-for-the-owner) here |
| Where do the responsibilities and the data move? | [The path of a fact through the scan](../../../proposals/unread-code-facts.md#the-path-of-a-fact-through-the-scan), and [shared design and decisions](#shared-design-and-decisions) here |
| What does the code look like? | The proposal's implementation plan: [the types](../../../proposals/unread-code-facts-implementation.md#the-types), [the ten kinds](../../../proposals/unread-code-facts-implementation.md#the-ten-kinds), [example files](../../../proposals/unread-code-facts-implementation.md#example-files) |
| What example can a reviewer try? | The page `{{ items\|length }}<p>{{ q }}</p>` in a project with a `composer.lock`. [The combined check](#the-combined-check) follows it |
| How do we know the overall change works? | [Verification and review](#verification-and-review) |

The proposal's implementation plan said that it would be moved here without a change. It is not
moved. It stays in `.zazz/proposals/` as the design record, and this plan cites it by section.
This plan owns the order, the pull requests, the sizes and the decisions. On those this plan
holds, and [what moved](#what-moved-since-the-proposal) says where. The design itself is the
proposal's: where this plan sums up a type, the lookup or a rule, the cited section of the
proposal governs, unless this plan names a difference. It names two: [the wording](#s9--the-standards-wording)
and [where a miss is counted](#s4--a-miss-is-never-silent).

## What moved since the proposal

The proposal checked its names on `stage` at `3fe716b27` and on two draft branches. This plan
checked them again at `fb85dfe7b`, with scoped `rg` on declarations.

**The state of the pull requests and issues.**

| Item | The proposal says | Today |
| --- | --- | --- |
| [#788](https://github.com/zazzcode/zazzles/pull/788), the Twig reader | A draft. Slice 1 waits for it | Merged into `stage` on 2026-12-28. Its files and names are on `stage`: write "on `stage`", not "draft #788" |
| [#856](https://github.com/zazzcode/zazzles/pull/856), the eight expectations | A draft, stacked on #788 | Merged into the branch of #788 on 2026-12-28, and so on `stage` |
| [#781](https://github.com/zazzcode/zazzles/pull/781), the Flask roots | An open draft | Merged on 2026-12-28. `nameAt` on `pythonFlow` is in `scan/internal/langpy/settled_paths.go` |
| [#850](https://github.com/zazzcode/zazzles/pull/850), the proposal itself | Open | Merged on 2026-12-28 |
| The three wrong credits of PHP and the one of Python | "The lead files them as issues" | Filed: [#860](https://github.com/zazzcode/zazzles/issues/860) (`strip_tags`), [#861](https://github.com/zazzcode/zazzles/issues/861) (`array_search` and hashes with raw output), [#862](https://github.com/zazzcode/zazzles/issues/862) (`fastapi.HTTPException`) |
| [#864](https://github.com/zazzcode/zazzles/issues/864), [#808](https://github.com/zazzcode/zazzles/issues/808), [#809](https://github.com/zazzcode/zazzles/issues/809), [#818](https://github.com/zazzcode/zazzles/issues/818), [#821](https://github.com/zazzcode/zazzles/issues/821), [#329](https://github.com/zazzcode/zazzles/issues/329) | Open | Open |

**Names and places.**

| The proposal says | In this checkout | What the plan does |
| --- | --- | --- |
| The initiative directory is `initiatives/declared-facts/`, and the plan is moved into it | The owner named the directory `initiatives/scan-declared-facts/` | This directory. A specification writes this path, never the proposal's |
| One rows file for each package family: `declared_facts_php_builtins.go`, `declared_facts_php_twig.go`, `declared_facts_js_express.go` | The owner decided on 2026-12-28: one rows file for each language | `declared_facts_php.go`, `declared_facts_js.go`, `declared_facts_python.go`, `declared_facts_java.go` ([S1](#s1--the-types)) |
| The contract of slice 1 is `01-table-and-lock-proof.md` | Slice 1 is four deliverables here | [The names](#specifications-to-write) are those of this plan |
| `twigMarkupFunctions`, `callWrite`, `twigCombined`, `twigWrite` in `twig_write.go`; `twigRender`, `twigField` and `settle` in `twig.go`; `twigLayout` with `output`, `loop`, `block`, `other`; `twigFrame.end`; `twigDeclared`; `symfonyProject.requires`; `phpTextFunctions` | All exist on `stage`, with the meaning that the proposal gives. `callWrite` reads `t.flow.symfony.requires`. `twigDeclared` is a method of `phpSet` | No change |
| "`Foundation` in `internal/sensitivefields/load.go`" builds its list once with `sync.OnceValue` | True. `Foundation` is a variable that holds the function, not a declared function | A specification cites the variable |
| The ten names of `nativeCall` in `scan/internal/langjs/js_summary_witness.go` | That file has a method `nativeCall` on `jsWitnessCompiler`. A second function of the same name is in `scan/internal/langjs/document_operand_values.go` | The outline for JavaScript names both. Its contract says which one it replaces |
| The Java call is recorded by `recordOperation` "through `templateBinding`" | `recordOperation` in `scan/internal/langjava/invocation.go` calls `recordCode` with `templateBinding` or `scriptBinding`. Both are variables of the type `codeBinding` | Only a later Java row needs this. Noted for that contract |
| The two lines for `TestArchitectureBaseline` | The two places are in `scan/cli/architecture_baseline_test.go`: the line that sets `report.SharedCode, report.SensitiveFields` to nothing, and the line that clears `SensitiveFieldEntries` of each use | [Decision 6](#decisions-for-the-owner) names them. The edit is in deliverable 04, not in the first one |
| `TestTwigMarkupFunctions` passes `twigEncoreComposer` in 24 of its cases | The constant is used 24 times in `twig_known_test.go` and once in `twig_generated_test.go` | No change |
| Nothing in `scan/` reads `composer.lock` | True. Only tests of `agent/cli` mention the file | Deliverable 04 adds the reader |
| The interpreters for the checks: PHP 8.6.0, Node 24.21.0 | Both are on this computer at those versions | The language rows of 08 can be checked offline |
| Two `vendor/` folders with `twig/twig` 3.21.1 and 3.31.1 and `symfony/twig-bridge` 6.4.22 and 6.4.51 are on the computer | **Not found** by a search of the development folder. See [not verified](#not-verified) | Deliverable 01 needs them for the check of its seven rows. It stops and asks if they are not there |
| The line numbers of the inventory | They are those of `f726a044b`. Three reader changes merged since | Deliverable 02 looks up every place of the list again at its own base |

**Catalog rows that are stale and are not this plan's to edit.** The root
[index](../../index.md) still says "In review" for #788, #781 and #779. All three are merged.

## Decisions for the owner

The owner decided one point on 2026-12-27: the rows are typed rows in Go. The twelve decisions of
the [proposal](../../../proposals/unread-code-facts.md#decisions-for-the-owner) are open. This plan
is built on the recommended answer of each. The table says what the plan assumes, what waits for
the answer, and what changes if the owner says no.

### The state after the pivot

**This is the table that the lead takes to the owner.** It has every decision that the core
needs now. The tables after it are unchanged, so that every number keeps its question.

**Answered.**

| Decision | Answer |
| --- | --- |
| The format | Typed rows in Go. The owner, 2026-12-27 |
| The purpose and the first measure | Centralization: no library or function name hard coded in a reader. The owner, 2026-12-28 |
| One rows file for each language | The owner, 2026-12-28: "we would have a file (Go data structure) for each language". [S1](#s1--the-types) has the layout |
| The core in place of the first plan | The owner, 2026-12-28: "I'm good with your recommendations". This answers 4 and 19: the proposal's slice 1 is not the first thing to build, and 07 comes before 01, after 09 |
| 10, 18, 27 · Paid measurement | Yes, for `gemini-decision-1` within this initiative. The owner, 2026-12-28: "we can loosen this to determine the possible benefit", and "the cost for paid scan with the decision model is very cheap if we are more accurate and identify more vulnerabilities". Another provider or model still needs approval. Arm M of decision 10 waits for 04 |

**Needed now, for the core.**

| # | The question, in one sentence | Recommendation | Blocks |
| ---: | --- | --- | --- |
| 1 | May a checked row credit a protection from code that the scanner did not read? | Yes | 01, 02, 08 |
| 12 | Is the wording for the standards approved, with the amendment of 15? | Yes | 02 |
| 13 | May the proposal's slice 4 be 07 and 08, and 08 be two pull requests? | Yes | The review shape |
| 14 | May the wording land in a pull request of its own? | Yes | 02 |
| 15 | May the list of known exceptions have two parts, of which only the first is closed? | Yes | 02 |
| 16 | May the list be a page of its own, with a `length_exception` that this answer records? | Yes | 02 |
| 21 | Is a missed place listed in part 1 only with proof that it stood in the code at the list's commit? | Yes | 02 |
| 26 | Is the text of the standard in contract 02 approved, with the blocks that differ from the proposal: the section on the list, the paragraph of `scan-design.md`, step 4 of `general-detection.md`, the item of `testing.md` and "four responsibilities" in `code-structure.md`? | Yes | 02 |
| 6 | May two lines be added to `TestArchitectureBaseline`, so that its digest leaves out the two new fields? | Yes, in 08a | 08 |
| 17 | Shall that test pin the entries of `declared_facts`? | Not now | Nothing |
| 22 | May 29 names stay in the reader as selectors of the saved word, while the row alone gives the credit? | Yes | 08 |
| 25 | Is the edit of the count table by each row-adding pull request approved once? | Yes | 08 |
| 24 | Is "a function in an unread file, such as `vendor/`, is not seen" an accepted limit of 07? | Yes, with an issue | 07 |
| 36 | May two forms that PHP resolves to the builtin move toward Protected in 07? | Yes | 07 |
| 37 | Does a project's global function with the name of a builtin win and get read? | Yes | 07 |
| 38 | Is the table of context words of contract 01 the meaning of the check? | Yes | 01 |
| 39 | Is "a row of the language applies at any PHP version" an accepted limit? | Yes, with an issue | 01, 08 |
| 45 | Shall the names leave the PHP reader in the core, which means that the row says what the reader saves, in place of 29 selectors in the `switch`? | Yes. It is the purpose. It reverses the recommendation on 22 | 08 |
| 44 | May a hash with a named `binary: true` keep today's wrong credit, and the 33 entries stay listed with a note? | Yes, with an issue | 08 |
| 31 | May a marked case cut from a sample be a test fixture, and from which samples? | Yes: the MIT and Apache samples and DVWA. No: vuln-symfony and vuln-django-play-plus ([the licences](#the-licences-of-the-samples)) | The cases of 09, 07 and 08 |
| 40 | Is the list of judged scans of contract 09 confirmed? | Yes | 09 |
| 42 | Shall `input_helper_unresolved` join the gap kinds of the census? | Yes | 09 |
| 43 | Who is the evaluator? | A separate Opus agent with no access to the builders' drafts | 09 |
| 35 | Which meaning of "fewer false positives" is the goal? | Both, reported apart. The second needs about 82 hand labels by the evaluator, once, at the baseline | The second meaning in the reports of 09. Nothing else |
| 41 | Shall rule 3 ask for a record of the class "a credit with proof" in each group? | Not for the core | Nothing in the core |

That is 25 decisions. 21 of them block a deliverable of the core. A yes to 45 is a no to 22.

**Not needed in the core.** Each waits with its deferred deliverable: 2, 3 and 5 with 04, because
the core has no row of a package and its first kind is `encodes`. 7, 8, 9 and 20 with 04 to 06.
23, because the reader's arm answers a named or a spread argument as today. 28, 29, 30, 32, 33
and 34 with 10 to 17. 11 is later.

### The decisions, as first asked

| # | Question | The plan assumes | Blocks | If the owner says no |
| ---: | --- | --- | --- | --- |
| 1 | May a checked row credit a protection from code that the scanner did not read? | Yes | 01, whose seven rows all credit, 02, and every deliverable that uses the table to credit: 04, 05, 06 and 08. Not 07, which uses no table and only withdraws wrong credits | The table holds the three adding kinds only. 01 to 06 and 08 are not built. Of this plan only 07 is built as written, and it still closes #809. A new plan starts from the kinds `operation`, `render` and `trusted_markup` |
| 2 | Is the lock file of the owning project enough proof for a name without an import, such as a Twig filter? | Yes | 01 (the proof `locked`), 04 | The Twig names stay in the reader as known exceptions. 01 loses its seven rows, and 04, 05 and 06 are dropped. The order becomes 07, 01, 02, 03, 08. 01 keeps the types, the lookup and the row tests, and takes its first rows from the list of 08: PHP builtins of the kind `encodes`. 02 and 03 are unchanged. 08 is then the first writer, and it takes over what 04 owns for every reader: the collector of misses, the helper `factstest` with the conformance test of `langphp`, the two test lines of decision 6, which then blocks 08, the paragraph of `analyzers.md` on what Protected needs, and the link to the generated page from `docs/scan/README.md` |
| 3 | Must a crediting row of a package have a locked or exact version? | Yes | 01 (the version step of the lookup), 05 | The lookup has no version step, and a checked range means nothing. 05 shrinks: a project with a range in `composer.json` keeps its credit, and only a project whose files do not name the package at all still loses it, by step 3 of the lookup |
| 4 | Is the proposal's slice 1 the first thing to build? | Yes: deliverables 01 to 04 | 01 to 04 | 01 to 06 and 08 are not built until the owner names another first step. 07 needs no table and can still be built |
| 5 | May `writes` be the first kind, although only the PHP reader has names for it? | Yes | 01, which records the exception | The same as a no to decision 2: the Twig names stay in the reader, 04, 05 and 06 are dropped, the order becomes 07, 01, 02, 03, 08, 01 takes its first rows of the kind `encodes` from the list of 08, and 08 takes over the parts of 04 that the row of decision 2 names. `encodes` has names in three languages |
| 6 | May two lines be added to `TestArchitectureBaseline`, so that its report digest is taken without the two new saved fields? | Yes, both lines in deliverable 04. Only the line for the summary can fail a test in 04, because no fixture has a `composer.lock`. The line for the entries of a use is first proven in 08 | 04, and 08 through it | 04 stops before it starts. How the fields are saved needs another decision, and 03 waits for it |
| 7 | Shall the removal of the seven names from the reader wait for the count of 04 and a decision of its own? | Yes | 05 | 04 and 05 are one pull request. A project without a lock file loses the credits at once, and the measurement is that of 05 |
| 8 | May two existing tests get a `composer.lock`, in a draft of their own with the test change alert? A yes also accepts that a project which requires the Encore bundle without a locked, checked version loses the credit that it has today | Yes | 06a and 06b | The two Encore names stay in `twigMarkupFunctions` for good, as a known exception, bound by a requirement in `composer.json`. 06 is dropped |
| 9 | May the source of `symfony/webpack-encore-bundle` be downloaded? | Yes | 06a and 06b: the lock file that 06a gives the two tests needs a checked version, so the download and the check come before 06a. Arm M has 60 requests in place of 56 | 06 is dropped: its rows have no check |
| 10 | May arm M of the trial spend 56 paid requests on `gemini-decision-1`? | **Held.** The plan does not assume a yes | Arm M only | Only the offline arms run. No deliverable changes |
| 11 | May a project later add a fact file of its own, for adding kinds? | Later | Nothing | Facts come only from this repository |
| 12 | Is the proposed wording for the standards and the architecture documents approved, with the amendment of [decision 15](#decisions-for-the-owner)? | Yes | 02, and through it 04, 05, 06 and 08. Not 07 | 02 cannot land, and 04 cannot either: the standards would forbid what it builds. 07 can still be built |

**Decisions that the planning added.** Each has a recommendation.

| # | Question | Recommendation | Blocks | If the owner says no |
| ---: | --- | --- | --- | --- |
| 13 | May the proposal's slice 1 be four pull requests, and its slice 4 two? | Yes. As one pull request slice 1 is in the warning band of the [size rule](../../../standards/pr-slices.md#limits-and-checkpoints), and it holds four review concerns: the lookup, the owner's rules, a saved contract with two readers, and the Twig reader | The review shape of 01 to 04 and of 07 and 08 | Slice 1 is one pull request of about 60 counted files. It needs the planned split or the small-remainder reason in its body, and one reviewer sees all four concerns at once |
| 14 | May the wording for the standards land in a pull request of its own, second in the stack, in place of "with slice 1"? | Yes. On that day the table exists and no reader asks it yet. Every sentence of the wording is true of the scanner then. The proposal asked for exactly that | 02 | The wording moves into 04. That pull request then carries the owner's rules, a closed list and the Twig reader together |
| 15 | The proposed wording says that a new name that credits must be a row "in every case". It also lists places that stay for good because no kind of the table can hold them. May the wording be amended so that the list has two parts, as [S9](#s9--the-standards-wording) gives it? | Yes. Every place stays on the list, so the sentence "two ways only" stays true. Part 1 is closed: no place and no name is added to it after 02. In part 2 a new name, or a new place such as a function for a new framework, is specific code that its specification justifies, and the change that adds it lists it. The reason is below the table | 02 | The wording lands as proposed. A new name of an access rule, of an entry or of a check then has no lawful form until the table has a kind for it, and the proposal says that it never will |
| 16 | Where does the list live? | In a page of its own beside the standard, `declared-facts-known-exceptions.md`, so that an agent that adds a row loads the rules without the list. With all 462 places the page is about 600 lines, which a new standard may have only with the owner's [explicit approval](../../../standards/markdown-structure.md#when-approval-is-required). The owner approves a `length_exception` for it with this decision: the approval of record is the owner's comment on the plan pull request that answers this decision, with the login, the date and the link that the front matter needs | 02 | The builder splits the list by part into two pages, each below the length that needs approval |
| 17 | Shall `TestArchitectureBaseline` pin the entries of `declared_facts`, as it pins the entries of the sensitive-field list? | Not now. The entries are proven by the tests of 04. A pin changes the golden file of two fixtures, which is a change of an existing expectation. Decide it again at 08, when a second place of the PHP reader writes entries | Nothing | 04 changes the golden file of `symfony/coverage` and `symfony/twig`, with the test change alert |
| 18 | May one judged scan of vuln-symfony be made before 01 and one after 08? | Yes, if the owner wants the result in the statuses that a user sees. The offline arms count facts, and a real scan always uses a decision model ([paid model calls](../../../standards/project-preferences.md#paid-model-calls)). The standing permission covers one judged scan when the owner asks for it | Nothing. It is a measurement. [Decision 27](#decisions-for-the-owner) asks for the wider set | The result is stated in saved facts only: context, protection, gaps |
| 19 | Shall 07 be built first, before 01? | **Yes,** since the owner's direction of 2026-12-28 that the work must improve the findings metrics. 07 and 10 need no table and no change of a standard, and each withdraws wrong credits. [The order by value](#the-order-by-value) puts 09, 07 and 10 before 01 | The bases of 07, 10, 01 and 08 | 07 and 10 keep their places after 04 and 08, and the first deliverable that can move a finding comes four pull requests later |

**Decisions that the contracts added.** The writers of the eight contracts found these. Each
contract names the decision in its open questions.

| # | Question | Recommendation | Blocks | If the owner says no |
| ---: | --- | --- | --- | --- |
| 20 | May `twig/twig`, `symfony/twig-bridge` and `symfony/form` be downloaded at the two checked versions each, into a folder outside the repository, if the folders of 2026-12-27 are not on the computer? Decision 9 covers the Encore bundle only | Yes. The seven rows of 01 need their check run again, and 04 compares generated pages with the real Twig | 01, 04 | 01 stops until the owner shows where the packages are. The rows cannot keep a check that nobody ran for this change |
| 21 | A place that credits is found after 02 and is not on the list. May it be listed in part 1 only with the proof that it stood in the code at the commit that the list names? | Yes. A place of that commit that was missed is a correction of the list. A place that is newer is never listed in part 1: it is a row, or its credit is removed | 02 | The proposal's bullet lands: "the change that finds it lists it or removes the credit". Part 1 is then not closed |
| 22 | A row of `encodes` cannot say whether the saved word is `encoded` or `sanitized`, and a row of `independent` cannot say `numeric` or `non_content`. May 29 names stay in the `switch` of `callValues` as selectors of the saved word, while the row alone decides whether there is a credit? | Yes, for 08. No saved word changes. A field for it is a change of two kinds for every language, and is decided when a second reader needs it | 08 | The kinds get a field for the saved word before 08 is built, or the owner accepts that saved words change, with the list of records that move |
| 23 | 08 builds the slot `Arg` only. A call of one of the 33 builtins with a named argument or with `...` then gets no fact. Is that an accepted fourth loss of credit, if the count on the fixtures and samples is not zero? | Yes, listed record by record. The reader cannot map such a call to the row, and no proof means no fact | 08 | 08 builds `ArgNamed` and the reading of a spread argument first. It grows by that reader code |
| 24 | The proof of 07 does not see a function that an unread file declares, such as a file under `vendor/`. Is that an accepted limit? | Yes, with an issue before the pull request is ready. The stricter way gives no proof in any file with a namespace and withdraws most credits of a modern project | 07 | 07 gives no proof in a file with a namespace. The contract lists the records that leave Protected for that reason alone |
| 25 | `TestDeclaredFactsCount` holds a small table that every pull request with a new row edits. Is that edit approved once, without the test change alert each time? | Yes. The table exists so that growth shows in review, and the pull request body states the counts | 06b, 08, and every later row | Each pull request that adds a row carries the alert for that one line |
| 26 | Decision 12 approves the proposed wording. For the new standard that wording was an outline. Is the text of the standard in [contract 02](02-standard-and-known-exceptions.md) approved as the rules of declared facts? It includes two things that go beyond [S9](#s9--the-standards-wording): the new paragraph of `scan-design.md` is a fifth amended block, and block L of the contract, the section of the standard on the list, says more than S9 gives | Yes | 02 | The owner marks what to change, and the contract is updated before 02 starts |

**Decisions that the owner's direction of 2026-12-28 added.** The owner widened the deliverable
to the first libraries in three language groups, asked for a measured change of the findings, and
allowed excerpts of the samples in the tests.

| # | Question | Recommendation | Blocks | If the owner says no |
| ---: | --- | --- | --- | --- |
| 27 | May six judged scans be made with `gemini-decision-1`: one sample of each language group, before 01 and after the last deliverable? | Yes. Only a judged scan gives the statuses that a user sees, and only a Confirmed record counts for or against a key. The samples: Juice Shop, DVWA and vuln-django-play-plus. The smallest useful set is two scans of one sample | The user-visible part of [the metrics](#findings-metrics) | The result is stated in saved facts only. "Fewer false positives" is then a count of records whose protection changed, not of statuses |
| 28 | May the sources of the packages of 11 to 15 be downloaded for the checks, at the versions that the samples lock: `escape-html`, `sanitize-html`, `he`, `entities`, `dompurify`, `handlebars`, `ejs`, `express`, `send`, `flask`, `werkzeug`, `markupsafe`, `PyYAML` and `Django`? | Yes, into a folder outside the repository. A crediting row without a check is refused by the test | 11, 12, 13, 14, 15 | Only rows of the languages themselves are built, which need an interpreter and no download |
| 29 | Against [#808](https://github.com/zazzcode/zazzles/issues/808): shall every place of the JavaScript reader that credits by a trusted name use the one origin function, also where the place holds a check or an operation? | Yes. It is the issue's own advice, and one function that some places skip is the fragile form | 10 | 10 takes seven of the twelve rows. Rows 7, 8 and 11 stay open in the issue |
| 30 | The shared table of path transformations: shall it stay in `parse`, with its receiver bound by the origin functions, in place of a new field on rows of `carries`? | Yes. It is the smaller way: no new field, and no kind changes its meaning | 16 | Rows of `carries` get a field for the shape of a transformation, for every language, and 16 waits for that design |
| 31 | The standard says "Fixtures are synthetic" and that no name of a sample enters a test fixture. May it get one exception: a marked regression fixture cut from a sample, as [S12](#s12--sample-excerpts-as-regression-fixtures) gives it? And from which samples may code be copied? | Yes. Copy only from samples under the MIT or Apache licence and from our own: Juice Shop, ThreatByte, vuln-nextjs, vuln-django-play-plus, vuln-symfony. Do not copy DVWA, which is under the GPL, version 3: measure it from its checkout | S12, and the fixtures of 09 to 17 | The tests stay synthetic. The samples are measured from their checkouts only, and no test in CI shows the metric |
| 32 | Shall the crediting rows of JavaScript and Python (11, 14) be built before the withdrawals of PHP (08, 05)? | Yes. The metrics then move in the owner's direction early. 08 and 05 take credits away, and their order among the later deliverables changes no result | The order of the stack above 04 | The numeric order: 05 to 08 before 09 to 17 |
| 33 | Shall [#864](https://github.com/zazzcode/zazzles/issues/864) become a deliverable of this initiative? It is reading of the project's code and no row, and it is what brings about 7 of 15 escaped fields of vuln-symfony back | Yes, as a deliverable of its own after 06, with a contract that is not planned here | The largest known reduction of false positives in PHP | #864 stays an issue. On vuln-symfony the initiative alone shows at most 2 of 15 |
| 34 | The census shows records whose gap names a call of an object-relational mapper, such as `get_object_or_404` and `objects.filter` of Django: 23 and 24 records, 12 and 11 of them in Review, and a blocker on 4 and 1. The proposal leaves data models of frameworks as code. Shall 17 take such names as rows of `operation`, where a check allows it? | Decide after 09, with the count for each name | 17 | 17 takes names of the languages and of the packages only |
| 35 | Which meaning of "fewer false positives" is the goal: fewer Confirmed records at safe places, which the scanner comparison counts and of which there are 22, or fewer safe records in Review, which nobody counts today? | Both, reported apart. The rows of this initiative work on the second. For the second, the evaluator labels the Review records of the three judged samples as safe or not, once, at the baseline | The pass rule of [the metrics](#findings-metrics) | Only the first is reported. Then a crediting row can show no gain, because it moves no Confirmed record |

**Decisions that the contracts of the core added.**

| # | Question | Recommendation | Blocks | If the owner says no |
| ---: | --- | --- | --- | --- |
| 36 | 07 lets two forms move toward Protected: a call that PHP resolves to the builtin, in a file that declares that name in another namespace, or written with a leading `\`. Accept? | Yes. It is the builtin by PHP's rule, and the arms without a check credit these forms today | 07 | 07 keeps the same-file check of today as one more condition, and withdraws a right credit from `md5` and the other arms that have no check |
| 37 | A project declares a global function with the name of a builtin, such as a polyfill. Does the definition of the project win and get read, in every file? | Yes, as the safety rule says. The checkpoint after 07 states how many records of the samples are in this class | 07 | The builtin is credited whenever the name is in the list of PHP's own. A project that runs on a PHP without that function is then credited for code that never ran |
| 38 | Is the table of context words in contract 01 the meaning of the check of an `encodes` row, also for `urlencode` and `rawurlencode`, for which no run was recorded? | Yes. It is stricter than the proposal's words, and a row that the run refuses halts before 08 | 01 | The contexts of those two rows wait for the owner's own definition |
| 39 | A row of the language has no version: a row checked on PHP 8.6.0 applies to a project on any PHP. Accept as a stated limit? | Yes, with an issue. The page says on which version each row was checked | 01, 08 | Rows of the language get a range of interpreter versions, and the reader must read the project's PHP version |
| 40 | Confirm the list of judged scans of contract 09: eight samples at the baseline, three control scans, then only the samples with a moved record, and all eight at the end, with `gemini-decision-1` | Yes | 09 | The lead brings a shorter list |
| 41 | Rule 3 of the pass rule can pass when gaps fall and no record moved toward Protected. Shall it also ask for one record of the class "a credit with proof" in each language group? | No, for the core: it is not built to move that number. Decide it again when a deferred deliverable is reopened | Nothing in the core | The core cannot pass rule 3 outside PHP |
| 42 | Shall `input_helper_unresolved` join the four gap kinds of the census? | Yes. It names a call that receives the value before its use | 09 | It is counted apart, in no rule |
| 43 | Who is the evaluator that reads the keys? | A separate Opus agent that the lead starts for each judged checkpoint, with no access to the builders' drafts | 09 | The lead names another |
| 45 | With the selectors of decision 22, no name leaves the PHP reader in the core. Shall the row say what the reader saves, so that the 29 arms go? For `encodes` that is one field: the function encodes, or it removes. For `independent` the saved word follows the class, and then `crc32` is saved as `numeric` and not as `non_content` | Yes. The owner's purpose is that no function name is hard coded, and the field is a fact about the function that holds in every language. The records whose saved word changes are listed, and the owner accepts the list | 08 | The 29 names stay in the `switch` as selectors. The centralization metric of the core then reads 0 of 33 |
| 44 | A hash with `binary: true` written by name keeps the wrong credit of today after 08, and the entries of the 33 names stay on the list with a note, until a slot by name is built. Accept? | Yes, with an issue. Both follow from the rule that no right credit is lost | 08 | 08 builds the reading of a named argument first |

**Why decision 15 is asked.** The proposed text of the list says: "No place is added, and no name
is added to a place. A new name that credits MUST be a row." The proposed text for general
detection adds "in every case". The same list has places that stay for good, because each "is no
kind of the table": what a check accepts, the language of a template, an input, an entry, an
access rule or a data model of a framework. The inventory marks a part of the 169 places of the
crediting kinds in that way, and all 293 places for frameworks, of which some credit. For such a
place both sentences cannot hold: a new decorator of a framework that checks a login credits, and
it has no kind. Taking those places off the list is no answer, because the rewritten sentences of
tracing and scan design would then be false: they allow a declared fact or a listed place, and
nothing else. So every place stays listed, and the rule for a new name differs by part.

**Decisions that a later contract needs,** not now: which way the shared table of path
transformations goes (the proposal's slice 7), how narrow the JavaScript slice is against
[#808](https://github.com/zazzcode/zazzles/issues/808), and the downloads that the JavaScript rows
need. They are in [the outlines](#outlines).

## Shared design and decisions

**After the pivot:** [what the core changes in the contracts](#what-the-core-changes-in-the-contracts)
says which parts of S1, S2, S4, S6 and S9 the core builds, and which wait for the first row of a
package. Where the two differ, the core holds.

Each rule is stated once here. A specification cites the section and adds only what its own
deliverable needs. The full design is in the proposal: this section fixes what the deliverables
share, names the deliverable that owns each part first, and says what later deliverables must keep.

### S1 · The types

**Owner: 01** for the reference, the origin, the row and the lookup. **Owner: 03** for the two
saved types. A deliverable builds only the part that its rows use
([anti-slop rules](../../../standards/code-structure.md#4-anti-slop-rules)).

**In the core.** These are the exported names, as the contracts have them.

| Name | Package | Built in | What it is |
| --- | --- | --- | --- |
| `GroupPHP`, `EcosystemPHP`, `NamespaceFunction`, `ProofLanguage` | `scan/internal/analysis` | 01 | The saved words that six rows of PHP use |
| `NameRef` with `Group`, `Namespace`, `Symbol`, `Proof` | `scan/internal/analysis` | 01 | What a reader hands in. It holds no package. It is not saved. The symbol is compared as written: the reader lowers the name of a PHP function |
| `NameOrigin` with `Ecosystem`, `Namespace`, `Symbol`, `Proof` | `scan/internal/analysis` | 01 | What the lookup returns with a row. It is saved, with these four members |
| `DeclaredFact` with `Ecosystem`, `Namespace`, `Symbol`, `Kind`, `From`, `Free`, `Contexts`, `Source`, `Check`, `Limit`, and its `ID()`, such as `php/function/htmlspecialchars/encodes` | `scan/internal/analysispacks` | 01 | The row |
| `FactKind` with `FactEncodes`; `FactSlot` with `Arg(position)`; `CheckHow` with `CheckRun`; `FactCheck` with `How`, `Versions`, `Date`; `FactMiss` with `MissNone`, `MissNoRow`, `MissNoProof` | `scan/internal/analysispacks` | 01 | The closed sets |
| `FactFor(ref, kind)`, with three results: the row, the origin and the reason. `DeclaredFacts()`, `DeclaredFactsDigest()` | `scan/internal/analysispacks` | 01 | The lookup, the rows as a copy, the digest |
| `DeclaredFactRef` with `ID`, `Kind`, `Origin`, `At`; `DeclaredFactTable` with `Version`, `SHA256`, `Rows`, `Misses`; the fields `DeclaredFacts` on `CandidateUse` and `DeclaredFactTable` on `AnalysisReport` | `scan/internal/analysis` | 03 | The saved reference to a row, and the summary of the run |
| `DescribeDeclaredFact(entry)`, which gives what the row states, what was checked, and whether this build has the row | `scan/internal/analysispacks` | 03 | The words of the report line |
| `FactIndependent`, `FactCarries`, `ResultClass` with four classes, the field `Class` | `scan/internal/analysispacks` | 08 | The two other kinds of the PHP builtins |
| The constant of the summary's `version` | `scan/internal/analysispacks` | 08 | 08 is the first writer |

**The files. Decided by the owner on 2026-12-28:** "we would have a file (Go data structure) for
each language."

| File in `scan/internal/analysispacks` | Content |
| --- | --- |
| `declared_facts.go` | The shared types, the kinds and the lookup |
| `declared_facts_php.go` | Every row of PHP. Built in 01 |
| `declared_facts_js.go` | Every row of JavaScript and TypeScript: they use the same packages |
| `declared_facts_python.go` | Every row of Python |
| `declared_facts_java.go` | Every row of Java |

- Inside a language file the rows stand under comment headings: the language's own library
  first, then one heading for each package.
- A language file is split by package family only when it passes 750 lines, the end of the
  review range for a Go file ([file size thresholds](../../../standards/code-structure.md#2-file-size-thresholds)),
  and only with the owner's approval.
- The proposal's file names by package family, such as `declared_facts_php_builtins.go` and
  `declared_facts_php_twig.go`, are superseded.

**Not built in the core:** `ProofImport`, `ProofLocked`, `Credits`, `CheckSource`, every name of
the deferred design below, and `ClassRandom`.

**The deferred design.** These names belong to rows of a package and to the Twig path. The first
deliverable that has such a row builds them.

| Name | Package | Built with | What it is |
| --- | --- | --- | --- |
| `LockedPackage`, `PackageAt`, the function `Package` of the reference, and `Module` and `Bound` | `scan/internal/analysis` | The first row of a package, or the first row with an import | What the owning project says about a package, and what an import binds |
| The members of the origin for a package: the package, the version, the lock entry, `Also` | `scan/internal/analysis` | The same | Optional in both saved readers from 03 on |
| `FactPackage` with `Checked`, `Versions`, `Also`, `IfLocked`; `FactMissDetail` with `Ecosystem`, `Package`, `Versions`, `Locked`; the reasons `not_locked`, `no_version`, `outside_range`, `ambiguous` | `scan/internal/analysispacks` | The same. `FactFor` then gets a fourth result | The package step and the version step |
| `FactWrites`, `WritesOutput` with `WritesText` and `WritesBalancedMarkup`, the namespaces for a template | `analysis` and `analysispacks` | 04 and 06 | The Twig rows |

The sketches are in [the types](../../../proposals/unread-code-facts-implementation.md#the-types).
None of the names exists in `scan/`, `internal/`, `agent/` or `tools/` at `fb85dfe7b`.

**What later deliverables keep.** The saved words never change once 03 has merged. A new kind adds
a constant and its fields. It changes no field of an older kind.

### S2 · The lookup

**Owner: 01.**

**In the core.** `FactFor(ref, kind)` returns the row and the origin, or the reason for nothing.
It has two steps.

1. Find the row by group, namespace, symbol and kind. None: `no_row`.
2. A row of the language itself applies with the proof `language`. With any other proof, or with
   none: `no_proof`. It needs no version. So a row that was checked on PHP 8.6.0 applies to a
   project that runs any PHP. That is a stated limit, and the generated page says on which
   version each row was checked.

- **The reader never names a package,** and in the core no row has one.
- **The lookup has no branch on a language.** The group is a part of the key.
- **The lookup is a pure function.** It reads no file and keeps no count.
- **With a miss the row and the origin are empty,** so a reader can take no fact from a miss.
- The test of the lookup uses rows of its own, so that each step and each reason has a case.

**The deferred design.** The first deliverable with a row of a package builds the rest of the
design's five steps ([what the lookup does](../../../proposals/unread-code-facts-implementation.md#what-the-lookup-does)).
These points were settled for it, and hold when it is built:

3. A row of a package applies with the proof `import` or `locked`. With the proof `language`, or
   with none, it does not: `no_proof`. The lookup asks the reader's function about the package of
   each row. Exactly one package must be locked or required. Two: `ambiguous`. None:
   `not_locked`, with one exception. With the proof `import`, an adding kind and exactly one row,
   that row applies although the manifest does not name the package. The deliverable that builds
   the first adding kind builds that exception, with its test.
4. A crediting row needs a locked or exact version inside the checked range, for its package and
   for each package in `Also`: `no_version`, `outside_range`. A package in `Also` that is marked
   `IfLocked` is checked only in a project that has it. A package in `Also` without `IfLocked`
   that the project does not have gives `no_version`.
5. Return the row and the origin.

- **What a miss returns then.** `FactFor` gets a fourth result, a `FactMissDetail`: the package
  that the lookup failed on, its checked range and the entry of the lock file. The row and the
  origin stay empty. The reader uses the detail for one thing: the gap names the package.
- **The range of a row is the range of its check.** The test refuses a range whose ends are not
  the lowest and the highest checked version.
- **One syntax for a range:** `>=A <B` or `=A`, with up to three numbers. A leading `v` is
  dropped. A version of another form is outside every range.

### S3 · The safety rule

**Owner: 02** for the text. **Owner: 01** for the part that the lookup and `TestDeclaredFactsValid`
enforce. The rule is the proposal's [safety rule](../../../proposals/unread-code-facts.md#the-safety-rule).
What every specification relies on:

- A declared fact only adds precision. Without a row the record is still there, with `unknown`
  and a gap that names the callee.
- An adding row (`operation`, `render`, `trusted_markup`) needs a proof.
- A crediting row (the other seven kinds) needs a proof, a locked or exact version inside its
  checked range, a source and a recorded check against the real library at both ends of the range.
- No fact comes from a model answer at scan time or from a file of the scanned project.
- A definition of the project wins: the reader reads that code, and no row applies. A nearer
  binding wins. No proof, no fact. Two packages with a row for one name: no fact.
- A spelling may deny a credit. It never gives one.
- A crediting row names the arguments that its check covered. A call with another argument gets
  no fact.
- A change that adds a crediting row lists every record that moves toward Protected, with the row
  off and on, and the owner accepts the list.

### S4 · A miss is never silent

**In the core. Owner: 01** for the reason. **Owner: 03** for the member `misses`. **Owner: 08**
for the summary.

- A row of the language cannot miss for a package. So `misses` is a member that 03 defines, and
  in the core it is empty. No collector is built.
- **Who writes the summary.** 08, in `scan/internal/pipeline/pipeline.go`, after the report is
  assembled. 08 also defines the constant of `version`, with the value 1.
- **"Asked the table"** means at least one call of the lookup by a reader, whatever the answer.
  08 keeps that as one flag of the PHP reader's set. The summary is absent in a scan that never
  asked. So 03 alone changes no saved report.
- **Where a call gets no fact in the core,** the reader's arm of today answers, or the record is
  `unknown` with a gap at the call: the three repairs of 08.

**The deferred design. Owner: the first deliverable with a row of a package.** When a row exists
for a name and does not bind, the reason is shown in three places: in the gap of the record where
the miss costs a credit, in `misses` of the summary, and as one line in the output of the trial.
The lookup is pure, so the reader that calls it records each miss in the scan's own state, and
the pipeline writes the sums. One limit is stated: a reason that travels through a name reaches
no record. After `{% set n = items|length %}`, the place is lost at `{{ n }}`, which has no call.
The record gets the gap of today, and the reason is in the count of the run.

### S5 · The saved fields

**Owner: 03.** Two additive, optional fields: `declared_facts` on a record and
`declared_fact_table` on the report. The schema version stays. Both saved readers learn them in
the same change: `scan/internal/analysis/saved.go` and `saved_wire.go`, and
`agent/internal/codescan/wire_scan.go`, `wire_native.go` and `wire_report.go`. The Agent's types go
into a new file, `wire_declared_facts.go`, because `wire_scan.go` is long already
([the saved result](../../../proposals/unread-code-facts-implementation.md#the-saved-result-the-report-and-the-agent)).

- `declared_facts` lists every row that the reader used while it worked out what the record says.
  It does not say that the result rests on rows alone.
- The readers check structure: an ID, a kind and a proof are present, the span is valid, the
  digest has 64 hexadecimal characters. A kind or an ecosystem that a reader does not know is kept.
- Nothing is sent to the decision model. No request byte, Finding ID or Use ID changes.
  `scan-run.json` gets no new field.
- The report shows one line for each crediting fact that a record lists. When the digest of the
  report's table is that of this build, the line describes the row in this build's words. When it
  is another table, or the report has no summary, the line is plain: the saved members and no
  statement. So a report never states a checked range that its scan did not use.
- No rule ties the two fields: a reader accepts entries in a report without the summary.
- Both readers are in one Go module. The rules for `internal` keep one test from importing both,
  so their agreement is proven by one expected file that both tests read.
- 03 adds one exported function, `DescribeDeclaredFact`, to `declared_facts.go` of 01. It is the
  only edit of 03 in that file.
- **In the core** the saved origin has four required members: the ecosystem, the namespace, the
  symbol and the proof. The members for a package are optional, and no test of the core writes
  them. The writer of the entries, of the summary and of the two baseline lines is 08.

**What later deliverables keep.** A deliverable that writes entries from a new place adds no
member. It changes the meaning of no member.

### S6 · How a row reaches the record of a Twig field

**Deferred with 04.** In the core a row reaches the record of the call that it was applied to:
08 has one place that applies a fact to a PHP call.

**Owner: 04.** The record that gains from a row of `writes` is the record of a later field, not of
the call. So the list is by render call: `twigRender` keeps the rows that gave a fact in the
render, `callWrite` adds to it, and `settle` writes the list to the record of every field that has
a place. `twigWrite`, the data of a name and the layout carry no rows. The reasons and the ten
acceptance cases are in
[how a row reaches the record](../../../proposals/unread-code-facts-implementation.md#how-a-row-reaches-the-record-of-a-twig-field).

### S7 · Binding in a reader

**Owner: the first deliverable that binds in that reader.** In the core that is 07, for a PHP
function with the proof `language`: `builtinFunction` in a new file of `langphp`, on the base of
`functionBindings`. 04, deferred, binds a Twig name with the proof `locked`.

- Each reader has **one function** that fills the reference for a name at a place, or says that
  it has no proof. Every place of that reader that uses a declared fact calls it.
- It accepts only the binding forms that the reader reads. Any other form gives no proof. It is
  not a list of the ways in which a name can be hidden.
- The lock file and the manifest are those of the project that owns the file. When two projects
  can own it, the answer is no.
- A range in a manifest is no version.

### S8 · No table moves as a whole

**Owner: 02** for the rule. **Each moving deliverable** for its names. A name table of today does
not always mean what a kind means. Each name is classified again against the meaning of the kind
and checked against the library or the language. A name that does not fit stays where it is, and
the contract gives the reason
([moving a name](../../../proposals/unread-code-facts-implementation.md#moving-a-name-out-of-a-reader)).

### S9 · The standards wording

**Owner: 02.** One new standard, `.zazz/standards/declared-facts.md`. Two rewritten sentences, in
`tracing.md` and `scan-design.md`. Short additions with a link in general detection, design
principles, code structure, analyzers, testing, spec hygiene and the architecture README, and one
row in `AGENTS.md`. The text is the
[proposed wording](../../../proposals/unread-code-facts-implementation.md#proposed-wording-for-standards-and-architecture-documents).

- Every sentence must be true of the scanner on the day it lands, and on every day after.
- What unread code does leads to Protected in two ways only: through a declared fact, or at a
  place of the list "known exceptions, not yet proven". Every place of the three tables of the
  inventory is on the list, so that this sentence is true.
- Part 1 of the list is closed after 02. Part 2 grows only by a change whose specification
  justifies specific code. A deliverable that makes names rows, or removes a credit, removes the
  entry in the same pull request. A deliverable that leaves a credit by spelling in place leaves
  its entry.

**The amendment of [decision 15](#decisions-for-the-owner).** The list has two parts, and four
blocks of the proposed wording change. Everything else lands as proposed. The proposed wording was
searched for "any place", "every case", "No place" and "is closed": these four blocks are the
only ones that forbid what part 2 allows.

| Part | Its places | A new name that credits |
| --- | --- | --- |
| 1 · Names that fit a kind | The places that the inventory marks with a slice or with "no slice yet" | MUST be a row. When the table does not have its kind yet, the kind is built first. No name is added to the place, and no place is added to this part after 02 |
| 2 · No kind of the table | The places that the inventory marks "Stays", and the 293 places for inputs, entries, access rules and data models of frameworks | Is specific code under [the general rule first](../../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first). Its specification says why no row can hold it, and the change that adds it updates the entry of the place. A new place of this part, such as a function that reads the access rules of a new framework, is lawful in the same way: the change that adds it lists it |

In the section "Known exceptions, not yet proven", the first bullet becomes:

```markdown
- **The list has two parts.** In part 1 the names of a place fit a kind of the table. Part 1 is
  closed: no place is added to it, no name is added to a place of it, and a new name that
  credits MUST be a row. When the table does not have its kind yet, the kind is built first,
  with its first row. In part 2 no kind of the table can hold what the place does. A new name
  there, or a new place of that part, is specific code: its specification says why a row cannot
  hold it, and the same change adds or updates the entry.
```

In `code-structure.md`, section "1. Package layout", the last sentence of the new rule becomes:

```markdown
A language package MUST NOT add a table of names of its own for a kind that the table has, and
MUST NOT add a name that credits, except as specific code of part 2 of the list of
[known exceptions](declared-facts.md#known-exceptions-not-yet-proven).
```

In `tracing.md`, point 4, the sentence "A new name that credits MUST be a declared fact." becomes:

```markdown
A new name that credits MUST be a declared fact, unless it stands at a place of part 2 of that
list, which no kind of the table can hold.
```

In `general-detection.md`, the sentence that starts "A new name that credits a protection MUST be
a row in every case" becomes:

```markdown
A new name that credits a protection MUST be a row: when the table does not have its kind yet,
the kind is built first. The one exception is a place of part 2 of the list of
[known exceptions](declared-facts.md#known-exceptions-not-yet-proven), which no kind can hold.
```

Three more edits follow from the two parts, and decision 15 covers them:

- In the list section, "'Stays' means for good" becomes "Part 2 is for good", and a new bullet
  says that a change which leaves a credit by spelling in place leaves its entry.
- In `code-structure.md`, "Keep three responsibilities distinct" becomes "four": the new item is
  a fourth entry of that list.
- The bullet on a place that is not listed follows [decision 21](#decisions-for-the-owner).

**In the core, the entries of the 33 PHP names stay on the list after 08,** each with a note:
"credits through a declared fact; without a row only for a call with a named or unpacked
argument". Each arm keeps one way to credit without a row, so that no right credit is lost, and
the standard says that such a place is listed. The entries leave when a slot by name is built.
07 writes no note: 02 lands after it and writes "origin proven" where 07 bound a name.

**The sort of the inventory, by the contract of 02.** Of the 462 places, 106 go to part 1 and
356 to part 2: the 293 places for frameworks, and 63 places of the first two tables. The builder sorts again at the base of 02.

**The list also holds what the contracts found.** Places of the PHP reader that credit a builtin
by its name outside `callValues` and `guards.go`: in `authorization_guards.go`,
`deserialization_guards.go`, `log_content.go`, `mass_assignment.go` and `upload.go`. 02 lists
each, and 07 does not bind them: 07 files an issue for them. The reader's own reading of the
flags of `htmlspecialchars` for an attribute stays an entry after 08, because the row is for
`html_text` only.

**The rule of 02 is what stops new names.** From the day 02 lands, no new name of a library, a
framework or a builtin may be written into a reader, where the table has a kind for it, and no
new name that credits in any case but a place of part 2. A review of any later pull request
holds a new string of that sort against this rule. So 02 freezes the count of
[the centralization metric](#centralization): after 02 it can only fall.

**Who marks a kind as built.** The standard has a table of the kinds. In the core 02 marks
`encodes` and the proof `language`, because 01 is below it. 08 marks `independent` and `carries`,
and names the PHP reader as the first consumer. The standard says of the package rows, the
lock-file proof and the other kinds that they are not built.

**Three more blocks differ from the proposed wording,** because the proposed text is false of the
core. [Decision 26](#decisions-for-the-owner) covers them:

- The new paragraph of `scan-design.md`. The proposed one says that a record without a proof
  says unknown, which is false at every listed place, and that the proof is always a line, which
  is false for a row of the language.
- Step 4 of `general-detection.md`: only a row of a package needs a checked version range.
- The item of `testing.md`: "bound to its origin", and "the real language or library".
- And block L of contract 02, the section of the standard on the list, says more than this
  section gives.

**Which deliverable lands which block.** A block lands with the first deliverable that makes it
true.

| Block of the proposed wording | Lands with | Why |
| --- | --- | --- |
| The standard, the list, the two rewritten sentences, general detection (the new paragraph and step 4), design principles, code structure without one clause, testing, spec hygiene, the architecture README, `AGENTS.md`, the paragraph of tracing on rows that credit | 02 | Each is a rule, or is true once the table of 01 exists |
| `analyzers.md`: the sentence on unknown names and the item of "Add a form" | 02 | Both name only the table and its generated page |
| The entries in `index.yaml` and the links in the standards `README.md`, for the standard and for the list page | 02, with a purpose that does not name `factstest/`. 08 adds that name in the core | The helper is built in 08 |
| `analyzers.md`, "What Protected needs": a crediting fact counts only when the record names the row in `declared_facts` | 08 in the core | 03 accepts the field, and 08 is the first that writes it |
| The new paragraph of `scan-design.md` on what a declared fact cites | 02 | It is a rule for a record, and it names no field. It is true while no record has a declared fact |
| `saved-results.md` and `decisions.md` | 03 | They describe the saved fields |
| `code-structure.md`, the clause that the saved reference to a row lives in `scan/internal/analysis` | 03 | `DeclaredFactRef` is built in 03. 02 lands the rule with the reference and the origin only |
| The user pages for the fields | 03 | The same |
| The link to `docs/scan/declared-facts.md` from `docs/scan/README.md` | 08 in the core | No scan uses a row before 08 |
| The Twig page | 04, deferred | It describes the Twig rows |
| Step 3 of "When something is not detected" | The first row of `operation` | As proposed |

### S10 · The evidence of a row

**In the core. Owner: 01** for the row tests and the check script. **Owner: 08** for the
conformance programs and the comparison of records.

| Evidence | Name | Built in |
| --- | --- | --- |
| Every rule of what a row may not hold | `TestDeclaredFactsValid` | 01 |
| The number of rows for each kind and group, so that growth shows in review | `TestDeclaredFactsCount` | 01 |
| The generated page and the JSON export are current | `TestDeclaredFactsDocCurrent`, `TestDeclaredFactsExportCurrent` | 01 |
| Each step of the lookup and each reason for nothing, with rows of the test | The test of the lookup | 01 |
| The check of a crediting row against the real language | `tools/factcheck/php.php`. It reads the export and runs on the interpreter of the computer. A table in contract 01 says what "leave" means for each context word | 01 for `encodes`, 08 for `independent` and `carries` |
| Three generated programs for each row: the name bound, the name defined by the project, the same spelling from another origin | The helper `scan/internal/analysispacks/factstest`, and `TestDeclaredFactsConformance` in `langphp` | 08 |
| The records of two builds, with their entries | `TestCompareDeclaredFacts` in `scan/cli` | 08 |
| A case cut from a sample | `TestDeclaredFactSamples` ([S12](#s12--sample-excerpts-as-regression-fixtures)) | 09 |
| Each condition of the lookup and of an origin function, taken out once | The mutation list in the pull request | Each deliverable |

A generated comparison hashes each case and states the number of different ones.

**The deferred design.** A row of a package is checked against the real library at both ends of
its range, by a script for its ecosystem that never installs a package. 04 builds the generator
for a Twig name.

### S11 · Existing tests

An existing test, fixture or expectation changes only with the owner's decision and the
[test change alert](../../../standards/pr-process.md#test-change-alert) as the first line of the
pull request body. The plan knows four such places.

| Deliverable | The change | The owner's decision |
| --- | --- | --- |
| 08, in the core | Two lines in `scan/cli/architecture_baseline_test.go`: the report digest is taken without the two new fields. No expectation changes, and the golden file stays as it is | 6 |
| Every row | The count table of `TestDeclaredFactsCount` | 25 |
| 07 and 08 | No other is known. Each starts by running `go test ./scan/...` with its change. If an existing expectation differs, the deliverable stops, and the change gets its own draft | A new one |
| 05, deferred | Five places in four tests that 04 added change, and one test is removed | 7 |
| 06, deferred | `TestTwigMarkupFunctions` and `TestTwigGeneratedPages` get a `composer.lock` in their inline files, in a draft of its own | 8 and 9 |

New test projects are written inline in the tests. No directory is added under a tree that
`architectureFixtures` reads, so the golden file gets no new fixture.

### S12 · Sample excerpts as regression fixtures

**Owner: 09** for the layout and the test. **Each deliverable that adds rows or a binding** for
its own excerpt. The owner allowed this on 2026-12-28: "we can also include samples from our
sample apps in the integration-regression tests for the solution". It needs
[decision 31](#decisions-for-the-owner), because a standard forbids it today
([general patterns, not sample fixes](../../../standards/general-detection.md#general-patterns-not-sample-fixes)).

**The rule.** Each deliverable that can change a record, by rows that a reader uses or by a
binding that withdraws credits, adds or updates one small fixture cut from a real sample of its
language group. 01 adds none: its rows have no reader yet, so no record can differ. In the core
09 adds the first cases, 07 updates the PHP case if a record of it moves, and 08 updates it with
the entries and the repairs. The excerpt proves the metric. The generated
programs and the tests with other names and other shapes prove that the rule is general, as
[design principle 4](../../../standards/design-principles.md#4-nothing-fragile) asks. Neither
replaces the other.

| Point | Rule |
| --- | --- |
| What is cut | The file or the route in which the name of the row occurs, the files that the reader needs to follow it, and the manifest and the lock file, cut down to the packages that the rows name. So the binding is real |
| Where it lives | `scan/testdata/declared-fact-samples/<sample>/<case>/`, new. `architectureFixtures` does not read that tree, so the golden file of `TestArchitectureBaseline` gets no new fixture |
| The test | One new test in `scan/cli`, `TestDeclaredFactSamples`. It scans each case without a model and compares the records with `expected.json` beside the case: kind, place, protection, context, guards, gaps, the entries of `declared_facts`, and the status of a scan without a model |
| How large | At most 12 files and 600 lines for a case, and at most three cases for a deliverable. They are fixtures, which the [size rule](../../../standards/pr-slices.md#count-each-draft-against-its-pinned-base) counts apart |
| Before and after | 09 adds the first cases with the records of the base. A later deliverable changes `expected.json` of its case, and the diff of that file is the list of records that moved. That edit is the purpose of the file. The pull request states it, and it needs no alert beyond the one that [decision 25](#decisions-for-the-owner) settles for count tables |
| Who owns the expected values | The records come from the scanner. Which of them is a known weakness or a safe control comes from the answer key, and only the evaluator of [the metrics](#findings-metrics) reads a key. The agent that writes rows never opens one. So `expected.json` holds no label of a key |
| Names | A case keeps the names of the sample: that is what the exception is for. No name of a sample enters a row, runtime code, a prompt or a generated program |
| Licence | Each case has the licence file of its source and the pinned revision. Only the samples that [decision 31](#decisions-for-the-owner) allows are copied. [The licences](#the-licences-of-the-samples) are below |

#### The licences of the samples

Read for contract 09. The `LICENSE` of this repository is the GPL, version 3.

| Sample | Licence | May a case be cut from it? Recommendation for decision 31 |
| --- | --- | --- |
| Juice Shop, ThreatByte, vuln-nextjs, oss-oopssec-store | MIT | Yes, with the licence file |
| vulnapp-python | Apache 2.0 | Yes, with the licence file and its notice |
| DVWA | GPL, version 3 | **Yes.** It is the licence of this repository, so the copy needs the licence file and the source, and no more. The first plan said no, and that was wrong |
| vuln-symfony | Its source is VulnerableSymfony of Secureaks, under CC BY-NC-SA 4.0 | **No.** It forbids commercial use and asks for the same licence, which a tree under the GPL cannot promise. The excerpts under `docs/samples/` are a matter of their own |
| vuln-django-play-plus | No licence file. It extends an application that has none | **No,** until the owner says which files are ours alone and gives them a licence |

**If the owner says no for DVWA too,** PHP has no case from a sample. The core then has a
synthetic PHP case in the same layout, written for the three lines of [the example](index.md#an-example),
and the PHP metric is measured from the checkouts only.

## Phase 1 · The table, and the proof that it binds

**After the pivot:** 01, 02 and 03 are in [the core](#the-core-to-build-now), with other first rows. 04 is [deferred](#deferred). The text below is the first plan.

### Why we need this

The proposal's first slice builds the table and changes no result. It is one outcome, and it holds
four things that a reviewer judges in four different ways: a lookup with a safety rule, a change
of the owner's own rules, a saved contract with two readers, and a change in the Twig reader that
took three review passes in #788. As one pull request it is about 60 counted files. So it is four
deliverables here ([decision 13](#decisions-for-the-owner)). The phase is done when the page of
[the example](index.md#an-example) names its row in the record of `q`, and no status differs.

| Deliverable and specification | Why we need this | Result after merge | Depends on | Proof |
| --- | --- | --- | --- | --- |
| **01 · The table and the lookup.** [01-table-and-lookup.md](01-table-and-lookup.md) | The seven Twig names credit by spelling, and nobody recorded a check. There is no place where a name stands with its package, its checked versions and its source | The row type, the kind `writes`, `FactFor`, seven checked rows, the generated page `docs/scan/declared-facts.md`, the export and the check script. No reader asks the table. No scan output changes | Decisions 1 to 5. The two `vendor/` folders for the check | `TestDeclaredFactsValid`, the test of the lookup with every reason, and the check script run against both versions of both packages |
| **02 · The standard and the list of known exceptions.** [02-standard-and-known-exceptions.md](02-standard-and-known-exceptions.md) | Two standards say that unread code never leads to Protected, and the code does it at 169 places. A rule that asks for a row needs a table to exist | The standard `declared-facts.md`, the list in two parts, the two rewritten sentences and the short additions. No code changes | 01. Decisions 1, 12, 14, 15, 16 | Each place of the list is found at the base and sorted into its part, by a search that the pull request records. Markdown lint and the documentation guard pass |
| **03 · The saved fields, both readers and the report.** [03-saved-fields-and-readers.md](03-saved-fields-and-readers.md) | A credit from a row must be visible in the record, and a saved field is a contract with two readers. The Agent's reader is in another package tree, and no test may import both | `declared_facts` and `declared_fact_table` are accepted and checked by both readers and shown by the report. No scan writes them yet | 01 | Each reader accepts a report with the fields and refuses one with a single field made invalid, one field at a time |
| **04 · The lock-file proof in the Twig reader.** [04-twig-lock-proof.md](04-twig-lock-proof.md) | The table is not used until a reader proves where a name comes from. Nothing in `scan/` reads `composer.lock` | `callWrite` asks the table first. Where a row binds, the records of the render name it. Where none binds, the reader's arm answers as today. The run counts the misses. **No status changes** | 01, 02, 03. Decision 6 | The 16 acceptance criteria of the proposal's slice 1, `TestArchitectureBaseline` with its golden file unchanged, and arm S of [the trial](#the-trial) |

### 01 · The table and the lookup

**Why we need this.** Until the table exists, a checked fact has no home, and every later
deliverable has nothing to cite.

- **Scope.** [S1](#s1--the-types) for the part that seven rows use, [S2](#s2--the-lookup), the
  row tests of [S10](#s10--the-evidence-of-a-row), the page, the export, and the script for
  `writes` under `tools/factcheck/`. The rows: the filters `date`, `length`, `number_format` and
  `url_encode` of `twig/twig`, and the functions `asset`, `absolute_url` and `csrf_token` of
  `symfony/twig-bridge`.
- **Not in it.** Any reader, any saved field, any other kind, `Module`, `Free`, `FactSlot`. The
  page is generated and checked here, and no guide links it before 04: until then no scan uses
  a row, and a reader of the guides would take the page for what the scanner does.
- **The check comes first.** The proposal recorded its checks on 2026-12-27. The builder runs the
  script again on both versions of both packages, and the rows carry that date. A check that
  changes a row changes the row, as it did nineteen times in the proposal.
- **Handoff.** 03 and 04 import `FactFor`, `NameRef` and `NameOrigin` as 01 leaves them.

### 02 · The standard and the list of known exceptions

**Why we need this.** After 01 the table exists, and the standards still forbid its use. This is
the owner's own rule, so it gets a review of its own.

- **Scope.** [S9](#s9--the-standards-wording), and the proposal's outcome and
  [index entry](../../../proposals/proposals.imdex.md) with the owner's decisions.
- **The list is made again.** The inventory is of `f726a044b`, and three reader changes merged
  since. The builder looks up each place of the three tables at the base of 02, sorts it into part 1
  or part 2, and records the search.
  A place that is gone is left out with the reason. A place that is found and not listed is added
  in this pull request. That is the last time part 1 grows. Part 2 grows later only as
  [S9](#s9--the-standards-wording) says.
- **It names the three places that the checks showed wrong:** #860, #861 and #862 stand beside
  their entries.
- **Not in it.** The blocks that [S9](#s9--the-standards-wording) gives to 03, to 04 and to the
  first row of `operation`.
- **Handoff, in the core.** 02 lands after 07, so 02 writes "origin proven" on the entries that
  07 bound. 08 removes no entry: it changes the note of the entries of its 33 names
  ([S9](#s9--the-standards-wording)). In the deferred design, 05 and 06b remove or shorten the
  entries of the Twig names, and 04 removes none.

### 03 · The saved fields, both readers and the report

**Why we need this.** The saved report is read by Code Scan and by the installed Agent. A field
that only one of them knows is a broken contract.

- **Scope.** [S5](#s5--the-saved-fields), the definition of the summary with `misses`
  ([S4](#s4--a-miss-is-never-silent)), the line in the HTML and text views, the members in
  `docs/scan/findings-schema.md` and the JSON schema, two sentences in
  `docs/scan/interpreting-results.md`, and the sections in `.zazz/architecture/saved-results.md`
  and `decisions.md`.
- **Not in it.** A writer, and the constant of `version`. The tests build their reports by hand.
- **Files that the first plan did not name.** `agent/internal/codescan/wire_declared_facts.go`,
  new. `scan/internal/analysispacks/declared_facts.go`, for `DescribeDeclaredFact`.
- **The trace of the data,** as the [data rule](../../../standards/scan-design.md#saved-records-are-contracts)
  asks: the writer is 04. The readers are the two saved readers, the two views and SARIF, which
  must not change. An old report has neither field. A report of a future table has a kind that
  the reader does not know, and it is kept. The test of disagreement: the same report through
  both readers gives the same entries.

### 04 · The lock-file proof in the Twig reader

**Why we need this.** This is the first place where a fact comes from a row. It is also the
measurement that the owner needs for decision 7.

- **Scope.** A reader of `composer.lock` for the project that owns a file, with the limit of the
  JavaScript lock files (`maxPackageFileBytes` in `scan/internal/langjs/package_manifest.go`).
  One method on `twigScope` that fills the reference. `callWrite` asks `FactFor` before its own
  arms. [S6](#s6--how-a-row-reaches-the-record-of-a-twig-field). The collector of misses. The
  helper `factstest` and the conformance test of `langphp`. The two lines of decision 6.
  `docs/scan/detection-capabilities/twig.md`, the link to the generated page from
  `docs/scan/README.md`, and the paragraph of `analyzers.md` on what Protected needs. The design in `.zazz/architecture/`, written with
  the measured result ([the design of a measured change](../../../standards/project-preferences.md#the-design-of-a-measured-detection-change)).
- **Must not change.** The status, the context, the protection and the gaps of every record.
  `twigMarkupFunctions` and the arms of `callWrite`. `twig_layout.go` and `twig_template.go`.
  `twig_expr.go` changes by one line: the call of `callWrite` passes the evidence of the tag,
  because the saved `at` needs a position and a `twigNode` holds none.
- **The summary** is written in `pipeline.go`, and 04 defines the constant of its version
  ([S4](#s4--a-miss-is-never-silent)).
- **Why the two lines are here and not in 03.** In 03 no scan writes the fields, so removing the
  lines would fail no test. In 04 the summary appears on `symfony/coverage` and `symfony/twig`,
  and removing its line fails `TestArchitectureBaseline`. No fixture has a `composer.lock`, so no
  fixture record has an entry yet, and the line for the entries cannot fail in 04. It lands here
  all the same, as one approved edit under decision 6. 08 is the first deliverable in which it can
  fail, and 08 records that mutation check.
- **The acceptance** is the proposal's
  [slice 1](../../../proposals/unread-code-facts-implementation.md#slice-1-the-table-the-lookup-and-the-lock-file-proof):
  its sixteen criteria, less those that 01 and 03 already proved.
- **Handoff.** The count for decision 7, in a tracked page under `.zazz/evaluation/`.

## Phase 2 · The Twig names rest on rows alone

**Deferred** by the pivot of 2026-12-28. See [deferred](#deferred).

### Why we need this

After phase 1 the seven names still credit by their spelling where no row binds, and the two
Encore names are bound by a range in `composer.json` with no recorded check. Phase 2 ends both.
Each deliverable waits for the owner.

| Deliverable and specification | Why we need this | Result after merge | Depends on | Proof |
| --- | --- | --- | --- | --- |
| **05 · The seven Twig names leave the reader.** [05-twig-names-leave-the-reader.md](05-twig-names-leave-the-reader.md) | A project without a lock file, or with a version that nobody checked, still gets the credit | The seven names are gone from the arm of `callWrite`. Such a project gets `unknown` with a gap that names the call and the reason. `path`, `url` and the function `date` stay | 04, its count, and decision 7 | Five places in four tests of 04 change, and one test is removed. No record is lost. Each record that leaves Protected is listed |
| **06 · The two Encore rows.** [06-encore-rows.md](06-encore-rows.md). Two pull requests | The two Encore names are the only names of a package in the Twig reader that are bound without a version and without a check | `twigMarkupFunctions` is removed. The two names are rows with `WritesBalancedMarkup`, checked at both ends of a range. A project that requires the bundle and does not lock it at a checked version loses the credit | 04. 05 is not needed, but only with 05 below it does a record say why the credit is gone. Decisions 8 and 9, both before 06a | The six crediting cases of `TestTwigMarkupFunctions` keep their credit with a lock file. Without a lock file there is no fact, and each record that leaves Protected for that reason is listed. The count on the sample copy, before and after |

### 05 · The seven Twig names leave the reader

- **Why two deliverables and not one.** The count and the owner's decision lie between 04 and 05.
  05 is the first change of this plan that moves records away from Protected.
- **The first step is to run it.** That no existing expectation changes was read in the tests and
  not run ([slice 2](../../../proposals/unread-code-facts-implementation.md#slice-2-the-twig-names-leave-the-reader)).
- **The gap.** A field gets it only where the call is the first place at which the page loses a
  place that was known before. So a record changes only where a credit changes.
- **The mechanism, which the proposal did not give.** The layout notes the first output at which
  a known place is lost at a miss, and `settle` writes the gap for the fields that this costs a
  credit. So `twig_layout.go` changes in 05, beside `twig_write.go` and `twig.go`. The contract
  has the detail.
- **The gap names the package,** from the row that the lookup returns with the miss
  ([S2](#s2--the-lookup)). A reason that travels through a name reaches no record
  ([S4](#s4--a-miss-is-never-silent)).

### 06 · The two Encore rows

- **Two pull requests.** First a draft with only the test change: the two tests get a
  `composer.lock` in their inline files. With `twigMarkupFunctions` still in place every case
  passes as before, which shows that the lock file alone changes nothing. Then the rows.
- **Both decisions and the check come before 06a.** The lock file of 06a needs a version that
  the check has named. If decision 9 is a no, 06 is dropped, and 06a alone would be an edit of
  two tests for nothing.
- **The reason on the record.** With 05 below it, a field that loses its place at an Encore call
  gets the gap with the reason, under the `html` strategy. Without 05 the record gets the gap of
  today, and the reason is in the count of the run. 06b adds no rule of its own for that.
- **The check needs the bundle's source,** which is a download. The range of the rows is what the
  check allows. If the check refuses a row, the name stays in the reader, as `path` and `url` did.
- **06b takes credits away, and says so.** Today `callWrite` credits the two names when
  `composer.json` merely requires the bundle. After 06b that is not enough. 06b scans the copy of
  the sample that requires the bundle without a lock entry, before and after, and lists each
  record that leaves Protected. The owner accepts that loss with decision 8.
- **The sample as a target.** On a copy of vuln-symfony that requires and locks the bundle: the
  count of credited escaped fields before and after, and the reason for each field that has none
  ([the sample as a target](../../../proposals/unread-code-facts-implementation.md#the-sample-vuln-symfony-as-a-target)).

## Phase 3 · The builtins of PHP

**After the pivot:** both are in [the core](#the-core-to-build-now). 07 comes before 01, and 08 is the first consumer of the table. Where the text below differs from the core, the core holds.

### Why we need this

`callValues` in `scan/internal/langphp/calls.go` credits `htmlspecialchars`, `intval`, `md5` and
forty more names. Some arms ask whether the same file declares a function of that name. Some ask
nothing. So a function of the project gets the builtin's protection
([#809](https://github.com/zazzcode/zazzles/issues/809)). The proposal's slice 4 repairs the
binding and moves the names in one step. These are two concerns with two acceptance tables, so
they are two deliverables ([decision 13](#decisions-for-the-owner)).

| Deliverable and specification | Why we need this | Result after merge | Depends on | Proof |
| --- | --- | --- | --- | --- |
| **07 · The builtin proof for PHP.** [07-php-builtin-proof.md](07-php-builtin-proof.md) | A project function named like a builtin is credited as the builtin: a weak place reported as safe | One method on `phpFlow` gives the proof `language`. Every arm of `callValues` that credits a function asks it. `strip_whitespace` is no builtin of PHP and loses the credit that it has today. `isset` and `empty` are syntax and keep their credit without it. So do the guards in `guards.go` that take `is_numeric`, `ctype_digit` or `in_array` for the builtin. No name moves | Nothing below it. If 02 has landed, it updates the list | The six cases of #809 give the result that the issue expects. A call of the real builtin keeps its protection |
| **08 · The builtins of PHP that credit, as rows.** [08-php-builtin-rows.md](08-php-builtin-rows.md) | 43 names credit with no recorded check. Three of them are wrong for some calls | The kinds `encodes`, `independent` and `carries`, with `From` and `Free`. 33 names are rows, checked on PHP 8.6.0. 10 stay, each with its reason. 29 of the 33 also stay in the `switch`, as selectors of the saved word only ([decision 22](#decisions-for-the-owner)) | 07, 01, 03 and 04. Decision 6, through 04 | The check script for each row. The three listed losses of credit and no other. `TestDeclaredFactsCount` |

### 07 · The builtin proof for PHP

- **Scope.** The proof holds when the call is unqualified or starts with `\`, no scanned file
  declares a function of that name in the namespace of the file or in the global namespace, no
  `use function` binds the name, and the name is in `php_builtins.txt`. The base is
  `functionBindings` in `scan/internal/langphp/deserialization_binding.go`, which holds each
  declaration with its namespace and each `use function` with its alias. `phpBuiltinEffectName`,
  which the design names, cannot be the base: it knows no namespace of a declaration and no
  alias, and it counts any `use function` of the file, which would withdraw credits of real
  builtins. The four older checks stay for the operations that use them.
- **`strip_whitespace` loses its credit.** It stands in the arm of `strtoupper` and is no builtin
  of PHP, so the proof never holds for it. A function of the project of that name is read.
- **Two limits, each with an issue.** A function that an unread file declares, such as one under
  `vendor/`, is not seen ([decision 24](#decisions-for-the-owner)). Five other files of the PHP
  reader credit a builtin by its name and are not bound here ([S9](#s9--the-standards-wording)).
- **`isset` and `empty` are exempt by name.** They credit today in an arm of `callValues`, they
  are not in `php_builtins.txt`, and a project cannot declare a function of either name:
  `function isset(){}` is a syntax error. So they need no binding, and the proof would take their
  credit away. A test shows that each keeps its credit.
- **It is the origin function of [S7](#s7--binding-in-a-reader)** for PHP functions. In 07 it
  returns the proof. In 08 the same function fills the reference.
- **Records move in both directions,** as [the core](#what-the-core-changes-in-the-contracts) and
  the classes of the contract say. Each is right by PHP's rules, but for the class that
  [decision 37](#decisions-for-the-owner) settles.
- **It closes #809** when all six cases pass. If the contract leaves `guards.go` out, it is "part
  of #809".
- **It needs no table and no change of a standard.** So it does not wait for decisions 1 and 12.
  If 02 has landed, 07 updates the note of its entries of the list and removes none. The owner can have it built
  first ([decision 19](#decisions-for-the-owner)).

### 08 · The builtins of PHP that credit, as rows

- **Scope.** [The PHP lists, name by name](../../../proposals/unread-code-facts-implementation.md#the-php-lists-name-by-name):
  6 names of `encodes`, 23 of `independent`, 4 of `carries`. The names that stay: `escapeshellcmd`,
  `basename`, `realpath`, `mysqli_real_escape_string`, `array_search`, `isset`, `empty`, `assert`,
  `array_shift`, `strrpos`.
- **It builds on 04, not only on 03.** 04 owns the collector of misses, the helper `factstest`
  and the conformance test of `langphp`, and the two lines that keep the report digests of
  `TestArchitectureBaseline`. 08 writes `declared_facts` for builtins that the PHP fixtures use.
  Without those two lines their digests would change.
- **The three other consumers of the same names.** `phpPlainCalls` and `operandValue` in
  `scan/internal/langphp/sql_facts.go`, and `phpWitnessBuiltin` in
  `scan/internal/langphp/summary_witness.go`, hold the same PHP names, for the facts of an SQL
  operand and for the witnesses of a helper. `operandValue` credits `intval`, `md5` and `sha1`
  directly, through `nativeCall`. Each of their names is classified here. A name that
  has a row is read through the lookup there too. The rest stays, with the reason.
- **Three losses of credit that the contract lists.** `md5`, `sha1`, `hash` and `hash_hmac` with
  the argument for raw output. `strip_tags` with a second argument. `strip_tags` with one argument
  in a quoted attribute. Each is right, and each is a part of #860 or #861. The contract says
  which rows of those issues it closes.
- **`array_search` stays in the reader and keeps its credit.** That is the rest of #861. 08 does
  not repair it, and says so.
- **The first kinds about arguments.** A call whose arguments the reader cannot map to the slots
  of the row gets no fact and a gap at the call. `FactSlot` is built with `Arg` only: no row of 08
  needs a name or an option. A call with a named argument or with `...` then gets no fact. If the
  count of such calls on the fixtures and samples is not zero, that is a fourth loss
  ([decision 23](#decisions-for-the-owner)).
- **The saved word still comes from the reader.** The row decides whether there is a credit. The
  arm of `callValues` only selects the word: `encoded` or `sanitized`, `numeric` or `non_content`
  ([decision 22](#decisions-for-the-owner)). In the core the arm also answers a call with a named
  or an unpacked argument as today, so its entry stays on the list with a note.
- **What 08 does not close.** The attribute case of #860 is repaired only where the reader
  records `html_attribute` ([#792](https://github.com/zazzcode/zazzles/issues/792)). #862 is
  Python and no part of 08.
- **The contexts of `urlencode` and `rawurlencode`** have no recorded run. The check of 08 runs
  them. A context that the run refuses is one more loss, and 08 stops for the owner.
- **It marks its three kinds as built** in the standard, and records the mutation check of the
  baseline line for the entries of a use ([S11](#s11--existing-tests)).
- **Decide [17](#decisions-for-the-owner) again here.** After 08 two places of the PHP reader
  write entries.

## Phase 4 · The first libraries in three language groups

**After the pivot:** 09 is the first deliverable of [the core](#the-core-to-build-now). 10 to 17 are [deferred](#deferred), each with the measurement that reopens it.

### Why we need this

After phase 3 the table has rows of one reader. The owner's words of 2026-12-28: "also included in
the deliverable will be the initial set of function libraries we identified to drive building this
feature into our architecture... we should see improved TP and reduced FP for some of our JS/TS,
PHP and Python sample apps... the goal of this work is to improve our scan findings metrics".
So the initiative ends when rows of JavaScript, PHP and Python are measured on samples, in both
directions. The three outlines of the first plan are deliverables here.

**Which rows are in the initial set.** A row is in it for one of three reasons, and the contract
of its deliverable says which:

1. [The census](#the-gap-census) shows records in a sample whose gap names it.
2. It replaces a credit of today, so that the credit gets a proof and a check. This changes a
   finding only where the proof fails.
3. It is an adding row that gives a record which is missed today.

A name with no affected record in any sample, which replaces no credit and adds no record, is not
in the initial set.

| Deliverable and specification | Why we need this | Result after merge | Depends on | Proof |
| --- | --- | --- | --- | --- |
| **09 · The baseline, the census and the sample fixtures.** `09-findings-baseline.md`, to write | Nobody can say that the findings improved without a count from before. The first rows were chosen from old lists, not from what costs records today | The baseline of [the metrics](#findings-metrics) at the base, the census at that revision, `TestDeclaredFactSamples` with the first cases, and the script of the census under `.zazz/evaluation/` | Decision 31. Nothing below it | The script gives the same counts twice. The test passes on the base |
| **10 · The origin function of JavaScript.** `10-js-origin-function.md`, to write | A destructured name, a parameter or a local that hides `process`, `path`, `escape` or `Number` gets the credit of the real one ([#808](https://github.com/zazzcode/zazzles/issues/808)) | One method on `moduleSet` gives the proof `language` or `import`. Every place that credits by a trusted name asks it. No name moves | Decision 29. No table | The rows of #808 that the contract takes give the result that the issue expects. A real global keeps its credit |
| **11 · The first rows of JavaScript.** `11-js-rows.md`, to write | The builtins that the census names give `unknown` today. The library credits of today have no check | The fields `Module` and `Bound`, a package function that gives no version for a range, and the rows of the table below | 10, 01, 03, 04. Decision 28 | The check script for each row. Each record that moves, listed in both directions |
| **12 · Trusted markup in three languages.** `12-trusted-markup.md`, to write | A value from unread code can pass escaping, and the field is credited as escaped ([#804](https://github.com/zazzcode/zazzles/issues/804), [#819](https://github.com/zazzcode/zazzles/issues/819), [#300](https://github.com/zazzcode/zazzles/issues/300)) | The general rule first: a value with a step that was not read is `unknown` at an escaping output. Then the kind `trusted_markup`, with three rows that turn `unknown` into `raw` | 01, 03, 04. The origin function of each reader: 10 for JavaScript, 07 for PHP, 14 for Python, or the part of it that the contract builds | The expected results of the three issues. The same program shape gives the same saved facts in three readers |
| **13 · Render calls.** `13-render-calls.md`, to write | A template text that is rendered in code has no record and no gap ([#801](https://github.com/zazzcode/zazzles/issues/801)) | The kind `render`, the slots `ArgNamed` and `Keywords`, the exception of the lookup for an adding kind, and the rows below | 12 | A record for each case of #801. A call that cannot be mapped to the slot gets a gap |
| **14 · The origin function of Python, and the roots of Flask.** `14-python-origin-and-roots.md`, to write | The framework root of `send_from_directory` credits by a name today. Python has no version reader for any package but one | One method on `pythonFlow` fills the reference, from `qualifiedRaw` and `nameAt`. `pythonPackageVersion` reads any package, with the name rule of PyPI. The kinds `contains`, `stops` and `settled` | 01, 03, 04. Decision 28 | A project that locks `werkzeug` outside its range gets no fact. The probe for [#862](https://github.com/zazzcode/zazzles/issues/862) |
| **15 · The root of `sendFile`.** `15-js-sendfile-root.md`, to write | The same credit in JavaScript rests on any parameter of a function in a module that imports `express` | The proof of a response object from its registration, and the version of a package inside another package. One row of `contains` | 11, 14. Probe P1 | The same program shape in Python and JavaScript gives the same saved facts |
| **16 · The receiver of a path transformation.** `16-path-transform-receiver.md`, to write | A parameter or a destructured name `path` counts as the module | `pathTransformKinds` stays in `parse`. Its receiver is bound by the origin functions of 10 and 14 | 10, 14. Decision 30 | Rows 5 and 10 of #808. Every path fixture keeps its records |
| **17 · The rows that the census ranks.** `17-census-rows.md`, to write | After 16 the census still names callees that no row covers | Rows for the names with the most affected records, in any of the three groups, each with its check | 09 and every origin function. Decision 34 | The census at the tip, against the census of 09 |

### The rows, by package

"Checked" is the check of the proposal on 2026-12-27. Each deliverable runs its checks again.

| In | Row | Kind | Check status | Reason to be in the set |
| --- | --- | --- | --- | --- |
| 11 | `Number`, `parseInt`, `parseFloat`, `Boolean` of JavaScript | `independent` | `Number` run on Node 24.21.0. The others not checked | The census: 15 records name `Number`, 10 of them in Review |
| 11 | `String`, `decodeURI`, `decodeURIComponent` | `carries` | `decodeURIComponent` run | The census names `decodeURIComponent` once. They replace credits of `nativeCall` |
| 11 | `encodeURI`, `encodeURIComponent` | `encodes`, for the contexts that a run shows | Run: it leaves `'`, so no attribute context | They replace credits |
| 11 | `JSON.parse`, and `Object.entries`, `Object.fromEntries`, `Object.assign` | `carries` | Not checked | The census: 11, 5, 9 and 4 records on vuln-nextjs, of which 5 of `JSON.parse` are Confirmed already. The result keeps the structure of the request, so the fact can point toward Confirmed. `JSON.stringify` is no row of `independent` |
| 11 | `process.cwd`, `__dirname`, `__filename`, `path.sep` | `settled` | `process.cwd` run | They replace credits of `constantPathValue` |
| 11 | `escape-html`, the default export | `encodes` | Source, 1.0.3 | It replaces a credit. No JavaScript sample that was counted imports it in its own code |
| 11 | `sanitize-html` | `encodes`, only for the options that the check covers | Not checked. Needs the package | It replaces a credit. Juice Shop locks 1.4.2 |
| 11 | `he.encodeHTML`, `he.escapeHTML`, `entities.escapeHTML` | None | The catalog's own text says that the packages do not export them | A wrong credit that is withdrawn. `entities.encode` is named on 2 records of Juice Shop, and is no blocker there |
| 11 | `DOMPurify.sanitize`, imported from `isomorphic-dompurify` | Decided in the contract. The proposal left it with the reader, because its effect depends on where the code runs. A row must bind the package `isomorphic-dompurify` | Not checked. Needs the package | The census: 2 records of vuln-nextjs in Review, which have the protection `sanitized` already and the call as a blocker. The only identified library that blocks a record |
| 12 | `SafeString` of `handlebars`, `Markup` of `MarkupSafe`, `Twig\Markup` of `twig/twig` | `trusted_markup` | Source 4.7.8, run 2.1.1, source 3.31.1 | An adding row: `raw` in place of `unknown` |
| 13 | `ejs.render`, `flask.render_template_string`, `Twig\Environment::createTemplate` and `render` | `render` | Source: 3.1.10, 3.1.3, 3.31.1 | Adding rows. #801 |
| 14 | `flask.send_from_directory`, also `werkzeug` | `contains` | Source 3.1.3, run of `safe_join` 3.1.9. The keyword arguments were not checked | It replaces a credit. ThreatByte calls it 3 times |
| 14 | `flask.abort`, `werkzeug.exceptions.abort`, `sys.exit` | `stops` | Source and run | They replace credits. `fastapi.HTTPException` is no row: a wrong credit that is withdrawn |
| 14 | `os.getcwd` | `settled` | Run on Python 3.14.7 | It replaces a credit |
| 14 | `yaml.safe_load` of `PyYAML` | Decided in the contract: the reader has a version rule for it today | Not checked | It replaces a credit |
| 15 | `response.sendFile` of `express`, also `send` | `contains` | Source, 5.3.0 and 1.2.1. Juice Shop locks express 4 | It replaces a credit. Juice Shop calls it 8 times |
| 17 | `urldecode` of PHP | None in the initial set | Not checked | The census: 12 records on vuln-symfony, but 11 are Confirmed already, and on the one in Review it is no blocker. A row would move no record |
| 17 | The other names of the census | By the check | Not checked | The census at 09 |

### What the plan settles, so that these are contracts and not outlines

- **The scope of 10** is the issue's own advice: one function, and every place that credits by a
  trusted name uses it ([S7](#s7--binding-in-a-reader)). It accepts only the binding forms that
  the reader reads. A form that it does not read gives no proof. It is not a list of the ways in
  which a name can be hidden. `shadowed` in `scan/internal/langjs/analysis.go` is the base, and
  the two `nativeCall` checks are replaced by it. Decision 29 only confirms the width.
- **A range in `package.json` is no version.** The function that answers `ref.Package` over
  `resolvePackage` gives a version only when it is exact. 11 builds it. Before the contract is
  approved, the census of 09 counts the records that rest on a range today.
- **A package inside another package** is read from the lock file, as the importing package gets
  it: the nested copy first, then the one above. Where the lock file does not say, there is no
  fact, and the reason is `not_locked`. No guess is made. Probe P1 shows which of the three lock
  formats say it.
- **The path-transformation table stays in `parse`.** A new field on rows of `carries` would add a
  second claim to a kind. Decision 30 only confirms it.
- **The first kind in three languages is `trusted_markup`,** not `contains`. So 12 is the
  deliverable that shows whether a kind is shared.
- **The general rule of 12 comes before its rows,** and it is the larger part. The rows only name
  a value that is known to be raw.

### What cannot be specified before a measurement

| Part | The measurement that unblocks it | Made in |
| --- | --- | --- |
| The rows of 17, and which builtins join 11 | The census at the base: records affected by each callee, in each sample | 09 |
| Whether 15 can credit on a pnpm project | Probe P1: `resolvePackage` on one npm, one pnpm and one Yarn project that has `send` under `express` | The first step of 15 |
| Whether `fastapi.HTTPException` without `raise` credits today | The probe of #862, by a scan of four lines | The first step of 14 |
| How many records lose a credit in 11 because a package has a range | The count on the three JavaScript samples | 09 |

## Outlines

The three outlines of the first plan are deliverables now: the trusted names of JavaScript are 10
and 11, the roots that a framework enforces are 14 and 15, and the shared table of path
transformations is 16. Their open points are settled in
[phase 4](#what-the-plan-settles-so-that-these-are-contracts-and-not-outlines) or are decisions
28 to 30.

**Still an outline:** rows of the kind `operation`, which the proposal moves last or never, and
Java, which reads no manifest. Java gets adding rows when a second package needs the same kind.

## Findings metrics

### Why we need this

The owner asked: "we have to demonstrate this new feature improves finding quality, right?" Yes.
The goal is a measured change of the findings on samples of three language groups, in both
directions. This section fixes the samples, the counts, the baseline and the pass rule before any
code is written. 09 carries it out.

### What the repository has

| Thing | Where | What it gives |
| --- | --- | --- |
| Pinned samples with answer keys | [Answer keys](../../../evaluation/answer-keys.md): nine applications, with known weaknesses and, for five of them, safe controls | The labels: what is a weakness and what is safe |
| The scoring rules | `.zazz/evaluation/score-code-scan.py`, with the rules of [the comparison](../../../evaluation/comparison-results.md): same file, same class, within three lines. Only a Confirmed record detects a row or can be a false positive | True positives, misses and false positives of a **judged** run |
| A comparison of two builds without a model and without a key | `TestCompareApplications` in `scan/cli/compare_applications_test.go`: one line for each record, entry and gap of every application in a folder | Which records and gaps are gone or new. A record that is gone fails |
| Saved judged reports | `docs/samples/<application>/findings.json`, of the scanner at `676776b3d` | A first census, free |
| The separation of the key | [Keep evaluation separate](../../../docs/scan-remediation-iterative-improvement-guide.md#keep-evaluation-separate), and [general patterns](../../../standards/general-detection.md#general-patterns-not-sample-fixes): a key is read last, as an acceptance check, never as a design input | The rule that this section keeps |

### The samples

Chosen by counting the names of the rows in the source of each sample, with `rg`, without
`node_modules` and `vendor`. A count is of lines that match.

| Group | Sample, and its key | The names that occur | Why it is in the set |
| --- | --- | --- | --- |
| JavaScript and TypeScript | Juice Shop, 75 known rows | `sendFile` 8, path transformations 84, `process.cwd` and `__dirname` 29, conversions 77, `sanitize-html` locked at 1.4.2 | The most names of 11, 15 and 16 |
| | vuln-nextjs, 77 known rows and 109 safe controls | Conversions 11, `dompurify` 12. The census names `Number`, `JSON.parse` and `Object.fromEntries` | The census, and safe controls to count a wrong Protected against |
| | oss-oopssec-store, 13 known rows | Path transformations 41, conversions 33, `process.cwd` and `__dirname` 35 | A third application, not read while the rows are written |
| PHP | DVWA, 11 known rows | `htmlspecialchars` and `htmlentities` 22, hashes 22, `intval` and the numeric checks 16, `strip_tags` 4, `basename` and `realpath` 8 | Every list of 07 and 08 |
| | vuln-symfony, 30 known rows | The seven Twig names 7, an Encore call 1, hashes 12. The census names `urldecode` | 04 to 06, and #864 |
| Python | ThreatByte, 5 known rows, two of them safe | `send_from_directory` 3, `abort` and `sys.exit` 2, path calls 9 | The rows of 14 |
| | vuln-django-play-plus, 201 known rows and 98 safe twins | `mark_safe` and `Markup` 4, `yaml` 2, an escape call 6, `abort` and `sys.exit` 4 | 12, and safe twins to count against |
| | vulnapp-python, 55 known rows and 36 safe places | `yaml` 2, an escape call 2, a template text 1 | A third application |

**What the count also showed.** `escape-html` is imported by the own code of none of the five
JavaScript applications that were counted. It stands in lock files and manifests only. `he` and
`SafeString` occur in none. vuln-nextjs imports `isomorphic-dompurify`, locked at 4.7.0, and
Juice Shop uses `js-yaml`, which is not the Python package `PyYAML`.

### The gap census

**It needs no change of the scanner.** A saved report names the unread callee in the detail of a
gap: `unknown_call_result` and `unknown_transfer` in the JavaScript reader ("call result is not
modeled: `challenge.save`"), `php_call_unresolved` and `python_call_unresolved` in the others
("unmodeled return/content effect: `urldecode`"). So the census is a script over `findings.json`.
For each callee it counts the records that have such a gap, with their status.

**Three limits.** A gap on a record does not prove that the gap is why the record is in Review.
A Twig field that loses its place has a gap that names no callee, so the census does not see what
04 to 06 are about: that count is arm T of [the trial](#the-trial). And the script cannot tell a
function of the project from a function of a package: a person sorts the top of the list.

**Measured on 2026-12-28,** on the saved judged reports of the scanner at `676776b3d`, and
verified independently on the same day by an agent that wrote its own scripts. It is not the
baseline: 09 makes it again at its base. Review is `needs_review` and `needs_evidence` together,
as [the guide](../../../../docs/scan/interpreting-results.md) shows them. A record counts once for
each callee, so the callees overlap.

| Sample | Records | In Review | Review records that a callee fact could move | Of those, naming a library or a builtin | The callees with the most records |
| --- | ---: | ---: | ---: | ---: | --- |
| Juice Shop | 379 | 309 | 121 | 11 | Four functions of the project and of its mapper, 68 to 72 each. `req.header` 32, `path.resolve` 6, `yaml.load` of `js-yaml` 3, `entities.encode` 2 |
| vuln-nextjs | 447 | 337 | 70 | 29 | The project's own database helpers 48, 48, 24 and 23. `Number` 12, `JSON.parse` 11, `Object.fromEntries` 9, `DOMPurify.sanitize` 2 |
| vuln-symfony | 84 | 3 | 3 | 1 | `urldecode` 12, of which 11 are Confirmed |
| DVWA | 435 | 62 | 62 | 0 | The PHP reader names few callees. Most of its gaps are values that were not resolved |
| ThreatByte | 66 | 13 | 9 | 0 | None of a library |
| vuln-django-play-plus | 207 | 138 | 58 | 17 | `Survey.objects.filter` 24, of which 11 in Review and a blocker on 1. `get_object_or_404` 23, of which 12 in Review and a blocker on 4 |
| vulnapp-python | 157 | 123 | 11 | 3 | `os.path.basename` 1, `subprocess.getoutput` 1 |
| **All** | **1,775** | **985** | **334** | **61** | |

- **Of the 985 records in Review,** 265 name any unread builtin, library or framework callee, 131
  a library or a builtin, and 706 name no callee at all.
- **651 of the 985 are not movable by a callee fact:** they are records about input validation,
  outbound requests and the flow of a rendering. That leaves 334.
- **Of the 334, 61 name a library or a builtin,** and on 33 that callee is a listed blocker of
  the record.
- **Protected records that rest on a name today:** about 24 of 155. DVWA 9, vuln-nextjs 9,
  ThreatByte 3 (`send_from_directory`), vuln-symfony 2 (`asset`), Juice Shop 1. This was read from
  the text of the recorded flow, so it is an inference. The ones that were looked at seemed right.

**What the census decides.**

- **The ceiling.** On these samples the rows can move a few dozen Review records, most of them in
  the JavaScript samples. The census sets no ceiling for the wrong credits that are withdrawn or
  for the records that an adding kind creates: neither shows as a gap.
- **The libraries that the proposal identified.** Two are named in a gap: `DOMPurify.sanitize`,
  which blocks 2 records, and `entities.encode`, which blocks none. The others are credited
  already, and stay in the set for reason 2.
- **The candidates that it adds:** `Number`, and with a caution `JSON.parse` and the `Object`
  functions. A fact that a result keeps the structure of the request helps the model to confirm
  a weakness. It does not make a record safe.
- **What it removes:** `urldecode`. And the mapper calls of Django are a blocker on 5 records
  only, which is the number that [decision 34](#decisions-for-the-owner) is about.
- 09 ranks the candidates again at its base, by records in Review on which the callee is a
  blocker. 11 and 17 take them in that order.

### The metrics

For each sample and each family, at each checkpoint:

| Metric | From | Needs |
| --- | --- | --- |
| Records | The report | Offline |
| Protection, output context, guards, gaps by kind | The record | Offline |
| Entries of `declared_facts`, and misses by reason | The record and the summary | Offline, from 04 |
| Records that are gone, and records that are new | `TestCompareApplications` | Offline |
| The census: records for each unread callee | The script | Offline |
| Protected and Review | The statuses of a scan without a model, as far as policy alone decides them | Offline, and not what a user sees |
| Protected, Review and Confirmed | The statuses of a judged scan | **Paid** |
| Known weaknesses that are missed, and safe places that are Confirmed | The scoring script against the key | **Paid:** only a Confirmed record counts |
| Known weaknesses that are wrongly Protected | The key against the Protected records | Offline for the facts, paid for the status |

**Two meanings of "false positive".** Each number of this initiative says which one it uses.

| Meaning | What counts | Where it is counted today | What a row can change |
| --- | --- | --- | --- |
| A wrong finding | A Confirmed record at a place that the key or a source review shows to be safe | The [scanner comparison](../../../../docs/scan/scanner-comparison.md): 22 on nine applications | Almost nothing. A record that goes from Review to Protected was no Confirmed record, so this number does not move |
| A safe record that a person must still read | A record in Review at a place that is safe | Nowhere as one number. The census counts records in Review, not which of them are safe | This is what a crediting row reduces |

The same comparison counts 256 known weaknesses that are missed, and 181 of them are of a kind
with no check in that language. A missed weakness becomes a found one only through a new record
that the model confirms, or through a wrong Protected that is withdrawn.
[Decision 35](#decisions-for-the-owner) asks which meaning the owner's goal uses.

### The baseline, the checkpoints and the pass rule

- **The baseline** is the scan of the eight samples at the base of 09, on `stage` at `fb85dfe7b`
  or a later merge of it: once without a model, and once judged with `gemini-decision-1`. Contract
  09 lists the judged scans: Juice Shop 96 requests, vuln-nextjs 168, oss-oopssec-store 30, DVWA
  380, vuln-symfony 84, ThreatByte 62, vuln-django-play-plus 115 and vulnapp-python 45, about 980
  in all. A second scan of one sample of each group, about 314 requests, is the control for the
  noise of the model.
- **A checkpoint** follows each phase, and each deliverable that moves records: the offline
  metrics, as a diff against the checkpoint before.
- **The pass rule for "improved", fixed now.** At the last checkpoint, against the baseline:
  1. No record is lost on any sample. "Lost" is by the identity of a record.
     `TestCompareApplications` fails on any changed digest, so 09 defines the comparison.
  2. No known weakness of a key is Protected that was not Protected before.
  3. In each of the three language groups at least one sample has fewer records with a gap that
     names an unread callee, or fewer records whose protection is `unknown`.
  4. Every record that left Protected is listed with its reason, and the evaluator finds it right
     against the source.
  5. On each judged sample the false positives are not more and the known
     weaknesses that are found are not fewer, and at least one of the two is better on at least
     one sample.
- **If rule 3 fails for a group,** the result is recorded as it is. The initiative then has given
  that group proofs and withdrawn credits, and no measured reduction.

### Offline and paid

Everything in the table that says "Offline" costs nothing and runs at every checkpoint. The
statuses that a user sees need a judged scan.

**The owner loosened the rule for this initiative** on 2026-12-28: "we can loosen this to
determine the possible benefit". Judged scans of the sample set with `gemini-decision-1` are
approved for the baseline and for each checkpoint. Another provider or model still needs the
owner's word. The list is in contract 09 and is confirmed once at sign-off
([decision 40](#decisions-for-the-owner)):

| When | Samples | Requests |
| --- | --- | ---: |
| The baseline | All eight | About 980 |
| The control, at the same revision | vuln-nextjs, vuln-symfony, ThreatByte | About 314 |
| A checkpoint of a deliverable | Only the samples on which the offline table has a moved record | At most 980 |
| The last checkpoint | All eight | About 980 |

### Who reads a key

- The agents that write rows, origin functions and fixtures never open an answer key, a guide of
  a sample or a per-record result of a scored run.
- One evaluator, who writes no row, scores the judged runs and checks rule 2 and rule 4. It reports
  counts and the records of rule 4, not the rows of a key.
- The census and `TestCompareApplications` need no key, so the builders may run both.

## Centralization

### Why we need this

It is the first measure of the initiative. The owner: "the idea was to centralize 'names' for
functions and libraries in the Go data structure instead of scattered through the code." A plan
that only says "33 rows" does not say whether a name has left the code. This section defines the
count. It is a required output of the baseline of 09 and of every checkpoint.

### What exists

The [inventory](../../../evaluation/unread-code-facts-inventory.md) counted the names once, at
`f726a044b`. Its script is **not tracked** in this repository: only the page is. So the count
cannot be made again at another commit today. 09 adds a tracked script.

| Reader | Places | Occurrences of names of the nine kinds | Of those, `operation` | The crediting kinds |
| --- | ---: | ---: | ---: | ---: |
| JavaScript and TypeScript, `langjs` | 197 | 791 | 437 | 289 |
| PHP, `langphp` | 93 | 548 | 295 | 243 |
| Python, `langpy` | 82 | 447 | 246 | 166 |
| Java, `langjava` | 12 | 30 | 28 | 0 |
| Shared, `parse` | 6 | 33 | 2 | 31 |
| **All** | **390** | **1,849** | **1,008** | **729** |

Beside the nine kinds the inventory counted 957 occurrences for inputs, entries, access rules and
data models of frameworks, and 686 words of a language itself and of public standards.

### The metric

Three numbers, for each reader, at the base and after each deliverable.

| Number | What it counts | How | Exact? |
| --- | --- | --- | --- |
| **C1 · Rows** | The rows of the table, by language file and by kind | `TestDeclaredFactsCount` | Exact |
| **C2 · Row names still in a reader** | For each row: the occurrences of its symbol as a quoted string, or as a word of a quoted list, in a Go file of `scan/internal/lang*` or `scan/internal/parse` that is no test. The goal for a row is 0 | A script that reads the export of the table and the source | Exact. A name that is also a word of a grammar is counted too, and the script lists it apart |
| **C3 · Hard-coded names** | The count of the inventory, made again: places and occurrences by reader and kind | The inventory's four steps, as a tracked script | Approximate, as the inventory says. It is for the trend |

**What "left the reader" means.** A name has left when C2 is 0 for its row: no code of a language
package and no shared code names it. Three things do **not** count as leaving:

- **A selector.** An arm of a `switch` that only picks the saved word still names the function.
  A new function of that sort would still need a new arm, which is what the purpose forbids.
- **A fallback arm,** which answers a call as today when the row does not bind.
- **A name in another place of the same reader,** such as a table for the witnesses of a helper.

So C2 is the strict number, and C1 alone is not the measure: a row whose name still stands in a
reader centralizes the decision, not the name.

### What the core moves, said plainly

Measured at `fb85dfe7b` for the 33 PHP builtins of the core: all 33 stand in `langphp`, 105
times, in 12 files. `calls.go` has 30 of them, `summary_witness.go` 16, `log_content.go` 9,
`deserialization_guards.go` 8, `password_hash.go` 6, `recovery_delivery.go` 5, `sql_facts.go` 4,
`guards.go` 3.

| After | C1 | C2 for the 33 names | Why |
| --- | ---: | --- | --- |
| The base | 0 | 33 names, 105 occurrences | |
| 01 | 6 | The same | No reader asks |
| 08a | 6 | The same | The six arms stay, as selectors and as the fallback |
| 08b, as contracted | 33 | **33 names still in the reader.** Fewer occurrences: `operandValue` and the two other consumers read through the lookup, and 4 names leave the shared `php_effects.go` | The 29 selectors of decision 22, and the fallback for a named or an unpacked argument |

### What it takes for a name to leave a reader

| What keeps the name in the reader | What removes it | Cost |
| --- | --- | --- |
| The selector of the saved word, for 29 names | The row says what the reader saves: for `encodes`, whether the function encodes or removes; for `independent`, the word follows the class. [Decision 45](#decisions-for-the-owner) | One field. The saved word of `crc32` changes, and its records are listed |
| The fallback for a named or an unpacked argument, for 33 names | The slot by name, and the reading of an unpacked argument ([decision 23](#decisions-for-the-owner)) | Reader code for two forms of a call |
| A hash with its second argument written as `false` | The loss of that right credit is accepted, or a row gets a way to name a switch argument | An owner decision. A row holds no condition today |
| The same names at other places of the reader: guards, logging, password storage, account recovery, witnesses | Each place asks the lookup, where it means what the kind means. A place that means something else, such as what a check accepts, keeps its names | A deliverable of its own: [R1 of the roadmap](#deferred) |

With decision 45 answered yes, 08b removes the 29 arms, and C2 falls for those names at
`calls.go`. All 33 leave the PHP reader only after R1.

### What 09 must add

- A tracked script under `.zazz/evaluation/` that gives C2 from the export of the table and the
  source, and C3 by the inventory's steps, at any commit.
- The baseline of C1, C2 and C3 at the base of 09, in its evaluation page. C3 is made again
  there, because three reader changes merged since `f726a044b`.
- The same three numbers at every checkpoint, beside the findings.
- One pass rule: C3 never rises after 02, and C2 never rises for a row that exists.

## The trial

**Deferred** with 04. The owner approved the requests of arm M on 2026-12-28.

The trial compares the table with no facts and with the general method. Its offline arms are the
measurement of 04. The rule and the arms are the proposal's
([the trial](../../../proposals/unread-code-facts-implementation.md#the-trial)).

| Arm | What it does | Cost | In this plan |
| --- | --- | --- | --- |
| **N** | No names at all in the Twig reader, by a local change that is not committed | Offline | A part of 04 |
| **S** | What 04 ships: the rows, and the reader's arm where no row binds | Offline | A part of 04 |
| **T** | The rows only. The reader's arm is off for the seven names, by a local change that is not committed | Offline | A part of 04. It gives the count for decision 7 |
| **M** | No rows. For each function or filter, one closed question to the model with its source | 56 paid requests, 60 with the Encore bundle | **Held.** It runs only after the owner's yes to decision 10, and after 04 |

- **The pass rule, fixed before the first run.** S passes when no status differs from the commit
  before, on every fixture and sample. T passes with no credit at a wrong place on the generated
  pages and no changed raw record. M passes with no wrong answer on its 28 names and at least the
  credits of T. A difference smaller than that of the control is no result.
- **What it decides.** T passes and M fails or is not run: go on with phase 2. Both pass: the
  owner compares rows against requests for the next kind. T fails: keep the names in the reader,
  and stop after 04.
- **Arm M, if it runs,** follows the [experiment rule](../../../standards/scan-design.md#experiments-and-measurement):
  one attempt for each request, no retry, a hard stop at the count, a neutral control, labels made
  from the source before any answer is seen. It gets a short contract of its own then.
- **Every result is recorded,** passed or failed, in a tracked page under `.zazz/evaluation/`.

## Specifications to write

**After the pivot:** the contracts of the core are 09, 07, 01, 02, 03 and 08. [What each needs
rewritten](#what-each-contract-needs-rewritten) is in the core. 04, 05 and 06 keep their files and
are deferred. No contract is written for 10 to 17.

The eight contracts are written, first recorded on 2026-12-28. They are on
`scan-declared-facts-plan` and are reviewed in that one pull request. None is approved. The
implementer is an Opus agent for each. A reviewer is Opus, or Fable where the reason says so
([models for each role](../../../standards/project-preferences.md#models-for-each-role)). Where a
contract and this plan differ on a shared decision, this plan holds, and the contract is corrected.

| File | Scope | Depends on | Branch of its pull request | Implementer | Reviewer, and why | Ready? |
| --- | --- | --- | --- | --- | --- | --- |
| [01-table-and-lookup.md](01-table-and-lookup.md) | The types, the kind `writes`, `FactFor`, seven checked rows, the row tests. The page, the export and the check script | Decisions 1 to 5, 13, 20 | `scan-declared-facts-01-table` | Opus | Fable. Every later deliverable rests on the lookup, and an error in the safety rule credits wrongly everywhere | **Written,** not approved |
| [02-standard-and-known-exceptions.md](02-standard-and-known-exceptions.md) | The new standard, the list in two parts, made again at its base, the two rewritten sentences. The short additions to seven documents and `AGENTS.md` | 01. Decisions 1, 12, 14, 15, 16, 21, 26 | `scan-declared-facts-02-standard` | Opus | Fable. It changes the owner's own rules, and a place that the list misses is a credit that nobody sees | **Written,** not approved |
| [03-saved-fields-and-readers.md](03-saved-fields-and-readers.md) | The two saved fields, both readers, the report line. The schema, the user pages and the two architecture pages | 01 | `scan-declared-facts-03-saved-fields` | Opus | Opus. It follows the form of the sensitive-field fields, which exists | **Written,** not approved |
| [04-twig-lock-proof.md](04-twig-lock-proof.md) | The reader of `composer.lock`, the reference for a Twig name, `callWrite` and `settle`, the collector of misses. The conformance programs, the two test lines, the offline arms | 01, 02, 03. Decision 6 | `scan-declared-facts-04-twig-lock-proof` | Opus | Fable. It is the first credit path, in the reader whose last change took three passes, and it must change no status | **Written,** not approved |
| [05-twig-names-leave-the-reader.md](05-twig-names-leave-the-reader.md) | Seven names leave the arm of `callWrite`. The gap and its reason, and the list of records that leave Protected | 04 and its count. Decision 7 | `scan-declared-facts-05-twig-names-leave` | Opus | Opus. A few lines, with a fixed acceptance | **Written, with a start gate:** it starts only after the count of 04 and the owner's decision 7. The contract gives the mechanism for the gap |
| [06-encore-rows.md](06-encore-rows.md) | Two rows with `WritesBalancedMarkup`, and the removal of `twigMarkupFunctions`. Before them, a draft that gives two existing tests a lock file. The records that leave Protected without a locked version | 04. Decisions 8, 9 and 25 | `scan-declared-facts-06a-encore-test-lock`, then `scan-declared-facts-06b-encore-rows` | Opus | Opus. Small, but it changes existing tests: the reviewer checks the alert against the diff | **Written, with a start gate:** decisions 8 and 9, both before 06a. The range of the rows is fixed by the check, not by the contract |
| [07-php-builtin-proof.md](07-php-builtin-proof.md) | One origin function for a PHP function. Every crediting arm of `callValues` and the builtin guards of `guards.go` ask it. `isset` and `empty` are exempt | Decision 24. After 02 it also updates the notes of its list entries, and removes none | `scan-declared-facts-07-php-builtin-proof` | Opus | Opus. The issue gives the six cases. Use Fable if a second pass finds one more hidden form | **Written,** not approved |
| [08-php-builtin-rows.md](08-php-builtin-rows.md) | Three kinds about arguments, 33 rows checked on PHP 8.6.0, 10 names that stay. The same names in `phpPlainCalls`, `operandValue` and `phpWitnessBuiltin`. The three listed losses of credit | 07, 01, 03, 04. Decisions 6, 22, 23, 25 | `scan-declared-facts-08-php-builtin-rows` | Opus | Fable. The first kinds about arguments, 33 rows that each can credit wrongly, and credits that are withdrawn on purpose | **Written,** not approved. Decisions 22 and 23 are open |
| No file: the trusted names of JavaScript | See [the outlines](#outlines) | The owner's choices on downloads and on the scope against #808 | Not assigned | Opus | Fable | **An outline.** The names are not classified, and four packages were not read |
| No file: the roots that a framework enforces | See [the outlines](#outlines) | Two probes of the JavaScript package reader | Not assigned | Opus | Fable | **An outline.** Three parts of reader code have no design yet |
| No file: the shared table of path transformations | See [the outlines](#outlines) | The owner's choice between two ways. The JavaScript outline | Not assigned | Opus | Opus | **An outline.** It needs a decision first |
| No file: arm M of the trial | 56 paid requests | Decision 10, and 04 | None: it changes no code | The lead | The owner reads the result | **Held** |

**The contracts of phase 4** are not written. Each is ready for a contract unless the last
column says what blocks it.

| File | Branch of its pull request | Est. counted | Implementer | Reviewer, and why | Ready? |
| --- | --- | ---: | --- | --- | --- |
| [09-findings-baseline.md](09-findings-baseline.md), written on 2026-12-28 | `scan-declared-facts-09-findings-baseline` | 11, and the first fixtures | Opus | Opus. A script, a test and a record | **Ready.** Decision 31 for the fixtures |
| `10-js-origin-function.md` | `scan-declared-facts-10-js-origin-function` | 16 | Opus | Fable. A binding in the reader with the most names. This class of defect came back in three reviews | **Ready.** Decision 29 for the width |
| `11-js-rows.md` | `scan-declared-facts-11-js-rows` | 24 | Opus | Fable. Rows that credit, and the first rows with an import | **Ready after 09:** the census fixes which builtins are in it. Decision 28 |
| `12-trusted-markup.md` | `scan-declared-facts-12-trusted-markup` | 26. It may be two pull requests: the rule, then the rows | Opus | Fable. A general rule in three readers | **Ready.** The three issues give the expected results |
| `13-render-calls.md` | `scan-declared-facts-13-render-calls` | 20 | Opus | Opus. Adding rows only | **Ready** |
| `14-python-origin-and-roots.md` | `scan-declared-facts-14-python-origin-and-roots` | 24 | Opus | Fable. An origin function, a package reader and three kinds | **Ready.** Decision 28. The probe of #862 is its first step |
| `15-js-sendfile-root.md` | `scan-declared-facts-15-js-sendfile-root` | 16 | Opus | Fable. Two new proofs in the reader | **After probe P1.** The contract can be written now with the probe as its first step and a stop if no lock format names the nested copy |
| `16-path-transform-receiver.md` | `scan-declared-facts-16-path-transform-receiver` | 10 | Opus | Opus. Shared code, with a small change | **Ready.** Decision 30 |
| `17-census-rows.md` | `scan-declared-facts-17-census-rows` | Not known | Opus | Fable | **After 09.** The rows are the result of the census. Decision 34 |

A row without a file is in this plan only.

**Each contract answers** the [five questions](../../../standards/design-principles.md#before-you-build-five-questions)
for its own deliverable, lists the rows that it adds with their checks, names each
language-specific conditional that it introduces with [its justification](#language-specific-conditionals-in-shared-code),
and names its halt conditions.

## Pull requests

**After the pivot:** the stack to build is the table of [the core](#what-the-core-is): 09, 07, 01, 02, 03, 08, each on the branch before it. The table below is the first plan, and holds for a deferred deliverable when it is reopened.

**The documentation pull request.** This plan, the index and the eight contracts are one pull
request from `scan-declared-facts-plan` to `stage`: 11 counted files. It is reviewed and
approved before any implementation starts.

**The implementation stack.** The owner asked for stacked branches on top of the plan branch, in
this one worktree, one active branch at a time. Each layer is one deliverable, counted against its
parent ([stacks](../../../standards/pr-slices.md#stacks)).

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | State of `stage` after it merges |
| --- | --- | --- | ---: | --- | --- | --- |
| 01 | `scan-declared-facts-01-table` | `scan-declared-facts-plan` | 11 in the core | The plan is approved | The lookup test returns the row and the origin for a locked package, and each reason for nothing | The table and its page exist. Nothing asks the table. No scan output changes |
| 02 | `scan-declared-facts-02-standard` | `scan-declared-facts-01-table` | 20 | 01 reviewed | Every place of the list is found at the base | The standards allow a declared fact and list every other credit. The scanner is unchanged |
| 03 | `scan-declared-facts-03-saved-fields` | `scan-declared-facts-02-standard` | 27 | 02 reviewed | The same hand-made report through both readers gives the same entries | Both readers accept the fields. No scan writes them |
| 04 | `scan-declared-facts-04-twig-lock-proof` | `scan-declared-facts-03-saved-fields` | 21 | 03 reviewed. Decision 6 | The record of `q` has the entry, and `TestArchitectureBaseline` passes with its golden file unchanged | A Twig credit names its row. No status changes. The run counts the misses |
| 05 | `scan-declared-facts-05-twig-names-leave` | `scan-declared-facts-04-twig-lock-proof` | 13 | 04 reviewed. Decision 7 | A project without a lock file gets `unknown` with the gap | The seven names credit only as rows |
| 06a | `scan-declared-facts-06a-encore-test-lock` | The top of the stack then | 3 | Decisions 8 and 9. The check has named a version | Both tests pass with the lock file and with `twigMarkupFunctions` unchanged | Two tests have a lock file. Nothing else changes |
| 06b | `scan-declared-facts-06b-encore-rows` | `scan-declared-facts-06a-encore-test-lock` | 13 | 06a reviewed. The check passed for both rows | The six crediting cases keep their credit with a lock file. The requires-only copy loses it, record by record | No names of a package are left in the Twig reader without a check, except `path`, `url` and the function `date`, which the list names |
| 07 | `scan-declared-facts-07-php-builtin-proof` | The top of the stack then | 10 | None. Planned above 04 | The six cases of #809 | A project function is no longer taken for a builtin |
| 08 | `scan-declared-facts-08-php-builtin-rows` | `scan-declared-facts-07-php-builtin-proof` | 36 in the core, as [two pull requests](#08-is-two-pull-requests) | 07 reviewed. 04 below it | The check script for 33 rows, and the three listed losses | 33 builtins credit as checked rows |

- **The estimates** count product code, tests, documents, standards and the two index pages. The
  export under `testdata/` is a fixture. The generated page `docs/scan/declared-facts.md` is
  counted here: a contract may declare it as generated output with its command and its check
  ([declarations](../../../standards/pr-slices.md#declare-generated-output-and-exceptions)).
  No slice is planned at or above `warn_files_per_pr`, and none plans an exception.
- **Why slice 1 is split.** By review concern, not by the count
  ([decision 13](#decisions-for-the-owner)). The lowest slice that owns each shared contract: 01
  for the row type and the lookup, 02 for the rules, 03 for the saved schema. Higher slices keep
  those as [shared design](#shared-design-and-decisions) says.
- **Review before stacking.** A draft finishes its review passes before the next branch starts
  ([review before stacking](../../../standards/pr-process.md#review-before-stacking)). Before each
  new branch, check that the lowest open draft still merges with `stage`.
- **A fix goes to the lowest unmerged layer that owns it,** and is carried upward by a merge. No
  force push.
- **Phases 2 and 3 do not depend on each other, above 04.** Both build on 04: 08 needs its
  collector, its conformance helper and its two test lines. 07 needs nothing below it. If
  decision 7, 8 or 9 is slow, phase 3 goes first, on top of 04. The base in the table is "the
  top of the stack then" for that reason.
- **Phase 4** stacks on the same line. The bases follow [the order by value](#the-order-by-value).
- **The other order, if 07 is built first** ([decision 19](#decisions-for-the-owner)). The
  stack stays one line. The base of 07 is `scan-declared-facts-plan`. The base of 01 is
  `scan-declared-facts-07-php-builtin-proof`. 02 to 06b keep their bases. The base of 08 is the
  top of the stack then, which has 04 below it, and not the branch of 07. 07 has no list to
  update in that order, so 02 writes the notes of those entries with the proven origin.
- **Backing out.** 04 can be reverted alone only while 05, 06b and 08 are not merged: each of
  them needs it. Then the fields have no writer, and the readers accept that. 02 cannot be
  reverted while 04 is merged. 05 can be reverted alone, and the credits of the spelling come
  back. 07 can be reverted alone at any time before 08.
- **A known gap gets an issue before its pull request is ready.** The plan knows two. A package
  without a row can register the same Twig name as a package with a row: 04 files it. The
  versions between the two ends of a checked range were not read: 01 files it.

### The order by value

**After the pivot:** steps 1 to 3 of this order are the core, without 10 and 04. The rest is deferred.

The numbers of the deliverables are names. The order of the stack is by what each gives the
owner's goal, and it needs decisions 19 and 32.

| Step | Deliverables | What it gives |
| ---: | --- | --- |
| 1 | 09 | The baseline. Nothing can be shown without it |
| 2 | 07, 10 | **The first true positives.** Wrong credits are withdrawn in PHP and JavaScript. Neither needs the table or a decision on crediting |
| 3 | 01, 02, 03, 04 | The table, the rules, the saved fields and the first reader. No status changes |
| 4 | 12, 13 | True positives from the adding kinds: records that are missed today, and `raw` in place of `encoded` |
| 5 | 11, 14 | **The first reduction of false positives:** rows for the builtins that the census names. And the credits of today in JavaScript and Python get their proof |
| 6 | 08, 05 | The withdrawals of PHP and of the Twig names |
| 7 | 06a, 06b, 15, 16 | The Encore rows, the root of `sendFile`, the receiver of a path transformation |
| 8 | 17 | The rows that the census still ranks |

- One branch is active at a time, and a draft finishes its review passes before the next branch
  starts.
- The base of each branch is the branch of the step before it. So the base of 07 is the branch
  of 09, the base of 10 is the branch of 07, and the base of 01 is the branch of 10.
- A deliverable needs below it what its row of the phase table says. This order keeps that: 12
  has 07 and 10 below it, 11 has 10 and 04, 08 has 07 and 04.
- 12 needs the origin function of Python for its Python row. In this order 14 comes after 12. So
  12 builds the part of that function that a class from an import needs, and 14 completes it.
  The contract of 12 says so.

## User documentation

| Guide | The question it must answer | Updated in | The check that follows the guide |
| --- | --- | --- | --- |
| `docs/scan/declared-facts.md`, new and generated | What does Code Scan know about a function of my library, at which versions, and from which source? | 01, and each deliverable that adds a row | `TestDeclaredFactsDocCurrent` |
| `docs/scan/README.md` | Where is that page? | 04, when the first scan uses a row | Markdown lint checks the link |
| `docs/scan/findings-schema.md` and the JSON schema | What are the members of `declared_facts` and `declared_fact_table`? | 03 | A saved report of 04 validates against the schema |
| `docs/scan/interpreting-results.md` | What does the new line in the report mean, and what does it not say? | 03 | A walkthrough on the report of the example page |
| `docs/scan/detection-capabilities/twig.md` | Which Twig names are rows, why does my project need a `composer.lock`, and what do I see without one? | 04, 05, 06 | The example of the guide is a test project of 04, and after 05 its lockless form |
| The analysis guide of the family, under `docs/scan/analysis/` | One sentence when names of that family move | 08 | Read against the rows |

The guides stay true until the behavior ships: 04 says "the record names the row", and only 05
says "without a lock file the field is unknown".

## Verification and review

### The combined check

**The combined check of the core.** One example is followed through the core: the three lines of
PHP of [the index](index.md#an-example).

| Step | Deliverable | The check |
| --- | --- | --- |
| The base has the three calls credited, and one judged scan says what a user sees | 09 | The case of the sample fixtures, and the baseline |
| A function of the project named `htmlspecialchars` in another file is read, and the builtin keeps its credit | 07 | The first case of #809 |
| A row of `encodes` for `htmlspecialchars` exists, checked by a run, and the lookup returns it for a reference with the proof `language` | 01 | `TestDeclaredFactsValid`, the test of the lookup, the check script |
| The standards allow the credit, and the arm of `callValues` is on the list | 02 | The recorded search |
| A report with one entry for that row is accepted by both readers | 03 | The reader tests |
| The record of the first line names the row. The second and the third line are `unknown`, with a gap | 08 | The acceptance criteria of 08, and the table of moved records at the checkpoint |

**The combined check of the first plan,** for the deferred Twig path:

One example is followed from the problem to a named test in each deliverable. The page is
`{{ items|length }}<p>{{ q }}</p>`, in a Symfony project whose `composer.lock` has `twig/twig` at
`v3.21.1`.

| Step | Deliverable | The check |
| --- | --- | --- |
| The row for the filter `length` exists, with its source and a check at both ends of its range | 01 | `TestDeclaredFactsValid`, and the check script against 3.21.1 and 3.31.1 |
| A reference without a package, with a function that answers `3.21.1`, gets the row and an origin with the package | 01 | The test of the lookup |
| The standards allow the credit, and the arm of `callWrite` is on the list | 02 | The recorded search |
| A report with one entry for that row is accepted by both readers and shown in one line | 03 | The reader tests, and the view test |
| The record of `q` is `encoded` in `html_text` as before, and has the entry with the version and the line of the lock file | 04 | Criterion 1 of slice 1, and `TestArchitectureBaseline` unchanged |
| Without the lock file: `encoded` as before, no entry, and a miss counted | 04 | Criterion 3 |
| Without the lock file: `unknown`, with a gap that names the filter and the reason | 05 | The same test, with its new expectation |

**The prerequisite that the handoff rests on.** 04 imports the lookup of 01 and writes the field
of 03. If 01 changed the origin after 03 was reviewed, the reader tests of 03 run again on the
combined head before 04 starts.

### What is measured, before and after

All of it is offline. "Before" is the tip of the layer below. The numbers of today are those that
#788 stated: on vuln-symfony 0 of 15 escaped Twig fields `encoded`, 3 raw fields, 22 records.

| Sample | Measured | At | Expected |
| --- | --- | --- | --- |
| Every fixture of `scan/` | Records that differ from the layer below. Request digests | Each deliverable | None for 01 to 04 and 06a. In 04 the fixtures get the summary and no entry, because none has a `composer.lock`. For 05, 06b, 07 and 08 only the listed records |
| vuln-symfony as it is | Escaped fields `encoded` and `unknown`, raw fields, records, records with an entry | 04, 05, 06b | 0 of 15, 3 and 22 throughout. No entry: the place is lost at the Encore call before every field |
| A copy that requires the Encore bundle, without a lock entry for it | The same. With the arm off: the credits that are lost. At 06b: each record that leaves Protected | 04, 05, 06b | 2 of 15 at 04. The builder states before the run how many of the 2 are lost at 05. At 06b none of the 2 is left, because the bundle is not locked |
| A copy that requires and locks the bundle | The same, with the reason for each field that has no credit | 06b | 2 of 15 |
| A second Symfony application, not read while 04 is built | The same as for the copy | 04, 05 | Stated before the run. The lead names the application |
| Generated pages against the real Twig, with the arm off | Credits at a wrong place, raw records that changed, the number of different pages | 04 | 0 and 0 |
| The PHP fixtures and one PHP sample | Records that leave Protected, each with its reason. Records that move toward Protected | 07, 08 | Only repairs leave. None moves toward Protected |
| One scan of vuln-symfony | Elapsed time and peak memory | Before 01, after 04, after 08 | No visible change. A lookup is one map read, and a lock file is read once for a project. This is a signal to look, not a limit |
| Every run | The misses, by reason, one line each | From 04 | Printed |

The results go to a tracked page under `.zazz/evaluation/`, and the design of what passes goes to
`.zazz/architecture/`. Answer keys stay away from the builders.

### Review

Each draft gets at least two review passes and at most four, by an agent that did not write it
([review passes](../../../standards/pr-process.md#review-passes-run-in-series)). When a third pass
finds one more form of the same problem, the approach changes: the form is not repaired. For this
initiative that most likely means a binding form. The answer is then to accept fewer forms.

| Review | Finding and consequence | Decision and reason | Evidence or outstanding check |
| --- | --- | --- | --- |
| The proposal, two independent reviews, 2026-12-27 | The lookup needed the package to find the row. Two tables of the move list did not mean their kind | Taken in by the proposal's fourth version: the reference holds no package, and no table moves as a whole | [Rules for the builder](../../../proposals/unread-code-facts-implementation.md#rules-for-the-builder) |
| This plan, two independent passes, 2026-12-28 | Pass 1: 06b took credits away without saying so, the lookup had lost three rules, and 08 depended on 04 without naming it. Pass 2: the amended wording still forbade what part 2 allows | All taken in. The list has two parts, and each "no" of a decision names what happens to every deliverable | [Decisions](#decisions-for-the-owner), [S2](#s2--the-lookup), [S9](#s9--the-standards-wording) |
| The writers of the eight contracts, 2026-12-28 | 35 points where the plan was wrong, silent or at odds with a contract | Settled in the S-sections, or sent to the owner as decisions 20 to 26 | The contracts are corrected to agree. Their own review is open |

### Not verified

- **The packages for the check of 01.** Folders with `twig/twig` and `symfony/twig-bridge` are on
  this computer. The first search of this plan missed them. Decision 20 is the fallback if a
  version is missing.
- **The census** was made on the saved reports under `docs/samples/`, which are of the scanner at
  `676776b3d` and judged, and it was derived again by an independent agent. It was not made at
  `fb85dfe7b`. 09 makes it again. The class of each callee was set by hand, and the basis of a
  Protected record was read from text.
- **No test and no scan was run for this plan.** One script was run over saved reports. The names were looked up. The claims that no
  existing expectation changes in 05, and that exactly two fixtures would change their report
  digest without the two lines, are the proposal's readings.
- **The size estimates** are counts of the files that the proposal lists for each part. No
  branch exists to count.
- **The list of known exceptions** was not looked up place by place for this plan. 02 does that.
- **The numbers of the sample** after 06 and after #864 are expectations.
- **The elapsed time and the memory** were not measured.

## The five questions

The [five questions](../../../standards/design-principles.md#before-you-build-five-questions), for
the initiative. Each contract answers them again for its deliverable. The proposal's
[own answers](../../../proposals/unread-code-facts.md#the-five-questions) are the base.

1. **Which pattern is this?** The scanner meets a call or a name whose code it does not read, and
   a result depends on what that code does.
2. **Which rule finds it, and which three cases show that?** An unread callee gives `unknown` and
   a gap that names it. A fact of a closed kind applies only when the reader proved where the name
   comes from, and a crediting fact also needs a checked version. Three cases: a template filter
   of a package that the project locks; a builtin that a function of the project hides; a call of
   a framework whose root directory comes from a parameter.
3. **Does it hold in every supported language?** The kinds, the lookup, the precedence and the
   saved fields are shared. `scan/internal/analysispacks` owns the rows and the lookup, and
   `scan/internal/analysis` owns the reference, the origin and the saved types. Finding where a
   name comes from is language-specific reading, because each language defines its scopes and
   imports: it stays in the language package, as one function. The first kind, `writes`, has names
   in one language today. [The next section](#language-specific-conditionals-in-shared-code) says
   where that is justified.
4. **What is the simplest version, and what would be lost with it?** No facts at all: every reader
   falls back to `unknown`. It loses every credit behind a template function and behind a builtin:
   15 of 15 escaped fields of the sample are `unknown` then. The next simplest version is phase 1.
   A table without the proof of origin is simpler still, and it is what the readers have today:
   it credits a spelling.
5. **How does it fail, and does somebody see it?** A wrong row is found by its check before the
   merge, and after it the record names the row. A name bound wrongly is found by the three
   generated programs. A row that does not bind gives a reason in the gap and a count in every
   run. A missing row leaves `unknown` and a gap. A table that grows into a list of libraries
   shows in `TestDeclaredFactsCount`. The full list is in the proposal's
   [risks](../../../proposals/unread-code-facts.md#risks-and-who-sees-a-failure).

**Against the [Bitter Lesson](../../../standards/design-principles.md#the-bitter-lesson).** A table
is a rule made by hand. So the general rule of each kind comes first, a missing row costs
precision and never a record, and arm M would measure the table against the general method. Arm M
is held, so that comparison is not made until the owner says so.

## Language-specific conditionals in shared code

[Design principle 2](../../../standards/design-principles.md#2-one-rule-for-every-programming-language)
asks for a justification of every language-specific conditional in shared code, in the contract.
A field that only one language can set, a capability check and a selection rule count. These are
the ones that the initiative would introduce. The planning found no `if` on a language name.

| # | What it is | Where | Why it is language-specific | Justified in |
| ---: | --- | --- | --- | --- |
| Core | The selection rule "a row applies only to a name of its language group" | The key of the lookup, and the list of row files | A plain registration entry is data. The rule is justified once | [01](01-table-and-lookup.md), and the new sentence in design principle 2 that 02 adds |
| Core | The symbol of a PHP function is compared in lower case | The PHP reader, which lowers the name before it asks | PHP function names ignore case. It is reading, in the language package. It is listed so that nobody moves it into the lookup | [01](01-table-and-lookup.md) and [07](07-php-builtin-proof.md) |
| Core | Only PHP rows exist, so only the PHP reader asks the table | `langphp` | The kinds `encodes`, `independent` and `carries` name no language, and each has names in three readers today. The others are deferred | [08](08-php-builtin-rows.md) |

Rows 1 to 4 and 6 to 10 below belong to the deferred design. None is built in the core.

| # | What it is | Where | Why it is language-specific | Justified in |
| ---: | --- | --- | --- | --- |
| 1 | The kind `writes` with its field `Output` | `analysispacks`, the row type | Only the PHP reader follows what a page writes through a call of a package, so only PHP rows can set it today. The meaning names no language, and the consumer `parse.HTMLPlacement` is shared. The second reader is Python, when it follows a Jinja filter | `01-table-and-lookup.md`, with the owner's decision 5 as the recorded exception and its exit condition |
| 2 | The namespaces `template_function` and `template_filter` | `analysis`, constants | The same: only Twig names use them today | `01-table-and-lookup.md`, with the same rationale as 1 |
| 3 | The proof `locked` | `analysis`, a constant, and step 3 of the lookup | Only a name without an import needs it, and only the PHP reader has such a name in this plan. The lookup treats the proof, not the language | `01-table-and-lookup.md` |
| 4 | The lookup asks `ref.Package`, which is `nil` when a reader reads no manifest of an ecosystem | `FactFor` | A capability check. The Java reader reads no manifest, so a crediting row of a Maven package can never apply. The result is the same for any reader without the function: `not_locked` | `01-table-and-lookup.md` |
| 5 | The selection rule "a row applies only to a name of its language group" | The key of the lookup, and the list of row files | A plain registration entry is data. The rule is justified once | `01-table-and-lookup.md`, and the new sentence in design principle 2 that 02 adds |
| 6 | A leading `v` of a version is dropped | The range comparison in `analysispacks` | `composer.lock` writes `v3.21.1`. The rule is applied to every ecosystem, so it is no branch. It is named because one ecosystem is its reason | `01-table-and-lookup.md` |
| 7 | The value `WritesBalancedMarkup` | `analysispacks` | As 1 | `06-encore-rows.md`, citing 1 |
| 8 | The field `Module` is empty for PHP and Java and set for JavaScript and Python | The row and the reference | An import of PHP or Java names the symbol itself. The form of the key is fixed for each group, and the reader fills it | The first contract that builds `Module`: the JavaScript outline. Not built in 01 to 08 |
| 9 | Names are compared by the rule of the ecosystem: PyPI ignores case and treats `-`, `_` and `.` alike | The reader's function that answers `ref.Package`, in a language package | It is reading, in the language package. It is listed so that nobody moves it into the lookup | The Python part of the roots outline |
| 10 | `pathReceivers` and `pathTransformKinds` hold spellings of JavaScript and Python together | `scan/internal/parse/path_claims.go`, existing | A change of how the receiver is bound affects an existing shared table keyed by the spellings of two languages | The contract of the path-transformation outline |

The saved fields, the report line, the pipeline and the Agent's reader get no conditional on a
language. A contract that finds one more names it and stops for the owner if it changes a shared
decision.

## Scope and next decisions

**Excluded, and why.**

- Entries, request inputs, access rules and data models of frameworks: each kind of entry brings
  its input in its own way, so code is allowed there.
- What a check accepts, and the words of grammars and of public standards.
- A fact file of the scanned project, and a cache of model answers between runs.
- [#864](https://github.com/zazzcode/zazzles/issues/864), [#329](https://github.com/zazzcode/zazzles/issues/329),
  [#821](https://github.com/zazzcode/zazzles/issues/821) and [#832](https://github.com/zazzcode/zazzles/issues/832).
- The questions, the policies and the statuses. None changes.
- Dependency Audit.

**What needs a later update outside this directory.** The root [index](../../index.md) at each
merge. The proposal's outcome, in 02. The entries of #788, #781 and #779 in the root index, which
are stale today and belong to their own records.

**What the owner needs to decide now** is in [the state after the pivot](#the-state-after-the-pivot).
Before the pivot it was: decisions 1 to 9 and
12, and the added decisions 13 to 16, 19 to 22, 24, 26 to 29, 31 and 32. Decisions 23 and 25 are needed before
08, and 25 before 06b. Decision 10 can wait until 04 is merged. Decisions 11, 17 and 18 block
nothing.

**The next authorized step** is to correct the contracts of the core, finish their review, and to
bring the plan, the contracts and [the decisions](#decisions-for-the-owner) to the owner. This
plan gives no permission to implement, to download a package or to make a paid request.
