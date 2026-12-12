# 09 Opt-in install and rollback

## Capability and scope

Requires 08. This unit is an independently verifiable milestone in the assigned redesign
worktree. Its implementation scope covers `agent/install and agent/install tests`. Approval to change the framework
does not grant authority over applications or remote delivery.

## Implementation contract

Keep the default v1 format and POSIX installer. Preview runtime ownership requires
v2 with its own exact executable allowlist. Read both versions. Use this installer
without the preview flag to return to v1 before using an older installer. Stage opt-in assets as one owned set. Reuse detection on precise mappings. Make upgrade and rollback preserve modified managed files and prior run records.

Use the [architecture](architecture.md) for shared evidence and authority boundaries
and the [migration inventory](migration.md) for compatibility obligations. Apply the
linked [acceptance cases](acceptance.md) that name this unit. A hold carries owner,
evidence, failed alternatives, recovery action and a retry trigger.

Install the same self-contained agent guides in the primary skill and the target root
under `.zazzles/docs/remediation/`. The setup guide must route to the local entry,
including when the Zazzles checkout is absent. Repeating the generated update command
keeps the preview selected. Verify identical card content, dry run, managed rollback
and retention of local notes. Public architecture and user flows live under
`docs/agent/`. Development contracts remain under `.zazz/`.

Build the matching Agent and Audit commands from the trusted checkout during opt-in
installation. Install private host executables and a hash-checking launcher under
`.zazzles/bin/`. Keep binaries out of version control. Stage, verify and remove
them under the same ownership and conflict rules as managed guides. Prove operation
without a Zazzles checkout in the target, refusal of a substituted executable,
and the external runtime boundary for native writes. Keep actor credentials,
application runtimes and live service permissions under operator control.

## Acceptance and implementation order

1. Add the failing `InstallRebuildRoundTrip` synthetic case for the negative control described below.
2. Implement the narrow behavior, then add the positive control and assert that denied
   actions leave dependent effects absent.
3. Run the owning Go package tests, the affected suite and applicable documentation
   checks. Record command, source revision, result, scoped gaps and review in the run log.

Disposable shell runs cover dry-run, unattended repeats, collision, ordinary v1 install and recovery to v1 with local modifications retained.

The unit is complete when those cases pass, existing consumers retain their scoped
behavior, and an independent review verifies the exact candidate. Preserve the previous
entry points while the [cutover](12-cutover.md) prerequisites are pending.

## Change log

- 2026-12-12. Version preview ownership and test private modes and rollback to v1.

- 2026-12-12. Install agent documentation locally and route target setup to it.

- 2026-12-12. Defined implementation scope, ordering and verification for the redesign.
