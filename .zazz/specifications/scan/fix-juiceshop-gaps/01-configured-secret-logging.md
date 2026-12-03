# Configured secrets in logs

## Capability

Extend sensitive-data logging to trace a configured value from its read, through a use that may
establish a credential role, into a verified log emission. Cover route handlers and their resolved
helpers. An HTTP destination can carry authorization in its URL. An ordinary configured service URL
can instead be public, so the destination role supplies context for judgment.

## Required reading

- [Logging analysis](../../../../docs/scan/analysis/sensitive-data-logging.md#evidence-before-judgment),
  [logging design](../../../architecture/sensitive-data-logging.md#semantic-judgment) and
  [existing logging contract](../sensitive-data-logging.md#outcome-rules).
- `scan/internal/langjs/{flow,helper_flow,log_sinks,log_classes,outbound_ssrf}.go`,
  `scan/internal/langpy/logging.go`, `scan/internal/langphp/logging.go`,
  `scan/internal/analysispacks/logging.go` and `scan/internal/judge/logging.go`.

## Invariants and decisions

1. **Source and role are separate facts.** Record a bound environment or configuration read with its
   source span, kind and literal key if known. Include the transfer chain and concrete role-use
   excerpt. A key, variable, function or package name by itself cannot establish sensitivity.
   Analysis reads source only. Configuration values from the operator's environment or secret store
   never enter scanner output.
2. **Reuse bound operations.** Use existing HTTP client operand models and their actual destination
   and authorization-header slots. Include supported driver password and signing-key slots only
   where an existing operation contract verifies them. For each match, show the binding and the
   argument or member carrying the value. A URL, ordinary HTTP body, ordinary header or a
   same-name fake client cannot establish a credential by itself. For a destination-backed
   candidate, include the verified client and enough source context for the judge to distinguish
   a capability-bearing integration destination from an ordinary endpoint. The fact that a URL
   could contain a secret is insufficient for confirmation.
3. **Join the same value.** Use resolved provenance and transfers across assignments, imports and
   helper parameters. Apply a default on an omitted argument or a proved `undefined` argument
   under the language's call rules. An explicit override keeps its own provenance. Collect role
   uses and emissions across the analyzed invocation so either source order works. Do not borrow
   evidence from a reassignment, incompatible branch, different configuration binding, or a separate
   invocation. Repeated mutable reads require evidence they refer to the same value.
4. **Assess the logged operand.** Preserve template substitutions, structured fields and logger
   arguments. Use bound transformations for content, non-content and unknown states. A verified
   hostname-only URL projection can be protected for a credential confined to userinfo, path or
   query. A generic property named `host` or a mask helper with unknown behavior cannot prove
   redaction. Formatting wrappers require evidence of whether they preserve or remove content.
   Uncertainty on unrelated request or response operands stays outside this claim's blockers.
5. **Extend the existing claim.** Keep `log_sink_candidate` and the four logging facets. Version the
   assessment changes and add `configured_secret` as a data-class choice for configured candidates.
   Gate a definitive vulnerable answer on a verified logger, configuration provenance, relevant
   credential-use evidence, content transfer and consistent redaction answers. An inconclusive URL
   role or transform stays Review. A proved non-content or redacted emission can be Protected.
   Compare effective requests and outcomes for existing request, literal and storage cases.
   When a verified destination is the only evidenced role, retain Review before dispatch. The
   role blocker stays visible in the report and policy also rejects a definitive answer on replay.

## Scope and review shape

Implement the existing JavaScript/TypeScript, Python and PHP logging adapters. Start with Node
`process.env` (dot and literal bracket reads) and bound `config.get`, Python `os.getenv` and
`os.environ`, and PHP's builtin `getenv` and `$_ENV`. Include route-reachable helpers and bounded
aliases the adapters can resolve. Share the configuration-origin fact with the outbound spec.

Changes are scoped to configuration provenance, logging and bound HTTP operand producers in
`scan/internal/langjs/`, `scan/internal/langpy/`, `scan/internal/langphp/` and shared fact types in
`scan/internal/analysis/` and `scan/internal/parse/`. Update logging's protocol, evidence and
policy in `scan/internal/{analysispacks,judge,guidelines,report}/` as needed for the new class.
Tests and fixtures live with their owning packages. Update the logging analysis and capability
pages, logging design and existing logging contract. Shared branch and review rules are in the
[plan](README.md#shared-implementation-and-verification).

Module-only startup logs, arbitrary provider configuration, external configuration resolution,
unmodeled logger bindings, arbitrary redaction plugins and log retention/access control are
outside this slice.

## Acceptance criteria and test strategy

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | A configured value reaches a verified destination and then a logger. Keep the source, exact role operand and log operand linked through an alias, formatting or helper default. | `TestConfiguredSecretLogging` per adapter. Use unrelated fixture names, console and an imported logger, helper calls both before and after the log, and multiple typed and untyped forms. |
| AC2 | An ordinary configured URL can reach Review or be assessed as other. A configured port, body-only use, fake sink, shadowed config binding, unrelated secret, overridden default and incompatible branch produce no confirmed exposure. | `TestConfiguredSecretLoggingControls`. Assert absence where source, role or binding is absent and a blocker where evidence is incomplete. |
| AC3 | Explicit authentication-header credentials reach error or structured logs. Verified masking or hostname-only output is protected for its stated claim. Unresolved transforms stay Review even with a vulnerable stub answer. | Paired fixtures in `TestConfiguredSecretLogging` and `TestConfiguredSecretLoggingPolicy`. Include mixed arguments where one disclosed value must survive a protected sibling. |
| AC4 | Existing logging controls retain their outcomes, and one rendered finding links to the source and role evidence as appropriate across JSON, HTML and SARIF. | Scoped adapter, judge, pipeline and report suites. Compare request bytes for unrelated families. |
| AC5 | The route-reachable log at `lib/webhook.ts:40` has a reviewable source-to-role-to-log chain, including the default and the outbound destination. Any unresolved role or transform is explicit. | Offline run at the plan's pin after the generic fixtures. Log the number of invocation contexts, candidate states and the representative record. |

## Execution, done and halt conditions

Start with the failing Node helper-default fixture in `TestConfiguredSecretLogging`. Inventory
configuration sources and roles in scanner records before extending a role. Add the shared
provenance fact, then join Node sources to roles and emissions, then apply the same record shape to
Python and PHP. Add the policy and report checks before sample verification. Characterize any origin
changes also consumed by [outbound reporting](02-outbound-destination-reporting.md).

Complete this slice when AC1–AC5 and the shared offline checks pass, each proposed result category has
a stubbed policy test, and the product docs describe the supported forms. Halt for a safe control
confirmed as vulnerable, a cross-invocation join, or a role requiring target-specific rules.
For paid calibration, use changed positive and paired safe records first. Save the request previews
and obtain authorization before sending them. Keep the paid outcome pending until it is measured.

## Implementation session prompt

Implement 01 in `fix-juiceshop-gaps`. Read this contract and the shared plan. Capture the offline
baseline and begin with the helper-default fixture. Verify positive and safe cases in all three
adapters and append the results to the shared run log.

## Implementation and review change log

No implementation changes recorded.
