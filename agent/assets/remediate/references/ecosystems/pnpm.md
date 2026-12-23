# pnpm

## Support status

The steps are verified on pnpm 11. On another major version, check each command
in the installed help first and treat the work as a supervised trial.

## Files

`pnpm-lock.yaml` decides the installed versions. `package.json` files declare
them. `pnpm-workspace.yaml` lists the members and holds the settings, including
overrides.

## Apply a row without a command

If a row has a command, run it as printed. These steps are for rows whose
`command_reason` is `template_unverified`. Run `corepack pnpm --version` in the
project first. It must equal the `packageManager` pin. If it does not, change
nothing and hold the row. Keep install scripts off while you change versions.

1. **Upgrade.** Set the row's exact target in every manifest it names, then run
   `pnpm install --ignore-scripts`.
2. **Refresh.** From the project root, run
   `pnpm update NAME... --depth Infinity --no-save --ignore-scripts` with only
   the set's packages. Without `--no-save` pnpm rewrites the ranges in
   `package.json`. No manifest may change.
3. **Override.** Write the [override](#overrides), then run
   `pnpm install --ignore-scripts`.
4. **Check the lock.** Each package is at the row's target and the affected
   version is gone. Explain every other package that moved. If the target was
   not reached, hold the row and do not widen the command.
5. **Check the installed version.** `pnpm why NAME` shows which parents use it.
   Then show the version that the application loads.
6. **Clean installs.** In a fresh clone, run `pnpm install --frozen-lockfile`,
   with the project's own script settings, and the project's checks. In a second
   one, add `--prod`. Then capture Audit again.

## Overrides

pnpm 11 reads `overrides` only from `pnpm-workspace.yaml`. It ignores them in
`package.json`, warns, and still exits 0. For another pnpm version, check first
where it reads them.

A version in the key is compared with the version that a parent asks for, not
with the installed one. `minimatch@9.0.3` is exact when the parent pins 9.0.3.
When the parent asks for a range, name the parent as well, such as
`anymatch>picomatch`. Then [prove the override](../dependencies.md#prove-an-override).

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
