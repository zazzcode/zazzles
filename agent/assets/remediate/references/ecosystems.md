# Python and PHP trial guidance

These procedures support supervised investigation. The signed remediation
workflow still holds Python and PHP for qualification. Keep diagnostic captures
separate from supported receipts. Use the target's documented tool versions,
a disposable checkout, isolated configuration and no inherited credentials.
Inspect local help first. Require authority for resolution, installs and code
execution. Builds, plugins, scripts and even test collection can run code.

Capture eligible Python and Composer runs with `--remediation-facts` where
supported and authorized. Read recommendation evidence in `coverage.projects[]`
for both all and production scopes. Use the [recommendation evidence card](recommendations.md)
to review actions and recover gaps. Keep the results separate from signed inventory.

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
- Exit 2 returns diagnostic JSON: at least one project is not ready. Preserve
  the JSON and follow each project's recovery step. For `review_gaps`, the
  reasons decide what to recover, hold or plan, as
  [Recover and recheck](recommendations.md#recover-and-recheck) says. Keep the
  gaps open and continue independent supervised work.

Qualification and completion remain false. Investigate missing inputs, failed
passes and changed bytes.
An unpinned source needs the project's resolver. Keep any generated pins
separate from the original evidence. Never count aliases as additional
findings or use this output as a signed inventory.

## Python

Run the [strict coverage checks](#check-both-scopes) on both saved Python scopes.

Compare compiler output bytes with `projects[].passes[].raw_sources` in each
scope. Match the repository-relative `path` and `sha256` for every observed
input, including shared includes. Keep missing or conflicting observations
open. For requirements, `snapshot_sha256` describes normalized detector input.
Check `inputs[].sha256` separately for committed bytes. A matching output
digest cannot authenticate a compiler. Keep generated pins held until a
trusted issuer binds the committed inputs, compiler, options, environment,
outputs and scopes.

1. Inventory interpreters, platforms, indexes, active markers, extras, groups,
   constraints, includes, hashes and lock producer. Use Audit with
   `--ecosystems python`. Supported locks take precedence over requirements.
   Track skipped companions. OSV-Scanner reads uv.lock, poetry.lock,
   Pipfile.lock, pdm.lock and pylock.toml. TOML development scope is unresolved
   and reported as production. Pipfile develop-only entries are distinguishable.
   Without a supported lock, pip-audit covers listed active exact pins.
2. For a trusted, already isolated installed environment, preview
   [`pip-audit --fix --dry-run`](https://github.com/pypa/pip-audit).
   Preserve its proposal. Change the owning input and regenerate compiled
   requirements with the repository's compiler and hash policy. Never infer
   a committed fix from a change to a virtual environment.
3. For [uv](https://docs.astral.sh/uv/concepts/projects/sync/), try
   `uv lock --upgrade-package NAME` in a separate trial and verify with
   `uv sync --locked` using the intended groups. For
   [Poetry](https://python-poetry.org/docs/cli/), preview
   `poetry update NAME --dry-run`. Use the original manager for Pipenv,
   PDM and standardized locks. Hold an unknown producer or untrusted origin.
4. Install clean runtime and development environments. Check the resolved
   distribution and every relevant transitive path against the lock. Run
   `python -m pip check` where pip is installed or use the manager's equivalent.
   Run the repository suite, for example `python -m pytest`, and exercise
   imports, startup and changed callers. Re-audit the committed inputs for
   each supported environment. Keep untested marker branches open.

## PHP and Composer

Run the [strict coverage checks](#check-both-scopes) on both saved PHP scopes. Check the
manifest and lock digests at every root, including nested applications.
The all-scope bundle needs both all and production passes. A production
bundle only reports the production pass. Read the recorded exits and
reasons before using the observations. Track abandonment separately.
A bound pair still needs content-hash validation, platform checks and
artifact verification. Review the recipe lock separately for Symfony.

1. Pair composer.json with composer.lock in every root. Record actual PHP,
   extensions, Composer, platform overrides, plugins, repositories and scripts.
   Use Audit with its qualified
   Composer version and `--ecosystems php`. Reconcile packages and packages-dev against
   locked all and no-dev evidence. Keep abandonment separate from advisories.
2. Inspect the parent chain and constraints. In isolation, preview a
   [Composer update](https://getcomposer.org/doc/03-cli.md) with
   `composer --no-plugins --no-scripts --no-interaction update vendor/package --dry-run --minimal-changes`.
   Use the installed version's supported flags. For a reviewed trial replace
   `--dry-run` with `--no-install`. Explain blockers before widening the update.
   Review the complete lock diff. Never bypass platform requirements.
3. Keep plugins and scripts disabled for inspection. Run `composer validate --strict`
   with those safeguards. Reproduce both full and `--no-dev` installs in clean
   directories. Run `composer check-platform-reqs` on each actual runtime,
   adding `--no-dev` for production. Check installed versions, replacements,
   polyfills, extensions, origins and artifact digests. Re-audit both scopes. Hold failed or unversioned
   inputs and discrepancies between passes.

## Symfony

Check Flex constraints in `extra.symfony.require`, component compatibility,
bundle support, symfony.lock, recipes and configuration. A plugin-free trial
can miss Flex constraints. Verify the reviewed result in a trusted build with
only approved plugins. Keep recipe and caller changes explicit. Follow the
[Symfony migration guide](https://symfony.com/doc/current/setup/upgrade_major.html)
for deprecations and major upgrades.

Use isolated test services. Verify console boot, `php bin/console lint:container`,
a production cache warmup in a disposable environment, PHPUnit with nonzero
tests, and representative routes including expected denials. Compare results
with the unchanged base. Keep unresolved environment and [CI checks](ci.md)
visible even if the advisory report is empty.
