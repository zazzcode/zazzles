# Shared helper reporting fixture

A and B are synthetic Flask and SQLite source snapshots. The scanner reads
them without starting Flask or SQLite. The in-process judge stub answers
the declared SQL questions, and the normal scanner applies its policy and
writes the paired artifacts. The results are static fixture judgments.

| Capture | Scope | Findings | Complete check rows | Excluded check rows |
| --- | --- | --- | --- | --- |
| A (`before`) | Both routes | Two confirmed callers in one group | `one-policy`, `two-policy` | None |
| B (`after`) | `--route /one` | One protected caller | `one-policy` | `two-policy` with no saved use |

Both captures retain both check declarations. The B source change is in
the shared operation. Only the selected caller has verification evidence.
The excluded caller remains a hold for comparison and verification.

| Capture | Git revision | Git tree |
| --- | --- | --- |
| A | `10451a2a9892173b2bfd09e87a54298524e5a23c` | `d180a4cb91afd8d34dd3b29e26309abb9913cd1a` |
| B | `31a1a766ec31ef4d6df5096a66b5ccb76a3988b2` | `65c681ee6656e5d35127925f62aee387efd7792d` |

The repository ID is `urn:zazzles:fixtures:shared-helper`. The native
report schema is 4, presentation version is 7, and the run manifest is
`zazzles.scan.run/v1` with profile `coverage`. The checked-in pairs were
generated offline from scanner source parent
`254cf4d60d99141963306cf04db46253c92b22f1` plus the fixture test. The fixture
runner used Go 1.27.3 on Darwin arm64 with `-trimpath -buildvcs=false`.
Both receipts record the actual executable SHA-256
`17730c1e8c7f1c8f0e846665d41be5bb47e71b9a4b6e494c579a99ec2130ea02`.
The Go test executable supplied neither a scanner version nor a VCS
revision, so both manifest values are null. The separately pinned source
parent describes the recipe.

## Reproduce

From the scanner repository root, with the Go module cache available
offline, create a fresh external directory and generate both pairs.

```sh
scratch=$(mktemp -d)
mkdir "$scratch/captures"
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test -trimpath -buildvcs=false \
    -c -o "$scratch/shared-helper.test" ./scan/cli
(
    cd scan/cli
    SCAN_SHARED_HELPER_OUTPUT="$scratch/captures" "$scratch/shared-helper.test" \
        -test.run '^TestSharedHelperBundle$' -test.count=1 -test.v
)
```

The test generates each capture twice under separate temporary parent
directories using the relative root label `target`. On the same test
executable both files in each pair must match exactly across roots.
The checked-in pairs come from a build before findings carried a
repair strategy and before reports listed shared code. They stay as they
are, so the intake and packet tests read an older report and their
outputs and work IDs do not move. A regenerated report carries a strategy
on each finding and a `shared_code` list. The test checks each strategy,
checks that capture A lists the shared operation of its two callers,
removes both, writes the report as the bundle writer does, and compares
those bytes with the checked-in findings. It compares the
receipt evidence apart from the artifact byte count and digest, which
follow the regenerated file. The producer identity and its associated
limit codes can differ when the executable is rebuilt.
[SHA256SUMS](SHA256SUMS) pins the checked-in files.

The recipe above writes the current pairs, with strategies, to the
scratch directory. Copying them over the checked-in pairs makes them a
newer report: the agent's `scan-inspect` goldens and work IDs then change
and must be regenerated and reviewed in the same change. The comparison
in `TestSharedHelperBundle` must change with them, since the reference
would then hold strategies and shared code: compare the regenerated
bytes directly instead of after removing them.

The optional target recipe creates an independent clean repository for
each revision. B carries A as its parent. Run it from the scanner
repository root. The destination names must be new.

```sh
fixture=scan/testdata/remediation/shared-helper
sh "$fixture/materialize.sh" before "$scratch/before-target"
sh "$fixture/materialize.sh" after "$scratch/after-target"
```

For offline rendering or intake, use the respective fixed sibling files
under `reference/before` or `reference/after`. The fixture repositories
are available independently for revision and tree binding.
