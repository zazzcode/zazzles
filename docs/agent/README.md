# Remediation Skills user documentation

[Zazzles documentation](../README.md) · [Remediation Skills module](../../agent/README.md) ·
[Remediation philosophy](../philosophy.md)

[Install the skills](installing.md) into your repository, then follow its generated
`.zazzles/SETUP.md`. The npm and pnpm planning skills and the remediation specification
template are available. Work-item execution follows in the next increment.

## What planning gives you

Point your coding agent at a [Dependency Audit](../audit/README.md) `findings.json` and ask it to
plan dependency remediation using the `zazzles-dependency-remediation` skill. It checks the audit
against the current lockfiles and tracks every vulnerable library and workspace member in audited
npm and pnpm projects. C1 lists audited projects that use other ecosystems separately so their
findings stay visible outside this plan.

- **Units** group records cleared by one package change in one project and workspace. The usage
  inventory names imports, called APIs, framework behavior and build-only use. It guides the tier
  and test-readiness grade while preserving every recorded library.
- **Tiers** describe the expected size and compatibility risk. Tier 1 is a low-risk patch or minor.
  Tier 2 covers major changes without expected application edits. Tier 3 calls for edits or has
  unresolved compatibility evidence. A dependency without a maintained fixing version gets a
  replacement plan.
- **Work items** show upgrade batches, prerequisites for safety tests and the replacement sequence.
  The companion spec-builder skill provides the remediation specification template.

At **C1**, choose scope and settle any stale findings, unresolved targets and deferrals. At **C2**,
the skill recommends addressing critical, high, moderate and low findings in that order. A test or
replacement design goes first when it unblocks a higher-priority fix. You can choose ready Tier 1
upgrades first for quick wins.

C2 shows what would share a PR and what would stand alone. Tier 1 can batch up to ten eligible units
per project and ecosystem. Tier 2 stands alone by default, with eligible severity grouping on
request. Tier 3 upgrades and replacement refactors each get their own planned PR.

The skill asks for explicit plan approval, including when grouping is preset. If nobody can answer,
it records the pending questions and recommended answers in `.zazzles/runs/<run-id>/plan.md` and
stops.
