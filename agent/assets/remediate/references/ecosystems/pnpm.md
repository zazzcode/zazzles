# pnpm

## Support status

The steps are verified on pnpm 11.25.0 and 12.23.0. On another major version, check each command
in the installed help first and treat the work as a supervised trial.

## Files

`pnpm-lock.yaml` decides the installed versions. `package.json` files declare
them. `pnpm-workspace.yaml` lists the members and holds the settings, including
overrides.

## Apply a row without a command

Audit prints no pnpm command. Use these steps for every pnpm row, and do not run a pnpm
command from a capture by an older Audit. A row with `command_conflicts_earlier_row` may use
them after the earlier row is applied. `opaque_declaration` is changed at its
source, not here. Run `corepack pnpm --version` in the
project first. It must equal the `packageManager` pin. If it does not, change
nothing and hold the row. Keep install scripts off while you change versions.

1. **Upgrade.** Set the row's exact target in every manifest it names, also where the
   range already admits it. If the list was cut (`action.edits_more`), find the other
   manifests that declare the package. Then run
   `pnpm install --ignore-scripts`.
2. **Refresh.** From the project root, with only the packages of the draft's `refresh` steps, run
   `pnpm update NAME... --depth Infinity --no-save --ignore-scripts` in a
   single project, and
   `pnpm -r update NAME... --depth Infinity --no-save --ignore-scripts` in a
   workspace with members. Without `-r` the members' copies stay behind and the
   command still exits 0. Without `--no-save` pnpm rewrites the ranges in
   `package.json`. No manifest may change.
3. **Override.** Write the [override](#overrides), then run
   `pnpm install --ignore-scripts`.
4. **Remove an unused dependency.** Delete its declaration from the manifest the
   row names, then run `pnpm install --ignore-scripts`.
5. **Check the lock.** Each package is at the row's target and the affected
   version is gone. Explain every other package that moved. If the package
   stayed although its parent's range allows the target: set a temporary
   [override](#overrides), run `pnpm install --lockfile-only --ignore-scripts`, remove
   the override and run it again. Keep the result only if the target stays without the
   override and no other package moved. Otherwise restore the lockfile and list the row
   under "Not fixed, and why". Do not add packages to the command.
6. **Check the installed version.** `pnpm why NAME` shows which parents use it.
   Then show the version that the application loads.
7. **Clean installs.** In a fresh clone, run `pnpm install --frozen-lockfile`,
   with the project's own script settings, and the project's checks. In a second
   one, add `--prod`. Then capture Audit again. If the tool can do it, also
   [list what the install put on disk](npm.md#check-the-installed-graph).

## Overrides

pnpm 11 reads `overrides` only from `pnpm-workspace.yaml`. In `package.json` it
ignores `pnpm.overrides` with a warning, and top-level `overrides` and
`resolutions` without one. It still exits 0. For another pnpm version, check first
where it reads them.

A version in the key is compared with the version that a parent asks for, not
with the installed one. `minimatch@9.0.3` is exact only when the parent pins
9.0.3 and no other parent asks for a range that admits 9.0.3. Otherwise name
the parent, such as `anymatch>picomatch`. Then [prove the override](../dependencies.md#prove-an-override).

## Measure a native fix

Follow the [shared rules](../strategy.md#measure-a-native-fix-first).

For pnpm versions supporting update mode, try `pnpm audit --fix=update` only in
the isolated trial with scripts and workspace hooks disabled. Inspect manifests
too. The default fix may add overrides. Hold unsupported commands.

## Investigate a pnpm inventory hold

Check the pinned manager, committed workspace patterns and importer keys
against every project manifest. A leading YAML document marker is valid.
If inventory reports multiple lock documents, preserve the complete lock.
A manager can write a separate bootstrap document before the application
graph. Inspect both for diagnosis. Never strip one to get a passing digest.
Keep automatic comparison and signed verification on hold until the format
is supported. Report any completed detector passes and independent installed
checks separately.
