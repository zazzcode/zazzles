# Keep audit inputs and output isolated

## Planning card

Applies when a session starts, reruns, compares or retains an audit. Planning reaches it from
`process/01-intake.md`, so a planning session that starts or reuses the starting audit reads the
whole playbook: [Before a run](#before-a-run) and [After a run](#after-a-run) hold the
output-directory, project-selection and artifact-coverage rules the starting audit needs. The
later per-item after-audits belong to implement and verify.

Unless it starts, reruns or compares an audit, a planning session stops reading here; the rest is
for those audit steps and for specify and implement.

Use this playbook for starting audits, after audits and retained previews. Every audit of the
target writes to a fresh directory under the ignored `.zazzles/ephemeral/`. Dependency Audit
skips `.zazzles/ephemeral/` and its own output directory during project discovery, so the raw
lockfile copies it writes there are not reported as projects. Other folders get no such skip:
a manifest or lockfile copy left elsewhere in the target can be discovered as another project.

Read [Before a run](#before-a-run) to select a clean input and a fresh output directory.
Use [After a run](#after-a-run) to qualify the results and distinguish lockfile coverage
from packaged artifacts.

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
   `.zazzles/ephemeral/<run-id>/<item-id>/audit-after/`. Never reuse a directory. Before
   auditing the root, locate any saved manifest or lockfile copies outside `.zazzles/ephemeral/`
   and move only the run's own evidence or archive it. Keep the intended app manifests and
   lockfiles in place.
4. Keep expanded previews and disposable project copies outside the audited target. A package
   manager run inside the target can attach a copy to the target's own workspace, and such
   copies are not audit output.
5. Record the exact invocation and tool version. Repeat the recorded command and change only
   the destination when re-auditing the same target and scope. Write command and redirected
   console logs beside the destination so it starts empty. A fresh output directory avoids
   mixing evidence from different revisions. Offline enrichment does not establish that the
   package manager can complete its native advisory query offline. Record the package-manager
   exit and require audited workspace status before interpreting zero results.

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
