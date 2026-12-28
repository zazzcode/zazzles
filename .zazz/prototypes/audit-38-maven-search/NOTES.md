# Notes on the Maven resolver (37b)

## Maven instead of the page's words

No "Equal" case needed this: the page's rules give Maven's saved result for the probe and for all cases.
Three points go past the page. They were read from the method references in `maven-model-builder` 3.10.0, and Maven
3.9.12 has since confirmed each with a case of its own.

1. **Two declarations with one key in one POM: the last one counts**, at the place of the first
   (`DefaultModelNormalizer.mergeDuplicates`). The library keeps the first. Case
   `duplicate-declaration`.
2. **An active profile's declaration or management entry replaces the one of the main part** with the same key. The
   library appends it, so the main part wins. Case `profile-override`; the management entry is only in
   `TestWhichEntryCounts`.
3. **A declaration without a version does not take the version of its parent's declaration** with the same key; only
   management fills it. The library fills it. Case `child-no-version`: Maven fails, so Audit names the declaration.

## The core: Maven's two steps (since the review of 2026-12-25)

The version selection of `deps.dev/util/resolve` is gone. The package now does what Maven's resolver does, in the
same order, and `deps.dev/util/resolve` with gRPC and protobuf is no longer needed.

1. **Collect** (`collect.go`). Every dependency becomes a node of a tree. While a dependency is read, the exclusions
   of the way to it are applied, then the file's management (version, scope and optional mark below the first level;
   exclusions everywhere), then the version text is turned into versions (a range gives one node for each listed
   version), then the package is read and its relocations are followed. The same package below the same exclusions,
   stated with the same type, has its dependencies collected once and shared. A package that is its own ancestor
   takes the ancestor's dependencies.
2. **Settle** (`groups.go`, `settle.go`). Nodes of one artifact (group, artifact, extension, classifier) are one
   group, and a relocated node joins the groups of its old and new names. Groups are settled from the file outwards.
   In a group the nearest node wins, the first of equals; a range is hard and overrules an earlier choice; of the
   versions of one range the highest wins. The winner takes the scope that the file declares or the widest that a path
   hands down. Losers go with everything below them.
3. **Once more with the settled versions** (`resolve.go`). Maven resolves a project before each step of a build that
   needs it, and from the second time on it asks for every declaration at the version that the first time settled.
   The trees that `dependency:tree` prints and the inventories that Maven's plugins write are of such a later time.
   So when a declaration's version was overruled, or it is a range, the two steps run again with the settled
   versions. Without this, 3 of the reviewer's cases print another tree than Maven (`stale-soft`, `stale-hard`,
   `range-soft-near`).

What follows Maven to the letter, because the result depends on it:

- **The order of work where artifacts need each other in a circle.** Maven keeps the groups below a group in a Java
  hash set and walks it in table order (`javaorder.go`).
- **The version order** is the resolver's own, in the leaf package `mavenorder`, compared with its classes on 146
  versions and 37 requirement texts. `mavenversion.Compare` is the same order, so Audit has one. `1.0` and `1.0.0` are one version, `2.01` is `2.1`.
- **The merge of POMs happens before properties are replaced**, by the key that the POMs write. Two declarations
  that only a property makes equal both stay; Maven then takes the higher version and the scope of the first.
- **Management of one POM with two entries of one key.** With a parent that has management, or with an import, the
  last one stays at the place of the first. Otherwise both stay, and each value comes from the first that states it.
- **Types.** `test-jar` is the JAR with the classifier `tests`, `ejb` and `maven-plugin` are the JAR, a `war`, `ear`
  or `rar` is not followed: Maven's own table. Management is looked up by the type that is written.

## Where the library forced another mechanism

4. **`ProcessDependencies`, `Interpolate` and `MergeProfiles` are not called for a whole project.** They drop entries
   without a word. The reader merges, imports and settles each entry itself, and uses the library for the types,
   `MergeParent` (coordinates and properties) and `MergeProfiles` on one condition at a time.
5. **Profile conditions are asked one at a time**, because the library evaluates none without a Java version. A
   leading `!` on a JDK condition is handled here; the library does not know it.
