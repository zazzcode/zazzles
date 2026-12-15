# Operand roles comparison fixture

A and B are synthetic Express and native MongoDB driver source snapshots. The
scanner reads them without starting Express or MongoDB. Judgment is disabled
(no `--judge` flag), so every document operation is an `investigate` item.
The pairs exercise the comparison of claim roles that come from saved operand
positions.

| Capture | Tree | Scanner recorded in the receipt | Operand positions |
| --- | --- | --- | --- |
| `before-without` | A | `fixture-without-positions` | None: written as the scanner before operand positions did |
| `before` | A | `fixture-with-positions` | Recorded |
| `after` | B | `fixture-with-positions` | Recorded |

Each named handler of A performs one or two document operations with a
request value in the filter. B changes them as follows. The command and
rendering routes are unchanged and carry projected `existing_fact` and
`xss_context` entries.

| Route | A | B |
| --- | --- | --- |
| `/lookup` | `findOne` with the value as a field value | The same field compared by `$eq` with a converted value |
| `/assign` | `updateOne` with the value in the filter | The value moved into the update |
| `/count` | `findOne` on one field | `countDocuments` on another field of the same collection binding |
| `/pair` | Two `findOne` calls | `countDocuments` and `deleteOne` |
| `/rename` | `updateOne` with one field of a request object in the filter and another in the update | The update value converted with `String` |
| `/carry` | `updateOne` with a converted copy of one field in the filter and the whole object as `$set` | `$set` of one converted field |
| `/project` | `updateOne` with a destructured field in the filter and the whole object as `$set` | `$set` of one converted field |
| `/upsert` | `updateOne` with one field in the filter and the same field with another in `$set` | The `$set` copy of that field converted |

| Capture | Git revision | Git tree |
| --- | --- | --- |
| A | `60c1e35ea3d52699984f3f64ac8bc2f1b7667923` | `4ead891447636890ef38ff55a0191bee5422b2ca` |
| B | `1b485781f15ffff87f020529faa3b3293430454e` | `c306341dda9e46746df46bd5396b2787b28ef4f5` |

The repository ID is `urn:zazzles:fixtures:operand-roles`. The native report
schema is 4, presentation version is 7, and the run manifest is
`zazzles.scan.run/v1` with profile `coverage`. One test executable writes
every capture, so the generator records a fixed scanner version per capture
in `producer.scanner_version` and removes the `scanner_version_unknown`
limit. It leaves `findings.json` untouched, so the artifact digest holds.
The binary SHA-256 and build revision are those of the generating test
executable; regeneration ignores them.

## Reproduce

From the scanner repository root, check the pairs against a fresh
generation, or rewrite them with `-update`:

```sh
go test ./scan/cli -run '^TestOperandRoleFixture$' -count=1
go test ./scan/cli -run '^TestOperandRoleFixture$' -count=1 -update
```

The test commits each snapshot to a fresh repository with fixed Git dates,
scans it with the relative root label `target`, validates each pair, and
compares findings bytes and receipt evidence with the checked-in reference.
`-update` also rewrites [SHA256SUMS](SHA256SUMS), which pins the snapshots and
the reference pairs.

The optional target recipe creates an independent clean repository for each
revision. B carries A as its parent. Run it from the scanner repository root.
The destination names must be new.

```sh
scratch=$(mktemp -d)
fixture=scan/testdata/remediation/operand-roles
sh "$fixture/materialize.sh" before "$scratch/before-target"
sh "$fixture/materialize.sh" after "$scratch/after-target"
```
