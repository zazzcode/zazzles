# Audit 38b — What the plan still needs from the resolver

[Plan](README.md) · **Branch:** `audit-38b-resolver-for-plans`, on `audit-38a-maven-copies`. Where the pull
request of the resolver (#706) is still open, these changes go there, and this page is its checklist.
**Size:** about 8 counted files, plus fixtures. **Evaluator change:** none.

## 0. Capability

The resolver `audit/internal/parse/maven` already says where a version is written and resolves a project after
a change. This slice adds the few facts that a plan needs and that it does not give yet: what each library asks
for before the project's management, which declarations lost their version, every package that reads a value,
and a value's type and classifier. It adds one edit: a version for a declaration that has none.

**Why we need this.** The first plans of the three samples were made with what is built
([measured](README.md#measured-plans)). They showed four gaps. A plan cannot tell that a library gets less than it
asks for, because an edge carries the version after management. A raise of a parent that takes a managed version
away ends the trial, and the plan cannot say which declaration to complete. A property that two packages read is
searched with the releases of one. And a package that is there only with a classifier cannot be pinned.

### What is built

Read on the branch `audit-37d-maven-findings` on 2026-12-26. The first version of this page asked for all of it;
none of it is work of this slice.

| Built | Where | What this page called it before |
|---|---|---|
| `Explain` returns `Explanation{Origins, Reads, Graph, Limits}` | `origin.go` | The same, without `Graph` and `Limits` |
| `Origin{Package, Raise, Pins, Reason, Managed}` | `origin.go` | Without `Managed`: what the management of the file sets for the package beside a version |
| `Value{File, Section, Name, Profile, Text, Line, Artifact, Own, InUse, Keep}` | `edit.go` | `InUse` was `Current`; `Keep` was `Replaces` |
| `InUse` is the version that a text, or a property to add, stands for. It is empty for a range, for a text that is no version, and for a managed version to add | `edit.go` | The page asked for a version in every case. The plan reads the graph for the empty ones |
| `Keep` is set for a managed version to add when the management of its file sets a scope or exclusions for the package. `Apply` writes them into the new entry, so only the version changes | `edit.go` | The page read this off the limit `managed_not_applied`. That limit is gone: the resolver applies managed scopes and exclusions |
| `Apply` | `edit.go`, `tree.go` | The same |
| `Graph.Files`: every file of the target that a resolution read | `graph.go` | `Reads` |
| The walk "the nearest version that decides", the property rule "the property that the deciding version text reads", the pin files | `origin.go` | The same rules |
| 11 cases with 25 entries of `edits.json`, each equal to real Maven; `TestEditsEqualMaven`, `TestOrigins`, `TestReadsBoundATrial`, `TestApply` | `testdata/edits`, tests | Criteria 1 to 7 of the first page |
| Maven's order of versions, without a library | `audit/internal/mavenorder` | The page named a library that is no longer used for it |

## 1. Required reading

- [Plan](README.md): D-12, D-28, D-30, D-32, [the cases](README.md#the-cases-real-maven-decides).
- [38e](38e-maven-plan.md), section 4: fit, companions, and which releases are tried. They are the readers of
  what this slice adds.
- The resolver as built, on the branch of 37d: `origin.go`, `edit.go`, `tree.go`, `collect.go`, `graph.go`, and
  the notes of its builder.
- The cases: `<container>/_test-findings/audit-38-cases/README.md`.

## 2. Invariants

- `Resolve`, `Explain` and `Apply` keep their results for every fixture that exists.
- The package reads only the registry and the files it is handed, and names no package, group or framework.
- **A value is something a file of the project writes, or could write.**
- **A change is checked by reading.** `Apply` returns files in which the reader finds the new text at the place
  of the value, or an error and no files.
- **Maven's result decides.** Where this page and Maven's saved tree for a case differ, the tree is the rule.
- **A value that `Apply` would refuse is not offered.**
- **One function says which files a resolution read:** `Graph.Files`.

## 3. Scope

| Files | New or modified | Change |
|---|---|---|
| `audit/internal/parse/maven/collect.go`, `graph.go` | Modified | `Edge.Asked` |
| `audit/internal/parse/maven/origin.go` | Modified | `Value.Readers`; the declarations without a version, as values; `Explanation.Reads` equals `Graph.Files` or goes |
| `audit/internal/parse/maven/edit.go`, `tree.go` | Modified | `Value.Type` and `Value.Classifier`; a version for a declaration that has none |
| `audit/internal/parse/maven/*_test.go` | Modified | Section 5 |
| `audit/internal/parse/maven/testdata/edits/` | New fixtures | The cases to add, each with Maven's trees |
| `audit/internal/inventory/inventory.go`, test | Modified | An edge of the inventory can carry what was asked for, so a saved run keeps it |

**Out of scope:** which release a value should get, advisories, the rule for fit itself, the plan, exclusions and
removals as changes, plugin versions, and writing a file of the target.

## 4. Decisions

- **`Edge.Asked`: what the library itself asks for.** An edge has `Requirement`, the version text after the
  management of the project. `Asked` is the version that the declaration of the library gives, after the
  library's own parents, properties and management, and before the project's management replaces it. Maven calls
  it the version before management; its tree prints "version managed from". Why here: the resolver holds that
  version at the moment when management overwrites it, and nothing later can get it back. Why it matters: with
  `Requirement` alone, `spring-boot-autoconfigure` 4.0.7 beside a `spring-boot` pinned at 3.0.0 looks content,
  because the pin replaced what it asks for. For a declaration of the file itself, `Asked` is its own version.
- **Declarations without a version are values.** A declaration of a file of the project that has no version
  after management is left out today and named in the limit `declarations_not_read`, as text. `Explain` and
  `Resolve` also return each one as a `Value`: the file, the section `dependencies`, the name, the type and the
  classifier, the profile, and an empty `Text`. `Apply` on such a value writes a `version` element into that
  declaration. Why: when a raise of a parent takes a managed version away, the plan completes the step by giving
  the declaration the version that it had ([38e](38e-maven-plan.md), companions). The plan must not read a name
  out of a sentence.
- **`Value.Readers`** names every package of the graph whose version text reads the value, sorted. `Artifact`
  stays the first of them. Why: the releases of a value are those that every reader has (38e); with one reader
  named, a shared property is searched with the wrong list.
- **Type and classifier are part of a value.** Maven's key of a managed entry has four parts: group, artifact,
  type and classifier. `Value` gets `Type` and `Classifier`, empty for a JAR without a classifier. A pin for a
  package that the graph holds with a classifier, or as another type, carries them, and `Apply` writes them. Two
  artifacts of one package can need two pins. Where a module holds a package only with a classifier, the pin
  without one moves nothing; it is not offered, and the pin with the classifier is. Until this is built,
  `Explain` offers no pin for such a package, and the reason says that the pin needs a classifier.
- **One answer for the files that were read.** `Graph.Files` is it. A look of the plan resolves a module again
  when `Graph.Files` of its first resolution holds a changed file. `Explanation.Reads` gives the same list or is
  removed. Why one: two lists disagreed in the review of the resolver, and a list that is too short means that a
  module which moved is not looked at until the whole plan is resolved, where the plan is then dropped.
- **A value inside a profile that was not active is not seen.** The resolver reads the profiles that Maven
  would activate. A version that such a profile sets is in no graph, so no origin names it, and a raise of the
  value of the main part does not change it. The limit `profiles_not_active` of phase 1 names the profile. This
  page adds nothing but the statement and a test of it; 38e repeats it on the plan.
- **What a managed version keeps** ([D-28](README.md#shared-design-and-decisions)) is built: `Keep`. The
  reviewer's projects show both sides with real Maven. A managed version in a module that names only the version
  brings an excluded package back and turns a `test` package into `compile`. The same entry written with the
  exclusion and the scope changes the versions and nothing else. The second is what `Apply` writes.
- **The rules of the walk and of the property pin** are as built. The table of the three measured arrangements
  of a property stays in the builder's notes and in the cases; two forms that the rule covers have no case yet.

### The cases to add

Each has `before/`, `after-<edit>/` and its entry in `edits.json`, as the 11 cases have. **Real Maven's result
decides.** The column says what Maven 3.9.12 gave for the reviewers' files, where it was run.

| Case | Before, and the edit | Maven |
|---|---|---|
| `parent-two-properties` | A public parent; the properties `jackson-bom.version` and `spring-framework.version` added | Run on 2026-12-25: the three Jackson packages become 2.11.4, `spring-core` and `spring-jcl` 5.2.15.RELEASE |
| `project-defines-import-property` | The project defines `jackson-bom.version` under the public parent. Edit 1: the parent raised. Edit 2: the property raised | Run: with edit 1 Jackson stays and Spring moves; with edit 2 the three Jackson packages move |
| `pin-keeps-entry` | A root that manages `httpclient` with an exclusion and `commons-codec` with the scope `test`, in a parent document of the registry of the test; `app` needs a module that declares `httpclient`. The edit: managed versions for both in `app`, with `Keep` | Run on 2026-12-26 for the same entries in a root of the project: with the exclusion and the scope written, `commons-logging` stays out and `commons-codec` stays `test`; only versions move. Without them, the package comes back and the scope becomes `compile` |
| `lost-version` | A declaration without a version that a public parent manages. Edit 1: the parent raised to a release that does not manage it. Edit 2: the same with the declaration given the version it had | Not run. Expected: with edit 1 Maven refuses the project, as in the case `no-version` of 37b; with edit 2 it builds |
| `classifier-only` | A module that holds a package only with a classifier, as Netty's native transports are held. Edit 1: a managed version without the classifier. Edit 2: with it | Not run. Expected: edit 1 moves nothing, edit 2 moves the package |
| `asked-before-management` | No edit: the case `pin-transitive/after-add-managed` as it is | Not run in this form. Maven's verbose tree names the version that was managed away |
| Two forms of the property rule | An import, and a declaration, in a file of the project whose version text reads a property that only a public parent defines; the property added | Not run |
| `profile-not-active` | A profile that is not active sets the version of a managed entry; the main part sets another | Not run. Expected: Maven uses the main part |

## 5. Acceptance criteria

"Offline" means the saved documents as the registry, and no socket.

1. Offline, every case to add of section 4 that has an edit joins `TestEditsEqualMaven`: `Apply` with the value
   and the text of `edits.json`, then `Resolve`, gives Maven's trees for `after-<edit>/`.
2. `Edge.Asked`, `TestEdgesSayWhatWasAsked`: in `pin-transitive` after the managed version is added, the edge
   from `httpclient` to `commons-codec` has the requirement `1.15` and asked `1.11`. In a graph without
   management on the way, both are equal. For each edge of that case that Maven's verbose tree marks as managed,
   `Asked` is the version that Maven names.
3. The declarations without a version, `TestLostVersions`: in `lost-version` after edit 1, the resolution names
   the declaration as a value with an empty text; `Apply` with the version it had gives the files of edit 2, and
   they resolve to Maven's trees.
4. `Value.Readers`, `TestReadersOfAValue`: in `project-property`, the property that one package reads has one
   reader; a property written in the test that two declarations read has both, sorted.
5. Type and classifier, `TestClassifierIsPartOfAValue`: in `classifier-only`, the pin that is offered carries
   the classifier, `Apply` writes it, and the result equals Maven's tree for edit 2. No pin without it is
   offered. Two entries of one package with two classifiers are two values.
6. `Keep`, `TestPinKeepsWhatManagementSets`: in `pin-keeps-entry`, the managed versions that are offered carry
   the exclusion and the scope; the files that `Apply` writes resolve to Maven's trees for the entry written
   with them. An entry in force with a version only gives no `Keep`.
7. One answer for the files, `TestOneAnswerForFilesRead`: for every case and the probe, the files that decide
   whether a module is resolved again are `Graph.Files`; resolving only the modules whose list holds the changed
   file gives the same as resolving all.
8. `profile-not-active`, `TestValueInAProfileThatIsOff`: the origin names the value of the main part, the limit
   of phase 1 names the profile, and the result equals Maven's tree.
9. The two forms of the property rule: Maven is run before and after the property is added. Where it moves the
   packages, the property is offered and the case joins criterion 1. Where it moves nothing, the property is not
   offered, and the rule is corrected in the change log.
10. The tests of the resolver that exist pass unchanged, and two runs of `TestOrigins` give equal bytes. Run
    under `-race`.

## 6. Test strategy

- **Expected values come from Maven's trees,** never from the resolver's own output. For `Asked` it is Maven's
  verbose tree, which names the version before management.
- A form that a later review finds is a new case with Maven's trees, not a new rule.
- Not tested here: fit. This slice gives the fact; 38e judges it.

## 7. Execution sequence

**First failing test:** `TestEdgesSayWhatWasAsked`. It fails because an edge has no such field.

1. `Edge.Asked`, and the edge of the inventory. Criterion 2.
2. The cases to add that need no new code, with Maven's trees. Criteria 1, 6 and 8.
3. The declarations without a version, and the edit. Criterion 3.
4. `Value.Readers`. Criterion 4.
5. Type and classifier. Criterion 5.
6. One answer for the files. Criterion 7.
7. The two forms of the property rule. Criterion 9.

## 8. Halt conditions

- Maven's verbose tree and `Asked` differ for an edge, and the difference is not in this slice's code.
- A case to add differs from Maven before any edit. The resolver is then wrong on a plain project; record the
  case and stop.
- A third case in a row needs a new row in the table of property pins. Then the rule "the deciding version
  text" is wrong; stop and say which case.
- The inventory cannot take what an edge asked for without a new schema version.

## 9. Definition of done

- [ ] Criteria 1 to 10 pass, and the gates of the [plan](README.md#how-to-build-from-here).
- [ ] The pull request lists the cases with Maven's result for each edit.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

**Scratch build, 2026-12-25, and its move into the branches of phase 1.** The whole first version of this page
was built: "What is built" lists it under the names that it has.

**Review pass 1, 2026-12-25.** The property pin became one general rule; a declaration without a version got its
answer; the cases of the reviewer were run.

**Review pass 2, 2026-12-26.**

| Finding | Outcome |
|---|---|
| 1, boulder: nothing says that libraries contradict each other | The fact that the rule needs is added here: `Edge.Asked` (section 4, criterion 2). The declarations without a version become values, so a route that stops there can be completed (criterion 3) |
| 2, boulder: `managed_not_applied` is gone | Fixed. The page names `Keep` and `Origin.Managed` as built, and the limit is out. The stated case `pin-replaces-entry` became `pin-keeps-entry`, an equal case; the designer ran Maven on the entry written with the exclusion and the scope |
| 3, rock: most of this page is built | Fixed. "What is built" says what is built, with the built names and the two places where the built meaning differs: `InUse` is empty in two cases, and the limit is gone. The slice is what is left, about 8 files, and the first failing test is one that fails |
| 4, rock: type and classifier | Fixed. They are part of a value (section 4, criterion 5), with the case `classifier-only` |
| 7, rock: a shared property | The fact is added here: `Value.Readers` (criterion 4) |
| 16, pebble: a value inside a profile that was not active | Stated, with a case (criterion 8) |
| 18, pebble: two functions name the files read | Fixed. `Graph.Files` is the one (invariant, criterion 7) |
| 19, sand: stale names | Out. The page names the resolver's own order of versions and no library |
