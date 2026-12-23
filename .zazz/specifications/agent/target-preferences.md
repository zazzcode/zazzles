# Target application standards and team preferences

## 1. Capability

The installer already seeds five editable topic standards and their `index.yaml` into a target application's
`.zazzles/standards/`. This deliverable adds two starters there: a `README.md` that tells the team what the folder is
for, and `project-preferences.md`, a short file the team fills in with how code is written in the application. The
starter index routes the preferences to every remediation and planning task, and the installed skill and source guide
tell agents to read it first. The preferences file works when nobody fills it in: `Not decided` sends the agent to the
project's own code and never stops the work.

## 2. Required reading

- [Installer seeding of target specifications](framework-rebuild/target-specs.md) and the starter list in
  `agent/install/specs.go`: the seed-only-missing behavior this deliverable reuses unchanged.
- [08 skills](framework-rebuild/08-skills.md), the paragraph that adds `document-queries.md`: the last starter added the
  same way, with its refresh test.
- [Testing](../../standards/testing.md) and [docs hygiene](../../standards/docs-hygiene.md).
- [Team settings](source-remediation-workflow/03-team-settings.md) of the source remediation workflow. Its
  table names `project-preferences.md` as the starter of this slice: how code is written (record access, data layer,
  dependencies and who approves them, validation, tests, style, compatibility), read by every repair agent and the lead.
  Its `remediation-workflow.md` holds runs, drafts and people and is not part of this slice.

## 3. Invariants

- A seeded file is written only when it is missing, or when it still has an earlier starter text
  ([starter file updates](starter-file-updates.md)). Any other existing file stays byte-identical and keeps its
  inode, mode and modification time through install, refresh, verify, rollback and remove.
- An `index.yaml` that the team edited is never replaced. When an upgrade adds a starter beside it, the installer lists the new file
  and asks the operator to review the routes, as it does today.
- `Not decided` means unknown. The agent looks in the project, follows what the project shows, records a question when
  it shows nothing, and continues. It never writes a preference itself; it may propose one in its report.
- No preference permits closing, hiding or skipping a finding, lowers a repair rule or switches off verification. The
  installed guide decides whether a weakness is gone; a standard decides how this project does the repair. A conflict
  that would leave the weakness open is recorded and not followed.
- Both seeded files are language neutral, name no application, sample or framework, and hold no secrets: they are
  tracked with the application.
- Every link in the two seeded files resolves inside the target after a fresh install.

## 4. Scope

| Path | Change | Reason |
|---|---|---|
| `agent/install/standards/README.md` | new | Explains the folder, its types, ownership, adding and routing, upgrades and the relation to the installed guides |
| `agent/install/standards/project-preferences.md` | new | The team preferences starter |
| `agent/install/standards/index.yaml` | modified | Routes `project-preferences.md` to remediation and planning tasks |
| `agent/install/specs.go` | modified | Embeds and seeds the two files |
| `agent/install/preferences_test.go` | new | Acceptance tests below |
| `agent/install/standards_test.go` | modified | Adds the two files to the existing starter lists |
| `agent/assets/remediate/SKILL.md` | modified | Read the preferences first |
| `agent/assets/remediate/references/sources.md` | modified | Read the preferences first; a records answer is the team's stated limit |
| `agent/assets/remediate/references/project-settings.md` | modified | Team preferences section and the current starter list |
| `docs/agent/installing.md` | modified | Number and list of starters |
| `.zazz/specifications/agent/target-preferences.md`, `.zazz/specifications/spec-index.md` | new, modified | This specification and its index row |

One pull request. Diff limited to `agent/install/`, `agent/assets/remediate/`, `docs/agent/installing.md` and
`.zazz/specifications/`.

Out of scope: `remediation-workflow.md` and any setting about runs, drafts, people or schedules (draft PR #232, slice
3); installer code beyond embedding and listing the files; changes to the spec builder skill, which already reads the
routed index; edits to `sources.md` near the `model_answers` paragraph and the triage section, which draft PR #229
changes.

## 5. Decisions

**Decision.** Seed both files through the existing starter list. **Why.** The seed-only-missing path already gives the
required lifecycle and the refresh notice; new code would add risk without behavior.

**Decision.** Do not route `README.md` in the index. **Why.** It explains the folder and holds no rule; routing it would
load it into every task.

**Decision.** Each preference is a question heading, one line on what to answer, and `Not decided`. **Why.** One question
per entry keeps answers short and lets a test prove every entry starts unknown.

**Decision.** Entries: record access; data layer; libraries to use and avoid; whether a new dependency may be added and
who approves; validation; error response shape; tests; style; places not to edit; compatibility for existing callers.
**Why.** They answer the questions engineers asked in repairs. Sizing and naming changes and who answers questions are
process settings and belong to the later workflow file. **Rejected alternative.** Keeping them here, as the first draft
of the brief proposed; the workflow review moved them.

