# Keep audit inputs and output isolated

Use this playbook for starting audits, after audits and retained previews. An ignored directory
can still be found by project discovery. An audit writer can produce nested manifest or lockfile
copies after its own project discovery has finished.

## Before a run

1. Pin the input revision, exact manifest and lockfile digests, expected project and workspace
   selection, and original tool, scope and options. For an existing report reuse its verified
   facts and companion under `process/01-intake.md`.
2. Resolve a fresh output directory outside the audited target. Keep expanded previews, build
   snapshots and prior raw audit directories there too. Before auditing the root, locate any
   saved input copies inside the target and move only the run's own evidence or archive it.
   Keep the intended app manifests and lockfiles in place.
3. Record the exact invocation and tool version. Repeat the recorded command and change only
   the destination when re-auditing the same target and scope.

## After a run

1. Check that the reported projects, workspaces, and source lockfile digests match the intended
   comparison. Record status and coverage. If unexpected projects were found, preserve the
   result, isolate the discovered artifacts and retry with the same audit options.
2. Preserve the original output tree, including relative links, in an archive with the raw
   member digests checked against the archive. Retain readable findings, their digest-linked
   companion, summaries, command and exit record in the ignored run directory. Keep expanded
   raw projects outside the audited target.
3. Record the archive location and digest and the explicit project-selection check in the
   item's log. Include only the reviewed summary and reproducible evidence in a public draft.
