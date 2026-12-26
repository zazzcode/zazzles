# Audit 38d — A plan row can be a change of a value in a manifest

[Plan](README.md) · **Branch:** `audit-38d-manifest-change-rows`, on `audit-38c-maven-release-facts`.
**Size:** about 38 counted files, plus fixtures and two schema mirrors. **Evaluator change:** none. Nothing writes
the new fields yet.

## 0. Capability

A recommendation and a next step can say what to write: in this file, in this section, this name, from this text
to that, with everything that the edit needs. They can say what else the change moves, and what it would hold
below what. The digest gives such a recommendation a row, also when the value is no package: a property, a parent
POM, an import. The row shows the changes where a command would stand. One step can hold several changes; one
package that is pinned in several files is one member with several changes; a plan that is a chain keeps its
order. `dependencies.jsonl`, `report.html`, `summary.md` and `audit query deps` show all of it. The fixture is a
plan written by hand over the copies of the probe run; [38e](38e-maven-plan.md) writes real ones.

**Why we need this.** A plan row today moves a package at a location, and tells the owner how by a command or by
the name of a declaration. A Maven change is often not about a package of the graph: `tomcat.version`, or the
version of a parent. Maven has no command that edits a dependency. One change of a parent moved 32 other packages
in the plan of verademo. And a person who writes a managed version from a row that names only the version brings
an excluded package back. Without this slice the search of 38e would have nowhere to put what the owner needs.

## 1. Required reading

