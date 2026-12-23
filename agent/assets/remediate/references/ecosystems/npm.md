# npm

## Files

`package-lock.json` decides the installed versions. `package.json` files
declare them.

## Overrides

Write `overrides` in the root `package.json`, refresh the lock, then
[prove the override](../dependencies.md#prove-an-override).

## Measure a native fix

Follow the [shared rules](../strategy.md#measure-a-native-fix-first).

For npm, preview
`npm audit fix --dry-run --package-lock-only --ignore-scripts --json`.
The preview can report the original count. In the isolated trial repeat
without `--dry-run` to materialize the proposed lock. Check each independent root.

## Allow a needed install script

npm 12 skips the install scripts that the project has not allowed, without an error. If
a dependency needs its script, read it first. Then allow that one package and version
with `npm install-scripts approve NAME`, and test a clean install with npm 12.

## Check the installed graph

A lockfile need not show a copy inside another package's folder. If
`./.zazzles/bin/remediate --help` shows `installed`, list what the install put on disk,
for npm and for pnpm lockfile 9. Run it on a clean checkout of the commit, installed in a
throwaway container without secrets:

```sh
./.zazzles/bin/remediate installed REPOSITORY COMMIT CHECKOUT INSTALL.json > installed.json
```

`INSTALL.json` names `project`, such as `npm:.`, `platform`, `runtime`, the install
`command`, and `scripts` as `on` or `off`. When `complete` is `false`, a package that is
not in the list can still be installed. If the help of `outcome` shows `INSTALLED.json`,
give it the list of the changed commit. Copies in `installed_affected` are open, and so are
those in `installed_unknown` until you have looked up their advisories. A project in
`installed_incomplete` is not clean either: a copy can be missing from its list. Solve the
reason it gives and make the list again, or name the project and the reason under "Not
fixed, and why" in the [overview](../behavior.md#start-with-the-overview).

Run `npm ls --all --json` after `npm ci`. Repeat in a separate production
install with `--omit=dev` on both commands.