6. **Properties are replaced here** (`replace.go`), each property once for a model. The library builds its map for
   every text and has no bound. `project.*` and `pom.*` are the model's own values; a bare `version`, `groupId`,
   `artifactId`, `packaging` or `parent.version` is one when no property has the name.
7. **An empty `<relativePath/>`** means the registry. The library's model cannot tell it from an absent one, so it is
   read from the file's own tree.
8. **`<optional>yes</optional>`** in a document of the registry: the library refuses the document, so the package is
   marked `Invalid`. Maven reads it as "not optional".

## Choices where the page leaves room

12. `declarations_not_read` is for entries that a file of the target holds: the resolved file, the files of the target
    that it inherits from or imports, and members in its graph. An entry that a document of the registry holds goes to
    `registry_declarations_not_read`, also when the project inherits or imports it. The subject names the POM that
    holds the entry, so one entry of a shared parent is one subject. When a declaration of the project takes an unset
    version from such an entry, the declaration itself is left out and is the project's.
13. For a member that another member needs, what was left out is named `declarations_not_read` with that member's path.
14. A parent that is not at its `relativePath`, and an imported BOM, are looked up among the members before the
    registry. The page says this for dependencies only and sends such a parent to the registry.
15. `java_level` and the profile limits of the file come from files of the target. A profile in a document of the
    registry, or in another module, that the files cannot judge and that would change what the document requires is
    named in `registry_profiles_not_judged`. Only a declaration that Maven follows, a management entry and a
    property that a text of the model reads count.
16. An import cycle leaves the import out with a reason. A scope that Maven does not define counts as `compile` in
    the graph; Maven keeps the text and treats the dependency as a `compile` one.
17. The address in `repositories_not_contacted` loses its user part, query and fragment, which can hold a credential.
    Maven Central's own address is not named.
18. More bounds: a text longer than 1 MiB after replacement, 32 MiB of replaced text in one resolution, and
    250,000 collected dependencies. In a file of the target the first is `Unreadable`; in a document of the registry
    it marks the package.
19. `Change` gives `unknown` when the target is not higher, as `VersionChange` does today. `MatchRange` returns
    (matched, understood), the type `RangeMatcher`. `Compare` puts a text that the library cannot read below every version.
20. `HTTPRegistry` keeps what it read in memory, so one registry for all members of a project reads each document once (D-6).

21. All cases share one file of saved documents, because most read the same ones. `-record` reads and adds what is missing.

## Open points

- A property condition counts as "the property is not set", also when it names a property that every build has,
  such as `java.version`. In a file of the target `profiles_not_active` names such a profile, in other documents
  `registry_profiles_not_judged`.
- Maven judges a JDK condition by the Java that runs the build. The resolver judges it by the level that the project
  states, and `java_level` says so.
- A file of the target is read strictly in the elements that the resolver reads. An unknown element inside `build`,
  `reporting` and the like is not refused, where Maven refuses the file.
- A range reads the POM of every version in it, as Maven does. An open range on a package with many versions is many
  documents.
- A range on a name of the project is answered from the members only: the registry is not asked for such a name.
  `registry_not_asked_for_own_name` names it.
- Where a circle of artifacts meets ranges, Maven 3.9.12 can end with a `StackOverflowError`. The resolver gives a
  graph and says nothing: there is no Maven result to differ from.
- Digits that are not ASCII, and the Turkish dotless i, sort differently from Java in a version.
- Maven 3.9 activates a profile by the property `packaging`. The resolver counts it as not set, and names the
  profile as it names every other one with a property.
- Unknown packaging, a build extension that is not held, and a prefix on the root element (`<m:project>`) are
  refused by Maven for a file of the project and not by the resolver.
- `Retry-After` is honoured without a limit, as in the advisory client. Only the context ends a long wait.
- Maven itself does not end on a circle of relocations. The resolver marks the package `Invalid`.

## A pin keeps what management sets

