# Resume safely

Read `status RUN HEAD` using the retained head. If a response was lost, inspect
`status RUN` read-only. Compare the SHA-256 of the eight-digit sequence file
(e.g. `00000003.json`) with the independently retained Head for that sequence.
Only adopt a newer head after replay and after confirming the intervening actions. A missing tool, key, permission or evidence holds the affected action.
Preserve unrelated edits and continue disjoint work.

| Observation | Next action |
|---|---|
| Installer reports mode `0600` for an ignore file or `bundle.json` | Preserve the original permissions. Make a new clone under `umask 022`. |
| Installer lists conflicting managed paths, or a conflict in `.zazzles/.gitignore` | Move or delete each listed file, then run the same command again. Keep an edit you need outside the managed paths. Never edit `.zazzles/bundle.json`. |
| Installer cannot verify an archived file | Delete `.zazzles/install-state/` and `.zazzles/bin/`, then install. There is no rollback bundle after this. |
| Installer says that Git tracks private installer paths | Do not run them. Remove them with `git rm`, commit, then install again. |
| Rejected design or plan | Repair the named issue. Keep prior review counts. Escalate at the cap. |
| Claim recorded | Independent verifier inspects the private ref with `observe`. Never repeat a write on a missing response. |
| No ref after executor stopped | Verifier records `absent` with stopping evidence. Supply a new trial. |
| Verified group conflicts with another plan | Reviewer can use `reopen` before finish, starting with dependents. Reopening cancels pending dependent reviews and approvals. Regroup and repeat review. |
| Failed candidate | Verifier records `failed` and evidence. Choose a different approach on the pinned base. |
| Policy, environment, tool or base changed | Preserve the old run and reconcile claims. Start a new pinned run and repeat review and checks. |
| A layer grew past its plan, or a head has 100 or more counted files before its draft is opened or reviewed | Re-plan the remaining work first. As a last resort, [slice the oversized layer](stack.md#slice-an-oversized-layer) and record the planning miss. |
| Alternatives exhausted | Record a technical blocker with failed trials, owner, next action and retry trigger. Preserve exposure. |
| Human decision outstanding | Leave approval pending and continue independent work. |

After combined local verification, bind a draft packet to the exact head, body,
destination and paths. Require independent review and separate owner authority.
Preflight only advises on complete saved host observations. Re-read after interruption.
Live publication is external. Never merge or close a pull request.
