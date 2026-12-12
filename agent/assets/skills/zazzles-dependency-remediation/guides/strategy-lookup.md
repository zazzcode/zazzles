# Match a strategy to the pattern

Use the affected dependency path or the observed failure to choose the next action. Open only the
matching playbook or section.

| Finding or failure pattern | Next action and evidence |
| --- | --- |
| Eligible patch or minor upgrade | `playbooks/tier-1-minor-bump.md` |
| Major or breaking change with compatible app behavior and existing runtime | `playbooks/compatible-major-upgrade.md` |
| Pinned, bundled, nested or shared-parent copy a plain refresh cannot clear | `playbooks/parent-upgrade.md` |
| No suitable maintained upgrade, or the committer rejects the upgrade | `playbooks/no-upgrade-replacement.md` |
| Audit runtime baseline moves to a supported runtime line | `playbooks/runtime-upgrade.md` |
| No qualified automated route for the ecosystem, topology or action | Use the manual phase path under Route holds in `guides/native-candidates.md`. Keep the same Audit scope and behavior gates. |
| Tool version differs by working directory, offline cache misses, or an unchanged check hits a sandbox restriction | Use `playbooks/regression-baseline.md`. Check the pinned tool, resolved cache and required local capability from the exact target directory. Re-run the same baseline command using an authorized cache or capability and record both results. |
| Resolver adds a release-age exemption or changes install policy during a preview | Discard the preview. From the unchanged parent, try a supported, policy-compliant release using the ecosystem guide. Verify policy files and the resolved lock before running long checks. |
| Major upgrade leaves unsupported peer dependencies | Use `playbooks/compatible-major-upgrade.md`. Preview a supported version combination or a compatible replacement. Hold the route while the peer conflict remains. |
| Teaching-scenario integrity check fails after a dependency change | Use `playbooks/teaching-scenario-retirement.md`. Preview the scoped retirement, update generated evidence and retain the ordinary behavior assertions. |
| Required audit would transmit a private inventory, its offline profile excludes the lockfile, or artifact versions are unproven | Preflight the deciding evidence using When re-audit is unavailable in `playbooks/audit-evidence.md`. Retain eligible preview evidence, name the missing proof, and continue independent routes. |
