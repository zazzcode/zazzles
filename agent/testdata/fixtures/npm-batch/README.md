# npm batch fixture

This private package formats a report row from local configuration. Five exact dependency versions
match the saved `findings.json`. Dependency Audit generated the report with `audit run`, scope
`all`, and metadata enrichment disabled. The report's lockfile digest anchors the trial baseline.
The tool's suggested fix can be higher than the first published stable release outside all affected
ranges, so use the ranges and registry evidence when choosing targets.

`src/report.cjs` uses all five dependencies. `test/report.test.cjs` uses the Node test runner and
exercises normal report inputs. The existing display contract preserves two spaces in a version
range. SemVer 6.3.1 normalizes those spaces, so this one bump needs a decision at C4. The other four
upgrades leave the assertions passing. `flawed-spec.md` is input for the separate spec-review trial.

The five registry archives in `vendor/` include their original license files. Seed a disposable npm
cache with them before installing the pinned baseline. The registry lockfile keeps npm's normal
upgrade and audit behavior for trials and verifies the package archives by integrity hash.

```sh
cache=$(mktemp -d)
for package in vendor/*.tgz; do
  npm cache add "$package" --cache "$cache" --offline || exit 1
done
npm ci --cache "$cache" --offline --no-audit
npm run build
npm test
```

Run upgrade trials in a disposable copy. A live re-audit and any uncached upgrade packages use the
public npm registry. The checked-in archives cover the starting versions for offline checks.
