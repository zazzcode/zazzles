# pnpm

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
