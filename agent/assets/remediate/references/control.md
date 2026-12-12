# Control interface

Run the target-local `./.zazzles/bin/remediate` with the following arguments.
Use private storage for inputs and outputs, separate from the journal directory.
Read JSON results, including qualification and holds. A successful command can
describe incomplete evidence.

| Arguments | Purpose |
|---|---|
| `retain DIR FILE` | Store a sanitized artifact by digest in an existing private directory. |
| `inventory REPO SHA BUNDLE` | Generate the combined capture request from the committed Git inventory. |
| `inspect REQUEST` | Validate both scopes and report keys, coverage, strategy and associations. |
| `outcome REPO BEFORE AFTER` | Compare both inventory requests, including locked versions, affected copies and holds. |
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

Read [record formats](records.md) when preparing inputs. Never paste a private
seed into a prompt, plan, command argument or event. Verify actor identity outside
the repository before accepting a public key.
