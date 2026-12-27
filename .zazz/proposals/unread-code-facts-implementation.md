# Declared facts: implementation plan

**Implementation plan of a proposal · 2026-12-27 · Code Scan.** This plan belongs to the proposal
[Declared facts](unread-code-facts.md). It is written for a session that builds the table and has
none of the context of 2026-12-27. **Nothing here is approved until the proposal's
[outcome](unread-code-facts.md#outcome) says so.** After the approval, each slice still needs its
own implementation contract ([where the contract lives](../standards/spec-hygiene.md#where-the-contract-lives)).
This page is an implementation plan, so it has no length target
([Markdown structure](../standards/markdown-structure.md#proposals-specifications-and-implementation-plans)).

Existing packages, types, functions and paths were checked on the branch
`fix-785-php-emitted-twig-markup` at `914c77471`. That branch holds the drafts
[#786](https://github.com/zazzcode/zazzles/pull/786) and
[#788](https://github.com/zazzcode/zazzles/pull/788), so a few names are not on `stage` yet:
`twigMarkupFunctions` and `parse.HTMLPlacement`. Every name that this plan **proposes** is in
[names that do not exist yet](#names-that-do-not-exist-yet). Check a name against the code before
you rely on it.

## Contents

- [Reading list, in order](#reading-list-in-order)
- [Glossary](#glossary)
- [Rules for the builder](#rules-for-the-builder)
- [The types](#the-types)
- [Files and names](#files-and-names)
  - [Checklist: add a library](#checklist-add-a-library)
  - [Checklist: add a kind](#checklist-add-a-kind)
- [The ten kinds](#the-ten-kinds)
- [Example files](#example-files)
  - [What the checks found](#what-the-checks-found)
- [What a row may not hold](#what-a-row-may-not-hold)
- [Binding in each reader](#binding-in-each-reader)
  - [JavaScript and TypeScript](#javascript-and-typescript)
  - [PHP](#php)
  - [Python](#python)
  - [Java](#java)
- [The saved result, the report and the Agent](#the-saved-result-the-report-and-the-agent)
- [The tests](#the-tests)
- [The slices](#the-slices)
  - [Slice 1: what a Twig function writes](#slice-1-what-a-twig-function-writes)
  - [Slices 2 to 5](#slices-2-to-5)
- [The trial](#the-trial)
- [Do and do not](#do-and-do-not)
- [Proposed wording for standards and architecture documents](#proposed-wording-for-standards-and-architecture-documents)
- [The later step: a project file](#the-later-step-a-project-file)
- [Names that do not exist yet](#names-that-do-not-exist-yet)

## Reading list, in order

Read the first four groups before you write code. Open the others when a slice needs them.

| # | Read | Why |
| ---: | --- | --- |
| 1 | [AGENTS.md](../../AGENTS.md) and [agent execution](../standards/agent-execution.md) | The worktree, the branch model, no paid request without the owner's word |
| 2 | [Design principles](../standards/design-principles.md) | General before specific, one rule for every language, the stop rule, the five questions |
| 3 | [General detection](../standards/general-detection.md) | The order of decisions when something is not detected. A declared fact is late in that order |
| 4 | The proposal [Declared facts](unread-code-facts.md) | What was decided, the safety rule, and where the table fits |
| 5 | [Scan design](../standards/scan-design.md): facts are true of the lines they cite; experiments; saved records are contracts; reaching a target application | What a fact may claim, how a measurement is made, and how a saved field is added |
| 6 | [Tracing](../standards/tracing.md) | Unread code is a limit. A change that follows more code only adds records |
| 7 | [Analyzers](../standards/analyzers.md): tenets; add a form | What Protected needs. Unknown names are never silent |
| 8 | [Architecture](../architecture/README.md): language adapters and the shared core; where a rule belongs; packages | The import directions and the owner of each package |
| 9 | [Saved results](../architecture/saved-results.md): versions; the two readers; list of sensitive field names | The model for the two new saved fields |
| 10 | [What we tried and dropped](../learnings/tried-and-dropped.md) | Lists of forms, word lists and proofs of a result failed. Do not repeat them |
| 11 | [Package origin](../learnings/detection-generalization/database-package-operations.md) | One table line for a package worked. A list of its forms found 0 of 30 |
| 12 | [Protection catalog](../specifications/scan/remediation-evidence/03a-protection-catalog.md), `scan/internal/analysispacks/protection_forms.go` and `protection_forms_test.go` | The form to follow: typed rows, a digest, a generated page, a test in both directions |
| 13 | `internal/sensitivefields/load.go` and `fieldstest/` | The form to follow for one shared test table, and for the later project file |
| 14 | The [inventory](../evaluation/unread-code-facts-inventory.md) | Every counted place with its file |

The issues and pull requests of 2026-12-27, and what each teaches:

| Issue or pull request | What it teaches |
| --- | --- |
| [#849](https://github.com/zazzcode/zazzles/issues/849), [#850](https://github.com/zazzcode/zazzles/pull/850) | The owner's request and this proposal |
| [#786](https://github.com/zazzcode/zazzles/pull/786) | `parse.HTMLPlacement`: escaping is credited only where every tag before a field was read. The kind `writes` feeds it |
| [#788](https://github.com/zazzcode/zazzles/pull/788) | The two Encore names. A fact was a little wrong ("one element"), and a name counted only after the package was proven. Its three review passes are the history of slice 1 |
| [#779](https://github.com/zazzcode/zazzles/pull/779) | The rule "keep and add": the values that are read go on, and what is not read becomes `unknown` with a gap |
| [#781](https://github.com/zazzcode/zazzles/pull/781), [#768](https://github.com/zazzcode/zazzles/issues/768) | A name spelled like the Flask application counted as that application. A root counts only when the files decide it |
| [#818](https://github.com/zazzcode/zazzles/issues/818), [#821](https://github.com/zazzcode/zazzles/issues/821) | Which directories are settled, and a prefix check whose base comes from the request |
| [#808](https://github.com/zazzcode/zazzles/issues/808), [#809](https://github.com/zazzcode/zazzles/issues/809) | A trusted name that a local, a parameter or a project function hides. Slices 2 and 3 close these classes |
| [#804](https://github.com/zazzcode/zazzles/issues/804), [#819](https://github.com/zazzcode/zazzles/issues/819), [#300](https://github.com/zazzcode/zazzles/issues/300) | A value from unread code can pass escaping. The general rule comes first, and `trusted_markup` only adds a name |
| [#766](https://github.com/zazzcode/zazzles/issues/766), [#798](https://github.com/zazzcode/zazzles/issues/798) to [#802](https://github.com/zazzcode/zazzles/issues/802), [#829](https://github.com/zazzcode/zazzles/issues/829) | Which argument is the template and which the data. The kind `render` and the slot |
| [#329](https://github.com/zazzcode/zazzles/issues/329) | One question for each unread callee in place of word lists. It can use the kind `operation` |

## Glossary

| Word | Meaning |
| --- | --- |
| **Unread code** | Code that a call runs and that the scanner did not read: a package, a framework, a builtin of the language |
| **Fact** | Something the scanner states about the code. A fact that the scanner reads is literally true of the lines it cites |
| **Declared fact** | A fact about unread code that a row of the table states. It applies only together with a proven origin |
| **Row** | One declared fact: one symbol of one package, one kind |
| **Kind** | One of the ten closed meanings of a row. A kind means the same in every language |
| **Origin** | Where a name at a place comes from: the language's own library or a symbol of a package, with the proof |
| **Binding** | The step in which a reader proves the origin of a name at a place |
| **Proof** | `language`, `import` or `manifest`: how the origin was proven |
| **Slot** | One argument of a call, named in a neutral way: its position, its parameter name, or a key of an option object |
| **Adding row** | A row that can only add a record, a dependency or a `raw`: the kinds `operation`, `render`, `trusted_markup` |
| **Crediting row** | A row that can remove a dependency, a gap or an uncertainty, so that a record can move toward Protected: the other seven kinds |
| **Settled** | A value that is decided before a request arrives |
| **Credit** | An effect that moves a record toward Protected |
| **Gap** | A fact that the scanner could not establish, saved on the record with its place |

## Rules for the builder

These are the lessons of 2026-12-27, and the three rules that keep the balance between general
code and library-specific facts. Each lesson cost at least one review pass.

1. **Bind by origin, never by spelling.** A name gets a fact only when the reader proved where
   it comes from at that place. A parameter named `app`, a project function named
   `htmlspecialchars` and a destructured `escape` each got the credit of the real one.
2. **Credit only what was read.** Accept the binding forms that the reader reads. Every other
   form gives no origin. Do not write a list of the ways in which a name can be hidden.
3. **Keep what `stage` records, and add the uncertainty.** A change keeps every record. Where
   something is not read, the record gets `unknown` and a gap. It does not disappear.
4. **One reading and one lookup.** Each reader has one function that gives the origin, and every
   consumer in that reader uses it. No second table of names stands beside the lookup.
5. **When a third review finds one more form, change the approach.** Do not repair the form
   ([stop rule](../standards/design-principles.md#4-nothing-fragile)).
6. **A generated comparison counts its different cases.** A generator of this session repeated
   its random numbers, and its "10,000 pages" were a few hundred. Hash each generated case, and
   report and assert the number of different ones.
7. **Remove each condition once.** For each condition of the lookup and of an origin function,
   take it out, see that a named test fails for that reason, and put it back
   ([proof of coverage](../standards/testing.md#evidence-for-readers-and-shared-decisions)).
8. **A crediting row moves records toward Protected.** List each such record with the row off
   and on, and let the owner accept the list before the merge.
9. **A check against the library can change the row.** Three examples of this plan changed when
   the source was read: see [what the checks found](#what-the-checks-found).
10. **No name of a sample in a row, a fixture or a test.** A measurement may name a sample
    ([general patterns](../standards/general-detection.md#general-patterns-not-sample-fixes)).
11. **A row holds data, never logic.** No pattern, no condition, no special case. The general
    code makes every decision, and a row only supplies a fact. When no kind can express what a
    library does, stop: that is a question for a new kind, and the owner decides it once for
    every language ([checklist](#checklist-add-a-kind)).
12. **The general rule comes first.** Add a row only where the general rule cannot do the job
    without a name. SQL is found from the statement text and needs no row for a driver.

## The types

The sketches below show the design. They are not compiled. A slice builds only the part that
its rows use ([anti-slop rules](../standards/code-structure.md#4-anti-slop-rules)).

**In `scan/internal/analysis`:** the origin and the saved references. They are here because
they are saved with the record, and because `analysispacks` imports `analysis`, not the other
way.

```go
package analysis

// Ecosystems. The first four are the language's own library. The others are
// package registries, named as their manifest names them.
const (
	EcosystemJavaScript = "javascript"
	EcosystemPHP        = "php"
	EcosystemPython     = "python"
	EcosystemJava       = "java"
	EcosystemNPM        = "npm"
	EcosystemComposer   = "composer"
	EcosystemPyPI       = "pypi"
	EcosystemMaven      = "maven"
)

// Namespaces: where a symbol lives.
const (
	NamespacePackage          = "package" // the row is about every call on a value of the package
	NamespaceFunction         = "function"
	NamespaceMethod           = "method"
	NamespaceClass            = "class"
	NamespaceConstant         = "constant"
	NamespaceTemplateFunction = "template_function"
	NamespaceTemplateFilter   = "template_filter"
)

// Proofs: how a reader proved the origin of a name at a place.
const (
	ProofLanguage = "language" // the name is the language's own here
	ProofImport   = "import"   // a resolved import binds it, and nothing binds it again
	ProofManifest = "manifest" // the language has no import for it: the lock file of the owning project lists the package
)

// NameOrigin says where a name at a place comes from. A reader makes it.
type NameOrigin struct {
	Ecosystem string `json:"ecosystem"`
	Package   string `json:"package,omitempty"`
	Namespace string `json:"namespace"`
	Symbol    string `json:"symbol,omitempty"`
	// Version is the locked or exact version that the reader read, or "".
	Version string `json:"version,omitempty"`
	Proof   string `json:"proof"`
	// Bound is the line that proves it: the import, or the entry of the lock
	// file. A language proof has none.
	Bound *Evidence `json:"bound,omitempty"`
}

// DeclaredFactRef names one row that a record rests on.
type DeclaredFactRef struct {
	ID     string     `json:"id"`   // DeclaredFact.ID()
	Kind   string     `json:"kind"` // the saved word of the kind
	Origin NameOrigin `json:"origin"`
	At     Span       `json:"at"` // the call or the name that the fact was applied to
}

// DeclaredFactTable says which table a scan used.
type DeclaredFactTable struct {
	Version int    `json:"version"`
	SHA256  string `json:"sha256"`
	Rows    int    `json:"rows"`
}
```

Two fields are added, both optional and never sent to the decision model:

```go
// in CandidateUse, beside SensitiveFieldEntries
DeclaredFacts []DeclaredFactRef `json:"declared_facts,omitempty"`

// in AnalysisReport, beside SensitiveFields
DeclaredFactTable *DeclaredFactTable `json:"declared_fact_table,omitempty"`
```

**In `scan/internal/analysispacks`:** the row, the closed sets of the kinds, the lookup.

```go
package analysispacks

// FactKind is one of the ten kinds. The numbers are not saved: String gives the saved word.
type FactKind uint8

const (
	FactOperation     FactKind = iota + 1 // "operation"
	FactRender                            // "render"
	FactTrustedMarkup                     // "trusted_markup"
	FactCarries                           // "carries"
	FactEncodes                           // "encodes"
	FactIndependent                       // "independent"
	FactWrites                            // "writes"
	FactContains                          // "contains"
	FactSettled                           // "settled"
	FactStops                             // "stops"
)

// Credits reports a kind that can move a record toward Protected.
func (k FactKind) Credits() bool {
	return k != FactOperation && k != FactRender && k != FactTrustedMarkup
}

// WritesOutput is what a call in a template writes.
type WritesOutput uint8

const (
	WritesText           WritesOutput = iota + 1 // a string or a number: the engine escapes it, or it holds no markup character
	WritesBalancedMarkup                         // zero or more complete elements
)

// ValueClass is all that a result of the kind independent can hold.
type ValueClass uint8

const (
	ClassNumber ValueClass = iota + 1
	ClassBoolean
	ClassDigest // hexadecimal or base64 text of a hash
	ClassLength
	ClassRandom
)

// TemplateForm says what the template slot of a render call holds.
type TemplateForm uint8

const (
	TemplateName TemplateForm = iota + 1 // the name of a template file
	TemplateText                         // the text of the template
)

// FactSlot names one argument of a call in a neutral way.
type FactSlot struct {
	set      bool
	position int    // from 0; -1 when only the name is known
	name     string // the parameter name, for a call that passes it by name
	option   string // a key of the option object at position
	keywords bool   // every argument that is passed by name and is no other slot
	receiver bool   // the value that the method is called on
}

func Arg(position int) FactSlot                   { return FactSlot{set: true, position: position} }
func ArgNamed(position int, name string) FactSlot { return FactSlot{set: true, position: position, name: name} }
func OptionOf(position int, key string) FactSlot  { return FactSlot{set: true, position: position, option: key} }
func Keywords() FactSlot                          { return FactSlot{set: true, position: -1, keywords: true} }
func Receiver() FactSlot                          { return FactSlot{set: true, position: -1, receiver: true} }

// CheckHow says how a row was checked against the library.
type CheckHow uint8

const (
	CheckRun    CheckHow = iota + 1 // generated inputs were run through the library
	CheckSource                     // a person or an agent read the tagged source
)

// FactCheck is the record of the check of a crediting row.
type FactCheck struct {
	How      CheckHow
	Versions string // the versions that were checked: "3.31.1", or "3.21.1, 3.31.1"
	Date     string // "2026-12-27"
}

// DeclaredFact is one row.
type DeclaredFact struct {
	Ecosystem string // analysis.Ecosystem…
	Package   string // as the manifest writes it; "" for the language itself
	Versions  string // the checked range: ">=3.21.1 <3.32.0"
	Namespace string // analysis.Namespace…
	Symbol    string // the name as the code imports it; "" for NamespacePackage
	Kind      FactKind

	// The fields of the kind. A row sets only those of its kind.
	Family     string       // FactOperation: the candidate kind, such as "nosql_query_candidate"
	Contract   string       // FactOperation: an operation contract ID, as a constant
	Operand    FactSlot     // FactOperation, FactContains
	Template   FactSlot     // FactRender
	TemplateIs TemplateForm // FactRender
	Data       FactSlot     // FactRender
	Engine     string       // FactTrustedMarkup: "twig", "handlebars", "jinja"
	From       []FactSlot   // FactCarries, FactEncodes
	Contexts   []string     // FactEncodes: XSS output contexts or operand slots
	Class      ValueClass   // FactIndependent
	Output     WritesOutput // FactWrites
	Root       FactSlot     // FactContains

	Source string    // a public address of the tagged source or the manual
	Check  FactCheck // required for a crediting row
	Limit  string    // one sentence: what the fact does not say. Shown on the generated page
}

// ID is ecosystem/package/namespace/symbol/kind. Nobody types it.
func (f DeclaredFact) ID() string

// FactFor returns the row of one kind for an origin. It returns false when
// there is no row, when the origin has no proof, and for a crediting row of a
// package when the version of the origin is empty or outside the range.
func FactFor(origin analysis.NameOrigin, kind FactKind) (DeclaredFact, bool)

// DeclaredFacts returns every row, sorted by ID, as a deep copy.
func DeclaredFacts() []DeclaredFact

// DeclaredFactsDigest is the lowercase hex SHA-256 of the canonical JSON of DeclaredFacts().
func DeclaredFactsDigest() string
```

Points that the sketch decides:

- **The kinds, outputs and classes are numbered types.** A misspelled constant, a misspelled
  field and a value of the wrong type do not build. A number written by hand builds, so
  `TestDeclaredFactsValid` refuses a value outside the constants.
- **Ecosystem, namespace and proof are strings,** because they are saved. A literal that is not
  one of the constants builds, and the same test refuses it.
- **`FactFor` has no branch on a language.** It compares the four identity fields, the proof and
  the version. That is all.
- **The version range has one syntax for every ecosystem:** `>=A <B`, or `=A`, with versions of
  up to three numbers. A leading `v` is dropped. A version with another form, such as
  `4.3.1.RELEASE` or `2.0.0-beta1`, is outside every range, so there is no fact.
- **An origin for an adding kind needs a proof and no version.**
- **`Contexts` uses the words that exist:** `XSSOutputContexts()` in
  `scan/internal/analysispacks/protection_forms.go` and the operand slots of `analysis`, such as
  `analysis.PathSlotFile`.

## Files and names

Everything is in `scan/internal/analysispacks`. No package is new except one test helper.

| File | Content |
| --- | --- |
| `declared_facts.go` | Shared by all languages: the kinds, the row type, `FactFor`, `DeclaredFacts`, the digest, the validation, and the list of row files |
| `declared_facts_<group>_<family>.go` | The rows of one package family of one language group |
| `declared_facts_test.go` | `TestDeclaredFactsValid`, `TestDeclaredFactsCount`, `TestDeclaredFactsDocCurrent`, `TestDeclaredFactsExportCurrent` |
| `factstest/` | The generators of the three programs for each row, which every reader's test uses |
| `testdata/declared-facts.json` | The JSON export, written by the test under `-update` |

**Two levels, both in the file name.** Go keeps one package in one directory, so the levels are
parts of the name.

1. **The language group:** `js`, `php`, `python`, `java`. JavaScript and TypeScript are one
   group, because they use the same npm packages. The reason for this level: nothing in a row is
   shared across languages except the vocabulary. A row of `flask` is never read by the PHP
   reader.
2. **The package family:** the language's own library first, then one file for each family. The
   reason for this level: a small file gives a small diff, and two authors do not collide.

| Group | Ecosystems of its rows | Example files |
| --- | --- | --- |
| `js` | `javascript`, `npm` | `declared_facts_js_builtins.go`, `declared_facts_js_express.go`, `declared_facts_js_templates.go`, `declared_facts_js_sanitizers.go` |
| `php` | `php`, `composer` | `declared_facts_php_builtins.go`, `declared_facts_php_symfony.go`, `declared_facts_php_twig.go` |
| `python` | `python`, `pypi` | `declared_facts_python_stdlib.go`, `declared_facts_python_flask.go`, `declared_facts_python_django.go` |
| `java` | `java`, `maven` | `declared_facts_java_jdk.go`, `declared_facts_java_spring.go` |

**The family word** is short, in lower case, with letters and digits only: the framework or the
concern, not the full package name. `declared_facts_php_symfony.go` holds `symfony/twig-bridge`
and `symfony/webpack-encore-bundle`. Split a file by area when it passes about 40 rows:
`declared_facts_php_builtins_strings.go`.

**The package name inside the row is the truth.** The file name is only a place. A package
whose name has a slash or a scope, such as `symfony/twig-bridge` or `@scope/name`, is written in
the row exactly as its manifest writes it. Each file declares one variable, and
`declared_facts.go` lists the files once:

```go
// in declared_facts_php_twig.go
var factsPHPTwig = []DeclaredFact{ /* rows */ }

// in declared_facts.go: one line for each file, sorted
var declaredFactFiles = []struct {
	group string // "js", "php", "python", "java"
	name  string
	rows  []DeclaredFact
}{
	{"js", "builtins", factsJSBuiltins},
	{"js", "express", factsJSExpress},
	{"php", "builtins", factsPHPBuiltins},
	{"php", "twig", factsPHPTwig},
}
```

`TestDeclaredFactsValid` checks that every row of a file has an ecosystem of its group. Two
authors who each add a file meet only on that one line.

**How large the table can get.** The inventory counts 1,849 names. At three to five lines for a
row that is about 6,000 to 10,000 lines in a few dozen files, if every name moved. They do not
move at once: [the slices](#the-slices) move the names that credit first, and the 1,008 names
of operations last or never. Three things keep the table small:

- A row stands only where the general rule cannot do the job without a name.
- No row is for one sample application.
- `TestDeclaredFactsCount` holds the number of rows for each kind and each language group in one
  small table in the test. A pull request that adds a row changes that table, so growth is
  visible in review.

**Performance.** The rows are compiled into the binary. On the first call of `FactFor`, the rows
are put once into a map in memory, with `sync.OnceValue`, as `Foundation` in
`internal/sensitivefields/load.go` does for its list. The key is ecosystem, package, namespace,
symbol and kind, so a lookup is one map read. Building the map refuses a second row with the
same key, and `TestDeclaredFactsValid` fails on it before a build can ship. A few thousand rows
cost microseconds to index and a few hundred kilobytes. A scan spends its time on parsing source
files. No special file structure is needed.

**A row that the decision model or a scan proposes** arrives as a Go literal in a pull request,
with the gap that asked for it. It is a proposal until its check is recorded.

### Checklist: add a library

No reader code changes when the kind exists and the reader can prove the origin of the name.

- [ ] Say which scan showed the gap, and why the general steps do not close it.
- [ ] Find the file: the language group, then the family. Make a new file for a new family, and
      add its line to `declaredFactFiles`.
- [ ] Write the row: ecosystem, package as the manifest writes it, namespace, symbol as the
      code imports it, kind, and the fields of that kind.
- [ ] **An adding row** (`operation`, `render`, `trusted_markup`) needs no version, no source and
      no check. The reader needs an origin with any proof.
- [ ] **A crediting row** (the other seven kinds) needs `Versions`, `Source` and `Check`. Check it
      against the real library at both ends of the range, by a run where the kind has a
      property to run. The reader needs the proof `language`, or `import` or `manifest` with a
      locked version inside the range.
- [ ] Run `go test ./scan/internal/analysispacks`. Change the count in `TestDeclaredFactsCount`.
      Run the same test with `-update` to write the page `docs/scan/declared-facts.md` and the
      export `testdata/declared-facts.json`.
- [ ] Run the reader's test. The three generated programs for the new row run without a new
      test.
- [ ] For a crediting row, list every record that moves toward Protected with the row off and
      on, on the fixtures and the samples. The owner accepts the list.
- [ ] State the number of rows for each kind and group in the pull request.

### Checklist: add a kind

A new kind is a change to the design. It needs the owner's word and its own contract.

- [ ] Say which pattern it is, without the name of a library, and show three packages in at
      least two languages that have it.
- [ ] Say which general rule comes first, and what a missing row costs. It must cost precision,
      never a record.
- [ ] State the meaning in one sentence that holds for every language, and whether the kind adds
      or credits.
- [ ] Add the constant, its saved word, its fields and their validation in `declared_facts.go`.
- [ ] Write the shared rule that consumes it once, for every language. The reader only maps the
      arguments of the call to the slots and hands the typed fact on.
- [ ] Add the generator of the three programs for each namespace that the kind uses, and one
      program of the kind in each reader that has a row of it.
- [ ] Add the kind to the generated page, to the standard `declared-facts.md` and to this list.
- [ ] Build it only with its first row.

## The ten kinds

The list is closed. Each kind has one meaning for every language
([one rule for every language](../standards/scan-design.md#one-rule-for-every-language)). A kind
is used only where the general steps of
[when something is not detected](../standards/general-detection.md#when-something-is-not-detected)
cannot give the result. No kind says "safe": a kind states what the code does, and the policy
of the family decides what follows.

In the tables, **Checked** names the library version and how the row was checked on 2026-12-27.
"Source" means that the file was read. "Run" means that the function was called with a few
inputs. "Not checked" means that the package is not on the computer where this plan was
written: check the row before you add it.

### `operation`

- **Meaning.** A call on a value of this origin is an operation of one family, and the named
  slot is its operand.
- **Consumed by.** The contract of the record (`analysis.APIModel`), for which
  `analysispacks.Attach` selects the components. The decision model says what the call does.
- **Direction and proof.** It adds a record. It cannot credit. It needs an origin with any proof,
  and no version.
- **The general rule that comes first.** SQL by its statement text, and the project's own code.
  For a package, one row for the whole package comes before a row for a symbol.

| Origin | Fields | Checked |
| --- | --- | --- |
| `npm` `mongodb`, the whole package | `Family: "nosql_query_candidate"`, `Contract: MongoDBDocumentContract` | The package name, against `mongodb` 7.9.1. The row claims nothing about a method. This is `storePackages` today |
| `php`, function `shell_exec` | `Family: "command_execution_candidate"`, `Operand: Arg(0)` | Run, PHP 8.6.0: the one parameter is `command` |
| `python`, function `subprocess.run` | `Family: "command_execution_candidate"`, `Operand: Arg(0)` | Run, Python 3.14.7: the signature starts with `*popenargs` |
| `java`, method `javax.script.ScriptEngine.eval` | `Family: "code_execution_candidate"`, `Contract: JavaScriptEngineContract` | Not checked. This is `scriptBinding` today |

- **Not allowed.** A row for each method of a package: `find`, `findOne`, `updateOne` of
  `mongodb`. That is a list of the forms of a driver, and it found 0 of 30 on other code. The
  package row and the model's answer cover them.
- **Tests.** The three programs. A program with a made-up package that has no row still gives a
  record or a gap ([unknown names](../standards/analyzers.md#unknown-names-are-never-silent)).

### `render`

- **Meaning.** The call renders a template. One slot holds the name or the text of the template,
  and one slot holds the data.
- **Consumed by.** The XSS records (`analysis.XSSFacts`, `parse.AssembleXSSClaims`) and, when the
  template slot holds text, the record of the family `code` with the kind
  `template_injection_candidate`.
- **Direction and proof.** It adds a record. It needs an origin with any proof.
- **The general rule that comes first.** A request value in any argument of a call that compiles
  template text ([#802](https://github.com/zazzcode/zazzles/issues/802)). Which argument is the
  template cannot be asked, so it is a row.

| Origin | Fields | Checked |
| --- | --- | --- |
| `npm` `ejs`, function `render` | `Template: Arg(0)`, `TemplateIs: TemplateText`, `Data: Arg(1)` | Source, `ejs` 3.1.10, `lib/ejs.js`: `exports.render = function (template, d, o)`. With two arguments, option names in the data are read as options |
| `composer` `twig/twig`, method `Twig\Environment::createTemplate` | `Template: ArgNamed(0, "template")`, `TemplateIs: TemplateText` | Source, `twig/twig` 3.31.1, `src/Environment.php` |
| `composer` `twig/twig`, method `Twig\Environment::render` | `Template: ArgNamed(0, "name")`, `TemplateIs: TemplateName`, `Data: ArgNamed(1, "context")` | Source, `twig/twig` 3.31.1, `src/Environment.php` |
| `pypi` `flask`, function `flask.render_template_string` | `Template: ArgNamed(0, "source")`, `TemplateIs: TemplateText`, `Data: Keywords()` | Not checked |
| `maven` `com.github.jknack:handlebars`, method `com.github.jknack.handlebars.Handlebars.compileInline` | `Template: Arg(0)`, `TemplateIs: TemplateText` | Not checked. This is `templateBinding` today |

- **Not allowed.** `Symbol: "render"` without a package, for "any method named render". A name
  without an origin is a spelling.
- **Tests.** The three programs. One program passes the template by position, one by name and
  one in a way that the reader cannot map to the slot: the last one gives no fact and a gap at
  the call.

### `trusted_markup`

- **Meaning.** An escaping output of the named engine writes a value of this origin as it is.
- **Consumed by.** `analysis.XSSPath.Protection`, which becomes `raw`, and then
  `applyXSSPolicy` in `scan/internal/judge/xss.go`.
- **Direction and proof.** It adds: `raw` in place of `unknown`. It needs an origin with any
  proof.
- **The general rule that comes first.** A value with a step that was not read is `unknown` at
  an escaping output ([#819](https://github.com/zazzcode/zazzles/issues/819)). That rule needs no
  name. The row only names a value that is known to be raw.

| Origin | Fields | Checked |
| --- | --- | --- |
| `npm` `handlebars`, class `SafeString` | `Engine: "handlebars"` | Source, `handlebars` 4.7.8, `lib/handlebars/safe-string.js` and `utils.js` |
| `composer` `twig/twig`, class `Twig\Markup` | `Engine: "twig"` | Source, `twig/twig` 3.31.1, `src/Markup.php` and `src/Runtime/EscaperRuntime.php` |
| `pypi` `markupsafe`, class `markupsafe.Markup` | `Engine: "jinja"` | Not checked |

- **Not allowed.** A row that says a result is never trusted markup, to give an escaped field
  its credit back. That is a credit under an adding kind. Use `independent` or `carries` with
  their proof.
- **Tests.** The three programs. The value at an escaped field gives `raw`. The same class name
  from another package gives `unknown`, not `encoded`.

### `carries`

- **Meaning.** The result holds the content of the named slots and of nothing else.
- **Consumed by.** The `Dependencies` and `Transfers` of the record. Every policy reads them.
- **Direction and proof.** It credits: it removes the other arguments and the gap of an unread
  call. A row of the language needs the proof `language`. A row of a package needs `import` or
  `manifest` and a version inside the range.

| Origin | Fields | Checked |
| --- | --- | --- |
| `php`, function `trim` | `From: {Arg(0)}` | Run, PHP 8.6.0: with a second argument the result is still a part of the first |
| `javascript`, function `decodeURIComponent` | `From: {Arg(0)}` | Run, Node 24.21.0 |
| `python`, function `os.path.basename` | `From: {Arg(0)}` | Run, Python 3.14.7 |

- **Not allowed.** `array_map` of PHP with `From: {Arg(1)}`. The result depends on what the
  callback in slot 0 does, and a row cannot say that.
- **Tests.** The three programs. A run against the language: a marker in every other argument
  never appears in the result.

### `encodes`

- **Meaning.** The result is the content of one slot, encoded or sanitized so that it cannot
  leave the named places of use.
- **Consumed by.** For XSS, `analysis.XSSPath.Protection` and `applyXSSPolicy`. For a path, the
  transformation kind that `parse.TransformKind` gives. The decision model still sees the call.
- **Direction and proof.** It credits. Proof as for `carries`.

| Origin | Fields | Checked |
| --- | --- | --- |
| `npm` `escape-html`, the default export | `From: {Arg(0)}`, `Contexts: {"html_text", "html_attribute"}` | Source, `escape-html` 1.0.3, `index.js`: it replaces `"`, `&`, `'`, `<` and `>` |
| `php`, function `htmlspecialchars` | `From: {Arg(0)}`, `Contexts: {"html_text"}` | Run, PHP 8.6.0. With `ENT_NOQUOTES` it leaves both quotes, so the attribute context stays with the reader, which reads the flags |
| `python`, function `html.escape` | `From: {Arg(0)}`, `Contexts: {"html_text"}` | Run, Python 3.14.7. With `quote=False` it leaves both quotes |

- **Not allowed.** `encodeURIComponent` with `Contexts: {"html_attribute"}`. A run on Node
  24.21.0 shows that it leaves `'` as it is. A context that the check does not show is not in
  the row.
- **Tests.** The three programs. A run against the library: generated inputs with every
  character that can leave the context, and the property that none is left.

### `independent`

- **Meaning.** The result holds no text of its arguments beyond one class: a number, a boolean,
  a digest, a length or a random value.
- **Consumed by.** The `Dependencies` of the record: the readers drop the dependency or mark it,
  as the protections `non_content` and `numeric` of the Python reader do today.
- **Direction and proof.** It credits. Proof as for `carries`.

| Origin | Fields | Checked |
| --- | --- | --- |
| `php`, function `intval` | `Class: ClassNumber` | Run, PHP 8.6.0: `intval("12<script>")` is `12` |
| `javascript`, function `Number` | `Class: ClassNumber` | Run, Node 24.21.0: `Number("12<script>")` is `NaN` |
| `python`, function `len` | `Class: ClassLength` | Run, Python 3.14.7 |

- **Not allowed.** `filter_var` of PHP as `independent`. What it returns depends on the filter
  in slot 1. A row holds what is true of every call, so the reader keeps that reading.
- **Tests.** The three programs. A run against the language: for generated inputs the result
  has only the characters of its class.

### `writes`

- **Meaning.** In a template, the call writes text that cannot change the place in the page, or
  it writes zero or more complete elements. Text cannot change the place when the engine escapes
  it or when it holds no markup character.
- **Consumed by.** `parse.HTMLPlacement`, which says in which place of the page a later field
  stands. After `WritesText` the place stays. After `WritesBalancedMarkup` the place stays in
  HTML text, and it is lost anywhere else.
- **Direction and proof.** It credits: the fields after the call keep their place. A template
  function has no import, so the proof is `manifest`, with a version inside the range.
- **The general rule that comes first.** Follow what the page writes while each piece is known
  ([#786](https://github.com/zazzcode/zazzles/pull/786)).

| Origin | Fields | Checked |
| --- | --- | --- |
| `composer` `twig/twig`, filter `length` | `Output: WritesText` | Source, `twig/twig` 3.31.1, `src/Extension/CoreExtension.php`: it returns `int` |
| `composer` `symfony/twig-bridge`, function `csrf_token` | `Output: WritesText` | Source, `symfony/twig-bridge` 6.4.51, `Extension/CsrfExtension.php` and `CsrfRuntime.php`: it returns `string` and has no `is_safe` option |
| `composer` `symfony/twig-bridge`, function `path` | `Output: WritesText` | Source, 6.4.51, `Extension/RoutingExtension.php`. The engine does not always escape it: see [what the checks found](#what-the-checks-found) |
| `composer` `symfony/webpack-encore-bundle`, function `encore_entry_script_tags` | `Output: WritesBalancedMarkup` | Not checked. The builder of [#788](https://github.com/zazzcode/zazzles/pull/788) read the source of the bundle |

The kind has names only in the PHP reader today, so all examples are of Composer packages. A
filter of Jinja or a helper of Handlebars has the same need. It gets rows when its reader
follows what a page writes.

- **Not allowed.** The filter `nl2br` with `Output: WritesText`. In `twig/twig` 3.31.1 it has
  `'is_safe' => ['html']` and writes `<br />`. Also not allowed: `raw` and `escape`. They are
  the language of Twig, and their effect depends on an argument.
- **Tests.** The three programs. A run against the real engine: generated pages with the call
  before a field, and the property that the HTML parser is in the same state after the output.

### `contains`

- **Meaning.** The call refuses an operand that leaves the directory in another slot.
- **Consumed by.** The path guard `analysis.PathGuardFrameworkRoot`, which the readers note in
  `parse.PathGuardInfo`, then `parse.FinishPathFlows` and `applyPathPolicy` in
  `scan/internal/judge/path.go`.
- **Direction and proof.** It credits, and only together with a root that is settled. Proof as
  for `carries`.

| Origin | Fields | Checked |
| --- | --- | --- |
| `npm` `express`, method `response.sendFile` | `Root: OptionOf(1, "root")`, `Operand: Arg(0)` | Source, `express` 5.3.0, `lib/response.js`, and `send` 1.2.1, `index.js`: with a root, a path with a `..` part gets status 403. A link inside the root is followed |
| `pypi` `flask`, function `flask.send_from_directory` | `Root: ArgNamed(0, "directory")`, `Operand: ArgNamed(1, "path")` | Not checked |
| `pypi` `django`, function `django.views.static.serve` | `Root: ArgNamed(2, "document_root")`, `Operand: ArgNamed(1, "path")` | Not checked |

PHP and Java have no name of this kind in the readers today.

- **Not allowed.** `os.path.join` of Python as `contains`. A run on Python 3.14.7 gives
  `/etc/passwd` for `os.path.join('/srv/files', '/etc/passwd')`: an absolute operand wins.
- **Tests.** The three programs, each with a settled root and with a root from the request. A
  run against the library: operands with `..`, an absolute path and an encoded separator are
  refused.

### `settled`

- **Meaning.** The value is decided before a request arrives.
- **Consumed by.** The base of a path guard: the `baseConstIs` argument of
  `parse.ClassifyPathGuardAST`, and the root of `contains`.
- **Direction and proof.** It credits, together with another fact. Proof as for `carries`.
- **The general rule that comes first.** The forms that the reader reads: a literal, a constant
  of the file ([#781](https://github.com/zazzcode/zazzles/pull/781),
  [#818](https://github.com/zazzcode/zazzles/issues/818)).

| Origin | Fields | Checked |
| --- | --- | --- |
| `javascript`, function `process.cwd` | none | Run, Node 24.21.0. `Limit`: a program that calls `process.chdir` changes it |
| `python`, function `os.getcwd` | none | Run, Python 3.14.7. `Limit`: `os.chdir` |
| `php`, function `getcwd` | none | Run, PHP 8.6.0: it takes no argument. `Limit`: `chdir` |

- **Not allowed.** `app.config` of Flask as a row. It is a value that the program writes.
  Whether it is settled is read from the project's code, or it stays open
  ([#768](https://github.com/zazzcode/zazzles/issues/768)).
- **Tests.** The three programs. One program in which a parameter has the name: no fact.

### `stops`

- **Meaning.** The call does not return to the statement after it.
- **Consumed by.** The check for "this branch always exits": `pyAlwaysExits` in `langpy`, the
  exit of a guard in `parse.ClassifyPathGuardAST`, and the same in the other readers.
- **Direction and proof.** It credits: a check before it holds on every way. Proof as for
  `carries`.
- **The general rule that comes first.** `return`, `throw` and `raise` are read as syntax.

| Origin | Fields | Checked |
| --- | --- | --- |
| `javascript`, function `process.exit` | none | It exists on Node 24.21.0. It was not called |
| `python`, function `sys.exit` | none | Run, Python 3.14.7: it raises `SystemExit`. The reader treats it as a `raise`: a `try` around it can catch it |
| `pypi` `flask`, function `flask.abort` | none | Not checked |

PHP has no row: `exit` and `die` are read as syntax.

- **Not allowed.** A class whose construction returns, such as `fastapi.HTTPException`. Only
  `raise HTTPException(…)` stops, and that is syntax. `pythonExitCalls` in
  `scan/internal/langpy/guard_lang.go` lists this class today: see
  [what the checks found](#what-the-checks-found).
- **Tests.** The three programs. A program with the call inside a `try` that catches it.

## Example files

Six small files, as they would stand in `scan/internal/analysispacks`. Together they have a row
of each kind. The version ranges are narrow on purpose: one version of each library was read.
Widen a range only after both ends are checked.

```go
// declared_facts_php_twig.go
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

const twigSource = "https://github.com/twigphp/Twig/blob/v3.31.1/src/"

var factsPHPTwig = []DeclaredFact{
	// writes. Checked: twig/twig 3.31.1, src/Extension/CoreExtension.php. length returns int.
	{Ecosystem: analysis.EcosystemComposer, Package: "twig/twig", Versions: ">=3.31.1 <3.32.0",
		Namespace: analysis.NamespaceTemplateFilter, Symbol: "length",
		Kind: FactWrites, Output: WritesText,
		Source: twigSource + "Extension/CoreExtension.php",
		Check:  FactCheck{How: CheckSource, Versions: "3.31.1", Date: "2026-12-27"}},

	// trusted_markup. Checked: twig/twig 3.31.1, src/Markup.php and src/Runtime/EscaperRuntime.php.
	{Ecosystem: analysis.EcosystemComposer, Package: "twig/twig",
		Namespace: analysis.NamespaceClass, Symbol: `Twig\Markup`,
		Kind: FactTrustedMarkup, Engine: "twig",
		Limit: "A Markup object that is made for another strategy is escaped."},

	// render. Checked: twig/twig 3.31.1, src/Environment.php.
	{Ecosystem: analysis.EcosystemComposer, Package: "twig/twig",
		Namespace: analysis.NamespaceMethod, Symbol: `Twig\Environment::createTemplate`,
		Kind: FactRender, Template: ArgNamed(0, "template"), TemplateIs: TemplateText},
}
```

```go
// declared_facts_php_symfony.go
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

var factsPHPSymfony = []DeclaredFact{
	// writes. Checked: symfony/twig-bridge 6.4.51, Extension/CsrfExtension.php and CsrfRuntime.php.
	{Ecosystem: analysis.EcosystemComposer, Package: "symfony/twig-bridge", Versions: ">=6.4.51 <6.5.0",
		Namespace: analysis.NamespaceTemplateFunction, Symbol: "csrf_token",
		Kind: FactWrites, Output: WritesText,
		Source: "https://github.com/symfony/twig-bridge/blob/v6.4.51/Extension/CsrfExtension.php",
		Check:  FactCheck{How: CheckSource, Versions: "6.4.51", Date: "2026-12-27"}},

	// writes. NOT CHECKED: the package is not on the computer where this plan was written.
	// The row has no range, no source and no check, so TestDeclaredFactsValid refuses it.
	// Fill them in from the tagged source before the row is merged.
	{Ecosystem: analysis.EcosystemComposer, Package: "symfony/webpack-encore-bundle",
		Namespace: analysis.NamespaceTemplateFunction, Symbol: "encore_entry_script_tags",
		Kind: FactWrites, Output: WritesBalancedMarkup},
}
```

```go
// declared_facts_php_builtins.go
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

const phpManual = "https://www.php.net/manual/en/function."

var factsPHPBuiltins = []DeclaredFact{
	// encodes. Checked by a run on PHP 8.6.0. The default flags convert both quotes.
	{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "htmlspecialchars",
		Kind: FactEncodes, From: []FactSlot{Arg(0)}, Contexts: []string{"html_text"},
		Source: phpManual + "htmlspecialchars.php",
		Check:  FactCheck{How: CheckRun, Versions: "8.6.0", Date: "2026-12-27"},
		Limit:  "A quoted attribute needs flags that convert the quote. The reader reads the flags."},

	// independent. Checked by a run on PHP 8.6.0.
	{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "intval",
		Kind: FactIndependent, Class: ClassNumber,
		Source: phpManual + "intval.php",
		Check:  FactCheck{How: CheckRun, Versions: "8.6.0", Date: "2026-12-27"}},

	// carries. Checked by a run on PHP 8.6.0.
	{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "trim",
		Kind: FactCarries, From: []FactSlot{Arg(0)},
		Source: phpManual + "trim.php",
		Check:  FactCheck{How: CheckRun, Versions: "8.6.0", Date: "2026-12-27"}},

	// operation. An adding row: no source and no check are required.
	{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "shell_exec",
		Kind: FactOperation, Family: "command_execution_candidate", Operand: Arg(0)},
}
```

```go
// declared_facts_js_templates.go
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

var factsJSTemplates = []DeclaredFact{
	// encodes. Checked: escape-html 1.0.3, index.js. It replaces " & ' < and >.
	{Ecosystem: analysis.EcosystemNPM, Package: "escape-html", Versions: "=1.0.3",
		Namespace: analysis.NamespaceFunction, Symbol: "default",
		Kind: FactEncodes, From: []FactSlot{Arg(0)}, Contexts: []string{"html_text", "html_attribute"},
		Source: "https://github.com/component/escape-html/blob/v1.0.3/index.js",
		Check:  FactCheck{How: CheckSource, Versions: "1.0.3", Date: "2026-12-27"},
		Limit:  "Not in a script, a style, a URL, an unquoted attribute or a tag."},

	// trusted_markup. Checked: handlebars 4.7.8, lib/handlebars/safe-string.js and utils.js.
	{Ecosystem: analysis.EcosystemNPM, Package: "handlebars",
		Namespace: analysis.NamespaceClass, Symbol: "SafeString",
		Kind: FactTrustedMarkup, Engine: "handlebars"},

	// render. Checked: ejs 3.1.10, lib/ejs.js.
	{Ecosystem: analysis.EcosystemNPM, Package: "ejs",
		Namespace: analysis.NamespaceFunction, Symbol: "render",
		Kind: FactRender, Template: Arg(0), TemplateIs: TemplateText, Data: Arg(1)},
}
```

```go
// declared_facts_js_express.go
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

var factsJSExpress = []DeclaredFact{
	// contains. Checked: express 5.3.0, lib/response.js, and send 1.2.1, index.js.
	{Ecosystem: analysis.EcosystemNPM, Package: "express", Versions: "=5.3.0",
		Namespace: analysis.NamespaceMethod, Symbol: "response.sendFile",
		Kind: FactContains, Root: OptionOf(1, "root"), Operand: Arg(0),
		Source: "https://github.com/pillarjs/send/blob/v1.2.1/index.js",
		Check:  FactCheck{How: CheckSource, Versions: "5.3.0", Date: "2026-12-27"},
		Limit:  "A symbolic link inside the root is followed. The check is in the package send."},
}
```

```go
// declared_facts_js_builtins.go
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

const nodeProcess = "https://nodejs.org/docs/latest-v24.x/api/process.html"

var factsJSBuiltins = []DeclaredFact{
	// settled. Checked by a run on Node 24.21.0.
	{Ecosystem: analysis.EcosystemJavaScript, Namespace: analysis.NamespaceFunction, Symbol: "process.cwd",
		Kind:   FactSettled,
		Source: nodeProcess,
		Check:  FactCheck{How: CheckRun, Versions: "24.21.0", Date: "2026-12-27"},
		Limit:  "A program that calls process.chdir changes it."},

	// stops. It exists on Node 24.21.0. It was not called: the check is the documentation.
	{Ecosystem: analysis.EcosystemJavaScript, Namespace: analysis.NamespaceFunction, Symbol: "process.exit",
		Kind:   FactStops,
		Source: nodeProcess,
		Check:  FactCheck{How: CheckSource, Versions: "24.21.0", Date: "2026-12-27"}},
}
```

The source addresses in these files were written from the package names and versions. They
were not opened. Open each one when you add its row.

### What the checks found

Reading the library changed these examples. This is why a crediting row needs its check.

| Example | What the source or the run showed | What changed |
| --- | --- | --- |
| The Twig functions `path` and `url` | `symfony/twig-bridge` 6.4.51 gives them an `is_safe_callback`. With no parameter, or with one constant parameter, the engine writes the URL without escaping. The comment in the source says why that is safe: the generator encodes the characters of a URL, and only `&` between two parameters would need escaping | The meaning of `WritesText` is "the engine escapes it, or it holds no markup character", not "the engine escapes it" |
| `Twig\Markup` | In `twig/twig` 3.31.1 a `Markup` object has the strategies it is safe for. The engine writes it as it is only for those | The row has a `Limit`. It is an adding row, so the wider claim is the safe one |
| Handlebars `SafeString` | In `handlebars` 4.7.8, `escapeExpression` writes any value that is no string and has a `toHTML` member as it is. `SafeString` is one such value | The general rule of [#804](https://github.com/zazzcode/zazzles/issues/804) is needed. The row cannot replace it |
| `htmlspecialchars` and `html.escape` | With `ENT_NOQUOTES`, and with `quote=False`, the quotes stay | The rows hold `html_text` only. The attribute context stays with the reader |
| `encodeURIComponent` | It leaves `'` | It cannot be a row for an HTML attribute |
| `os.path.join` | An absolute operand replaces the root | It cannot be a row of `contains` |
| `fastapi.HTTPException` | It is a class. Building an object returns | It cannot be a row of `stops`. `pyAlwaysExits` in `scan/internal/langpy/guard_lang.go` counts an expression statement that calls it as an exit. That was read in the code and not probed with a scan. Probe it before slice 4 |
| The sample vuln-symfony | Its template calls `encore_entry_script_tags`, but `composer.json`, `composer.lock` and `config/bundles.php` do not name the Encore bundle | With a binding by the manifest the sample gets no fact, and its 15 escaped fields stay `unknown`. The pull request of [#788](https://github.com/zazzcode/zazzles/pull/788) says the same |

## What a row may not hold

Each example is refused, by the compiler or by `TestDeclaredFactsValid`.

```go
// 1. A regular expression or a wildcard. Refused by the test: a symbol is a plain name.
{Ecosystem: analysis.EcosystemComposer, Package: "symfony/webpack-encore-bundle",
	Namespace: analysis.NamespaceTemplateFunction, Symbol: "encore_entry_.*_tags",
	Kind: FactWrites, Output: WritesBalancedMarkup}

// 2. A bare spelling without an origin. Refused by the test: a registry row needs a package,
//    and "any" is no ecosystem.
{Ecosystem: "any", Namespace: analysis.NamespaceFunction, Symbol: "escape", Kind: FactEncodes}

// 3. A protection without a source and a check. Refused by the test.
{Ecosystem: analysis.EcosystemNPM, Package: "escape-html", Versions: "=1.0.3",
	Namespace: analysis.NamespaceFunction, Symbol: "default",
	Kind: FactEncodes, From: []FactSlot{Arg(0)}, Contexts: []string{"html_text"}}

// 4. An entry for one sample application. Refused by the compiler: no such field.
{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "clean",
	Kind: FactEncodes, File: "src/Util/Html.php", Route: "/profile"}

// 5. A list of the forms of a call. Refused by the compiler: Symbol is one string.
{Ecosystem: analysis.EcosystemNPM, Package: "mongodb", Namespace: analysis.NamespaceMethod,
	Symbol: []string{"find", "findOne", "updateOne"}, Kind: FactOperation}

// 6. A verdict. Refused by the compiler: no such field.
{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "intval",
	Kind: FactIndependent, Class: ClassNumber, Status: "protected"}

// 7. Fields of another kind. Refused by the test: a row sets only the fields of its kind.
{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "intval",
	Kind: FactIndependent, Class: ClassNumber, Output: WritesText}
```

What `TestDeclaredFactsValid` checks, for every row:

- The ecosystem and the namespace are constants of `analysis`. The kind, the output, the class
  and the check are constants of their type.
- A registry row has a package. A language row has none. A row has a symbol unless its
  namespace is `package`.
- The symbol has only letters, digits, `_`, `.`, `:`, `\` and `$`.
- The fields of the kind are set, and no field of another kind is set.
- A crediting row has a source and a check. A crediting row of a package has a version range
  that parses and that holds every version of its check.
- No two rows have the same ID.
- Every row of a file has an ecosystem of the file's language group.

**A bad row cannot reach a user.** It does not build, or this test fails. The scanner reads no
fact file at run time.

## Binding in each reader

Binding is the reader's work. The table cannot do it. Each reader gets **one function** that
returns an `analysis.NameOrigin` for a name at a place, or nothing, and every place that uses a
fact calls it. The function reuses what the reader has.

**Symbol and package are two names.** The symbol is the name as the code imports it:
`flask.send_from_directory`, `Twig\Markup`, `com.github.jknack.handlebars.Handlebars`. The
package is the name as the manifest writes it: `flask`, `twig/twig`,
`com.github.jknack:handlebars`. The reader proves each one alone: the import gives the symbol,
and the manifest gives the package and its version. The row states that this package provides
this symbol, and its check confirms that.

**The three proofs.**

| Proof | The reader shows | Example |
| --- | --- | --- |
| `language` | The name is the language's own at this place. No definition of the project, no import and no local binding can be meant | `intval(…)` in a file whose namespace declares no `intval` and imports none |
| `import` | An import that the reader resolved binds the name to the symbol, and nothing binds the name again before this place | `from flask import send_from_directory` |
| `manifest` | The language has no import for this name. The lock file of the project that owns the file lists the package, and the reader read every place where the project can define such a name | A Twig function of a bundle |

**Rules that hold for every reader.**

- Accept only the binding forms that the reader reads. Any other form gives no origin.
- A definition of the project wins: the reader reads that code, and no row applies.
- A nearer binding wins: a parameter, a local, an import of another package.
- The manifest is that of the project which owns the file. When two projects in the repository
  can own it, there is no origin.
- The version comes from a lock file, or from an exact requirement in the manifest. A range in
  the manifest is no version.
- A call whose arguments the reader cannot map to the slots of the row gets no fact and a gap at
  the call.

**Which lock files exist, and which are read today.**

| Ecosystem | Lock files and exact requirements | Read today |
| --- | --- | --- |
| `npm` | `npm-shrinkwrap.json`, `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`; an exact version in `package.json` | Yes, for any package: `resolvePackage` in `scan/internal/langjs/package_manifest.go` |
| `composer` | `composer.lock` | No. Only the `require` section of `composer.json`: `symfonyProject.requires` in `scan/internal/langphp/symfony_project.go` |
| `pypi` | `requirements*.txt` with `==`, `poetry.lock`, `uv.lock` | Partly. `pythonPackageVersion` in `scan/internal/langpy/package_versions.go` opens these files and reads the version of one package, PyYAML |
| `maven` | Maven has no lock file. Gradle can write `gradle.lockfile` | No. `scan/internal` reads no `pom.xml` and no Gradle file |

### JavaScript and TypeScript

- **Today.** `sourceModule.imports` maps a local name to an `importBinding` with the module and
  the exported name (`scan/internal/langjs/modules.go`). `shadowed`
  (`scan/internal/langjs/analysis.go`) and `bindingReassigned`
  (`scan/internal/langjs/commonjs.go`) check the scope. `callResolution`
  (`scan/internal/langjs/call_index.go`) gives a call one of six kinds, among them
  `builtin_method` and `package_member`. `resolvePackage` gives the version and the file that
  established it, and `declarationEvidence` gives the evidence `dependency_declaration` for it
  (`scan/internal/langjs/package_manifest.go`).
- **Missing.** Some places compare the text of a callee without these checks
  ([#808](https://github.com/zazzcode/zazzles/issues/808)): `process.cwd()` when `process` is a
  parameter, `escape` taken from an object of the request.
- **The call site.** One new method on `moduleSet` returns the origin of a callee node. It uses
  `imports`, `shadowed`, `bindingReassigned` and `resolvePackage` for a package, and
  `callResolution` for a builtin. `verifiedOutputProtection` is the first caller.

Worked example, with `"escape-html": "1.0.3"` in `package.json`:

```js
const escapeHtml = require('escape-html');
app.get('/greet', (req, res) => {
  res.send(`<p>${escapeHtml(req.query.name)}</p>`);
});
```

| Step | Result |
| --- | --- |
| The reader meets the call `escapeHtml(…)` | `verifiedOutputProtection` |
| It resolves the name | `imports["escapeHtml"]` has the module `escape-html`. The name is not shadowed and not assigned again. `resolvePackage` gives `1.0.3` from `package.json` |
| The origin | `npm`, `escape-html`, `function`, `default`, version `1.0.3`, proof `import`, bound at the `require` line |
| The row | `npm/escape-html/function/default/encodes` |
| The fact | The result is slot 0, encoded for `html_text` and `html_attribute`. The reader records the protection as it does today |
| Without proof | `const { escape } = req.app.locals; escape(x)` has no import. There is no origin and no fact, and the value keeps its gap |

First moves:

| Move | From | Names |
| --- | --- | ---: |
| The six library rows of the catalog, read through the lookup | `xssLibraryForms` in `scan/internal/langjs/xss_protection.go` | 6 packages |
| The converters | `conversionCallees` in `scan/internal/langjs/document_operand_checks.go`, `nativeCall` in `scan/internal/langjs/js_summary_witness.go` | 6 and 9 |
| The settled values of Node | `constantPathValue` and `coreModuleReference` in `scan/internal/langjs/path_modeled.go` | 6 and 4 |
| The results that carry no content | `jsIndependentResults` in `scan/internal/langjs/call_effects.go` | 56 |

### PHP

- **Today.** `builtin` (`scan/internal/langphp/calls.go`) says that a called name is the
  builtin when the same file declares no function of that name. `nativeCall`
  (`scan/internal/langphp/sql_facts.go`) is stricter: an unqualified name in a file without a
  namespace or imports, which no scanned file declares. `php_builtins.txt` is PHP's own list.
  For Twig, `twigExtensions` and `twigDeclared` (`scan/internal/langphp/twig_functions.go`) read
  the functions and filters that the project declares, and `symfonyProject.requires` holds the
  `require` section of `composer.json`.
- **Missing.** The arms of `callValues` that credit use no check for another file of the
  namespace or for `use function` ([#809](https://github.com/zazzcode/zazzles/issues/809)).
  `composer.lock` is not read, so there is no locked version.
- **The call site.** One new method on `phpFlow` returns the origin of a called function, with
  the proof `language`. One new method on `twigScope` returns the origin of a Twig function or
  filter, with the proof `manifest`. `callWrite` is the first caller.

Worked example, with `twig/twig` at `v3.31.1` in `composer.lock`:

```twig
<p>{{ items|length }} results for {{ q }}</p>
```

| Step | Result |
| --- | --- |
| The reader meets the filter `length` | `callWrite` in `scan/internal/langphp/twig_write.go` |
| It resolves the name | `twigExtensions` has no filter `length` of the project. `twigDeclared` has no declaration whose name was not read. The lock file of the project that owns the template lists `twig/twig` at `v3.31.1` |
| The origin | `composer`, `twig/twig`, `template_filter`, `length`, version `3.31.1`, proof `manifest`, bound at the entry of the lock file |
| The row | `composer/twig/twig/template_filter/length/writes` |
| The fact | `WritesText`: the place after the filter is the place before it. So `q` stands in HTML text, and its escaping is credited |
| Without proof | No `composer.lock`, a version outside the range, or a filter `length` of the project: no fact. `q` is `unknown` with a gap that names the filter |

First moves:

| Move | From | Names |
| --- | --- | ---: |
| What a Twig function or filter writes | `twigMarkupFunctions` and the arm "always a string or a number" of `callWrite` in `scan/internal/langphp/twig_write.go` | 2 and 10 |
| The builtins that encode and the builtins whose result carries no content | The crediting arms of `callValues` in `scan/internal/langphp/calls.go` | 10 and 27 |
| The builtins whose result carries one argument | `PHPBuiltinContentEffect` in `scan/internal/analysispacks/php_effects.go` | 6 |
| The same names in two more places | `phpPlainCalls` in `scan/internal/langphp/sql_facts.go`, `phpWitnessBuiltin` in `scan/internal/langphp/summary_witness.go` | 9 and 13 |

### Python

- **Today.** `pythonModule.imports` maps a local name to a `pythonImport` with the module and
  the name (`scan/internal/langpy/modules.go`). `qualified` on `pythonFlow`
  (`scan/internal/langpy/values.go`) and on `pythonSet` (`scan/internal/langpy/modules.go`)
  resolve a name through the imports to a qualified name such as `flask.send_from_directory`. A
  function or a variable of the project with that name gives no qualified name.
- **Missing.** A parameter or a local with the name of an import
  ([#768](https://github.com/zazzcode/zazzles/issues/768)); draft
  [#781](https://github.com/zazzcode/zazzles/pull/781) adds that check for one case. A name that
  only an `import *` gives is kept with a doubt (`scan/internal/langpy/star_imports.go`): that
  is no proven origin. The version reader reads one package only.
- **The call site.** One new method on `pythonFlow` returns the origin of a callee. It uses
  `qualified`, the scope check of #781, and a version reader for any package. `pathCall` is the
  first caller.

Worked example, with `flask==3.0.3` in `requirements.txt`:

```python
from flask import Flask, request, send_from_directory
UPLOADS = '/srv/uploads'

@app.get('/f')
def f():
    return send_from_directory(UPLOADS, request.args['n'])
```

| Step | Result |
| --- | --- |
| The reader meets the call | `pathCall` in `scan/internal/langpy/path.go` |
| It resolves the name | `qualified` gives `flask.send_from_directory`. No parameter or local hides the name. The manifest gives `3.0.3` |
| The origin | `pypi`, `flask`, `function`, `flask.send_from_directory`, version `3.0.3`, proof `import`, bound at the import line |
| The row | `pypi/flask/function/flask.send_from_directory/contains` |
| The fact | Slot 0 is the root, slot 1 the operand. `UPLOADS` is a constant of the file, so the reader reads it as settled, and the record gets the guard `framework_root` |
| Without proof | `def send(app): return send_from_directory(app.config['DIR'], …)`: the origin of the call is proven, but the root is not settled, so the path is raw with a gap at the directory |

First moves:

| Move | From | Names |
| --- | --- | ---: |
| The root that a framework enforces, and the one sanitizer | `pathCall` and `verifiedSanitizers` in `scan/internal/langpy/path.go` | 1 and 1 |
| The encoders and the markup wrappers | `frameworkCall` in `scan/internal/langpy/frameworks.go` | 2 and 4 |
| The calls that end the request | `pythonExitCalls` in `scan/internal/langpy/guard_lang.go` | 4 |
| The settled values | `pyConstantPath` in `scan/internal/langpy/path_guards.go` | 7 |

### Java

- **Today.** `source.imports` maps a simple name to an `importBinding` with the full class
  name, and `resolve` returns it (`scan/internal/langjava/source.go`). A `codeBinding`
  (`scan/internal/langjava/code.go`) holds a receiver class, an operation, a contract and a
  kind: `templateBinding` and `scriptBinding`.
- **Missing.** No manifest is read, so an origin has no version. Only one form of each call is
  read ([#802](https://github.com/zazzcode/zazzles/issues/802)).
- **The call site.** One new method on `source` returns the origin of a receiver class from
  `resolve`, with the proof `import` and no version. That is enough for an adding row. A
  crediting row of a package needs a version reader first, and that needs a decision: Maven has
  no lock file.

Worked example:

```java
import com.github.jknack.handlebars.Handlebars;

Template t = new Handlebars().compileInline(request.getParameter("t"));
```

| Step | Result |
| --- | --- |
| The reader meets the call | `recordOperation` in `scan/internal/langjava/invocation.go`, through `templateBinding` |
| It resolves the name | `resolve("Handlebars")` gives `com.github.jknack.handlebars.Handlebars` from the import |
| The origin | `maven`, `com.github.jknack:handlebars`, `method`, `com.github.jknack.handlebars.Handlebars.compileInline`, no version, proof `import` |
| The row | A row of `render`: slot 0 is the template text |
| The fact | The record of the kind `template_injection_candidate`, as today |
| Without proof | A class `Handlebars` of the project, or no import: no origin, and the call is recorded with a gap |

First moves: `templateBinding` in `scan/internal/langjava/template.go` (2 names) and
`scriptBinding` in `scan/internal/langjava/code.go` (2 names) become rows when a second package
needs the same kind. Java has no crediting name today. Its gain is that the first encoder or
converter that the Java reader credits is a row from the start.

## The saved result, the report and the Agent

A record that rests on a declared fact names it. The run says which table it used.

```json
{
  "declared_fact_table": {"version": 1, "sha256": "…64 hex characters…", "rows": 12},
  "uses": [
    {
      "kind": "xss_candidate",
      "declared_facts": [
        {
          "id": "composer/twig/twig/template_filter/length/writes",
          "kind": "writes",
          "origin": {
            "ecosystem": "composer", "package": "twig/twig",
            "namespace": "template_filter", "symbol": "length",
            "version": "3.31.1", "proof": "manifest",
            "bound": {"kind": "dependency_declaration", "text": "…", "span": {"file": "composer.lock"}, "sha256": "…"}
          },
          "at": {"file": "templates/list.html.twig", "start_line": 4, "end_line": 4}
        }
      ]
    }
  ]
}
```

- **Both fields are additive and optional.** The schema version stays
  ([versions](../architecture/saved-results.md#versions)). Both saved readers learn them in the
  same change: `scan/internal/analysis/saved.go` and `saved_wire.go`, and
  `agent/internal/codescan/wire_scan.go`, `wire_native.go` and `wire_report.go`.
- **The readers check structure.** An ID, a kind and a proof are present, the span is valid, and
  the digest has 64 hexadecimal characters. A kind or an ecosystem that a reader does not know
  is kept and read as not judged, as the rule for an open saved string says. Test each check
  with one changed field at a time, as `scan/cli/testdata/prefix-unread/mutations.json` does
  for another field.
- **`scan-run.json` gets no new field.** Request bytes, Finding IDs and Use IDs stay.
- **The members go into** `docs/scan/findings-schema.md` and
  `docs/scan/schema/zazzles.scan.findings.v4.schema.json`.
- **The views.** `scan/internal/report` shows one line for a record that rests on a crediting
  fact: the package, the symbol, what the fact states and the checked range. The line comes
  from the row, so the views need no text of their own.
- **The request.** Nothing is sent. `TestArchitectureBaseline` in
  `scan/cli/architecture_baseline_test.go` must pass with no changed byte.
- **The Agent.** It accepts the fields and shows nothing new. If a later slice lets the Agent
  show a fact, the meaning of the field goes into the installed guidance, with its reference
  file and install test
  ([reaching a target application](../standards/scan-design.md#reaching-a-target-application)).

## The tests

| Test | What it shows | Where |
| --- | --- | --- |
| `TestDeclaredFactsValid` | Every rule of [what a row may not hold](#what-a-row-may-not-hold), and no second row for one key | `scan/internal/analysispacks`, in CI |
| `TestDeclaredFactsCount` | The number of rows for each kind and language group | The same |
| `TestDeclaredFactsDocCurrent` | The page `docs/scan/declared-facts.md` is what the rows generate | The same, as `TestProtectionFormsDocCurrent` does today |
| `TestDeclaredFactsExportCurrent` | `testdata/declared-facts.json` is what the rows generate | The same |
| The conformance test of each reader | For each row that the reader can bind, three generated programs: the name bound, the name defined by the project, the same spelling from another package | One test in each of `langjs`, `langphp`, `langpy`, `langjava`, each reading `factstest` |
| One program for each kind in each reader | The same kind gives the same saved facts in every language | The same tests |
| Off and on | No record is lost. Each record that moves toward Protected is listed | CI for fixtures. By hand for samples ([how to compare](../learnings/detection-generalization/experiment-method.md#compare-with-the-change-off-and-on)) |
| The check against the real library | The content of a crediting row is true for the checked versions | `tools/factcheck/`, see below |

**The conformance table.** `scan/internal/analysispacks/factstest` is a test helper, as
`internal/sensitivefields/fieldstest` is. It holds one generator for each reader and namespace.
A generator takes a row and returns three small projects:

| Program | Expected |
| --- | --- |
| **Bound.** The name is imported from the package of the row, or is the language's own, and the manifest has a version inside the range | The record has the row in `declared_facts` |
| **Project.** The project defines a function, a class or a filter with the same name | No declared fact. The project's code is read |
| **Other.** The same spelling comes from another package, a parameter or a local | No declared fact, and a gap or `unknown` |

Every reader's test asks `factstest` for the rows of its ecosystems and runs the three programs
of each. A new row is tested without a new test. A reader that cannot bind a namespace yet
fails the test for the first row of it, and that is the signal to build the binding first.

**The generated page.** `docs/scan/declared-facts.md` is written by
`go test ./scan/internal/analysispacks -run TestDeclaredFactsDocCurrent -update`. The flag
`-update` exists in that package's tests. The page has one section for each language group and
package. For each row it shows: the symbol and its namespace, the kind and its meaning in one
sentence, the fields of the kind in words ("the result is argument 1, encoded for HTML text"),
whether the row adds or credits, the checked versions, the source, the date and kind of the
check, and the limit. It starts with the digest of the table. It is the page for a person who
knows a library and not Go: they read it, and they correct a row by an issue or a pull request.

**The JSON export.** `scan/internal/analysispacks/testdata/declared-facts.json` holds every row
with the saved words of its fields. `TestDeclaredFactsExportCurrent` fails when it is stale and
rewrites it under `-update`. The checks in PHP, Node and Python read this file, so they never
parse Go.

**The check against the real library.** One small script for each ecosystem under
`tools/factcheck/` reads the export and checks each crediting row of its ecosystem:

| Kind | The property that the script checks |
| --- | --- |
| `carries` | A marker in every other argument never appears in the result |
| `encodes` | No character that can leave the named context is left in the result |
| `independent` | The result has only the characters of its class |
| `writes` | Against the real engine: the HTML parser is in the same state after the output |
| `contains` | An operand that leaves the root is refused |
| `settled` | The value is the same in two calls and takes no argument |
| `stops` | The statement after the call does not run |

- **Language rows run offline,** where the interpreter is on the machine: `php`, `node`,
  `python3`. The script exits with a clear message when the interpreter is missing.
- **Package rows need the package.** Installing it is a download, which needs the owner's word.
  Until a job with pinned versions exists, check by hand against a checkout that has the
  package, and record the result in `Check`. On 2026-12-27 the checkouts with packages were a
  Symfony sample with `vendor/` and a Node project with a pnpm store.
- **The scripts are not part of `go test`.** `TestDeclaredFactsValid` checks that every crediting
  row has a recorded check. The script is how that record is made.

**Mutation checks.** Before the review of a slice, take out each condition below once, see the
named test fail for that reason, and put it back. Record the list in the pull request.

| Condition | Where |
| --- | --- |
| The proof is required | `FactFor` |
| The version is required for a crediting row of a package | `FactFor` |
| The version is inside the range | `FactFor` |
| A definition of the project wins | The origin function of each reader |
| A nearer binding wins | The origin function of each reader |
| The manifest is that of the owning project | The origin function of each reader |
| The arguments map to the slots | The place that applies the fact |

**Generated comparisons.** A test that generates programs or pages hashes each one and asserts
the number of different ones. State that number in the pull request, not the number of runs.

## The slices

Each slice can be built, reviewed and judged alone. Each one needs its own implementation
contract under `.zazz/specifications/scan/`, with the five questions answered and every
language-specific conditional justified
([the contract rule](../standards/spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles)).

| # | Slice | Kinds | Reader | Closes |
| ---: | --- | --- | --- | --- |
| 1 | What a Twig function writes | `writes` | PHP | The open need of [#788](https://github.com/zazzcode/zazzles/pull/788) |
| 2 | The builtins of PHP that credit | `encodes`, `independent`, `carries` | PHP | The class of [#809](https://github.com/zazzcode/zazzles/issues/809) |
| 3 | The trusted names of JavaScript | `encodes`, `independent`, `carries`, `settled` | JavaScript and TypeScript | The class of [#808](https://github.com/zazzcode/zazzles/issues/808) |
| 4 | The roots that a framework enforces | `contains`, `settled`, `stops` | Python, then JavaScript | [#818](https://github.com/zazzcode/zazzles/issues/818), [#821](https://github.com/zazzcode/zazzles/issues/821) |
| 5 | The shared table of path transformations | `carries`, `encodes` | The shared core | The one table in `parse` that decides by spelling |
| Later | Trusted markup, render slots, operations | `trusted_markup`, `render`, `operation` | All | They add records. Each needs its own measurement |

### Slice 1: what a Twig function writes

It starts after [#788](https://github.com/zazzcode/zazzles/pull/788) is merged.

**Scope.**

- The types of [the types](#the-types) that the kind `writes` needs: `DeclaredFact` with
  `Output`, `FactKind` with `FactWrites`, `FactFor`, the digest. No other kind is built.
- `analysis.NameOrigin`, `analysis.DeclaredFactRef`, `analysis.DeclaredFactTable`, and the two
  saved fields.
- In `langphp`: a reader of `composer.lock` that gives the version of a package for the project
  that owns a file; one method on `twigScope` that returns the origin of a Twig function or
  filter; `callWrite` asks `FactFor`.
- The rows: 12 names. Two of `symfony/webpack-encore-bundle` with `WritesBalancedMarkup`. Ten
  with `WritesText`: the filters `date`, `length`, `number_format` and `url_encode`, and the
  functions `path`, `url`, `asset`, `absolute_url`, `csrf_token` and `date`. Each row needs its
  package, its range and its check. This plan has the check of `length`, `csrf_token` and
  `path` for one version.
- `twigMarkupFunctions` and the arm "always a string or a number" of `callWrite` are removed.
- The generated page, the export, `factstest` with the generator for Twig functions and filters,
  and the conformance test of `langphp`.
- The standard `declared-facts.md`, and the
  [changes to the other documents](#proposed-wording-for-standards-and-architecture-documents).

**Out of scope.** `raw`, `e` and `escape` stay in the reader. The 18 names of `callWrite` whose
output is that of their arguments (`upper`, `first`, `join` and the others) stay: they are the
kind `carries`, which slice 2 builds. No other reader changes.

**Files.**

| File | Change |
| --- | --- |
| `scan/internal/analysispacks/declared_facts.go`, `declared_facts_php_twig.go`, `declared_facts_php_symfony.go`, `declared_facts_test.go`, `factstest/`, `testdata/declared-facts.json` | New |
| `scan/internal/analysis/analysis.go`, a new file for the origin, `saved.go`, `saved_wire.go` | The types and the two fields |
| `scan/internal/langphp/twig_write.go`, `symfony_project.go`, a new file for the lock reader | The lookup and the origin |
| `scan/internal/pipeline/pipeline.go` | Attach the table summary, beside the sensitive field summary |
| `scan/internal/report/` | One line in the HTML and text views |
| `agent/internal/codescan/wire_scan.go`, `wire_native.go`, `wire_report.go` | Accept and check the two fields |
| `docs/scan/declared-facts.md`, `docs/scan/README.md`, `docs/scan/findings-schema.md`, `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/symfony-support.md` | The page, its link, the members, which Twig names are rows |
| `.zazz/standards/` and `.zazz/architecture/` | The proposed wording |
| `.zazz/specifications/scan/` and the specification index | The contract of the slice |

**Acceptance criteria.** Each one is a test.

1. A Symfony project whose `composer.lock` lists `twig/twig` at a version inside the range, with
   the page `{{ items|length }}<p>{{ q }}</p>`: the record of `q` has the context `html_text`,
   the protection `encoded`, and one entry in `declared_facts` with the ID of the row, the proof
   `manifest` and the line of the lock file.
2. The same project with a filter `length` that the project declares: no entry in
   `declared_facts`. The result is that of a project filter today.
3. The same project without `composer.lock`: no entry. `q` is `unknown`, and a gap names the
   filter and says that the version is not known.
4. The same project with a version outside the range: no entry. `q` is `unknown`.
5. Two Composer projects in one repository, and only the other one lists the package: no entry.
6. A template that imports macros and calls a function with the name of a row: no entry.
7. A function of the Encore bundle in HTML text keeps the place. In an attribute or a script
   the place is lost.
8. Both saved readers accept a report with the two fields. Each refuses a report in which one
   field of an entry is made invalid, one field at a time.
9. `TestArchitectureBaseline` passes, and no request byte differs from the commit before.
10. `TestDeclaredFactsValid`, `TestDeclaredFactsCount`, `TestDeclaredFactsDocCurrent` and
    `TestDeclaredFactsExportCurrent` pass.
11. Each [mutation check](#the-tests) fails its named test.

**What must not change.**

- The number of records on every fixture and sample. No record is lost.
- No status moves toward Protected, compared with the commit before, except records in the
  accepted list.
- `TestTwigMarkupFunctions`, `TestTwigGeneratedPages` and `TestSymfonyCoverageTwig` keep their
  expectations. A changed expectation is a separate, early review by the owner.
- Request bytes, Finding IDs, Use IDs and `scan-run.json`.
- Every other reader, and every other name in the PHP reader.

**Measurement, before and after.** Offline, with the rows off and on.

| Sample | Count | Expected |
| --- | --- | --- |
| vuln-symfony as it is | Escaped Twig fields that are `encoded` and that are `unknown`; raw fields; records | 0 of 15 `encoded`, 3 raw, 22 records: the head of #788 |
| A copy whose `composer.json` and `composer.lock` list the Encore bundle | The same | 9 of 15 `encoded` |
| A second Symfony application that was not read while the slice was built | The same, and the records that lose a credit because a version is not known | Stated before the run |
| Generated pages against the real Twig | Credits at a wrong place; raw records that changed; the number of different pages | 0 wrong credits, 0 changed raw records |
| Every fixture of `langphp` | Records nearer to Protected than before, one by one | None outside the accepted list |

The comparison with the real Twig of the reviews of #788 was made with scripts outside the
repository. This slice writes its own under `tools/factcheck/`. The sample's lock file has
`twig/twig` at `v3.21.1` and `symfony/twig-bridge` at `v6.4.22`. This plan checked 3.31.1 and
6.4.51. So the rows need a check of the older versions before the sample can show a credit.

**Stop and ask the owner when:**

- a record moves toward Protected and is not in the list;
- an existing test expectation has to change;
- a check needs a package that is not on the computer, because installing it is a download;
- a project without `composer.lock` loses credits on a sample, and the count is not zero;
- the origin needs more than the `packages` list of `composer.lock`, such as `config/bundles.php`;
- a third review finds one more form of the same problem.

### Slices 2 to 5

**Slice 2: the builtins of PHP that credit.**

- *Scope.* One method on `phpFlow` gives the origin with the proof `language`: the call is
  unqualified or starts with `\`, no scanned file declares a function of that name in the
  namespace of the file or in the global namespace, no `use function` binds the name, and the
  name is in `php_builtins.txt`. Every arm of `callValues` that credits uses it. The kinds
  `encodes`, `independent` and `carries` are built. `PHPBuiltinContentEffect`, `phpPlainCalls`
  and `phpWitnessBuiltin` read the lookup.
- *Acceptance.* The three reproductions of [#809](https://github.com/zazzcode/zazzles/issues/809)
  give `raw`. Every other fixture keeps its records. `tools/factcheck/php` passes for each row
  on the local PHP.
- *Must not change.* A call of the real builtin keeps its protection.
- *Measurement.* The records that leave Protected are the repairs. List them. None moves toward
  Protected.
- *Ask the owner when* a row needs a condition on an argument, such as the flags of
  `htmlspecialchars`: the reader keeps that reading, and the row holds what is true of every
  call.

**Slice 3: the trusted names of JavaScript.**

- *Scope.* One method on `moduleSet` gives the origin, and every credit uses it. The six
  packages of `xssLibraryForms` get rows of `encodes`: the protection form keeps its repair
  shape and its example, and the row holds the symbol, the contexts and the check.
  `conversionCallees`, `nativeCall`, `constantPathValue`, `coreModuleReference` and
  `jsIndependentResults` become rows of the group `js`.
- *Acceptance.* Each case of the table in [#808](https://github.com/zazzcode/zazzles/issues/808)
  gives `raw`. `TestProtectionCatalogBijection` still passes, and a new test ties each library
  form to its row.
- *Ask the owner* for decision 7 with a count: how many records leave Protected when a package
  has no locked or exact version. Today only `sanitize-html` has a version rule.

**Slice 4: the roots that a framework enforces.**

- *Scope.* `contains` for `flask.send_from_directory` in `pathCall`, then for
  `response.sendFile` with `root` in `attachImplicitGuards`. Each credits only with a root that
  the reader read as settled. `settled` and `stops` get their first rows.
- *Acceptance.* The same program shape in Python and in JavaScript gives the same saved facts.
  This is the first kind with rows in two languages, and it shows whether the kind is shared.
- *Before the slice,* probe `fastapi.HTTPException` as an expression statement
  ([what the checks found](#what-the-checks-found)).

**Slice 5: the shared table of path transformations.**

- *Scope.* `pathTransformKinds` in `scan/internal/parse/path_claims.go` maps the last member
  name of a callee to a kind, for JavaScript and Python together. The readers give the origin,
  and `parse.TransformKind` takes the kind from the fact.
- *Why last.* It changes shared code that every path record uses.
- *Acceptance.* A method named `join` on a value of the project is no path operation. Every path
  fixture keeps its records.

## The trial

The trial compares the table with no facts and with the general method. Arms N and T are the
measurement of slice 1. Arm M is one paid probe after slice 1.

| Arm | What it does |
| --- | --- |
| **N** | No package names in the Twig reader |
| **T** | The rows of slice 1, bound by the lock file |
| **M** | No rows. For each function or filter, one closed question with its source: does it write only complete elements, only text that the engine escapes or that holds no markup character, or something else |

- **The names of arm M.** The 30 functions and filters of packages that `callWrite` knows: the
  12 of slice 1 and the 18 whose output is that of their arguments. The source of 28 is in the
  `vendor/` folder of a Symfony sample on the computer where this plan was written. The two of
  the Encore bundle need the bundle installed in a copy of the sample.
- **The request count.** 60: each name once, and each name once more with one neutral sentence
  as the control. 56 without the Encore bundle. One attempt each, no retry, a hard stop at the
  count, on `gemini-decision-1`. It needs the owner's word, because it is no judged scan
  ([experiments](../standards/scan-design.md#experiments-and-measurement)).
- **Labels.** Made from the source before any answer is seen. The check of each row is the
  label.
- **The pass rule, fixed before the first request.** M passes with no wrong answer on the 30
  names, and with at least the credits of T on the samples. A difference smaller than that of
  the control is no result.
- **What it decides.** T passes and M fails: go on with the slices. Both pass: the owner
  compares rows against requests for the next kind. T fails: keep the two names in the reader
  and stop.

## Do and do not

**A library name inside a reader function.**

```go
// Do not. The name is a string in the reader, and the spelling decides.
case "function path", "function url", "function asset", "function csrf_token":
	return twigWrite{plain: true}
```

```go
// Do. The reader proves the origin and asks the table.
if origin, ok := t.origin(node); ok {
	if fact, ok := analysispacks.FactFor(origin, analysispacks.FactWrites); ok {
		return t.written(fact, origin, node)
	}
}
return twigWrite{} // not read: the place after it is lost
```

**A row keyed by a bare spelling.**

```go
// Do not. No package: any function named escape would match.
{Ecosystem: analysis.EcosystemJavaScript, Namespace: analysis.NamespaceFunction, Symbol: "escape",
	Kind: FactEncodes, From: []FactSlot{Arg(0)}, Contexts: []string{"html_text"}}

// Do. The package and the export.
{Ecosystem: analysis.EcosystemNPM, Package: "escape-html", Versions: "=1.0.3",
	Namespace: analysis.NamespaceFunction, Symbol: "default",
	Kind: FactEncodes, From: []FactSlot{Arg(0)}, Contexts: []string{"html_text", "html_attribute"},
	Source: "https://github.com/component/escape-html/blob/v1.0.3/index.js",
	Check:  FactCheck{How: CheckSource, Versions: "1.0.3", Date: "2026-12-27"}}
```

**A crediting row without a source and a check.**

```go
// Do not. Nobody can say for which versions this is true, or who looked.
{Ecosystem: analysis.EcosystemComposer, Package: "symfony/webpack-encore-bundle",
	Namespace: analysis.NamespaceTemplateFunction, Symbol: "encore_entry_link_tags",
	Kind: FactWrites, Output: WritesBalancedMarkup}
```

**A row for one sample application.**

```go
// Do not. A helper of one application is project code. It is read, or it stays unknown.
{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "App\\Util\\clean",
	Kind: FactEncodes, From: []FactSlot{Arg(0)}, Contexts: []string{"html_text"}}
```

**A second table beside the lookup.**

```go
// Do not. A map of names in a reader, for a kind that the table has.
var phpEncoders = map[string]bool{"htmlspecialchars": true, "htmlentities": true}
```

**A credit from a spelling.**

```go
// Do not. The text of the callee decides, and no scope is checked.
if strings.HasSuffix(callee, ".cwd") { return true } // a settled root

// Do. A spelling may only deny a credit. This takes an unread call for trusted markup.
if pyTrustedHTMLName(name) { protection = "raw" }
```

## Proposed wording for standards and architecture documents

**Proposed. Not applied by this pull request.** The owner approves this wording with the
proposal. The first slice applies it, in the same pull request that makes the table exist: a
rule that asks for a row is of no use before there is a table.

**One new standard, and one sentence elsewhere.** The rules of declared facts are one topic that
an agent loads for one task: adding or changing a fact about a library. So they get one
standard, `declared-facts.md`. The other standards get one sentence each, with a link. The
alternative, full text in five standards, would repeat the safety rule five times, and the
copies would drift apart.

| Document | When |
| --- | --- |
| The proposal's outcome and the [index](proposals.imdex.md) | With the acceptance |
| Everything below | With slice 1 |
| One sentence in the analysis guide of a family, under `docs/scan/analysis/` | With the slice that moves names of that family |

### New: `.zazz/standards/declared-facts.md`

The standard is written from this plan. Its sections, each with a Desired and a Not desired
example taken from [do and do not](#do-and-do-not):

| Section | Content | Source in this plan |
| --- | --- | --- |
| What a declared fact is | The words, the ten kinds with their one-sentence meanings, adding and crediting | [Glossary](#glossary), [the ten kinds](#the-ten-kinds) |
| When a row is allowed | The general rule comes first. A row follows a gap that a scan showed | [Checklist: add a library](#checklist-add-a-library) |
| What a row holds, and may not hold | The fields, and the seven refusals | [The types](#the-types), [what a row may not hold](#what-a-row-may-not-hold) |
| Binding | By origin, never by spelling. The three proofs. One origin function in each reader | [Binding in each reader](#binding-in-each-reader) |
| The safety rule | Adding rows need an origin. Crediting rows need a proven origin, a locked version in the checked range and a check. Never from a model answer or a file of the scanned project | The proposal's [safety rule](unread-code-facts.md#the-safety-rule) |
| Evidence | The three programs, the check against the library, the count, off and on | [The tests](#the-tests) |

The entry in `.zazz/standards/index.yaml`:

```yaml
  - file: declared-facts.md
    applies_to:
      paths:
        - docs/scan/declared-facts.md
        - tools/factcheck/
      activities:
        - adding or changing a fact about a library, a framework, a package or a builtin, in any language
        - writing reader code that names a library, a framework, a package or a builtin
        - reviewing a change that credits a protection from code that the scanner does not read
    purpose: >-
      Code Scan. Facts about code that is not read: the closed kinds, what a row may hold, binding
      by where a name comes from, the proof that a crediting row needs, and the tests of a row.
```

### `.zazz/standards/general-detection.md`

**Section "Frameworks and libraries: the general rule first".** New paragraph after the two
questions:

```markdown
**A name that Go needs is a declared fact.** When the two answers show that the name of a
library, a framework or a builtin adds precision, the name MUST be a row of the
[declared-fact table](declared-facts.md), bound by where the name comes from. It MUST NOT be a
string in a comparison, a `case` or a map of a reader. Code names a library only where a
reader reads a form of that library, such as an entry or a registration, and the specification
says why a row cannot hold it.
```

**Section "When something is not detected".** Step 3 gets a new last sentence, a new step 4 is
added, and the old step 4 becomes step 5 with "steps 1 to 4":

```markdown
3. **The package a value comes from, with a closed question.** Go traces the value to the
   import and states that as a fact. The model says what the operation does. A package costs
   one row of the kind `operation` in the [declared-fact table](declared-facts.md) and no list
   of its methods.
4. **A declared fact about one symbol.** A row says what one function, class or filter of a
   package or of the language does, in one of the closed kinds. Use it for what a question
   cannot compute, such as which argument is the template, and for what MUST NOT come from a
   model answer: a fact that credits a protection. Such a row needs a proven origin, a checked
   version range and a check against the real library.
5. **Specific code for one framework, library or database.** The specification MUST say why
   steps 1 to 4 do not do it.
```

### `.zazz/standards/design-principles.md`

**Principle 1, "General before specific".** New sentences after "Finding the weakness MUST NOT
depend on that name.":

```markdown
Where a name adds precision, it is a [declared fact](declared-facts.md): a row with its origin.
A name written into a reader function is the form to avoid.
```

**Principle 2, "One rule for every programming language".** New paragraph after the paragraph
that starts "A plain registration entry is data.":

```markdown
A row of the [declared-fact table](declared-facts.md) for one package, or for one language's
own library, is data. Its selection rule, "a row applies only to an origin of its ecosystem",
is justified once, in the contract of the table. The lookup has no branch on a language. A row
MUST NOT bring a behavior of its own: the effect of a kind is defined once for every language.
```

### `.zazz/standards/code-structure.md`

**Section "Shared decisions and readers".** New item in the list of responsibilities:

```markdown
- **Finding where a name comes from.** This is reading. Each Code Scan language package has
  one function that returns the origin of a name at a place, and every consumer in that
  package uses it. The result has one type, `analysis.NameOrigin`, in every language. What the
  named code does is not decided there: it is a row of the
  [declared-fact table](declared-facts.md).
```

**Section "1. Package layout".** New rule in the list:

```markdown
- Declared facts live in `scan/internal/analysispacks`: the row type, the kinds and the lookup
  in `declared_facts.go`, and the rows in `declared_facts_<group>_<family>.go`. The origin of
  a name and the saved reference to a row live in `scan/internal/analysis`. `analysispacks`
  imports no language package and not `parse`. A language package MUST NOT keep a table of
  names of its own for a kind that the table has.
```

### `.zazz/standards/analyzers.md`

**Section "What Protected needs".** New paragraph after the numbered list:

```markdown
A [declared fact](declared-facts.md) that credits a protection counts as a recorded fact in
step 3 only when the record names the row in `declared_facts` with a proven origin. A fact
from a model answer, or from a file of the scanned project, never counts there.
```

**Section "Unknown names are never silent".** New sentence at the end:

```markdown
A package or a symbol without a row is such a name: the record stays, with `unknown` and a gap
that names the callee.
```

**Section "Add a form".** New item in the checklist:

```markdown
- [ ] A new name of a library, a framework or a builtin is a row in
  `analysispacks/declared_facts_*.go`, not a string in the reader. A row that credits has its
  source and its check. Its page `docs/scan/declared-facts.md` is generated.
```

### `.zazz/standards/scan-design.md`

**Section "Facts are true of the lines they cite".** New paragraph after the first one:

```markdown
A **declared fact** states what code does that the scanner did not read. The record cites two
things that the scanner did read: the call, and the line that proves where the name comes
from, which is an import or an entry of a lock file. The statement about the library comes
from a checked row, and the record names that row. Without a proven origin there is no
declared fact, and the record says unknown. This is the one case in which Protected may rest
on code that the scanner could not follow, and only for a row that was checked against the
real library for the version that the project locks ([declared facts](declared-facts.md)).
```

**Section "Saved records are contracts".** No change to the rule. The two new fields are
additive, and both readers learn them in the same change, as the rule says.

### `.zazz/standards/tracing.md`

**Section "How far to trace".** Point 4 becomes:

```markdown
4. **Code that was not read is shown as a limit**, and the result is then never Protected. The
   one exception is a [declared fact](declared-facts.md) that credits: the origin of the name
   is proven at that place, the version is inside the checked range, and the row was checked
   against the real library. A name that only looks like a known function is code that was
   not read.
```

**Section "Following more code only adds records".** New paragraph at the end:

```markdown
A row that credits a protection is a change of the other kind: it moves records toward
Protected. The change that adds it MUST list each such record with the row off and on, and
the owner accepts the list.
```

### `.zazz/standards/testing.md`

**Section "Evidence for readers and shared decisions".** New item in the list:

```markdown
- **Declared facts.** For each row and each reader that can bind it, run three generated
  programs: the name bound to the package, the name defined by the project, and the same
  spelling from another origin. Only the first gets the fact. A row that credits also needs a
  check against the real library, recorded in the row. A generated comparison states how many
  of its cases are different.
```

### `.zazz/standards/spec-hygiene.md`

**Section "Scope and exclusions are explicit".** New paragraph at the end:

```markdown
A contract that adds or changes rows of the [declared-fact table](declared-facts.md) lists
them: the ID, the kind, the scan that showed the gap, why the general steps do not close it,
and for a crediting row the versions and the kind of its check.
```

### `.zazz/architecture/README.md`

**Section "Analyzer terminology".** New row in the table, after "Contract, API model":

```markdown
| Declared fact | A checked statement of a closed kind about a symbol of a package or of the language's own library. It applies only after the reader proved where the name comes from |
```

**Section "Where a rule belongs".** New row in the table, and one sentence under it:

```markdown
| Declared facts | What a symbol of a library or of the language does, as rows of closed kinds | All languages |

The language layer proves where a name comes from. What the named code does is a declared
fact, and its effect is defined once.
```

**Section "Packages", Code Scan.** Two rows change:

```markdown
| `scan/internal/analysis` | The shared records, their validation, saved reports, run manifest, shared code, the origin of a name |
| `scan/internal/analysispacks` | Families, components, contracts, questions, strategies, answer meanings, declared facts |
```

### `.zazz/architecture/saved-results.md` and `decisions.md`

**`saved-results.md`.** New section after "List of sensitive field names":

```markdown
## Declared facts

`declared_fact_table` says which table of declared facts the scan used: its version, its
SHA-256 and the number of rows. `declared_facts` of a record names each row that the record
rests on, with the origin of the name, its proof, the version, the line that proves it and
the place of the call.

- Both fields are optional in the readers. They are not in the request to the decision model.
- Both readers check the structure of an entry. The Agent does not know the table.

The members are in [declared facts](../../docs/scan/findings-schema.md#declared-facts).
```

**`decisions.md`, section "What must not break".** New item:

```markdown
- The scanner writes an entry in `declared_facts` for every row that a record rests on. The
  readers check the structure of an entry. They cannot tell that an entry is missing.
```

### User documents under `docs/scan/`

| Document | Change |
| --- | --- |
| `docs/scan/declared-facts.md` | New, generated. Do not edit it by hand |
| `docs/scan/README.md` | One new item, below |
| `docs/scan/findings-schema.md` and the JSON schema in `docs/scan/schema/` | A section "Declared facts" with the members of the two fields |
| `docs/scan/detection-capabilities/twig.md` | Which functions and filters are rows, and what happens without a lock file |
| `docs/scan/interpreting-results.md` | One sentence: a record can rest on a declared fact, and the report names it |

```markdown
- [Declared facts](declared-facts.md) lists what Code Scan knows about functions, classes and
  filters that it does not read, of libraries and of the languages themselves: the package,
  the symbol, what the fact says, the checked versions and the source.
```

### `AGENTS.md`

One new row in the table "Load context by task", after the row about supporting a framework:

```markdown
| Add or change a fact about a library, a framework or a builtin, in any language | [Declared facts](.zazz/standards/declared-facts.md), after [the general rule first](.zazz/standards/general-detection.md#frameworks-and-libraries-the-general-rule-first) |
```

## The later step: a project file

**Not proposed now.** It is built only if the owner allows a file of the scanned project
(decision 5 of the proposal). The trigger is a real need: a project uses a package that has no
row, and the owner wants the project to state it.

- **The file.** `.zazzles/policies/declared-facts.yaml`, in the family of
  `.zazzles/policies/sensitive-data-fields.yaml`.
- **Only adding kinds:** `operation`, `render`, `trusted_markup`. A row of any other kind makes
  the file unusable, with a fixed text. A file in a scanned project never credits a protection,
  because the project is not trusted.
- **The fields map one to one.**

```yaml
version: 1
facts:
  - ecosystem: composer
    package: acme/render-kit
    namespace: method
    symbol: 'Acme\RenderKit\Page::show'
    kind: render
    template: {position: 0, name: view}
    template_is: name
    data: {position: 1, name: data}
```

| Go field | YAML key | Note |
| --- | --- | --- |
| `Ecosystem`, `Package`, `Namespace`, `Symbol` | `ecosystem`, `package`, `namespace`, `symbol` | The saved words |
| `Kind` | `kind` | One of the three adding kinds |
| `Family`, `Operand` | `family`, `operand` | For `operation`. No `contract`: a project names no contract |
| `Template`, `TemplateIs`, `Data` | `template`, `template_is`, `data` | For `render` |
| `Engine` | `engine` | For `trusted_markup` |
| A `FactSlot` | `{position: 0, name: view}`, `{position: 1, option: root}`, `{keywords: true}` | |
| `Versions`, `Source`, `Check` | none | Only crediting rows have them |

- **What it costs then.** A loader with strict decoding into typed Go structs: an unknown field
  and an unknown kind are refused. A schema test that does for the file what the compiler does
  for the Go rows. A summary in the saved report with the path, the digest and the problem, as
  `sensitive_fields` has. Tests that both saved readers accept it.
- **The guardrails.** One document in a file. No anchors, aliases, merge keys or tags. A version
  or a date is a quoted string, because an unquoted `1.10` is a number. No key that YAML 1.1
  reads as a boolean: `on`, `off`, `yes`, `no`, `y`, `n`. The file is read inside the project
  only, as a plain file of at most 64 KiB, with no symbolic link in its path.
  `internal/sensitivefields/read.go` does all of this today for its file.
- **A bad file never stops a scan.** The scan goes on without the file, and the report says why
  with a fixed text. No message holds a part of the file.
- **A row of the project never overrides a shipped row.** Two rows for one key: the shipped row
  counts, and the report says so.

## Names that do not exist yet

**Proposed in this plan.** None of these is in the code at `914c77471`. Each name was searched
for in `scan/`, `internal/` and `agent/`, and none collides with a name that exists.

| Kind of name | Names |
| --- | --- |
| Types in `analysispacks` | `DeclaredFact`, `FactKind`, `WritesOutput`, `ValueClass`, `TemplateForm`, `FactSlot`, `CheckHow`, `FactCheck` |
| Constants in `analysispacks` | `FactOperation` to `FactStops`, `WritesText`, `WritesBalancedMarkup`, `ClassNumber` to `ClassRandom`, `TemplateName`, `TemplateText`, `CheckRun`, `CheckSource` |
| Functions in `analysispacks` | `FactFor`, `DeclaredFacts`, `DeclaredFactsDigest`, `Arg`, `ArgNamed`, `OptionOf`, `Keywords`, `Receiver`, the methods `ID` and `Credits` |
| Variables in `analysispacks` | `declaredFactFiles`, `factsPHPTwig`, `factsPHPSymfony`, `factsPHPBuiltins`, `factsJSTemplates`, `factsJSExpress`, `factsJSBuiltins` |
| Types and constants in `analysis` | `NameOrigin`, `DeclaredFactRef`, `DeclaredFactTable`, the constants `Ecosystem…`, `Namespace…` and `Proof…`, the fields `DeclaredFacts` and `DeclaredFactTable` |
| Saved fields | `declared_facts`, `declared_fact_table` |
| Files | `declared_facts.go`, `declared_facts_<group>_<family>.go`, `declared_facts_test.go`, `factstest/`, `testdata/declared-facts.json`, `tools/factcheck/`, `docs/scan/declared-facts.md`, `.zazz/standards/declared-facts.md` |
| Tests | `TestDeclaredFactsValid`, `TestDeclaredFactsCount`, `TestDeclaredFactsDocCurrent`, `TestDeclaredFactsExportCurrent` |
| Methods in the readers | The origin function of each reader, and `written` on `twigScope` in the "do" example. They have no fixed name yet |
| A project file | `.zazzles/policies/declared-facts.yaml` |

**On the draft branches, not on `stage`.** `scan/internal/langphp/twig_write.go` with
`twigMarkupFunctions` and `callWrite`, and `scan/internal/parse/html_placement.go` with
`parse.HTMLPlacement`, come from the drafts
[#786](https://github.com/zazzcode/zazzles/pull/786) and
[#788](https://github.com/zazzcode/zazzles/pull/788). `TestTwigMarkupFunctions` and
`TestTwigGeneratedPages` come from #788 too.

**Not confirmed in the code.**

- The check of draft [#781](https://github.com/zazzcode/zazzles/pull/781) for a name that a
  parameter or a local hides. Its branch was not read. The first version of the proposal called
  it `nameAt`; that name is not in the code at `914c77471`.
- Which name `sourceModule.imports` holds for `const x = require('pkg')`. The worked example
  says "the default export"; `verifiedOutputProtection` accepts the names `default` and `*`.
- The parameter names of `flask.send_from_directory`, `flask.render_template_string` and
  `django.views.static.serve`, and the Maven name `com.github.jknack:handlebars`. They are from
  memory, and their rows are marked "not checked".
- The line counts of the moves are those of the inventory at `f726a044b`. The numbers 2 and 10
  for `twig_write.go` were counted again at `914c77471`.
