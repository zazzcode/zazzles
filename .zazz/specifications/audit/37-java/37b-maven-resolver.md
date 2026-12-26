# Audit 37b — Resolve a `pom.xml` to a graph, as Maven does

[Plan](README.md) · **Branch:** `audit-37b-maven-resolver`, on `audit-37a-ecosystem-table`.
**Size:** 21 Go files in two packages and two in `model`, plus tests and fixtures. **Evaluator change:** none.

## 0. Capability

The package `audit/internal/parse/maven` takes one `pom.xml` of a project, the other `pom.xml` files of the
target and a registry. It returns the packages that Maven would install for that file: name, version, scope,
whether the file declares it, and the edges between them. It says what it left out or could not know, each time,
and it fails where no graph can be given. A small leaf package gives Maven's version order to the resolver and
to the rest of Audit. The tests run without network, against results that real Maven wrote.

**Why it is built this way.** Maven has no lockfile, so the graph has to be computed. The first build of this
slice let Google's `deps.dev/util/resolve` choose the versions. A review on 2026-12-25 showed that the library
gives another graph than Maven, without a word, in ordinary arrangements: two artifacts of one package, a hard
version that overrules an earlier choice, a relocated package. Repairing each one would have been a growing list
of cases. The slice now does what Maven's own resolver does, in the same two steps and the same order, and is
compared with Maven on whole trees.

## 1. Required reading

