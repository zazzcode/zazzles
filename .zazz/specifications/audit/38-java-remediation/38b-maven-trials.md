# Audit 38b — What the plan still needs from the resolver

[Plan](README.md) · **Branch:** `audit-38b-resolver-for-plans`, on `audit-38a-maven-copies`. Where the pull
request of the resolver (#706) is still open, these changes go there, and this page is its checklist.
**Size:** about 5 counted files, plus one saved set of cases. **Evaluator change:** none.

## 0. Capability

The resolver `audit/internal/parse/maven` says where a version is written, resolves a project after a change,
and says what each library asks for before the project's management. This slice adds the last three facts
that a plan needs: which declarations have no version, an edit that writes one, and every package that reads a
value. All three exist in the prototype of the search, with their tests.

**Why we need this.** The plan of [38e](38e-maven-plan.md) completes a step with companions. When a raise of a
parent takes a managed version away, the plan must know which declaration lost it, and be able to write it. And
a property that two packages read must be searched with the releases that both have. In verademo the first
decides whether the plan has a second part at all: the raise of the parent stopped at `javax.servlet:jstl`
until the plan could give it its version back.

### What is built

Read on the branch `audit-37b-maven-resolver` at `9f06acd65` on 2026-12-26. The first versions of this page
asked for all of it; none of it is work of this slice.

| Built | Where | Shown by |
|---|---|---|
| `Explain` returns `Explanation{Origins, Reads, Graph, Limits}`; `Origin{Package, Raise, Pins, Reason, Managed}` | `origin.go` | `TestOrigins` |
| `Value{File, Section, Name, Type, Classifier, Profile, Text, Line, Artifact, Own, InUse, Keep}` | `edit.go` | — |
| `InUse` is the version that a text, or a property to add, stands for. It is empty for a range, for a text that is no version, and for a managed version to add | `edit.go` | — |
| `Keep` is set for a managed version to add when the management of its file sets a scope or exclusions for the package. `Apply` writes them into the new entry, so only the version changes | `edit.go` | `TestPinKeepsWhatManagementSets`, `TestPinUnderInheritedManagementKeepsScopeAndExclusion` |
| **Type and classifier are part of a value.** A package that others bring in as two files has a pin for each. A pin is offered only in a file where it would be the entry in force | `edit.go`, `origin.go` | `TestSecondFileOfAPackageHasItsOwnPin`, `TestPinIsOfferedOnlyWhereItIsInForce`, `TestPinBehindAnotherEntryIsNotOffered` |
| **`Edge.Asked`:** the version text before the file's management replaced it: that of the declaration in the POM of the library or, **when the package was relocated, the version that the relocation names.** Maven's verbose tree prints it as "version managed from" | `collect.go`, `graph.go` | `TestEdgesSayWhatWasAsked`, `TestEdgeAskedForRelocatedAndOverruled`; checked against Maven's verbose trees of two samples: each of the 70 and 341 lines "version managed from" has the edge that asked for that version |
| **`Graph.Files`:** every file of the target that a resolution read. It is the one list; `Explanation.Reads` is the same list, and an earlier second list is gone | `graph.go` | `TestGraphNamesTheFilesItRead`, `TestFilesOfAGraphAreTheSameOnEveryRun`, `TestReadsBoundATrial` |
| The inventory of a run names the files that were read or looked for, as one list with a state for each | `audit/internal/inventory`, branch of 37c | — |
| `Apply`; the walk "the nearest version that decides"; the property rule "the property that the deciding version text reads" | `edit.go`, `origin.go` | 11 cases with their entries of `edits.json`, each equal to real Maven: `TestEditsEqualMaven` |
| Maven's order of versions, without a library | `audit/internal/mavenorder` | — |

## 1. Required reading

- [Plan](README.md): D-12, D-28, D-30, D-32, [the cases](README.md#the-cases-real-maven-decides).
- [38e](38e-maven-plan.md), section 4: fit, companions, and which releases are tried. They are the readers of
  what this slice adds.
- The resolver as built, on the branch of 37b: `origin.go`, `edit.go`, `tree.go`, `collect.go`, `graph.go`, and
  the notes of its builder, with the list of what is held back in the prototype.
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

All three additions are in the prototype of the search, outside the repository, and move from there.

| Files | New or modified | Change |
|---|---|---|
| `audit/internal/parse/maven/graph.go` | Modified | `Graph.Unversioned` |
| `audit/internal/parse/maven/edit.go` | Modified | `Apply` writes a version into a declaration that has none; `Value.Readers` |
| `audit/internal/parse/maven/origin.go` | Modified | `Value.Readers` is filled |
| `audit/internal/parse/maven/api_test.go` | Modified | `TestLostVersions`, `TestLostVersionOfAProfileAndTwice`, `TestReadersOfAValue` |
| `audit/internal/parse/maven/testdata/oracle/lost-version.json.gz` | New | The saved set of the case, with Maven's results |

**Out of scope:** which release a value should get, advisories, the rule for fit itself, the plan, exclusions and
removals as changes, plugin versions, writing a file of the target, and what an edge asked for in the saved
inventory: the record of a search holds the misfits of each look, so the inventory needs no new field.

## 4. Decisions

- **`Graph.Unversioned`: the declarations without a version, as values.** A declaration of a file of the
  target that has no version after management is left out of the graph and named in the limit
  `declarations_not_read`, as text. The graph also returns each one as a `Value`: the file, the section
  `dependencies`, the name, the type and the classifier, the profile, and an empty `Text`. Why: when a raise of
  a parent takes a managed version away, the plan completes the step by giving the declaration the version that
  it had ([38e](38e-maven-plan.md), companions). The plan must not read a name out of a sentence.
- **`Apply` writes a version into such a declaration,** also inside a profile. The file that it writes for the
  case `lost-version` is byte for byte the file that Maven built. The form inside a profile is tested on a
  registry written in the test only; it has no case of Maven.
- **`Value.Readers`** names every package of the graph whose version text reads the value, sorted. `Artifact`
  is the first of them. Why: the releases of a value are those that every reader has (38e); with one reader
  named, a shared property is searched with the wrong list. It is a reading of the files, and Maven has no such
  answer to compare with; it is tested on the case `project-property` and on a registry written in the test.
- **`Edge.Asked` is built.** For the plan it matters in one more way than the last revision said: for a
  relocated package it is the version that the relocation names, as Maven prints it. In verademo
  `slf4j-log4j12` 2.0.20 is relocated to `slf4j-reload4j`, and the edge of the relocation asks for 2.0.20.
- **A value inside a profile that was not active is not seen.** The resolver reads the profiles that Maven
  would activate. A version that such a profile sets is in no graph, so no origin names it, and a raise of the
  value of the main part does not change it. The limit `profiles_not_active` of phase 1 names the profile. This
  page adds nothing but the statement and a test of it; 38e repeats it on the plan.
- **What a managed version keeps** ([D-28](README.md#shared-design-and-decisions)) is built: `Keep`. A managed
  version in a module that names only the version brings an excluded package back and turns a `test` package
  into `compile`. The same entry written with the exclusion and the scope changes the versions and nothing
  else. The second is what `Apply` writes.

### The cases

**Real Maven's result decides.**

| Case | What it is | State |
|---|---|---|
| `lost-version` | A real parent that manages a declaration, and its later release that does not: the project, the parent raised, and the version written into the declaration | Made, with Maven: it builds the project, refuses it after the raise of the parent, and builds it with the version written. Moves with this slice |
| A package that is there as two files | Two entries of one package with two classifiers | Built in phase 1, on a registry written in the test |
| What an edge asked | The case `pin-transitive` after the managed version, and two samples with Maven's verbose trees | Built in phase 1 |
| A pin that keeps what management sets | A managed entry with an exclusion and a scope, in the file and inherited | Built in phase 1 |
| `import-property/after-add-managed-pair` | Two managed versions together, as a step with a companion writes them | Made, with Maven's tree. Moves with 38e |
| `parent-two-properties`, `project-defines-import-property` | Two arrangements of a property under a public parent. Maven was run on the reviewer's files on 2026-12-25: with the property of the project raised, the three Jackson packages move; with the parent raised, they stay | Not made as fixtures. To add here |
| Two forms of the property rule | An import, and a declaration, in a file of the project whose version text reads a property that only a public parent defines; the property added | Not run |
| `profile-not-active` | A profile that is not active sets the version of a managed entry; the main part sets another | Not run. Expected: Maven uses the main part |

## 5. Acceptance criteria

"Offline" means the saved documents as the registry, and no socket. Criteria 1 to 3 pass in the prototype.

1. The declarations without a version, `TestLostVersions`: in `lost-version`, after the raise of the parent,
   the graph names the declaration as a value with an empty text; `Apply` with the version it had gives a file
   that is byte for byte the one that Maven built, and it resolves to Maven's tree.
2. The same inside a profile, and for a declaration that is there twice: `TestLostVersionOfAProfileAndTwice`,
   on a registry written in the test.
3. `Value.Readers`, `TestReadersOfAValue`: in `project-property`, the property that one package reads has one
   reader; a property written in the test that two declarations read has both, sorted.
4. The two cases of a property under a public parent are fixtures with Maven's trees and join
   `TestEditsEqualMaven`.
5. `profile-not-active`, `TestValueInAProfileThatIsOff`: the origin names the value of the main part, the limit
   of phase 1 names the profile, and the result equals Maven's tree.
6. The two forms of the property rule: Maven is run before and after the property is added. Where it moves the
   packages, the property is offered and the case joins criterion 4. Where it moves nothing, the property is not
   offered, and the rule is corrected in the change log.
7. The tests of the resolver that exist pass unchanged, and two runs of `TestOrigins` give equal bytes. Run
   under `-race`.

## 6. Test strategy

- **Expected values come from Maven,** never from the resolver's own output: its trees, and for the case
  `lost-version` also whether it builds the project at all.
- `Value.Readers` has no answer of Maven to compare with. It is tested as a reading of the files.
- A form that a later review finds is a new case with Maven's trees, not a new rule.
- Not tested here: fit. This slice gives the fact; 38e judges it.

## 7. Execution sequence

**First failing test:** `TestLostVersions`. It fails in the repository because a graph has no such list.

1. `Graph.Unversioned`, the change of `Apply`, and the set `lost-version`. Criteria 1 and 2.
2. `Value.Readers`. Criterion 3.
3. The fixtures of criterion 4, with Maven's trees.
4. Criteria 5 and 6, each with a run of Maven.

## 8. Halt conditions

- A graph that had no declaration without a version gets one, or loses a package, through this slice.
- A case to add differs from Maven before any edit. The resolver is then wrong on a plain project; record the
  case and stop.
- A third case in a row needs a new row in the table of property pins. Then the rule "the deciding version
  text" is wrong; stop and say which case.

## 9. Definition of done

- [ ] Criteria 1 to 7 pass, and the gates of the [plan](README.md#how-to-build-from-here).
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

The criterion numbers in the rows of pass 2 are those of that revision.

**Built and measured, 2026-12-26.** The resolver's part of pass 2 is built: on the branch of 37b, or in the
prototype with its tests.

| Point | Outcome |
|---|---|
| What is built since the last revision | "What is built" has `Edge.Asked`, type and classifier with a pin only where it is in force, and `Graph.Files` as the one list, each with its test. The slice is the three additions that are still in the prototype: `Graph.Unversioned`, the edit, `Value.Readers` |
| 9: what a relocated package asked | `Edge.Asked` is the version that the relocation names, as Maven's verbose tree prints it ("What is built", section 4) |
| The criteria | Those that phase 1 meets are gone from the list; the cases table says which case is made, with Maven or without |
| An edge of the inventory with what was asked | Dropped from the scope: the record of a search holds the misfits of each look |

**Review pass 3, 2026-12-26.** No finding names this page. The plan in two parts needs nothing more from the
resolver than this slice had: the three additions. One thing that the designer recommends and that is not
built would add to it: an edit that takes a value of the project back, a property or a managed version, for the
companion "take back" ([D-39](README.md#shared-design-and-decisions)). It needs cases of Maven as the edits of
this page have them, and it is not in this slice's scope until the owner decides.
