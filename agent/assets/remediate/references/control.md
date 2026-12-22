# Control interface

Run the target-local `./.zazzles/bin/remediate` with the following arguments.
Use private storage for inputs and outputs, separate from the journal directory.
Read JSON results, including qualification and holds. A successful command can
describe incomplete evidence.

| Arguments | Purpose |
|---|---|
| `retain DIR FILE` | Store a sanitized artifact by digest in an existing private directory. |
| `inventory REPO SHA BUNDLE` | Generate the combined capture request from the committed Git inventory. |
| `inspect [--require-recommendations] REQUEST [REPO]` | Validate both scopes and report keys, coverage, strategy and associations. Pass `REPO` so a Yarn project's committed settings are read and the saved comparison context is checked against the committed inventory; without it every Yarn project is held and a wrong context shows only at `outcome`. |
| `coverage [--require-recommendations] REPO SHA BUNDLE` | Read one Python or Composer scope. Use the [recommendation check](recommendations.md) at planning and verification checkpoints. |
| `outcome REPO BEFORE AFTER` | Compare both inventory requests, including locked versions, affected copies and holds. |
| `ci PLAN.json OBSERVED.json` | Reconcile [expected and observed CI jobs](ci.md#reconcile-saved-job-evidence). |
| `trials REPO PLAN.json` | Compare saved native manager and targeted trials against one pinned baseline. |
| `stack REPO PLAN` | Check [branch relationships](stack.md) and optional saved draft observations. |
| `discover BEFORE AFTER` | Obtain Audit side IDs from two saved bundles. |
| `objective REQUEST BEFORE_ID` then `pin OBJECTIVE` | Generate and identify the full bounded objective. |
| `relations REQUEST` | Use the pin fields plus before_bundle and objective_file for the parent index. |
| `compare REQUEST` | Add after_bundle and after_id for a reconciled receipt. |
| `keygen NEW_FILE` | Each actor creates their own private seed outside the checkout. Share only the printed public key. |
| `init RUN CONFIG` | Operator creates a private journal. Retain the returned Head externally. |
| `status RUN HEAD` | Recheck replay and inspect State.Items. |
| `act RUN HEAD ACTION` | Supply the role's seed on stdin. Retain each new head. |
| `check RUN HEAD EVIDENCE` | Verifier supplies its seed on stdin for fresh verification or finish. |
| `preflight RUN HEAD HOST` | Inspect a saved host observation without publication. |
| `review COMMAND DIR REQUEST` | Count attempts per Code Scan item and write the owner's report. See the [review log](review-log.md). |

Read [record formats](records.md) when preparing inputs. Never paste a private
seed into a prompt, plan, command argument or event. Verify actor identity outside
the repository before accepting a public key.

## Compare trials

Supply a `baseline` inventory path and a nonempty `trials` array. Each entry
requires a unique `label`, a `kind` of `native` or `targeted`, and a `candidate`
inventory path. Relative paths resolve from the plan directory. Bind each captured
candidate to the same baseline. Each trial needs a distinct full revision.

Optionally supply both `first_draft_utc` and `published_commit`. Use an RFC3339
UTC timestamp at or after baseline capture and the exact candidate revision.
Read `first_draft.source` as `provided`. It describes the supplied observation.
`elapsed_capture_seconds` comes from the bound Audit assessment times.

Review each trial's `outcome` and `outcome.comparison.holds` in label order.
`exclusive_clear_keys` lists exact original associations only that trial
cleared among the supplied trials. A single trial has an empty exclusive list.
Retain native manager proposal counts with their resolver evidence. The
report always returns `complete: false`.
