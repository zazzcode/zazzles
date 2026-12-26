# Audit 38d — A plan row can be a change of a value in a manifest

[Plan](README.md) · **Branch:** `audit-38d-manifest-change-rows`, on `audit-38c-maven-release-facts`.
**Size:** about 34 counted files, plus fixtures and two schema mirrors. **Evaluator change:** none. Nothing writes
the new field yet.

## 0. Capability

A recommendation and a next step can say what to write: in this file, in this section, this name, from this text
to that. The digest gives such a recommendation a row, also when the value is no package: a property, a parent
POM, an import. The row shows the change where a command would stand. `dependencies.jsonl`, `report.html`,
`summary.md` and `audit query deps` show it. The fixture is a plan written by hand over the copies of the probe
run; [38e](38e-maven-plan.md) writes real ones.

**Why we need this.** A plan row today moves a package at a location, and tells the owner how by a command or by
the name of a declaration. A Maven change is often not about a package of the graph: `tomcat.version`, or the
version of a parent. And Maven has no command that edits a dependency. Without this slice the evaluator of 38e
would have nowhere to put the one thing that the owner needs: the edit.

## 1. Required reading

- [Plan](README.md): D-15, D-18, D-22, and the [rules](README.md#rules-for-the-implementing-session).
- [Planning rules](../../../../docs/audit/reference/rules/planning.md): "Digest rows", "Route preference for a left
  copy", "Action classes", and "pnpm commands", the model for a row with an edit and no command.
  [Candidate fields](../../../../docs/audit/reference/candidate-data.md): "Actions and resolution", "Next steps
  and schedule".
- [Audit HTML reports](../20-html-report/README.md) and the [report standard](../../../standards/html-reports.md).
- Code to trace on `stage`, in `audit/internal/digest`: `indexRoots`, `subjectFor` and `subjectAt` in
  `project.go`, where a subject is made from a root edge and also from the controller of a recommendation;
  `placePlan`, `planOwnAction` and `coveringRow` in `place.go`; `placeRemaining`, `pick` and `stepAction` in
  `place_remaining.go`; `classifyDependency` in `classes.go`; `commandContext.implemented` in `commands.go`; and
  `StepRank` in `audit/internal/facts/vendored_steps.go`.
- In `audit/internal/report`: where the rows of the digest become "Proposed changes" (`results.go`) and the
  decision sections (`decisions.go`), and `summary.go`.

## 2. Invariants

- Every output of npm, pnpm, Yarn, Python and PHP keeps its bytes.
- **No place of the digest or the reports asks for an ecosystem to show a change.** A row shows a change because
  its record carries one.
- No action value, class, status or command reason is added. The field is the only new thing in a schema.
- The digest stays balanced: every copy that the plan covers has a row, or no digest is written, as today.
- A row with a change and no command never prints a command.
- The change that a row shows is the one of its record, text for text. The digest computes none.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| Record | `internal/facts/recommendation_types.go` | `ManifestChange`, and the optional `manifest_change` on an action and on a next step |
| Schemas | `schema/zazzles.audit.remediation.v1.schema.json`, `schema/zazzles.audit.dependency.v1.schema.json`, their mirrors, `internal/schema` tests | The field, closed, with descriptions |
| Digest | `internal/digest/project.go`, `place_remaining.go`, `records.go`, `types.go`, `markdown.go`, `markdown_sections.go`, tests | A subject that is a value; what it reaches; the change on a record; the change in the text |
| Reports | `internal/report/results.go`, `decisions.go`, `summary.go`, their templates, tests | The change where a command stands |
| Queries | `cli/query_table.go`, `cli/query_views.go`, test | `deps` and `dep` show the change |
| Guides | `docs/audit/guides/results.md`, `guides/recommendations.md`, `reference/records.md`, `reference/candidate-data.md`, `reference/rules/planning.md`, `query.md` | How to read a row with a change |
| Fixture | `testdata/maven/plan-by-hand/` | The saved probe run of 38a with a `candidates` part written by hand, and the goldens of its digest, records, summary and report |

**Out of scope:** computing a recommendation, trials, the saved trial observations, filling the field for npm,
pnpm, Yarn, Python or PHP, a new layout, mockups, and the Agent's reading of the field (phase 4).

## 4. Decisions

- **The field.**

  ```json
  "manifest_change": {
    "manifest": "pom.xml",
    "section": "properties",
    "name": "tomcat.version",
    "from": "9.0.36",
    "to": "9.0.37",
    "profile": "",
    "line": 31
  }
  ```

  `manifest` is the file, relative to the project. `section` is the word of the file format for the part that
  holds the value; for a POM one of `dependencies`, `dependencyManagement`, `parent`, `properties`. `name` is the
  package or the property. `from` is absent when the value is added. `profile` and `line` are absent when they do
  not apply. Why one object and not the existing `manifest_edits`: those are edges of the graph, with a range and
  no new text, and a property is no edge. Why general names: an npm row could carry
  `package.json`, `dependencies`, a name and two ranges later. This lane does not fill it for them.
- **How a Maven plan uses the records that exist** ([D-18](README.md#shared-design-and-decisions)). This slice
  fixes the mapping, 38e fills it:

  | The change | In the companion |
  |---|---|
  | Raise a value | A recommendation whose controller is the value: the manifest, the name, the text as the range, the section as the kind. One action `direct-upgrade` with `manifest_edit` true and the change. In the plan's actions when chosen |
  | Pin a version | The copy is among the plan's remaining copies, with one next step `override`: the package, the target, `resolves_status` `clears`, and the change |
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
- **A next step keeps its change** when the digest turns it into a move of the override set: `stepAction` copies
  the field.
- **No command.** A project whose tool has no command templates gets `template_not_implemented` today. That
  holds for a Maven project, whose tool is the scanner. The record's action carries `manifest_change`; the text
  of the row prints it:

  | Change | Text of the row |
  |---|---|
  | A property | In `pom.xml`, set the property `tomcat.version` from `9.0.36` to `9.0.37` |
  | A declared or managed version | In `pom.xml`, under `dependencies`, set the version of `commons-codec:commons-codec` from `1.11` to `1.15` |
  | A parent | In `pom.xml`, set the version of the parent `org.example:parent` from `2.3.1` to `2.3.12` |
  | An added managed version | In `pom.xml`, add under `dependencyManagement`: `commons-codec:commons-codec` at `1.15` |
  | An added property | In `pom.xml`, add the property `tomcat.version` with `9.0.37` |

  The words come from the fields, not from the ecosystem. A section that the writer does not know is printed as
  "set `<name>` under `<section>`".
- **The override set** lists each change once. Two packages that one added property moves are two member packages
  with the same change, and the set's text prints it once.
- **A declared package whose copies a value row clears** keeps its own row with the class `none` and the pointer
  to the row that clears them, as a declaration does today when another row clears its copies.
- **The reports** read the digest's rows, so they need the change in the text and no new section. The report
  change is reviewed with screenshots, light and dark.

**Points for the session, not verified for this page:**

- where `records.go` builds the action of a member package of a set, and whether the set record lists commands
  only or can list changes;
- whether a controller location that names no node passes every place that looks a location up. `nameAt` cuts at
  `node_modules/` and returns the location itself otherwise; a value subject takes its name from its edge and
  must not reach it;
- which template of `internal/report` prints a row's commands.

## 5. Acceptance criteria

Tests are in `audit/internal/digest` unless a package is named. "The plan by hand" is the fixture. Its copies
are those of the probe run; its `candidates` part is written by hand and need not be a plan that Maven would
confirm. It holds three recommendations in the plan (a declared version of an affected package, patch; a
property with two affected copies, minor; an import with three, major), one remaining copy with an `override`
step that adds a managed version, one with `replace`, and one with `upgrade-blocked`. Where the probe has too few
affected copies for this, the session adds copies to the fixture by hand and says so in the pull request.

1. The digest of the plan by hand has: one dependency row for each recommendation, with the classes `bump`,
   `bump` and `major`; an override set with one member package; and the two other copies left with their route
   classes. Each row and the member carry the `manifest_change` of the companion, no command, and
   `template_not_implemented`. `TestManifestChangeRows`.
2. Counts balance: for the project, the copies that rows clear plus the copies left equal the affected copies,
   and each row's affected count is the number of copies that its recommendation names.
   `TestManifestChangeRows`.
3. The row of the property has the property's name as its name, the property's text as declared, `properties`
   as its section, and the version of the first copy as installed. The row of the import
   has no installed version and the class `major`; with the fixture's change size set to minor it is
   `parent-led`. `TestValueSubjects`.
4. The same companion under a made-up ecosystem name gives the same rows and the same texts.
   `TestRowsDoNotAskForTheEcosystem`.
5. `digest.md` prints each change with the words of section 4, and the override set prints its change once.
   `dependencies.jsonl` validates against the dependency schema. `summary.md` and `report.html` show the rows
   with the change. The new goldens are under `audit/testdata/maven/plan-by-hand/`.
   `TestManifestChangeInReports` in `audit/cli`.
6. `audit query deps` and `audit query dep <ID>` on the fixture show the change of each row.
   `TestManifestChangeInQueries` in `audit/cli`.
7. Both schemas accept the field and refuse an unknown key inside it; the mirrors are equal; every new property
   has a description. The existing schema tests, with the field listed.
8. A companion in which the plan covers a copy that no recommendation names writes no digest, with
   `digest_unbalanced`. `TestManifestChangePlanMustBalance`.
9. The goldens of the existing ecosystems pass without `-update`. `git diff --stat <base> -- audit/testdata`
   lists only `audit/testdata/maven/plan-by-hand/`.
10. The guides of section 3 show how to read a row with a change, and the documentation tests pass.
11. The pull request shows `report.html` of the fixture, light and dark.

## 6. Test strategy

- The fixture is small and written by hand, as the inventory bundle of 37c was. Its copies are real: they come
  from the saved probe run of 38a.
- Criterion 4 keeps the rule general. It fails when a text or a placement is tied to the name `maven`.
- Criterion 9 is the guard of the one general change to counting.
- Not tested here: that a plan is right. 38e proves that against trials and against Maven.

## 7. Execution sequence

**First failing test:** `TestManifestChangeRows`, for the row of the own declared version.

1. The type and the field, the two schemas and their mirrors.
2. The fixture's `candidates` part.
3. The rows: the value subject, what it reaches, the step's change. Criteria 1 to 4 and 8.
4. The text of the digest, then the reports and the queries. Criteria 5 and 6, with the goldens.
5. The guides and the screenshots.

## 8. Halt conditions

- A row of an existing ecosystem changes and the limit of section 4 does not restore it.
- The digest needs a branch on the ecosystem, or a second placement path, to give the rows of criterion 1.
- The mapping of section 4 cannot express one of the six entries of the fixture with the records that exist plus
  the one field. Then the mapping is wrong, not the digest: stop and say which entry.
- The remediation or the dependency schema cannot take an optional field without a new schema version.

## 9. Definition of done

- [ ] Criteria 1 to 11 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The pull request lists the places of the digest that changed, each with the reason that it is general.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

No changes recorded.
