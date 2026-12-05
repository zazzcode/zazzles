# NodeGoat remediation pilot follow-up

The first release priority is to catch an upgrade that clears an advisory but cannot run
against the application's database. The next is to make a claimed fix reproducible.
These are proposed Zazzles changes from the 2026-12-05 pilot.

## P0 — Detect the service and qualify the driver

1. **Report MongoDB Server lifecycle in Dependency Audit.** Start with MongoDB declarations
   in Compose, GitHub Actions services, Travis and package-script Docker commands. Preserve
   the file, environment, image reference, resolved release when known, lifecycle source
   and date checked. Use a distinct service maintenance result in JSON and rendered reports.
   The regression fixture should flag CI's `mongo:4.0` (EOL 2022-04-30) and Compose's
   `mongo:4.4` (EOL 2024-02-29), show both CI declarations, and label the helper's
   `mongo:latest` as unresolved. Include a supported pin as a control. With older reports
   or unreadable declarations, the planner should expose the coverage gap and inspect the
   repository before recommending a driver change. This fallback can ship on the current
   agent layer while the audit change goes through its own lane. [MongoDB Server lifecycle](https://www.mongodb.com/legal/support-policy/lifecycles).
2. **Qualify the proposed driver across Node, server and application APIs at C2.** The audit
   already proposed `mongodb@7.10.0` for rank 1 (BSON 1.0.9) and rank 94 (driver 2.2.36).
   Driver 7.6 dropped Server 4.2 and earlier. Driver 5 removed callbacks and collection
   helpers used by NodeGoat's DAOs and seed script. The pass condition is a plan that keeps
   both findings visible, identifies the incompatible CI pair, distinguishes wire compatibility
   from server lifecycle, and marks a direct bump blocked. To unblock, identify a documented
   bridge for each intermediate Node/driver/server combination. Where needed, qualify a
   runtime separately on the original lock, then test the bridge, application API migration
   and server transition on disposable data. Each intermediate must seed successfully, log
   in, save and independently read a record. Leave the order open until those pairs are
   supported. Put test prerequisites in agent 04 and application refactoring in agent 05.
   [Driver upgrade guide](https://www.mongodb.com/docs/drivers/node/current/reference/upgrade/).

## P1 — Make the next pilot verifiable

| Order | Owner and change | Acceptance evidence |
| --- | --- | --- |
| 3 | **Agent 03, functional baseline.** Finish the existing testing-guide and installer-template edits. Capture lock, runtime, package manager, fixture, working directory, service image and seed assertions. Reopen blocked checks when Docker becomes available. | Replay a missing Docker CLI on PATH, a blocked development install and an empty Grunt suite. Record exact failures and exercised paths. Verify a declared runtime against the unchanged lock, CI runner and normal Docker build context. The NodeGoat reference is 21 named browser cases per Node version and seven database checks per Node/service pair. Freeze the harness, serialize resource-contended runs and retain child and wrapper exits. |
| 4 | **Agent 03, verification and reporting.** Compare the same production and development scope, project, lock and source coverage after each batch. Record original, revised and independently reviewed revisions and hashes. | A fixture with null aliases, a missing fix target and duplicate versions reports every original row. The pilot went from 138 to 126 vulnerable package/version rows, 231 to 222 distinct native ID sets and 361 to 346 occurrences, with zero newly affected versions. Show native and enriched severity separately. Show the fixed root and still-affected nested copy in the PR. |
| 5 | **Agent 03, npm recovery at C4.** Preview each resolution, compare both lock maps and save its input before editing. Verify filtered development fixtures by path, version, URL and integrity. | Reproduce the 47 unrelated removals, restore the trial, then test a package-scoped alternative. Accept a date cutoff or nesting only for the reviewed command and delta. Verify same-artifact metadata changes against both digests. A normal locked install, parent behavior, unchanged assertions and same-scope re-audit must pass for surviving units. Exercise a missing cached tarball and an incorrect fixture working directory. |
| 6 | **Agent workflow, checkpoint authority.** Propose an explicit run-scoped delegation option alongside interactive checkpoints. Preserve the first C2 draft, reviewed C3 scope, C4 attempts and decision maker. | Replay both interactive and delegated runs. The delegated fixture proceeds through routine C1–C4 decisions, attributes choices to the agent, and stops for work beyond the grant. C5/C6 set to no produce local branches, review and draft bodies with zero remote writes. Align setup, handoff and installed guides with the accepted contract. |

## P1 — Choose PR topology at planning time

7. **Agent 03 PR builder, consumed by agent 04/05.** Default to independently reviewable
   PRs against the target project's integration branch. At C2 ask whether the child can
   build, pass its checks and satisfy its spec on that branch today. If it can, use an
   independent PR. The runtime prerequisite and the mixin-deep patch both passed on their
   common base despite editing the same lockfile.

   Use the optional `gh-stack` capability when a named, unmerged parent supplies something
   the child needs, such as migration tests or a qualified driver bridge. Record the reason,
   integration branch, parent branch and commit, and per-layer checks in the plan and PR body.
   Reuse the target's existing stack and base conventions. With missing extension metadata,
   check Git ancestry and use explicit parent bases. When a lower layer changes, review the
   new parent-to-child diff and rerun affected functional checks and audits. After the parent
   merges, verify the child's integration base. Apply C5/C6 to each publication or update,
   including submit or sync operations that can push.

   **Acceptance:** run fixtures for two independent lockfile fixes, a genuinely dependent
   test-and-migration pair, and an existing branch chain without extension registration.
   Verify parent bases, local-only behavior, and revalidation after a parent change.
   Reuse the repository's [stack skill](../../.agents/skills/gh-stack/SKILL.md) and
   [stack guide](../docs/using-gh-stack.md) as references for a portable PR-builder adapter.

## P2 — Make installation traceable

8. **Installer follow-up, owned by agent 02.** Show the resolved destination on dry run,
   carry the revision of an archived source into the verified manifest, and trim generated
   whitespace. Exercise an empty detection result and a pinned Git archive. Dry run should
   make zero writes, installation and verification should agree on five skills and all 36
   files for the pilot version, and generated README and SETUP text should pass whitespace
   checks. Review the existing testing introduction with the P1 baseline work.

## Delivery and evidence

Keep this plan on the active `agent-03-tier-1` branch in the `remediation-agent-sca-mvp`
worktree. The [series delivery map](../specifications/agent/README.md#delivery) defines
`stage → remediation-agent-sca-mvp → agent-02-install → agent-03-tier-1`, followed by
the planned Tier 2, Tier 3 and closure layers. Attach implementation to its owning layer.
For a lower-layer change, check its current tip before carrying it upward. At planning
time the install tip was an ancestor of Tier 1, the foundation tip had one later commit
outside the install history, and the extension reported no registration for Tier 1.
The audit-side service inventory belongs with Dependency Audit. Its evidence can be
consumed independently through the report or the P0 fallback.

Use agent 06 closure to replay the accepted items in a fresh target installation. Score
the first saved plan before giving hints about MongoDB or PR topology. Record the
first missed check, recovery and remaining gap for each item.

Pilot evidence stays in the local NodeGoat-fixed checkout at app baseline `c5cb68a`,
pilot head `9a2b127`, skills `0.1.0-dev` from `5c65b60f`. The source observations are
in `.zazzles/ephemeral/zazzles-pilot-discrepancies.md` and `.zazzles/ephemeral/pilot-report.md`.
For individual decisions use run `2026-12-05-1`, especially WR (runtime and Docker),
W100/W200 (rollbacks) and W300 (recovery, audit comparison and independent review).
