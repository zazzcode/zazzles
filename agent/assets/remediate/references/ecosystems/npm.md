# npm

## Measure a native fix

Follow the [shared rules](../strategy.md#measure-a-native-fix-first).

For npm, preview
`npm audit fix --dry-run --package-lock-only --ignore-scripts --json`.
The preview can report the original count. In the isolated trial repeat
without `--dry-run` to materialize the proposed lock. Check each independent root.

## Check the installed graph

Run `npm ls --all --json` after `npm ci`. Repeat in a separate production
install with `--omit=dev` on both commands.
