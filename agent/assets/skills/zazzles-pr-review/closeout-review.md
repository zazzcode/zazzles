# Closeout review

Review the whole run, not one item. Use the first input findings, the first saved plan, the
current plan, the closeout report, the final audit and functional evidence, and the objective the
committer recorded. Work from the evidence. Do not take the report's totals as given.

- **Objective.** Restate the objective and success condition. Decide `met`, `partial` or `unmet`
  from the final native audit in both scopes, the same-scope enriched audit and the functional
  checks. Passing work items do not make an objective met. A passing functional suite with a
  required finding still installed is `partial` or `unmet`.
- **Inventory.** Count the original records yourself and confirm each has exactly one
  disposition: `fixed`, `partially fixed`, `blocked with evidence`, `open`, `deferred by scope` or
  `newly introduced`. Sample records in each disposition against the final lockfile, and check
  every critical and high one.
- **Paths.** For each `fixed` record confirm that no installed copy remains at an affected
  version, including nested, bundled and aliased copies. For each `partially fixed` record
  confirm that the remaining paths and controlling parents are right.
- **Blocked or open.** A record is `blocked with evidence` only when an investigation or attempt
  is cited and supports it. Otherwise it is `open`. Check that candidates examined are separate
  from those not examined, and that each residual at or above the objective's severity has an
  owner and acceptance check, or names the missing evidence or decision.
- **Comparisons.** Check the same scope, project, lockfile coverage and options before and
  after. Reconcile counts by unit. Check for findings present now and absent at the start.
- **Coverage.** Check that runtime, service and image or operating-system surfaces are reported
  separately and that an uncovered surface says `coverage unknown`.
- **Plan and authority.** Compare the first saved plan with what was done: which parent groups
  were investigated, which tests actually ran, and who decided each checkpoint. Report any
  publication without the start request's draft grant or the committer's own later answer as `blocking`.

Write only the assigned `.zazzles/runs/<run-id>/closeout-review-<n>.md` report.
