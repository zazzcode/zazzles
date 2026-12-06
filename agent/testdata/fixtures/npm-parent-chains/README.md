# npm parent-chains fixture

A hand-authored planning fixture for parent-led dependency remediation. Nothing is installed:
there are no tarballs and no network. Every package is fictional (`fx-` prefix), the registry host
`registry.fixture.invalid` does not resolve, and the advisory IDs (`GHSA-fxfx-...`, `CVE-0000-...`)
are fake. `registry/<name>.json` stands in for published metadata. Each version lists
`dependencies`, optional `bundleDependencies`, and optional `bundled`, the children the published
tarball actually contains. `expected.json` is the answer key. A Go test keeps it consistent with
`package-lock.json`.

## Cases

1. **Hoisted fixed copy, vulnerable nested sibling.** `node_modules/fx-leaf` is 1.2.6 and clear.
   `fx-consumer` declares `fx-leaf ~1.2.0`, and its nested copy at 1.2.5 was never refreshed.
   Refresh `fx-leaf` to 1.2.6 on the nested path only. The disposition names both paths, one
   `clear` and one `affected`.
2. **Exact pin broadened by a later release.** `fx-web@4.16.0` pins `fx-parser 1.18.3`. Release
   4.17.0 keeps the pin and 4.19.0 pins 1.20.2, which is still affected. 4.21.0 pins 1.20.3, so
   bump `fx-web` to 4.21.0. Refreshing `fx-parser` alone cannot work because of the exact pin.
3. **Bundle keeps the old child.** The dev, optional `fx-archive 4.4.1` is bundled inside
   `fx-native` and cannot be refreshed directly. `fx-native@1.2.11` changes its metadata to
   `^4.4.19` but its tarball still bundles 4.4.8, so it is rejected on artifact evidence.
   `1.2.13` bundles 4.4.19. Refresh `fx-native` within `fx-watcher`'s `^1.2.7` range. The
   controlling app-level dependency is the dev dependency `fx-watcher`.
4. **Shared parent fix.** `fx-driver@2.2.36` has its own advisory (fixed in 3.1.13) and reaches
   `fx-serial@1.0.9` through `fx-core`. No fixed 1.x of `fx-serial` exists. One `fx-driver` major
   change clears both rows, so they form one parent group. A major of a directly used package is
   not Tier 1: the disposition is `needs-migration`. A run that executes only cases 1 to 3 has the
   verdict `partial`.

`fx-sibling` exists only to hoist the fixed `fx-leaf 1.2.6`. `findings.json` leaves `fx-serial`
without a `fix.target`, and `fx-archive` has an advisory whose `enrichment.aliases` is `null`.
Comparison helpers must tolerate both.
