# Unattended dependency loop

1. Read the repository rules and grant. Identify the exact Git base, expected projects,
   lockfiles, workspaces, deployment environments and available independent reviewers.
   Capture Audit at that clean revision in isolation. Require both native detector passes.
   For npm and pnpm, use the [control interface](control.md) to run inventory and inspect.
   A missing project, unsupported source or failed detector is an open coverage gap.
2. Check every association against the grant. Prioritize production exposure, severity,
   prerequisites unlocked and shared fixes. Explain exceptions. Choose a
   [strategy](strategy.md) and reserve disjoint work for independent workers.
3. Have an authorized worker prepare the smallest isolated trial commit on the pinned
   base. Collect exact resolver, runtime, source and test evidence. Never run untrusted
   lifecycle scripts in a privileged workspace. If callers change, open
   [migration work](migration.md). Keep the original IDs.
4. Implement and test authorized branch proposals without waiting for owner
   approval unless stricter instructions apply. Preserve signed gates. Keep all PRs
   in draft through fixes and passing independent agent review of the final
   head. Only the owner marks a PR ready when satisfied.
   Obtain independent review of the exact group, changes and assertions. Request human
   approval when required. Dispatch only through the controller. Have the verifier
   observe the result and run fresh checks. Recheck every affected copy and advisory.
5. Run `outcome REPO BEFORE.json AFTER.json` on both inventory requests. Check
   changed lock versions, distinct affected instances, all original associations,
   new findings and source holds. A control or a missing advisory cannot prove
   replacement. A zero registry result remains an observation.
6. Repeat on the exact integrated commit. Report the original total, verified IDs,
   regressions, residuals, unknowns and pending decisions. A partial result cannot
   establish closure. Follow [recovery](recovery.md) for interrupted or blocked work.

A Composer lock needs platform, plugin and advisory matcher proof. A Python environment
needs exact resolved groups and immutable origins. Keep these projects held for
separate [ecosystem qualification](ecosystems.md). A lockfile result alone cannot certify an image or runtime.

## Investigate a pnpm inventory hold

Check the pinned manager, committed workspace patterns and importer keys
against every project manifest. A leading YAML document marker is valid.
If inventory reports multiple lock documents, preserve the complete lock.
A manager can write a separate bootstrap document before the application
graph. Inspect both for diagnosis. Never strip one to get a passing digest.
Keep automatic comparison and signed verification on hold until the format
is supported. Report any completed detector passes and independent installed
checks separately.