- [Plan](README.md): decisions D-1, D-3, D-4, D-5, D-9, and the [rules](README.md#rules-for-the-implementing-session).
- [Design principles](../../../standards/design-principles.md), above all "nothing fragile" and the stop rule.
- [Results of step 0](../../../evaluation/audit-java-step-0.md): "The Java version", "What this does not show".
- `audit/internal/parse/maven/testdata/oracle/README.md`: how a set of projects is made and compared.
- `deps.dev/util/maven` in the module cache: `Project`, `Dependency`, `Profile`, `MergeParent`, `MergeProfiles`.
  The resolver uses its types and asks it one profile condition at a time. Nothing else of it is called.
- The retry policy to copy: `audit/internal/enrich/client.go`.

## 2. Invariants

- The package reads the registry it is given and the files it is handed, and nothing else: no environment variable,
  no `settings.xml`, no credential.
- It never contacts a repository that a `pom.xml` names. It names them, without what can hold a credential.
- **Nothing disappears.** Every declaration of a POM that is read becomes a requirement or an entry of what was
  left out. Every difference from Maven that the resolver can know of is a limit, a mark on a package or an error.
- A document that the registry does not hold (not found) and a failure to read it (anything else) are told apart
  at every call.
- The result is the same for the same inputs: nodes, edges and limits are sorted, and no map order reaches the
  output.
- No list of package names, groups or frameworks appears in the code. Maven's own table of dependency types
  (`test-jar`, `war` and nine more) is Maven's, and is the only table.
- The work is bounded, and the context ends it.

## 3. Scope

| Files | Change |
|---|---|
| `go.mod`, `go.sum` | `deps.dev/util/maven` at the pin of D-1. `deps.dev/util/semver` only as its indirect requirement. `deps.dev/util/resolve`, gRPC and protobuf are not required |
| `audit/internal/parse/maven/resolve.go` | `Resolve`, the errors, the second resolution, the limits |
| `…/pom.go`, `source.go`, `replace.go`, `profile.go`, `account.go` | The one reader of a POM: parents, profiles, management, properties, what was left out |
| `…/tree.go`, `validity.go` | The elements of a document with their places; the rules by which the POM of a package is `Invalid` |
| `…/edit.go`, `origin.go` | For 38b: where a version is written (`Explain`, `Value`, `Origin`) and how it is changed (`Apply`) |
| `…/releases.go` | For 38c: the releases of a package and their times |
| `…/collect.go`, `describe.go`, `artifact.go` | Step 1: collect every path |
| `…/groups.go`, `settle.go`, `javaorder.go` | Step 2: settle versions and scopes |
| `…/graph.go` | `Graph`, `Node`, `Edge`, `Limit`, sorting |
| `…/registry.go`, `links.go` | `Registry`, the HTTP registry, the registry of saved documents, the links of a file |
| `…/*_test.go`, `testdata/` | The tests of section 6 and their fixtures |
| `audit/internal/mavenorder/order.go`, test, `testdata/` | The resolver's version order and its reading of a requirement |
| `audit/internal/model/maven_version.go`, `maven_release.go`, tests | Maven's version scheme for Audit; `MavenCompare` is `mavenorder.Compare`. For 38c: which release may follow an installed one |
| `docs/contributing.md` | One paragraph: how the fixtures were made and how to refresh them |

**The pin of D-1:** `deps.dev/util/maven v0.0.0-20260928000106-0e158e8db197`.

**Out of scope:** discovery, the command line, the inventory file, a shared cache (D-6), Gradle, the Java level
from the compiler plugin's configuration, and dropping `deps.dev/util/maven` (see "What remains", section 4).

## 4. Decisions

### The shape

```go
type Registry interface {
    Document(ctx context.Context, path string) (data []byte, found bool, err error)
}

type Options struct {
    Files   map[string][]byte // the POM files of the target, by target-relative path
    Members []string          // the files of this project: its root and the files it lists
    Parsed  *Parsed           // optional: one value for all resolutions of a project, so that each file is parsed once
}

type Graph struct {
    Name, Version string // the file's own coordinates
    Nodes         []Node
    Edges         []Edge
    Files         []string // the files of the target that the resolution read: clean paths, sorted
}

type Node struct {
    Name, Version, Scope string // Name is groupId:artifactId
    Direct               bool
    Missing              string // the document that the registry does not hold, or ""
    Invalid              string // why a document of the package cannot be used, or ""
}

// From and To are Name@Version; the file itself is "". Asked is the version text of the declaration
// itself, before the file's management replaced it or, for a relocated package, the version that the
// relocation names; Requirement is the text that Maven worked with.
type Edge struct{ From, To, Requirement, Scope, Asked string }

type Limit struct {
    Kind     string
    Subjects []string
}

func Resolve(ctx context.Context, registry Registry, file string, opts Options) (Graph, []Limit, error)
```

`Files` names the file itself, its parents in the target, the BOMs that it imports from the target, and the same
for every module of the project that was collected. A parent that is reached by a path decides versions as the
file does, also when it is no module and is not named `pom.xml`; 37c writes those that are no module's own file
into the inventory with their digests, so that a reader can tell when one changed. The list is the same on every
run and holds clean paths of the target. A place where a file looked for its parent and took none is not in the
graph: Audit records every path that it read or tried to read where it reads, in the run, and not from the graph.

A node is a package. Maven settles a version for an **artifact**: a package with the extension and the classifier
of its file. A package with two artifacts at one version is one node with the widest of their scopes. A package
with the file's own coordinates is the file: edges end at `""`.

### Three rules

**Rule 1. One reader of a POM, and it accounts for every entry.** The same function reads a file of the target
and a document of the registry: it merges the parents, applies the active profiles and the management, replaces
the properties, and returns the requirements and what it left out. A declaration, a management entry, a BOM
import and an exclusion each have exactly one end: a requirement or an applied exclusion; merged, when another
entry with the same key takes its place; management in use; or left out, with a reason.

| Where the entry was left out | Result |
|---|---|
| In a file of the project, or a file it inherits from | Limit `declarations_not_read`. 37d makes the project incomplete |
| In a document of the registry: a declaration that Maven follows, or an exclusion of one | Limit `registry_declarations_not_read` |
| In a document of the registry, any other entry | Nothing. It cannot change the graph |

The reader follows Maven's own order of work, because the result depends on it:

- A POM, its active profiles and its parents are merged **before** properties are replaced, by the key that the
  POMs write. Two declarations that only a property makes equal both stay.
- In one POM, the last of two declarations with one key counts, at the place of the first.
- Two management entries with one key: with a parent that has management, or with an import, the last one stays.
  Otherwise both stay, and each value comes from the first that states it.
- Every import of a POM is read, also two of one BOM at two versions.
- `project.*` and `pom.*` are the model's own values. A bare `version`, `groupId`, `artifactId`, `packaging` or
  `parent.version` is one when no property has the name.
- A parent that is named with a range is the highest listed version in it. A range without an upper end is refused.
- **One version in brackets is no range to look up.** `[1.0]` and `[1.0,1.0]` name the version `1.0`. Maven takes
  it as it is written and never asks which versions exist, for a dependency and for a parent. So a private package
  that no list names resolves, and `[1.0]` does not become the `1.0.0` that a list spells. Every other range reads
  the list.
- **An element that is written with a prefix is none of Maven's.** Maven's reader knows no name spaces: `<z:version>`
  is not `<version>` for it, whatever `z` stands for, and it passes over such an element with all that it holds.
  The resolver does the same, also for the library's model, which would take the element for Maven's. Inside
  `properties` every element is a property, so `<a:b>1</a:b>` sets the property `a:b`. A root that is written
  `<m:project>` is no project.
- A property whose text names itself, such as `<java.home>${java.home}</java.home>`, is passed over: Maven then
  asks the computer that builds, and then the model, for the name. The resolver knows the model's answer
  (`version`, `groupId`, `artifactId`, `packaging`, `parent.version`, with or without `project.`) and not the
  computer's, so any other such name stays unset.

**Rule 2. Two classes of failure, by where they come from.**

| Class | When |
|---|---|
| `Unreadable` | The registry returned an error, a bound was passed, or the context ended. It carries the path or the bound |
| `Unresolvable` | Anything else that ends a resolution. It carries the file, the reason, and every document that the registry answered "not found" for |

`Unresolvable` is: a file of the project that cannot be read as a project; a parent or an imported BOM of a file
of the project that is nowhere; coordinates of the file that cannot be read; two members with the same
coordinates; a file that declares itself; a range that no listed version meets, or on a package that is not held
(one version in brackets is no such range: it is that version, held or `Missing`); ranges that no version
satisfies together; a range text that cannot be read.

**A file of the project is refused only when it cannot be read as a project at all:** it is no XML that can be
parsed to its end, its root is not `project`, or something stands outside that root: a second element, or text.
Everything else is read on.

- **The resolver does not judge whether Maven builds the project.** Maven fails a build for many reasons that are
  not about dependencies: no `modelVersion`, an id with a space, an element that it does not know, two profiles
  with one id, a `system` path that is relative, a circle of properties. The resolver reads such a file and says
  what it declares.
- **Why.** The earlier builds refused what Maven's validation refuses, form by form. Two reviews in a row found
  forms on both sides, and the third found files that Maven builds and the resolver refused: an attribute that
  Maven defines (`child.scm.connection.inherit.append.path`, in three real POMs of the offline repository), a
  line before the XML declaration, `xmlns=""`, `xml:space`, a property named like a value of the computer. A list
  of what Maven refuses is never complete, and each wrong entry takes a whole project away. Reading on can only
  give a graph for a project that Maven does not build.
- **The direction that must hold: no file that Maven builds is refused.** Measured: 0 of 151 forms that Maven
  builds (set `file-forms`), and 0 of the 781 real POMs of the offline repository that Maven builds as a
  project's own file.
- **The other direction is a stated class,** not a list: Maven refuses the project and the resolver reads it. In
  the sets a module of this class is recorded with `reads_what_maven_refuses` and the tree that the resolver gave.
- **Named, as before:** a declaration or an import without a version, and an entry in which a property is not
  set. The entry is left out, `declarations_not_read` says so, and 37d makes the project incomplete.
- **Nothing disappears from a file that is read on.** A file that Maven would refuse can hold a dependency where
  the reader reads none: in a misspelt list, in a list inside `build`, directly below `project`, inside another
  dependency. The project would look smaller, or clean, without a word. Two rules name what the reader did not
  read, by what it reads: the lists `dependencies` of the project, of its `dependencyManagement` and of its
  profiles.
  1. An element called `dependency` or `parent`, in any case of its letters and with any prefix, that the reader
     does not read: a `dependency` in none of these lists, and a `parent` that is not the project's own, such as
     the first of two, `<Parent>` or `<z:parent>`. Such a parent takes its packages away, and Maven refuses the
     file.
  2. An element in one of these lists that is no `dependency`, and a part that a dependency of such a list writes
     twice. Of two `<version>` elements the reader takes the last; Maven refuses the file, so there is no choice of
     Maven's to match.

  Each one is a subject of `declarations_not_read`, with the file and the line. Of the 1,391 POM files of the
  offline repository, Maven's plugins included, each read as a project's own file, the rules name nothing.

  **Where nothing is looked for.** Inside a `plugin`: its dependencies are its own. Inside the content that
  Maven's model keeps as it is written, which is `configuration`, `reports` and `goals`: an element there is a
  name that somebody chose. A property is such a name too. It is an element of `properties` with a text and no
  element, so `<properties><dependency>x</dependency></properties>` sets a property called `dependency`. Maven
  builds these files, and nothing in them is named (`package-forms-4`, `file-forms-3`: the forms `C-*`). An
  element of `properties` that holds elements is no property, and what it holds is read on.

  **Not named.** A list and its items that are both misspelt (`<dependancies><dependancy>`), a parent that is
  misspelt (`<parnet>`), and a part of a dependency that is misspelt or stands at a wrong place inside a
  dependency that is read: `<Version>`, `<scop>`, an `<exclusion>` without its list. No rule that names no word
  can see them. Maven refuses each of these files, and the resolver reads the dependency without that part.
- **What the editor needs stays in the editor.** `Apply` and `Explain` place a value by the elements of the file.
  A value that cannot be placed is not offered, and `Apply` refuses it with the reason: the entry stands twice,
  it writes its version twice, its text holds a comment, the file is in UTF-16.

**Encodings and names.** A file is read in UTF-8, in UTF-16, and byte by byte in any other encoding that keeps
ASCII.

- A text that is valid **UTF-8** is read as UTF-8, whatever it declares.
- **Any other text is read byte by byte, and the encoding that it declares is not read.** Each byte is the
  character with its number, as in ISO-8859-1. A byte that is no letter there (0x80 to 0xBF, 0xD7 and 0xF7) cannot
  stand in an XML name as that character, and in windows-1252 or ISO-8859-15 the same byte can be a letter. So
  such a byte gets a letter of its own: U+4E00 plus the byte. **Two different bytes are never the same
  character.** Two names that differ in one byte stay two names, and no value is read as another one. The build
  before read such a byte as `_` outside ISO-8859-1, so `<vé>` and `<vë>` were one property in windows-1252, and
  a dependency got the wrong version without a word.
- **What this is equal to.** For ISO-8859-1, under any of its names, it is Maven's reading, except for a text
  with one of the bytes above. For every other encoding that keeps ASCII, names and values are told apart
  exactly as their bytes are, and that is all that a resolution needs: coordinates and versions are ASCII. In
  `package-forms-4` and `file-forms-3`, eleven forms in ISO-8859-1 under two names, windows-1252, ISO-8859-15,
  ISO-8859-2 and windows-1250 give Maven's tree wherever Maven builds, as they do in UTF-8 and UTF-16.
- **What it is not: the character that the encoding means.** A name or a value that is no ASCII can be printed
  with other letters than the file shows. Between two files it is compared by its bytes: `${vé}` in a
  windows-1252 module finds `<vé>` in a UTF-8 parent, because é is the same byte in ISO-8859-1; a letter that
  windows-1252 or ISO-8859-2 writes with another byte than ISO-8859-1 is not found in the other file, and the
  declaration says that its property is not set.
- **A path with such a byte.** A `relativePath` is compared with the names of the files as the caller hands them
  in. `../été` in a windows-1252 file names the directory `été`: its bytes are letters of ISO-8859-1
  (`members`: `relpath-*`). A path with a byte that is no letter of ISO-8859-1 names no file of the target. The
  name on the disk has the bytes of the file system's encoding; the byte in the POM says which character it
  means only together with the POM's encoding, and that is not read. The parent is then looked for as with a
  path that leads nowhere: among the members by its coordinates, then in the registry.
- A file that declares UTF-8, US-ASCII or nothing, and holds a byte that is no UTF-8, is read the same way. Maven
  refuses such a file, and calls such a POM of a package invalid, when the byte stands in a name. When it stands
  in a value, Maven reads U+FFFD in its place; the resolver reads the byte's letter, and a version with it is
  marked `Missing`. The sets record both.
- A character that XML does not allow, such as U+0001 in a description, is read as `?`.
- **The editor reads what the resolver reads.** `Apply` and `Explain` read a file that is no UTF-8 byte by byte
  too, so they find the same names, and they write back every byte that they do not change. A new text must be
  one that the bytes of the file can hold. A UTF-16 file is read and never changed.
- **Not read, where Maven reads:** in a text that is UTF-8, a name that Go's XML reader refuses and Maven's takes
  (two colons as in `<a:b:c>`, a sign such as `<a×b>`, an emoji), and an encoding that does not keep ASCII or that changes the
  bytes of `<` (ISO-2022-JP, EBCDIC). A file of the project with one of them is `Unresolvable`, and a package
  with one is `Invalid`. This is the one place where the resolver refuses what Maven builds: six forms of the
  fourth reviewer's 176, none in the real POMs of the offline repository. Reading them needs an XML reader of
  the resolver's own.

**Only a file of the project can fail the project.** A package of the graph is marked and stays:

| Mark | When | In Maven |
|---|---|---|
| `Missing` | The package's own document, or a parent or imported BOM of it, is not held. Also a BOM that the POM imports by a property that is not set: Maven looks for it under that text | The own document: a warning. A parent or a BOM: the build fails. Audit goes on in both, because a private package is ordinary |
| `Invalid` | Maven calls the model of the package invalid by one of the rules below, or a document of it cannot be used for another reason: a bound, a circle of relocations | A warning, and the package without any of its dependencies. For a circle of relocations Maven itself does not end |

**One place says which POM of a package Maven calls invalid** (`validity.go`), **with a small set of rules.** Each
rule is proven against Maven in both directions by saved cases (`package-forms`, `invalid`): Maven drops the
dependencies where the rule holds and keeps them where it does not. A rule holds for every entry of the model: a
`test` dependency without a version makes the whole POM invalid, although nobody follows it.

| Rule: the POM of a package is `Invalid` when | Cases of `package-forms` in which Maven agrees |
|---|---|
| The document is no XML that can be parsed to its end, or something stands outside its one root. The root may have any name | `x-trunc`, `x-after`, `x-textafter`, `x-amp`, `x-lt`, `x-doctype`, `x-v11` and eight more |
| An element that the resolver reads holds one of its parts twice: `project`, `parent`, `profile`, `activation`, `dependencyManagement`, a list of dependencies, `dependency`, `exclusion` | `o-dupdeps`, `o-dupmg`, `o-dupname`, `o-dupbuild`, `d-dupel`, `par-dup`, `pf-dupdeps`, `pr-dupsection` |
| It states no `modelVersion` | `mv-none`, `mv-empty` |
| Its own group or artifact, or that of a declaration, a management entry or an import, is no id: letters, digits, `-`, `_`, `.` | `c-badid`, `c-nogroup`, `c-unsetid`, `d-badid-test`, `m-badid`, `i-badids` and seven more |
| A declaration has no version after management, or a type that is written and empty | `d-noversion`, `d-emptyversion`, `d-emptytype` |
| An import has no version | `i-noversion` |
| A `system` declaration names no file; the file of a `system` entry is known to be relative: it starts with a text that is none of an absolute path, or with the directory of the project, which a package's POM does not have; an entry that is not `system` names a file | `s-nopath`, `s-rel`, `s-basedir`, `s-pbasedir`, `s-mgd-rel`, `s-compile-path`, `s-mgd-nosys` |
| A parent has not the packaging `pom`; it lists modules and has not; `<packaging/>` is empty | `par-jar`, `par-emptypack`, `mod-jar`, `p-empty` |
| A property reads itself through another one, or the POM's own version reads itself | `pr-cycle`, `pr-cycle-used`, `pr-version-circle`, `pr-version-circle2` |
| A parent or an imported BOM of it is `Invalid` | `par-invalid`, `i-invalidbom` |

- **Maven's other rules for the POM of a package are not judged.** This is one class, not a list. Maven has a
  validator and a strict reader with many more rules, and some of them depend on the computer that builds. So a
  package can keep dependencies that Maven would drop. In the 254 forms of `package-forms` that is 43: an element
  twice inside `build` or another part that the resolver does not read; a property that names itself and that
  neither the model nor the computer sets (`pr-self`, `pr-selftext`, `pr-cycle-inherited`, which the build before
  called invalid: the resolver cannot know which names the computer sets, so it judges none of them); a `system`
  file below a property that is not set; a profile whose activation names no property; text between the
  properties. In the sets such a module is recorded with
  `keeps_what_maven_drops` and the tree that the resolver gave.
- **How much it weighs:** the third reviewer let Maven read the 1,391 real POMs of the offline repository as
  packages, and Maven called none of them invalid.
- **The direction that must hold: no POM that Maven keeps loses its dependencies.** 0 of 254 forms. The test
  refuses it everywhere: a module in which the resolver marks a package `Invalid` and Maven's tree holds
  dependencies below that package fails, whatever limit is present.
- **A rule is added only with saved cases of Maven for both directions.** The cases of the table are in
  `package-forms`; `package-forms-3` adds a part twice in `activation`, `profiles`, `dependencyManagement` and
  `exclusions`, `~` in an id, and `${pom.basedir}`.

**Rule 3. The project is what Maven builds together.** Unchanged from the first build: the files that the caller
hands in; a parent in the target at its `relativePath`, when group and artifact are the reference's and the version
is, or is inside its range, or holds `${`; the coordinates of a file after its parents are merged and its
properties replaced; a dependency on a member found among `Options.Members` before the registry is asked; limits
that belong to the file that was resolved. A parent or an import can be named with `LATEST` or `RELEASE`.

**A parent that is a member and lies elsewhere** than at its `relativePath` is taken from the project. Maven does
not find it there: it looks at the path and then in its local repository, and it refuses the project when no
earlier build has put the parent into that repository. The set `members` holds seven such layouts twice: as they
stand, where Maven refuses each, and with the parent installed, where Maven builds each with the tree that the
resolver gives. The resolver takes the member's file, which is what an installed parent was built from. So it
reads a project that Maven refuses on a clean computer, as rule 2 allows, and it does not ask Maven Central for a
private parent.

**What is asked of the registry about the project's own names.**

- The exact coordinates of a member, group, artifact and version, are never asked for: the file is in the target.
  That holds while the coordinates of the members are still being read too. A member whose own version needs its
  parent, as with `${project.parent.version}` or `${revision}`, finds that parent among the members before the
  registry is asked: the members that write the parent's `artifactId` are read first. **One case is left:** a
  member that writes its `artifactId` with a property is not found so, and when another member names it as its
  parent while the members are read, its coordinates are asked for.
- A range on a name of the project, which needs the list of versions, is answered from the members only.
  `registry_not_asked_for_own_name` says that Maven would also have looked at the registry's list.
- **Another version of a name of the project is asked for:** a module that needs a sibling at a version that no
  member has, a parent or an import at such a version. It has to be: a library can depend on an older release of
  itself, and that release is in the registry.
- **A version in brackets.** For a parent, `[2]` is a range, and a range on a name of the project is answered
  from the members only (the line above). For an import it is no range, for Maven and here: Maven looks for a
  version with the text `[2]`, finds none and refuses the project; the resolver asks for nothing and ends with
  "was not found" (`members`: `I-import-brackets`, `I-member-import-brackets`).
- **So the group and the artifact of a private project can reach Maven Central in the path of a request,** when a
  file of the project names another version of them than the project holds. The request is
  `<group as a path>/<artifact>/<version>/<artifact>-<version>.pom`. Nothing else of the project is sent: no file,
  no other name, no credential.

### The two steps, and a third

**Step 1. Collect every path** (`collect.go`). Every dependency becomes a node of a tree. As a dependency is read,
in this order:

1. It is dropped when an exclusion of the path names it, or, below the first level, when it is `test`, `provided`
   or optional.
2. The file's management is applied: the version, the scope and the optional mark below the first level, the
   exclusions everywhere. The file's own declarations took version, scope and exclusions when the file was read.
3. The version text is read. A plain version is a wish. A range is hard, and gives one node for each listed
   version in it.
4. The package is read, and its relocations are followed to the end. The requirement is then collected again
   under the new name: exclusions and management are asked once more, for that name.

The same package, stated with the same type, below the same exclusions has its dependencies collected once. A
package that is its own ancestor takes the ancestor's dependencies and is not read again. A `system` declaration
and a `war`, `ear` or `rar` have no dependencies.

**Step 2. Settle** (`groups.go`, `settle.go`). The nodes of one artifact are one group, and a relocated node joins
the groups of its old and new names. Groups are settled from the file outwards, so that a node below a loser never
has a say. In a group:

- The nearest node to the file wins, and of two at the same depth the first.
- A range overrules: every node whose version is outside it is out, also one that was chosen before. No node left
  is `Unresolvable`.
- Of the versions of one range the highest wins.
- The winner takes the scope of the file's declaration, the first one first. Otherwise it takes the widest scope
  that a path to any node of the group hands down: `compile`, `runtime`, `provided`, `test`, and `system` only
  when nothing else is given. A scope that management set does not change with the path.
- The losers go, with everything below them.

Where artifacts need each other in a circle there is no "outwards". Maven then takes the group nearest to the
file, and walks a Java hash set to find it; `javaorder.go` walks in the same order.

**Step 3. Once more, with the settled versions** (`resolve.go`). Maven resolves a project before every step of a
build that needs its dependencies, and from the second time on it asks for each declaration of the file at the
version that the first time settled. The trees that `dependency:tree` prints and the inventories that Maven's
plugins write are of such a later time. So when the version of a declaration was overruled, or the declaration
is a range, both steps run again with the settled versions.

### The other decisions

- **One registry interface, two implementations:** the HTTP registry and the registry of saved documents.
- **Profiles of every parent are activated before the child inherits from it.** A condition is evaluated only when
  the files answer it: the Java level and properties. A property counts as not set.
- **The Java level (D-3)** is the first of `maven.compiler.release`, `maven.compiler.target` and `java.version`
  that gives a number, read with the JDK profiles off. Maven judges by the Java that runs the build; `java_level`
  says which level the resolver used instead.
- **Profiles in the documents of others** are judged the same way. One that the files cannot judge is named, when
  it would change what the document requires: a management entry, a declaration that Maven follows, or a property
  that a text of the model reads.
- **A scope that Maven does not define** is `compile` in the graph. Maven keeps the text and treats the dependency
  as a `compile` one.
- **`LATEST` and `RELEASE`** are the versions that the registry's list names for them.
- **The version order** is that of Maven's resolver, in `audit/internal/mavenorder`, which imports nothing of
  Audit. `1.0` and `1.0.0` are one version, `2.01` is `2.1`, a number of any length is a number. `model.MavenCompare`
  is the same function, so Audit has one order. The other functions of the scheme are unchanged.
- **The HTTP registry** retries as the advisory client does. It follows no redirect and uses no proxy. 404 is "not
  found"; every other end is an error.

### Bounds

| Bound | Value | Passing it |
|---|---|---|
| One document | 8 MiB | `Unreadable` |
| Documents of one resolution | 5,000 | `Unreadable` |
| Parents of one POM | 100 | `Unreadable` |
| One text after its properties are replaced | 1 MiB | In a file of the project `Unreadable`; in a document of the registry the package is `Invalid` |
| All replaced text of one resolution | 32 MiB | `Unreadable` |
| Collected dependencies | 250,000 | `Unreadable` |

Each property is replaced once for a model. The context is checked before every document, for every collected
dependency and for every group that is settled.

### Limits

| Kind | Subject |
|---|---|
| `declarations_not_read` | The file, the entry and the reason |
| `registry_declarations_not_read` | The document, the entry and the reason |
| `registry_documents_not_read` | The package and the reason: a package with `Invalid`, also one that was collected and lost |
| `registry_profiles_not_judged` | The document, the profile and the reason: its condition is about the computer that builds, the project states no Java level, or its property counts as not set |
| `repositories_not_contacted` | The file and the repository's address |
| `profiles_not_active` | The file and the profile, for a profile of the project that holds anything and is off |
| `profile_conditions_not_read` | The file and the profile |
| `java_level`, `java_level_unknown` | The file with the level and its property, or the file and the profile |
| `relocated` | The old and the new coordinates |
| `registry_not_asked_for_own_name` | The module of the project that is required with a range |

`managed_not_applied` is gone: managed scopes and exclusions are applied.

### What remains different from Maven, and says so

| Difference | How it is said |
|---|---|
| In a file of the project, a declaration or an import without a version, or an entry with an unset property: Maven refuses the file; Audit leaves the entry out and resolves the rest | `declarations_not_read` |
| A property that only the build's computer sets, such as `java.specification.version` | `declarations_not_read` or `registry_declarations_not_read` |
| In the POM of a package, a version in which a property is not set: Maven keeps the text as the version and finds no such package; Audit leaves the declaration out | `registry_declarations_not_read` |
| A profile of another document that the files cannot judge, also one with the property `packaging`, which Maven 3.9 answers from the model | `registry_profiles_not_judged` |
| A profile of the project with a property condition counts as not set | `profiles_not_active` |
| A JDK condition: the stated level and not the Java that builds | `java_level` |
| A package whose parent or BOM is not held, or whose POM imports a BOM by an unset property: Maven fails | `Missing` |
| A range on a module of the project: Maven also takes versions that the registry holds | `registry_not_asked_for_own_name` |
| A package that Audit cannot read and Maven can: a bound was passed | `Invalid`, `registry_documents_not_read` |

**What remains and is not said by a limit.** Two classes, and ten single things.

- **Maven refuses the project, and the resolver reads it** (rule 2). No limit says "Maven would not build this".
  The inventory is of the files, not of a build.
- **Maven calls the POM of a package invalid by a rule that the resolver does not judge** (rule 2). The package
  keeps its dependencies.
- A relocation that a parent POM states for its children is not read.
- A package that relocates to itself keeps its dependencies. Maven calls it a circle, and mostly ends with a
  stack overflow.
- `[]` as a version, and `(1,1)` for a parent, end the resolution with "a range text that cannot be read" or with
  no version in the range; Maven's own words for them were not compared.
- A space that is no ASCII space at the end of a version, such as U+00A0, is cut off. Maven keeps it and looks for
  a version of that text.
- Forty thousand classifiers of one package take 26 seconds. The context ends such a resolution.
- A Java hash set with nine or more entries in one place of its table is walked in another order by Java. That
  needs nine group numbers that agree in their last six bits below one parent.
- Where a circle of artifacts meets ranges, Maven 3.9.12 can end with a `StackOverflowError`. The resolver gives a
  graph, in which one artifact can stand in several versions. No limit names it: there is no result of Maven to
  differ from, and the resolver cannot tell such a circle from one that Maven survives.
- In a version, digits that are not ASCII and the Turkish dotless i sort differently from Java.
- A scope that Maven does not define makes Maven's offline run fail in the saved cases, because it asks for the
  file; with a registry Maven builds, and the resolver treats the dependency as a `compile` one.
- In a file that is neither UTF-8 nor UTF-16, a name or a value with a byte that is no ASCII is told apart from
  every other one, and is not always the text that Maven reads: see "Encodings and names".

### The cases and the sets

Every expected value is what **real Maven 3.9.12** wrote, offline, in the image of step 0. Where this page's words
and Maven's result differ, Maven's result is the rule.

**The probe and the cases of the first build** stay as they are: packages, versions and scopes from Maven's trees,
edges from Maven's module inventories. All are Equal now, `managed-scope` and `managed-exclusion` too. `no-version`
and `child-no-version` are Stated, and `conflict` is `Unresolvable`.

**The sets** compare the whole tree of every module: the place of each dependency, its version, its extension and
classifier, its scope, and the order. A set is one gzip under `testdata/oracle`.

| Set | Projects | Modules | Equal trees | Both fail | Maven refuses, Audit reads | Maven builds, a limit says the difference | Audit keeps what Maven drops |
|---|---|---|---|---|---|---|---|
| `named`: one arrangement each, from the reviews, five real projects, a parent at a path in three states | 144 | 149 | 127 | 7 | 8 | 7 | 0 |
| `random`: `generate.py`, seeds 1 to 10 | 10 | 1,210 | 1,204 | 6 | 0 | 0 | 0 |
| `dense`: seeds 1000 to 1009, 14 packages, every feature | 10 | 1,210 | 1,203 | 7 | 0 | 0 | 0 |
| `inherit`: seeds 2000 to 2007, modules that inherit from two parents | 8 | 976 | 969 | 7 | 0 | 0 | 0 |
| `pins`: management with a scope and an exclusion; the file of an entry | 10 | 16 | 16 | 0 | 0 | 0 | 0 |
| `invalid`: POMs of packages, eighteen of which Maven calls invalid | 30 | 30 | 27 | 0 | 1 | 1 | 1 |
| `files`: files of a project that Maven builds or refuses | 108 | 108 | 63 | 7 | 31 | 7 | 0 |
| `shapes`: projects of several modules | 20 | 40 | 39 | 0 | 0 | 1 | 0 |
| `package-forms`: the third reviewer's forms of the POM of a package | 257 | 257 | 210 | 0 | 5 | 0 | 42 |
| `file-forms`: its forms of a project's own file | 311 | 312 | 151 | 36 | 125 | 0 | 0 |
| `attributes`: four real POMs with Maven's `child.*` attributes, each as a project's own file | 4 | 4 | 3 | 0 | 1 | 0 | 0 |
| `exact`: one version in brackets, with and without a list | 9 | 9 | 8 | 1 | 0 | 0 | 0 |
| `parent-paths`: a `relativePath` in 21 forms, also with `\` | 23 | 21 | 21 | 0 | 0 | 0 | 0 |
| `package-forms-2`: the fourth reviewer's forms of the POM of a package: encodings, names, prefixes | 169 | 169 | 152 | 0 | 3 | 2 | 12 |
| `file-forms-2`: the same forms as a project's own file | 169 | 169 | 99 | 27 | 41 | 2 | 0 |
| `package-forms-3`: parts that stand twice, `~` in an id, `${pom.basedir}` | 17 | 17 | 14 | 0 | 0 | 0 | 3 |
| `unread`: declarations of a file that the reader does not read, and what a plugin holds | 19 | 19 | 5 | 2 | 12 | 0 | 0 |
| `package-forms-4`: the forms of the last pass as the POM of a package: twelve encodings, prefixes, content that the model keeps as written, declarations at wrong places | 250 | 250 | 223 | 0 | 0 | 3 | 24 |
| `file-forms-3`: the same forms as a project's own file | 250 | 250 | 141 | 2 | 104 | 3 | 0 |
| `members`: a parent that is a member and lies elsewhere, as it stands and installed; an import and a parent in brackets; a `relativePath` with an accent | 30 | 61 | 51 | 2 | 8 | 0 | 0 |
| All | 1,848 | 5,277 | 4,726 | 104 | 339 | 26 | 82 |

A module of the last three columns is recorded in its set with the exact kinds of what the resolver says about
itself and with the tree that the resolver gave, and the test compares both. So a stated difference cannot turn
into another one. A set holds a document of the registry that is no UTF-8 text, such as a POM in UTF-16 or
Latin-1, as its bytes. Seven forms of the fourth reviewer are not in a set: the six that the resolver does not
read (see "Encodings and names") and the version that ends with U+00A0.

For an equal tree the graph that callers get is checked too: the same packages with the widest scope of their
artifacts, a path from the file to every package, no edge to a package that is not there.

The random projects hold hard versions and ranges, relocations, classifiers and types, exclusions, optional
dependencies, management with versions, scopes, exclusions and optional marks, imports, packages that need each
other in a circle, and packages that need a module of the project. During the build 14,545 random modules were
compared: 14,473 equal trees with 114,110 dependencies, 72 where both fail, none different. A second reviewer's
generator of another design gave 22,425 modules: 22,306 equal trees, 102 where both fail, 17 that Maven refuses
and the resolver reads, none different. A third reviewer's generator gave 5,610 modules: 5,183 equal trees, 427
where both fail, none where the resolver fails and Maven builds, none different. A fourth reviewer's generator
gave 9,762 modules: 9,524 equal trees, 204 where both fail, 33 that Maven refuses, mostly with a stack overflow
on a package that relocates to itself, and the resolver reads, one different tree for such a package where Maven
survives, none where the resolver fails and Maven builds. Every real POM of the offline
repository as a project's own file, 1,116 files: 778 equal trees, 3 that differ and say so with a limit, 335 that
Maven refuses offline and the resolver reads, none that Maven builds and the resolver refuses. The three sample
applications give Maven's trees: verademo 78 packages, WebGoat 243, BenchmarkJava 132.

A generator of the last pass gave 2,000 modules, of which Maven was asked about 1,950: 1,919 equal trees, 30
where both fail, 1 that Maven refuses and the resolver reads, none different. After the round of that pass, the
folders that still existed were compared again: the fourth reviewer's 9,762 modules and these 1,950 with the
same numbers, the three samples, and the POM files of the offline repository for the two rules of rule 2. The
folders of the second and third reviewers and the five random folders of the build were deleted before that
round; their numbers are those of the round before.

## 5. Acceptance criteria

"Offline" means: the saved documents as the registry, and no socket.

1. Offline, the probe's root, `lib` and `app` give Maven's packages, versions, scopes and edges: 1, 17 and 30
   packages, 17 and 44 edges. Two runs give equal bytes. `TestProbeEqualsMaven`, `TestProbeRequirements`.
2. The Java level, the relocation and the member of the probe: `TestParentProfileNeedsJavaLevel`,
   `TestRelocationReplacesCoordinates`, `TestMemberIsLocal`.
3. Every case of the first build gives Maven's result or the stated one. `TestCases`.
4. Every module of every saved set gives Maven's whole tree, or fails where Maven fails, or differs and says so
   with exactly the kinds that the set records, and then gives the tree that the set records. No module fails
   where Maven builds, and no package that Maven keeps is `Invalid`. The sets hold at least 1,000 modules.
   `TestMavenAgrees`.
5. The accounting holds for every POM that the probe and the cases read. `TestNothingDisappears`,
   `TestLeftOutIsNamed`, `TestWhichEntryCounts`.
6. The failure classes and the marks, with small registries written in the test: `TestFailureClasses`,
   `TestRelocation`, `TestBounds`.
7. Hostile files end within five seconds and 300 MiB, and the context ends a resolution: `TestHostileFilesEndSoon`,
   `TestHostileDocumentMarksItsPackage`, `TestContextEndsAResolution`.
8. The address of a repository loses what can hold a credential. `TestRepositoryAddressLosesItsCredential`. A
   graph names the files of the target that it read, and no member that it does not need.
   `TestGraphNamesTheFilesItRead`. A parent at a path is used, is absent or is another project, against Maven's
   trees for the three states. `TestGraphNamesTheParentItUsed`.
9a. A file of the project is refused only when it is no XML, no project, or more than one: five forms. Twenty-three
   forms that Maven refuses or builds are read on. `TestFileOfTheProjectIsReadOn`, and the sets `file-forms` and
   `attributes`. A byte order mark is passed over and kept, UTF-16 is read and not changed, and a file that is
   not one project says what was found. `TestMarksAndUTF16`.
9b. One version in brackets is taken as it is written: `TestOneVersionInBracketsIsNotARange`,
   `TestOnlyVersionOfARange`, the set `exact`. The files of a graph are the same on every run and clean, and a
   backslash in a `relativePath` or a `module` is a separator: `TestFilesOfAGraphAreTheSameOnEveryRun`, the set
   `parent-paths`. A managed version is offered only where it would be in
   force, and goes into the entry of its own file: `TestPinIsOfferedOnlyWhereItIsInForce`,
   `TestPinBehindAnotherEntryIsNotOffered`, `TestNewManagedVersionKeepsToItsFile`,
   `TestSecondFileOfAPackageHasItsOwnPin`. The members are named once for all resolutions of the same files:
   `TestMembersAreNamedOnceForAllResolutions`. An import by an unset property: `TestImportByUnsetPropertyIsMissing`.
   An edge says what its declaration asked for, before management: `TestEdgesSayWhatWasAsked`.
9c. A name in another encoding stays a name: `TestNamesInOtherEncodings`, the sets `package-forms-2` and
   `file-forms-2`. An element with a prefix is none of Maven's: `TestElementWithAPrefixIsNotMavens`. A circle of
   properties reads the same on every run: `TestCircleOfPropertiesIsTheSameOnEveryRun`. What looks like a
   declaration and is not read is named: `TestUnreadDeclarationsAreNamed`, the set `unread`. What an edge asked
   after a relocation and after it was overruled: `TestEdgeAskedForRelocatedAndOverruled`. A shared store knows
   the members: `TestSharedStoreKnowsTheMembers`. A pin behind an entry without a readable version:
   `TestPinBehindAnEntryWithoutAReadableVersionIsOffered`. `[1,1)` is no single version:
   `TestOnlyNeedsBothEndsClosed`.
9d. Two different bytes are never the same character, and the editor reads what the resolver reads:
   `TestEveryByteHasItsOwnCharacter`, `TestNamesInOtherEncodings`, the sets `package-forms-4` and `file-forms-3`.
   A property with a prefix in a profile, and one that holds an element: `TestPrefixedPropertyOfAProfile`.
   Content that the model keeps as written, and a property, hold no declaration:
   `TestFreeFormContentHoldsNoDeclaration`. A parent that is not read is named: `TestUnreadParentIsNamed`. A
   parent that is a member elsewhere is taken from the project, and the registry is not asked for it:
   `TestParentThatIsAMemberElsewhere`, the set `members`. An import in brackets is no range:
   `TestImportInBracketsIsNoRange`.
9. The version order equals the resolver's own classes on every pair of 163 versions, and the reading of 40
   requirement texts equals theirs. `TestVersionOrderIsTheResolvers`, `TestConstraintsAreTheResolvers`.
10. A hash set is walked as Java 25 walks it, on 60 sets. `TestHashSetWalksAsJavas`.
11. The HTTP registry: `TestHTTPRegistry`. The scheme for Audit: `TestMavenVersionScheme`.
12. `CGO_ENABLED=0 go build ./audit/...` passes, and the pull request states the size of the `audit` binary before
    and after. `go.mod` requires nothing of gRPC or protobuf.

## 6. Test strategy

- **Expected values come from Maven's files,** never from the resolver's own output.
- **A form that a review finds is a project in a set,** with Maven's tree, and not a rule. `TestMavenFolder` with
  `-oracle`, `-repository` and `-save` compares a folder in which Maven has just run and saves it; it saves
  nothing when a module differs.
- **A difference is never silent.** A module whose tree differs passes only when the resolver's limits are exactly
  the kinds that the set records for it, and its tree is the one that the set records.
- **One direction is never stated.** A module for which the resolver fails and Maven builds, and a package that
  the resolver calls `Invalid` and Maven keeps, fail the test whatever else is said.
- The classes of Maven that the port follows are tested apart: the version order and the hash order, each against
  answers that the class itself printed.
- The registry is tested apart from the resolver, with injected answers. No test opens a socket.

## 7. Execution sequence

Built. To change it: write the project that shows the form, let Maven print its tree (`run-maven.sh`), compare
(`TestMavenFolder`), change the step that Maven's own resolver would change, and compare all sets again.

## 8. Halt conditions

- A set cannot be made equal without code that names a package or a group, or without leaving Maven's two steps.
- A third review finds one more form of the same difference in one step. Then that step is not Maven's, and its
  shape is the question, not the form. This happened for "what Maven calls invalid", and the answer is in rule 2.
- A change makes a difference from Maven that no limit, mark or error names.
- The image of step 0 or its local repository is missing, so that Maven cannot be asked.

## 9. Definition of done

- [ ] Criteria 1 to 12 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session), also
      under `-race`.
- [ ] The pull request lists the three rules with their tests, the sets with their numbers, the stated
      differences, the fixture size and the binary size.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

**2026-12-25, the core replaced.** The review of the first build found that the library's version selection
differs from Maven without saying so. The outcome of each finding:

| Finding | Outcome |
|---|---|
| Two artifacts of one package become one node, and the second one's dependencies are lost | Fixed. Cases `real-netty`, `two-artifacts`, `two-artifacts-testjar`, `war-and-jar`, `pom-then-jar-excl`, `cls-trans` |
| A hard version that overrules an earlier choice keeps the requirements of the failed attempt | Fixed. `stale-soft`, `stale-hard`, `hard-exclusion` |
| A dependency on another version of the project itself fails | Fixed. `real-self-slf4j`, `self-old`, `self-same` |
| Relocations are joined too late, and an exclusion is compared with the wrong name | Fixed. `ra-alias`, `ra-excl-old-keeps-new`, `ra-direct-both`, `reloc-loser` |
| Profiles in documents of the registry are skipped without a limit | Stated: `registry_profiles_not_judged`. `reg-jdkprofile-nolevel`, `regparent-jdk-nolevel`, `reg-osprofile`, `reg-sysprop-profile` |
| One bad document of the registry ends the project | Fixed: `Invalid` and `registry_documents_not_read`. `reg-broken`, `reg-empty`, `reg-parentcycle`. `reg-badopt` is Stated |
| A small file exhausts memory, and the context is not honoured | Fixed: the bounds of section 4. `TestHostileFilesEndSoon`, `TestContextEndsAResolution` |
| The tests do not cover what the library decides | Fixed: the sets |
| Two imports of one BOM; `test-jar` and other JAR types; a parent with a range; `${artifactId}`; one declaration twice through a property; a number with a leading zero | Fixed. `bom-twice-b`, `testjar-classifier`, `managed-testjar`, `mavenplugin-type`, `parent-range`, `unprefixed`, `dup-after-props`, `TestVersionOrderIsTheResolvers` |
| A broken file of the project is accepted; `</project>` too early; one end tag too many; a misspelt element | Fixed. `own-unclosed`, `own-truncated`, `own-b_early`, `own-b_extra`, `own-misspelt` and seven more |
| The address of a repository can leak part of a password | Fixed. `TestRepositoryAddressLosesItsCredential` |
| A few scopes differ in projects with circles | Fixed: the order of work is Maven's. The sets `random`, `dense`, `inherit` |

What the work found beyond the review:

- **Maven's printed trees are of a second resolution** (step 3). Without it `stale-soft`, `stale-hard` and
  `range-soft-near` give the right packages at another place of the tree.
- **Maven keeps the dependencies of a package apart by the type that a declaration states,** also where two types
  stand for the same file. Three of 3,025 dense modules differed until the port did the same.
- **Management for the file's own declarations:** each value comes from the first entry that states it, and of two
  declarations that a property makes equal only the last is filled.
- **Managed scopes and exclusions are applied,** so `managed-scope` and `managed-exclusion` are Equal and
  `managed_not_applied` is gone. 38b's pins carry what the entry that they replace sets (`Value.Keep`).
- **A range reads the POM of every listed version in it,** as Maven does: the probe reads 83 documents, not 64.
- **A graph names the files of the target that it read** (`Graph.Files`), after the review of the Agent slice: a
  parent outside the modules changed a managed version, and nothing named the file.
- The fixtures of the package are 1.4 MiB, above the 1 MiB of the first build: the sets are 0.4 MiB of it.

**2026-12-26, the third review.** A reviewer with a generator of its own confirmed the core on 22,421 modules and
found three rocks and nine pebbles around it; the Agent's review added one. The outcome of each:

| Finding | Outcome |
|---|---|
| 1. A POM of a package that Maven calls invalid keeps its dependencies | Fixed in one place, `validity.go` (rule 2). The set `invalid`: 28 of 30 equal, 2 stated. `<optional>yes</optional>` is read as Maven reads it. A package that was collected and lost is named too |
| 2. A byte order mark is refused; UTF-16 is refused | Fixed. Both are read; the mark stays when a value is changed; a UTF-16 file is read and not changed. The reason for a file that is not one project says what was found. `TestMarksAndUTF16`, the set `files` |
| 3. A pin changes nothing for a package with a classifier or a type | Fixed: a value names the file of its entry (`Value.Type`, `Value.Classifier`); an entry without a version takes it; no value is offered that `Apply` would refuse. `TestValueNamesTheFileOfItsEntry`, against Maven's trees |
| 4. A package in the graph with no edge to it | Fixed: a dependency that is still in the tree is the end of its own edge. Every equal tree of every set is checked for a path to every package |
| 5. The version order for `0-` and a word | Fixed, and 17 such versions are in the saved answers: the old rule fails 123 pairs of them |
| 6. A range on a module of the project | Stated: `registry_not_asked_for_own_name`. The list of versions of a name of the project is not asked for; another version of such a name is (rule 3) |
| 7. Files of the project that Maven refuses are accepted | Fixed then for a table of rules. The fourth review replaced that table: see below |
| 8. `LATEST` and `RELEASE` for a parent or an import | Fixed. `par-latest`, `imp-latest` in the set `files` |
| 9. `Explanation.Reads` and `Graph.Files` disagree | Fixed: `Reads` is `Files` |
| 10. 100,000 exclusions are quadratic | Fixed: the names are sorted once |
| 11. Every `Resolve` parses every member | Fixed: `Options.Parsed`, which `mavenproject` and `mavenplan` use |
| 12. A circle with ranges; non-ASCII digits; the property `packaging` | Stated in section 4, "What remains" |
| 13. A parent at a path that was looked at and not used | Not a part of the graph: Audit records every path of the target that it read or tried to read where it reads it. The three states stay as cases against Maven's trees, `TestGraphNamesTheParentItUsed` |

**2026-12-26, the fourth review.** The reviewer's generator of a third design gave 5,610 modules with no different
tree, so collecting and settling are Maven's. It found that the fix round before had made the resolver refuse
files that Maven builds. The outcome of each finding:

| Finding | Outcome |
|---|---|
| 1. `[1.0]` is read as a range over the list: a private package fails the project, and `[1.0]` becomes `1.0.0` | Fixed: one version in brackets is taken as it is written, for a dependency and a parent (rule 1). The set `exact`, `TestOneVersionInBracketsIsNotARange`. 108 modules of the reviewer's set went from "the resolver fails" to equal |
| 2 to 4. Files that Maven builds are refused, and POMs that Maven keeps lose their dependencies: 23 forms of a file and 9 of a package's POM, three real POMs among them | The approach changed, and no form was added (rule 2). A file of the project is refused only when it is no XML, no project, or more than one. A package's POM is `Invalid` by a small set of rules that saved cases prove both ways. After: 0 of 311 and 0 of 254 forms in the direction that must hold. The sets `file-forms`, `package-forms`, `attributes` |
| 5 and 7. The list of places where a parent was looked for and not taken differs between runs, can name a file of `Files`, and names a directory | The list is no part of the graph any more. The third review of the Agent slice decided that Audit records every path of the target that it read or tried to read at its own reading place. `Graph.Files` stays: sorted, each path once, clean. `TestFilesOfAGraphAreTheSameOnEveryRun` |
| 6. `..\\p\\pom.xml` as a `relativePath` | Fixed: a backslash in a `relativePath` or a `module` is read as a separator, as Maven does, also by `ReadLinks`. The set `parent-paths`, cases `back` and `backdir` |
| 8. A pin is offered where it changes nothing | Fixed: a managed version is offered only in a file where it would be in force. The work also found that `Apply` wrote a new version for the JAR into the entry of another file of the package; it now keeps to its own file. Of 3,815 pins that were offered on three folders of the reviewer's projects and applied, none left the tree as it was. `TestPinIsOfferedOnlyWhereItIsInForce`, `TestPinBehindAnotherEntryIsNotOffered`, `TestNewManagedVersionKeepsToItsFile` |
| 9. With `${revision}` every resolution merges every module again | Fixed: `Parsed` holds the members of a set of files. 600 modules: 0.2 s, and 6 s without. `TestMembersAreNamedOnceForAllResolutions` |
| 10. An import by an unset property in the POM of a package is dropped without a word | Fixed as a mark: the package is `Missing` that BOM and keeps no dependencies, like a package whose parent the registry does not hold. Maven fails the build in the reviewer's case, as it does for such a parent. The project is not made `Unresolvable`, because the resolver does not end a project for what a package holds. `TestImportByUnsetPropertyIsMissing`, case `i-unsetver` |
| 11. Claims of this page that were not true | The table of rule 2 that gave a refusal for each rule is gone, with its list of "four refusals that are not made". The page now says what is judged, and names the rest as two classes with their counts |
| Sand: a saved set accepts any tree behind a limit | Fixed: a stated module records its exact kinds and the resolver's tree, and the test compares both. `-restate` writes them anew and logs every change |
| Sand: two changes of the code that no test noticed | Fixed: the rule for `<packaging/>` is in `package-forms` (`p-empty`), the pin for a second file of a package in `TestSecondFileOfAPackageHasItsOwnPin`. Eighteen changes of this round were each taken out once, and a test failed for each |
| Sand: the comment of `NewParsed` | Fixed: a file is found again by the place of its bytes, so a caller must not change bytes in place |

What the work found beyond the review:

- **Maven passes over a property whose text names itself** and asks the computer that builds, then the model. So
  `<version>${version}</version>` among the properties is the project's version, and no circle.
- **A test can only state one direction.** The harness now fails a module in which the resolver calls a POM
  invalid and Maven keeps its dependencies, whatever limit is present. Before, the limit that the resolver wrote
  for the invalid POM excused the difference.
- **Maven's reactor is the project.** A saved case now records the files of the modules that Maven built, failed
  for or skipped, and the comparison takes those as the members. A parent that is no module is found by its path
  only, as in Maven.
- **An edge says what the declaration itself asked for** (`Edge.Asked`), before the file's management replaced
  the version. The plan search of Audit 38 needs it, and only the collector holds it. Checked against Maven's
  verbose trees of two samples, offline: each of the 70 and 341 lines "version managed from" has the edge that
  asked for that version.
- The fixtures of the package are 1,549 KiB, 69 KiB more than before: the five new sets, and the trees that the
  four restated sets now hold.

**2026-12-26, the fifth review, the last.** The reviewer's generator gave 9,762 modules with one different tree, for a
package that relocates to itself, and 152 of 152 pins made by hand agree with Maven. It found one rock and six pebbles, all local. The outcome of each:

| Finding | Outcome |
|---|---|
| 1. A byte that is no UTF-8 in a NAME makes the file unreadable: a valid Latin-1 file with `<propriété>` is refused, and such a POM of a package is `Invalid` | Fixed. A document that declares ISO-8859-1 is decoded; in any other encoding such a byte is read as `_`, which a name can hold. The four Latin-1 forms give Maven's tree as a file and as a package. `TestNamesInOtherEncodings`, the sets `package-forms-2` and `file-forms-2`. Stated: the names and encodings that Go's reader refuses |
| 2. An element with a foreign prefix is taken for Maven's own | Fixed: an element that is written with a prefix is none of Maven's, as for Maven's reader, which knows no name spaces. Maven treats a prefix that is bound to its own name space the same way. `TestElementWithAPrefixIsNotMavens`; the forms `foreign-*` in both sets and `u-foreign-*` in `package-forms-3` |
| 3. A circle of properties gets another name on every run | Fixed: the properties are walked in the order of their names. `TestCircleOfPropertiesIsTheSameOnEveryRun`, 200 runs |
| 4. In a file that Maven refuses, declared packages vanish without a word | Fixed with two rules that follow from what the reader reads (rule 2). `TestUnreadDeclarationsAreNamed`, the set `unread`: the six forms are named, the dependencies and the configuration of a plugin are not. A version twice in one dependency is named, and the last one is read |
| 5. Changes of the code that no test noticed | Fixed. The reviewer's forms are the set `package-forms-3`; the other changes have the tests of criterion 9c. Each change of the list and of this round was taken out once, and a test failed for each. One of the list was no fault of the tests: see below |
| 6. "The registry is never asked for a name of the project" is not true | The sentence is corrected in rule 3 and in the code, and a part says what reaches Maven Central of a private project's names |
| 7. A set that does not exist is named; a field that is written and never read; counts | Fixed: `validity.go` names the sets, `element.attribute` is gone, the size and the scope table name every file, and the counts of this page were counted again |
| Sand: a package that relocates to itself; `[]` and `(1,1)`; 40,000 classifiers | Stated in "What remains" |

What the work found beyond the review:

- **What an edge asked, after a relocation.** The build before kept the text of the declaration that led to the
  relocated package. Maven's verbose tree prints the version that the relocation names: for `old` at 1.5 that is
  relocated to `new` at 1 and managed to 2, it prints "version managed from 1". `Edge.Asked` is now that version.
  `TestEdgeAskedForRelocatedAndOverruled` quotes Maven's lines.
- **A property with a prefix is a property.** `<a:b>1</a:b>` in `properties` sets `a:b` for Maven, and now here.
- **A set can hold documents of the registry that are no text,** so the three UTF-16 forms that the round before
  left out are in `package-forms` now.
- The fixtures of the package are 1,588 KiB, 39 KiB more than before: the four new sets, and the two older sets of
  forms that were saved again.

**2026-12-26, a bounded pass after the fifth review.** It compared 2,000 new modules with none different, and
`Edge.Asked` with Maven's verbose trees of the three samples: 411 of 411. It found no boulder and no rock, and
four pebbles and three sand, all in the round before. The outcome of each:

| Finding | Outcome |
|---|---|
| 1. Outside ISO-8859-1 the `_` rule makes two names one, and a version is wrong without a word; a `relativePath` with an accent is not found | Fixed with one rule that needs no table and does not read the declared encoding: a text that is no UTF-8 and no UTF-16 is read byte by byte, and a byte that is no letter of ISO-8859-1 gets a letter of its own. The reviewer's rule put such a byte at U+0100 plus the byte; Go's reader refuses U+01F7 in a name, so the letters are U+4E00 plus the byte. The editor reads the same text and writes the bytes back, so a value in such a file is offered again. `TestEveryByteHasItsOwnCharacter`, `TestNamesInOtherEncodings`; `package-forms-4`, `file-forms-3`, and `relpath-*` in `members`. What a path with such a byte means is said in "Encodings and names" |
| 2. A property called `dependency`, the configuration of a notifier and `<reports>` are named as declarations that were not read | Fixed: nothing is looked for in `configuration`, `reports` and `goals`, and a property is a name that somebody chose. `TestFreeFormContentHoldsNoDeclaration`, the forms `C-*` of both sets. Of the 1,391 POM files of the offline repository, the rules name nothing |
| 3. "The exact coordinates of a member are never asked for" is not true while the members are read | Fixed: the members that write the `artifactId` of a parent are read before the registry is asked for it. `TestParentThatIsAMemberElsewhere` with a registry that records what it is asked, and the set `members`. Maven refuses each of the seven layouts as it stands, also the one without a property, and builds each once the parent is in its local repository, with the resolver's tree. The sentence names the one case that is left. An import in brackets is no range for Maven: the sentence is corrected, `TestImportInBracketsIsNoRange` |
| 4. Three changes of the round before that no test noticed, and a fourth that changes only what is named | Each has a test now: a prefixed property in a profile and one that holds an element (`TestPrefixedPropertyOfAProfile`), a text that is UTF-8 and declares another encoding (`TestEveryByteHasItsOwnCharacter`), a part twice that the reader does not read (`TestFreeFormContentHoldsNoDeclaration`). Each change of the round before and of this one was taken out once, and a test failed for each; two rules of this round that no test needed were removed instead |
| Sand 5. A parent twice, with a capital or with a prefix takes its packages away without a word | Named by rule 2, with one more line: `TestUnreadParentIsNamed`. A misspelt parent is not named, and the page says so |
| Sand 6. "Five single things", and nine follow | Counted again: ten, with the one of this round |
| Sand 7. `<Version>`, `<scop>`, a bare `<exclusion>` inside a dependency | Stated in rule 2, "Not named" |

The fixtures of the package are 1,617 KiB, 29 KiB more than before: the three new sets.
