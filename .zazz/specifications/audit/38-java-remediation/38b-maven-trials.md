# Audit 38b — Where a version is written, and the project after a change

[Plan](README.md) · **Branch:** `audit-38b-maven-trials`, on `audit-38a-maven-copies`.
**Size:** about 14 counted files, plus fixtures. **Evaluator change:** none. No command uses the new functions yet.

## 0. Capability

The resolver package `audit/internal/parse/maven` answers two more questions. **Where is this version written?**
For each package of a file's graph it names the value of the project that sets the version, and the values that the
project could add to take the version over. **What does the project resolve to after a change?** It returns the
`pom.xml` files with one value changed or added, and the resolver of phase 1 resolves them as it resolves any
files. The tests run without network, against trees that real Maven wrote before and after each change.

**Why we need this.** A recommendation for Maven is a change of a value in a `pom.xml`
([D-11, D-12](README.md#shared-design-and-decisions)). Which value, and whether the change works, cannot be read
off the file: the cases of this page show a managed version that moves nothing, a property that moves a family
under a parent and nothing under an import, and a root that reaches three of six modules. So Audit tries the
change. This slice is the part that knows Maven. [38e](38e-maven-plan.md) decides with it and adds no Maven rule.

**State.** A scratch build of this page exists and equals real Maven on every edit of the cases
([change log](#10-implementation-and-review-change-log)). Sections 4 and 5 describe what was built and measured.

## 1. Required reading

- [Plan](README.md): D-11, D-12, D-28, [the cases](README.md#the-cases-real-maven-decides), and the
  [rules](README.md#rules-for-the-implementing-session).
- [37b](../37-java/37b-maven-resolver.md), section 4: the shape, the three rules, the reader of a POM and its
  accounting. This slice extends that reader and changes none of its results.
- The cases: `<container>/_test-findings/audit-38-cases/README.md`, with `cases/`, `cases-38b/`, `cases-review/`
  and Maven's results beside each.
- The library's source at the pins of 37b: `deps.dev/util/maven`, `Project`, `MergeParent` and
  `InterpolateDependencies`. The reader of phase 1 merges, imports and settles each entry itself; read it before
  the library.

## 2. Invariants

- `Resolve` keeps its signature, and its graphs and limits for every fixture of 37b.
- The package still reads only the registry and the files it is handed, and names no package, group or framework.
- **A value is something a file of the project writes, or could write.** No value names a document of the
  registry.
- **A change is checked by reading.** `Apply` returns files in which the reader finds the new text at the place of
  the value. Otherwise it returns an error and no files.
- A change of an existing value replaces the bytes of that text and no other byte of the file.
- **Maven's result decides.** Where this page and Maven's saved tree for a case differ, the tree is the rule.
- **A value that `Apply` would refuse is not offered.** The origin then has the reason.
- Nothing is written to disk. `Apply` does not change the map it is given.
- The result is the same for the same inputs: origins and reads are sorted.

## 3. Scope

| Files | New or modified | Change |
|---|---|---|
| `audit/internal/parse/maven/pom.go` | Modified | The one reader notes, for each entry it keeps, the document, the section, the profile and the text of the version; for an entry that came through an import, the import; for each property, the document that defines it |
| `audit/internal/parse/maven/origin.go` | New | `Explain`, `Origin` |
| `audit/internal/parse/maven/edit.go`, `tree.go` | New | `Value`, `Apply`: find a value in a file, replace its text, or add a property or a managed entry, in the file's own layout |
| `audit/internal/parse/maven/resolve.go` | Modified | The files of the target that a resolution read |
| `audit/internal/parse/maven/*_test.go` | New | Section 6 |
| `audit/internal/parse/maven/testdata/edits/` | New fixtures | The cases: the files before, `edits.json`, Maven's trees before and after each entry, the registry documents, the scripts |
| `docs/contributing.md` | Modified | One paragraph: how these fixtures were made |

**Out of scope:** which release a value should get, advisories, the plan, any command or saved file, exclusions,
removals, plugin versions, and writing a file of the target.

## 4. Decisions

### The shape

```go
// Value is one version text that a file of the project writes, or could write.
type Value struct {
    File     string    // the POM, by its path in the target
    Section  string    // "dependencies", "dependencyManagement", "parent" or "properties"
    Name     string    // groupId:artifactId of the entry as the file writes it, or the name of the property
    Profile  string    // the profile that holds the value; "" for the main part
    Text     string    // what the file writes now; "" for a value that would be added
    Current  string    // the version in force: Text when it is a version, else what the text stands for
    Line     int       // the line of the text; 0 for a value that would be added
    Artifact string    // the package whose releases are the candidates for this value
    Own      bool      // the value is the version of the package that was asked about
}

// Origin says how the version of one package of a file's graph is set.
type Origin struct {
    Package string  // groupId:artifactId
    Raise   *Value  // the nearest value of the project on the way to where the version is written
    Pins    []Value // values the project could add to take the version over; the first is tried first
    Reason  string  // why Raise is nil
}

type Explanation struct {
    Origins []Origin // one for each package of the graph
    Reads   []string // the files of the target that the resolution read
}

func Explain(ctx context.Context, registry Registry, file string, opts Options) (Explanation, error)

// Apply returns the files with one value set to a new text.
func Apply(files map[string][]byte, value Value, to string) (map[string][]byte, error)
```

A trial is `Apply`, once for each change, and then `Resolve` for each file whose `Reads` hold a changed file.
`Current` is new with review pass 1. The scratch build finds that version outside this package, with a small
reader of its own; it belongs here, with the one reader.

### Three rules

**Rule 1. The reader says where each version text stands.** It is the reader of 37b, not a second one. For each
declaration and each managed entry that it keeps, it notes the document that wrote the version text, the section,
the profile and the text before properties are replaced; for an entry that came through an import, also the
import that brought it; for each property, the document that defines the value in use.

**Rule 2. The place is the nearest version that decides. From there, walk back to the project.** Going back from
a package along the edges that brought it into the graph, the place is found at the first package that one of
these rows fits:

| The package on the way | The place |
|---|---|
| A file of the project declares it, and the declaration writes a version | The declaration |
| The management in use holds an entry for it, and the package was brought in by another package, or its declaration writes no version | That entry |
| Neither | Go on with the package that brought it in. A package that a module of the project brought in is looked up in that module's file |

A declaration without a version that no management fills is not in the graph: phase 1 leaves it out and names it
([37b](../37-java/37b-maven-resolver.md), the case `no-version`). So it has no origin. A declaration without a
version does not take the version of a parent's declaration with the same key; only management fills it.

Why "the first package whose version is decided" and not "the declaration at the start of the path": where a
managed entry sets the version of a package on the way, a change of the declaration above it moves nothing (the
case `managed-bringer`).

From the place, the value to raise is found by going back toward the file. The first row that fits ends the walk:

| What is met | The value |
|---|---|
| The text reads exactly one property, and a file of the project defines the value in use | That property |
| The text is written in a file of the project | That text. It can be a reference to a property that only a registry document defines; a caller that needs a version then takes the installed version of `Artifact` |
| The text is written in a document of the registry | The version text of the reference by which the project left its own files to reach it: the `parent` of a file of the project, or an import in a file of the project. The walk goes on with that text |
| A text that mixes text and properties, a property that no document defines, or one of the project's own coordinates such as `project.version` | No value, with the reason |

The first row also holds for a text that stands in a registry document: under a public parent that imports a BOM
by `${jackson-bom.version}`, a project that defines `jackson-bom.version` itself has that property as the value,
and raising the parent does not move the family (the reviewer's projects `p4`, `p3` and `p6`).

`Own` is true when the walk never left the package: the value is its own version, or a property that its own
version text reads. It is false for the old name of a relocated package, which has releases of its own. A module
of the project that stands in a graph has no value and no pin: its version is the project's own.

**Rule 3. What the project can add.**

- **A property.** One rule: the project can add the property that the **deciding version text** reads, when no
  file of the project defines it. The deciding text is the last version text on the way to the entry that stands
  in the resolved file or in a parent of it: the entry's own text, or the text of the import through which the
  entry came. Maven replaces the properties of that text with the values of the resolved file. It replaces those
  inside an imported BOM before the import, so a property there is out of reach.

  | The version is written | The project adds the property | Case |
  |---|---|---|
  | In a managed entry of a public parent, whose text reads the property | Every package of that property moves | `parent-property/add-property` |
  | In a BOM that a public parent imports, where the version text of the import reads the property | All that the BOM manages moves | `parent-import-property/add-property`, `p0` and `p1` |
  | In a BOM that the project itself imports by a plain version, where the entry inside the BOM reads the property | Nothing moves, so the property is not offered | `import-property/add-property` |

  A property pin is `Own` only when the deciding text is the package's own entry. The property of an import, or
  of a package that brings the copy in, is not: its text is a version of `Artifact`, the BOM or the bringing
  package, which can differ from the version of the package.
- **A managed version** for the package is offered unless the place is a declaration of the package with its own
  version text (the case `declared-beats-managed`), or a file of the project writes the version already, where it
  is raised.
- **The order** is the property first, then the managed version. Each is offered for two files: the file of the
  project that is highest on the resolved file's own line of parents, then the resolved file itself, when they
  differ (the cases `modules` and `root-property`).
- **What a managed version replaces** ([D-28](README.md#shared-design-and-decisions)). A managed entry of the
  project takes the place of the whole entry in force, not of its version: in the reviewer's projects `e0` and
  `e1`, the excluded package comes back and a `test` package becomes `compile`. This page adds nothing for it,
  because phase 1 already says where it can happen: the limit `managed_not_applied` of
  [37b](../37-java/37b-maven-resolver.md) names each managed entry that sets a scope or exclusions for a package
  that the file does not declare, and those are the packages for which a managed version is offered. 38e reads
  the limit and puts `drops` on the change; the row tells the owner to repeat what is dropped
  ([38d](38d-manifest-change-rows.md)). `Apply` writes the group, the artifact and the version only. Why it does
  not write a scope or exclusions: the resolver applies neither, so no trial could show the difference. Lost:
  the row says that a scope or exclusions are dropped, not which ones.

Why these three rules and not a model of Maven's choice: a wrong value costs a trial that clears nothing, and the
trial says so. A rule about what Maven will do after a change would be believed.

**Two forms that the property rule covers and no case shows:** an import, and a declaration, in a file of the
project whose version text reads a property that only a public parent defines. The session adds one case for each
and lets Maven decide (criterion 11).

### The other decisions

- **Finding a value in a file.** `Apply` reads the file as XML tokens and finds the element by the section, the
  name and the profile. The text it finds must equal `Value.Text`. It replaces that text. Why not write the model
  back: the file after the trial is then the file the owner would have, byte for byte, apart from one text.
- **`Apply` reads strictly, the resolver's reader does not.** A file can be resolved and not changed. Then no
  value of that file is offered.
- **`Name` is the name as the file writes it,** such as `${project.groupId}:x`, because `Apply` sees the file
  only. `Artifact` has the properties replaced.
- **Adding a value.** A property goes into `properties` of the main part, a managed entry into
  `dependencyManagement/dependencies` of the main part, with the group, the artifact and the version only, in the
  indentation and line ends of the file. A section that is missing is created. A managed entry is written after
  the entries that exist. Why the place does not matter: the case `import-property` gave the same result before
  and after an import.
- **What a managed version cannot move.** It has no classifier and no type, so it does not move a package that
  the graph holds only with a classifier or as another type. The trial shows that nothing moves, and 38e leaves
  the copy with that reason. No rule here decides it.
- **A value inside a profile** is found and raised where it stands. Nothing is added to a profile.
- **A range as the text** is a value like any other: the new text replaces it.
- **`Current`** is the version that the value stands for now, so that a caller can tell which releases lie
  above it without knowing Maven. For a text that is a version it is the text. For a reference to a property and
  for a range it is the version of `Artifact` that the resolution chose. For a property to add it is the value
  that the property has in the document that defines it. For a managed version to add it is the version of the
  package in the graph.
- **`Reads`** names every file of the target that the resolution of this file read: the file, its parents in the
  target, the files of the modules that its graph passes through with their parents, and BOMs that are modules of
  the project. Why: a change of a file can only move a module that read it, so a trial resolves only those again
  (the case `modules`: a change in `a` moves `a`, `d` and `e`).
- **`Artifact`** is the package whose list of releases the value takes its candidates from: the package itself,
  the parent, the import, or, for a property, the entry whose version text reads it. When several entries read
  one property, it is the first by name. It can differ between two modules that read the same property; 38e
  groups values by file, section, profile and name.
- **Two versions of one package in one graph,** as two classifiers can give, have one origin: that of the nearest.
- **A value that is set outside the files**, such as `-Drevision=` in `.mvn/maven.config`, a profile of
  `settings.xml` or the command line, is not found. The reason says that no file of the project writes it.

### The cases

Each case is a small project with made-up coordinates and few real dependencies. `before/` is the project,
`after-<edit>/` is the project with one edit made by hand, and `edits.json` names each edit as a value and a new
text. What Maven 3.9.12 gave on 2026-12-25:

| Case | The project | The edit | Maven, after the edit |
|---|---|---|---|
| `pin-transitive` | Declares `httpclient`, which brings `commons-codec` 1.11 | A managed version `commons-codec` 1.15 | `commons-codec` is 1.15 |
| `declared-beats-managed` | Also declares `commons-codec` 1.11 | The same managed version | Nothing moves |
| | | The declaration's version to 1.15 | `commons-codec` is 1.15 |
| `project-property` | A managed entry and a declaration, each with a version from a property of the file | The first property to 1.15 | `commons-codec` is 1.15 |
| | | The second to 2.15.1 | `commons-io` is 2.15.1 |
| `parent-property` | A parent from the registry that manages two Tomcat packages by one property | The property `tomcat.version` added, 9.0.37 | Both are 9.0.37 |
| | | A managed version for `tomcat-embed-core`, 9.0.37 | That one is 9.0.37; `tomcat-embed-websocket` stays at 9.0.36 |
| | | The parent to 2.3.12.RELEASE | Both are 9.0.46 |
| `import-property` | The same entries through an import | The property added | **Nothing moves** |
| | | The managed version, written after the import, and written before it | `tomcat-embed-core` is 9.0.37, both times |
| | | The import to 2.3.12.RELEASE | Both are 9.0.46 |
| `two-imports` | Two imports that manage Jackson; the first gives 2.10.5 | The first to 2.11.4 | The three Jackson packages are 2.11.4 |
| | | The second raised | Nothing moves |
| `modules` | A root with six modules. `a`, `b`, `d` and `f` inherit from it; `c` and `e` are listed and do not. `a`, `b` and `c` declare `httpclient`; `d` and `e` need `a`; `f` holds no `commons-codec` | A managed version `commons-codec` 1.15 in the root | 1.15 in `a`, `b` and `d`. `c` and `e` stay at 1.11. `f` gets no package |
| | | `httpclient` to 4.5.14 in `a` | It moves in `a`, `d` and `e`, with `httpcore`. `b` and `c` stay. `commons-codec` stays at 1.11 everywhere |
| | | The managed version in `c`, and in `e` | That module only |
| | | `plan`: the managed version in the root, in `c` and in `e`, together | 1.15 in all five modules that hold the package |
| `root-property` | A root whose managed entry reads a property; two modules inherit | The property in the root to 1.15 | Both modules |
| | | The property added to one module | That module only |
| `raise-bringer` | Declares `httpclient` 4.3.6 | It to 4.5.13 | `commons-codec` 1.6 becomes 1.11, `commons-logging` and `httpcore` move too |
| `managed-bringer` | Declares `fluent-hc` 4.5.13 and manages `httpclient` at 4.3.6 | The managed entry to 4.5.13 | `httpclient` is 4.5.13 and `commons-codec` 1.6 becomes 1.11 |
| | | The declaration of `fluent-hc` to 4.5.14 | Nothing below it moves: `httpclient` stays at 4.3.6 |
| `parent-import-property` | A public parent that imports a BOM by `${jackson-bom.version}`; the project declares `jackson-databind` | The property `jackson-bom.version` added, 2.11.4 | The three Jackson packages 2.11.0 become 2.11.4 |

The first nine cases have 21 edits and one plan of three. The last two were written during the scratch build and
bring the count to 11 cases and 25 entries of `edits.json`.

**Cases to add from review pass 1.** The reviewer's projects are in `cases-review/`, with Maven's trees in
`out-review/` and a summary of what differs. The session turns them into cases of the same form. **Real Maven's
result decides;** the column says what Maven gave for the reviewer's files on 2026-12-25.

| Case to add | Before, and the edit | Maven |
|---|---|---|
| `parent-two-properties` | `p0`; the properties `jackson-bom.version` 2.11.4 and `spring-framework.version` 5.2.15.RELEASE added, as in `p1` | The three Jackson packages become 2.11.4; `spring-core` and `spring-jcl` become 5.2.15.RELEASE |
| `project-defines-import-property` | `p4`: the project defines `jackson-bom.version` 2.11.0 under the public parent 2.3.1.RELEASE. Edit 1: the parent to 2.3.12.RELEASE, as in `p3` | Jackson stays at 2.11.0. Spring moves to 5.2.15.RELEASE |
| | Edit 2: the project's property to 2.11.4, as in `p6` | The three Jackson packages become 2.11.4 |
| `pin-replaces-entry` | `e0`: the root manages `httpclient` with an exclusion and `commons-codec` with the scope `test`; `app` inherits and needs `lib`. The edit: managed versions for both in `app`, as in `e1` | In `app`, `commons-logging` comes back and `commons-codec` becomes `compile`. **Stated,** not equal: the resolver applies no managed scope and no managed exclusion (37b). The test asserts the limit and keeps Maven's trees beside it |

**Fixtures.**

- The project files, `edits.json`, Maven's trees and the scripts come from
  `<container>/_test-findings/audit-38-cases/`. Where the folder is missing, the session writes the projects from
  the tables, makes each edit by hand, and runs Maven on them in the container of
  [step 0](../../../evaluation/audit-java-step-0.md#to-repeat-it), with
  `org.apache.maven.plugins:maven-dependency-plugin:3.11.0:tree -DoutputType=json` in every variant.
- The registry documents are recorded once, by the resolver against Maven Central, in the form of 37b's
  fixtures; the cases share one file of saved documents, because most read the same ones. From then on every test
  is offline. If the fixtures of this slice pass 1 MiB together, the pull request says why.

## 5. Acceptance criteria

"Offline" means the saved documents as the registry, and no socket.

1. Offline, for each entry of `edits.json`, single edits and the plan of three: `Apply` on the files of `before/`
   with the values and the texts of the entry, then `Resolve` of every module, gives the packages, versions and
   scopes of Maven's trees for `after-<edit>/`. `TestEditsEqualMaven`, one row for each entry, named as in
   `edits.json`. The cases to add join it, except the stated one.
2. The same test asserts, for each entry, that resolving the files that `Apply` wrote and resolving the files of
   `after-<edit>/` give equal graphs and limits.
3. Offline, every `before/` gives Maven's trees for it. This is 37b's promise on new projects; a difference is
   a halt, not a repair in this slice. `TestCasesBeforeEqualMaven`.
4. `Explain` gives these origins. `TestOrigins`, one row each:

   | Case, module, package | `Raise` | `Pins` |
   |---|---|---|
   | `pin-transitive`, `commons-codec` | The declaration of `httpclient`, text `4.5.13`, not own | A managed version in `pom.xml` |
   | `declared-beats-managed`, `commons-codec` | Its declaration, text `1.11`, own | None |
   | `project-property`, `commons-codec` | The property `codec.version`, text `1.11`, own | None |
   | `project-property`, `commons-io` | The property `io.version`, own | None |
   | `parent-property`, `tomcat-embed-core` | The `parent` of `pom.xml`, text `2.3.1.RELEASE`, not own | The property `tomcat.version`, own; then a managed version |
   | `import-property`, `tomcat-embed-core` | The import of `spring-boot-dependencies`, not own | A managed version only |
   | `two-imports`, `jackson-databind` | The import of `jackson-bom`, text `2.10.5` | A managed version |
   | `modules`, `a`, `commons-codec` | The declaration of `httpclient` in `a/pom.xml` | A managed version in `pom.xml`, then in `a/pom.xml` |
   | `modules`, `c`, `commons-codec` | The declaration of `httpclient` in `c/pom.xml` | A managed version in `c/pom.xml` |
   | `modules`, `e`, `commons-codec` | The declaration of `httpclient` in `a/pom.xml` | A managed version in `e/pom.xml` |
   | `modules`, `d`, the module `a` | None; the reason says that it is a module of the project | None |
   | `root-property`, `b`, `commons-codec` | The property `codec.version` of `pom.xml`, own | None |
   | `raise-bringer`, `commons-codec` | The declaration of `httpclient`, text `4.3.6`, not own | A managed version |
   | `managed-bringer`, `commons-codec` | The managed entry of `httpclient`, text `4.3.6`, not own. Not the declaration of `fluent-hc` | A managed version |
   | `parent-import-property`, `jackson-databind` | The `parent`, not own | The property `jackson-bom.version`, not own, with the BOM as its artifact; then a managed version |
   | `project-defines-import-property`, `jackson-databind` | The project's property `jackson-bom.version`, text `2.11.0`, not own, with the BOM as its artifact. Not the `parent` | A managed version |

5. Every package of every graph of the probe and of the cases has an origin with a value to raise or a reason.
   `TestEveryPackageHasAnOrigin`.
6. `Reads`: in `modules`, the resolution of `e` read `e/pom.xml`, `a/pom.xml` and `pom.xml`; that of `c` read
   `c/pom.xml` only. Resolving only the modules whose `Reads` hold the changed file gives, for each entry of
   criterion 1, the same result as resolving all. `TestReadsBoundATrial`.
7. `Apply`, on files written in the test, `TestApply`:
   - a value in the main part and one in a profile are each replaced, and the rest of the file keeps its bytes;
   - a property and a managed entry are added to a file that has the section and to one that has not, in the
     file's indentation and line ends;
   - a text that is not at the place, a name that two entries of the section share, a section that is none of
     the four, and a file that is not XML each return an error and no files;
   - a value whose section is `parent` replaces the version of the parent reference;
   - the map that was given is unchanged.
8. `Current`, on the cases: `1.11` for the property `codec.version` of `project-property`; `9.0.36` for the
   property `tomcat.version` to add in `parent-property`; `2.11.0` for `jackson-bom.version` to add in
   `parent-import-property`; `1.11` for the managed version to add in `pin-transitive`; and, with a file written
   in the test, the chosen version for a declaration whose text is a range. `TestCurrent`.
9. Values that no file writes, with files written in the test: a version from `${revision}` that no document
   defines, a text `${a}.${b}`, and a version `${project.version}`. Each gives no value and its reason, and the
   resolution is that of 37b. A value of a file that the resolver reads and `Apply` would refuse is not offered.
   `TestValuesOutsideTheFiles`.
10. What a pin would drop, `TestLimitNamesWhatAPinDrops`: in `pin-replaces-entry`, with the managed entries
    moved from the root into a parent document of a registry written in the test, a managed version is offered
    for `httpclient` and for `commons-codec` in `app`, and the limit `managed_not_applied` of `app` names
    `httpclient` with `exclusions` and `commons-codec` with `scope`. In `e0` as it is, where the root of the
    project holds the entries, no managed version is offered and the root's entry is the value to raise.
11. The two forms without a case: the session writes a project for each (an import, and a declaration, in a
    file of the project whose version text reads a property that only a public parent defines), runs Maven before
    and after the property is added, and adds both to criteria 1 and 4. Where Maven moves nothing, the property is
    not offered, and the rule of section 4 is corrected in the change log.
12. The tests of 37b pass unchanged, and two runs of `TestOrigins` give equal results byte for byte when encoded.
    Run under `-race`.

## 6. Test strategy

- **Expected values come from Maven's trees,** never from the resolver's own output. Criterion 4 is the exception:
  an origin is a statement about files, and each row is confirmed by an entry of criterion 1 that moves the package
  when that value is changed, or does not when the table says "None".
- A form that a later review finds is a new case with Maven's trees, not a new rule, unless it breaks one of the
  three rules.
- `pin-replaces-entry` is the one stated case. It records a difference that phase 1 knows and that only real
  Maven shows.
- Not tested here: which release to choose, and whether a change clears an advisory.

## 7. Execution sequence

**First failing test:** `TestEditsEqualMaven`, the row `pin-transitive/add-managed`. It fails because `Apply`
does not exist.

1. The fixtures: the cases, Maven's trees, the recorded documents. `TestCasesBeforeEqualMaven`.
2. `Apply` for a managed entry and a property, and criterion 1 for the edits that add.
3. `Apply` for an existing value, and the rest of criteria 1 and 2.
4. The reader's notes, then `Explain`. Criteria 4 and 5.
5. `Reads`. Criterion 6.
6. Criteria 7 and 9.
7. The cases to add, `Current`, and the two forms without a case. Criteria 8, 10 and 11.

Where the scratch build is taken over, steps 1 to 6 are done; the session starts at step 7 and then moves the
code and the fixtures into the repository.

## 8. Halt conditions

- A `before/` of a case differs from Maven. The resolver of phase 1 is then wrong on a plain project; record the
  case and stop.
- An entry of criterion 1 differs from Maven and the difference is not in `Apply`: the resolver handles a form of
  management or inheritance other than Maven does.
- An origin of criterion 4 needs code that names a package, a group or a framework.
- A third case in a row needs a new row in the table of property pins. Then the rule "the deciding version text"
  is wrong; stop and say which case.

## 9. Definition of done

- [ ] Criteria 1 to 12 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The pull request lists the three rules with their tests and the cases with Maven's result for each edit.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

**Scratch build, 2026-12-25.** `origin.go`, `edit.go` and `tree.go` were built outside the repository. Maven's
saved trees and the resolver's never differ: 11 cases, 25 entries. What the build changed in this page:

- The place is the nearest version that decides, not the declaration at the start of the path (rule 2; the case
  `managed-bringer`, confirmed by Maven).
- The property pin is one rule, "the property that the deciding version text reads" (rule 3; the case
  `parent-import-property`, confirmed by Maven). The page had offered it only for an entry reached through
  parents.
- A module of the project has no value. `Name` is the name as the file writes it. `Own` is false for the old name
  of a relocated package. The project's own coordinates are never raised or pinned. A value that `Apply` would
  refuse is not offered. `Reads` holds BOMs that are modules. Two versions of one package have one origin.

**Review pass 1, 2026-12-25.**

| Finding | Outcome |
|---|---|
| 1, boulder: the property that an import inside a registry parent reads is missed | Fixed. Rule 3 is the general rule; the table has the three measured arrangements; criterion 4 has the rows for `parent-import-property` and for a project that defines the property itself. The reviewer's `p0`, `p1`, `p3` and the designer's `p4`, `p6` were run with Maven and are cases to add |
| 9, pebble: no answer for a declaration without a version | Fixed. Rule 2 says where the place is when management fills the version, and that a declaration that nothing fills is not in the graph |
| From the build: the lower end of a search | Added. `Current` gives the version that a value stands for, so 38e needs no rule for a property reference or a range |
| 12, pebble: a pin drops the managed scope and exclusions of the entry it replaces | Fixed as a statement, not as a repair, and without a new field: the limit `managed_not_applied` of phase 1 names the entries, 38e puts `drops` on the change, 38d prints it. `e0` and `e1` were run with Maven and are the stated case `pin-replaces-entry` (criterion 10). Not done, with the reason in rule 3: `Apply` does not write the scope and the exclusions |
