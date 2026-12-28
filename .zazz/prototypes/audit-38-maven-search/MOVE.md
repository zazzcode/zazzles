# Moving this module into the repository

This directory is one Go module, `example.test/resolver`, with the new core of the Maven resolver and
everything that was built on it. It starts from `/private/tmp/claude-501/s/880491019887/scratchpad/37b/`
as it was at 23:06 on 2026-12-25. Every gate passes here (see the end). Import paths change with the
move; nothing else has to.

## The plan search in two parts: what moves for the 38 slices

Built in this copy and not on any branch. The design pages rule where the packages go and which slice
takes what: where this page and a page of the 38 slices differ, the slice's page is right, and this
section is the list of what there is to take.

- **Records:** `<container>/_test-findings/audit-38-cases/out-two-parts/`, with
  a `README.md`: the three samples and four small projects, live, each part applied from its rows and
  built by real Maven offline.
- **Older records:** `out-fit-built/` has the plans of one part, before the third review of the plan.
  Its plans are no longer what the search gives.

### What changed with the third review of the plan

| Finding | What was built | Test |
|---|---|---|
| 1. One plan that starts with a migration | `Result.Inside` and `Result.Across`: two parts, each a whole plan for the project as it is. `Result.Counts`, `Change.Crosses`, `Change.Second`, `OpenCopy.OtherPart`, both alternatives filled from the other part. `order.go` and `Result.Lines` are gone | `TestTwoParts`, `TestOneValueInBothParts`, `TestAlternatives`, `TestBudget` |
| 2. The target of a raise ignored the pins that were set aside | A raise across the line is tried for a value that leads to an aim that the first part left, and judged by every aim that the value leads to | `TestRaiseAcrossIsJudgedByAllItsAims`, `TestRaiseAcrossIsForWhatIsLeft` |
| 3. Two refusals for the same edges ended the search | The rule is gone. The search tries the newest and the lowest release, halves between them, or goes down in steps that double; `ForcedRoute.Looked` says how far | `TestSearchGoesOnBelowAMisfit`, `TestRules` ("no release fits") |
| 4. The lowest release that clears | The target leaves the fewest advisories, then the fewest misfits, then it is the lowest. `Policy.Target` keeps the other rule for the owner's decision D-13 | `TestTargetRule` |
| 5. A step that fits can still be broken | `Claim`, in `Result.Claim` and at the head of every `plan.md`; the counts by part; `Change.Crosses` and `Moves.Breaking` as the facts for a hint that code can change. No kind of misfit was added, and no family is named | `TestRender` |
| 6. A good fix that `across` refuses | The forced route names its changes, what it clears, its misfits, its look, and how far the search looked. A part that stands alone knows the routes across the line | `TestTwoParts` ("the one part knows the routes across the line") |
| The mark of a step that crosses a line | `Change.Crosses` names each value that the step writes to another major line, a companion included. A package that the step brings in has no version before it and crosses nothing | `TestTwoParts` ("a companion that crosses a line"), `TestCompanionForANewPackageCrossesNothing` |
| 7. The bound of eight companions | Sixteen, counted as the step is written. Over it: `fix_needs_many_companions`, with every companion, and a whole forced change with `Policy.Forced` | `TestCompanionBound` |
| 8. A value of several aims; a pin that a property makes true | A value is tried at every release that clears one of its own aims. `trim` drops each row of an accepted step without which the project resolves to the same | `TestValueOfSeveralAims`, `TestRowThatChangesNothingIsDropped`, and the check of every test plan in `partHolds` |
| Sand | `lastMisfit` is gone with its rule; "no longer brought in"; `plan.md` says how many answers came from a cache, and that two runs that end by time can differ | `TestRender` |

Each rule of this round was changed once to see a test fail: 36 changes, and each fails a test.

Not built, because it is the designer's: findings 9 to 12 and the two sentences of the pages that
contradict each other. They are in the report as a list.

What stays open, said plainly:

