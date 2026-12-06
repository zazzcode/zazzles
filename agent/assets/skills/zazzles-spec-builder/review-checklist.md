# Specification review checklist

- Compare every planned unit and affected workspace member with the findings. Verify all advisory
  IDs and aliases, installed versions, project paths and selected scope. For declared upgrade
  targets, check that the version is the lowest eligible stable published release outside all
  affected ranges, or cite the accepted exception. A package manager's suggested latest fix does not establish the lowest fix.
- Link usage sites and readiness to source file and line. When tests are planned, check the named
  application boundary, planned behavior and test bound. Check prerequisite test work and the tier
  or work-item playbook's entry criteria.
- Map each acceptance criterion to a specific check, expected result and evidence location. Check
  that commands were verified in this project, cover its intended workspace and scope, and use the
  repository's install policies. Keep baseline and after results explicit.
- Check that allowed files and changes follow the approved dependency, test or design scope.
  Require observable halt conditions for failures, scope changes and escalations.
- Check that the implementer prompt names the current specification, exact skill files, checkout and
  base, results, first check, allowed files and stop conditions. Require role separation and an
  explicit C3 decision. Confirm the specification keeps a place for accepted changes and evidence.
- For a parent-led item, check the lockfile for every installed copy of each vulnerable package
  and compare with the specification's path table. Check that the candidate ledger shows the
  releases between the installed and selected versions, that a pin or range is cited from the
  published manifest and a bundle from the published artifact's contents, and that residual
  paths name their owners. A target justified only as the latest release or as the package
  manager's suggestion is unproven.
- For a runtime, driver or service client change, compare the target with the runtime and
  service versions the repository declares in every environment. Reject a direct change that the
  target's publisher documents as dropping a declared version or removing an API the application
  calls. Accept a bridge only when every intermediate combination in the matrix names its
  evidence and its check on disposable data.
- Check that the specification cites the run's baseline record and lockfile digest, names the
  parent-level operation to repeat when applicable, permits only predicted lockfile changes and
  states when to
  roll back. For a dependency change, check that the lockfile-only preview command is distinct
  from the locked install and that a changed base requires a new preview. For a shipped image,
  check that the specification names the image verification.
- For replacement design, confirm the no-upgrade evidence and options cover each use, with the
  expected behavior, ownership, rollback and residual paths. For refactoring, require the
  greenlit design, named behavior proof on the original dependency, expected removal or graph
  changes, and after checks. Treat gaps in these prerequisites as `blocking`.

- Check **Track and layer**: the base matches the track document, a stacked layer names its
  parent, the expected delta comes from a preview on that base and not from a chained lock, and
  commits are cited through placeholders. Check that **Incidental security effects** is filled or
  says `none`, and that no invariant or assertion exists only to keep an intentional vulnerability
  working unless the committer asked for preservation.
- For a track document, check the deliverable, base, item order and reasons, lock rule, gates,
  resource lanes, entry and exit, and that parallel items never touch each other's files.

A missing installed path, an unproven parent target, a drop-in change across an unsupported
runtime or service version and a missing baseline are `blocking`.
Missing advisory IDs, a higher fix without accepted justification, an expected delta taken from
the wrong base, and an acceptance criterion with no check are `blocking`. Use `should fix` for a concrete within-scope improvement and `note`
for a non-blocking observation. Cite the affected section and the source for each finding.
