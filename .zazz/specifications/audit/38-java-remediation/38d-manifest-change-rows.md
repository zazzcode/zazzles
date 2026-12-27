# Audit 38d — A plan row can be a change of a value in a manifest

[Plan](README.md) · **Branch:** `audit-38d-manifest-change-rows`, on `audit-38c-maven-release-facts`.
**Size:** about 36 counted files, plus fixtures and two schema mirrors. **Evaluator change:** none. Nothing writes
the new fields yet.

## 0. Capability

A recommendation and a next step can say what to write: in this file, in this section, this name, from this text
to that. They can say what else the change moves. The digest gives such a recommendation a row, also when the
value is no package: a property, a parent POM, an import. The row shows the change where a command would stand,
how many other packages move with it, and which of them cross a major version or go down. One package that is
pinned in several files is one member with several changes. `dependencies.jsonl`, `report.html`, `summary.md` and
`audit query deps` show all of it. The fixture is a plan written by hand over the copies of the probe run;
[38e](38e-maven-plan.md) writes real ones.

**Why we need this.** A plan row today moves a package at a location, and tells the owner how by a command or by
the name of a declaration. A Maven change is often not about a package of the graph: `tomcat.version`, or the
version of a parent. Maven has no command that edits a dependency. And one change of a parent can move 35 of 78
versions ([step 0](../../../evaluation/audit-java-step-0.md#trials)): a row that hides that hides the size of
the work. Without this slice the evaluator of 38e would have nowhere to put what the owner needs.

## 1. Required reading

- [Plan](README.md): D-15, D-18, D-22, D-27, D-28, and the [rules](README.md#rules-for-the-implementing-session).
- [Planning rules](../../../../docs/audit/reference/rules/planning.md): "Digest rows", "Route preference for a left
  copy", "Action classes", and "pnpm commands", the model for a row with an edit and no command.
  [Candidate fields](../../../../docs/audit/reference/candidate-data.md): "Actions and resolution", "Next steps
  and schedule".
- [Audit HTML reports](../20-html-report/README.md) and the [report standard](../../../standards/html-reports.md).
- Code to trace on `stage`, in `audit/internal/digest`: `indexRoots`, `subjectFor` and `subjectAt` in
  `project.go`, where a subject is made from a root edge and also from the controller of a recommendation;
  `placePlan`, `planOwnAction`, `coveringRow` and `addMove` in `place.go`; `placeRemaining`, `pick` and
  `stepAction` in `place_remaining.go`; `classifyDependency` in `classes.go`; `commandContext.implemented` in
  `commands.go`; and `StepRank` in `audit/internal/facts/vendored_steps.go`.
- In `audit/internal/report`: where the rows of the digest become "Proposed changes" (`results.go`) and the
  decision sections (`decisions.go`), and `summary.go`.

## 2. Invariants

- Every output of npm, pnpm, Yarn, Python and PHP keeps its bytes.
- **No place of the digest or the reports asks for an ecosystem to show a change.** A row shows a change because
  its record carries one.
- No action value, class, status or command reason is added. The fields of section 4 are the only new things in
  a schema.
- The digest stays balanced: every copy that the plan covers has a row, or no digest is written, as today.
- A row with a change and no command never prints a command.
- The change that a row shows, and what it says the change moves, are those of its record, text for text. The
  digest computes neither.
- Every copy that a member package clears is counted under exactly one of the member's changes.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| Record | `internal/facts/recommendation_types.go` | `ManifestChange` and `AlsoMoves`, and the optional `manifest_change` and `also_moves` on an action and on a next step |
| Schemas | `schema/zazzles.audit.remediation.v1.schema.json`, `schema/zazzles.audit.dependency.v1.schema.json`, their mirrors, `internal/schema` tests | The fields, closed, with descriptions |
| Digest | `internal/digest/project.go`, `place.go`, `place_remaining.go`, `records.go`, `types.go`, `markdown.go`, `markdown_sections.go`, tests | A subject that is a value; what it reaches; a member that keeps the change of each location; the changes on a record; the text |
| Reports | `internal/report/results.go`, `decisions.go`, `summary.go`, their templates, tests | The change, and what else moves, where a command stands |
| Queries | `cli/query_table.go`, `cli/query_views.go`, test | `deps` and `dep` show them |
| Guides | `docs/audit/guides/results.md`, `guides/recommendations.md`, `reference/records.md`, `reference/candidate-data.md`, `reference/rules/planning.md`, `query.md` | How to read a row with a change |
| Fixture | `testdata/maven/plan-by-hand/` | The saved probe run of 38a with a `candidates` part written by hand, and the goldens of its digest, records, summary and report |

**Out of scope:** computing a recommendation, trials, the saved trial observations, filling the fields for npm,
pnpm, Yarn, Python or PHP, a new layout, mockups, and the Agent's reading of the fields (phase 4).

## 4. Decisions

- **The change, on an action and on a next step** of `remediation.json`.

  ```json
  "manifest_change": {
    "manifest": "app/pom.xml",
    "section": "dependencyManagement",
    "name": "org.apache.httpcomponents:httpclient",
    "to": "4.5.14",
    "drops": ["exclusions"]
  }
  ```

  `manifest` is the file, relative to the project. `section` is the word of the file format for the part that
  holds the value; for a POM one of `dependencies`, `dependencyManagement`, `parent`, `properties`. `name` is the
  package or the property, as the file writes it. `from` is the text that stands there now and is absent when
  the value is added. `profile` names the profile that holds the value and `line` the line of the text; both are
  absent when they do not apply. `drops` is present only for an added entry that takes the place of an entry
  which sets more than a version; it holds `scope`, `exclusions`, or both
  ([D-28](README.md#shared-design-and-decisions)). Why one object and not the existing `manifest_edits`: those are
  edges of the graph, with a range and no new text, and a property is no edge. Why general names: an npm row
  could carry `package.json`, `dependencies`, a name and two ranges later. This lane does not fill it for them.
- **What else moves, on an action and on a next step** ([D-27](README.md#shared-design-and-decisions)).

  ```json
  "also_moves": {
    "moved": 32, "added": 2, "removed": 0,
    "major": [{"location": "app:org.flywaydb:flyway-core", "from": "6.4.4", "to": "8.5.13"}],
    "down": [],
    "scopes": []
  }
  ```

  `moved`, `added` and `removed` count the other packages of the project that the change moves, brings in or
  removes, each name once, beside the copies that the row clears. `major` lists the copies whose move crosses a
  major version or whose step cannot be sized, `down` those that end at a lower version than before, `scopes`
  those that stay and get another scope. In `remediation.json` the lists are whole. On a record of the digest
  each holds at most five, by location, with `major_more`, `down_more` and `scopes_more` for the rest. The field
  is absent when nothing else moves. The numbers are what the writer of the record observed; this slice only
  carries and prints them.
- **How a Maven plan uses the records that exist** ([D-18](README.md#shared-design-and-decisions)). This slice
  fixes the mapping, 38e fills it:

  | The change | In the companion |
  |---|---|
  | Raise a value | A recommendation whose controller is the value: the manifest, the name, the text as the range, the section as the kind. One action `direct-upgrade` with `manifest_edit` true, the change and what else moves. In the plan's actions when chosen |
  | Pin a version | Each copy that the pin clears is among the plan's remaining copies, with one next step `override`: the package, the target, `resolves_status` `clears`, the change and what else moves. Copies that one change clears carry the same change |
  | Nothing clears | A remaining copy with the step `replace` or `upgrade-blocked` and its reason, as today |

- **The controller's location** (`to`) is the location of the package whose version the value is, when a module
  holds it: the copy itself for its own declared version, the first affected copy by location for a property or
  a managed entry that several read, the declared package for a raise of the package that brings the copy in.
  For a value that is no package of the graph, a parent or an import, it is `<manifest>#<section>/<name>`. Why:
  the digest makes a subject from a controller only when it has a location, and the class of a row follows from
  whether a copy at that location is affected. A parent then gets `parent-led` or `major`, an own version `bump`
  or `major`, by the code that exists.
- **A subject can be a value.** `subjectFor` already makes a subject from a controller's edge, and the section of
  an unknown kind is the kind itself. So a controller with the kind `properties` gives a subject named
  `tomcat.version`, declared in `properties` of `pom.xml`. Its installed version is that of the copy at its
  location, and absent where no copy is.
- **A subject reaches the copies that its recommendation names,** covered or left, beside those whose path starts
  at it. Why: the paths of a copy start at declarations of packages; a property or a parent starts none, and its
  row would count no affected copy. This is the one general change to how the digest counts. It must change no
  row of an existing ecosystem; if it does, it is limited to subjects whose kind is no dependency section, and the
  pull request says so.
- **One member, several changes.** The override set has one member for each package name, and a member merges
  the locations that are moved. One package can be pinned in several files: in the case `modules` of
  [38b](38b-maven-trials.md), `commons-codec` gets a managed version in the root, in `c` and in `e`. So a member
  keeps, for each location, the change of the step that moved it, and its record lists each distinct change once
  with the number of the member's copies that it clears. A step keeps its change and what else moves when the
  digest turns it into a move: `stepAction` copies both. Why not one member for each file: the member is the
  answer to "what happens to this package", and its key is used by the set, the queries and the guides.
- **On a record of `dependencies.jsonl`** the action carries a list, so that a dependency row and a member read
  the same way:

  ```json
  "manifest_changes": [
    {"manifest": "pom.xml", "section": "dependencyManagement", "name": "commons-codec:commons-codec",
     "to": "1.15", "copies": 3},
    {"manifest": "c/pom.xml", "section": "dependencyManagement", "name": "commons-codec:commons-codec",
     "to": "1.15", "copies": 1}
  ]
  ```

  Each entry has the fields of `manifest_change`, `copies`, and `also_moves` when the change moves something
  else. A dependency row has one entry. A member has one for each distinct change of its locations, in the order
  of manifest, section, profile and name. The set's record lists each distinct change of its members once, with
  the copies summed. Two packages that one added property moves are two members with the same change, and the
  set prints it once.
- **No command.** A project whose tool has no command templates gets `template_not_implemented` today. That
  holds for a Maven project, whose tool is the scanner. The text of the row prints each change:

  | Change | Text of the row |
  |---|---|
  | A property | In `pom.xml`, set the property `tomcat.version` from `9.0.36` to `9.0.37` |
  | A declared or managed version | In `pom.xml`, under `dependencies`, set the version of `commons-codec:commons-codec` from `1.11` to `1.15` |
  | A parent | In `pom.xml`, set the version of the parent `org.example:parent` from `2.3.1` to `2.3.12` |
  | An added managed version | In `pom.xml`, add under `dependencyManagement`: `commons-codec:commons-codec` at `1.15` |
  | An added property | In `pom.xml`, add the property `tomcat.version` with `9.0.37` |
  | With `drops` | The line above, then: The entry that this one replaces also sets exclusions. Repeat them in the new entry, or the excluded packages come back |
  | With `also_moves` | The line above, then: Also moves 32 other packages and brings in 2. 1 crosses a major version: `org.flywaydb:flyway-core` 6.4.4 to 8.5.13 in `app` |

  The words come from the fields, not from the ecosystem. A section that the writer does not know is printed as
  "set `<name>` under `<section>`". A list that was cut ends with "and n more".
- **A declared package whose copies a value row clears** keeps its own row with the class `none` and the pointer
  to the row that clears them, as a declaration does today when another row clears its copies.
- **The reports** read the digest's rows, so they need the change and what else moves in the text, and no new
  section. The report change is reviewed with screenshots, light and dark.

**Points for the session, not verified for this page:**

- where `records.go` builds the action of a member package of a set, and how a set record lists its commands
  today; the list of changes follows that form;
- whether a controller location that names no node passes every place that looks a location up. `nameAt` cuts at
  `node_modules/` and returns the location itself otherwise; a value subject takes its name from its edge and
  must not reach it;
- which template of `internal/report` prints a row's commands.

## 5. Acceptance criteria

Tests are in `audit/internal/digest` unless a package is named. "The plan by hand" is the fixture. Its copies
are those of the probe run; its `candidates` part is written by hand and need not be a plan that Maven would
confirm. It holds three recommendations in the plan (a declared version of an affected package, patch; a
property with two affected copies, minor; an import with three, major, whose action says that it also moves 34
packages, one across a major version and one down), one package with a copy in each of two modules whose
`override` steps add a managed version in two files, one of them with `drops`, one copy with `replace`, and
one with `upgrade-blocked`. Where the probe has too few affected copies for this, the session adds copies to the
fixture by hand and says so in the pull request.

1. The digest of the plan by hand has: one dependency row for each recommendation, with the classes `bump`,
   `bump` and `major`; an override set with one member package; and the two other copies left with their route
   classes. Each row and the member carry the changes of the companion, no command, and
   `template_not_implemented`. `TestManifestChangeRows`.
2. Counts balance: for the project, the copies that rows clear plus the copies left equal the affected copies;
   each row's affected count is the number of copies that its recommendation names; and for the member, the
   `copies` of its changes add up to the copies it clears. `TestManifestChangeRows`.
3. The row of the property has the property's name as its name, the property's text as declared, `properties`
   as its section, and the version of the first copy as installed. The row of the import has no installed
   version and the class `major`; with the fixture's change size set to minor it is `parent-led`.
   `TestValueSubjects`.
4. **One package, three files.** A companion written in the test, with the shape of the case `modules`: five
   copies of one package in five modules, and `override` steps with three changes, in the root for three of
   them, in `c` and in `e`. The override set has one member. Its record lists three changes with the copies 3, 1
   and 1; the set lists the same three; the text prints three lines. `TestMemberWithSeveralChanges`.
5. The same companions under a made-up ecosystem name give the same rows and the same texts.
   `TestRowsDoNotAskForTheEcosystem`.
6. `digest.md` prints each change with the words of section 4, the sentence about what else moves on the row of
   the import, the sentence about what is dropped on the member, and each change of the override set once.
   `dependencies.jsonl` validates against the dependency schema. `summary.md` and `report.html` show the same.
   The new goldens are under `audit/testdata/maven/plan-by-hand/`. `TestManifestChangeInReports` in `audit/cli`.
7. `audit query deps` and `audit query dep <ID>` on the fixture show the changes of each row and what else
   moves. `TestManifestChangeInQueries` in `audit/cli`.
8. Both schemas accept the fields and refuse an unknown key inside them; the mirrors are equal; every new
   property has a description. The existing schema tests, with the fields listed.
9. A companion in which the plan covers a copy that no recommendation names writes no digest, with
   `digest_unbalanced`. `TestManifestChangePlanMustBalance`.
10. The goldens of the existing ecosystems pass without `-update`. `git diff --stat <base> -- audit/testdata`
    lists only `audit/testdata/maven/plan-by-hand/`.
11. The guides of section 3 show how to read a row with a change, and the documentation tests pass.
12. The pull request shows `report.html` of the fixture, light and dark.

## 6. Test strategy

- The fixture is small and written by hand, as the inventory bundle of 37c was. Its copies are real: they come
  from the saved probe run of 38a.
- Criterion 4 is the shape that the review found missing. It is a companion in Go and needs no saved run.
- Criterion 5 keeps the rule general. It fails when a text or a placement is tied to the name `maven`.
- Criterion 10 is the guard of the one general change to counting.
- Not tested here: that a plan is right, and that the numbers of `also_moves` are right. 38e proves both against
  trials and against Maven.

## 7. Execution sequence

**First failing test:** `TestManifestChangeRows`, for the row of the own declared version.

1. The types and the fields, the two schemas and their mirrors.
2. The fixture's `candidates` part.
3. The rows: the value subject, what it reaches, the step's change. Criteria 1 to 3 and 9.
4. The member with several changes. Criterion 4.
5. The text of the digest, then the reports and the queries. Criteria 5 to 7, with the goldens.
6. The guides and the screenshots.

## 8. Halt conditions

- A row of an existing ecosystem changes and the limit of section 4 does not restore it.
- The digest needs a branch on the ecosystem, or a second placement path, to give the rows of criteria 1 and 4.
- The mapping of section 4 cannot express an entry of the fixture, or the case of criterion 4, with the records
  that exist plus the two fields. Then the mapping is wrong, not the digest: stop and say which entry.
- The remediation or the dependency schema cannot take an optional field without a new schema version.

## 9. Definition of done

- [ ] Criteria 1 to 12 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The pull request lists the places of the digest that changed, each with the reason that it is general.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

**Review pass 1, 2026-12-25.**

| Finding | Outcome |
|---|---|
| 7, rock: one package pinned in several files has no place in the records | Fixed. A member keeps the change of each location; a record carries `manifest_changes`, a list, each entry with the copies it clears (section 4). Criterion 4 is the case `modules`: one member, three changes |
| 8, rock: what else a change moves is not shown to a person | Fixed here for the carrying and the showing. `also_moves` is on the action and the step, on each entry of `manifest_changes`, and in the text of the row (section 4, criterion 6). 38e fills it from the trial |
| 12, pebble: a pin drops the managed scope and exclusions of the entry it replaces | Fixed here for the showing. `drops` is part of the change and the row prints it (section 4, criterion 6). 38e reads it off the limit of phase 1 |

Also from the scratch build: the saved change needs `profile`. It was a field of `manifest_change` already; the
text now says when it is present.