- [Plan](README.md): D-15, D-18, D-22, D-27, D-28, D-30, D-36, D-37, D-38, and
  [how to build from here](README.md#how-to-build-from-here).
- [38e](38e-maven-plan.md), section 4: steps, companions, fit, the forced route. This page carries and shows
  them; it decides none of them.
- [Planning rules](../../../../docs/audit/reference/rules/planning.md): "Digest rows", "Route preference for a left
  copy", "Action classes", and "pnpm commands", the model for a row with an edit and no command.
- [Audit HTML reports](../20-html-report/README.md) and the [report standard](../../../standards/html-reports.md).
- Code to trace, in `audit/internal/digest`: `indexRoots`, `subjectFor` and `subjectAt` in `project.go`;
  `placePlan`, `planOwnAction`, `coveringRow` and `addMove` in `place.go`; `placeRemaining`, `pick` and
  `stepAction` in `place_remaining.go`; `classifyDependency` in `classes.go`; the order of rows in `order.go`;
  `alternatives` in `alternatives.go`; `commandContext.implemented` in `commands.go`; and `StepRank` in
  `audit/internal/facts/vendored_steps.go`.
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
- **A row prints everything that the edit needs.** What a record holds of a change is in the text of the row:
  the type and the classifier, the scope and the exclusions.
- What a row shows is what its record holds, text for text. The digest computes none of it.
- **A copy that is left is never counted as cleared because it has a route.** A step with misfits on a left copy
  is shown apart.
- Every copy that a member package clears is counted under exactly one of the member's changes.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| Record | `internal/facts/recommendation_types.go` | `ManifestChange`, `AlsoMoves`, `Misfit` and `Order`; the optional `manifest_changes`, `also_moves` and `misfits` on an action and on a next step; the optional `chain`, `orders`, `misfits_before` and `misfits_after` on a plan |
| Schemas | `schema/zazzles.audit.remediation.v1.schema.json`, `schema/zazzles.audit.dependency.v1.schema.json`, their mirrors, `internal/schema` tests | The fields, closed, with descriptions |
| Digest | `internal/digest/project.go`, `place.go`, `place_remaining.go`, `order.go`, `records.go`, `types.go`, `markdown.go`, `markdown_sections.go`, tests | A subject that is a value; what it reaches; a member that keeps the change of each location; the order of a chain; the changes on a record; the text |
| Reports | `internal/report/results.go`, `decisions.go`, `summary.go`, their templates, tests | The changes, what else moves and the forced route, where a command stands |
| Queries | `cli/query_table.go`, `cli/query_views.go`, test | `deps`, `dep` and `residual` show them |
| Fixture | `testdata/maven/plan-by-hand/` | The saved probe run of 38a with a `candidates` part written by hand, and the goldens of its digest, records, summary and report |

**Out of scope:** computing a recommendation, trials, the saved record of a search, filling the fields for npm,
pnpm, Yarn, Python or PHP, a new layout, mockups, the guides (38g), and the Agent's reading of the fields
(phase 4).

## 4. Decisions

- **The changes, on an action and on a next step** of `remediation.json`. A list, because a step can need more
  than one change ([38e](38e-maven-plan.md), companions). The first entry is the change that was searched for;
  the others are its companions.

  ```json
  "manifest_changes": [
    {"manifest": "app/pom.xml", "section": "dependencyManagement",
     "name": "org.apache.httpcomponents:httpclient", "to": "4.5.14",
     "scope": "test", "exclusions": ["commons-logging:commons-logging"]},
    {"manifest": "app/pom.xml", "section": "dependencies", "name": "javax.servlet:jstl",
     "to": "1.2", "companion": "lost_version", "line": 61}
  ]
  ```

  | Field | Meaning | Present |
  |---|---|---|
  | `manifest` | The file, relative to the project | Always |
  | `section` | The word of the file format for the part that holds the value; for a POM `dependencies`, `dependencyManagement`, `parent` or `properties` | Always |
  | `name` | The package or the property, as the file writes it | Always |
  | `type`, `classifier` | Of the entry, when it has one that is not the default. They are part of what the entry is: two entries of one package can differ in them | When they apply |
  | `profile`, `line` | The profile that holds the value; the line of the text | When they apply |
  | `from` | The text that stands in the file when the row is made: the text of the file, or the text that an earlier row of the plan wrote at this place. In the second case the row has no `line`, and no `scope` or `exclusions`, because the entry states them already | Unless the value is added |
  | `to` | The new text | Always |
  | `scope`, `exclusions` | For a managed version that is added: what the new entry must state beside the version, because it takes the place of an entry that states them ([D-28](README.md#shared-design-and-decisions)) | When the entry in force states them |
  | `companion` | Why the change is part of the step: `lost_version`, `held_below` or `apart` | On every entry but the first |
  | `breaking` | The companion crosses a major line, or its step cannot be sized. Only a companion `apart` can: the package that stayed behind follows its family. The rows of the prototype do not hold this yet | On such a companion |

  Why one list and not the existing `manifest_edits`: those are edges of the graph, with a range and no new text,
  and a property is no edge. Why general names: an npm row could carry `package.json`, `dependencies`, a name and
  two ranges later. This lane does not fill it for them.
- **What else moves, on an action and on a next step** ([D-27](README.md#shared-design-and-decisions)).

  ```json
  "also_moves": {
    "moved": 32, "added": 2, "removed": 0,
    "major": [{"location": "app:org.flywaydb:flyway-core", "from": "6.4.4", "to": "8.5.13"}],
    "down": [], "scopes": [],
    "adds_advisories": [{"location": "app:org.apache.tomcat.embed:tomcat-embed-core", "ids": ["GHSA-…"]}]
  }
  ```

  `moved`, `added` and `removed` count the other packages of the project that the step moves, brings in or
  removes, each name once, beside the copies that the row clears. `major` lists the copies whose move crosses a
  major version or cannot be sized, `down` those that end lower, `scopes` those that stay and get another scope.
  `adds_advisories` lists the affected copies that stay open and got advisories that they did not have before
  the plan ([D-33](README.md#shared-design-and-decisions)). In `remediation.json` the lists are whole. On a record
  of the digest each holds at most five, with a count of the rest.
- **What does not fit, on a next step** ([D-30](README.md#shared-design-and-decisions)). The fields are those
  of the search.

  ```json
  "misfits": [{"module": "app", "from": "org.springframework.boot:spring-boot-autoconfigure@4.0.7",
               "to": "org.springframework.boot:spring-boot", "kind": "below", "size": "major",
               "asked": "4.0.7", "gets": "3.0.0"}]
  ```

  `from` is the library that asks, with its version; it is empty for the module itself. `kind` is `below`,
  `across` or `apart`; `size` is there for `below` and for `apart`: patch, minor or major. The field is on the step of a copy that is left with
  `fix_does_not_fit`: its forced route. With the switch of D-15 it is also on the steps of the plan's second
  part.
- **On the plan:** the number of misfits before the plan and after it (`misfits_before`, `misfits_after`), and
  the orders that the search tried ([D-37](README.md#shared-design-and-decisions)).

  ```json
  "orders": [{"left": 21, "new_advisories": 8},
             {"first": "org.springframework.boot:spring-boot-starter-parent", "to": "4.2.1", "left": 8, "kept": true},
             {"first": "org.keycloak:keycloak-saml-core", "left": 33}]
  ```

  The first entry is the usual order. `first` is the value that another order began with, and `to` its target;
  without `to` the value had no target on the project as it is, and no plan began with it. `left` is the number
  of affected copies that the order left. `orders` is absent when only the usual order ran.
- **A plan that is a chain** carries `"chain": true`: each action and step was tried on top of those before it,
  in the order of the lists ([D-36](README.md#shared-design-and-decisions)).
- **How a Maven plan uses the records that exist** ([D-18](README.md#shared-design-and-decisions)). This slice
  fixes the mapping, 38e fills it:

  | The change | In the companion |
  |---|---|
  | A step that raises a value | A recommendation whose controller is the value: the manifest, the name, the text as the range, the section as the kind. One action `direct-upgrade` with `manifest_edit` true, the changes and what else moves. In the plan's actions when chosen |
  | A step that pins a version | Each copy that the pin clears is among the plan's remaining copies, with one next step `override`: the package, the target, `resolves_status` `clears`, the changes and what else moves |
  | A release clears a copy and does not fit | A remaining copy with the reason `fix_does_not_fit` and one next step `upgrade-blocked`: the package, the target, the changes that would force it, and `misfits` |
  | Nothing clears | A remaining copy with the step `replace` or `upgrade-blocked` and its reason, as today |

  Why `upgrade-blocked` for a forced route: the step means today that a clearing release exists and cannot be
  installed as things are. The route order gives it the last rank, so the digest leaves the copy and shows the
  route; no rule of the ranking changes.
- **The controller's location** (`to`) is the location of the package whose version the value is, when a module
  holds it: the copy itself for its own declared version, the first affected copy by location for a property or
  a managed entry that several read, the declared package for a raise of the package that brings the copy in.
  For a value that is no package of the graph, a parent or an import, it is `<manifest>#<section>/<name>`. Why:
  the digest makes a subject from a controller only when it has a location, and the class of a row follows from
  whether a copy at that location is affected.
- **A subject can be a value.** `subjectFor` already makes a subject from a controller's edge, and the section of
  an unknown kind is the kind itself. So a controller with the kind `properties` gives a subject named
  `tomcat.version`, declared in `properties` of `pom.xml`.
- **A subject reaches the copies that its recommendation names,** covered or left, beside those whose path starts
  at it. This is the one general change to how the digest counts. It must change no row of an existing
  ecosystem; if it does, it is limited to subjects whose kind is no dependency section, and the pull request
  says so.
- **One member, several changes.** The override set has one member for each package name, and a member merges
  the locations that are moved. One package can be pinned in several files: in the case `modules`,
  `commons-codec` gets a managed version in the root, in `c` and in `e`. So a member keeps, for each location,
  the changes of the step that moved it, and its record lists each distinct change once with the number of the
  member's copies that it clears. `stepAction` copies the changes, what else moves and the misfits of a step.
- **On a record of `dependencies.jsonl`** the action carries `manifest_changes` with the fields above and
  `copies` on each entry. A dependency row has the entries of its step. A member has one for each distinct
  change of its locations. The set's record lists each distinct change of its members once, with the copies
  summed.
- **The order of a chain.** For a project whose plan has `chain`, the rows keep the order of the plan: the
  actions in their order, then the override set with its members in the order of the steps. The order by class
  and by copies cleared stays for every other project. Why: each step stands on those before it, and a row that
  is moved up would be made on a project that it was not tried on.
- **Alternatives** ([38e](38e-maven-plan.md), the records). A recommendation's alternatives of the kinds
  `within_line` and `full_coverage` are shown as today. The digest computes none for a plan with `chain`.
- **No command.** A project whose tool has no command templates gets `template_not_implemented` today. That
  holds for a Maven project. The text of the row prints each change:

  | Change | Text of the row |
  |---|---|
  | A property | In `pom.xml`, set the property `tomcat.version` from `9.0.36` to `9.0.37` |
  | A declared or managed version | In `pom.xml`, under `dependencies`, set the version of `commons-codec:commons-codec` from `1.11` to `1.15` |
  | A parent | In `pom.xml`, set the version of the parent `org.example:parent` from `2.3.1` to `2.3.12` |
  | An added managed version | In `pom.xml`, add under `dependencyManagement`: `commons-codec:commons-codec` at `1.15` |
  | With a type or a classifier | The line above, with: type `pom`, classifier `linux-x86_64` |
  | With `scope` or `exclusions` | The line above, then: with the scope `test`, and excluding `commons-logging:commons-logging`. The entry takes the place of one that states them |
  | An added property | In `pom.xml`, add the property `tomcat.version` with `9.0.37` |
  | A companion, lost version | And give `javax.servlet:jstl` the version `1.2` in `pom.xml`. The parent no longer sets it |
  | A companion, held below | And set `commons-io:commons-io` to `2.19.0`, which `commons-fileupload` now asks for |
  | A companion, apart | And set `tomcat-embed-websocket` to `9.0.37`, to go with `tomcat-embed-core` |
  | With `also_moves` | Also moves 32 other packages and brings in 2. 1 crosses a major version: `org.flywaydb:flyway-core` 6.4.4 to 8.5.13 in `app` |
  | With `adds_advisories` | `tomcat-embed-core` stays open and gets 9 advisories that it did not have |
  | A later row for a value that an earlier row wrote | In `pom.xml`, under `dependencies`, set the version of `commons-io:commons-io` from `2.14.0` to `2.19.0`. The `from` is what step 2 wrote |
  | A companion, apart, across a major line | And set `slf4j-log4j12` from `1.7.7` to `2.0.20`, to go with `slf4j-api`. **Major version** |
  | A forced route, on a left copy | A change clears this copy and does not fit: it holds `spring-boot` at `3.0.0` where `spring-boot-autoconfigure 4.0.7` asks for `4.0.7`. Not counted as cleared |
  | The head of a plan with misfits counted | 5 places where a library does not get the version it asks for before the plan, 3 after it. A step of the plan adds no such place |
  | The head of a plan with `orders` | In the usual order, the small changes first, the plan leaves 21 vulnerable packages. With `spring-boot-starter-parent` first, at `4.2.1`, it leaves 8: that is this plan. `keycloak-saml-core` does not fit the project as it is, so no plan begins with it |

  The words come from the fields, not from the ecosystem. A section that the writer does not know is printed as
  "set `<name>` under `<section>`". A list that was cut ends with "and n more".
- **Where a person sees the orders.** The orders and the two counts of misfits are in the head of the project's
  plan, in `digest.md`, `report.html` and `summary.md`: they say which plan this is. A plan whose first step
  crosses a major line, where another order stayed inside it, says so there.
- **No row names a misfit that a step makes larger.** Such a step gets a companion or is not in the plan
  ([D-38](README.md#shared-design-and-decisions)). What a reader sees of it is the companion on the row.
- **A release that is too new** shows its publish time and when the wait ends, by the code that shows it for a
  Node row.
- **A declared package whose copies a value row clears** keeps its own row with the class `none` and the pointer
  to the row that clears them.
- **The reports** read the digest's rows, so they need the texts and no new section. The report change is
  reviewed with screenshots, light and dark.

**Points for the session, not verified for this page:**

- where `records.go` builds the action of a member package of a set, and how a set record lists its commands
  today; the list of changes follows that form;
- whether a controller location that names no node passes every place that looks a location up;
- how `order.go` is told to keep an order, and whether one field on the plan is enough;
- which template of `internal/report` prints a row's commands and a left copy's route.

## 5. Acceptance criteria

Tests are in `audit/internal/digest` unless a package is named. "The plan by hand" is the fixture. Its copies
are those of the probe run; its `candidates` part is written by hand and need not be a plan that Maven would
confirm. It holds, as a chain: a declared version of an affected package, patch; a property with two affected
copies, minor; an import with three, major, whose action has a companion for a lost version, `also_moves` with
34 packages, one across a major version, `adds_advisories` for one copy, and a companion `apart` that crosses a major line; a later
action that changes, as a companion, a value that an earlier action wrote; `orders` with three entries and the
two counts of misfits on the plan; one package with a copy in each of
two modules whose `override` steps add a managed version in two files, one of them with a classifier, a scope
and an exclusion; one copy left with `fix_does_not_fit` and a forced route with two misfits; one with
`replace`; and one with `upgrade-blocked` for a release that is too new. Where the probe has too few affected
copies for this, the session adds copies to the fixture by hand and says so in the pull request.

1. The digest of the plan by hand has: one dependency row for each recommendation, with the classes `bump`,
   `bump` and `major`; an override set with one member package; and three copies left with their route classes.
   Each row and the member carry the changes of the companion, no command, and `template_not_implemented`.
   `TestManifestChangeRows`.
2. Counts balance: the copies that rows clear plus the copies left equal the affected copies; each row's
   affected count is the number of copies that its recommendation names; for the member, the `copies` of its
   changes add up to the copies it clears. The copy with the forced route is among the left. `TestManifestChangeRows`.
3. The row of the property has the property's name as its name, the property's text as declared, `properties`
   as its section, and the version of the first copy as installed. The row of the import has no installed
   version and the class `major`. `TestValueSubjects`.
4. **One package, three files.** A companion written in the test, with the shape of the case `modules`: five
   copies of one package in five modules, and `override` steps with three changes. The override set has one
   member; its record lists three changes with the copies 3, 1 and 1. `TestMemberWithSeveralChanges`.
5. **The order of a chain.** The rows of the plan by hand are in the order of the plan, although the row of the
   import clears the most copies. With `chain` taken out of the same companion, the rows are in the order of
   today. `TestRowsKeepThePlansOrder`.
6. **The text holds what the edit needs.** For every entry of every `manifest_changes` list of the fixture, the
   line of the row names the file, the section, the name, both texts, and the type, the classifier, the scope
   and each exclusion where the entry has them. The row of the later action names, as its `from`, the text that
   the earlier action wrote, and no line. `TestRowTextIsComplete`.
7. The same companions under a made-up ecosystem name give the same rows and the same texts.
   `TestRowsDoNotAskForTheEcosystem`.
8. `digest.md` prints the sentences of section 4 for the companion, for what else moves, for the copy that got
   advisories, for the companion across a major line, for the forced route and for the release that is
   too new, and each change of the override set once. The head of the project's plan prints the two counts of
   misfits and the orders. `dependencies.jsonl` validates against the dependency schema. `summary.md` and
   `report.html` show the same. The new goldens are under `audit/testdata/maven/plan-by-hand/`. `TestManifestChangeInReports` in
   `audit/cli`.
9. `audit query deps`, `dep` and `residual` on the fixture show the changes of each row, what else moves, what
   the companions of a step, and the forced route of the left copy. `TestManifestChangeInQueries` in `audit/cli`.
10. Both schemas accept the fields and refuse an unknown key inside them; the mirrors are equal; every new
    property has a description.
11. A companion in which the plan covers a copy that no recommendation names writes no digest, with
    `digest_unbalanced`. `TestManifestChangePlanMustBalance`.
12. The goldens of the existing ecosystems pass without `-update`. `git diff --stat <base> -- audit/testdata`
    lists only `audit/testdata/maven/plan-by-hand/`.
13. The pull request shows `report.html` of the fixture, light and dark.

## 6. Test strategy

- The fixture is small and written by hand. Its copies are real: they come from the saved probe run of 38a.
- Criteria 4, 5 and 6 are the shapes that two reviews found missing: several files, the order, and a row that
  the edit can be made from.
- Criterion 7 keeps the rule general. It fails when a text or a placement is tied to the name `maven`.
- Criterion 12 is the guard of the two general changes: what a subject reaches, and the order of a chain.
- Not tested here: that a plan is right, and that the numbers on a row are right. 38e proves both.

## 7. Execution sequence

**First failing test:** `TestManifestChangeRows`, for the row of the own declared version.

1. The types and the fields, the two schemas and their mirrors.
2. The fixture's `candidates` part.
3. The rows: the value subject, what it reaches, the step's changes. Criteria 1 to 3 and 11.
4. The member with several changes; the order of a chain. Criteria 4 and 5.
5. The text of the digest, then the reports and the queries. Criteria 6 to 9, with the goldens.
6. The screenshots.

## 8. Halt conditions

- A row of an existing ecosystem changes and the limit of section 4 does not restore it.
- The digest needs a branch on the ecosystem, or a second placement path, to give the rows of criteria 1 and 4.
- The mapping of section 4 cannot express an entry of the fixture with the records that exist plus the new
  fields. Then the mapping is wrong, not the digest: stop and say which entry.
- A step `upgrade-blocked` with a target is placed as a cleared copy by a path of the digest.
- The remediation or the dependency schema cannot take an optional field without a new schema version.

## 9. Definition of done

- [ ] Criteria 1 to 13 pass, and the gates of the [plan](README.md#how-to-build-from-here).
- [ ] The pull request lists the places of the digest that changed, each with the reason that it is general.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

**Review pass 1, 2026-12-25.** A member keeps the change of each location (finding 7); what else a change moves
is carried and shown (finding 8).

**Review pass 2, 2026-12-26.**

| Finding | Outcome |
|---|---|
| 1, boulder: nothing says that a plan does not fit | Carried and shown here: `misfits` on the step of a left copy, the mapping of a forced route to `upgrade-blocked`, the invariant that such a copy is not counted as cleared, the row text (section 4, criteria 2, 8 and 9). 38e decides what a misfit is |
| 2, boulder: `managed_not_applied` is gone, so `drops` would be empty | Fixed. `drops` is gone. A change holds `scope` and `exclusions`, both schemas have them, and the row prints them (section 4, criterion 6). 38e builds the edit from the row alone |
| 4, rock: type and classifier | Fixed. Both are fields of a change and words of the row (section 4, criteria 4 and 6) |
| 6, rock: a change may make an open copy worse | Carried and shown: `adds_advisories` (section 4, criterion 8) |
| 13, pebble: a release that is too new | The row shows the publish time and when the wait ends, as a Node row does |
| 14, pebble: alternatives | Covered: the two kinds that 38e fills are shown by the code that exists; none is computed for a chain |
| 15, pebble: the order for a person | Fixed. A plan that is a chain keeps its order; criterion 5 |
| 21, sand: the guides | Moved to 38g |

A step can now hold several changes, so `manifest_change` became the list `manifest_changes` on an action and
on a step as well.

**Built and measured, 2026-12-26.** The rows of the prototype's plans were applied to the three samples from
the saved rows alone, and real Maven gave the trees of the search. The page was brought up to what the rows
hold:

| Point | Outcome |
|---|---|
| 8: a row names the text that stands in the file when the row is made | The field `from`, the row text for a later row, criterion 6 |
| 3: a misfit that a step widens | Now part of the rule of 38e, so no row names one. `widens` is gone from the fields, the texts and the criteria. A misfit `apart` has a size. A companion `apart` can cross a major line; the row marks it (`breaking`, section 4, criterion 8) |
| 1, 2: the orders that were tried | `orders` and the two counts of misfits on the plan, and their sentences in the head of the plan (section 4, criterion 8) |
| The fields of a misfit | They are those of the search now: `module`, `from`, `to`, `kind`, `size`, `asked`, `gets`. One shape, no mapping |