A managed version that is added to a file takes the place of the entries that the file inherits or imports for the
package. Maven then applies neither their scope nor their exclusions: the excluded package is back, and `test`
becomes `compile` (the reviewer's projects `e0` and `e1`). So a pin carries what the management of its file sets
(`Value.Keep`), `Apply` writes it into the new entry, and the plan passes it on (`Change.Keep`). Maven's trees for
the kept form are the expected values of `TestPinUnderInheritedManagementKeepsScopeAndExclusion`. `Drops` of the plan
stays empty.

## Bytes that are no UTF-8 (since the pass after the fifth review)

- **One rule, no table.** A text that is neither UTF-8 nor UTF-16 is read byte by byte: each byte is the character
  with its number, and a byte that is no letter of ISO-8859-1 gets a letter of its own, U+4E00 plus the byte.
  The declared encoding is not read. The round before read ISO-8859-1 by a list of its names and every other
  encoding with `_` for such a byte: one more alias (`ISO8859_1`) and two properties that differ in one byte
  showed that both halves were fragile.
- **Why U+4E00.** The reviewer's trial used U+0100 plus the byte. Go's XML reader takes the names of XML 1.0's
  fourth edition, which has no U+01F7, so `<v÷>` would be refused. The 256 characters from U+4E00 are all letters
  there.
- **The editor reads the same text.** The mapping has a way back, so `Apply` edits the decoded text and writes
  the bytes of the file again. Before, the editor read `_` at the places of the bytes, and a value whose name was
  no ASCII was not offered.
- **A control character needs no letter of its own.** A test showed it: the reader replaces it by `?` at its
  place, as in a UTF-8 file, and the way back keeps the byte.

## What Maven calls invalid (`validity.go`), since the fourth review

The build before judged what Maven's validation judges, form by form, for a package's POM and for a file of the
project. Two reviews found forms on both sides, and the last one found files that Maven builds and the resolver
refused. So the approach changed to "refuse less":

- **A file of the project** is refused only when it is no XML that can be parsed to its end, when its root is not
  `project`, or when something stands outside that root. Nothing else is judged. `problem` returns nothing for a
  file of the project.
- **The POM of a package** is `Invalid` by the rules of `problem` and `entryProblem`, and by the reader for a
  document that cannot be parsed or holds a part twice. Each rule has cases in the set `package-forms` or
  `invalid` in which Maven drops the dependencies, and cases in which it keeps them. The specification lists the
  rules with their cases.
- **Three things were rules before and are none now,** because Maven's answer depends on the computer that builds:
  a property that names itself (`<foo>${foo}</foo>`: Maven asks the computer, then the model); a `system` file
  below a property that is not set (`${maven.home}` is set where Maven runs, `${toolsjar}` is not); and what
  stands before the XML declaration.
- Two things that Maven refuses in a file of the project are named and not refused, as before: a declaration or an
  import without a version, and an entry in which a property is not set (`declarations_not_read`).
- An element that is written and empty (`<version></version>`, `<scope></scope>`) is not filled from management,
  as in Maven. The library's model cannot tell it from an absent one, so the reader keeps that from the
  document's own elements, with the `systemPath`, which the library's model does not have.
- A yes-or-no text that the library refuses (`<optional>yes</optional>`) is made empty before the library reads
  the document. Maven reads it as false.
- A character that XML does not allow, such as U+0001, is read as `?`. Go's reader refuses it and Maven's takes
  it. The replacement has the length of the character, so the places of the editor stay true.
- **The test has a direction.** A module in which the resolver calls a POM invalid and Maven's tree holds
  dependencies below that package fails, whatever limit is present. The other direction is recorded in the set,
  module by module, with the tree that the resolver gave.

## A value names the file of its entry

`Value.Type` and `Value.Classifier` are part of an entry's name, as in Maven's management. A pin for a package
with a classifier carries it, and a package with two files in the graph gets a pin for each. An entry of
management that sets a scope or exclusions and no version takes the version when it is pinned. No value is
offered that `Apply` would refuse.

## The files that a resolution read

`Explanation.Reads` is `Graph.Files`. `Graph.Passed`, the places where a parent was looked for and not taken, is
gone since the fourth review: Audit records the paths that it tried to read where it reads them.


`Graph.Files` names every file of the target behind a graph: the file, its parents in the target, the BOMs that it
imports from the target, and the same for every module that was collected, also one that lost later. A member that
was read only for its coordinates is not in the list. `mavenproject` returns the ones that are no member's own file
in `Inventory.Files` with their digests, so that a parent such as `parent/base.xml` is bound to the commit as a
manifest is.

## Inventory, discovery and scanner input (37c, 37d)

- **An edge can end at the module itself** (`to` is empty): a package that needs the module's own coordinates. The
  document accepts it, although 37c allows "" for `from` only. A walk of paths must expect the cycle.
- `Decode` uses `encoding/json/v2`, so a field in another case or a repeated field is refused. It also refuses an absent
  list, a manifest without its digest, and a digest that is not 64 lower-case hex digits.
- A member's `path` is relative to the project's directory; its `manifest` is relative to the target.
- `Discover` also returns the paths that are named and not among the files. A `<module>` or `relativePath` can mean a
  file or a directory, so both paths are named. The caller reads those that are files and calls again.
- A module that only a profile lists and that has no file fails the project, as the table of 37d says. Maven fails only
  when that profile is active.
- Listings in an ignored `pom.xml` below `target` do not count. A cycle below a root fails that root's project.
- `Resolve` stops at the first `Unreadable`: no later member can change the class, and each would ask a registry that
  does not answer. For `Unresolvable`, the documents of all members are named once, after the last file.
- When a file of the target itself cannot be read, such as one above 8 MiB, the reason names that file and not Maven
  Central.

## Trials (38b)

Maven's saved trees and ours never differ: all eleven projects and all 25 entries of `edits.json` are equal.
The points below go past the page or read it more exactly.

- **The place is the nearest version that decides.** Going back from a package along the edges that brought it in, the
  first package whose version management sets, or that a file of the project declares, is the place. The page names the
  declaration only. When a package on the way is managed, a change of the declaration above it moves nothing.
  Case `managed-bringer`: raising the managed entry moves `commons-codec`, raising the declaration does not.
- **A module of the project** in a graph has no value and no pin, with the reason. Its version is the project's own.
- **`Value.Name` is the name as the file writes it**, such as `${project.groupId}:x`, because `Apply` sees the file only.
  `Artifact` has the properties replaced.
- **A project's text that reads a property of a registry document** (`<version>${tomcat.version}</version>` below a
  public parent) is the value itself, by the second line of the walk. Its `Text` is then no version. A caller that needs
  one takes the installed version of `Artifact` from the graph.
