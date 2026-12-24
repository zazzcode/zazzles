# Choose a dependency upgrade

[Check the runtime first](runtimes.md) and make the [tests work](tests.md) before
the first change. Preserve the original baseline. If the runtime is end of life,
use the Audit target by default and the fallback only for a recorded reason.
Verify the selected line before comparing package strategies that depend on it.
Trial `independent` actions on the original base, or on the last of the
[tests and removals drafts](stack.md#choose-review-units) when there is one.
Capture any required compatibility changes with that transition and use
the same new base for both trials of dependent strategies.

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
clearance by recapture. Rebuild native dependencies and exercise their
callers before accepting a change across a supported version boundary.
Use [branch management](stack.md) to separate migrations from compatible work.

For remaining blockers, consider a [caller migration](migration.md). Check the actual
runtime and platform. Changing an engines declaration cannot establish compatibility.
Test removal of obsolete overrides separately before retaining a refresh.
Establish a [CI control](ci.md) on the parent and watch every corrected draft.

If the component appears abandoned or no viable release clears the finding,
[replace the used part or the library](substitution.md#choose-the-replacement).

When a row crosses a major version, [choose the version](#choose-the-major-version-before-you-build-the-stack)
before you build the stack.
For mutually exclusive solutions, compare the pros and cons in separate
draft PRs from the same parent when publication is authorized. Recommend one
option and explain the tradeoff. Leave both in draft through fixes and
independent re-review. Only the owner marks a choice ready once satisfied
and review passes. Preserve signed approval rules for the selected trial.

Read what each critical or high advisory is about, and any security warning
that the new version prints. If the weakness is in how the application uses the
package, such as a short key or a disabled check, upgrading does not remove it.
Check the application's own setting. Sometimes the new version only adds a
warning or documentation, for example a note not to pass user input to a function. Then
check whether the application still does the unsafe thing. In both cases, if it
is still unsafe, do not call the advisory fixed. Report it as a
[required follow-up](behavior.md#required-follow-up).

## Read the support dates

A newer Audit shows until when a version line gets security fixes. Read "Support ends
within twelve months or is unknown" in `digest.md` first. The rest is in `projects[].support`
of `findings.json`: `as_of`, `stale`, and for each package `support` with `status`, `until`
and `source`, the versions in `proposed[]`, and `newest`. For npm, pnpm and Yarn,
`dependencies.jsonl` has `support.installed`, `support.target` and `alternatives[].support`.

- `unknown`, or no entry, never means supported. Then, and when the dates are `stale`, look
  at the publisher's policy.
- A date alone never changes the target. An end within twelve months is a reason to compare,
  as below.
- If the line of the target that you choose ends within twelve months, say so in the PR's
  [overview](behavior.md#start-with-the-overview), with the newest line.
- An older Audit has none of this. Then record the date from the publisher.

## Choose the major version before you build the stack

Do this when a row crosses a major version, or when its target's line loses
security support within twelve months. Do not stop at the row's target. Look
at the higher version too: the row's `alternatives`, and the newest release of
the newest supported line. Decide once for every place in the repository that
uses the package.

Record for each candidate:

- **Support:** when its security fixes end, with the source, as
  [the support dates](#read-the-support-dates) say. Write "unknown" if there is none.
- **Findings:** what it clears, what it leaves, and which overrides it still needs.
  Include its [publisher's advisories](publisher-advisories.md).
- **Impact:** the breaking changes of every major version crossed, matched
  against the callers in this repository; runtime and peer changes; other
  packages that must move. Use the list from
  [compare the old and the new version](behavior.md#compare-the-old-and-the-new-version).

Then try the higher version in a separate checkout: change the version,
install, build and run the tests. Stop when it is clear that it needs more
rework, and record what you found.

- **Similar rework:** take the higher version.
- **More rework:** take the lower one, while it still gets security fixes.
  Record its end date and the rework found in the PR's
  [overview](behavior.md#start-with-the-overview).
- **More rework, and the support date is unknown:** take the lower one too.
  Say in the overview that its support is unknown, and record the rework found
  there.
- **Support of the lower one has ended:** do not settle on it. List the
  finding as not fixed, with the size of the move to the higher one.

## Check the test runner before comparing upgrades

Introduce an intentionally wrong ordinary assertion in an isolated control
and check the outer command's exit status. Some task runners keep going and
exit successfully after a failed assertion. Restore normal failure propagation
and repeat the control before trusting a green run. For a renderer migration,
test existing escaping at the route and template boundaries, including
development-only content. For a watcher, verify both a selected change and
an ignored file with the actual installed tool.

## Select the ecosystem

- **Python**. Match the [lock producer and marker environment](ecosystems/python.md).
  Compare a native proposal with a scoped re-lock and clean installs.
- **PHP**. Use [Composer](ecosystems/composer.md) constraints and
  both locked scopes. Check platform requirements on the real runtime.
- **Symfony**. Apply the [Flex and application checks](ecosystems/symfony.md)
  alongside Composer. Keep recipe and caller changes reviewable.

Python and PHP work is done as usual, but its result
[cannot be signed](ecosystems/supervised-trials.md). The following verified
inventory comparison applies to npm and pnpm.

## Measure a native fix first

In a disposable checkout of the same pinned base, use the project's trusted
manager and inspect its installed help. Isolate credentials, configuration,
hooks and caches. Require permission for network access and dependency changes.
Preserve the unchanged baseline. Keep the native trial separate from the
targeted trial so both comparisons start from the same versions.

- Use the native fix in the [manager's card](ecosystems/index.md). Where the
  card gives none, skip this trial and record that.
- Avoid force and the overrides that a native fix adds by itself. Use Audit's
  override set only for what is left after
  [upgrading or removing the parent](dependencies.md#prove-an-override). Preserve exit status, output, changed
  paths and a reviewed diff. Distinguish residual advisories from a failed run.
  Native totals use different units from Audit. Never treat them as clearance.

Check the installed graph after a clean install, and again in a separate
production-only install, with the commands in the manager's card. Where it
gives none, use the installed manager's own list command from its help and
record it. Investigate invalid edges, unmet peers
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
