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

Run `npm ls --all --json` after `npm ci`. Repeat in a separate production
install with `--omit=dev` on both commands.
