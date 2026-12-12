# Dependency automation pass

Start with [operator setup](operator.md). Use the trusted helper in a private run
directory. Run each step only after its prerequisites succeed. Read JSON from
stdout only on exit zero. A rejected command supplies no replacement evidence.

## Establish the objective

1. Validate the approved baseline with `native-candidate workflow audit-intake --input INTAKE_EVIDENCE.json`.
   Reconcile the original all-scope associations against the finding ledger and
   require production coverage. Use the saved bundle manifest digest from intake.
2. Initialize a new authorized run once. On resume use
   `native-candidate workflow status --run RUN --pin PIN`. Check the trusted head.
   Select among `items[].next_action` values. The status order is for display.
3. Compute the reviewed bounded selection with `workflow audit-objective`. Pass
   the resulting keys and ID, exact baseline side ID, bundle and objective paths
   and manifest pin to `workflow audit-relationships`. Commands prefixed with
   `workflow` here use the same `native-candidate` executable.

## Evaluate a parent route

Read each declaration by ecosystem, project, manifest and package. Compare
`projected_copies` with `reachable_copies`. A path shows that a parent reaches a
copy. A projected copy is an Audit prediction. Read the complete
`recommendation_id` entry in the baseline remediation companion and trial all
its actions, including required resolution and refresh steps. Never substitute
the ordered plan summary. Without a recommendation keep the effect unknown. Neither answers whether the
candidate worked. A shared child may appear under two declarations. Count that
child once in the objective and inspect every controlling path.

For example, if a release projects two of three reachable copies, trial that release
against the first two and keep the third eligible for its own route. Compare a
direct fix and a supported newer release where migration effort is comparable.
Use [strategy selection](strategies.md). Map copy targets to reviewed finding IDs
before setting `covers_findings`. The controller checks grouped eligibility.
An unmapped target still requires a trial or an evidenced blocker.

## Advance one action

- Prepare a plan, baseline and independent reviews. For retained alternatives run
  `workflow native-proposal` and keep failures. A caller change opens
  [migration](strategies/migration.md). Address coverage gaps and approval first.
- Sign and record each authorized event against the current head. For dispatch,
  submit the signed event to `workflow native-apply` as described in operator setup.
  If status says `resolve`, inspect the previous effect before retrying.
- Capture and qualify candidate intake. Run `workflow audit-compare` with both sides
  and the same reviewed objective. Save every part of the returned receipt.
  Read `verified_target_count` and `verified_outside_projection` per declaration.
  Count shared targets once using the combined receipt. Do not attribute an
  incidental clearance to one edit. Reject missing targets, new associations, incomplete coverage and failed behavior
  checks. A nonzero exit leaves the item open. Follow [recovery](strategies/recovery.md).
- Require independent verification of all grouped findings, including any shared
  children. Recheck on the final integrated tree. Only a finalized dependency
  report with `outcome` equal to `verified` closes this lane. Hand off the exact
  tree and incidental code findings to the [Code Scan loop](code-scan-loop.md)
  when requested.
