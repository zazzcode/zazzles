# Python and PHP trial guidance

"Supervised trials only" limits the signature, not the work. Plan, build, test and
open drafts as usual, within your permissions. The signed remediation workflow still
holds Python and PHP for qualification, so say in the PR that the result is unsigned.
Keep diagnostic captures separate from supported receipts. Use the target's documented tool versions,
a disposable checkout, isolated configuration and no inherited credentials.
Inspect local help first. Require authority for resolution, installs and code
execution. Builds, plugins, scripts and even test collection can run code.

Capture eligible Python and Composer runs with `--remediation-facts` where
supported and authorized. Read recommendation evidence in `coverage.projects[]`
for both all and production scopes. Use the [recommendation evidence card](../recommendations.md)
to review actions and recover gaps. Keep the results separate from signed inventory.

## Prove a fix

An advisory counts as fixed only when all of this is true, for the full project
and for production:

1. A new Audit run completed every check. The one exception is
   [a package that Audit cannot check](#when-audit-cannot-check-every-package).
2. It no longer lists the advisory.
3. The new locked version is outside the affected range that the first Audit run
   recorded.

For a package that only development uses, the full project is enough. An advisory that
is only missing from the list proves nothing.

`inventory` refuses these projects, so `inspect`, `outcome`, `trials` and
`relations` have no input. Use these commands:

1. Capture the baseline from a clean checkout with the
   [command for Audit](../dependencies.md#run-audit), once with `--scope all`
   and once with `--scope prod`, each into its own folder. Run
   [`coverage`](#check-both-scopes) on both.
2. Commit the trial. Capture that commit in the same way and run `coverage` again.
   Point 1 holds when `audit run` did not end with exit 3 and every pass in
   `projects[].passes[]` is `audited` with exit 0 or 1. Exit 1 only means that the
   pass found advisories. A planning hold, such as `flat_directness_unknown`, does
   not change that. A line or package that Audit did not audit stays open:
   [look it up](../dependencies.md#look-up-a-package-that-audit-does-not-check).
3. For each scope run
   `audit compare --before BASE --after TRIAL --format evidence` and read
   `comparisons[].tracking.advisories[]`. `remediated` shows points 2 and 3, also
   with the reason `binding_not_bound`, which is usual for an unsigned capture.
   `unverified` is undecided, not fixed. Its `reasons` say what is missing:
   - `environment_unobserved`: the project does not say which PHP version it uses.
     A capture with `--runtime-evidence` does not change this. Find the
     [release in use](../runtimes.md#establish-which-releases-are-in-use-or-supported)
     at both commits. If it is the same, compare the versions as in the next point and
     name the release in the PR. If it changed, use the two steps below. If you cannot
     find it, the advisory stays undecided.
   - `predicate_unsupported`: Audit cannot read the range. Compare the locked version
     with the advisory's range in the baseline's `findings.json`, by the version
     rules of the package manager. Write both in the PR. If that does not settle it,
     it stays open.
   - `publisher_check_incomplete`: the publisher was not checked on one side. Capture both
     sides with the [flag](../publisher-advisories.md#let-audit-look-first). If the reason
     stays, the advisory stays undecided.
   - `binding_unbound`, or `after_graph_incomplete` with Composer, for a package that you removed or replaced: there is no new
     version to compare. It is fixed when no copy in an affected version is left, in the
     lockfile and in a clean install, and the feature still works. With a list that
     names only some packages, another one can still bring it in: check the
     [full installed list](python.md#write-down-the-full-installed-list).
4. For several drafts, check the branches with `stack REPO PLAN`, and compare each
   layer with the baseline and with the layer below it: add `--parent PARENT`.

With a plan, the updates stand below the runtime upgrade. Prove each advisory that they fix on their own draft, with the
steps above: the runtime is still the old one there. It stays fixed on every draft above when points 1 and 2 hold there too,
and the lockfile or list still has the version that you proved, or another one outside the recorded range. A package that
you removed must still be gone. Do not read `full_stack` for such an advisory. It can say `unverified`, because the packages and
the runtime both changed. Name the draft that proves the fix in the PR and in the final result.

What follows is for an advisory that is fixed above the runtime upgrade.

If the stack has a runtime upgrade, capture that layer before you change any package
on top of it, and use this capture as `PARENT`. The output then has three comparisons, named
by `role`. `full_stack` can say `unverified` with `environment_changed` for every
advisory, because the runtime changed. If its row says `remediated`, that is settled. If
its reasons name a step, such as `first_step_incomplete`, correct what they name where you
can and compare again. If the row stays `unverified`, read the two steps. The advisory is
fixed when both are true:

- `parent_step`, from the baseline to the runtime layer, says `open`, and
  `tracking.libraries[]` shows the same package version before and after.
- `immediate`, from the runtime layer to the trial, says `remediated`, or you settled
  its `unverified` as in step 3.

If `immediate` says `open`, the advisory is open. In every other case it is undecided.
Report both steps in the PR.

### When Audit cannot check every package

Audit can end with exit 3 only because it cannot check certain packages, such as one
from a Git address. Point 1 then refers to the checks for the package that you fixed.
Its fix counts when all of this is true, in the full project and in production. For a
package that only development uses, the full project is enough:

1. In `findings.json`, only unchecked packages keep the run incomplete, and none of
   them is the package that you fixed:
   - Python: the project's `reason` names only packages or lines that Audit did not
     audit.
   - Composer: the `reason` is "incomplete Composer audit coverage". The only entry
     about Composer in `limits`, for each pass, is "Composer omits unversioned branches
     from advisory checks". The unchecked packages are those in `composer.lock` with a
     branch as version, such as `dev-main`.
2. Audit checked the fixed package in its new version:
   - Python: the tool's saved output, at `projects[].inputs[].path`, lists the fixed
     package with its new version.
   - Composer: the saved output lists only packages with an advisory. Read the trial's
     `composer.lock` instead: it has the fixed package with a version number, not a
     branch.
   - For a package that you removed or replaced there is no new version. Follow
     `binding_unbound` in step 3 of [Prove a fix](#prove-a-fix) in place of points 2 and 3.
3. Points 2 and 3 above hold. `audit compare` can leave these advisories out. Then
   compare the new locked version with the affected range in the baseline's
   `findings.json`, and write both in the PR.

If the advisory lookup itself failed, or the package or its scope was not checked,
nothing counts. Put each unchecked package under "Not fixed, and why" as "not audited
by Audit", with the results of its
[lookup](../dependencies.md#look-up-a-package-that-audit-does-not-check). Never call
the project clean. The exit code stays 3.

## Compare the same producer

Before each run, record the trusted installer's bundle digest and the
SHA-256 of the Audit executable. Keep them outside the target. Inspect
`audit_build` in each coverage result. Two builds can both report `dev`
while using different revisions. A missing revision or modification
flag is unknown. Recorded metadata cannot prove executable identity.
If the binary changed, retain the original reports and recapture both
sides and both scopes with one verified binary. Check the interpreter
and platform again after switching tools.

## Check both scopes

For Python and Composer, run the strict coverage check before proceeding with
an affected package plan. From the target root, set `all_bundle` and `prod_bundle`
to the saved Audit runs and `work` to an existing private output directory.
Use the same full committed revision for both observations. The example retains
each exit code even when `set -e` is enabled.

```sh
revision=$(git rev-parse HEAD)
all_status=0
prod_status=0
./.zazzles/bin/remediate coverage --require-recommendations . "$revision" "$all_bundle" \
  > "$work/coverage-all.json" || all_status=$?
./.zazzles/bin/remediate coverage --require-recommendations . "$revision" "$prod_bundle" \
  > "$work/coverage-prod.json" || prod_status=$?
printf 'All coverage exit %s\nProduction coverage exit %s\n' "$all_status" "$prod_status"
```

Handle each scope's status independently.

- Exit 0 means recommendation evidence is available. Read the actions and
  verify the scope, revision, digests, holds, detector passes and limits.
- Exit 1 means the command failed. Diagnose and rerun that scope before
  relying on its output. Treat unexpected codes as errors too.
- Exit 2 returns diagnostic JSON with a planning hold. Preserve the JSON, read
  affected project reasons and recover or recapture within the grant. If offline
  evidence stays incomplete, continue independent supervised work and keep the
  affected assessment open.

Qualification and completion remain false. Investigate missing inputs, failed
passes and changed bytes.
An unpinned source needs the project's resolver. Keep any generated pins
separate from the original evidence. Never count aliases as additional
findings or use this output as a signed inventory.
