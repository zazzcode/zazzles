# Dependency Audit 32: PHP record, code spans, Packagist status, Yarn 4 commands

**Branch:** `audit-small-data-fixes`, from `stage`; one draft pull request.
**Requested by:** the lead of the end-to-end runs, 2026-12-23, from the gaps of those runs.
**Evaluator change:** none. The usage scan can say `not-found` for more Yarn 4 packages, and the plan
then says `remove-unused` instead of an update.

## Problem

- `--php-runtime-evidence` refused the record that the guide describes for it.
- "`DELETE`/`OPTIONS`" in an advisory became "`DELETE`[local path]".
- Composer reads abandonment from `composer.lock`, where an entry can be years old.
- For Yarn, Audit said that a package's commands are unknown, although a Yarn 4 lockfile lists them.

## Decisions

- **PHP record:** both flags accept the documented record. Correcting only the text would leave two
  forms for one fact. The older form stays, because it also holds `ext_mongodb`.
- **Text:** a slash directly before a backtick starts no path. A path inside backticks is still
  removed, together with the text up to the next space.
- **Older bundles:** a bundle with such a title and saved advisory details cannot be replayed by a
  newer build. There is no compatibility rule. The message says to make the audits again with one build.
- **Packagist:** with `--remediation-facts`, Audit reads the status of each locked public package in
  scope. The requests run after the evaluation, so they take no lookup from a recommendation. The
  answers are saved with the candidate inputs. Two optional fields, `packagist` and `not_in_lock`,
  say who marks the package. The replacement from the lock file wins. A failed request is `unknown`,
  and a limit counts the packages without an answer. The requests of one project stop after two
  minutes; what is left is `unknown`. `audit enrich` replaces the saved answers, or
  drops them without `--remediation-facts`. A package that only Packagist marks is one more package
  record in `counts.libraries`; it changes no advisory count, total or exit code.
- **Yarn:** the `bin:` block counts from lockfile metadata 8 (Yarn 4), for registry packages and
  their patches. An installed package still comes first. Yarn 1 to 3 stay as they were.
- **Install scripts:** no `yarn.lock` records them. A `remove-unused` row of a package that is not
  installed carries the note `install_script_unknown`, and `digest.md` says what to read first.
  `findings.json` holds no `remove-unused` rows, so it has no such note.

## Acceptance

| ID | Check | Test |
|---|---|---|
| AC1 | The documented PHP record gives the same row through either flag; a Node record is refused | `TestRuntimeEvidenceRecords` |
| AC2 | Code spans stay; private paths go, also inside backticks | `TestCleanText` |
| AC2a | A bundle whose saved text differs is refused, and the message says what helps | `TestReplayNamesOtherBuild`, `TestAbandonedOnPackagist` |
| AC3 | Lock file and Packagist are told apart in the data; a package without an advisory is listed; `--scope prod` keeps development packages out | `TestAbandonedOnPackagist` |
| AC4 | A failed request is `unknown`, the report says that the mark comes from the lock file, and a limit counts the packages | `TestAbandonedOnPackagist` |
| AC5 | A raw replay gives the same packages without a request, also when the audit tool found nothing or failed, `audit compare` accepts the bundle, and each package takes one request, also with `--no-cache` | `TestAbandonedOnPackagist`, `TestReadPublisherStatus` |
| AC6 | Yarn 4 without a `bin:` block means no command; Yarn 1, Yarn 3, another form of `bin` and a missing entry stay unknown | `TestYarnUsageBinsFromLock`, `TestReadBerry` |
| AC7 | The removal row, the usage result and `digest.md` say that the install script is unknown | `TestYarnRemovalNamesInstallScript`, `TestYarnUsageInstallScript` |
