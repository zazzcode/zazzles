# PHP and Composer

Read the [supervised trial rules](supervised-trials.md) first.

Run the [strict coverage checks](supervised-trials.md#check-both-scopes) on both saved PHP scopes. Check the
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
   `composer --no-plugins --no-scripts --no-interaction update vendor/package:TARGET --dry-run --minimal-changes`.
   `TARGET` is the `target` of the plan's step. Without it Composer takes the newest release that `composer.json` allows. That can
   be a new major version, also because a plugin that holds the packages on one line, such as Symfony Flex, is off here.
   Use the installed version's supported flags. For a reviewed trial replace
   `--dry-run` with `--no-install`. When packages block each other, name all of them
   in one command and add `--with-all-dependencies`. When Composer reports a conflict
   with a locked package that you did not name, add it by name. Record for each one
   what it blocks, and add no others. For an exact version in `composer.json`, use
   `require vendor/package:VERSION` in place of `update vendor/package`. Add `--dev` for
   a package in `require-dev`: without it Composer moves the package to production.
   Review the complete lock diff. Never bypass platform requirements. Composer chooses releases for the PHP in
   `config.platform.php`, and without that setting for the PHP that it runs on. So without the setting, run it on the PHP line of the
   application, for example in a container of that line. A lockfile from another line can need a PHP that the application does not
   have. If you have no such PHP, hold the updates and say what is missing.
3. Keep plugins and scripts disabled for inspection. Run
   `composer validate --strict --no-check-publish` with those safeguards, first on the
   unchanged base. Leave `--no-check-publish` out only for a package that is published.
   A warning that the base has too, such as a missing license, is no fault of the
   change. A new message is, except the warning about a commit that you
   [pinned](../dependencies.md#pin-a-package-from-git-to-a-commit). Reproduce both full and `--no-dev` installs in clean
   directories. Run `composer check-platform-reqs` on each actual runtime,
   adding `--no-dev` for production. Check installed versions, replacements,
   polyfills, extensions, origins and artifact digests. Re-audit both scopes and
   [prove each fix](supervised-trials.md#prove-a-fix).
   [Pin a package from a branch](../dependencies.md#pin-a-package-from-git-to-a-commit).
   Hold failed inputs and discrepancies between passes. Composer does not check a
   package that is locked to a branch, such as `dev-main`:
   [look it up](../dependencies.md#look-up-a-package-that-audit-does-not-check).
   Fixes of other packages [still count](supervised-trials.md#when-audit-cannot-check-every-package).