**Decision.** In `sources.md`, the records entry counts only as committed at the baseline revision. A limit it states
is applied with its own failing test and cited. An entry that allows more than the code, a comparable route or the
stored data shows, or that changed in the same draft as the repair, is contradictory evidence: the injection repair
stays, the item is `needs_owner` and both are cited. A written answer alone never makes the reach answer "no", and
`Not decided` is no evidence either way. **Why.** The most frequent open question in repairs was which records a caller
may see, but a written answer must never widen access past what the project shows.

**Decision.** `project-preferences.md` is read before every repair whether or not the index lists it; a team stops
using an entry by setting it back to `Not decided`. The README needs no route and does not trigger the review-routes
notice. **Why.** An upgraded installation keeps its own index without the new route, and the guides must agree.

## 6. Acceptance criteria

1. A fresh install into an empty JavaScript, Python and PHP application seeds both files byte-identical to the embedded
   starters, and every relative link in them resolves. `TestInstallSeedsProjectPreferences`.
2. The starter index routes `project-preferences.md` by activity for remediation and planning; the README is not routed.
   `TestInstallSeedsProjectPreferences` and `TestInstallRemediationStandards`.
3. Every preference entry is one question with `Not decided` as its value; the file states the meaning of `Not decided`,
   that it never stops the work, that the agent never fills it in and may propose, the limits on what a preference can
   do, and that no secrets belong there; it names no programming language. `TestProjectPreferencesStarter`.
4. The README states the types, ownership, adding and routing, upgrades, and that the guide decides whether the weakness
   is gone, the standard decides how, and a conflict is recorded and not followed. `TestStandardsReadmeStarter`.
5. Both installed copies of `SKILL.md` and `references/sources.md` tell agents to read the preferences first;
   `project-settings.md` repeats the limits. `TestInstallReadsPreferencesFirst`.
6. In each of the three applications, edited copies of both files stay byte-identical and the same file through a
   refresh from the previous build, verify, rollback, verify and remove. `TestProjectPreferencesSurviveLifecycle`, plus
   the two paths added to `TestOwnerStandardsSurviveInstallation` and `TestStandardsRejectUnsafePaths`.
7. An older installation with its own index receives both files, keeps the index and is asked to review routes.
   `TestPreferencesRefreshKeepsProjectIndex`.

## 7. Test strategy

Table-driven over the three manifests (`package.json`, `pyproject.toml`, `composer.json`) for seeding, links and the
lifecycle; the installer ignores the manifest, so the table proves that no application kind changes the result. Content
tests read the installed copies and check phrases section by section. Symbolic-link refusal and owner-file survival
reuse the existing tables by adding the two paths.

## 8. Definition of done

- [ ] Acceptance tests fail before the change and pass after it.
- [ ] `go build ./...`, `go vet ./...`, `go test -count=1 ./...`, `go test -race ./agent/install`, `gofmt -l` on changed
  Go files, and `go run ./tools/mdlint` over the changed Markdown pass.

## 9. Implementation and review change log

- 2026-12-15. Specification 02 of the source remediation workflow series (draft PR #232,
  `.zazz/specifications/agent/source-remediation-workflow/02-the-loop.md`) reads `project-preferences.md` in its prepare
  step, so its file list will include the files this slice installs: `.zazzles/standards/README.md` and
  `.zazzles/standards/project-preferences.md`.
- 2026-12-15. Implemented as specified. The seven acceptance tests failed on the assets before the change and pass after
  it. Judgment call: the preferences entry "Which places must changes not edit?" stays here as a code-writing rule;
  draft PR #232 also plans a "Paths not to change" workflow setting, and the two should be reconciled when that file
  lands.
- 2026-12-15, independent review. The records entry no longer counts as a limit on its own word (decision above;
  the reviewer of a draft checks whether the entry changed in it). The preferences are always read, routed or not, and
  the README, `project-settings.md` and `docs/agent/installing.md` say so; `installing.md` shows the route for tools
  that read only the index. A new README alone no longer asks for a route. `Not decided` with nothing in the project
  means the narrowest choice that keeps existing callers working, reported with a proposed answer. A finding in a place
  not to edit is held as `needs_owner`. One term, "remediation guide", with links to the section that holds the rule.
  `sources.md` opens with the preferences and names them in the implementer hand-off. Tests:
  `TestInstallReadsPreferencesFirst`, `TestProjectPreferencesStarter`, `TestStandardsReadmeStarter` and the new
  `TestPreferencesAlwaysReadAndReadmeUnrouted`.