- **`Own` is false for the old name of a relocated package.** That name has releases of its own.
- `project.version`, `project.parent.version` and the like are never pinned or raised: no properties section can set them.
- A value that `Apply` would refuse, such as one of two entries with one name, is not given; the reason says it.
- `Apply` places a value by the elements of the file, with the places of its bytes. A file can be resolved and not
  changed: one in UTF-16, an entry that stands twice, a name with a byte that the editor cannot read.
- **What an edge asked** (`Edge.Asked`): the version text before the file's management replaced it. For a package
  that was relocated it is the version that the relocation names. Maven's verbose tree prints the same as "version
  managed from": 70 and 341 such lines of two samples all have their edge, and the test quotes Maven for the
  relocated case.
- **The readers of a value** (`Value.Readers`): the packages of the graph whose version text reads the value,
  sorted. `Artifact` is the first of them. A management entry of a package that the graph does not hold is no reader.
- **A declaration without a version is a value** (`Graph.Unversioned`), with an empty text, and `Apply` writes a
  version into it, also inside a profile. The case is real and Maven answered for it, in the set `lost-version`:
  `spring-boot-starter-parent` 2.3.1.RELEASE manages `javax.servlet:jstl` and 4.2.0 does not. Maven builds the
  project, refuses it after the raise ("'dependencies.dependency.version' for javax.servlet:jstl:jar is missing"),
  and builds it again when the declaration has the version that it had.
- `Reads` also holds the files of BOMs that are members of the project.
- Two versions of one package in one graph (two classifiers) give one origin, that of the nearest.
- **Which property the project can add.** One rule: the property that the deciding version text reads. The deciding text
  is the last one on the way to the entry that stands in the resolved file or in a parent of it. Maven replaces its
  properties with the values of the resolved file. The arrangements, as Maven's saved trees show them:

  | The version is written | The project adds the property | Case |
  |---|---|---|
  | In a managed entry of a public parent, whose text reads the property | Moves every package of that property | `parent-property/add-property` |
  | In a BOM that a public parent imports, where the version text of the import reads the property | Moves all that the BOM manages | `parent-import-property/add-property` |
  | In a BOM that the project itself imports by a plain version, where the entry inside the BOM reads the property | Moves nothing | `import-property/add-property` |

  The property of the third row is the same `tomcat.version` as that of the first. Inside an imported BOM, Maven
  replaces it with the BOM's own value before the import. No case of its own shows two forms that the same rule covers:
  an import or a declaration in a file of the project whose text reads a property that only a public parent defines.
