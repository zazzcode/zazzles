# Registration and report files

The owner requested smaller handwritten files before further language work. This slice addresses files of
at least 1,000 lines in the selected packages. The `scan-evidence-files` PR builds on [#675](https://github.com/zazzcode/zazzles/pull/675), estimated
25–41 counted files. Follow [code structure](../../standards/code-structure.md#3-contextual-splitting),
[testing](../../standards/testing.md) and [the standards index](../../standards/index.yaml).

## Ownership

Paths below are relative to `scan/internal` unless qualified by `scan/`. One implementer per group. The
lead owns integration, documentation and verification.
The collector check in the parent covers the `registrations_*.go` files created here. Keep assignment,
display and CLI verification separate.

- Split `parse/registrations.go` by collection and resolution responsibilities. Keep the shared entry point in place.
- Separate assignment in `analysis/homes.go` from supporting logic. In `report/homes.go` group display of
  different record kinds separately from shared rendering. Keep the public entry points and existing links current.
  Group matching `homes_test.go` files in both packages and `report/homes_rebuild_test.go` by the cases exercised.
- In `scan/cli`, separate cases and helpers in `registrations_test.go`, `registrations_capture_test.go` and
  `shared_code_test.go`. Keep flags registered once, existing capture paths, test names and data unchanged.

## Acceptance

1. Split by concern inside the existing packages. Aim below the 700-line guidance for each resulting file
   and keep every one below 1,000 lines. Compare each original against its resulting group with Go's parser
   and formatter. Sorted non-import declarations and bodies must match without comments. Check that a
   changed return value in memory fails comparison. Keep execution order, API, limits, tests and fixtures.
   Keep `internal/scanmeaning/impact_test.go` checking all production home files. Require exactly one call to
   the shared ranking function per reader and reject legacy comparators, including in a moved file.
   Leave large function bodies intact for this equivalence check. No new abstraction or analyzer behavior.
2. Run `go test -count=1 ./scan/internal/parse ./scan/internal/analysis ./scan/internal/report ./scan/cli`.
   Include record ownership, rebuild equality, negative registration cases, shared code evidence and CLI captures.
   Run `go vet` and `go test -race` on the affected internal packages. Check argument containment in
   `langjs`, `langphp` and `langpy`. Never refresh saved evidence.
3. Use [the comparison guide](../../../docs/contributing.md) and the same inert PHP, Python, JavaScript and
   TypeScript fixtures. Run `TestCompareApplications` in `./scan/cli` against both pins with separate outputs
   and `ZAZZLES_COMPARE_EQUAL=1` against the base on the head. Require equal records and report digests.
   No live applications or model calls.
4. Check `gofmt`, whitespace, changed documentation links, `docguard`, `mdlint` and `prsize` with and without
   the body. Require independent passes and green CI. The owner merges. Revert this PR to restore the layout.
