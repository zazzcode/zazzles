# 09 Installation and recovery

## Capability and scope

Requires 08.

## Implementation contract

Install one complete bundle. Emit a versioned ownership manifest with an exact executable allowlist. Preserve modified managed files and run records.

Install the same self-contained agent guides in the primary skill and the target root
under `.zazzles/docs/remediation/`. The setup guide must route to the local entry,
including when the Zazzles checkout is absent. Repeating the generated update command
refreshes the same bundle. Verify identical card content, dry run, managed rollback
and retention of local notes. Public architecture and user flows live under
`docs/agent/`. Development contracts remain under `.zazz/`.

Build the matching Agent and Audit commands from the trusted checkout during
installation. Install private host executables and a hash-checking launcher under
`.zazzles/bin/`. Keep binaries out of version control. Stage, verify and remove
them under the same ownership and conflict rules as managed guides. Prove operation
without a Zazzles checkout in the target, refusal of a substituted executable,
and the external runtime boundary for native writes. Keep actor credentials,
application runtimes and live service permissions under operator control.

## Acceptance

Disposable shell runs cover dry-run, unattended repeats, collision, fresh installation and recovery with local modifications retained.

First publication must never overwrite a late collision. Stop after publication
and verify the next write can reconcile without relaxing foreign hardlink checks.

## Isolate installer tests

Keep automatic root detection inside each temporary target, even when the
temporary directory is inside another Git checkout. Preserve explicit path,
real repository and linked worktree marker tests. Leave production root
detection unchanged. Run `TestInstallerFixtureInsideRepository` and the
installer suite with a temporary enclosing Git marker. Check that the
enclosing directory receives no guides, commands or installation state.

## Portable setup instructions

Keep local source and target paths out of both generated guide variants.
For the same inputs and setup mode, require identical guide bytes across
install directories. Run the documented refresh command from the target
directory with a trusted installer path supplied by the operator. Exercise
spaces and quotes in that path, refuse an unset path and preserve the
separate guide option. Check preview, upgrade, verification and rollback
with existing ownership rules. Keep project files and caller evidence intact.
Run `go test ./agent/install -count=1` for `TestPortableSetupGuide` and
the lifecycle checks, including `TestUpdateAndRollback`.

## Implementation and review change log

The installed guide test selected its enclosing repository when the
temporary directory was inside that checkout. Mark disposable test roots
before invoking the installer, including failure and recovery paths.

December 14, 2026. Setup review found machine paths in the generated
refresh command. The portable setup checks above cover both guide names
and the operator-supplied path so equivalent installs can share the guide.