| What | Why it is not built |
|---|---|
| A family over several groups, and an API that moved to another name | No rule without a name of a family was found, and none with a name is wanted. The plan says that it does not see them |
| Of releases that leave the same, the lowest is the target | That is the rule as it was asked for. It gives verademo's parent 2.7.17 where 2.7.18 exists, and `boot27`'s 4.1.4 where 4.2.1 exists |
| A project that has the first part already | A new search there reads the first part's properties as the project's own text and finds no raise of the parent that fits. Only the saved plan says which rows to take back (`Change.Second`) |
| `Policy.Target` | A switch for one decision. It goes with D-13 |
| A second part that the budget cut short | It is not given. The first part is whole, and `Spent.StoppedIn` names the step |

### What is still held back in `maven/`, and whether it can go

| Addition | Files | Cases with Maven's trees | Can go |
|---|---|---|---|
| `Graph.Unversioned` | `graph.go` | The set `lost-version`: Maven builds the project, refuses it after the raise of the parent, and builds it with the version written. `TestLostVersions` | Yes |
| `Apply` writes a version into a declaration that has none, also in a profile | `edit.go` (`added`) | The same set: the file that `Apply` writes is byte for byte the one that Maven built. The profile is tested on a registry written in the test only (`TestLostVersionOfAProfileAndTwice`) | Yes; the profile form has no case of Maven |
| `Value.Readers` | `edit.go`, `origin.go` | None of Maven's: it is a reading of the files, and Maven has no such answer. `TestReadersOfAValue` on the case `project-property` and on a registry written in the test | Yes, as a fact of the files |
| The fixture `import-property/after-add-managed-pair` with its entry in `edits.json` | `testdata/edits` | Maven's tree for the two pins | Yes, with 38e |

`Edge.Asked` is on the branch already. Nothing in `maven/` changed in this round.

### The order

| Step | Slice | What moves | From |
|---|---|---|---|
| 1 | 38b | `Graph.Unversioned`, the `Apply` change, `Value.Readers`, their three tests, the set `lost-version`. `mavenproject/resolve.go` already builds the inventory's edge by its fields | `maven/graph.go`, `edit.go`, `origin.go`, `api_test.go`, `testdata/oracle/lost-version.json.gz` |
| 2 | 38d | The row: `Edit` with `companion`, `scope`, `exclusions`, type and classifier; `Misfit`; `Crossing`; `Standing`; the function that makes the rows, `ApplyEdits`, and `End` for the look of a part | `mavenplan/plan.go`, `fit.go` |
| 3 | 38e | The search: `fit.go`, `companion.go`, `search.go`, `planner.go`, `state.go`, `result.go`, `record.go`, `live.go`, `plan.go`, with `fit_test.go`, `parts_test.go`, `rules_test.go`, `cases_test.go`, `fixture_test.go`, and the fixture `after-add-managed-pair` | `mavenplan/` |
| 4 | 38e | The words for the reasons and the text of a plan in two parts, where the lead commands print a plan | `cmd/mavenplan/render.go`, with `testdata/render.md`, `render-one-part.md`, `modules.md` |
| Not moved | | `cmd/mavenplan/cache.go`, `apply.go` and `mirror.go`: tools of the check command. `osvfacts`: unchanged, and change 14 (one way to ask OSV) is the repository's |

What a caller must know when `mavenplan` moves:

| Change | What it means |
|---|---|
| `Result.Changes`, `Forced`, `Open` and `Misfits` are in a `Part`; a result has `Inside` and, when the second part differs, `Across` | A reader takes the rows of one part: `Part.Edits()`. A plan of the old form is not read |
| `Part.Look` and `End(record, look)` | Each part is confirmed by its own look at the whole project. The last look of a record is no longer "the plan" |
| `Result.Claim`, `Result.Counts` | New. `Inside`, `OnlyAcross` and `Left` add up to `Aims`; `OnlyInside` are those of `Inside` that the second part leaves |
| `Change.Crosses`, `Change.Second`, `Change.Look` | New. `Change.Trials` is gone: a step is accepted once, and a value that is accepted twice in a part is two rows |
| `OpenCopy.OtherPart`; `ForcedRoute.Clears`, `Look`, `Looked` | New |
| `Result.Lines` and the type `Line` | Gone, with the order rule |
| `Policy.Target` | New, and only for D-13: the empty text is the rule of the plan, `lowest` the rule of before. After the decision the field and one branch of `leaves` go |
| `Budget.Trials` keeps one trial for each part's look at the whole | A search of two parts stops one trial earlier than before |
| `Look.Change` became `Look.Changes`, and a look has `misfits`, `lost` and its own `values` | A record of the old form is not read. `Sources.Drops` and `Change.Drops` are gone |
| `Change` holds an `Edit` and `Companions`; `Keep` became `scope` and `exclusions` on the row | A reader makes `Change.Edits()` in their order |
| `Misfit.Size` | Also set for `apart`: the distance between what is asked and what is got. A misfit that a step makes larger is one that the step adds (D-38) |
| `Policy.Forced`, `Policy.Aims`, `Budget.Documents` | As before. `Policy.Forced` now gives forced changes after each part |
| Reasons: `does_not_fit`, `fix_does_not_fit`, `needs_many_companions`, `fix_needs_many_companions`, `declaration_loses_version`, `sources_disagree` | Words for each. The two with "many companions" are new |
| `Plan` returns `ErrIncomplete` for a project whose first look has a gap | As before |
| The steps of a search, as `Spent.StoppedIn` names them | They begin with "first part" or "second part". A search that ends in the second part gives the whole first part and no second |

## The pass after the fifth review: what changed since the commit 9f06acd65

Staged in `/private/tmp/claude-501/s/880491019887/scratchpad/stage-37b-r5/`, with a `CHANGES.md` that lists every
file. In short:

- **`source.go`:** a text that is no UTF-8 and no UTF-16 is read byte by byte (`fromBytes`, `toBytes`,
  `forEditing`); the table of names for ISO-8859-1 and the `_` rule are gone. `unreadDeclarations` looks for
  nothing in `configuration`, `reports`, `goals` and in a property, and names a parent that is not read.
- **`edit.go`, `origin.go`:** the editor reads the text that the resolver reads and writes the bytes back.
- **`resolve.go`, `pom.go`:** the members that write the `artifactId` of a parent are read before the registry is
  asked for it (`nameCalled`).
- **Tests:** `review5_test.go`; `TestNamesInOtherEncodings` moved there from `review4_test.go`.
- **Sets:** `package-forms-4`, `file-forms-3`, `members`.

## The last review: what changed since the commit c69781e12

The commit `c69781e12` holds the fix round of the review before. The staged tree
`/private/tmp/claude-501/s/880491019887/scratchpad/stage-37b-r4/` is that commit plus this round, and
its `CHANGES.md` lists every file: 5 added, 15 changed, none removed. In short:

- **A name in another encoding stays a name.** ISO-8859-1 is decoded; elsewhere a byte that is no UTF-8
  is read as `_` (`source.go`).
- **An element with a prefix is none of Maven's** (`tree.go`, `source.go`).
- **Nothing disappears from a file that is read on:** `unreadDeclarations` names what looks like a
  declaration and was not read (`source.go`, `resolve.go`).
- **A circle of properties reads the same on every run** (`replace.go`).
- **`Edge.Asked` of a relocated package** is the version that the relocation names (`collect.go`).
- Four new sets: `package-forms-2`, `file-forms-2`, `package-forms-3`, `unread`. A set can hold registry
  documents that are no text.

Here, and not in the staged tree, stand the additions for the plan search: `Graph.Unversioned`, the
`Apply` that writes a version into a declaration, `Value.Readers`, their tests, the set `lost-version`
and the fixture `after-add-managed-pair`.

## The fourth review: what changed since the commit 198df78c8

The commit `198df78c8` on `audit-37b-maven-resolver` holds `maven` and `mavenorder` as they were in
`37b-final`: the 37 Go files of `maven` there are byte for byte those of the commit, apart from the
import path. Two kinds of change stand on it here, and they are listed apart.

### A. The fix round of the fourth review (goes to the branch)

