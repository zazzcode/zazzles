# Choose a dependency upgrade

[Check the runtime first](runtimes.md). Preserve the original baseline.
If the runtime is end of life, use the Audit target by default and the fallback
only for a recorded reason. Verify the selected line before comparing package
strategies that depend on it. Trial `independent`
actions on the original base. Capture any required compatibility changes
with that transition and use the same new base for both trials of
dependent strategies.

Read the [recommendation evidence](recommendations.md) for the pinned planning
base. Compare Audit recommendations with native and targeted trials. Trace
the exact actions, runtime constraints, selectors and affected copies into each
trial. Explain divergence and record which actions you adopt, reject or defer
with the supporting resolver, lockfile and audit evidence.

[Measure a native fix](#measure-a-native-fix-first) when supported. Try patch,
minor and major versions that need no caller edits. Consider a
lock refresh within declared ranges. Use `relations` to identify the controlling
manifest, parent, shared children and full recommended action set. Prefer a parent
that clears several children when the paths and trial support it. Audit writes a
recommendation per declaring manifest, each listing the edits it needs. A parent's
`shared_manifests` names the other manifests whose declaration of the package the
recommendation also edits; edit them together in one unit. An aliased declaration,
under another name, drops the projection. Reachable copies
may exceed the recommendation's projected coverage. Never add parent totals or
infer clearance from projection. Let `compare` partition and reconcile.

Prefer the first independently testable layer of compatible updates. Check
parent ranges, peers and the actual installed tree. An override can conceal
an incompatible parent pin. Audit's override set applies without an owner
decision ([plan rows](dependencies.md#apply-a-plan-row)), but its trial must
exercise the callers of each dependent whose range it replaces and confirm
clearance by recapture. A passing suite proves nothing about a copy it never
loads: show which check loads the moved copy, or load it from the dependent's
directory and call it as the dependent does, on the old and the new version.
When neither is possible, say in the PR body that only resolution was
verified. Rebuild native dependencies and exercise their callers before
accepting a change across a supported version boundary.
Use [branch management](stack.md) to separate migrations from compatible work.

For remaining blockers, consider a [caller migration](migration.md). Check the actual
runtime and platform. Changing an engines declaration cannot establish compatibility.
Test removal of obsolete overrides separately before retaining a refresh.
Establish a [CI control](ci.md) on the parent and watch every corrected draft.

If the component appears abandoned or no viable release clears the finding,
compare [library substitution and removal](substitution.md) on the same base.

When migration effort and risk are comparable, preserve trials for the minimum
clearing and latest supported stable releases on the same base. Compare caller
edits, runtime, tests, risk and release policy. Offer both choices to the owner.
For mutually exclusive solutions, compare the pros and cons in separate
draft PRs from the same parent when publication is authorized. Recommend one
option and explain the tradeoff. Leave both in draft through fixes and
independent re-review. Only the owner marks a choice ready once satisfied
and review passes. Preserve signed approval rules for the selected trial.

## Check the test runner before comparing upgrades

Introduce an intentionally wrong ordinary assertion in an isolated control
and check the outer command's exit status. Some task runners keep going and
exit successfully after a failed assertion. Restore normal failure propagation
and repeat the control before trusting a green run. For a renderer migration,
test existing escaping at the route and template boundaries, including
development-only content. For a watcher, verify both a selected change and
an ignored file with the actual installed tool.

## Select the ecosystem

- **Python**. Match the [lock producer and marker environment](ecosystems.md#python).
  Compare a native proposal with a scoped re-lock and clean installs.
- **PHP**. Use [Composer](ecosystems.md#php-and-composer) constraints and
  both locked scopes. Check platform requirements on the real runtime.
- **Symfony**. Apply the [Flex and application checks](ecosystems.md#symfony)
  alongside Composer. Keep recipe and caller changes reviewable.

Python and PHP trials remain supervised and held for qualification. The
following verified inventory comparison applies to npm and pnpm.

## Measure a native fix first

In a disposable checkout of the same pinned base, use the project's trusted
manager and inspect its installed help. Isolate credentials, configuration,
hooks and caches. Require permission for network access and dependency changes.
Preserve the unchanged baseline. Keep the native trial separate from the
targeted trial so both comparisons start from the same versions.

- For npm, preview `npm audit fix --dry-run --package-lock-only --ignore-scripts --json`.
  The preview can report the original count. In the isolated trial repeat
  without `--dry-run` to materialize the proposed lock. Check each independent root.
- For pnpm versions supporting update mode, try `pnpm audit --fix=update`
  only in the isolated trial with scripts and workspace hooks disabled. Inspect
  manifests too. The default fix may add overrides. Hold unsupported commands.
- Avoid force and the overrides a native fix adds by itself; Audit's override
  set is the planned route. Preserve exit status, output, changed
  paths and a reviewed diff. Distinguish residual advisories from a failed run.
  Native totals use different units from Audit. Never treat them as clearance.

Check the installed graph after a clean install. For npm, run
`npm ls --all --json` after `npm ci`. Repeat in a separate production install
with `--omit=dev` on both commands. Investigate invalid edges, unmet peers
and overrides outside parent ranges even if installation succeeded.
Trace affected copies to every root. Test the affected callers and compare
the resolved versions with the lock. Retain disagreements between sources
until the versions, ranges and scope explain the difference.

Record each trial commit and re-audit both scopes. Run
[`trials REPO PLAN.json`](control.md#compare-trials) on the saved inventory
requests. Check which original associations only one trial cleared.
Compare remaining production
and development exposure, introduced findings, caller changes and test results.
Combine compatible improvements in a fresh trial and verify the combined result.
