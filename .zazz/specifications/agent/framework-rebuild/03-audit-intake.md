# 03 Audit intake and capability

## Capability and scope

Requires 02.

## Implementation contract

Declare expected project and scope pairs before consuming reports. Bind scope, source revision, tool evidence, raw inputs and lock identity. Preserve audited projects when peers fail. Preserve precision and advisory associations.

## Acceptance

An omitted project, duplicate scope, unknown schema and failed report all remain coverage holds. An independently complete project remains eligible.

## Explain pnpm inventory holds

A pnpm lock can begin with an explicit YAML document marker. A second
document makes the lock unsupported for automatic inventory. Report that
reason without including document contents or raw parser errors. Keep
missing or malformed importers, mismatched workspace membership and
altered capture evidence on hold. Preserve the existing lock digest and
selector checks. Never select one document or rewrite a lock for intake.

Start with a failing inventory diagnostic test. Exercise a marked single
document, a second document, absent members and changed evidence. Rehearse
the distinction through an installed launcher. Require Agent race tests,
vet, Markdown, formatting and independent review on the exact stacked
revision. Leave detectors and their documentation unchanged.

## Implementation and review change log

- December 12, 2026. An application with complete workspace membership
  received a generic importer error because its manager wrote two YAML
  documents. Distinguish this condition while retaining the coverage hold.
