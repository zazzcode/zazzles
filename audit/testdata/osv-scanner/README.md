# OSV-Scanner 2.7.1 fixtures

The uv input is the upstream OSV-Scanner `v2.7.1` source command test fixture at
`cmd/osv-scanner/scan/source/testdata/locks-scalibr/uv.lock`. The Poetry, PDM and pylock
inputs come from OSV-SCALIBR `v0.5.3` Python extractor fixtures
`poetrylock/testdata/two-packages.lock`, `pdmlock/testdata/two-packages.toml`,
and `pylock/testdata/pdm-full.toml`. These upstream fixtures are Apache-2.0 licensed.
The synthetic Pipfile uses the same format as the upstream two-package sample and
pins a version with advisories in its development group.

Captures use `osv-scanner scan source --lockfile FILE --format json --no-resolve`.
They replace the local absolute source path and omit long advisory details, references
and credits. The pylock JSON retains only the requests result. The rejected fixture uses a malformed lockfile and an empty JSON result
to exercise failure precedence. The no-fix variant retains one captured advisory and an
open affected interval.

Node lockfile captures for Yarn live beside their lockfiles in [`../yarn/`](../yarn/README.md).
They add `--all-packages`, so every extracted package is a row, and are trimmed the same way.
