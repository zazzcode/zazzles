# JavaScript and Python reader files

The owner requested smaller handwritten files before further language work. This slice addresses files of
at least 1,000 lines in the selected packages. One PR on `scan-reader-files` against `scan-python-value-layout`, estimated
24–38 counted files. Follow [code structure](../../standards/code-structure.md#3-contextual-splitting),
[testing](../../standards/testing.md) and [the standards index](../../standards/index.yaml).

## Ownership

Paths below are relative to `scan/internal` unless qualified by `scan/`. One implementer per group. The
lead owns integration, documentation and verification.
This slice builds on [the Python value layout](https://github.com/zazzcode/zazzles/pull/667) because it
moves the revised registration test helper as a unit. Keep the same `langjs` adapter for JS and TS.

- Separate the statement walk, expressions, call evaluation and value propagation of `langjs/flow.go`. Group
  the search, resolution and use of function roots from `langjs/function_roots.go` by their role.
- In `langjs/value_uses.go` keep the collection walk distinct from receiver binding and call facts. Align
  with the Python names where responsibilities match. Split `langjs/value_uses_test.go` and
  `langpy/value_uses_test.go` around the behavior they verify, retaining the registration helpers and assertions.
- Separate mount discovery and resolution in `langjs/router_mounts.go`, package provenance in
  `langjs/package_origin.go` and operand evidence in `langjs/document_operand_facts.go` from their support code.
  Keep the public lookup and routing entry points easy to find.

## File scope

Modify each original and add its siblings in the same package. The responsibilities above define what moves.

| Modified file | New files beside it |
|---|---|
| `langjs/flow.go` | `flow_expressions.go`, `flow_values.go`, `flow_calls.go` |
| `langjs/function_roots.go` | `function_root_browser.go`, `function_root_search.go`, `function_root_closures.go`, `function_root_context.go`, `function_root_entries.go` |
| `langjs/document_operand_facts.go` | `document_operand_values.go`, `document_operand_checks.go`, `document_operand_provenance.go` |
| `langjs/router_mounts.go` | `router_objects.go`, `router_places.go` |
| `langjs/package_origin.go` | `origin_definitions.go`, `origin_resolution.go`, `package_origin_records.go` |
| `langjs/value_uses.go` | `value_call_facts.go`, `value_bindings.go`, `value_places.go` |
| `langjs/value_uses_test.go` | `value_scope_test.go`, `value_call_facts_test.go` |
| `langpy/value_uses_test.go` | `value_scope_test.go`, `value_call_facts_test.go` |

Only comments change in `langjs/helper_flow.go`, `langjs/modules.go`, `langjs/node_servers.go` and
`langjs/route_values.go`. They point to the new owners of search and resolution.
Add this contract as `scan/reader-file-layout.md` in the specifications directory and list it in the
[specification index](../spec-index.md).

## Acceptance

1. Split by concern inside the existing packages. Aim below the 700-line guidance for each resulting file
   and keep every one below 1,000 lines. Compare each original against its resulting group with Go's parser
   and formatter. Sorted non-import declarations and bodies must match without comments. Check that a
   changed return value in memory fails comparison. Keep execution order, API, limits, tests and fixtures.
   Leave large function bodies intact for this equivalence check. No new abstraction or analyzer behavior.
2. Run `go test -count=1 ./scan/internal/langjs ./scan/internal/langpy ./scan/internal/parse ./scan/cli`.
   Include JS and TS routing and helper bounds, package resolution, document operands, Python registration and entry filtering.
   Run `go vet` and `go test -race` on the affected internal packages. Check argument containment in
   `langjs`, `langphp` and `langpy`. Never refresh saved evidence.
3. Use [the comparison guide](../../../docs/contributing.md) and the same inert PHP, Python, JavaScript and
   TypeScript fixtures. Run `TestCompareApplications` in `./scan/cli` against both pins with separate outputs
   and `ZAZZLES_COMPARE_EQUAL=1` against the base on the head. Require equal records and report digests.
   No live applications or model calls.
4. Check `gofmt`, whitespace, changed documentation links, `docguard`, `mdlint` and `prsize` with and without
   the body. Require independent passes and green CI. The owner merges. Revert this PR to restore the layout.
