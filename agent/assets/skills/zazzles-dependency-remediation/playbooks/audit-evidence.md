# Keep audit inputs and output isolated

## Planning card

Applies when a session starts, reruns, compares or retains an audit. A planning session that
receives verified findings can read only [When re-audit is unavailable](#when-re-audit-is-unavailable)
to preflight a deciding gate. One that must run the starting audit
(`process/01-intake.md`) or a same-scope refresh reads the whole file: Run the starting audit,
[Before a run](#before-a-run) and [After a run](#after-a-run) hold the command, output-directory,
project-selection and artifact-coverage rules. Per-phase after-audits belong to execution.

Unless it runs or refreshes an audit, a planning session stops reading here.

## Isolation rules

Use this playbook for starting audits, after audits and retained previews. Every audit of the
target writes to a fresh directory under the ignored `.zazzles/ephemeral/`. Dependency Audit
skips `.zazzles/ephemeral/` and its own output directory during project discovery, so the raw
lockfile copies it writes there are not reported as projects. Other folders get no such skip:
a manifest or lockfile copy left elsewhere in the target can be discovered as another project.

Read [Before a run](#before-a-run) to select a clean input and a fresh output directory.
Use [After a run](#after-a-run) to qualify the results and distinguish lockfile coverage
from packaged artifacts.

## Capture comparable audits

Before the starting audit, save a declaration under .zazzles/ephemeral/<run-id>/comparison-context.json.
Use schema `zazzles.audit.comparison-context/v1`, kind `declaration`, the run ID as lineage,
the immutable starting commit as baseline_revision and all expected project_roots. Record the
resolver executable and its version or image digest, runtime/platform matrix, and the actual
evidence_origin class (public_registry, private_registry, saved_outputs or frozen_fixture with
its verified receipts). For npm and pnpm name the selected manager and Node; for Python name
the lock producer or pip and Python, and for Composer name Composer and the PHP platform.
Keep credentials out. Pass the same declaration via `--comparison-context` on every Audit
capture, including dry runs. An existing bundle without compatible capture cannot prove a clear.

## Run the starting audit

Use this when no verified starting audit exists, before the scope questions are sent:

1. Find the Zazzles `audit` command: the path the committer or target rules give, then
   `.zazzles/ephemeral/bin/audit`, then `audit` on the search path. Confirm it is Dependency Audit
   by checking that `audit run -h` lists `-target` and `-scope`; another program can share the name,
   so never confirm by name. Record the executable's absolute path, SHA-256, reported version and
   the tool versions it used. A later agent locates the tool by that digest; when it is unavailable,
   re-audit steps become a named prerequisite, never a silent substitution. The plan's phase `00`
   exports that path as `ZAZZLES_AUDIT` (`process/03-plan.md`), so a later phase types `"$ZAZZLES_AUDIT"` as written.
   When none is found, ask the committer for a findings file or the command's location.
2. Read `playbooks/audit-evidence.md`. Before the first audit, make sure the repository root
   `.gitignore` ignores `.zazzles/ephemeral/`. Add the line when it is missing and commit only
   that change on the local working branch. Create a local branch first when the checkout is on
   its default or integration branch. Choose the run ID first (see
   [Start the run](#start-the-run)) and a fresh output directory,
   `.zazzles/ephemeral/<run-id>/audit-start/`.
3. Record the target revision, a clean `git status`, and the SHA-256 of each manifest and
   lockfile. Write the capture declaration above. Substitute the literal run ID in the following path before executing and recording the command. Then run from the target root with `audit_output` set to that directory:

   `audit run --comparison-context .zazzles/ephemeral/<run-id>/comparison-context.json --target . --scope all --package-freshness --remediation-facts --no-input --out "$audit_output"`

   The NVD key is read from the environment (`NVD_API_KEY`); check it with `test -n "$NVD_API_KEY"`,
   never print it, and copy the operator's wrapper exactly when the request supplied one.
   Omit `--remediation-facts` only when `audit run -h` does not list it, and record that the
   companion has no `recommendations`. Keep private registry selection in the target
   configuration. Add `--ecosystems` or `--sources` when the committer or target rules say so.
4. Save the exact command line, tool location and exit result as
   `.zazzles/ephemeral/<run-id>/command.txt`, and copy the command into the
   plan's **Run** section when the run starts. Use Candidate re-audit in `guides/gate-evidence.md` to bind an after-audit to the checkout being verified.
5. Verify project selection, preserve evidence according to the playbook and confirm the audit
   left the working tree unchanged. Use its findings file as the input. For an audit-only request, give the committer the validated
   report and stop before planning.

## Before a run

1. Make sure `.zazzles/ephemeral/` is ignored from the repository root. Before the first audit,
   add a `.zazzles/ephemeral/` line to the root `.gitignore` when no line ignores it, commit only
   that change on the local working branch, and audit that clean commit. The root rule keeps the
   folder ignored even where the installed `.zazzles/ephemeral/.gitignore` is missing.
2. Pin the input revision, exact manifest and lockfile digests, expected project and workspace
   selection, and original tool, scope and options. For an existing report reuse its verified
   facts and companion under `process/01-intake.md`.
3. Resolve a fresh output directory under `.zazzles/ephemeral/`: the starting audit uses
   `.zazzles/ephemeral/<run-id>/audit-start/` with its command in `command.txt` beside it, a
   same-scope rerun `audit-start-rerun/` beside that, evidence supplied at another path or file name
   is accepted as is (record the actual path; never move or rename it), and an item's after audit
   uses the attempt-specific path from Gate evidence identity in `guides/gate-evidence.md`.
   Never reuse a directory. Before
   auditing the root, locate any saved manifest or lockfile copies outside `.zazzles/ephemeral/`
   and move only the run's own evidence or archive it. Keep the intended app manifests and
   lockfiles in place.
4. Keep expanded previews and disposable project copies outside the audited target. A package
   manager run inside the target can attach a copy to the target's own workspace, and such
   copies are not audit output.
5. Record the exact invocation and tool version. Repeat the recorded command and change only
   the destination when re-auditing the same target and scope. Write command and redirected
   console logs beside the fresh destination. Record the package-manager exit and require
   audited workspace status before interpreting zero results.

## When re-audit is unavailable

Before drafting detailed phase commands, check that each deciding audit can run with the pinned
tool, lockfile format, workspace scope, advisory source and the run's data-sharing permissions.
Enrichment offline mode alone leaves the package manager free to query a remote advisory service.
Verify the native tool's actual source and network behavior before using it for a local-only run.
Try a supported local comparison with a qualified pinned source under the run's existing authority.

If the gate still cannot run, keep the reason and exact missing proof with the affected item.
Continue permitted trials in a disposable copy and keep independent work moving. A local comparison
against saved advisory ranges can support candidate selection when it reproduces the baseline and
identifies both lockfiles, workspaces, scopes and matched ranges. Record that delta separately from
verified clears. New advisory discovery needs its own evidence. For unversioned or bundled
copies, qualify the installed artifact under Packaging inputs and artifact identity in
`guides/gate-evidence.md`. Carry missing coverage forward and hold promotion until the
deciding gate is satisfied.
Reuse the held item's receipts during review and closeout. Retry the unavailable gate when its
tool, source, coverage or authorization changes.

## After a run

1. Check that the reported projects, workspaces, and source lockfile digests match the intended
   comparison. Record status and coverage. A project reported under `.zazzles/ephemeral/` means
   the audit build does not skip that folder: preserve the result, archive the earlier raw
   output, and retry with the same audit options. Handle any other unexpected project the same
   way, isolating the discovered artifacts.
2. Preserve the original output tree, including relative links, in an archive with the raw
   member digests checked against the archive. Retain readable findings, their digest-linked
   companion, summaries, command and exit record in the ignored run directory. Keep the raw
   output in its `.zazzles/ephemeral/` directory and never copy raw project folders into
   `.zazzles/runs/`, which discovery does not skip.
3. Record the archive location and digest and the explicit project-selection check in the
   item's log. Include only the reviewed summary and reproducible evidence in a public draft.
4. Record native lock-graph results and artifact coverage independently. Zero findings apply
   only to audited scopes. When trusted evidence identifies a bundled or vendored copy,
   verify its shipped version or patch status with artifact evidence. A source pin, option to
   inspect artifacts, or empty receipt list cannot establish clearance. Record an unresolved
   copy with its parent, exact artifact evidence, and next action if patch status is unknown.
5. For an approved audit snapshot update, first save and validate the native reports in both
   scopes. Generate the snapshot, compare it canonically with the validated production report,
   and rerun the snapshot comparator at the final revision. A generator can make its own new
   registry request. Parseable error output is insufficient evidence. Follow the target's
   rules for committing the snapshot with the lockfile or source change that justifies it.