- **The property pin of an import, or of a package that brings another in, is not `Own`.** Its text is a version of
  `Artifact` (the BOM), and that can differ from the version of the package. A pin on a managed version is `Own`.

## Releases and times (38c)

- `Releases` reads what `maven-metadata.xml` lists, in its order. A document with another root is an error, so a page of a
  proxy does not look like a package without releases. The resolver reads the list for ranges with its own code, as before.
- `Modified` reads the document with GET, not HEAD. The document stays in memory for a later trial, so there is one
  request and one set of retries. A missing or unreadable `Last-Modified` is "not known", not an error.

## The plan (38e, package `mavenplan`)

- **A plan has two parts, and neither takes anything from the other.** The first part stays inside the major line of
  every value that it writes, companions included: raises inside the line, then pins inside it. The second part is
  searched when the first leaves an aim. It is a whole plan for the project as it is: the raises across the line of
  the values that lead to such an aim, then the raises and pins inside the line on top of them, then the pins across
  it. `Result.Inside` and `Result.Across` hold both in full, each with its open copies, its misfits and the look of
  the record that is the project with it. Before, the plan that crossed a line replaced the one that did not, and a
  person got only a migration.
- **Why the second part starts from the project as it is, and not from the first part.** Measured: with the first
  part applied, a new search clears 0 of verademo's 20 and 0 of `boot27`'s 15. The properties that the first part
  writes (`tomcat.version`, `jackson-bom.version`, `logback.version`) hold packages where the raise of the parent
  needs them higher. So each row of the first part says what the second does with it (`Change.Second`): the same
  step, another text, or not needed. A project that has the first part gets to the second by taking back the rows
  that are not needed and making the rows of the second.
- **The order of a part is true by construction.** Each step is accepted on top of those before it, and a step is
  accepted only when it clears an aim, so a part can be stopped after any step. Nothing is compared between two
  orders any more: `order.go`, `Result.Lines` and "the best plan is kept" are gone, because within a part every
  accepted step leaves fewer open aims.
- **A second part that is the first part again is not given.** When the search across the line accepts the same steps,
  there is one part, and it is the one of that search: it knows the routes across the line for the copies that it
  leaves (`guice`: the pin of Guava).
- **A search that ends in the second part gives the whole first part and no second.** What it had so far would say
  "not needed" of steps that it never reached.
- **Every candidate is tried on top of what was accepted before it.** So a part is a chain of resolutions that were
  seen, and two changes that undo each other cannot both be in it: the second does harm. The look of a part resolves
  every module once more with all its changes. It must give the same copies and the same misfits, or the part has no
  steps (`plan_not_confirmed`).
- **What "fits" claims is said in the plan** (`Claim`): what POMs state, and not that the project compiles or runs,
  not a family over several groups, not an API that moved to another name. No kind of misfit was added for these.
  What the record carries for a hint that code can change: `Change.Crosses`, the values that a step writes to
  another major line, with the package and both versions, and `Moves.Breaking`, the packages that it moves there
  without writing them.
- **A step must fit** (`fit.go`). An edge fits when the library gets the version that it asks for, or a higher one of
  the same major line. A misfit is `below` or `apart`, each with its size, or `across`. A look adds a misfit when it has one
  that the look before did not have, or had smaller. Fit is judged last, after every harm and after "clears nothing".
  An edge that asks by a range, by `LATEST` or `RELEASE`, or by a text with a property is not judged.
- **A candidate is completed before it is judged** (`companion.go`). Three rules read the companions off the look: a
  declaration that lost its version gets the one it had; a package that is held below, inside the major line, is set
  to what is asked; of two that are apart, the one at the lower version follows. Three rounds. A round whose look
  reads less than the one before it completed nothing, and the look before it is the candidate's. No fourth rule was
  needed for the three samples. In the first part no companion leaves its major line: two packages that are apart by
  a major line stay apart there, and the candidate does not fit.
