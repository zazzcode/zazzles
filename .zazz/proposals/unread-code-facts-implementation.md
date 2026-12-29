# Declared facts: implementation plan

**Design reference of a proposal · 2026-12-27, fourth version, after two independent
reviews · status updated 2026-12-28 · Code Scan.** This page belongs to the proposal
[Declared facts](unread-code-facts.md). It has no length target
([Markdown structure](../standards/markdown-structure.md#proposals-specifications-and-implementation-plans)).

## Status on 2026-12-28

**The initiative governs now.** Build from its
[implementation plan](../specifications/initiatives/scan-declared-facts/implementation-plan.md)
and its [contracts](../specifications/initiatives/scan-declared-facts/index.md#specifications),
not from this page. Where they differ from it, they hold. The plan is
[centralize first, tighten second](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-approach-centralize-first-tighten-second).
The plan and the contracts are in review and not yet approved. The first slice, the command
calls of Python, is built and in review.

**The goals,** with their measures in [the proposal](unread-code-facts.md#goals): the names stand in one Go
data structure, one rows file for each language, and no longer in the readers' code; a protection
is credited only with a proven origin and a checked row, which the owner allowed on 2026-12-28
([the rule on crediting](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-rule-on-crediting)); the findings hold or improve on the
samples; and the general rule comes first, with the table as the last layer.

| Part of this page | State |
| --- | --- |
| [The types](#the-types), [the ten kinds](#the-ten-kinds), [the lookup](#from-a-name-to-its-row), [the binding in each reader](#binding-in-each-reader), [the tests](#the-tests) | **Design reference** for track 2. The first slice built [a simpler type](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-row-and-the-table): a table for each category, with no kinds, proofs or versions yet |
| [The proposed wording](#proposed-wording-for-standards-and-architecture-documents) | **Design reference,** as amended by [the plan](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-standards) and by contract 02 of the first plan, which is not in the tree and can be read in git at `75f739b9a` as `.zazz/specifications/initiatives/scan-declared-facts/02-standard-and-known-exceptions.md` |
| [The slices](#the-slices), their order, their files and the size of the first one | **Superseded** by [the two tracks of the plan](../specifications/initiatives/scan-declared-facts/implementation-plan.md#the-approach-centralize-first-tighten-second). The seven Twig rows and `composer.lock` are [deferred](../specifications/initiatives/scan-declared-facts/implementation-plan.md#deferred). The command calls of Python come first |
| Rows files by package family | **Superseded** by the owner's decision of 2026-12-28: one rows file for each language. [Files and names](#files-and-names) is corrected |
| The move of this page into `initiatives/declared-facts/` | **Superseded.** The directory is `initiatives/scan-declared-facts/`, and this page stays here |
| #788, #856 and #781 as open drafts | **Done.** All three are merged |

**What was checked on 2026-12-27, and where.** Existing packages, types, functions and paths were checked on
`stage` at `3fe716b27`. [#786](https://github.com/zazzcode/zazzles/pull/786)
(`parse.HTMLPlacement`) and [#779](https://github.com/zazzcode/zazzles/pull/779) are merged
there. Two drafts are not on `stage`:

- **[#788](https://github.com/zazzcode/zazzles/pull/788), the Twig reader.** `twig_write.go`,
  `twig_layout.go`, `twig_template.go`, `twig_known_test.go` and `twig_generated_test.go` in
  `scan/internal/langphp`, and the names `twigDeclared`, `twigRender` and
  `symfonyProject.requires` that the draft adds to other files, were checked on the branch
  `fix-785-php-emitted-twig-markup` at `31f505985`. The plan writes "draft #788" at each of
  them.
- **[#856](https://github.com/zazzcode/zazzles/pull/856), the fixtures of #788.** It is stacked
  on #788, and the owner approved its test change. #788 alone fails eight cases of
  `TestSymfonyCoverageTwig` and `TestArchitectureBaseline`. #856 changes those eight
  expectations of two Symfony fixtures to `unknown` in the context `unknown`, because a raw
  field stands before each of them. It was read on the branch `fix-785-twig-strict-fixtures`
  at `f4b347c5c`.

**Slice 1 was to start only when #788 and #856 were both merged. They are, since 2026-12-28.** If #788 changed in its review in the
meantime, read the functions that this plan cites again before the contract of the slice is
written: `callWrite`, `twigMarkupFunctions`, `twigCombined`, `twigLayout.output`, `twigRender`,
`settle`, `twigDeclared` and `symfonyProject.requires`. Every name that this plan **proposes**
is in [names that do not exist yet](#names-that-do-not-exist-yet). Check a name against the
code before you rely on it.

## Contents

- [Status on 2026-12-28](#status-on-2026-12-28)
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
- [From a name to its row](#from-a-name-to-its-row)
  - [What the reader hands in](#what-the-reader-hands-in)
  - [What the lookup does](#what-the-lookup-does)
  - [What each reader has today](#what-each-reader-has-today)
- [Binding in each reader](#binding-in-each-reader)
  - [JavaScript and TypeScript](#javascript-and-typescript)
  - [PHP](#php)
  - [Python](#python)
  - [Java](#java)
- [Moving a name out of a reader](#moving-a-name-out-of-a-reader)
  - [The PHP lists, name by name](#the-php-lists-name-by-name)
- [The saved result, the report and the Agent](#the-saved-result-the-report-and-the-agent)
- [The tests](#the-tests)
- [The slices](#the-slices)
  - [Slice 1: the table, the lookup and the lock-file proof](#slice-1-the-table-the-lookup-and-the-lock-file-proof)
  - [Slice 2: the Twig names leave the reader](#slice-2-the-twig-names-leave-the-reader)
  - [Slice 3: the two Encore rows](#slice-3-the-two-encore-rows)
  - [Slices 4 to 7](#slices-4-to-7)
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
| 8 | [Testing](../standards/testing.md): protect existing tests during a repair | An existing test, fixture or expectation changes only in its own draft, after the owner approved the scope. Slice 3 needs this. #856 is such a draft |
| 9 | [Architecture](../architecture/README.md): language adapters and the shared core; where a rule belongs; packages | The import directions and the owner of each package |
| 10 | [Saved results](../architecture/saved-results.md): versions; the two readers; list of sensitive field names | The model for the two new saved fields |
| 11 | [What we tried and dropped](../learnings/tried-and-dropped.md) | Lists of forms, word lists and proofs of a result failed. Do not repeat them |
| 12 | [Package origin](../learnings/detection-generalization/database-package-operations.md) | One table line for a package worked. A list of its forms found 0 of 30 |
| 13 | [Protection catalog](../specifications/scan/remediation-evidence/03a-protection-catalog.md), `scan/internal/analysispacks/protection_forms.go` and `protection_forms_test.go` | The form to follow: typed rows, a digest, a generated page, a test in both directions |
| 14 | `internal/sensitivefields/load.go` and `fieldstest/` | The form to follow for one shared test table, and for the later project file |
| 15 | The [inventory](../evaluation/unread-code-facts-inventory.md) | Every counted place with its file |

The issues and pull requests of 2026-12-27, and what each teaches:

| Issue or pull request | What it teaches |
| --- | --- |
| [#849](https://github.com/zazzcode/zazzles/issues/849), [#850](https://github.com/zazzcode/zazzles/pull/850) | The owner's request and this proposal |
| [#786](https://github.com/zazzcode/zazzles/pull/786), merged | `parse.HTMLPlacement`: escaping is credited only where every tag before a field was read. The kind `writes` feeds it |
| [#788](https://github.com/zazzcode/zazzles/pull/788) and [#856](https://github.com/zazzcode/zazzles/pull/856), drafts | The Twig reader that follows what a page writes, the two Encore names, and the approved change of eight expectations. A fact was a little wrong ("one element"), and a name counted only after the package was proven. Its three review passes are the history of slices 1 to 3 |
| [#779](https://github.com/zazzcode/zazzles/pull/779), merged | The rule "keep and add": the values that are read go on, and what is not read becomes `unknown` with a gap |
| [#781](https://github.com/zazzcode/zazzles/pull/781), a draft, and [#768](https://github.com/zazzcode/zazzles/issues/768) | A name spelled like the Flask application counted as that application. A root counts only when the files decide it |
| [#864](https://github.com/zazzcode/zazzles/issues/864) | A PHP value with a declared scalar type can never be a `Twig\Markup` object. It is reading of the project's code, not a row. With the Encore rows it is expected to bring the sample vuln-symfony back to about 9 of 15 credited fields |
| [#818](https://github.com/zazzcode/zazzles/issues/818), [#821](https://github.com/zazzcode/zazzles/issues/821) | Which directories are settled, and a prefix check whose base comes from the request. Neither is repaired by a row |
| [#808](https://github.com/zazzcode/zazzles/issues/808), [#809](https://github.com/zazzcode/zazzles/issues/809) | A trusted name that a local, a parameter or a project function hides. Slice 4 can close #809. Slice 5 does a part of #808 |
| [#804](https://github.com/zazzcode/zazzles/issues/804), [#819](https://github.com/zazzcode/zazzles/issues/819), [#300](https://github.com/zazzcode/zazzles/issues/300) | A value from unread code can pass escaping. The general rule comes first, and `trusted_markup` only adds a name |
| [#766](https://github.com/zazzcode/zazzles/issues/766), [#798](https://github.com/zazzcode/zazzles/issues/798) to [#802](https://github.com/zazzcode/zazzles/issues/802), [#829](https://github.com/zazzcode/zazzles/issues/829) | Which argument is the template and which the data. The kind `render` and the slot |
| [#329](https://github.com/zazzcode/zazzles/issues/329) | One question for each unread callee in place of word lists. It can use the kind `operation` |

## Glossary

| Word | Meaning |
| --- | --- |
| **Unread code** | Code that a call runs and that the scanner did not read: a package, a framework, a builtin of the language |
| **Fact** | Something the scanner states about the code. A fact that the scanner reads is literally true of the lines it cites |
| **Declared fact** | A fact about unread code that a row of the table states. It applies only together with a proof of where the name comes from |
| **Row** | One declared fact: one symbol of one package, one kind |
| **Kind** | One of the ten closed meanings of a row. A kind means the same in every language |
| **Language group** | `js`, `php`, `python` or `java`. JavaScript and TypeScript are one group |
| **Package** | The name as the manifest and the lock file write it: `PyYAML`, `twig/twig`, `escape-html` |
| **Module** | The name as an import names it: `yaml`, `escape-html`. It is not always the package |
| **Reference** | What a reader hands to the lookup for a name at a place: the group, the namespace, the module, the symbol and the proof. The type is `analysis.NameRef`. It holds no package |
| **Origin** | What the lookup returns with a row, and what is saved: the reference completed with the package, its version and the lines that prove both. The type is `analysis.NameOrigin` |
| **Binding** | The step in which a reader proves where a name at a place comes from |
| **Origin function** | The one function of a reader that does the binding and fills the reference. Every place of that reader that uses a declared fact calls it |
| **Proof** | `language`, `import` or `locked`: what the reader has for where the name comes from |
| **Owning project** | The project whose manifest and lock file hold for a file: the nearest one above it |
| **Slot** | One argument of a call, named in a neutral way: its position, its parameter name, or a key of an option object |
| **Adding row** | A row that can only add a record, a dependency or a `raw`: the kinds `operation`, `render`, `trusted_markup` |
| **Known exception** | A place in a reader or in shared code that credits today from a name of unread code and is no declared fact. It is not checked. The standard lists every such place, and nothing is added to the list |
| **Crediting row** | A row that can remove a dependency, a gap or an uncertainty, so that a record can move toward Protected: the other seven kinds |
| **Settled** | A value that is decided before a request arrives |
| **Credit** | An effect that moves a record toward Protected |
| **Gap** | A fact that the scanner could not establish, saved on the record with its place |
| **Occurrence** | One name at one place of the inventory. A name at two places is two occurrences |

## Rules for the builder

These are the lessons of 2026-12-27, the rules that keep the balance between general code and
library-specific facts, and what the independent review of the second version added. Each
lesson cost at least one review pass.

1. **Bind by origin, never by spelling.** A name gets a fact only when the reader proved where
   it comes from at that place. A parameter named `app`, a project function named
   `htmlspecialchars` and a destructured `escape` each got the credit of the real one.
2. **Credit only what was read.** Accept the binding forms that the reader reads. Every other
   form gives no proof. Do not write a list of the ways in which a name can be hidden.
3. **Keep what `stage` records, and add the uncertainty.** A change keeps every record. Where
   something is not read, the record gets `unknown` and a gap. It does not disappear.
4. **One reading and one lookup.** Each reader has one function that fills the reference, and
   every consumer in that reader uses it. A new name that credits is a row, and so is a new
   name of a kind that the table has. A place in a reader that credits today stays as a known
   exception: the standard lists every such place, and says whether a slice moves it or it
   stays for good.
5. **No table moves as a whole.** A name table of today does not always mean what a kind means.
   Classify each name again against the meaning of the kind, and check it against the library
   or the language. A name that does not fit stays where it is, with the reason in the
   contract ([moving a name](#moving-a-name-out-of-a-reader)).
6. **The reader never names a package.** It hands in the name and its proof. The lookup finds
   the row and asks the reader about the row's package. A reader that looks into the table to
   build its question binds by spelling again.
7. **Never change an existing test, fixture or expectation inside a slice.** When a slice needs
   that, it stops, and the change gets its own draft with the test change alert
   ([protect existing tests](../standards/testing.md#protect-existing-tests-during-a-repair)).
   Slice 1 has one edit of this kind that the owner approves before it starts: two lines in
   `TestArchitectureBaseline`, with no changed expectation.
8. **When a third review finds one more form, change the approach.** Do not repair the form
   ([stop rule](../standards/design-principles.md#4-nothing-fragile)).
9. **A generated comparison counts its different cases.** A generator of this session repeated
   its random numbers, and its "10,000 pages" were a few hundred. Hash each generated case, and
   report and assert the number of different ones.
10. **Remove each condition once.** For each condition of the lookup and of an origin function,
    take it out, see that a named test fails for that reason, and put it back
    ([proof of coverage](../standards/testing.md#evidence-for-readers-and-shared-decisions)).
11. **A crediting row moves records toward Protected.** List each such record with the row off
    and on, and let the owner accept the list before the merge.
12. **A check against the library can change the row.** Many examples of this plan changed when
    the source was read or the function was run: see
    [what the checks found](#what-the-checks-found).
13. **No name of a sample in a row, a fixture or a test.** A measurement may name a sample
    ([general patterns](../standards/general-detection.md#general-patterns-not-sample-fixes)).
14. **A row holds data, never logic.** No pattern, no condition, no special case. The general
    code makes every decision, and a row only supplies a fact. When no kind can express what a
    library does, stop: that is a question for a new kind, and the owner decides it once for
    every language ([checklist](#checklist-add-a-kind)).
15. **The general rule comes first.** Add a row only where the general rule cannot do the job
    without a name. SQL is found from the statement text and needs no row for a driver.

## The types

The sketches below show the design. They compile in a scratch module outside the repository,
with the function bodies left out. A slice builds only the part that its rows use
([anti-slop rules](../standards/code-structure.md#4-anti-slop-rules)).

**In `scan/internal/analysis`:** what a reader hands in, the origin and the saved references.
They are here because the origin is saved with the record, and because `analysispacks` imports
`analysis`, not the other way.

```go
package analysis

// Language groups. Each reader and each row file belongs to one.
const (
	GroupJS     = "js" // JavaScript and TypeScript
	GroupPHP    = "php"
	GroupPython = "python"
	GroupJava   = "java"
)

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

// Proofs: what a reader has for where a name at a place comes from.
const (
	ProofLanguage = "language" // no declaration of the project and no import can be meant here
	ProofImport   = "import"   // a resolved import binds the name to a module outside the project, and nothing binds it again
	ProofLocked   = "locked"   // the language has no import for this name: the owning project must lock or require the package
)

// LockedPackage is what the owning project says about one package.
type LockedPackage struct {
	// Version is the locked version, or a requirement that is one exact
	// version. It is "" when the manifest has only a range.
	Version string
	// At is the entry of the lock file or of the manifest.
	At Evidence
}

// NameRef is what a reader hands to the lookup for a name at a place. It holds
// only what the reader has: no package and no version. It is not saved.
type NameRef struct {
	Group     string // Group…
	Namespace string // Namespace…
	// Module is the module that an import names, in the form of the group:
	// "escape-html", "yaml". It is "" where the import names the symbol itself
	// (PHP, Java) and for a name without an import.
	Module string
	// Symbol is the name inside the module, or the full name.
	Symbol string
	Proof  string // Proof…
	// Bound is the import that binds the name. Only ProofImport has one.
	Bound *Evidence
	// Package answers for the project that owns the file: does it lock or
	// require this package, and at which version? It is nil when the reader
	// reads no manifest of that ecosystem.
	Package func(ecosystem, name string) (LockedPackage, bool)
}

// PackageAt is a package of the owning project with the line that names it.
type PackageAt struct {
	Package string   `json:"package"`
	Version string   `json:"version,omitempty"`
	At      Evidence `json:"at"`
}

// NameOrigin says where a name at a place comes from. The lookup makes it
// from a NameRef and a row. It is saved.
type NameOrigin struct {
	Ecosystem string `json:"ecosystem"`
	Package   string `json:"package,omitempty"`
	Module    string `json:"module,omitempty"`
	Namespace string `json:"namespace"`
	Symbol    string `json:"symbol,omitempty"`
	// Version is the locked or exact version of the package, or "".
	Version string `json:"version,omitempty"`
	Proof   string `json:"proof"`
	// Bound is the import that binds the name.
	Bound *Evidence `json:"bound,omitempty"`
	// Locked is the entry of the lock file or the manifest that names the package.
	Locked *Evidence `json:"locked,omitempty"`
	// Also has the other packages that the row rests on.
	Also []PackageAt `json:"also,omitempty"`
}

// DeclaredFactRef names one row that the reader used while it worked out what
// a record says.
type DeclaredFactRef struct {
	ID     string     `json:"id"`   // DeclaredFact.ID()
	Kind   string     `json:"kind"` // the saved word of the kind
	Origin NameOrigin `json:"origin"`
	At     Span       `json:"at"` // the call or the name that the fact was applied to
}

// DeclaredFactTable says which table a scan used, and how often a row was
// there for a name and did not bind.
type DeclaredFactTable struct {
	Version int    `json:"version"`
	SHA256  string `json:"sha256"`
	Rows    int    `json:"rows"`
	// Misses counts the lookups that found a row for the name and gave no
	// fact, by the saved word of the reason. A lookup without a row is not
	// counted.
	Misses map[string]int `json:"misses,omitempty"`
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
	// WritesText: the call always returns a string or a number, never a markup
	// object. The reader keeps the place only where the engine escapes the
	// output with the html strategy.
	WritesText WritesOutput = iota + 1
	// WritesBalancedMarkup: the call returns zero or more complete elements,
	// and the engine writes them as they are. The reader keeps the place only
	// in HTML text.
	WritesBalancedMarkup
)

// ResultClass is all that a result of the kind independent can hold.
type ResultClass uint8

const (
	ClassNumber ResultClass = iota + 1
	ClassBoolean
	ClassDigest // the text of a hash: letters, digits and + / = $ . , -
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

func Arg(position int) FactSlot { return FactSlot{set: true, position: position} }
func ArgNamed(position int, name string) FactSlot {
	return FactSlot{set: true, position: position, name: name}
}
func OptionOf(position int, key string) FactSlot {
	return FactSlot{set: true, position: position, option: key}
}
func Keywords() FactSlot { return FactSlot{set: true, position: -1, keywords: true} }
func Receiver() FactSlot { return FactSlot{set: true, position: -1, receiver: true} }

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

// FactPackage is another package whose code a fact rests on.
type FactPackage struct {
	Package  string // as the manifest writes it
	Versions string // the checked range
	// IfLocked says that the fact rests on this package only in a project
	// that has it. Without it, a project that does not lock the package gets
	// no fact.
	IfLocked bool
}

// DeclaredFact is one row.
type DeclaredFact struct {
	Ecosystem string        // analysis.Ecosystem…
	Package   string        // as the manifest and the lock file write it; "" for the language itself
	Versions  string        // the checked range: ">=3.21.1 <3.31.2"
	Also      []FactPackage // other packages whose code the fact rests on
	Namespace string        // analysis.Namespace…
	Module    string        // as an import names it; "" where the import names the symbol itself
	Symbol    string        // the name inside the module, or the full name; "" for NamespacePackage
	Kind      FactKind

	// The fields of the kind. A row sets only those of its kind.
	Family     string       // FactOperation: the candidate kind, such as "nosql_query_candidate"
	Contract   string       // FactOperation: an operation contract ID, as a constant
	Operand    FactSlot     // FactOperation, FactContains
	Template   FactSlot     // FactRender
	TemplateIs TemplateForm // FactRender
	Data       FactSlot     // FactRender
	Engine     string       // FactTrustedMarkup: "twig", "handlebars", "jinja"
	From       []FactSlot   // FactCarries, FactEncodes, FactIndependent: the arguments that the fact is about
	Contexts   []string     // FactEncodes: XSS output contexts or operand slots
	Class      ResultClass  // FactIndependent
	Output     WritesOutput // FactWrites
	Root       FactSlot     // FactContains

	// Free has the arguments that the check showed cannot change the fact. A
	// fact of a kind that is about arguments (carries, encodes, independent,
	// contains) applies only to a call whose every argument is in a field of
	// the kind or in Free.
	Free []FactSlot

	Source string    // a public address of the tagged source or the manual
	Check  FactCheck // required for a crediting row
	Limit  string    // one sentence: what the fact does not say. Shown on the generated page
}

// ID is ecosystem/package/namespace/module/symbol/kind, without the empty parts. Nobody types it.
func (f DeclaredFact) ID() string

// FactMiss says why the lookup gave no fact. The reader writes it into the gap.
type FactMiss uint8

const (
	MissNone         FactMiss = iota // there is a fact
	MissNoRow                        // no row for this name and kind
	MissNoProof                      // the reference has no proof, or one that the row does not accept
	MissNotLocked                    // a row exists, and the owning project does not lock or require its package
	MissNoVersion                    // the package has no locked or exact version, or no manifest was read
	MissOutsideRange                 // a version is outside the checked range
	MissAmbiguous                    // two packages of the owning project have a row for this name
)

// String gives the saved word of the reason: "no_row", "no_proof",
// "not_locked", "no_version", "outside_range", "ambiguous".
func (m FactMiss) String() string

// FactFor finds the row of one kind for a name. The reference holds no
// package: the lookup finds the rows by group, namespace, module and symbol,
// and asks ref.Package about the package of each. It returns the row and the
// origin, or the reason why there is no fact.
func FactFor(ref analysis.NameRef, kind FactKind) (DeclaredFact, analysis.NameOrigin, FactMiss)

// DeclaredFacts returns every row, sorted by ID, as a deep copy.
func DeclaredFacts() []DeclaredFact

// DeclaredFactsDigest is the lowercase hex SHA-256 of the canonical JSON of DeclaredFacts().
func DeclaredFactsDigest() string
```

Points that the sketch decides:

- **The kinds, outputs and classes are numbered types.** A misspelled constant, a misspelled
  field and a value of the wrong type do not build. A number written by hand builds, so
  `TestDeclaredFactsValid` refuses a value outside the constants.
- **Group, ecosystem, namespace and proof are strings,** because they are saved or compared with
  saved words. A literal that is not one of the constants builds, and the same test refuses it.
- **The reference and the origin are two types.** `NameRef` is what the reader has before a row
  is found. `NameOrigin` is what is true after it: the package and the version come from the
  row and from the project's lock file. The second version had one type for both, and its
  reader would have needed the row to fill it.
- **`FactFor` has no branch on a language.** It compares the group, the namespace, the module
  and the symbol, then the proof, then the packages and the versions. That is all. The steps
  are in [what the lookup does](#what-the-lookup-does).
- **The lookup returns the reason for nothing, and a miss is never silent.** A reader does not
  guess why a fact is missing. When a row exists for the name and does not bind, the reason is
  shown in three places: in the gap of the record, where the miss costs a credit; in `misses`
  of `declared_fact_table`, as a count for each reason in every run; and as one line for each
  miss in the output of [the trial](#the-trial).
- **The version range has one syntax for every ecosystem:** `>=A <B`, or `=A`, with versions of
  up to three numbers. A leading `v` is dropped, as `composer.lock` writes `v3.21.1`. A version
  with another form, such as `4.3.1.RELEASE` or `2.0.0-beta1`, is outside every range, so there
  is no fact.
- **An adding kind needs a proof and no version.**
- **The arguments of a row about arguments are closed.** A row of `carries`, `encodes`,
  `independent` or `contains` names the arguments that its check covered: in the fields of its
  kind, and in `Free` for those that cannot change the fact. A call with any other argument
  gets no fact. This is where an argument count lives: the type has no minimum and no maximum.
  A row of `writes`, `settled` or `stops` states something that its check showed for every
  call.
- **`Contexts` uses the words that exist:** `XSSOutputContexts()` in
  `scan/internal/analysispacks/protection_forms.go` and the operand slots of `analysis`, such as
  `analysis.PathSlotFile`.

## Files and names

Everything is in `scan/internal/analysispacks`. No package is new except one test helper.

| File | Content |
| --- | --- |
| `declared_facts.go` | Shared by all languages: the kinds, the row type, `FactFor`, `DeclaredFacts`, the digest, the validation, and the list of row files |
| `declared_facts_<group>.go` | All rows of one language group |
| `declared_facts_test.go` | `TestDeclaredFactsValid`, `TestDeclaredFactsCount`, `TestDeclaredFactsDocCurrent`, `TestDeclaredFactsExportCurrent` |
| `factstest/` | The generators of the three programs for each row, which every reader's test uses |
| `testdata/declared-facts.json` | The JSON export, written by the test under `-update` |

**One rows file for each language group** (owner, 2026-12-28). JavaScript and TypeScript are one
group, because they use the same npm packages. Nothing in a row is shared across languages except
the vocabulary: a row of `flask` is never read by the PHP reader. This supersedes a second level
of files by package family ([the proposal](unread-code-facts.md#the-files-their-size-and-the-lookup)).

| Group | Ecosystems of its rows | File |
| --- | --- | --- |
| `js` | `javascript`, `npm` | `declared_facts_javascript.go` |
| `php` | `php`, `composer` | `declared_facts_php.go` |
| `python` | `python`, `pypi` | `declared_facts_python.go` |
| `java` | `java`, `maven` | `declared_facts_java.go` |

A file is made with the first row of its language. Its rows stand by package, with the language's
own library first.

**The package name inside the row is the truth.** A package
whose name has a slash or a scope, such as `symfony/twig-bridge` or `@scope/name`, is written in
the row exactly as its manifest writes it. Each file declares one variable, and
`declared_facts.go` lists the files once:

```go
// in declared_facts_php.go
var factsPHP = []DeclaredFact{ /* rows */ }

// in declared_facts.go: one line for each language group, sorted
var declaredFactFiles = []struct {
	group string // analysis.Group…
	rows  []DeclaredFact
}{
	{analysis.GroupJS, factsJS},
	{analysis.GroupPHP, factsPHP},
	{analysis.GroupPython, factsPython},
}
```

`TestDeclaredFactsValid` checks that every row of a file has an ecosystem of its group.

**How large the table can get.** The inventory counts 1,849 occurrences of names. That is not
the number of different names: a name at two places counts twice. At 357 of the 390 places the
count script holds the names, and their 1,604 occurrences are 1,005 different spellings. The
other 33 places were counted by hand. So there are between 1,005 and 1,250 different names. At
three to five lines for a row, 4,000 to 6,000 lines over the four files is an upper bound, if
every name moved. They do not: [no table moves as a whole](#moving-a-name-out-of-a-reader), and
the 1,008 occurrences of operations move last or never. Three things keep the table small:

- A row stands only where the general rule cannot do the job without a name.
- No row is for one sample application.
- `TestDeclaredFactsCount` holds the number of rows for each kind and each language group in one
  small table in the test. A pull request that adds a row changes that table, so growth is
  visible in review.

**Performance.** The rows are compiled into the binary. On the first call of `FactFor`, the rows
are put once into a map in memory, with `sync.OnceValue`, as `Foundation` in
`internal/sensitivefields/load.go` does for its list. The key is group, namespace, module,
symbol and kind, so a lookup is one map read. For a row of a package it then asks
`ref.Package`, which reads a lock file that the reader has parsed once for the scan. Two rows
may share a key only when they are of different packages, and `TestDeclaredFactsValid` fails on
any other double before a build can ship. A few thousand rows cost microseconds to index and a
few hundred kilobytes. A scan spends its time on parsing source files. No special file
structure is needed.

**A row that the decision model or a scan proposes** arrives as a Go literal in a pull request,
with the gap that asked for it. It is a proposal until its check is recorded.

### Checklist: add a library

No reader code changes when the kind exists and the reader can prove where the name comes from.

- [ ] Say which scan showed the gap, and why the general steps do not close it.
- [ ] Find the file of the language group, and the place of the package in it. Only the first row
      of a language makes a new file and a line in `declaredFactFiles`.
- [ ] Write the row: ecosystem, package as the manifest writes it, namespace, module as an
      import names it, symbol, kind, and the fields of that kind.
- [ ] **An adding row** (`operation`, `render`, `trusted_markup`) needs no version, no source and
      no check. The reader needs any of the three proofs.
- [ ] **A name that credits is always a row.** Do not add it to a reader, and do not add it to
      a place of the list of known exceptions. If the table does not have its kind yet, build
      the kind first ([checklist](#checklist-add-a-kind)).
- [ ] **A crediting row** (the other seven kinds) needs `Versions`, `Source` and `Check`. Check it
      against the real library at both ends of the range, by a run where the kind has a
      property to run. For a kind that is about arguments, name every argument that the check
      covered, and put those that cannot change the fact into `Free`. If the fact rests on the
      code of a second package, name it in `Also`.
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
      least two languages that have it. When only one reader can use the kind today, say so,
      name the reader that comes second and why it cannot use it yet, and ask the owner. The
      kind `writes` is this case.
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

In the tables, **Row** gives the ecosystem, the package where there is one, the module as an
import names it, and the symbol. **Checked** names the library version and how the row was
checked on 2026-12-27. "Source" means that the file was read. "Run" means that the function was
called with a few inputs. "Not checked" means that the package is not on the computer where
this plan was written: check the row before you add it.

### `operation`

- **Meaning.** A call on a value of this origin is an operation of one family, and the named
  slot is its operand.
- **Consumed by.** The contract of the record (`analysis.APIModel`), for which
  `analysispacks.Attach` selects the components. The decision model says what the call does.
- **Direction and proof.** It adds a record. It cannot credit. It needs any of the three proofs,
  and no version.
- **The general rule that comes first.** SQL by its statement text, and the project's own code.
  For a package, one row for the whole package comes before a row for a symbol.

| Row | Fields | Checked |
| --- | --- | --- |
| `npm` `mongodb`, module `mongodb`, the whole package | `Family: "nosql_query_candidate"`, `Contract: MongoDBDocumentContract` | The package name, against `mongodb` 7.9.1. The row claims nothing about a method. This is `storePackages` today |
| `php`, function `shell_exec` | `Family: "command_execution_candidate"`, `Operand: Arg(0)` | Run, PHP 8.6.0: the one parameter is `command` |
| `python`, module `subprocess`, function `run` | `Family: "command_execution_candidate"`, `Operand: Arg(0)` | Run, Python 3.14.7: the signature starts with `*popenargs` |
| `java`, method `javax.script.ScriptEngine.eval` | `Family: "code_execution_candidate"`, `Contract: JavaScriptEngineContract` | Not checked. This is `scriptBinding` today |

- **A row for the whole package.** Its namespace is `package`, and it has no symbol. The key of
  the lookup is exact, so a reference for a method does not find it. The reader asks twice:
  first for the symbol, and when there is no row, for the namespace `package` with the same
  module and no symbol.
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
- **Direction and proof.** It adds a record. It needs any of the three proofs.
- **The general rule that comes first.** A request value in any argument of a call that compiles
  template text ([#802](https://github.com/zazzcode/zazzles/issues/802)). Which argument is the
  template cannot be asked, so it is a row.

| Row | Fields | Checked |
| --- | --- | --- |
| `npm` `ejs`, module `ejs`, function `render` | `Template: Arg(0)`, `TemplateIs: TemplateText`, `Data: Arg(1)` | Source, `ejs` 3.1.10, `lib/ejs.js`: `exports.render = function (template, d, o)`. With two arguments, option names in the data are read as options |
| `composer` `twig/twig`, method `Twig\Environment::createTemplate` | `Template: ArgNamed(0, "template")`, `TemplateIs: TemplateText` | Source, `twig/twig` 3.31.1, `src/Environment.php` |
| `composer` `twig/twig`, method `Twig\Environment::render` | `Template: ArgNamed(0, "name")`, `TemplateIs: TemplateName`, `Data: ArgNamed(1, "context")` | Source, `twig/twig` 3.31.1, `src/Environment.php` |
| `pypi` `flask`, module `flask`, function `render_template_string` | `Template: ArgNamed(0, "source")`, `TemplateIs: TemplateText`, `Data: Keywords()` | Source, `flask` 3.1.3, `templating.py`: `def render_template_string(source: str, **context: t.Any) -> str` |
| `maven` `com.github.jknack:handlebars`, method `com.github.jknack.handlebars.Handlebars.compileInline` | `Template: Arg(0)`, `TemplateIs: TemplateText` | Not checked, and the Maven name is from memory. This is `templateBinding` today |

- **Not allowed.** `Symbol: "render"` without a package, for "any method named render". A name
  without an origin is a spelling.
- **Tests.** The three programs. One program passes the template by position, one by name and
  one in a way that the reader cannot map to the slot: the last one gives no fact and a gap at
  the call.

### `trusted_markup`

- **Meaning.** An escaping output of the named engine writes a value of this origin as it is.
- **Consumed by.** `analysis.XSSPath.Protection`, which becomes `raw`, and then
  `applyXSSPolicy` in `scan/internal/judge/xss.go`.
- **Direction and proof.** It adds: `raw` in place of `unknown`. It needs any of the three
  proofs.
- **The general rule that comes first.** A value with a step that was not read is `unknown` at
  an escaping output ([#819](https://github.com/zazzcode/zazzles/issues/819)). That rule needs no
  name. The row only names a value that is known to be raw.

| Row | Fields | Checked |
| --- | --- | --- |
| `npm` `handlebars`, module `handlebars`, class `SafeString` | `Engine: "handlebars"` | Source, `handlebars` 4.7.8, `lib/handlebars/safe-string.js` and `utils.js` |
| `composer` `twig/twig`, class `Twig\Markup` | `Engine: "twig"` | Source, `twig/twig` 3.31.1, `src/Markup.php` and `src/Runtime/EscaperRuntime.php` |
| `pypi` `MarkupSafe`, module `markupsafe`, class `Markup` | `Engine: "jinja"` | Run, `markupsafe` 2.1.1: `escape(Markup('<b>'))` gives `<b>`, and `escape('<b>')` gives `&lt;b&gt;` |

- **Not allowed.** A row that says a result is never trusted markup, to give an escaped field
  its credit back. That is a credit under an adding kind. Use `independent` or `carries` with
  their proof.
- **Tests.** The three programs. The value at an escaped field gives `raw`. The same class name
  from another package gives `unknown`, not `encoded`.

### `carries`

- **Meaning.** The result holds the content of the named slots and of nothing else. The kind
  changes only the dependencies of the result. **Any protection that the value had becomes
  `unknown`,** because the function can undo an encoding.
- **Why the protection is dropped.** `decodeURIComponent(encodeURIComponent("<b>"))` gives `<b>`
  in a run on Node 24.21.0, and `base64_decode` and `json_decode` of PHP return the text that an
  encoder had hidden. `phpContentValue` in `scan/internal/langphp/calls.go` does this today for
  the six names of `PHPBuiltinContentEffect`: it keeps the sources and sets the protection to
  `unknown`. The kind keeps that rule for every language.
- **No field says "keeps the encoding".** A function such as `trim` does keep an HTML encoding.
  Saying so is a second claim with its own check. It is a possible later kind, and the owner
  decides it. Until then a value that passes a `carries` call needs its encoder after the call.
- **Consumed by.** The `Dependencies` and `Transfers` of the record. Every policy reads them.
- **Direction and proof.** It credits: it removes the other arguments and the gap of an unread
  call. It also removes a protection, which moves a record away from Protected. A row of the
  language needs the proof `language` or `import`. A row of a package needs `import` or
  `locked` and a version inside the range.

| Row | Fields | Checked |
| --- | --- | --- |
| `php`, function `base64_decode` | `From: {Arg(0)}`, `Free: {Arg(1)}` | Run, PHP 8.6.0: `base64_decode("PHNjcmlwdD4=")` gives `<script>`. The second argument only makes the decoding strict |
| `javascript`, function `decodeURIComponent` | `From: {Arg(0)}` | Run, Node 24.21.0 |
| `python`, module `os`, function `path.basename` | `From: {Arg(0)}` | Run, Python 3.14.7 |

- **Not allowed.** `array_map` of PHP with `From: {Arg(1)}`. The result depends on what the
  callback in slot 0 does, and a row cannot say that. Also not allowed: `number_format` of PHP
  with `From: {Arg(0)}` and its separators in `Free`. A run gives `1<i>234<b>50` for
  `number_format(1234.5, 2, "<b>", "<i>")`: the separators are content.
- **Tests.** The three programs. A run against the language: a marker in every argument that is
  not in `From` never appears in the result. One program with an encoder before the call: the
  record is `unknown`, not `encoded`.

### `encodes`

- **Meaning.** The result is the content of one slot, encoded or sanitized so that it cannot
  leave the named places of use.
- **Consumed by.** For XSS, `analysis.XSSPath.Protection` and `applyXSSPolicy`. For another
  family, the protection word of that family. The decision model still sees the call.
- **Direction and proof.** It credits. Proof as for `carries`.

| Row | Fields | Checked |
| --- | --- | --- |
| `npm` `escape-html`, module `escape-html`, the default export | `From: {Arg(0)}`, `Contexts: {"html_text", "html_attribute"}` | Source, `escape-html` 1.0.3, `index.js`: it replaces `"`, `&`, `'`, `<` and `>` |
| `php`, function `htmlspecialchars` | `From: {Arg(0)}`, `Contexts: {"html_text"}`, `Free: {Arg(1), Arg(2), Arg(3)}` | Run, PHP 8.6.0: 8,192 calls with every combination of ten flags, four encodings and both values of the last argument leave no `<`, no `>` and no bare `&`. With `ENT_NOQUOTES` both quotes stay, so the attribute context stays with the reader, which reads the flags |
| `python`, module `html`, function `escape` | `From: {Arg(0)}`, `Contexts: {"html_text"}`, `Free: {ArgNamed(1, "quote")}` | Run, Python 3.14.7. With `quote=False` it leaves both quotes |

- **Not allowed.** `encodeURIComponent` with `Contexts: {"html_attribute"}`. A run on Node
  24.21.0 shows that it leaves `'` as it is. A context that the check does not show is not in
  the row. Also not allowed: `strip_tags` of PHP with its second argument in `Free`. A run gives
  `<a href="javascript:alert(1)" onclick=x>x</a>y` for
  `strip_tags('<a href="javascript:alert(1)" onclick=x>x</a><script>y</script>', '<a>')`.
- **Tests.** The three programs. A run against the library: generated inputs with every
  character that can leave the context, and the property that none is left.

### `independent`

- **Meaning.** The result holds no text of its arguments beyond one class: a number, a boolean,
  a digest, a length or a random value. `From` names the arguments that the check covered.
- **Consumed by.** The `Dependencies` of the record: the readers drop the dependency or mark it,
  as the protections `non_content` and `numeric` of the PHP and Python readers do today.
- **Direction and proof.** It credits. Proof as for `carries`.

| Row | Fields | Checked |
| --- | --- | --- |
| `php`, function `intval` | `From: {Arg(0)}`, `Class: ClassNumber`, `Free: {Arg(1)}` | Run, PHP 8.6.0: `intval("12<script>")` is `12` |
| `javascript`, function `Number` | `From: {Arg(0)}`, `Class: ClassNumber` | Run, Node 24.21.0: `Number("12<script>")` is `NaN` |
| `python`, function `len` | `From: {Arg(0)}`, `Class: ClassLength` | Run, Python 3.14.7 |

- **Not allowed.** `filter_var` of PHP as `independent`. What it returns depends on the filter
  in slot 1. Also not allowed: `md5` of PHP with its second argument in `Free`. With `true` it
  returns raw bytes, and a run gives a result that holds `'or'` for a chosen input. Also not
  allowed: `array_search` of PHP. It returns a key of the array, and a run gives `<script>`.
- **Not this kind.** "The call reads no request source of its own" is another statement. That
  is what `jsIndependentResults` means today
  ([moving a name](#moving-a-name-out-of-a-reader)).
- **Tests.** The three programs. A run against the language: for generated inputs the result
  has only the characters of its class.

### `writes`

- **Meaning.** What a call in a template writes to the page. The kind has two values.

| Value | The row states | Where the reader keeps the place |
| --- | --- | --- |
| `WritesText` | The call always returns a string or a number, never a markup object | Only where the engine escapes the output with the `html` strategy. With autoescaping off, or with another strategy, the place after the call is lost |
| `WritesBalancedMarkup` | The call returns zero or more complete elements, and the engine writes them as they are | Only when the call stands in HTML text, with the `html` strategy or with autoescaping off. In an attribute, a script or a tag, and with another strategy, the place is lost |

- **Why the strategy is part of it.** `twigLayout.output` in
  `scan/internal/langphp/twig_layout.go` (draft #788) keeps the place for a plain value only
  with `!t.final && f.strategy == "html"`. A run against `twig/twig` 3.21.1 and 3.31.1 shows
  why: inside `{% autoescape false %}`, `{{ x|date("<b>") }}` writes `<b>` as it is. The row
  cannot say "the place stays". It says what is returned, and the reader decides with the
  strategy that it read.
- **What the check of a `WritesText` row must show.** Two things. The declared return type is a
  string or a number. And the registration has no `is_safe` option for `html`: such an option
  tells the engine not to escape, and then the text itself decides. `path` and `url` of
  `symfony/twig-bridge` have one, and they are no rows
  ([what the checks found](#what-the-checks-found)).
- **Consumed by.** `parse.HTMLPlacement`, which says in which place of the page a later field
  stands.
- **Direction and proof.** It credits: the fields after the call keep their place. A template
  function has no import, so the proof is `locked`, with a version inside the range.
- **The general rule that comes first.** Follow what the page writes while each piece is known
  ([#786](https://github.com/zazzcode/zazzles/pull/786)).

| Row | Fields | Checked |
| --- | --- | --- |
| `composer` `twig/twig`, filter `length` | `Output: WritesText` | Source and run, `twig/twig` 3.21.1 and 3.31.1, `src/Extension/CoreExtension.php`: it returns `int`, with no `is_safe` |
| `composer` `twig/twig`, filter `date` | `Output: WritesText` | Source and run, both versions: `formatDate(…): string`, with no `is_safe`. With the `html` strategy `{{ x\|date("<b>") }}` gives `&lt;b&gt;` |
| `composer` `symfony/twig-bridge`, function `csrf_token`, also `symfony/form` in a project that has it | `Output: WritesText` | Source, `symfony/twig-bridge` 6.4.22 and 6.4.51. The bridge registers the name twice, both without `is_safe`: in `Extension/CsrfExtension.php` as `CsrfRuntime::getCsrfToken`, and in `Extension/FormExtension.php` as `FormRenderer::renderCsrfToken` of `symfony/form`. Both return `string`, in `symfony/form` 6.4.22 and 6.4.52 |
| `composer` `symfony/twig-bridge`, function `asset` | `Output: WritesText` | Source, both versions, `Extension/AssetExtension.php`: `getAssetUrl(…): string`, with no `is_safe` |
| `composer` `symfony/webpack-encore-bundle`, function `encore_entry_script_tags` | `Output: WritesBalancedMarkup` | **Not checked.** The bundle is not on this computer. The builder of [#788](https://github.com/zazzcode/zazzles/pull/788) read its source. It is a row only in slice 3 |

- **This kind does not pass the test for a new kind.** The
  [checklist](#checklist-add-a-kind) asks for three packages in at least two languages. The
  kind has three packages in one language: only the PHP reader follows what a page writes
  through a call of a package today. The reasons to build it first all the same: the need is
  open now (#788); its meaning names no language; and its consumer is shared, because
  `parse.HTMLPlacement` is used by `scan/internal/langjs/xss_templates.go` since #786. The
  second reader is Python: a filter or a global of Jinja has the same need, and it gets rows
  when the Python reader follows what a page writes. The contract of slice 1 must justify the
  field `Output`, which only one language can set today
  ([the contract rule](../standards/spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles)).
  The owner accepts this with decision 5 of the proposal.
- **Not allowed.** The filter `nl2br` with `Output: WritesText`. In `twig/twig` 3.21.1 and
  3.31.1 it has `'is_safe' => ['html']` and writes `<br />`. Also not allowed: `raw` and
  `escape`. They are the language of Twig, and their effect depends on an argument.
- **Tests.** The three programs. A run against the real engine: generated pages with the call
  before a field, and the property that the HTML parser is in the same state after the output.
  One program with the call inside `{% autoescape false %}`: the field after it is `unknown`.

### `contains`

- **Meaning.** The call refuses an operand that leaves the directory in another slot.
- **Consumed by.** The path guard `analysis.PathGuardFrameworkRoot`, which the readers note in
  `parse.PathGuardInfo`, then `parse.FinishPathFlows` and `applyPathPolicy` in
  `scan/internal/judge/path.go`.
- **Direction and proof.** It credits, and only together with a root that is settled. Proof as
  for `carries`.
- **The check is often in a second package.** `express` hands the path to `send`, and `flask`
  hands it to `werkzeug`. Each has its own locked version. So these rows name the second
  package in `Also`, and the fact applies only when both versions are inside their ranges.

| Row | Fields | Checked |
| --- | --- | --- |
| `npm` `express`, module `express`, method `response.sendFile`, also `send` | `Root: OptionOf(1, "root")`, `Operand: Arg(0)` | Source, `express` 5.3.0, `lib/response.js`, and `send` 1.2.1, `index.js`: with a root, a path with a `..` part gets status 403. A link inside the root is followed |
| `pypi` `flask`, module `flask`, function `send_from_directory`, also `werkzeug` | `Root: ArgNamed(0, "directory")`, `Operand: ArgNamed(1, "path")` | Source, `flask` 3.1.3, `helpers.py`: `send_from_directory(directory, path, **kwargs)`. Run, `werkzeug` 3.1.9, `safe_join`: `../etc/passwd`, `/etc/passwd`, `a/../../x` and `..` give `None`, which becomes a 404. The keyword arguments were not checked, so a call with one gets no fact |
| `pypi` `Django`, module `django`, function `views.static.serve` | `Root: ArgNamed(2, "document_root")`, `Operand: ArgNamed(1, "path")` | Not checked. The parameter names are from memory |

PHP and Java have no name of this kind in the readers today.

- **How the reader proves a method of a framework object.** `res` in `res.sendFile(…)` is a
  parameter, not an import. The proof is still `import`, and it has two steps: the reader read
  the function as a handler that is registered on an application or a router made from the
  import of `express`, and the receiver is the response parameter of that handler. Today
  `expressSendBinding` in `scan/internal/langjs/path_node.go` accepts any parameter of an
  enclosing function in a module that imports `express`. That is enough to add a record. It is
  not enough for this credit, and slice 6 has to build the stricter proof.
- **Not allowed.** `os.path.join` of Python as `contains`. A run on Python 3.14.7 gives
  `/etc/passwd` for `os.path.join('/srv/files', '/etc/passwd')`: an absolute operand wins.
- **Tests.** The three programs, each with a settled root and with a root from the request. A
  run against the library: operands with `..`, an absolute path and an encoded separator are
  refused. One program with the second package at a version outside its range: no fact.

### `settled`

- **Meaning.** The value is decided before a request arrives.
- **Consumed by.** The base of a path guard: the `baseConstIs` argument of
  `parse.ClassifyPathGuardAST`, and the root of `contains`.
- **Direction and proof.** It credits, together with another fact. Proof as for `carries`.
- **The general rule that comes first.** The forms that the reader reads: a literal, a constant
  of the file ([#781](https://github.com/zazzcode/zazzles/pull/781),
  [#818](https://github.com/zazzcode/zazzles/issues/818)).

| Row | Fields | Checked |
| --- | --- | --- |
| `javascript`, function `process.cwd` | none | Run, Node 24.21.0. `Limit`: a program that calls `process.chdir` changes it |
| `python`, module `os`, function `getcwd` | none | Run, Python 3.14.7. `Limit`: `os.chdir` |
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

| Row | Fields | Checked |
| --- | --- | --- |
| `javascript`, function `process.exit` | none | It exists on Node 24.21.0. It was not called |
| `python`, module `sys`, function `exit` | none | Run, Python 3.14.7: it raises `SystemExit`. The reader treats it as a `raise`: a `try` around it can catch it |
| `pypi` `flask`, module `flask`, function `abort` | none | Source, `flask` 3.1.3, `helpers.py`: `def abort(…) -> t.NoReturn`. `werkzeug.exceptions.abort` of `werkzeug` 3.1.9 has the same return type |

PHP has no row: `exit` and `die` are read as syntax.

- **Not allowed.** A class whose construction returns, such as `fastapi.HTTPException`. Only
  `raise HTTPException(…)` stops, and that is syntax. `pythonExitCalls` in
  `scan/internal/langpy/guard_lang.go` lists this class today: see
  [what the checks found](#what-the-checks-found).
- **Tests.** The three programs. A program with the call inside a `try` that catches it.

## Example files

Seven excerpts of the rows files in `scan/internal/analysispacks`. Excerpts that name the same
file are parts of its one variable. Together they have a
row of each kind. A range has two ends only where two versions were checked. Where one version
was checked, the range is that version. Widen a range only after both ends are checked.

```go
// declared_facts_php.go, the rows of Twig
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

const twigSource = "https://github.com/twigphp/Twig/blob/v3.31.1/src/"

var factsPHP = []DeclaredFact{
	// writes. Checked: twig/twig 3.21.1 and 3.31.1, src/Extension/CoreExtension.php. length
	// returns int and has no is_safe option. Rendered with both versions.
	{Ecosystem: analysis.EcosystemComposer, Package: "twig/twig", Versions: ">=3.21.1 <3.31.2",
		Namespace: analysis.NamespaceTemplateFilter, Symbol: "length",
		Kind: FactWrites, Output: WritesText,
		Source: twigSource + "Extension/CoreExtension.php",
		Check:  FactCheck{How: CheckRun, Versions: "3.21.1, 3.31.1", Date: "2026-12-27"}},

	// trusted_markup. Checked: twig/twig 3.31.1, src/Markup.php and src/Runtime/EscaperRuntime.php.
	// A PHP import names the class itself, so the row has no module.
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
// declared_facts_php.go, the rows of the Symfony packages
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

const twigBridgeSource = "https://github.com/symfony/twig-bridge/blob/v6.4.51/Extension/"

var factsPHP = []DeclaredFact{
	// writes. Checked: symfony/twig-bridge 6.4.22 and 6.4.51. The bridge registers the name
	// twice, both without an is_safe option: in Extension/CsrfExtension.php as
	// CsrfRuntime::getCsrfToken, and in Extension/FormExtension.php as
	// FormRenderer::renderCsrfToken of symfony/form. Both return string. So the fact also rests
	// on symfony/form, checked at 6.4.22 and 6.4.52, in a project that has that package.
	{Ecosystem: analysis.EcosystemComposer, Package: "symfony/twig-bridge", Versions: ">=6.4.22 <6.4.52",
		Also:      []FactPackage{{Package: "symfony/form", Versions: ">=6.4.22 <6.4.53", IfLocked: true}},
		Namespace: analysis.NamespaceTemplateFunction, Symbol: "csrf_token",
		Kind: FactWrites, Output: WritesText,
		Source: twigBridgeSource + "CsrfExtension.php",
		Check:  FactCheck{How: CheckSource, Versions: "6.4.22, 6.4.51", Date: "2026-12-27"}},

	// writes. Checked: the same two versions, Extension/AssetExtension.php. getAssetUrl returns
	// string, and the registration has no is_safe option.
	{Ecosystem: analysis.EcosystemComposer, Package: "symfony/twig-bridge", Versions: ">=6.4.22 <6.4.52",
		Namespace: analysis.NamespaceTemplateFunction, Symbol: "asset",
		Kind: FactWrites, Output: WritesText,
		Source: twigBridgeSource + "AssetExtension.php",
		Check:  FactCheck{How: CheckSource, Versions: "6.4.22, 6.4.51", Date: "2026-12-27"}},
}
```

```go
// declared_facts_php.go, the rows of the builtins
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

const phpManual = "https://www.php.net/manual/en/function."

var factsPHP = []DeclaredFact{
	// encodes. Checked by a run on PHP 8.6.0: 8,192 calls over the flags, the encodings and the
	// last argument leave no <, no > and no bare &. So those three arguments are free.
	{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "htmlspecialchars",
		Kind: FactEncodes, From: []FactSlot{Arg(0)}, Contexts: []string{"html_text"},
		Free:   []FactSlot{Arg(1), Arg(2), Arg(3)},
		Source: phpManual + "htmlspecialchars.php",
		Check:  FactCheck{How: CheckRun, Versions: "8.6.0", Date: "2026-12-27"},
		Limit:  "A quoted attribute needs flags that convert the quote. The reader reads the flags."},

	// independent. Checked by a run on PHP 8.6.0, with and without a base.
	{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "intval",
		Kind: FactIndependent, From: []FactSlot{Arg(0)}, Class: ClassNumber,
		Free:   []FactSlot{Arg(1)},
		Source: phpManual + "intval.php",
		Check:  FactCheck{How: CheckRun, Versions: "8.6.0", Date: "2026-12-27"}},

	// independent. Checked by a run on PHP 8.6.0. The second argument is not free: with true
	// the result is raw bytes. So md5($x, true) gets no fact.
	{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "md5",
		Kind: FactIndependent, From: []FactSlot{Arg(0)}, Class: ClassDigest,
		Source: phpManual + "md5.php",
		Check:  FactCheck{How: CheckRun, Versions: "8.6.0", Date: "2026-12-27"}},

	// carries. Checked by a run on PHP 8.6.0. A decoder: the protection of the value becomes unknown.
	{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "base64_decode",
		Kind: FactCarries, From: []FactSlot{Arg(0)},
		Free:   []FactSlot{Arg(1)},
		Source: phpManual + "base64-decode.php",
		Check:  FactCheck{How: CheckRun, Versions: "8.6.0", Date: "2026-12-27"}},

	// operation. An adding row: no source and no check are required.
	{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "shell_exec",
		Kind: FactOperation, Family: "command_execution_candidate", Operand: Arg(0)},
}
```

```go
// declared_facts_javascript.go, the rows of the template and encoder packages
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

var factsJS = []DeclaredFact{
	// encodes. Checked: escape-html 1.0.3, index.js. It replaces " & ' < and >.
	{Ecosystem: analysis.EcosystemNPM, Package: "escape-html", Versions: "=1.0.3",
		Namespace: analysis.NamespaceFunction, Module: "escape-html", Symbol: "default",
		Kind: FactEncodes, From: []FactSlot{Arg(0)}, Contexts: []string{"html_text", "html_attribute"},
		Source: "https://github.com/component/escape-html/blob/v1.0.3/index.js",
		Check:  FactCheck{How: CheckSource, Versions: "1.0.3", Date: "2026-12-27"},
		Limit:  "Not in a script, a style, a URL, an unquoted attribute or a tag."},

	// trusted_markup. Checked: handlebars 4.7.8, lib/handlebars/safe-string.js and utils.js.
	{Ecosystem: analysis.EcosystemNPM, Package: "handlebars",
		Namespace: analysis.NamespaceClass, Module: "handlebars", Symbol: "SafeString",
		Kind: FactTrustedMarkup, Engine: "handlebars"},

	// render. Checked: ejs 3.1.10, lib/ejs.js.
	{Ecosystem: analysis.EcosystemNPM, Package: "ejs",
		Namespace: analysis.NamespaceFunction, Module: "ejs", Symbol: "render",
		Kind: FactRender, Template: Arg(0), TemplateIs: TemplateText, Data: Arg(1)},
}
```

```go
// declared_facts_javascript.go, the rows of Express
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

var factsJS = []DeclaredFact{
	// contains. Checked: express 5.3.0, lib/response.js, and send 1.2.1, index.js. The check
	// for ".." is in send, which has its own locked version: both must be inside their range.
	{Ecosystem: analysis.EcosystemNPM, Package: "express", Versions: "=5.3.0",
		Also:      []FactPackage{{Package: "send", Versions: "=1.2.1"}},
		Namespace: analysis.NamespaceMethod, Module: "express", Symbol: "response.sendFile",
		Kind: FactContains, Root: OptionOf(1, "root"), Operand: Arg(0),
		Source: "https://github.com/pillarjs/send/blob/v1.2.1/index.js",
		Check:  FactCheck{How: CheckSource, Versions: "5.3.0", Date: "2026-12-27"},
		Limit:  "A symbolic link inside the root is followed. Another option of the call was not checked."},
}
```

```go
// declared_facts_javascript.go, the rows of the builtins
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

const nodeProcess = "https://nodejs.org/docs/latest-v24.x/api/process.html"

var factsJS = []DeclaredFact{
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

```go
// declared_facts_python.go, the rows of Flask
package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

const flaskSource = "https://github.com/pallets/flask/blob/3.1.3/src/flask/"

var factsPython = []DeclaredFact{
	// contains. Checked: flask 3.1.3, helpers.py, and werkzeug 3.1.9, utils.py and security.py.
	// safe_join was run with nine operands. The keyword arguments were not checked, so they
	// are not free, and a call that passes one gets no fact.
	{Ecosystem: analysis.EcosystemPyPI, Package: "flask", Versions: "=3.1.3",
		Also:      []FactPackage{{Package: "werkzeug", Versions: "=3.1.9"}},
		Namespace: analysis.NamespaceFunction, Module: "flask", Symbol: "send_from_directory",
		Kind: FactContains, Root: ArgNamed(0, "directory"), Operand: ArgNamed(1, "path"),
		Source: flaskSource + "helpers.py",
		Check:  FactCheck{How: CheckRun, Versions: "3.1.3", Date: "2026-12-27"},
		Limit:  "A symbolic link inside the directory is followed. The check is in the package werkzeug."},

	// stops. Checked: flask 3.1.3, helpers.py. abort is declared as NoReturn.
	{Ecosystem: analysis.EcosystemPyPI, Package: "flask", Versions: "=3.1.3",
		Namespace: analysis.NamespaceFunction, Module: "flask", Symbol: "abort",
		Kind:   FactStops,
		Source: flaskSource + "helpers.py",
		Check:  FactCheck{How: CheckSource, Versions: "3.1.3", Date: "2026-12-27"}},

	// render. Checked: flask 3.1.3, templating.py. An adding row.
	{Ecosystem: analysis.EcosystemPyPI, Package: "flask",
		Namespace: analysis.NamespaceFunction, Module: "flask", Symbol: "render_template_string",
		Kind: FactRender, Template: ArgNamed(0, "source"), TemplateIs: TemplateText, Data: Keywords()},
}
```

The source addresses in these excerpts were written from the package names and versions. They
were not opened. Open each one when you add its row.

### What the checks found

Reading the library or running the function changed these examples. This is why a crediting
row needs its check, and why no table of today moves as a whole.

| # | Example | What the source or the run showed | What changed |
| ---: | --- | --- | --- |
| 1 | The Twig functions `path` and `url` | `symfony/twig-bridge` 6.4.22 and 6.4.51 register them with an `is_safe_callback`. With no parameter, or with one constant parameter, the engine writes the URL without escaping. A run of the real `UrlGenerator` of `symfony/routing` at both versions shows that it percent-encodes the route path and the parameters, and writes the base URL and the host of the request context as they are: `http://ex'<ample.test/ba'<se/plain` | They are no rows of `WritesText`. Whether a base URL or a host can hold a markup character is decided in `symfony/http-foundation`, which was not read. They stay in the reader's arm as draft #788 has them. The specification of #788 now states this as a limit |
| 2 | The Twig function `date` | `convertDate` of `twig/twig` returns a date object at both versions. `{{ date() }}` fails with "Object of class DateTime could not be converted to string" | It is no row. It writes nothing, so the reader's arm does no harm, and it stays there |
| 3 | The Twig filter `spaceless` | In `twig/twig` 3.21.1 it is `is_safe` for `html` and writes its input as it is. In 3.31.1 it also has `pre_escape`, so the input is escaped first | A fact about a package can change between two versions that a range would cover. The check at both ends is not a formality |
| 4 | `Twig\Markup` | In `twig/twig` 3.31.1 a `Markup` object has the strategies it is safe for. The engine writes it as it is only for those | The row has a `Limit`. It is an adding row, so the wider claim is the safe one |
| 5 | Handlebars `SafeString` | In `handlebars` 4.7.8, `escapeExpression` writes any value that is no string and has a `toHTML` member as it is. `SafeString` is one such value | The general rule of [#804](https://github.com/zazzcode/zazzles/issues/804) is needed. The row cannot replace it |
| 6 | `markupsafe.Markup` | In `markupsafe` 2.1.1, `escape` returns the result of `__html__()` for any object that has that method. A run with a class of our own gives `<script>` | The same: the class is one such value, and the general rule comes first |
| 7 | `htmlspecialchars` and `html.escape` | With `ENT_NOQUOTES`, and with `quote=False`, the quotes stay | The rows hold `html_text` only. The attribute context stays with the reader |
| 8 | `encodeURIComponent` | It leaves `'` | It cannot be a row for an HTML attribute |
| 9 | `os.path.join` | An absolute operand replaces the root | It cannot be a row of `contains` |
| 10 | `md5`, `sha1`, `hash` and `hash_hmac` of PHP | With the last argument `true` they return raw bytes. `md5("129581926211651571912466741651878684928", true)` holds `'or'` | A row names only the arguments without that switch. Today `callValues` gives `non_content` for any call of them, and `scan/internal/langphp/xss.go` turns `non_content` into `encoded`. **That is a possible wrong credit today:** read in the code and run with the builtin, not reproduced with a scan. The lead files it as an issue |
| 11 | `strip_tags` of PHP | With a second argument it keeps the named tags and all their attributes. It leaves quotes in every case | A row names the first argument only, for HTML text. Today `callValues` gives `sanitized` for any call, and `phpRenderProtection` keeps `sanitized` in a quoted attribute too. **That is a possible wrong credit today:** read in the code and run with the builtin, not reproduced with a scan. The lead files it as an issue |
| 12 | `array_search` of PHP | It returns a key of the array: `array_search("x<b>", ["<script>" => "x<b>"])` gives `<script>` | It is not `independent`. Today it is in the same arm as `count` and `strlen`. **That is a possible wrong credit today:** read in the code and run with the builtin, not reproduced with a scan. The lead files it as an issue |
| 13 | `number_format` of PHP | The separators in the third and fourth argument are in the result | It is not `carries` of the first argument alone |
| 14 | `fastapi.HTTPException` | It is a class. Building an object returns | It cannot be a row of `stops`. On `stage`, `scan/internal/langpy/guard_lang.go` line 50 lists it in `pythonExitCalls`, and lines 61 to 66 of `pyAlwaysExits` count an expression statement that calls a name of that list as an exit. `raise HTTPException(…)` is a `raise_statement` and is an exit by line 59. So the entry matters only for `HTTPException(400)` without `raise`, which does not stop. **That is a possible wrong credit today:** read in the code, not reproduced with a scan. The lead files it as an issue |
| 15 | `flask.send_from_directory` | `flask` 3.1.3 hands the path to `werkzeug` 3.1.9, where `safe_join` does the check. A run: `../etc/passwd`, `/etc/passwd` and `..` are refused, `a/../b` gives `/srv/files/b`, and an empty operand gives the directory itself | The row names `werkzeug` in `Also`. The check of a `contains` row is often not in the package that the code imports |
| 16 | The npm packages `he` and `entities` | The catalog's own text in `scan/internal/analysispacks/protection_forms_xss.go` says that `he.encodeHTML`, `he.escapeHTML` and `entities.escapeHTML` are accepted today and that the packages do not export them. That text was read. The packages were not | A name that the library does not have gets no row |
| 17 | `JSON.stringify` in `jsIndependentResults` | `JSON.stringify({a: "<script>"})` keeps `<script>` | The table does not mean the kind `independent`, and it does not move |
| 18 | The sample vuln-symfony | Its template calls `encore_entry_script_tags`, but `composer.json`, `composer.lock` and `config/bundles.php` do not name the Encore bundle | With a binding by the lock file the sample gets no fact for that call, and its 15 escaped fields stay `unknown`. The pull request of [#788](https://github.com/zazzcode/zazzles/pull/788) says the same. [The sample as a target](#the-sample-vuln-symfony-as-a-target) has the whole case |
| 19 | The Twig function `csrf_token` | `symfony/twig-bridge` registers it a second time in `Extension/FormExtension.php`, with a function of `symfony/form`. The first check of this plan saw one registration only | The fact holds, because both functions return `string`. The row names `symfony/form` as a second package, for a project that has it |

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
	Namespace: analysis.NamespaceFunction, Module: "escape-html", Symbol: "default",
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
- The symbol has only letters, digits, `_`, `.`, `:`, `\` and `$`. The module also allows `-`,
  `/` and `@`.
- The fields of the kind are set, and no field of another kind is set. `Free` is set only on a
  row of a kind that is about arguments.
- A crediting row has a source and a check. A crediting row of a package has a version range
  that parses and that holds every version of its check. Each entry of `Also` has a package and
  a range that parses.
- No two rows have the same ID. Two rows have the same group, namespace, module, symbol and
  kind only when they are of different packages of a registry.
- Every row of a file has an ecosystem of the file's language group.

**A bad row cannot reach a user.** It does not build, or this test fails. The scanner reads no
fact file at run time.

## From a name to its row

This is the centre of the design. A name in the code does not say which package it belongs to:

- `yaml.safe_load` in Python is a function of the package `PyYAML`.
- `require('lodash/escape')` in JavaScript is a file of the package `lodash`.
- A Twig filter `length` or a Twig function `csrf_token` has no import at all.

So the lookup must not need the package to find the row. The second version of this plan keyed
the lookup by ecosystem and package, and its reader would have needed the row to build the
question that finds the row. In this version **the reader hands in only what it has, and the
lookup finds the package.**

### What the reader hands in

An `analysis.NameRef`. It holds the language group, the namespace of the thing, the module and
the symbol in the form of the group, the proof, and one function about the packages of the
owning project.

**The module and the symbol, for each group.** The form is fixed, so that a row and a reference
meet.

| Group | Module | Symbol | Example |
| --- | --- | --- | --- |
| `js` | The module that the import names, without a leading `node:`. Empty for a global | The exported name. `default` for a direct call of the name that `require('m')` or a default import binds. For a global, its name with its members | `escape-html` and `default`; `ejs` and `render`; no module and `process.cwd` |
| `python` | The first part of the qualified name that the reader resolves. Empty for a bare builtin | The rest of the qualified name | `flask.send_from_directory` gives `flask` and `send_from_directory`; `os.path.basename` gives `os` and `path.basename`; no module and `len` |
| `php` | Empty: an import of PHP names the symbol itself | The full name: a function, `Namespace\Class`, `Namespace\Class::method`, or the name of a Twig function or filter | `intval`; `Twig\Markup`; `csrf_token` |
| `java` | Empty: an import of Java names the class itself | The full class name, with `.method` for a method | `com.github.jknack.handlebars.Handlebars.compileInline` |

Two points on the JavaScript form, which the code decides:

- `requireBinding` in `scan/internal/langjs/commonjs.go` gives the name `*` for
  `const x = require('m')`, and an ES default import gives `default`. The reference maps a
  direct call of either to the symbol `default`, and a member call `x.f(…)` to the symbol `f`.
  `verifiedOutputProtection` treats the two names alike today.
- A method of a framework object, such as `response.sendFile`, has the module of the import
  that the reader derived the object from: see [`contains`](#contains).

**The three proofs.**

| Proof | The reader shows | It hands in |
| --- | --- | --- |
| `language` | The name is not bound at this place by a declaration of the project, by an import or by a local name. So it can only be the language's own | No module, the bare name |
| `import` | An import that the reader resolved binds the name to a module outside the project, and nothing binds the name again before this place | The module, the symbol, and the import line as `Bound` |
| `locked` | The language has no import for this name. The reader read every place where the project can define such a name, and none defines it | No module, the bare name |

The reader does not say whether a module is the language's own library or a package. `os.path`
and `yaml` look the same to it. The row says which it is.

**The function about packages.** `ref.Package(ecosystem, name)` answers for the project that
owns the file: does it lock or require this package, and at which version? The lookup calls it
with the package of a row that it found. The reader answers from the lock file first and from
the manifest second:

- A lock file gives a version. So does a requirement that is one exact version.
- A requirement with a range gives the package and no version.
- A package that neither file names gives `false`.
- The names are compared by the rule of the ecosystem. PyPI ignores case and treats `-`, `_` and
  `.` alike. Composer, npm and Maven names are compared as they are written.
- The function is `nil` when the reader reads no manifest of that ecosystem.

### What the lookup does

`FactFor(ref, kind)` works in the same way for every language.

1. **Find the rows.** The key is group, namespace, module, symbol and kind. No row: the reason
   `MissNoRow`.
2. **A row of the language itself.** It applies with the proof `language` or `import`, and it
   needs no version. Return it. A reference with the proof `locked` does not get it:
   `MissNoProof`.
3. **Rows of packages.** They apply with the proof `import` or `locked`. A reference with the
   proof `language` does not get them: `MissNoProof`. For each row, ask `ref.Package` about its
   package. Keep the rows whose package the project locks or requires. A reader without that
   function knows no package.
   - None, with the proof `import`, an adding kind and exactly one row: that row applies. The
     import ties the name to the module, and an adding row needs no version.
   - None otherwise: `MissNotLocked`.
   - More than one: `MissAmbiguous`. Two packages of the project provide this name, and the
     scanner cannot tell which one the code gets. It never guesses.
4. **A crediting kind needs the versions.** The version of the package must be there
   (`MissNoVersion`) and inside `Versions` (`MissOutsideRange`). The same holds for each package
   in `Also`. A package in `Also` with `IfLocked` is checked only when the project has it.
5. **Return the row and the origin.** The origin has the ecosystem and the package of the row,
   the version and the lines from `ref.Package`, and the module, the symbol, the proof and the
   import line of the reference.

**A miss is never silent.** When a row exists for the name and does not bind, the reason is
shown in three places.

- **The gap of the record,** where the miss costs a credit: "no declared fact for the filter
  `length`: the version of `twig/twig` is not known". A person who misses a credit sees what to
  change.
- **The run summary.** `misses` of `declared_fact_table` counts the lookups of the run for each
  reason. This also shows a miss that costs nothing, as in slice 1, where the reader's own arm
  still answers.
- **The output of the trial,** with one line for each miss: the template, the name and the
  reason.

**What the lookup cannot see.** A package without a row can provide the same name as a package
with a row. For an import this cannot happen: the module is named. For a Twig name it can: a
bundle without a row may register a filter `length`. This is a stated limit of the proof
`locked`. The reader reduces it by reading every place where the project itself defines such a
name.

### What each reader has today

Which of the three proofs each reader can give with the code that exists on `stage`, the
function that gives it, and what is missing with the slice that builds it.

| Reader | Proof | Has today | Missing, and the slice |
| --- | --- | --- | --- |
| JavaScript and TypeScript | `language` | `unboundBuiltin` and `callResolution` in `scan/internal/langjs/call_index.go` for a method of a global object. `nativeCall` in `scan/internal/langjs/js_summary_witness.go` for a global function, with `moduleBinds` and `cachedShadowed`. `coreModuleReference` in `scan/internal/langjs/path_modeled.go` for `process` | One function for all three. `shadowed` in `scan/internal/langjs/analysis.go` does not see a destructured name, an arrow parameter without parentheses, a `catch` name, a `for…of` name, an inner function or a plain assignment ([#808](https://github.com/zazzcode/zazzles/issues/808)). Slice 5 |
| | `import` | `sourceModule.imports` gives an `importBinding` with the module and the exported name (`scan/internal/langjs/modules.go`). `importModule` says that a module is a file of the project. `shadowed` and `bindingReassigned` check the scope | The same scope forms. The derivation of a framework object from its registration, for a method row. Slices 5 and 6 |
| | The packages | `resolvePackage` in `scan/internal/langjs/package_manifest.go`: a version from `npm-shrinkwrap.json`, `package-lock.json`, `pnpm-lock.yaml` or `yarn.lock`, or the string that `package.json` declares, for a package that the project names itself, with the file that gave it. `declarationEvidence` gives the evidence | **It does not answer `ref.Package` as it is.** Three limits, below this table. The first is work of slice 5, the other two of slice 6 |
| | `locked` | Not needed: no JavaScript name of this plan lacks an import | |
| PHP | `language` | `builtin` in `scan/internal/langphp/calls.go`: no function of that name in the same file. `phpBuiltinEffectName` in the same file: no `\` in the name, no function of that name in any scanned file, no `use function` in this file. `nativeCall` in `scan/internal/langphp/sql_facts.go` also refuses a file with a namespace. `php_builtins.txt` is PHP's own list | One function that every credit uses. The arms of `callValues` for `md5`, `is_numeric`, `count` and `is_file` ask nothing today ([#809](https://github.com/zazzcode/zazzles/issues/809)). Slice 4 |
| | `import` | `qualify` on `phpClassIndex` in `scan/internal/langphp/class_index.go` gives the full name of a class through `use` | Not needed before a slice that has a class row of PHP |
| | `locked` | `twigExtensions` in `scan/internal/langphp/twig_functions.go` reads the functions and filters that the project defines. `symfonyProjectOf` in `scan/internal/langphp/symfony_project.go` gives the owning project. The draft #788 adds two parts: `twigDeclared` in the same file reads the declarations whose name was not read, and `callWrite` refuses a function when the template imports macros | Nothing for the proof itself, once #788 is merged |
| | The packages | On `stage`, nothing. The draft #788 adds `symfonyProject.requires`: the `require` section of `composer.json`, with ranges, and only for a project that requires `symfony/framework-bundle` | **`composer.lock` is not read at all.** Slice 1 reads its `packages` and `packages-dev` lists. `config/bundles.php` is not read either: see below |
| Python | `language` | `builtin` on `pythonFlow` in `scan/internal/langpy/calls.go`: no local, no variable, no function and no import of that name | Nothing for a bare builtin |
| | `import` | `qualifiedRaw` on `pythonFlow` in `scan/internal/langpy/values.go` and `qualified` on `pythonSet` in `scan/internal/langpy/modules.go` resolve a name through the imports. A function or a variable of the project gives nothing. A local that hides the root gives nothing, unless `importedAround` finds the import | The reference uses `qualifiedRaw`: `qualified` on `pythonFlow` rewrites the request objects of Quart and Bottle to `flask.request`, which is no origin. A check of the scope for every form of a name: the open draft [#781](https://github.com/zazzcode/zazzles/pull/781) has `nameAt` in `scan/internal/langpy/settled_paths.go`. A name that only an `import *` gives is no proof. Slice 6 |
| | The packages | `pythonPackageVersion` in `scan/internal/langpy/package_versions.go` reads `requirements*.txt` with `==`, `poetry.lock` and `uv.lock`, for one package: PyYAML | A reader for any package, with the rule for PyPI names. Slice 6 |
| | `locked` | Not needed: the Python reader does not follow a filter or a global of a template | |
| Java | `language` and `import` | `resolve` on `source` in `scan/internal/langjava/source.go` gives the full class name from a single import. A wildcard import sets `wildcardImport`, and the reader then gives up at the places that need a class | Nothing for an adding row |
| | The packages | Nothing. `scan/internal` reads no `pom.xml` and no Gradle file | A crediting row of a Maven package cannot apply. Maven has no lock file, so this needs a decision first. No slice of this plan |

**The three limits of `resolvePackage`.** They matter as soon as a crediting row of an npm
package is used.

1. **It returns a range as the version.** Without a lock entry it gives the string of
   `package.json`, such as `^2.0.0`. Its comment says that a caller accepts only an exact
   `x.y.z`, and `package_manifest_test.go` expects `^2.0.0` from it. The function that answers
   `ref.Package` must give no version for anything that is not exact. Slice 5.
2. **For pnpm it knows only the direct dependencies of the project.** A package that only
   another package requires, such as `send` under `express`, is never found. A row with
   `send` in `Also` then gets no fact in a pnpm project, and the reason is `MissNotLocked`.
   Slice 6 reads the packages of the lock file for this, or states that limit.
3. **For npm it takes the copy of a package at the top of the project.** It does not look at a
   copy inside another package, such as `node_modules/express/node_modules/send`. That copy is
   the one that `express` loads, and it can have another version. So the wrong version could
   credit. Slice 6 must ask for the version as the importing package gets it: the nested copy
   first, then the one above it.

**`config/bundles.php` is not read, and slice 1 does not need it.** A bundle that is locked and
not enabled registers no function, and a page that calls such a function fails. So a credit for
it protects nothing wrongly. The file would say which of two packages registers a name, and that
case returns nothing already.

**Rules that hold for every reader.**

- Accept only the binding forms that the reader reads. Any other form gives no proof.
- A definition of the project wins: the reader reads that code, and no row applies.
- A nearer binding wins: a local, an import of another module. A parameter hides an imported
  name, unless the reader derived the class of the parameter from a registration that it read.
- The lock file and the manifest are those of the project which owns the file. When two
  projects in the repository can own it, `ref.Package` answers `false`.
- A range in the manifest is no version.
- A call whose arguments the reader cannot map to the slots of the row gets no fact and a gap at
  the call. For a kind that is about arguments, a call with an argument that the row does not
  name gets no fact either.

**Which lock files exist, and which are read today.**

| Ecosystem | Lock files and exact requirements | Read today |
| --- | --- | --- |
| `npm` | `npm-shrinkwrap.json`, `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`; an exact version in `package.json` | Yes, with three limits: `resolvePackage` in `scan/internal/langjs/package_manifest.go` gives a declared range as it is, and it finds a package inside another package neither for pnpm nor for npm |
| `composer` | `composer.lock` | No. The draft #788 reads the `require` section of `composer.json` into `symfonyProject.requires` in `scan/internal/langphp/symfony_project.go` |
| `pypi` | `requirements*.txt` with `==`, `poetry.lock`, `uv.lock` | Partly. `pythonPackageVersion` in `scan/internal/langpy/package_versions.go` opens these files and reads the version of one package, PyYAML |
| `maven` | Maven has no lock file. Gradle can write `gradle.lockfile` | No. `scan/internal` reads no `pom.xml` and no Gradle file |

## Binding in each reader

Binding is the reader's work. The table cannot do it. Each reader gets **one function** that
fills an `analysis.NameRef` for a name at a place, or says that it has no proof, and every
place that uses a fact calls it. The function reuses what the reader has.

### JavaScript and TypeScript

- **The call site.** One new method on `moduleSet` fills the reference for a callee node. It
  uses `imports`, `importModule`, `shadowed` and `bindingReassigned` for an import, and
  `unboundBuiltin` for a global. A small function over `resolvePackage` answers `ref.Package`:
  it gives a version only when that is exact
  ([the three limits](#what-each-reader-has-today)). `verifiedOutputProtection` is the first
  caller.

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
| It resolves the name | `imports["escapeHtml"]` has the module `escape-html` and the name `*`. `importModule` finds no file of the project. The name is not shadowed and not assigned again |
| The reference | `js`, `function`, module `escape-html`, symbol `default`, proof `import`, bound at the `require` line. No package |
| The lookup finds the row | One row has this module and symbol: the package `escape-html` |
| The lookup asks about the package | `ref.Package("npm", "escape-html")` gives `1.0.3` from `package.json`, through `resolvePackage`. That is inside `=1.0.3` |
| The origin | `npm`, `escape-html`, module `escape-html`, `function`, `default`, version `1.0.3`, proof `import` |
| The fact | The result is slot 0, encoded for `html_text` and `html_attribute`. The reader records the protection as it does today |
| Without proof | `const { escape } = req.app.locals; escape(x)` has no import. The reader has no proof, asks nothing, and the value keeps its gap |
| A second argument | `escapeHtml(x, y)` passes an argument that the row does not name: no fact |

What moves first is in [the slices](#slices-4-to-7), after each name is
[classified again](#moving-a-name-out-of-a-reader).

### PHP

- **The call site.** One new method on `phpFlow` fills the reference for a called function, with
  the proof `language`. One new method on `twigScope` fills it for a Twig function or filter,
  with the proof `locked`. A new reader of `composer.lock` answers `ref.Package`. It reads the
  file through the input recorder, with the limit of the JavaScript lock files, 16 MiB
  (`maxPackageFileBytes`): `readSymfonyConfig` stops at 1 MiB, which a large lock file can
  pass. The lock files of the sample have 368 KB and 386 KB. A file over the limit gives no
  version. `callWrite`
  is the first caller.

Worked example, with `twig/twig` at `v3.21.1` in `composer.lock`:

```twig
<p>{{ items|length }} results for {{ q }}</p>
```

| Step | Result |
| --- | --- |
| The reader meets the filter `length` | `callWrite` in `scan/internal/langphp/twig_write.go` (draft #788) |
| It resolves the name | `twigExtensions` has no filter `length` of the project. `twigDeclared` (draft #788) has no declaration whose name was not read |
| The reference | `php`, `template_filter`, no module, symbol `length`, proof `locked`. No package |
| The lookup finds the row | One row has this namespace and symbol: the package `twig/twig` |
| The lookup asks about the package | `ref.Package("composer", "twig/twig")` gives `3.21.1` and the entry of `composer.lock` of the project that owns the template. That is inside `>=3.21.1 <3.31.2` |
| The origin | `composer`, `twig/twig`, `template_filter`, `length`, version `3.21.1`, proof `locked`, with the line of the lock file |
| The fact | `WritesText`. The template has the `html` strategy here, so the place after the filter is the place before it. So `q` stands in HTML text, and its escaping is credited |
| Without a lock file | The row exists, and `ref.Package` has no version: `MissNoVersion`. When `composer.json` does not name the package either, it is `MissNotLocked`. In slice 1 the reader's own arm then answers as today. After slice 2, `q` is `unknown` with a gap that names the filter and the reason |
| A filter of the project | `twigExtensions` has `length`: the reader has no proof and asks nothing. The result is that of a project filter today |
| Two packages | A second locked package has a row for the filter `length`: `MissAmbiguous`, and no fact |
| Autoescaping off | `{% autoescape false %}{{ items\|length }}{% endautoescape %}`: the fact is the same, and the reader loses the place, because the engine does not escape there |

### Python

- **The call site.** One new method on `pythonFlow` fills the reference for a callee. It uses
  `qualifiedRaw`, the scope check of #781, and a version reader for any package. `pathCall` is
  the first caller.

Worked example, with `flask==3.1.3` and `werkzeug==3.1.9` in `requirements.txt`:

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
| It resolves the name | `qualifiedRaw` gives `flask.send_from_directory`. No local hides the name |
| The reference | `python`, `function`, module `flask`, symbol `send_from_directory`, proof `import`, bound at the import line. No package |
| The lookup finds the row | One row has this module and symbol: the package `flask`, and also `werkzeug` |
| The lookup asks about the packages | `ref.Package("pypi", "flask")` gives `3.1.3`, and `ref.Package("pypi", "werkzeug")` gives `3.1.9`. Both are inside their ranges |
| The fact | Slot 0 is the root, slot 1 the operand. `UPLOADS` is a constant of the file, so the reader reads it as settled, and the record gets the guard `framework_root` |
| The root is not settled | `def send(app): return send_from_directory(app.config['DIR'], …)`: the call has its fact, but the root is not settled, so the path is raw with a gap at the directory |
| The module is not the package | `import yaml; yaml.safe_load(x)` gives the module `yaml`. Its row names the package `PyYAML`, and the lookup asks about `PyYAML`. The reader never knew that name |

### Java

- **The call site.** One new method on `source` fills the reference for a receiver class from
  `resolve`, with the proof `import`. `ref.Package` is `nil`. That is enough for an adding row.

Worked example:

```java
import com.github.jknack.handlebars.Handlebars;

Template t = new Handlebars().compileInline(request.getParameter("t"));
```

| Step | Result |
| --- | --- |
| The reader meets the call | `recordOperation` in `scan/internal/langjava/invocation.go`, through `templateBinding` |
| It resolves the name | `resolve("Handlebars")` gives `com.github.jknack.handlebars.Handlebars` from the import |
| The reference | `java`, `method`, no module, symbol `com.github.jknack.handlebars.Handlebars.compileInline`, proof `import`. No package, and no function about packages |
| The lookup finds the row | One row of `render` has this symbol. The kind adds, the proof is `import`, and there is one row: it applies without a version |
| The fact | Slot 0 is the template text: the record of the kind `template_injection_candidate`, as today |
| Without proof | A class `Handlebars` of the project, or a wildcard import: no proof, and the call is recorded with a gap |

`templateBinding` in `scan/internal/langjava/template.go` (2 names) and `scriptBinding` in
`scan/internal/langjava/code.go` (2 names) become rows when a second package needs the same
kind. Java has no crediting name today. Its gain is that the first encoder or converter that
the Java reader credits is a row from the start, once a manifest is read.

## Moving a name out of a reader

**No table moves as a whole.** This is a rule of the plan, and the independent review is the
reason for it: two tables of the second version's move list did not mean what the target kind
means, and several names in the other lists were false under it.

For every name that a slice wants to move:

1. **Say what the name means today.** Read the code that consults the table, not its name.
2. **Compare it with the meaning of the kind,** in the words of [the ten kinds](#the-ten-kinds).
3. **Check it against the library or the language,** by a run where a run can decide it.
4. **A name that fits becomes a row.** The record that it credited before must still be
   credited, or the slice lists it as moving away from Protected.
5. **A name that does not fit stays where it is,** and the contract of the slice gives the
   reason. It is no failure of the slice.

**Tables that do not move in this proposal,** because they mean something that no kind means:

| Table | What it means today | Why it does not move |
| --- | --- | --- |
| `jsIndependentResults` in `scan/internal/langjs/call_effects.go` (56 names) | "This call reads no request source of its own." `independentCall` asks it for a call that already has no dependencies, so that the flow leaves out the gap `unknown_call_result`. It never drops a dependency | It is the suppression of a gap, not a fact that drops a dependency. `JSON.stringify`, `config.get` and `os.hostname` are in it. As rows of `independent` they would credit wrongly: `JSON.stringify({a: "<script>"})` keeps `<script>`. It is bound by `callResolution` already |
| `conversionCallees` in `scan/internal/langjs/document_operand_checks.go` (6 names) | "The result is no object." It is used for the operand of a document query, where an object can be an operator | No kind says that. `JSON.stringify` is in it too |
| `nativeCall` in `scan/internal/langjs/js_summary_witness.go` (10 names) | "The global of this name is called here." It is a binding check with `moduleBinds` and `cachedShadowed` | It is a part of the proof `language`, not a fact. The origin function of slice 5 replaces the check. Which of the names get a row is decided name by name |
| `phpTextFunctions` in `scan/internal/langphp/twig_given.go` (draft #788, 41 names) | "The result is text and never a `Twig\Markup` object." A value made with one of these PHP builtins counts as text, so the fields after it keep their place | No kind says that. It is the PHP sibling of `conversionCallees`. It names `md5`, `strip_tags` and `htmlspecialchars` too: slice 4 moves those names in `callValues` and leaves this list as it is. It stays a known exception |
| `phpPlainCalls` in `scan/internal/langphp/sql_facts.go` (9 occurrences) and `phpWitnessBuiltin` in `scan/internal/langphp/summary_witness.go` (13 occurrences) | The same PHP names, used for the facts of an SQL operand and for the witnesses of a helper | Each name is classified in slice 4. A name that has a row is read through the lookup there. The rest stays |

### The PHP lists, name by name

Slice 4 moves the builtins of PHP that credit. The second version moved three lists as a whole:
10 names that encode, 27 names whose result carries no content, both in `callValues` in
`scan/internal/langphp/calls.go`, and the 6 names of `PHPBuiltinContentEffect`. Each name was
checked again for this version by a run on PHP 8.6.0.

**The 10 names that encode.** 6 fit `encodes`. 4 stay.

| Name | Run on PHP 8.6.0 | Result |
| --- | --- | --- |
| `htmlspecialchars`, `htmlentities` | No `<`, no `>` and no bare `&` is left with any flag | Fit, for `html_text`. The flags are free. The reader keeps reading them for an attribute |
| `urlencode`, `rawurlencode` | `urlencode("<>&\"' /:~+")` gives `%3C%3E%26%22%27+%2F%3A%7E%2B` | Fit. One argument |
| `escapeshellarg` | It gives one quoted argument: `'a -o b'\'';x'` | Fits, for one argument of a command |
| `strip_tags` | With one argument no complete tag is left. With a second argument the named tags stay with their attributes | Fits with the first argument only, for `html_text`. A call with a second argument loses the credit that it has today. So does a call with one argument inside a quoted attribute, because the quotes stay |
| `escapeshellcmd` | `escapeshellcmd("a -o b")` gives `a -o b`: the value can add arguments | **Stays.** It does not mean what `escapeshellarg` means, and the reader gives both the same word today. No context word says "cannot start a second command" |
| `basename` | `basename("..")` gives `..` | **Stays.** It takes the last component and encodes nothing. It is a shape of a path transformation, and a row has no field for that ([slice 7](#slices-4-to-7)) |
| `realpath` | It gives the resolved path, or `false` | **Stays.** The same reason |
| `mysqli_real_escape_string` | Not run: it needs a connection | **Stays.** The reader records it as evidence and never as a protection, and its value is the second argument |

**The 27 names whose result carries no content.** 23 fit `independent`. 4 stay.

| Names | Run on PHP 8.6.0 | Result |
| --- | --- | --- |
| `intval`, `floatval`, `doubleval`, `crc32` | A number. `doubleval` is deprecated since 8.6 | Fit, class number |
| `is_numeric`, `ctype_digit`, `is_int`, `is_string`, `is_array`, `in_array`, `array_key_exists`, `is_uploaded_file`, `is_file`, `file_exists`, `is_dir` | A boolean | Fit, class boolean |
| `count`, `sizeof`, `strlen` | A number | Fit, class length |
| `md5`, `sha1`, `hash`, `hash_hmac` | Hexadecimal text. With the last argument `true`, raw bytes | Fit **without that argument only**: the row does not name it, so a call that passes it gets no fact. Such a call loses the credit that it has today |
| `password_hash` | `$2y$12$…` and `$argon2id$v=19$m=65536,t=4,p=1$…` | Fits, class digest, whose characters are letters, digits and `+ / = $ . , -` |
| `array_search` | It returns a key: `<script>` | **Stays.** It can hold the text of the array |
| `isset`, `empty` | `function isset(){}` is a syntax error | **Stay, and keep their credit.** They are syntax, like `exit`, and not in `php_builtins.txt`. A project cannot declare them, so they need no binding |
| `assert` | Not run | **Stays.** The same arm also records it as code execution |

**The 6 names of `PHPBuiltinContentEffect`.** 4 fit `carries`. 2 stay.

| Name | What it holds today | Result |
| --- | --- | --- |
| `json_decode`, `base64_decode`, `base64_encode`, `addslashes` | The first argument, and 1 to 4, 1 to 2, 1 and 1 arguments | Fit. `From` is the first argument, and the further arguments of `json_decode` and `base64_decode` are in `Free`. The protection becomes `unknown`, as `phpContentValue` does today |
| `array_shift` | The first argument, and `MutatesArgument` | **Stays** in `PHPBuiltinContentEffect`. It changes its argument, and no kind says that. It is a possible later kind |
| `strrpos` | The first argument, with 2 to 3 arguments | **Stays.** It returns a position, not content. Today it keeps the dependency with an unknown protection, which is the careful side. As a row of `independent` it would be a new credit |

**Where the two things stay that a row has no field for.**

- **Argument mutation** stays in `PHPBuiltinContentEffect`, for `array_shift`.
- **Argument counts** need no field. A row of a kind that is about arguments names the arguments
  that its check covered, in the fields of its kind and in `Free`, and a call with another
  argument gets no fact. That says what `MinArgs` and `MaxArgs` say, and it says it for every
  language.

**The count.** Slice 4 moves 33 names: 6, 23 and 4. 10 stay: 4, 4 and 2. The second version
said 43.

## The saved result, the report and the Agent

A record lists the declared facts that the reader used for it. The run says which table it
used, and how often a row was there and did not bind.

```json
{
  "declared_fact_table": {"version": 1, "sha256": "…64 hex characters…", "rows": 7, "misses": {"no_version": 2}},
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
            "version": "3.21.1", "proof": "locked",
            "locked": {"kind": "dependency_declaration", "text": "…", "span": {"file": "composer.lock"}, "sha256": "…"}
          },
          "at": {"file": "templates/list.html.twig", "start_line": 4, "end_line": 4}
        }
      ]
    }
  ]
}
```

- **What `declared_facts` of a record means.** It lists every declared fact that the reader used
  while it worked out what the record says: a protection, a guard, a dependency that is gone,
  or the place of a field. It does not say that the result rests on rows alone. For a Twig
  field the list is by render call:
  [how a row reaches the record of a Twig field](#how-a-row-reaches-the-record-of-a-twig-field).
- **What `at` means.** The call that the fact was applied to. For a Twig field it is the first
  call in the render that the row gave a fact for.
- **What `misses` means.** How often, in this run, a row was there for a name and gave no fact,
  for each reason. A lookup that finds no row at all is not counted. The field is absent when
  the count is empty, and the whole summary is absent in a scan that never asked the table.
- **Both fields are additive and optional.** The schema version stays
  ([versions](../architecture/saved-results.md#versions)). Both saved readers learn them in the
  same change: `scan/internal/analysis/saved.go` and `saved_wire.go`, and
  `agent/internal/codescan/wire_scan.go`, `wire_native.go` and `wire_report.go`.
- **The readers check structure.** An ID, a kind and a proof are present, the span is valid, and
  the digest has 64 hexadecimal characters. A kind or an ecosystem that a reader does not know
  is kept and read as not judged, as the rule for an open saved string says. Test each check
  with one changed field at a time, as `scan/cli/testdata/prefix-unread/mutations.json` does
  for another field.
- **`scan-run.json` gets no new field.** Request bytes, Finding IDs and Use IDs stay. With
  `--run-manifest` the manifest lists every observed input with a digest. A scan that reads a
  lock file through the input recorder has one more input there, and another digest of the
  inputs. That is the same for any file that a reader starts to read.
- **The members go into** `docs/scan/findings-schema.md` and
  `docs/scan/schema/zazzles.scan.findings.v4.schema.json`.
- **The views.** `scan/internal/report` shows one line for each crediting fact that a record
  lists: the package, the symbol, what the fact states and the checked range. The line comes
  from the row, so the views need no text of their own.
- **The request.** Nothing is sent. No request digest and no signature digest of
  `TestArchitectureBaseline` in `scan/cli/architecture_baseline_test.go` changes.
- **The report digest of that test.** It is taken over the whole saved report. The test takes it
  without `sensitive_fields` and `sensitive_field_entries` today, so that a change of that list
  changes no digest. The two new fields need the same: two lines in that test, which set them
  to nothing before the digest. Without them the report digest of every fixture that asks the
  table would change. With them the golden file `scan/cli/testdata/architecture-baseline.json`
  stays as it is. These two lines are an edit of an existing test, so the owner approves them
  first ([slice 1](#slice-1-the-table-the-lookup-and-the-lock-file-proof)).
- **The Agent.** It accepts the fields and shows nothing new. If a later slice lets the Agent
  show a fact, the meaning of the field goes into the installed guidance, with its reference
  file and install test
  ([reaching a target application](../standards/scan-design.md#reaching-a-target-application)).

### How a row reaches the record of a Twig field

A row of `writes` acts on a page through the place: the fields after the call keep their place.
So the record that gains is not the record of the call. It is the record of a later field. This
section says what the saved field means there and how the reference gets to that record. The
functions are those of the draft #788 at `31f505985`.

**The meaning, in one sentence.** `declared_facts` of a Twig record lists every declared fact
that the reader used in the render call in which the field got its place.

| It says | It does not say |
| --- | --- |
| If a row helped to give this field its place, the row is in the list | That the credit rests on rows alone. A page can pass `path`, which is no row, and the field is credited through the reader's own arm |
| When a row turns out to be wrong, the records that name it are all the records that it can have changed | That each row of the list was needed for this field. A field before the call, in the same render, lists the row too |

**Why the list is by render.** The place of a field depends on everything that the render
writes before it: text, earlier outputs, the body of a loop, an included template, a block of a
parent. A name can carry the result of a call to any later output: after
`{% set n = items|length %}`, the output `{{ n }}` writes what `length` returned. An exact list
would have to follow every value through every name. The render is the smallest unit for which
the list is surely complete without that.

**The mechanism: three places in two files.**

| Place | Change |
| --- | --- |
| `twigRender` in `scan/internal/langphp/twig.go` | It gets the list of the rows that gave a fact in this render: one `analysis.DeclaredFactRef` for each row, with the first call. One `twigRender` belongs to one render call, and every template of that render shares it: the included ones and the parents are read by the same `twigScope`. At `31f505985` it also holds what the reader found about includes (`unread`, `inside`), and `twigLayout` holds a pointer to it (`read`). The list is one more field beside those |
| `callWrite` in `scan/internal/langphp/twig_write.go` | When `FactFor` gives a fact, it adds the reference to `t.render` and returns the value of the fact. For `WritesText` that is `twigWrite{plain: true}`, which is what the arm returns for the same name |
| `settle` in `scan/internal/langphp/twig.go` | It runs for every field after the whole render was read and laid out. When the field has a place (`f.placed`), it adds the list of the render to `DeclaredFacts` of the record, each row once, sorted by its ID |

**What the reference does not pass through.** That is the point of this form.

| Not touched | Why it matters |
| --- | --- |
| `twigWrite` and `twigCombined` in `twig_write.go` | `twigFrame.end` in `scan/internal/langphp/twig_template.go` compares two `twigWrite` values with `!=`, to see whether the body of a tag changed a name. A list of rows in `twigWrite` would not compile as a slice. With any other type a name would count as changed when only its rows differ, and after the tag the name would be unknown: a status would change |
| The data of a name: `set`, `loop`, `with`, `open`, `branch`, `close` and `forget` in `twig_template.go` | A name carries no rows. The render has them |
| `twigLayout.output`, and the copies of a layout in `loop`, `block` and `other`, in `scan/internal/langphp/twig_layout.go` | The rows are not a part of the layout state. A copy that is thrown away loses nothing |
| The loop memo `p.after` in `twig_layout.go` | It is keyed by the place before a loop and returns the place after it. It returns nothing about rows, and it need not: on a second walk of the loop the rows are already with the render |
| `twigField` | Only `placed` is read |

**The rules.**

- **Several rows.** Each row once, sorted by its ID.
- **A name that is no row on the same page.** The list has the rows only. It never says that
  the credit rests on rows alone. The number of credits that rest on a spelling comes from arm
  T of [the trial](#the-trial), not from this field.
- **Two renders of one template in one action.** They share one record. Each render adds its
  rows, and a row that both used stands once.
- **A field without a place, and a render of one block,** which has no layout: no entry.
- **The bound.** A record has at most one entry for each row that the reader can bind: seven in
  slice 1.
- **No status can change.** For the seven names the fact and the arm give the same value.

**The ways that were weighed and not chosen.**

| Way | Why not |
| --- | --- |
| A field on `twigWrite` | The comparison in `twigFrame.end`, as above |
| A set that the layout carries beside the place, united where layouts join | It needs the rows of each output. An output that reads a name needs the rows behind the name, so the data of a name would have to carry rows through `open`, `branch`, `close`, `forget` and `loop`. Without that, the set of the layout is no more exact than the list of the render. With it, six places must unite sets: `output`, `other`, `block`, both walks of `loop` and the memo entry. One that is forgotten loses a row, and no test of today would fail |
| Only in the report, by template | It is simpler still. It loses the link from a row to the records, and that link is what the field is for. It is the fallback if a review finds the list by render wrong |

**Acceptance cases.** Each is a project that the test writes inline, as `twigPageReport` does,
with a `/composer.lock` that has `twig/twig` inside the range. `q` is a request value. In cases 2 to 6 the result of `q` must be the result of the
commit before: read it there, and write it into the test. By reading, it is `encoded` in
`html_text` in all of them.

| # | Page | Expected |
| ---: | --- | --- |
| 1 | `{{ items\|length }}<p>{{ q }}</p>` | The record of `q` has one entry, for `length` |
| 2 | A name: `{% set n = items\|length %}{{ n }}<p>{{ q }}</p>` | The same |
| 3 | A loop: `{% for i in rows %}{{ i\|length }}{% endfor %}<p>{{ q }}</p>` | The same |
| 4 | An include: the page is `{% include 'part.html.twig' %}<p>{{ q }}</p>`, and the part is `{{ items\|length }}` | The same |
| 5 | Two renders of the page of case 1 in one action | One record with two paths and one entry |
| 6 | A block of a parent: the page extends a parent and fills its block with `{{ items\|length }}`, and the parent has `<p>{{ q }}</p>` after the block | The record of `q` in the parent has the entry |
| 7 | A name that is no row: `{{ path('home') }}{{ items\|length }}<p>{{ q }}</p>` | `q` is `encoded` as before. The entry names `length` and nothing else |
| 8 | A field before the call: `<p>{{ q }}</p>{{ items\|length }}` | The record of `q` has the entry too. This fixes the meaning "by render" in a test |
| 9 | Two rows: `{{ items\|length }}{{ day\|date('Y') }}<p>{{ q }}</p>` | Two entries, sorted |
| 10 | No place: `{% autoescape false %}{{ items\|length }}{% endautoescape %}<p>{{ q }}</p>` | `q` is `unknown` as before, and has no entry |

## The tests

| Test | What it shows | Where |
| --- | --- | --- |
| `TestDeclaredFactsValid` | Every rule of [what a row may not hold](#what-a-row-may-not-hold) | `scan/internal/analysispacks`, in CI |
| `TestDeclaredFactsCount` | The number of rows for each kind and language group | The same |
| `TestDeclaredFactsDocCurrent` | The page `docs/scan/declared-facts.md` is what the rows generate | The same, as `TestProtectionFormsDocCurrent` does today |
| `TestDeclaredFactsExportCurrent` | `testdata/declared-facts.json` is what the rows generate | The same |
| The test of the lookup | Each step of [what the lookup does](#what-the-lookup-does), with rows of the test: one row, two packages with a row, a version outside the range, a second package outside its range, each reason for nothing | The same |
| The conformance test of each reader | For each row that the reader can bind, three generated programs: the name bound, the name defined by the project, the same spelling from another origin | One test in each of `langjs`, `langphp`, `langpy`, `langjava`, each reading `factstest` |
| One program for each kind in each reader | The same kind gives the same saved facts in every language | The same tests |
| Off and on | No record is lost. Each record that moves toward Protected is listed | CI for fixtures. By hand for samples ([how to compare](../learnings/detection-generalization/experiment-method.md#compare-with-the-change-off-and-on)) |
| The check against the real library | The content of a crediting row is true for the checked versions | `tools/factcheck/`, see below |

**The conformance table.** `scan/internal/analysispacks/factstest` is a test helper, as
`internal/sensitivefields/fieldstest` is. It holds one generator for each reader and namespace.
A generator takes a row and returns three small projects:

| Program | Expected |
| --- | --- |
| **Bound.** The name is imported from the module of the row, or is the language's own, or has no import, and the lock file of the project has the package at a version inside the range | The record has the row in `declared_facts` |
| **Project.** The project defines a function, a class or a filter with the same name | No declared fact. The project's code is read |
| **Other.** The same spelling comes from another module, a parameter or a local, or the lock file has another package | No declared fact, and a gap or `unknown` |

Every reader's test asks `factstest` for the rows of its group and runs the three programs of
each. A new row is tested without a new test. A reader that cannot bind a namespace yet fails
the test for the first row of it, and that is the signal to build the binding first.

**The generated page.** `docs/scan/declared-facts.md` is written by
`go test ./scan/internal/analysispacks -run TestDeclaredFactsDocCurrent -update`. The flag
`-update` exists in that package's tests. The page has one section for each language group and
package. For each row it shows: the symbol and its namespace, the module, the kind and its
meaning in one sentence, the fields of the kind in words ("the result is argument 1, encoded
for HTML text"), whether the row adds or credits, the checked versions, the other packages it
rests on, the source, the date and kind of the check, and the limit. It starts with the digest
of the table. It is the page for a person who knows a library and not Go: they read it, and
they correct a row by an issue or a pull request.

**The JSON export.** `scan/internal/analysispacks/testdata/declared-facts.json` holds every row
with the saved words of its fields. `TestDeclaredFactsExportCurrent` fails when it is stale and
rewrites it under `-update`. The checks in PHP, Node and Python read this file, so they never
parse Go.

**The check against the real library.** One small script for each ecosystem under
`tools/factcheck/` reads the export and checks each crediting row of its ecosystem:

| Kind | The property that the script checks |
| --- | --- |
| `carries` | A marker in every argument that is not in `From` never appears in the result |
| `encodes` | Nothing in the result can leave the named context, for every value of the arguments in `Free`. For an encoder: no character that can leave it is left. For a sanitizer: no tag is left. `strip_tags("x < y")` keeps the `<`, and that is no tag |
| `independent` | The result has only the characters of its class, for every value of the arguments in `Free` |
| `writes`, `WritesText` | Against the real engine with the `html` strategy: the HTML parser is in the same state after the output. The registration has no `is_safe` option for `html` |
| `writes`, `WritesBalancedMarkup` | Against the real engine, in HTML text: the HTML parser is in the same state after the output |
| `contains` | An operand that leaves the root is refused |
| `settled` | The value is the same in two calls and takes no argument |
| `stops` | The statement after the call does not run |

- **Language rows run offline,** where the interpreter is on the machine: `php`, `node`,
  `python3`. The script exits with a clear message when the interpreter is missing.
- **Package rows need the package.** Installing it is a download, which needs the owner's word.
  The script takes the path of a directory that has the package, and it never installs one. On
  2026-12-27 these were on the computer where this plan was written: two `vendor/` folders of a
  Symfony sample with `twig/twig` 3.21.1 and 3.31.1 and `symfony/twig-bridge` 6.4.22 and
  6.4.51, a Python environment with `flask` 3.1.3, `werkzeug` 3.1.9 and `markupsafe` 2.1.1, and
  a Node project with a pnpm store.
- **The scripts are not part of `go test`.** `TestDeclaredFactsValid` checks that every crediting
  row has a recorded check. The script is how that record is made.

**Mutation checks.** Before the review of a slice, take out each condition below once, see the
named test fail for that reason, and put it back. Record the list in the pull request.

| Condition | Where |
| --- | --- |
| The proof is required, and a row of a package does not accept the proof `language` | `FactFor` |
| With the proof `locked`, the package must be locked or required | `FactFor` |
| Exactly one package of the project may have a row for the name | `FactFor` |
| The version is required for a crediting row of a package | `FactFor` |
| The version is inside the range | `FactFor` |
| Each package in `Also` is inside its range, and one with `IfLocked` is checked only in a project that has it | `FactFor` |
| A definition of the project wins | The origin function of each reader |
| A nearer binding wins | The origin function of each reader |
| The lock file is that of the owning project | The function that answers `ref.Package` |
| The arguments map to the slots, and an argument that the row does not name gives no fact | The place that applies the fact, from slice 4 |
| The reader keeps the place after `WritesText` only with the `html` strategy | `twigLayout.output` |
| The rows of a render reach only a record whose field has a place | `settle` |
| The reader's arm answers when the lookup gives nothing | `callWrite`, in slice 1 only |

**Generated comparisons.** A test that generates programs or pages hashes each one and asserts
the number of different ones. State that number in the pull request, not the number of runs.

## The slices

**Superseded 2026-12-28** as an order and as scope. The
[mapping of these slices to the plan's deliverables](unread-code-facts.md#the-first-slice-and-the-trial) is in the
proposal. The [contracts](../specifications/initiatives/scan-declared-facts/index.md#specifications)
cite the detail below for the parts that they keep.

Each slice can be built, reviewed and judged alone. Each one needs its own implementation
contract in the initiative's directory, with the five questions answered and every
language-specific conditional justified
([the contract rule](../standards/spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles)).

The last two columns say what a slice does for an issue, in the issue's own expected results.
"Part of" means that the issue stays open after the slice.

| # | Slice | Kinds | Reader | Issue or pull request | What remains for it |
| ---: | --- | --- | --- | --- | --- |
| 1 | The table, the lookup and the lock-file proof | `writes` | PHP | Part of the need of [#788](https://github.com/zazzcode/zazzles/pull/788): a place for a name of a package, with its source and its check | The two Encore names, and the reader's own list |
| 2 | The Twig names leave the reader | `writes` | PHP | None. It carries out the owner's decision on a project without a lock file | Nothing |
| 3 | The two Encore rows | `writes` | PHP | The open need of #788 | Nothing, when the check against the bundle passes |
| 4 | The builtins of PHP that credit | `encodes`, `independent`, `carries` | PHP | [#809](https://github.com/zazzcode/zazzles/issues/809). It closes the issue only when all rows of the issue's table give the expected result | The names that stay in the reader, each with a possible issue of its own |
| 5 | The trusted names of JavaScript | `encodes`, `independent`, `carries`, `settled` | JavaScript and TypeScript | Part of [#808](https://github.com/zazzcode/zazzles/issues/808): 5 of its 12 rows, and 2 more by a condition | Rows 5 and 10 go to slice 7. Rows 7, 8 and 11 are in no slice of this plan |
| 6 | The roots that a framework enforces | `contains`, `settled`, `stops` | Python, then JavaScript | Part of [#818](https://github.com/zazzcode/zazzles/issues/818): its first form at most. It does not repair [#821](https://github.com/zazzcode/zazzles/issues/821) | The four other forms of #818 are reading of the project's code. The repair of #821 is in the shared classifier |
| 7 | The shared table of path transformations | To decide: a row has no field for it yet | The shared core | Rows 5 and 10 of #808 | Nothing of those two rows |
| Later | Trusted markup, render slots, operations | `trusted_markup`, `render`, `operation` | All | They add records. Each needs its own measurement | |

**Which slices touch an existing test.** Slice 1 needs two lines in one existing test, and no
expectation changes. Slice 3 changes two existing tests. For slice 2 no change is known. Each
is said in its slice, with the owner's decision that it needs.

### Slice 1: the table, the lookup and the lock-file proof

**It starts when [#788](https://github.com/zazzcode/zazzles/pull/788) and
[#856](https://github.com/zazzcode/zazzles/pull/856) are both merged.** #788 is the Twig reader
that this slice builds on, and #788 alone fails `TestSymfonyCoverageTwig` and
`TestArchitectureBaseline`: #856 has the approved expectations. If #788 changed in its review,
read the cited functions again first
([what was checked](#declared-facts-implementation-plan)).

The slice can be built and judged with what is on the computer where this plan was written.
**It changes no status, no fixture and no expectation.**

**The idea.** `callWrite` asks the table first. Where a row binds, the fact comes from the row,
and the records of the render name it. Where no row binds, the arms of `callWrite` answer
exactly as they do in #788. For the seven names the fact and the arm give the same value, so
the result of every page is the same as before. The slice adds the proof.

**Why the reader's arm stays in this slice.** For one reason only. A project without a lock
file, or with a version outside the checked range, has credits through these seven names today.
Without the arm it would lose them. Whether that is acceptable is the owner's decision on locked
versions (decisions 3 and 7 of the proposal), and the owner should make it with a count. This
slice gives the count. No existing
test is the reason: see [slice 2](#slice-2-the-twig-names-leave-the-reader).

**Scope.**

- The types of [the types](#the-types) that the seven rows use: `DeclaredFact` with `Ecosystem`,
  `Package`, `Versions`, `Also`, `Namespace`, `Symbol`, `Kind`, `Output`, `Source`, `Check` and
  `Limit`; `FactPackage`; `FactKind` with `FactWrites`; `WritesOutput` with `WritesText`;
  `FactMiss`; `FactFor`; the digest. Not built yet, because no row of the slice uses them:
  every other kind, `Module`, `Free` and `WritesBalancedMarkup`.
- `analysis.NameRef`, `analysis.LockedPackage`, `analysis.NameOrigin`, `analysis.PackageAt`,
  `analysis.DeclaredFactRef`, `analysis.DeclaredFactTable` with its count of misses, and the
  two saved fields.
- In `langphp`: a reader of `composer.lock` that gives the version of a package for the project
  that owns a file, from its `packages` and `packages-dev` lists; one method on `twigScope`
  that fills the reference for a Twig function or filter; `callWrite` asks `FactFor` before
  its own arms; `twigRender` keeps the rows of the render, and `settle` writes them to the
  records ([how a row reaches the record](#how-a-row-reaches-the-record-of-a-twig-field)).
- The rows: seven names, each with `WritesText`. Each was checked at two versions on this
  computer: the declared return type, the registration, and for the four filters a render.

| Package | Checked versions | Names |
| --- | --- | --- |
| `twig/twig` | 3.21.1 and 3.31.1 | The filters `date`, `length`, `number_format`, `url_encode` |
| `symfony/twig-bridge` | 6.4.22 and 6.4.51 | The functions `asset`, `absolute_url`, `csrf_token`. For `csrf_token` also `symfony/form`, 6.4.22 and 6.4.52, in a project that has it |

- The generated page, the export, `factstest` with the generator for Twig functions and filters,
  the conformance test of `langphp`, and the script for `writes` under `tools/factcheck/`.
- New test projects of the slice's own, with a `composer.lock`. **They are written inline in the
  tests,** as `twigPageReport` in `scan/internal/langphp/twig_emitted_html_test.go` writes its
  projects: a name that starts with a slash is a file of the project, so `/composer.lock` is
  one more entry. No directory is added under `scan/internal/langphp/testdata`.
  `architectureFixtures` in `scan/cli/architecture_baseline_test.go` takes every directory
  there, and every one under `testdata/symfony`, as a fixture of `TestArchitectureBaseline`. A
  new directory would add a fixture to its golden file, which must stay as it is. A new test
  project is new coverage. It is no change of an existing test.
- The standard `declared-facts.md` with its list of known exceptions, and the
  [changes to the other documents](#proposed-wording-for-standards-and-architecture-documents).

**Out of scope, and why.**

| Not in the slice | Why |
| --- | --- |
| The two Encore names in `twigMarkupFunctions` | Their check needs the bundle, which is not on this computer, and their tests use a `composer.json` without a lock file. They stay exactly as #788 has them. Slice 3 |
| Removing the seven names from the arm "always a string or a number" of `callWrite` | A project without a lock file would lose credits that it has today. Slice 2, after the owner's decision |
| The functions `path` and `url` | The check refused them: the engine does not escape them in the common case, and the URL generator writes the base URL and the host as they are. They stay in the arm |
| The function `date` | The check refused it: it returns a date object. It stays in the arm |
| `raw`, `e` and `escape` | They are the language of Twig |
| The 18 names of `callWrite` whose output is that of their arguments (`upper`, `first`, `join` and the others) | They are of the kind `carries`, which slice 4 builds for another consumer. They stay until a slice decides them |
| Every other reader | |

**Files.**

| File | Change |
| --- | --- |
| `scan/internal/analysispacks/declared_facts.go`, `declared_facts_php.go`, `declared_facts_test.go`, `factstest/`, `testdata/declared-facts.json` | New |
| `scan/internal/analysis/analysis.go`, a new file for the reference and the origin, `saved.go`, `saved_wire.go` | The types and the two fields |
| `scan/internal/langphp/twig_write.go` | `callWrite` asks the lookup first |
| `scan/internal/langphp/twig.go` | `twigRender` keeps the rows of a render, and `settle` writes them to the records |
| `scan/internal/langphp/`: a new file for the reader of `composer.lock`, and a new test file with its projects written inline. No new directory under `testdata/` | The lock file, and the tests of the slice |
| `scan/internal/pipeline/pipeline.go` | Attach the table summary, beside the sensitive field summary |
| `scan/internal/report/` | One line in the HTML and text views |
| `agent/internal/codescan/wire_scan.go`, `wire_native.go`, `wire_report.go` | Accept and check the two fields |
| `scan/cli/architecture_baseline_test.go` | Two lines: the report digest is taken without the two new fields. The golden file does not change. **This is an edit of an existing test, and the owner approves it first** |
| `tools/factcheck/` | The script for `writes` |
| `docs/scan/declared-facts.md`, `docs/scan/README.md`, `docs/scan/findings-schema.md`, `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/detection-capabilities/twig.md` | The page, its link, the members, which Twig names are rows |
| `.zazz/standards/` and `.zazz/architecture/` | The proposed wording |
| `.zazz/specifications/initiatives/declared-facts/` and the specification index | The plan, moved, and the contract of the slice |

`twig_layout.go`, `twig_template.go` and `twig_expr.go` do not change.

**The one edit of an existing test.** `TestArchitectureBaseline` takes a digest over the whole
saved report of every fixture. It takes it without `sensitive_fields` and
`sensitive_field_entries`. The two new fields need the same two lines. Without them, the report
digest of each fixture that asks the table would change in the golden file: by reading, those
are `symfony/coverage` and `symfony/twig`, whose pages call `asset` and the filter `date`. With
them, no byte of the golden file changes. The rule for existing tests holds for these two lines
too ([protect existing tests](../standards/testing.md#protect-existing-tests-during-a-repair)):
the owner approves them before the slice starts, with decision 6 of the proposal. If the
owner says no, the slice regenerates nothing and stops: it then needs a decision on how the
table is saved.

**Acceptance criteria.** Each one is a test. "As before" means the result of the commit before
the slice.

1. A Symfony project, written inline in the test, whose `composer.lock` lists `twig/twig` at a
   version inside the range,
   with the page `{{ items|length }}<p>{{ q }}</p>`: the record of `q` has the context
   `html_text`, the protection `encoded`, and one entry in `declared_facts` with the ID of the
   row, the proof `locked`, the version and the line of the lock file.
2. The same project with a filter `length` that the project declares: no entry. The result is
   as before.
3. The same project without `composer.lock`: no entry. The result is as before: `encoded` in
   `html_text`, from the reader's arm. `misses` of the run summary counts the lookup under its
   reason.
4. The same project with a version outside the range: no entry. The result is as before, and
   `misses` has `outside_range`.
5. Two Composer projects in one repository, and only the other one lists the package: no entry.
6. A template that imports macros and calls a function with the name of a row: no entry, and
   `unknown` as before.
7. The page `{% autoescape false %}{{ items|length }}{% endautoescape %}<p>{{ q }}</p>`: `q`
   stands after the end tag, so the engine escapes it. It is `unknown`, as before, and has no
   entry: the reader keeps the place after `WritesText` only with the `html` strategy, and the
   filter stands where autoescaping is off.
8. A page with `path`, `url` or the function `date` before a field: the result is as before, and
   no entry names them.
9. The cases 2 to 10 of
   [how a row reaches the record](#how-a-row-reaches-the-record-of-a-twig-field): a name, a
   loop, an include, two renders, a block of a parent, a name that is no row, a field before
   the call, two rows, and a field without a place.
10. `csrf_token` in a project whose lock file has `symfony/form` outside its range: no entry. In
    a project without `symfony/form`: the entry is there.
11. The lookup alone, with rows of the test: two locked packages with a row for one name give
    nothing and the reason `MissAmbiguous`. Each other reason has one case.
12. Both saved readers accept a report with the two fields. Each refuses a report in which one
    field of an entry is made invalid, one field at a time.
13. `TestArchitectureBaseline` passes with its golden file unchanged, and no request digest
    differs from the commit before.
14. `TestDeclaredFactsValid`, `TestDeclaredFactsCount`, `TestDeclaredFactsDocCurrent` and
    `TestDeclaredFactsExportCurrent` pass.
15. Each [mutation check](#the-tests) of the slice fails its named test. Two of them are tests
    of this slice, and both fail for the stated reason. Without the lookup, the test of
    criterion 1 fails: the entry is missing. Without the seven names in the reader's arm, the
    test of criterion 3 fails: `q` is `unknown` in a project without a lock file.
16. Every existing test passes. The only edit of an existing test file is the two lines in
    `architecture_baseline_test.go`. No directory is added under a tree that
    `architectureFixtures` reads, so the golden file has no new fixture.

**What must not change.**

- Every existing test, helper, fixture and expected output, apart from those two lines.
- The status, the context, the protection and the gaps of every record, on every fixture and
  sample. The only new content of a saved report is the two fields.
- `twigMarkupFunctions` and the arms of `callWrite`.
- Request bytes, Finding IDs and Use IDs. `scan-run.json` gets no new field. With
  `--run-manifest` its list of inputs has `composer.lock`, where a project has one.
- Every other reader, and every other name in the PHP reader.

**Measurement, before and after.** Offline. "Arm off" is a local change that is not committed:
the arm "always a string or a number" answers nothing for the seven names. The numbers of
`stage` and of #788 are measurements that #788 states. Every "expected" is an expectation of
this plan.

| Sample | Count | Expected |
| --- | --- | --- |
| vuln-symfony as it is | Escaped Twig fields that are `encoded` and that are `unknown`; raw fields; records; records with an entry | As #788: 0 of 15 `encoded`, 3 raw, 22 records. No entry, because the place is lost at the Encore call in the head of the base template, before every field |
| A copy whose `composer.json` requires the Encore bundle | The same. And with the arm off: the credits that are lost | As #788: 2 of 15 `encoded`, the first field of two pages. The sample uses `path` 29 times, the filter `date` 4 times and `asset` 3 times, and `path` is no row. State before the run how many of the 2 are lost with the arm off |
| The new test projects | Credits with an entry | Each credit of a render that used one of the seven names has its entry |
| A second Symfony application that was not read while the slice was built | The same as for the copy | Stated before the run |
| Generated pages against the real Twig, with the arm off | Credits at a wrong place; raw records that changed; the number of different pages | 0 wrong credits, 0 changed raw records |
| Every fixture of `langphp` | Records that differ from the commit before | None |
| Every run | The misses, by reason | Printed, one line for each |

The number of credits that are lost with the arm off is what the owner needs for the decision
on slice 2. The comparison with the real Twig of the reviews of #788 was made with scripts
outside the repository. This slice writes its own under `tools/factcheck/`.

**What the slice does and does not do.**

| For | It does | It does not |
| --- | --- | --- |
| #788 | It builds the place where a name of a package stands with its source and its check | It does not move the two Encore names. They stay bound by `composer.json`, with no version and no recorded check |
| vuln-symfony | It shows that nothing changes | It credits no field. Its 15 escaped fields stay `unknown` |
| A project with a lock file | The records of a render that used one of the seven names name the row | It gives no new credit |
| A project without a lock file | The run summary counts the misses | It takes no credit away. That is slice 2 |

**Stop and ask the owner when:**

- a status, a context, a protection or a gap differs from the commit before;
- an existing test fails, or an existing test, fixture or expectation would have to change,
  beyond the two approved lines;
- a check needs a package that is not on the computer, because installing it is a download;
- the reference needs more than the two lists of `composer.lock`, such as `config/bundles.php`;
- a third review finds one more form of the same problem.

### Slice 2: the Twig names leave the reader

**It starts only after the owner decided it, with the count of slice 1.** That is decision 7
of the proposal.

- *Scope.* The seven names of slice 1 leave the arm "always a string or a number" of
  `callWrite`. After that, a page of a project without a lock file, or with a version outside
  the range, loses the place after such a call: the fields after it are `unknown`. `path`,
  `url` and the function `date` stay in the arm.
- *The gap.* A field gets a gap with the name and the reason only when the call is the first
  place where the page loses a place that was known before. A field whose place was lost
  earlier keeps its record as it is. So a record changes only where a credit changes.
- *What the owner decides first.* Whether a project without a lock file loses these credits.
  The count of slice 1 says how many, on each sample.
- *Why slices 1 and 2 are two slices.* The count and the owner's decision lie between them.
  Slice 1 takes nothing away, so it can merge without that decision. Slice 2 is a few lines,
  and it is the first change of this plan that moves records away from Protected. If the owner
  decides before slice 1 that the loss is acceptable without a count, the two can be one pull
  request, and then its measurement is that of slice 2.
- *No existing expectation is known to change.* The tests and fixtures of `scan/` on the branch
  of #856 at `f4b347c5c` use one of the seven names at three places. That was read. It was not
  run.

| Use | Where | Why nothing changes, by reading |
| --- | --- | --- |
| `{{ asset('uploads/' ~ q) }}` in line 2 of `templates/tw.html.twig` | The fixture `testdata/symfony/coverage`, read by `TestSymfonyCoverageTwig` and by `TestArchitectureBaseline` | Line 1 is `{{ q ? q\|raw : 'none' }}`. Under #788 the place is lost there, before `asset`. #856 has the expectations of the lines after it: `unknown` in the context `unknown` |
| `{{ asset('uploads/' ~ q) }}` as the only field of a page | `TestTwigFieldAlone` in `scan/internal/langphp/twig_fields_test.go` | The place of a field does not depend on what the field itself writes |
| `{{ 'now'\|date('Y') }}{{ mystery('x') }}` in `templates/tw11.html.twig` | The fixture `testdata/symfony/twig`, read by `TestTwigOutput` in `scan/internal/langphp/twig_output_test.go` | The test expects no record for this page |

- *The first step of the slice is to run it.* Take the seven names out of the arm, and run
  `go test ./scan/...`. If an existing test changes all the same, the slice stops, and the
  change gets its own draft with the test change alert, as #856 did
  ([protect existing tests](../standards/testing.md#protect-existing-tests-during-a-repair)).
- *New cases* are written inline in the tests, as in slice 1. No directory is added under
  `testdata/`.
- *Acceptance.* The test projects of slice 1 keep their results, except those of its criteria 3
  and 4: a project without a lock file, and a version outside the range, now give `unknown`
  with the gap. Those two tests state the behavior that this slice changes. Their change is a
  part of the owner's decision on this slice, and the pull request carries the test change
  alert for them. No record is lost.
- *Measurement.* The records that leave Protected, one by one. They are the count of slice 1.
  None moves toward Protected.

### Slice 3: the two Encore rows

**It needs two things that only the owner can give:** decisions 9 and 8 of the proposal.

1. **The source of `symfony/webpack-encore-bundle`.** No copy is on the computer where this plan
   was written: none under the development folders and none in the Composer caches. Getting it
   is a download. Without it the two rows have no check, and `TestDeclaredFactsValid` refuses
   them.
2. **A change of two existing tests.** The two names are bound today by a `composer.json` with a
   range. As rows they need a locked version. The numbers are of #788 at `31f505985`.

| Test | What it has today | What would change |
| --- | --- | --- |
| `TestTwigMarkupFunctions` in `scan/internal/langphp/twig_known_test.go` | 24 of its 29 cases pass `twigEncoreComposer`: a `composer.json` that requires `symfony/webpack-encore-bundle` at `^2.1`, with no lock file. 6 of them expect a credit: "in text", "without autoescaping", "escaped", "other function of the project", "filter of the project with the name" and "filter class derived from the one of Twig" | The files of the test get a `composer.lock` that lists the bundle at a checked version. Without it the 6 cases would have to expect no credit |
| `TestTwigGeneratedPages` in `scan/internal/langphp/twig_generated_test.go` | `generatedTwigUses` gives every one of its 800 pages `twigEncoreComposer`, two of the known pieces call the Encore functions, and the test needs at least 200 credited outputs | The same lock file in the files of the test. Without it the pages with those pieces lose credits. Whether the count stays above 200 was not run |

- *Scope.* Two rows of `symfony/webpack-encore-bundle` with `WritesBalancedMarkup`, checked
  against the bundle at both ends of a range. The lock file of the two tests is one more inline
  entry in their files, and new cases are inline too: no directory under `testdata/`. `WritesOutput` gets its second value.
  `twigMarkupFunctions` is removed. The draft with the test change comes first, and the owner
  approves its scope before any edit.
- *Acceptance.* A function of the Encore bundle in HTML text keeps the place. In an attribute,
  a script, a title or a tag the place is lost. With another strategy than `html` or off the
  place is lost. Without a lock file there is no fact.
- *Acceptance on the sample.* vuln-symfony is a target of this slice: report the count of
  credited escaped fields before and after, with the reason for each field that still has
  none ([the sample as a target](#the-sample-vuln-symfony-as-a-target)).
- *Until this slice,* the two names stay as #788 has them.

### The sample vuln-symfony as a target

The owner asked whether the table brings the Twig credit on this sample back to what it was. This
section is the worked case, and a target for the session that builds slice 3 and for
[#864](https://github.com/zazzcode/zazzles/issues/864). The sample has 15 escaped Twig fields
and 3 raw ones, in 22 records. No record is lost in any state, and raw stays raw.

| State | Escaped fields that keep their credit | Measured or expected |
| --- | --- | --- |
| `stage` | 15 of 15, without checking the place. That is the defect of [#785](https://github.com/zazzcode/zazzles/issues/785) | Measured, stated by #788 and #864 |
| #788, the sample as it is | 0 of 15. The base template calls `encore_entry_script_tags`, and `composer.json` does not require `symfony/webpack-encore-bundle`. So the function is not proven, and nothing after it has a place | Measured, stated by #788 |
| #788, a copy that requires the package | 2 of 15: the first field of two pages. The owner accepted this cost on 2026-12-27: "accept the cost for #788, file the declared-types issue" | Measured, stated by #788 |
| Slices 1 and 2 | The same as #788, in both forms of the sample | Expected |
| Slice 3, the sample as it is | 0 of 15. The package is not declared, so the credit is rightly withheld | Expected |
| Slice 3, a copy that requires and locks the package at a checked version | 2 of 15 | Expected |
| #864 as well, on that copy | About 9 of 15: the count that #788 had on such a copy before its rule for PHP values | Expected, not measured. #864 itself promises no number |

**Three causes, and what repairs each.**

| # | Cause on this sample | Repaired by | What the table does and does not do |
| ---: | --- | --- | --- |
| 1 | The Encore function in the head of the base template is not read. Nothing after it has a place | The checked rows for the Encore functions, in slice 3, once the lock file of the project proves the package | It gives the fields after the function their place back, as far as cause 2 allows: 2 of 15, by the measurement of #788. In the sample as it is, it gives nothing, and that is right. The sample, or a copy, must declare and lock the package |
| 2 | 13 fields come after another field of an entity, or stand in a loop with one. For 7 of them it is the only cause. Twig does not escape a `Twig\Markup` object, and the reader counts a PHP value as text only when it read every mention of it. A getter of an entity is a method of the project that is not read that far | **Not a row.** [#864](https://github.com/zazzcode/zazzles/issues/864) reads the project's own declarations: a value with a declared scalar type can never be a `Markup` object | Only one thing: the class `Twig\Markup` is declared once as trusted markup, so that the reader of #864 does not write the class name into its code. That row is in the example rows of `declared_facts_php.go` in this plan, as a row of `trusted_markup`. It is an adding row and needs no version. No numbered slice builds it: it lands with #864 if #864 is built after slice 1, and with the later slice for `trusted_markup` otherwise |
| 3 | Other output that is not read, on ordinary Symfony pages | Rows, where a check allows it | See the next table. The sample itself uses none of the first three |

**Other unread output that a row could decide.**

| Name | Package | What it could be | The check that it needs |
| --- | --- | --- | --- |
| `importmap()` | `symfony/twig-bridge`, registered as safe for `html`. The markup comes from `symfony/asset-mapper` | A row of `WritesBalancedMarkup`, with `symfony/asset-mapper` in `Also` | The source of `symfony/asset-mapper`, which is not on this computer: every output is complete elements |
| `form_widget`, `form_row`, `form_label`, `form_errors`, `form_help`, `form_rest`, `form` | `symfony/twig-bridge`, registered as safe for `html`. They render blocks of a form theme | A row of `WritesBalancedMarkup` only for the theme of the bridge. A project can set its own form theme, and that is code of the project | A render against the real bridge with its own theme. And the reader must prove that the project sets no theme of its own |
| `form_start`, `form_end` | The same | No row. One opens a `form` element, and the other closes it. No value of `writes` says that | A new value, or reading of the pair |
| `path`, `url` | `symfony/twig-bridge`, with `symfony/routing` | A row of `WritesText`, with `symfony/routing` in `Also` | Where the base URL and the host of the request context come from, in `symfony/http-foundation`. A run showed that the URL generator writes both as they are |

**Where the 9 comes from.** Before its rule for PHP values, #788 credited 9 of 15 on a copy
with the Encore package. Its specification at `914c77471` names the causes of the other 6.
The rule for PHP values then took 7 of the 9 away, and #864 is the repair for that rule. So
the expectation with #864 is those 9 again.

**The other 6 fields have causes of their own.** #788 said so when it still credited 9. Neither
a row nor a declared type repairs them.

| Fields | Cause | What would repair it | Could a row decide it? |
| ---: | --- | --- | --- |
| 2 | They stand in a loop with output that can be markup: `{{ comment.content \| raw }}`, a stored raw value, and `template_from_string(…)`, in `blog/post.html.twig` | Nothing should. A stored raw value can write `<script>`, and then the next field of the loop stands in a script | No. The caution is right. `stage` credits these fields, and that credit is rightly withheld |
| 2 | They stand in a loop with a field between the attributes of a tag | [#832](https://github.com/zazzcode/zazzles/issues/832), a rule of the shared walk | No. It is reading of the page |
| 1 | It comes after flash messages, which can be `Markup` objects | Reading what the project puts into the flash messages. No issue has this yet | No. It is code of the project |
| 1 | It comes after a raw output of a name that this render call does not give | Reading that no render call gives the name. No issue has this yet | No. It is code of the project |

**The answer to the owner's question.** No. The table and #864 together are expected to bring
the sample back to the 9 of 15 of the earlier #788, not to the 15 of `stage`. The table alone
gives at most 2 of 15, and only when the sample declares and locks the package: the rows
replace the list of #788 and add no credit. Those 9 each have a checked place. That is what
is better than `stage`: no credit without a known place. What is fewer is the count: `stage`
credits 15, and at least the credit in the loop with the raw stored value is rightly withheld.
Every number after slice 3 is an expectation, not a measurement.

**As an acceptance target.** For slice 3 and for #864: on a copy of the sample that requires and
locks the Encore package, report the count of credited escaped fields before and after, with
the reason for each field that still has none.

### Slices 4 to 7

**Slice 4: the builtins of PHP that credit.**

- *Scope.* One method on `phpFlow` gives the proof `language`: the call is unqualified or
  starts with `\`, no scanned file declares a function of that name in the namespace of the
  file or in the global namespace, no `use function` binds the name, and the name is in
  `php_builtins.txt`. **Every arm of `callValues` that credits asks it, also the arms of the
  names that stay and the arms that ask nothing today.** The conditions in
  `scan/internal/langphp/guards.go` that take `is_numeric`, `ctype_digit` or `in_array` for the
  builtin ask it too. The kinds `encodes`, `independent` and `carries` are built, with `From`
  and `Free`. 33 names become rows, and 10 stay, as
  [the PHP lists](#the-php-lists-name-by-name) say.
- *Acceptance, from [#809](https://github.com/zazzcode/zazzles/issues/809).* The issue has one
  program and a table of five rows. With a function of the project of the same name in another
  file of the namespace, or imported by `use function`:

| Case of the issue | Current | Expected by the issue |
| --- | --- | --- |
| The program: `htmlspecialchars`, then `echo` | `xss=encoded` | raw, as with a function of another name |
| `intval`, `escapeshellarg`, then `system('ls ' . $v)` | command guarded | raw |
| `basename`, then `readfile('/srv/' . $v)` | path guarded, `component_sanitizer` | raw |
| `strip_tags`, `urlencode`, then `echo` | XSS encoded | raw |
| `md5`, `is_string`, declared in the same file, then `readfile` | guarded, `presence_or_type` | raw |
| `is_numeric`, `ctype_digit`, `in_array` as a guard: `if (!is_numeric($v)) { exit; }` | guarded | raw |

- *What closes the issue.* All six. `basename` stays a name of the reader, so its row is
  repaired by the origin function in its arm, not by a row. The last row is a guard: no kind
  says what a check accepts, and it is repaired by the origin function in `guards.go`. If the
  contract leaves `guards.go` out, the slice is "part of #809", and the last row remains.
- *Must not change.* A call of the real builtin keeps its protection, with three exceptions
  that the contract lists. A call of `md5`, `sha1`, `hash` or `hash_hmac` with the argument for
  raw output. A call of `strip_tags` with a second argument. And a call of `strip_tags` with
  one argument whose result stands in a quoted attribute: `phpRenderProtection` in
  `scan/internal/langphp/xss.go` keeps `sanitized` there today, the row is for `html_text`
  only, and the loss is right, because `strip_tags` leaves the quotes.
- *Measurement.* The records that leave Protected are the repairs. List them, each with its
  reason: a function of the project, or an argument that the row does not name. None moves
  toward Protected.
- *Ask the owner when* a row needs a condition on an argument, such as the flags of
  `htmlspecialchars`: the reader keeps that reading, and the row holds what is true of every
  call with the arguments it names.

**Slice 5: the trusted names of JavaScript.**

- *Scope.* One method on `moduleSet` fills the reference, and every place below uses it. Each
  name is classified first ([moving a name](#moving-a-name-out-of-a-reader)).
  - The six library rows of `xssLibraryForms` in `scan/internal/langjs/xss_protection.go`: the
    protection form keeps its repair shape and its example, and each symbol that passes the
    check against its package becomes a row of `encodes`. Known today: the default export of
    `escape-html` passes. `he.encodeHTML`, `he.escapeHTML` and `entities.escapeHTML` are not
    exported by their packages, by the catalog's own text, so they get no row. `dompurify`
    returns its input without a browser, so its effect depends on where the code runs: it
    stays with the reader.
  - The ten names of `nativeCall` in `scan/internal/langjs/js_summary_witness.go`: the origin
    function replaces the check. Up to 9 of them get a row: `Number`, `Boolean`, `parseInt` and
    `parseFloat` fit `independent`, `String`, `decodeURI` and `decodeURIComponent` fit
    `carries`, and `encodeURI` and `encodeURIComponent` fit `encodes` only for the contexts
    that a run shows.
  - The names of `constantPathValue` and `coreModuleReference` in
    `scan/internal/langjs/path_modeled.go` that fit `settled`: `process.cwd`, `__dirname`,
    `__filename` and `path.sep` are the candidates.
  - **Not moved:** `jsIndependentResults` and `conversionCallees`.
- *Acceptance, from [#808](https://github.com/zazzcode/zazzles/issues/808).* The issue has
  twelve rows. Each row hides a trusted name by a destructured name, a parameter or a local.

| # | Case of the issue | Expected by the issue | In this slice |
| ---: | --- | --- | --- |
| 1 | Send root, `process` is a parameter | raw | Yes |
| 2 | Send root, `path.sep` of a parameter `path` | raw | Yes |
| 3 | Send root, `__dirname` destructured from the request | raw | Yes |
| 4 | Send root, a module constant `ROOT` destructured again in the handler | raw | Only if `constantPathValue` uses the scope check of the origin function for a name of the project too |
| 5 | `path.join` with a destructured `path` | raw | No. Slice 7 |
| 6 | The encoder `escape`, destructured from `req.app.locals` | unknown | Yes |
| 7 | An allowlist `ALLOWED` that is a parameter | guard `unclassified` | No. It is a check, and no kind says what a check accepts |
| 8 | A prototype write behind `Object.hasOwn`, with `Object` destructured | unknown | No. The same |
| 9 | `Number`, destructured | no fact, `unknown_transfer` | Yes |
| 10 | Single component, with a destructured `path` | unknown | No. Slice 7 |
| 11 | A redirect through `new URL(…)`, with `URL` destructured | one open redirect record, raw | No. The place holds no name of a kind of this slice |
| 12 | Next client request, with a local `encodeURIComponent` | `CLIENT-PATH` | Only if `scan/internal/langjs/next_practice.go` asks the origin function. It compares text today |

- *What remains for the issue.* Rows 5 and 10 for slice 7. Rows 7, 8 and 11 for no slice of
  this plan: they need the origin function at places that hold a check or an operation. The
  issue's own advice covers all twelve: one shared function that every credit uses. The
  contract of this slice may take that wider scope. Then it says so and copies all twelve rows.
- *Also.* `TestProtectionCatalogBijection` still passes, and a new test ties each library form
  to its rows.
- *Ask the owner,* under the rule on locked versions (decision 3 of the proposal), with a
  count: how many records leave Protected when a package has no locked or exact version. Today only `sanitize-html` has a version rule.

**Slice 6: the roots that a framework enforces.**

- *Scope.* `contains` for `flask.send_from_directory` in `pathCall`, with `werkzeug` in `Also`,
  then for `response.sendFile` with `root` in `attachImplicitGuards`, with `send` in `Also`.
  Each credits only with a root that the reader read as settled. For `send`, the JavaScript
  reader must find the version of a package inside another package: `resolvePackage` does not,
  for pnpm and for npm ([the three limits](#what-each-reader-has-today)). Until it does, a
  project gets no fact for `response.sendFile`, and the reason says so. The Python
  reader gets a version reader for any package, with the rule for PyPI names. The JavaScript
  reader gets the proof of a response object from its registration
  ([`contains`](#contains)). `settled` and `stops` get their first rows.
- *The names, classified.* Of the four names of `pythonExitCalls`, three fit `stops`:
  `flask.abort`, `werkzeug.exceptions.abort` and `sys.exit`. `fastapi.HTTPException` does not:
  it is a class. The names of `pyConstantPath` in `scan/internal/langpy/path_guards.go` and the
  sanitizer of `verifiedSanitizers` in `scan/internal/langpy/path.go` are classified in the
  contract.
- *Acceptance.* The same program shape in Python and in JavaScript gives the same saved facts.
  This is the first kind with rows in two languages, and it shows whether the kind is shared.
  A project whose lock file has the second package outside its range gets no fact.
- *[#818](https://github.com/zazzcode/zazzles/issues/818): part of it at most.* The issue asks
  for five more forms of a directory that the files decide. Four are reading of the project's
  own code: a class attribute `Config.DIR`, `app = create_app()`, a directory from a function
  result or from the branches of an `if`, and the forms of review pass 4. No row can do them.
  One can be a row of `settled`: `os.environ['DIR']` in the handler, which the issue calls "one
  qualified name that no request can set". The issue's rules hold: accept a form only when the
  reader reads it, and every other form stays raw with the gap.
- *[#821](https://github.com/zazzcode/zazzles/issues/821): not repaired here.* The issue expects
  that a prefix, `relative` or `commonpath` check whose base comes from the request, or from a
  call that was not read, is raw or `unclassified`, and that a base `'/srv'` stays
  `guarded: prefix_boundary`. The repair is in `parse.ClassifyPathGuardAST` in
  `scan/internal/parse/path_guard_classify.go`, which receives `baseConstIs` and discards it at
  those three branches. This slice does not change that function. It gives `baseConstIs` more
  values that count as settled, which is the cost that the issue asks to measure before the
  repair.
- *Before the slice,* probe `fastapi.HTTPException` as an expression statement
  ([what the checks found](#what-the-checks-found)).

**Slice 7: the shared table of path transformations.**

- *What it is.* `pathTransformKinds` in `scan/internal/parse/path_claims.go` maps the last
  member name of a callee to the shape of a path transformation, for JavaScript and Python
  together: join, resolve, normalize, reduce, realpath, decode, sanitize and more.
  `pathOperationNames` and `pathReceivers` beside it accept a path operation only on a receiver
  that is spelled `path`, `posix`, `posixpath`, `ntpath` or `fs`.
- *What is already true.* A method `join` on a value of another name, such as `parts.join`, is
  no path operation today.
- *What is wrong.* The receiver goes by its spelling. A parameter or a destructured name `path`
  counts as the module. These are rows 5 and 10 of #808.
- *The decision that the contract needs first.* A row has no field for the shape of a path
  transformation, and none of the ten kinds states it. Two ways: a field on rows of `carries`
  with the words of `analysis` that exist, such as `analysis.PathTransformJoin`; or the table
  stays in `parse` and only its receiver is bound by the origin function. The second way is
  the smaller one. The owner decides.
- *Why last.* It changes shared code that every path record uses.
- *Acceptance.* Rows 5 and 10 of #808 give raw and unknown. Every path fixture keeps its
  records.

## The trial

The trial compares the table with no facts and with the general method. Its offline arms are
the measurement of slice 1. Arm M is one paid probe after slice 1.

| Arm | What it does |
| --- | --- |
| **N** | No names at all in the Twig reader |
| **S** | What slice 1 ships: the rows, and the reader's arm where no row binds |
| **T** | The rows only: the reader's arm is off, by a local change that is not committed |
| **M** | No rows. For each function or filter, one closed question with its source: does the call always return a string or a number that the engine escapes with the `html` strategy, does it return only complete elements that the engine writes as they are, or something else |

- **The names of arm M.** The 28 functions and filters that `callWrite` knows and whose source is
  in the `vendor/` folder of a Symfony sample on the computer where this plan was written: the
  10 of the arm "always a string or a number" and the 18 whose output is that of their
  arguments. The two of the Encore bundle join only if the owner approves the download.
- **The request count.** 56: each name once, and each name once more with one neutral sentence
  as the control. 60 with the Encore bundle. This is decision 10 of the proposal. One attempt each, no retry, a hard stop at the
  count, on `gemini-decision-1`. It needs the owner's word, because it is no judged scan
  ([experiments](../standards/scan-design.md#experiments-and-measurement)).
- **The misses.** Each arm that asks the table prints one line for each lookup that found a row
  and gave no fact: the template, the name and the reason. A miss is never silent.
- **Labels.** Made from the source before any answer is seen. The check of each row is the
  label. For a name that is no row, the label is made in the same way: `path`, `url` and the
  function `date` have the label "something else".
- **The pass rule, fixed before the first request.** S passes when no status differs from the
  commit before. T passes with no credit at a wrong place on the generated pages and no changed
  raw record. M passes with no wrong answer on the 28 names, and with at least the credits of T
  on the samples. A difference smaller than that of the control is no result.
- **What it decides.** T passes and M fails: go on with the slices. Both pass: the owner
  compares rows against requests for the next kind. T fails: keep the names in the reader and
  stop.

## Do and do not

**A library name inside a reader function.**

```go
// Do not. A new name is a string in the reader, and the spelling decides.
case "function importmap", "function form_widget":
	return twigWrite{elements: true}
```

```go
// Do. The reader says what it has and asks the table. It names no package.
if ref, ok := t.ref(node); ok {
	fact, origin, miss := analysispacks.FactFor(ref, analysispacks.FactWrites)
	if miss == analysispacks.MissNone {
		return t.written(fact, origin, node)
	}
}
// In slice 1 the arms of #788 follow here, unchanged. After slice 2 a name of
// the table that has no fact is not read: the place after it is lost, and the
// gap gives the reason.
```

**A reader that names the package.**

```go
// Do not. The reader needs a table of its own to build the question, so the
// spelling decides again.
origin := analysis.NameOrigin{Ecosystem: analysis.EcosystemComposer,
	Package: twigPackageOf[node.text], Symbol: node.text}
```

```go
// Do. The reference has no package. The lookup finds the row and asks the
// reader's function about the row's package.
ref := analysis.NameRef{Group: analysis.GroupPHP, Namespace: analysis.NamespaceTemplateFilter,
	Symbol: node.text, Proof: analysis.ProofLocked, Package: t.flow.lockedPackage}
```

**A row keyed by a bare spelling.**

```go
// Do not. No package: any function named escape would match.
{Ecosystem: analysis.EcosystemJavaScript, Namespace: analysis.NamespaceFunction, Symbol: "escape",
	Kind: FactEncodes, From: []FactSlot{Arg(0)}, Contexts: []string{"html_text"}}

// Do. The package, the module and the export.
{Ecosystem: analysis.EcosystemNPM, Package: "escape-html", Versions: "=1.0.3",
	Namespace: analysis.NamespaceFunction, Module: "escape-html", Symbol: "default",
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

**A table of today, moved as a whole.**

```go
// Do not. The table means "reads no request source of its own". The kind means
// "holds no text of its arguments". JSON.stringify is in the table.
for method := range jsIndependentResults["builtin:JSON"] {
	rows = append(rows, DeclaredFact{Ecosystem: analysis.EcosystemJavaScript,
		Namespace: analysis.NamespaceFunction, Symbol: "JSON." + method, Kind: FactIndependent})
}
```

**An argument that the check did not cover.**

```go
// Do not. With true as the second argument md5 returns raw bytes.
{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "md5",
	Kind: FactIndependent, From: []FactSlot{Arg(0)}, Class: ClassDigest, Free: []FactSlot{Arg(1)}}
```

**A row for one sample application.**

```go
// Do not. A helper of one application is project code. It is read, or it stays unknown.
{Ecosystem: analysis.EcosystemPHP, Namespace: analysis.NamespaceFunction, Symbol: "App\\Util\\clean",
	Kind: FactEncodes, From: []FactSlot{Arg(0)}, Contexts: []string{"html_text"}}
```

**A new table beside the lookup.**

```go
// Do not. A new map of names in a reader, for a kind that the table has.
var phpEncoders = map[string]bool{"htmlspecialchars": true, "htmlentities": true}
```

**A credit from a spelling.**

```go
// Do not. The text of the callee decides, and no scope is checked.
if strings.HasSuffix(callee, ".cwd") { return true } // a settled root

// Do. A spelling may only deny a credit. This takes an unread call for trusted markup.
if pyTrustedHTMLName(name) { protection = "raw" }
```

**An existing test, changed inside a slice.**

```go
// Do not. The fixture gets a lock file so that the old expectation still holds.
files["/composer.lock"] = `{"packages":[{"name":"symfony/webpack-encore-bundle","version":"v2.1.0"}]}`
```

Stop instead, and open the separate draft with the test change alert.

## Proposed wording for standards and architecture documents

**Proposed. Not applied by this pull request.** The owner approves this wording with the
proposal. Slice 1 applies it, in the same pull request that makes the table exist: a rule that
asks for a row is of no use before there is a table.

**Every sentence below must be true of the scanner on the day slice 1 lands, and on every day
after.** On that day the table has one kind, `writes`, and seven rows of one reader. Every
other name of the inventory is still in a reader, and many of them credit: `htmlspecialchars`,
`intval`, `escape-html`. So the wording says three things, and no more:

1. What unread code does can lead to Protected in two ways only: through a declared fact, or
   through a place in a reader that credits today.
2. The standard lists **every** such place, of whatever kind, under the heading "Known
   exceptions, not yet proven": with its file and function, its names or their count, and
   whether a slice moves it or it stays for good. The listed places are not checked, and the
   wording never calls them checked.
3. A new name that credits is added only as a row. No place and no name is added to the list.

**One new standard, two rewritten sentences, and short additions elsewhere.** The rules of
declared facts are one topic that an agent loads for one task: adding or changing a fact about
a library. So they get one standard, `declared-facts.md`. The decision on unread code,
decision 1 of the proposal, rewrites one sentence of tracing and one of scan design. The other standards get a short addition with
a link. The alternative, full text in five standards, would repeat the safety rule five times,
and the copies would drift apart.

| Document | When |
| --- | --- |
| The proposal's outcome and the [index](proposals.imdex.md) | With the acceptance |
| Everything below, except the one block that is marked | With slice 1 |
| Step 3 of "When something is not detected" in general detection | With the first row of the kind `operation` |
| One sentence in the analysis guide of a family, under `docs/scan/analysis/` | With the slice that moves names of that family |

### New: `.zazz/standards/declared-facts.md`

The standard is written from this plan. Its sections, each with a Desired and a Not desired
example taken from [do and do not](#do-and-do-not):

| Section | Content | Source in this plan |
| --- | --- | --- |
| What a declared fact is | The words, the kinds that the table has with their one-sentence meanings, adding and crediting | [Glossary](#glossary), [the ten kinds](#the-ten-kinds) |
| When a row is allowed | The general rule comes first. A row follows a gap that a scan showed | [Checklist: add a library](#checklist-add-a-library) |
| What a row holds, and may not hold | The fields, and the seven refusals | [The types](#the-types), [what a row may not hold](#what-a-row-may-not-hold) |
| Binding | By origin, never by spelling. The three proofs. The reader names no package. One origin function in each reader | [From a name to its row](#from-a-name-to-its-row) |
| The safety rule | Adding rows need a proof. Crediting rows need a proof, a locked version in the checked range and a check. Never from a model answer or a file of the scanned project | The proposal's [safety rule](unread-code-facts.md#the-safety-rule) |
| Moving a name | No table moves as a whole. Each name is classified again and checked | [Moving a name out of a reader](#moving-a-name-out-of-a-reader) |
| Known exceptions, not yet proven | Every place in a reader or in shared code that credits today from a name of unread code, of whatever kind: the file and the function, the names or their count, and whether a slice moves it or it stays for good. The rules of the list are below | The inventory: [every place that can credit](../evaluation/unread-code-facts-inventory.md#every-place-that-can-credit-from-a-name-of-unread-code) |
| Evidence | The three programs, the check against the library, the count, off and on | [The tests](#the-tests) |

**The section "Known exceptions, not yet proven".** Its text, before the list:

```markdown
## Known exceptions, not yet proven

A place below credits a protection today from the name of a function, a class or a method that
the scanner does not read. It is not a declared fact. Nobody checked it against its library,
and many of these places do not prove where the name comes from. Each one is listed, so that
"what Protected may rest on" has no hidden case.

- **The list is closed.** No place is added, and no name is added to a place. A new name that
  credits MUST be a row of the table. When the table does not have its kind yet, the kind is
  built first, with its first row.
- **A place leaves the list** when its slice makes its names rows, or when its credit is
  removed. A change that does either removes the entry in the same pull request.
- **"Stays" means for good.** Such a place is no kind of the table: what a check accepts, the
  language of a template, an input, an entry, an access rule or a data model of a framework.
- **A place that credits and is not listed is a defect of this list.** The change that finds it
  lists it or removes the credit.
- **Not unread code, and so not listed:** the meaning of syntax that a reader parses, such as a
  cast, a comparison or a type that the language enforces; and the contract of the dangerous
  call itself, such as a bound parameter
  ([how far to trace, point 1](tracing.md#how-far-to-trace)).
```

The list itself is the three tables of the inventory, with 150, 19 and 293 places. The
inventory says how the list was made complete, and what that does not make sure.

The entry in `.zazz/standards/index.yaml`. The directory of the rows is a path, so that an edit
of a row file selects the standard:

```yaml
  - file: declared-facts.md
    applies_to:
      paths:
        - scan/internal/analysispacks/
        - docs/scan/declared-facts.md
        - tools/factcheck/
      activities:
        - adding or changing a fact about a library, a framework, a package or a builtin, in any language
        - writing reader code that names a library, a framework, a package or a builtin
        - reviewing a change that credits a protection from code that the scanner does not read
    purpose: >-
      Code Scan. Facts about code that is not read: the closed kinds, what a row may hold, binding
      by where a name comes from, the proof that a crediting row needs, and the tests of a row.
      In scan/internal/analysispacks it applies to the files declared_facts*.go and factstest/.
```

`.zazz/standards/README.md` lists every standard by type. In its table "Types", the row "Design
and project preferences" gets one more file:

```markdown
[`declared-facts.md`](declared-facts.md)
```

### The two sentences that the decision on unread code changes

This is decision 1 of the proposal. It is a change to the owner's own rules. It is applied only
if the owner says yes.

**`.zazz/standards/tracing.md`, section "How far to trace".** Point 4 reads today:

```markdown
4. **Code that was not read is shown as a limit**, and the result is then never Protected.
```

It becomes:

```markdown
4. **Code that was not read is shown as a limit.** What such code does leads to Protected in
   two ways only. A [declared fact](declared-facts.md) says what a function of the language or
   of a package does, where the reader proved at that place where the name comes from. Or the
   place in the reader is a
   [known exception, not yet proven](declared-facts.md#known-exceptions-not-yet-proven): that
   standard lists every place that credits such a function today. A new name that credits MUST
   be a declared fact. In every other case the result is never Protected. A name that only
   looks like a known function is code that was not read.
```

**`.zazz/standards/scan-design.md`, section "Facts are true of the lines they cite".** Two
sentences read today:

```markdown
A fact records. It MUST NOT give, remove or suppress a verdict, and MUST NOT lean a
record toward safe. Protected needs evidence the scanner read: code the scanner could not follow is shown to the model
and bars Protected.
```

They become:

```markdown
A fact records. It MUST NOT give, remove or suppress a verdict, and MUST NOT lean a
record toward safe beyond what its evidence shows. Protected needs evidence the scanner read.
What a function of the language or of a package does, which the scanner cannot read, counts in
two ways only: as a [declared fact](declared-facts.md), applied where the scanner proved at the
call where the name comes from, or at a place that the same standard lists as a
[known exception, not yet proven](declared-facts.md#known-exceptions-not-yet-proven). Any
other code that the scanner could not follow is shown to the model and bars Protected.
```

And one new paragraph after the first one of that section:

```markdown
A **declared fact** states what code does that the scanner did not read. The record cites what
the scanner did read: the call, and the lines that prove where the name comes from, which are
an import, an entry of a lock file, or both. The statement about the library comes from a
checked row, and the record names that row. Without that proof there is no declared fact, and
the record says unknown.
```

**Why these words and not an exception beside the old ones.** An exception beside "MUST NOT lean
a record toward safe" would leave two sentences that contradict each other. The rewritten
sentences say one rule.

**Why they are true on the day slice 1 lands.** On that day `htmlspecialchars`, `intval` and
the six packages of the protection-form catalog are no rows, and the scanner credits them. They
are places of the list of known exceptions: the arms of `callValues` and
`verifiedOutputProtection` are in its first table. So the sentences describe the scanner as it
is. They do not call those places checked: the arm for `md5` proves no origin at all, and the
list says "not yet proven". The names that no slice moves, such as `basename`, `realpath` and
`escapeshellcmd`, stay on the list, and the list says so.

### `.zazz/standards/general-detection.md`

**Section "Frameworks and libraries: the general rule first".** New paragraph after the two
questions:

```markdown
**A new name is a declared fact, where the table has its kind.** When the two answers show that
the name of a library, a framework or a builtin adds precision, and the
[declared-fact table](declared-facts.md) has a kind for what the name adds, a new name MUST be
a row of that table, bound by where the name comes from. It MUST NOT be a new string in a
comparison, a `case` or a map of a reader. A new name that credits a protection MUST be a row
in every case: when the table does not have its kind yet, the kind is built first. A place in a
reader that credits today stays as a
[known exception](declared-facts.md#known-exceptions-not-yet-proven), and the standard lists
every such place. Code names a library only where a
reader reads a form of that library, such as an entry or a registration, and the specification
says why a row cannot hold it.
```

**Section "When something is not detected".** A new step 4 is added, and the old step 4 becomes
step 5 with "steps 1 to 4":

```markdown
4. **A declared fact about one symbol.** A row says what one function, class or filter of a
   package or of the language does, in one of the closed kinds that the
   [declared-fact table](declared-facts.md) has. Use it for what MUST NOT come from a model
   answer: a fact that credits a protection. Such a row needs a proven origin, a checked
   version range and a check against the real library.
5. **Specific code for one framework, library or database.** The specification MUST say why
   steps 1 to 4 do not do it.
```

**With the first row of the kind `operation`, and not before.** The last sentence of step 3,
"A package costs one table line and no list of its methods.", becomes:

```markdown
   A package costs one row of the kind `operation` in the
   [declared-fact table](declared-facts.md) and no list of its methods.
```

### `.zazz/standards/design-principles.md`

**Principle 1, "General before specific".** New sentences after "Finding the weakness MUST NOT
depend on that name.":

```markdown
Where a name adds precision and the [declared-fact table](declared-facts.md) has a kind for
it, a new name is a row with its origin. A new name written into a reader function is the form
to avoid.
```

**Principle 2, "One rule for every programming language".** New paragraph after the paragraph
that starts "A plain registration entry is data.":

```markdown
A row of the [declared-fact table](declared-facts.md) for one package, or for one language's
own library, is data. Its selection rule, "a row applies only to a name of its language
group", is justified once, in the contract of the table. The lookup has no branch on a
language. A row MUST NOT bring a behavior of its own: the effect of a kind is defined once for
every language.
```

### `.zazz/standards/code-structure.md`

**Section "Shared decisions and readers".** New item in the list of responsibilities:

```markdown
- **Finding where a name comes from.** This is reading. A Code Scan language package that uses
  declared facts has one function that says what it has for a name at a place, and every
  consumer of a declared fact in that package uses it. The result has one type,
  `analysis.NameRef`, in every language, and it names no package. What the named code does is
  not decided there: it is a row of the [declared-fact table](declared-facts.md).
```

**Section "1. Package layout".** New rule in the list:

```markdown
- Declared facts live in `scan/internal/analysispacks`: the row type, the kinds and the lookup
  in `declared_facts.go`, and the rows in one file for each language group,
  `declared_facts_<group>.go`. What a reader
  hands to the lookup, the origin of a name and the saved reference to a row live in
  `scan/internal/analysis`. `analysispacks` imports no language package and not `parse`. A
  language package MUST NOT add a table of names of its own for a kind that the table has, and
  MUST NOT add a name that credits to any place.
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
A package or a symbol that has no row, and that no place of the list of
[known exceptions](declared-facts.md#known-exceptions-not-yet-proven) names, is such a name:
the record stays, with `unknown` and a gap that names the callee.
```

**Section "Add a form".** New item in the checklist:

```markdown
- [ ] A new name of a library, a framework or a builtin, of a kind that the declared-fact table
  has, is a row in `analysispacks/declared_facts_*.go`, not a string in the reader. A row that
  credits has its source and its check. Its page `docs/scan/declared-facts.md` is generated.
```

### `.zazz/standards/scan-design.md`

**Section "Facts are true of the lines they cite".** The change is in
[the two sentences](#the-two-sentences-that-the-decision-on-unread-code-changes).

**Section "Saved records are contracts".** No change to the rule. The two new fields are
additive, and both readers learn them in the same change, as the rule says.

### `.zazz/standards/tracing.md`

**Section "How far to trace".** The change of point 4 is in
[the two sentences](#the-two-sentences-that-the-decision-on-unread-code-changes).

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
and for a crediting row the versions and the kind of its check. A contract that moves names
out of a reader lists each name with what it means today, and each name that stays with the
reason.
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
SHA-256 and the number of rows. Its member `misses` counts, for each reason, how often a row
was there for a name and gave no fact. `declared_facts` of a record lists each row that the
reader used while it worked out what the record says, with the origin of the name, its proof,
the version, the lines that prove both and the place of the call. The list does not say that
the result rests on rows alone. For a field of a template it has the rows of the whole render
call.

- Both fields are optional in the readers. They are not in the request to the decision model.
- Both readers check the structure of an entry. The Agent does not know the table.

The members are in [declared facts](../../docs/scan/findings-schema.md#declared-facts).
```

**`decisions.md`, section "What must not break".** New item:

```markdown
- The scanner writes an entry in `declared_facts` for every row that the reader used for a
  record. The readers check the structure of an entry. They cannot tell that an entry is
  missing.
```

### User documents under `docs/scan/`

| Document | Change |
| --- | --- |
| `docs/scan/declared-facts.md` | New, generated. Do not edit it by hand |
| `docs/scan/README.md` | One new item, below |
| `docs/scan/findings-schema.md` and the JSON schema in `docs/scan/schema/` | A section "Declared facts" with the members of the two fields |
| `docs/scan/detection-capabilities/twig.md` | Which functions and filters are rows, and that a row needs a `composer.lock` |
| `docs/scan/interpreting-results.md` | Two sentences: a record lists the declared facts that the reader used for it, and the report shows them. The list does not say that the result rests on them alone |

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
(decision 11 of the proposal). The trigger is a real need: a project uses a package that has no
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
| `Ecosystem`, `Package`, `Namespace`, `Module`, `Symbol` | `ecosystem`, `package`, `namespace`, `module`, `symbol` | The saved words |
| `Kind` | `kind` | One of the three adding kinds |
| `Family`, `Operand` | `family`, `operand` | For `operation`. No `contract`: a project names no contract |
| `Template`, `TemplateIs`, `Data` | `template`, `template_is`, `data` | For `render` |
| `Engine` | `engine` | For `trusted_markup` |
| A `FactSlot` | `{position: 0, name: view}`, `{position: 1, option: root}`, `{keywords: true}` | |
| `Versions`, `Also`, `Free`, `Source`, `Check` | none | Only crediting rows have them |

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

**Proposed in this plan.** None of these is declared in `scan/`, `internal/`, `agent/` or
`tools/`, on `stage` at `3fe716b27` or on the branch of #788 at `31f505985`. Each name was
searched for there. The type for the classes of `independent` is `ResultClass`, because
`ValueClass` is a constant of `parse`.

| Kind of name | Names |
| --- | --- |
| Types in `analysispacks` | `DeclaredFact`, `FactKind`, `WritesOutput`, `ResultClass`, `TemplateForm`, `FactSlot`, `CheckHow`, `FactCheck`, `FactPackage` with `IfLocked`, `FactMiss` |
| Constants in `analysispacks` | `FactOperation` to `FactStops`, `WritesText`, `WritesBalancedMarkup`, `ClassNumber` to `ClassRandom`, `TemplateName`, `TemplateText`, `CheckRun`, `CheckSource`, `MissNone` to `MissAmbiguous` |
| Functions in `analysispacks` | `FactFor`, `DeclaredFacts`, `DeclaredFactsDigest`, `Arg`, `ArgNamed`, `OptionOf`, `Keywords`, `Receiver`, the methods `ID` and `Credits`, and `String` on `FactMiss` |
| Variables in `analysispacks` | `declaredFactFiles`, `factsPHP`, `factsJS`, `factsPython`, and the constants for source addresses in the example excerpts |
| Types and constants in `analysis` | `NameRef`, `NameOrigin`, `LockedPackage`, `PackageAt`, `DeclaredFactRef`, `DeclaredFactTable`, the constants `Group…`, `Ecosystem…`, `Namespace…` and `Proof…`, the fields `DeclaredFacts` and `DeclaredFactTable`, and `Misses` of the table |
| Saved fields | `declared_facts`, `declared_fact_table` with `misses` |
| Files | `declared_facts.go`, `declared_facts_<group>.go`, `declared_facts_test.go`, `factstest/`, `testdata/declared-facts.json`, `tools/factcheck/`, `docs/scan/declared-facts.md`, `.zazz/standards/declared-facts.md`, `.zazz/specifications/initiatives/declared-facts/` |
| Tests | `TestDeclaredFactsValid`, `TestDeclaredFactsCount`, `TestDeclaredFactsDocCurrent`, `TestDeclaredFactsExportCurrent` |
| Names in the readers | The origin function of each reader, and `ref`, `written`, `lockedPackage` and `twigPackageOf` in the examples of "do and do not". They have no fixed name yet |
| A project file | `.zazzles/policies/declared-facts.yaml` |

**In the draft #788, not on `stage`.** Read at `31f505985`. `scan/internal/langphp/twig_write.go`
with `twigWrite`, `twigMarkupFunctions`, `twigCombined` and `callWrite`; `twig_layout.go` with
`twigLayout`, its `output`, `loop`, `block` and `other`, and the memo `after` of a loop;
`twig_template.go` with `twigFrame` and its `end`; in `twig.go` the type `twigRender`, the type
`twigField` and `settle`; `twigDeclared` in `twig_functions.go`; the field `requires` of
`symfonyProject`; and the tests `TestTwigMarkupFunctions`, `TestTwigGeneratedPages` and
`TestTwigFieldAlone`. `scan/internal/parse/html_placement.go` with `parse.HTMLPlacement` is on
`stage` since #786.

**In the draft #856, not on `stage`.** Read at `f4b347c5c`. The eight changed expectations of
`TestSymfonyCoverageTwig`, and the golden file of `TestArchitectureBaseline` for the fixtures
`symfony/coverage` and `symfony/twig-raw`.

**In the draft #781, not on `stage`.** `nameAt` on `pythonFlow`, in
`scan/internal/langpy/settled_paths.go` on the branch `fix-768-python-config-roots`. It finds
the binding of a name by the scopes of Python.

**Not confirmed.**

- The parameter names of `django.views.static.serve` and the Maven name
  `com.github.jknack:handlebars`. They are from memory, and their rows are marked "not checked".
- The packages `he`, `entities`, `sanitize-html` and `dompurify`. What this plan says about
  them comes from the text of the protection catalog.
- That no existing expectation changes when the seven names leave the reader's arm. The three
  uses of those names in the tests and fixtures were read. No test was run. Slice 2 runs it
  first.
- That the report digest of `TestArchitectureBaseline` changes for exactly two fixtures without
  the two lines. The test and the fixtures were read. It was not run.
- The list of known exceptions is complete as far as its two ways of looking reach. The
  inventory says what they do not make sure.
- The numbers of the sample vuln-symfony after slice 3 and after #864. They are expectations.
- The keyword arguments of `flask.send_from_directory`, and the other options of
  `res.sendFile`.
- Where the base URL and the host of a Symfony request context come from. That decides whether
  `path` and `url` can be rows.
- The line numbers of the inventory are those of `f726a044b`. The names of slice 1 and of the
  PHP lists were read again at `3fe716b27` and `31f505985`.