- **Added:** `maven/review3_test.go`; the sets `maven/testdata/oracle/package-forms.json.gz`,
  `file-forms.json.gz`, `attributes.json.gz`, `exact.json.gz`, `parent-paths.json.gz`.
- **Changed, code:** `maven/describe.go` (one version in brackets), `edit.go` (a new managed version
  keeps to the entry of its own file; an entry that writes its version twice is refused), `graph.go`
  (`Passed` removed), `origin.go` (`overridden`), `pom.go` (an import by an unset property; `Passed`
  removed), `replace.go` (a property that names itself), `resolve.go` (`Parsed` holds the members;
  `files`), `source.go` (reading a file and a package's POM; characters that XML does not allow; a
  backslash in a path), `tree.go` (`parseTree` and `parseDocument`), `validity.go` (rewritten);
  `mavenorder/order.go` (`Constraint.Only`).
- **Changed, tests:** `maven/api_test.go`, `hostile_test.go`, `oracle_test.go`, `reader_test.go`;
  `mavenorder/order_test.go`.
- **Changed, fixtures:** `maven/testdata/oracle/files.json.gz`, `invalid.json.gz`, `named.json.gz`,
  `shapes.json.gz` (the modules that Maven refuses and the resolver now reads are recorded so, and every
  stated module has the resolver's tree) and `README.md`.
- **Removed:** `Graph.Passed` and the type `Passed`, with `reader.passed`, `reader.pass` and
  `source.parentPlace`.

What callers must adapt to in this round:

| Change | What a caller does |
|---|---|
| `Graph.Passed` and `maven.Passed` are gone | On the branch, `mavenproject/resolve.go` (`passedPlaces`, the loop over `graph.Passed`) and the list `Passed` of `inventory` read them. Both go with this move. Audit records the paths that it read or tried to read where it reads them |
| `Graph.Files` | Unchanged in meaning. Sorted, each path once, clean paths of the target, the same on every run |
| A file of the project that Maven refuses | Is read now. It is `Unresolvable` only when it is no XML that can be parsed, its root is not `project`, or something stands outside the root. A caller that showed "Maven refuses this file" for other forms has nothing to show any more; the specification says why |
| The POM of a package | `Invalid` by fewer rules. A package can keep dependencies that Maven would drop; it never loses dependencies that Maven keeps |
| A property that names itself | Is passed over, as in Maven: `<version>${version}</version>` gives the project's version |
| `[1.0]`, `[1.0,1.0]` | The version `1.0` as written. The registry's list is not read for it |
| A package whose POM imports a BOM by an unset property | `Missing` with the BOM's name, and no dependencies. Before, the import was dropped without a word |
| A pin (`Origin.Pins`) | Fewer are offered: none in a file where another entry would win. `Apply` no longer writes a version for the JAR into the entry of another file of the package |
| `Options.Parsed` | Also holds the coordinates of the members of a set of files. The bytes of a file must not be changed in place |
| A backslash in `relativePath` and in `module` | Read as a separator, also by `ReadLinks` |
| `mavenorder.Constraint.Only` (new) | Nothing |

### B. Additions for the plan search, 38b (can go with this round, or be held back)

- **Changed, code:** `maven/collect.go` (`node.wanted`, `relocation.wanted`), `graph.go` (`Edge.Asked`,
  `Graph.Unversioned`), `edit.go` (`Apply` writes a version into a declaration that has none, also in a
  profile).
- **Changed, tests:** `maven/api_test.go` (`TestEdgesSayWhatWasAsked`, `TestLostVersions`),
  `edit_test.go` (26 entries).
- **Added, fixtures:** `maven/testdata/edits/import-property/after-add-managed-pair/` with Maven's tree,
  and its entry in `edits.json`.
- **Outside `maven`:** `mavenproject/resolve.go` converts an edge field by field, because `maven.Edge`
  has one field more than `inventory.Edge`.

| Addition | State |
|---|---|
| `Edge.Asked` | Complete. `TestEdgesSayWhatWasAsked`, and checked against Maven's verbose trees of two samples offline: every one of the 70 and 341 lines "version managed from" has the edge that asked for that version. Additive: a caller that builds an `Edge` by position must name its fields |
| `Graph.Unversioned` and `Apply` for it | Complete since: the set `lost-version` has Maven's three answers (see the first section) |
| `Value.Readers` (38b) | Built since, with `TestReadersOfAValue` (see the first section) |

To hold B back, take `collect.go` of the commit, and leave out of `graph.go` the field `Asked`, its
line in `resolution.graph`, the last comparison of the sort, and `Unversioned` with its loop; leave out
of `edit.go` the word `entries` in `added` (keep the fix round's change of `entriesOf` and of `find`);
leave out the two tests, the fixture and the count 26. Nothing of A needs B.

## The third review: what changed since the commit 74b98dab5

The commit `74b98dab5` on `audit-37b-maven-resolver` holds `maven`, `mavenorder` and the two files of
`model`. Against it, with the import path of `mavenorder` set aside:

- **Added:** `maven/validity.go`; the sets `maven/testdata/oracle/files.json.gz`, `invalid.json.gz`,
  `shapes.json.gz`.
- **Changed, code:** `maven/account.go`, `artifact.go`, `collect.go`, `edit.go`, `graph.go`, `origin.go`,
  `pom.go`, `releases.go`, `replace.go`, `resolve.go`, `source.go`, `tree.go`; `mavenorder/order.go`.
- **Changed, tests:** `maven/api_test.go`, `edit_test.go`, `oracle_test.go`, `origin_test.go`,
  `reader_test.go`, `resolve_test.go`, `small_test.go`.
- **Changed, fixtures:** `maven/testdata/oracle/named.json.gz`, `pins.json.gz`, `random.json.gz`,
  `dense.json.gz`, `inherit.json.gz` (a new field, `failed`) and `README.md`;
  `mavenorder/testdata/resolver.json` (163 versions, 40 requirements) and `README.md`.
- **Removed:** nothing.
- **Outside the commit's packages:** `inventory/inventory.go` and its test (the section `files`);
  `mavenproject/resolve.go` (`Options.Parsed`, `Inventory.Files`) and `resolve_test.go`;
  `mavenplan/live.go`, `record.go`, `plan.go`, `result.go`, `fixture_test.go`, `rules_test.go`
  (`Keep`, `Type`, `Classifier`, the shared parse); `cmd/mavenaudit/main_test.go`,
  `cmd/mavenplan/render.go` and its golden file; `mavenversion/maven_version.go` and its test.

What callers must adapt to in this pass:

| Change | What a caller does |
|---|---|
| `Value.Type`, `Value.Classifier` (new) | Copy them wherever a `maven.Value` is copied field by field, and write them where a pin is written by hand. A value without them still finds the plain JAR, or the only entry of the name |
| `Apply` adds a version to a managed entry that has none | Nothing. "The section holds it already" is now only for an entry with a version |
| `Options.Parsed` (new, optional), `NewParsed()` | One value for all resolutions of a project; `mavenproject` and `mavenplan` do so |
| `Graph.Passed []Passed{Path, SHA256, Reason}` (new then) | Removed by the fourth review, see above |
| `Explanation.Reads` | Is `Graph.Files` now: also the files of modules that were collected and lost |
| New limit `registry_not_asked_for_own_name` | Words in `inventory_limits.go`; suggested: "`<n>` modules of the project are required with a range, and only the project's own versions were looked at" |
| `registry_documents_not_read` | Also names a package that was collected and lost |
| A package whose POM Maven calls invalid | Has no dependencies now, and `Invalid` says why. Before, most forms kept their dependencies |
| A file of the project that Maven calls invalid | Was `Unresolvable` with the rule that it breaks. The fourth review changed that, see above |
| A byte order mark; UTF-16 | Read. A UTF-16 file is never changed: `Apply` says so, and `Explain` offers no value for it |
| The reason for "not one project" | Says what was found: no element, another root, an element or text after the end |

## Where each package goes

| Package here | Goes to | Notes |
|---|---|---|
| `maven` | `audit/internal/parse/maven` | Replaces the whole directory. `client.go` is gone |
| `mavenorder` | `audit/internal/mavenorder` | A leaf: it imports only the standard library. See "The version order" below for why it is not below `parse/maven` |
| `mavenversion` | `audit/internal/model`: `maven_version.go` and `maven_release.go` | Only `Compare` changed. Copy its body into `MavenCompare`, delete `mavenReadable`, and take the two new assertions of `maven_version_test.go` |
| `mavenproject` | `audit/internal/parse/mavenproject` | Code unchanged. Tests changed: one more limit kind, one case and one test for an unusable document |
| `inventory` | Stays the repository's own `audit/internal/inventory` | The scratch copy is older. Do not copy it, but give the repository's package the section `files`: see "The files of the target" |
| `mavenplan` | Where 38e places it | See the first section |
| `osvfacts` | Where 38e places it | Unchanged |
| `cyclonedx` | `audit/internal/parse/cyclonedx` | Unchanged |
| `cmd/mavenaudit`, `cmd/mavenplan`, `cmd/internal/checkout` | The lead commands, or `audit/cli/maven*.go` | `cmd/mavenaudit/main_test.go`: 83 documents and 5 limit kinds. `cmd/mavenplan/render.go`: one line for what a pin keeps, and its golden file |

## The version order: which package imports which

```text
mavenorder            imports nothing of the module
maven                 imports mavenorder (and deps.dev/util/maven for the POM types)
mavenversion (model)  imports mavenorder
mavenproject          imports maven, inventory
mavenplan             imports maven, mavenproject, mavenversion
cyclonedx             imports inventory
```

In the repository `audit/internal/model` then imports the order package. `model` is imported by nearly
everything, so the order package must import nothing of Audit, and it does not: no cycle can arise. That
is also why I suggest `audit/internal/mavenorder` and not `audit/internal/parse/maven/order`: a directory
below `parse/maven` reads as a part of the parser, and `model` importing "a part of a parser" looks like
the wrong direction even though Go allows it. If you prefer the nested place, nothing in the code changes.

`deps.dev/util/semver` is no longer imported by any package. It stays in `go.mod` as one `// indirect`
line, because `deps.dev/util/maven` imports it for JDK ranges. `deps.dev/util/resolve`, gRPC and protobuf
are gone.

## What the other packages use of `inventory`

| Package | Uses |
|---|---|
| `mavenproject` | `Inventory`, `Module`, `Package` (`Name`, `Version`, `Scope`, `Dev`, `Direct`, `Missing`, `ID()`), `Edge` (converted from `maven.Edge`, so the fields `From`, `To`, `Requirement`, `Scope` in that order), `Limit`, `Schema`, `Resolved`, `Encode` |
| `cyclonedx` | `Inventory`, `Module`, `Package`, `Edge`, `Limit`, `Schema`, `Built`, `Encode`, `Decode` |
| `mavenplan` | Nothing of the package. It reads the value that `mavenproject.Resolve` returns: `Modules[].Path`, `Packages[].Name`, `.Version`, `.Scope` |
| `cmd/mavenaudit` | `Inventory`, `Built`, `Encode`, `Decode` |

`Node.Invalid` has no field in `inventory.Package`, and needs none: see "Limits".

## What callers must adapt to, since the phase 1 snapshot

Against `/private/tmp/claude-501/s/880491019887/scratchpad/37b-phase1`. Everything of 38b and 38c
(`Explain`, `Apply`, `Value`, `Origin`, `Releases`, `Dated`) is as in the base, plus what is marked new.

| Change | What a caller does |
|---|---|
| `LimitManagedNotApplied` is gone | Remove its row from `audit/internal/model/inventory_limits.go` and its test, and from 37d's and 37e's tables. Managed scope and exclusions are applied now |
| New `LimitRegistryDocumentsNotRead`, `LimitRegistryProfilesNotJudged` | Add words for both to `inventory_limits.go`. Suggested: "`<n>` packages have a POM that Maven cannot use; they are listed without their dependencies" and "`<n>` profiles in the POMs of packages depend on the computer that builds" |
| New `Node.Invalid` | Nothing. The limit carries it |
| New `Graph.Files` | `mavenproject` puts the files that are no module's own into `Inventory.Files` |
| New `Value.InUse` | Replaces the plan's own POM reader (`mavenplan/inuse.go`, removed) |
| New `Value.Keep *Managed`, and `Apply` writes it | A caller that copies a `maven.Value` field by field must copy `Keep` too, or a pin drops scope and exclusions again |
| New `Origin.Managed *Managed` | Informative: what the resolved file's management sets for the package |
| New `Explanation.Graph`, `Explanation.Limits` | One `Explain` instead of `Resolve` plus `Explain` |
| `ApplyKeeping`, `CompareVersions` | Never reached the repository; both are gone again. `Apply` and `mavenorder.Compare` replace them |
| A document of a package that cannot be used | Was `Unresolvable`; is now a node with `Invalid` and a limit |
| A file of the target that Maven refuses | Is read, since the fourth review. Only a file that is no XML project is `Unresolvable` |
| A circle of relocations | Was `Unresolvable` after ten rounds; marks the package now |
| A range | Reads the POM of every listed version in it, as Maven does. More documents: the probe reads 83, not 64 |
| `LATEST`, `RELEASE` | Resolve to the version that the registry's list names |
| The reason of a version conflict | "no version of X satisfies the ranges [a] [b]" |
| `java_level` | Also appears when a JDK condition in a registry document was judged with the level |
| `mavenversion.Compare` | A number of 20 digits is a number now, not "unreadable"; `2.01` equals `2.1` |

In `mavenplan`: `Value.Keep *Kept` is part of the record. In the encoded plan a row states the scope and
the exclusions of a new managed entry itself (`Edit.Scope`, `Edit.Exclusions`), and `ApplyEdits` writes
them. `Change.Drops` and `Sources.Drops` are gone.

## The files of the target that a resolution read

A parent that a module reaches by `relativePath`, and that is no module and perhaps not named `pom.xml`,
decides versions as a manifest does. Nothing named it, so a reader could not tell that it had changed.

- `maven.Graph.Files []string` (new): the target-relative paths of every file of the target that the
  resolution read, sorted, each once: the file itself, its parents in the target, the BOMs that it imports
  from the target, and the same for every module of the project that was collected, also one that lost
  later. `Explanation.Graph` carries the same. A member that the file does not need is not in the list.
  `TestGraphNamesTheFilesItRead`.
- `mavenproject.Resolve` takes the union over the members, removes every member's own file (the module
  names that one with its digest already) and returns the rest in `Inventory.Files`, each with the SHA-256
  of its bytes. `TestOtherFilesOfTheTarget`.
- `inventory` in this module has the section. **The repository's own `audit/internal/inventory` needs the
  same**, and stays the source of truth in everything else:

  ```go
  // in Inventory, after Limits
  Files []File `json:"files,omitempty"` // sorted by path; absent when there is none

  type File struct {
      Path   string `json:"path"`   // relative to the target
      SHA256 string `json:"sha256"`
  }
  ```

  `Encode` and `Decode` refuse: a path that is not clean, not relative, leaves the target, holds a
  backslash or is `.`; a list that is not sorted or names a path twice; a digest that is not 64 lower-case
  hex digits; and a list that is present and empty. The checks are `checkFiles` in
  `inventory/inventory.go`, the tests `TestFilesOfTheTarget` and nine rows of `TestRefusals`.
- The Agent binds these files to the commit as it binds each module's manifest.

## Limits

| Kind | Subject | Since |
|---|---|---|
| `registry_documents_not_read` | `group:artifact:version: reason`, the package whose POM, parent or BOM is held and cannot be used | New |
| `registry_profiles_not_judged` | `document: profile: reason`. The document is `group:artifact:version`, or the path of another module of the project. The reason is one of "its condition is about the computer that builds", "the project states no Java level", "its property counts as not set" | New |
| `managed_not_applied` | | Removed |
| `java_level` | Unchanged form; more cases | Changed |
| All others | Unchanged | |

A package with `Invalid` is in the inventory without dependencies, exactly as in Maven's own tree. It is
no gap: the project stays `Resolved`, and the limit passes through `mavenproject` unchanged
(`TestUnusableDocumentIsALimit`, and the case "a package whose document is no POM" of `TestOutcomes`).

## Fixtures

| Package | Size | What |
|---|---|---|
| `maven/testdata` | 1,552 KiB, 72 KiB more than in the commit | `cases` 551, `probe` 317, `edits` 144, `oracle` 529 (thirteen sets with 4,339 modules, the generator, the runner), `versions` 12 |
| `mavenorder/testdata` | 44 KiB | The answers of the resolver's own classes |
| `cyclonedx/testdata` | 126 KiB | Unchanged |
| `cmd/mavenplan/testdata` | 5 KiB | `render.md` changed by one line |

`maven/testdata/cases/documents.json.gz` and `maven/testdata/probe/documents.json.gz` grew by 21 KiB:
the POMs of every version of the two ranges. They were completed offline with
`go test ./maven -run ... -record -repository <a local Maven repository>`.

## `deps.dev/util/maven`: does it still earn its place?

Barely. The resolver uses it for the XML types of a POM (about 60 references in 7 files), for
`MergeParent`, and for one profile condition at a time. It costs: one `// indirect` requirement, five
work-arounds that `NOTES.md` lists, one stated difference from Maven (`<optional>yes</optional>` makes
the library refuse a document that Maven reads), and a JDK condition that is not Maven's own rule.

Dropping it is not nearly free, so I did not do it. It takes:

1. One file of POM types with the same field names (`Project`, `Parent`, `Dependency`, `Exclusion`,
   `Profile`, `Activation` and its three parts, `Repository`, `Relocation`, ordered `Properties`, the
   list of versions), with text that is trimmed and a boolean that takes any text. About 130 lines.
2. Maven's own rule for a JDK condition (prefix, `!`, or a range over the first three numbers), on
   `mavenorder`. About 50 lines. This is the one place where a result can change, so `TestJavaLevel`
   needs a look row by row.
3. A mechanical rename in `pom.go`, `profile.go`, `source.go`, `account.go`, `artifact.go`, `origin.go`
   and `replace.go`.

The gain: no requirement at all in `go.mod` for the resolver, `reg-badopt` becomes Equal, and notes 4
to 8 go. I would do it as its own small slice with the saved sets as the gate.

## The gates, here

```text
gofmt -l .                       (nothing)
go vet ./...                     (nothing)
go mod tidy -diff                (nothing)
go test ./... -count=1           ok for all ten packages with tests
go test -race ./... -count=1     ok for all ten packages with tests
CGO_ENABLED=0 go build ./...     ok
```

`cmd/mavenplan` was run on the three samples and four small projects, live: see `out-two-parts/README.md`. `cmd/mavenaudit` was run only
as its own tests run it.

Against Maven's saved trees, with the code of the fourth review's fix round (2026-12-26):

| What | Modules | Equal trees | Both fail | Maven refuses, the resolver reads | Different with a limit | The resolver fails, Maven builds | Different without a word |
|---|---|---|---|---|---|---|---|
| The thirteen saved sets | 4,339 | 4,037 | 69 | 173 | 60, each recorded with its tree | 0 | 0 |
| The third reviewer's generator (`r706c/g1`, `g2`) | 5,610 | 5,183 | 427 | 0 | 0 | 0 | 0 |
| The second reviewer's generator (`r706b/w/a`, `b`) | 22,425 | 22,306 | 102 | 17 | 0 | 0 | 0 |
| My five random folders | 14,545 | 14,473 | 72 | 0 | 0 | 0 | 0 |
| Every real POM of the offline repository as a project's own file | 1,116 | 778 | 0 | 335 | 3 | 0 | 0 |
| The three samples, offline | 3 | 3: 78, 243 and 132 packages | 0 | 0 | 0 | 0 | 0 |

The second reviewer's set counts 22,425 and not 22,421 modules, because a root file for which Maven fails
before it knows the modules is now counted as a module that Maven refuses. The 60 of the saved sets are
16 that a limit names and 44 in which the resolver keeps what Maven drops.
