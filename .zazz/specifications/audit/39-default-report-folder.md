# Dependency Audit 39: a default folder for reports

**Branch:** `audit-output-folder`, from `stage`; one pull request.
**Requested by:** the owner, 2026-12-30: a setting for the report folder that the command line overrides, used as a
root in which Audit always creates a folder with the name of the repository.
**Evaluator change:** none. No finding, total or saved record changes.

## Decisions

- **Setting:** `reports.audit_folder` in `.zazzles/settings.yaml` of the audited project, version 1. Without it,
  `audit run` needs `--out` as before.
- **Folder of a run:** `<root>/<name of the project>/audit-<UTC time>/`. The name is the last part of the target's path,
  which is also `target` in the findings and the title of the report. A folder for each run, because a run never writes
  into a folder that has something in it, and older audits stay for a comparison.
- **`--out` wins and stays exact.** Scripts, CI and the remediation Agent depend on it, so no project name is added.
  An empty `--out` is an error, not a request for the default. `--replace` needs `--out`.
- **Root:** a full path, a path after `~/`, or a path from the project. A shared root for several projects lies outside
  each of them, so outside is allowed. The settings can come from somebody else's repository. What such a file can do is
  to create one new folder with the usual files. The [checks of the output folder](../../../audit/cli/output.go) hold for
  it too: no link on the way, no project root, nothing overwritten.
- **Inside the project only below `.zazzles`.** Every search of a project skips that folder. With another one, the second
  run read the saved lockfile of the first run as a project of its own.
- **Only `run`.** `ingest`, `enrich` and `report` work on folders that the caller names.

## Not built

- The same second reading with `--out` in the project: `--out ./audit-1` and then `--out ./audit-2`. It is older than
  this change.
- A name from the Git remote. A clone in a folder with another name gets that name.

## Acceptance

| # | Case | Expected | Test |
|---|---|---|---|
| 1 | Setting, no `--out`, two runs | Two new folders below `<root>/<name>` | `TestAuditFolderOfTheProject` |
| 2 | Setting and `--out` | Only the folder of `--out` | the same |
| 3 | Root beside the project, a full path, `~/` | Written there | the same |
| 4 | Root in the project and not below `.zazzles`, a link on the way, no setting, an empty `--out`, `--replace` alone | Exit 2, says what to do, nothing written | the same |
| 5 | A value that is no path | The audit stops and names the setting | `TestAuditFolder` |
