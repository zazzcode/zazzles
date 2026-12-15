# Declared logging privacy checks

## Scope

Ship the Code Scan producer and saved-run validation on the first branch.
Build on [coverage and claims](04-coverage-and-claims.md#evidence-contract)
and the existing [logging bindings](../../../../docs/scan/analysis/sensitive-data-logging.md).
The Agent reader and verification tests belong in a separate dependent change.

Accept a declared `logging_privacy` check with a stable ID, an exact HTTP
selector with a registration file, a bounded set of protected input field
keys and an approved single-argument event. A PHP file registration uses the
explicit `FILE` selector method. The check applies to one selected invocation.
Do not infer credential or personal-data roles from keys, generate new
vulnerability findings or change ordinary logging detection and judgment.

## Evidence and acceptance

- Use existing logger resolution in JavaScript and TypeScript, Python and
  PHP. A direct original operation must retain the bound logger, actual
  arguments and exact protected input provenance. Attach matching existing
  logging observations to the declared check where independently supported.
  An opaque declared field needs no sensitivity hint to establish an
  observed transfer. Keep any independent sensitivity or backend role
  judgment separate.
- The candidate needs one explicitly witnessed direct event at the selected
  caller. Require the approved literal as the sole argument. Dynamic,
  extra, duplicate, conditional, unbound or missing operations cannot
  establish the fixed event. Keep middleware and downstream destination
  uncertainty visible. Scope completion to the positive direct operation.
- Each completed row must join the declared policy, caller, operation and
  witness. A witnessed constant event can support an observed check with no
  vulnerability use. Reject bare zero and inconsistent saved references.
  Preserve unrelated uses, checks, findings and no-check output.
- Start with saved-run CLI tests against benign synthetic fixtures. Exercise
  the original and fixed operations across all three runners, plus missing,
  ambiguous, shadowed, conditional and extra-argument controls, malformed
  declarations and tampered coverage. Compare first failure and unchanged
  rerun. Run offline package and saved-run validation tests.

## Implementation and review change log

The login remediation pilot exposed a gap between observing the old logging
operation and proving the fixed direct event. The owner selected a bounded,
opt-in Code Scan check and an independently reviewed Agent follow-up.
