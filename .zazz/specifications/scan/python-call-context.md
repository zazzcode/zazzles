# Python call and route context

An operation can keep the same count while the caller changes. Protect the links a reader already makes, before any repair or analyzer decision. A fixed argument must stay distinct from the other route's parameter.

## Scope and decisions

One independent test draft, `scan-python-context-tests` against `stage` at `23f6a3f3c` (3–6 counted files). Add this contract, the spec index row and focused Go tests under `scan/internal/langpy/`. Use inert handlers and a formatting helper. No production change, analyzer work, golden refresh, paid calls or application runs. Keep methods, keyword-only repairs, star imports, constants and provider semantics with the [lookup proposal](https://github.com/zazzcode/zazzles/pull/647). Keep the [source experiment](https://github.com/zazzcode/zazzles/pull/643) separate.

Read [design principles](../../standards/design-principles.md#4-nothing-fragile), [tracing](../../standards/tracing.md#following-more-code-only-adds-records), [testing](../../standards/testing.md#3-table-driven-tests), [structure](../../standards/code-structure.md#1-package-layout), the [orientation](../../docs/zazzles-agent-orientation.md#code-structure) and [standards index](../../standards/index.yaml). Check existing route identity, dynamic registration, closed summary, finite selection and unread call tests first. A dynamic import alias limit does not exercise the static definition lookup bound.

The changed paths are this contract, [the specification index](../spec-index.md) and two tests under `scan/internal/langpy/`.
`TestPythonCallContext` in `call_context_test.go` checks criteria 1–2. It pairs each helper and caller span with its role.
`TestPythonStaticImportBounds` in `import_bounds_test.go` checks criterion 3, including the input source and argument
coordinates on each expression it evaluates. Run both with the package checks in criterion 4.

## Acceptance and verification

1. Compare direct, renamed and explicitly imported functions with a same-named decoy. Assert source file and exact range of the resolved definition, the handler, the argument and its parameter where the reader exposes them. Use the nearest existing reader interface and no new production hook.
2. For two handlers sharing one helper, verify exact route and caller identities and matching input versus fixed text, preserving multiplicity. Use reordered ordinary keyword arguments. In an isolated mutation swap the expected callers without changing totals. The test must fail.
3. Cover missing, shadowed and ambiguous names at the supported boundary. Require no borrowed definition. Test below, at and over the Python eight-import limit and a cycle. Preserve existing uncertainty. Record unsupported forms separately without making a known loss a required result.
4. Run the new tests three times with both file creation orders. Compare roles across equivalent spellings and each case against its own coordinates. Run `go test ./scan/internal/langpy`, the same with `-race`, `go vet ./scan/internal/langpy`, formatting, diff, Markdown, docguard and size checks. Preserve PHP and JS/TS controls. Record denominators, missing links, wrong guesses and unobservable fields separately. No claim of changed accuracy.

## Execution and completion

Start with the two-route case on the pinned code. Prove the swap fails before extending import controls. Use only tests that guard a supported result or a real boundary. The lead owns this contract, integration, evidence and Git. Contributors own separate test files. Keep commands, attempts and measurements in the ignored language foundation run log. Stop the affected case on conflicting ownership, behavior drift, an uncertain oracle or unexplained nondeterminism. No open decisions. Revert the tests together with their contract to withdraw this change.

- [ ] Each criterion has evidence and no existing expectation changed.
- [ ] Independent reviews and CI pass on the final head. Leave the draft for the owner.

## Implementation and review change log

Pass 1 made the mapping from criteria to test files explicit. Require the two context roles independently of order and verify retained input by its exact source and reference. No change to the supported boundary.