- **A step has at most sixteen companions, counted as it is written.** A round costs one look, however many
  companions it has, so the bound saves nothing; it keeps a step readable. Eight sat exactly at real families
  (BenchmarkJava's LDAP packages, Netty). A candidate over the bound is completed all the same and is the copy's
  forced route, with the reason `fix_needs_many_companions` and every companion.
- **No row of a part changes nothing** (`trim`, `needed`). Each change of an accepted step is left out once; when
  the project resolves to the same without it, it is dropped. A candidate that its own companions make needless is
  dropped like any other row, and the first companion is then the change of the step. In `netty2` the raise of
  `netty-codec` with nine pins became a pin of `netty-buffer` with six.
- **"The one that stayed behind follows" is "the one at the lower version follows".** The look does not say which of
  the two moved, and moving the lower one up never lowers anything.
- **A companion sets a package with the package's own value:** the value to raise when it is the package's own, else
  its first pin. A companion never changes the value of the candidate itself.
- **A forced route** is a candidate that cleared a copy and is no step: it adds a misfit, or it has too many
  companions. A copy keeps the one that adds the fewest misfits; of two releases of one value that add as many, the
  lower one. The route names its changes, the copies that it cleared, its misfits, the look in which it was tried,
  and how far the search for the value went (`Looked`): how many releases there are on that side of the line, how
  many the facts rule out without a trial, how many were tried, from which down to which. With `Policy.Forced` the
  routes are tried after the steps of each part, each on top of the last, and those that still clear are the part's
  forced changes.
- **The search for one value** (`search.go`). The newest release is tried first. When it is refused for harm or for
  fit, the lowest release is tried: a release that asks for the next line of a package is too new, not too old.
  When the lowest is a target, the newest target lies between the two and is found by halving. When it is not, the
  search goes down from the newest in steps that double. Six refusals end it. "Two refusals for the same edges" is
  gone: it gave a value up after two neighbouring releases, and one release more or less changed the plan.
- **The target of a value** is, of the releases that clear an aim, do no harm and fit, the one that leaves the fewest
  advisories on the aims of the project, then the fewest misfits, then the lowest. The search takes the newest
  target and then the lowest release that leaves no more, by halving, and assumes that a later release leaves no
  more than an earlier one. A release that, by the facts alone, leaves more advisories on the packages whose
  version the value is, is not tried. `Policy.Target` set to `lowest` is the rule of before, kept for the decision
  D-13: the lowest release that clears what the newest clears.
- **A value is tried at every release that clears one of the aims whose version it is.** Before, a property that is
  the version of two packages was tried only at releases that clear both.
- **A raise across the line is judged by every aim that its value leads to.** It is tried only for a value that
  leads to an aim that the first part left. Before, its target was halved against the left aims alone, and the
  plan could hold a parent that leaves an advisory with a hard-coded property beside it.
- **A misfit that a step makes larger is one that the step adds, of any kind.** `apart` has the size of its
  distance, as `below` has: a patch, a minor step, another major line; `across` is always the last. Before, `apart`
  had one size, and a library that was a patch away from what it asks for could be put beside another major line:
  `slf4j-log4j12` 1.7.7 got `slf4j-api` 1.7.30 and would get 2.0.20 after the raise of verademo's parent. A field
  `Widens` named that on the row for a while; it is gone. The widened edge now gets a companion (`slf4j-log4j12`
  follows to 2.0.20, in the step of the parent) or refuses the step.
- **A change that would clear a copy is named before "no release is clear".** A forced route can take the package
  away, and that says more.
- **The releases of a value are those that every reader has** (`Value.Readers`).
- **Aims come from outside** (`Policy.Aims`); nil is every copy that the facts call affected. An aim without an
  advisory is left with `sources_disagree`. Harm is judged for every copy.
- **A project that was not read whole gets no plan** (`ErrIncomplete`), before anybody is asked about a package.
- **Three bounds:** trials, time, and documents (`Budget.Documents`).
- **New advisories on an aim that stays open are named** on the step (`Change.AddsAdvisories`) and on the copy
  (`OpenCopy.NewAdvisories`), and are no refusal.
- **A row is all that making the change needs** (`Edit`): the place, the old and the new text, type and classifier,
  and for a new managed entry its scope and exclusions. A step is a row with its companions. A row names the text that
  stands in the file when the row is made: where an earlier row wrote to the place, that text. `ApplyEdits` makes
  them, and `End` gives the packages of a part's look to compare with. A value that is accepted twice in a part is
  two rows.
- **Alternatives come from the other part, or from what was tried** (`Change.Alternatives`): a step that writes
  across the line names the step of the first part for its value, and a step inside the line the step of the
  second. Where the other part has no step for the value, it is the release on the other side that cleared the most
  when it was tried.
- **The counts are apart** (`Result.Counts`): cleared by the first part, cleared only by the second, and left by
  both. A fourth number is those that the first part clears and the second leaves: a step that fits the project as
  it is can fail to fit it after a step across a line.
- **A pin takes no version back.** If a pin would lower the package in another module, the search goes on at the version of
  that module. The same holds for a pin that is a companion.
- **Which release may follow by its text:** principle 5, and one addition. A run of six or more digits in a qualifier is a
  build date and no flavour, so Jetty's `9.4.42.v20210604` may follow `9.4.29.v20200521`. `jre8` and `jre11` stay two.
- **What a change brings in** must be no pre-release, unless the package was one before, and must be old enough. It is
  not compared with the time of the version before it: a family can hold a late fix of an old line and go to the next.
- **A `Record` is a chain too.** Each look holds the changes of one candidate on top of an earlier look, what moved,
  its misfits, the declarations that lost their version, and the values that were asked about in it. The values are no
  longer written as a difference to the look before: a look is asked about the copies that it needs, and holds those.
- **The time is not in the encoded plan,** because equal inputs must give equal bytes. It is in `Result.Spent.Time`.
- **Not built:** change 14 of the work list, one way to ask OSV. `osvfacts` is as it was.

## Advisories from OSV (`osvfacts`) and the check command (`cmd/mavenplan`)

- `querybatch` gives IDs only. Whether a record is withdrawn, and its aliases, stand in the answer of `query`. So a version
  that names an ID that was not seen before costs one `query` for that same version. Nothing but names and versions is sent.
- A withdrawn record does not hold. Records that share an ID or an alias are one advisory, under the first ID in order.
- An answer that could not be read is kept for the run, so a host that is down is not asked for a version twice.
- One version that OSV refuses (HTTP 400) is found by halving the batch, so it does not hide the others.
- `mavenplan.AdvisoryBatch` is an optional hint of what will be asked. It changes no answer and is not recorded.
- The check command has `-forced`, `-documents`, `-aims REGEX` (plan only for the packages whose name matches),
  `-target lowest` (the other rule for a target, for D-13), `-cache DIR` (keep the answers of Maven Central and OSV
  between runs), `-apply plan.json` with `-part inside` or `-part across` (make the changes of one part of a saved
  plan from its rows alone, resolve, and compare with the look of that part) and, with it, `-mirror DIR` (write
  every document that the changed project reads into a local Maven repository, for an offline run of Maven).
- `plan.md` says how many answers came from the cache directory and how many from the network. The seconds of a run
  with saved answers are not those of a first run: verademo takes 15 seconds so, and 116 live.

## An inventory that a build wrote (37f, package `cyclonedx`)

- The package URL decides the name and the version, not the fields `group` and `name`. A version that only the field has is
  taken from there. A Maven package URL without a usable group, name or version is left out, with that reason.
- Components inside a component count, such as the parts of a shaded JAR.
- Without an edge that leaves the project, no edge is kept and the limit is `paths_unknown`. So a root without
  dependencies of its own is treated as no root.
- An edge has the scope `compile` and an empty requirement: the document has neither. An edge from a package to itself, which
  two of its artifacts can give, is left out.
- A field that is given twice makes the document "not JSON", because two readers could read it in two ways.
- A name that holds a path of a machine keeps the last part only, also for the project itself.
- `components_not_maven` holds up to 1000 names, each once, and then "and N more". The full number is in `Report`.
