# Review log

[Code Scan handoff](sources.md#limit-attempts-and-report-to-the-owner)

The rules are in the handoff. This card shows the commands. Run them from the target root as
`./.zazzles/bin/remediate review COMMAND DIR REQUEST.json`; `review schema` prints every request and log line.

## The directory

- The lead decides `DIR` once per application and gives every agent the same absolute path, also in other worktrees
  or clones. The default is `.zazzles/runs/review` in the lead's checkout. Git ignores it, so a fresh clone does not
  have it. On a new machine, restore the whole directory before any agent starts.
- `DIR` is private (mode `0700`) and holds copies of application files. Keep it like the packet.
- Never edit or delete a file in `DIR`. A damaged log stops every command; ask the owner.

## Requests

Every request has `"schema": "zazzles.agent.review/v1"`. Item requests name a saved `scan-packet` response as an
absolute `packet` path and its `work_ids`. `application` is the absolute directory the packet's paths are relative to.
`by` names `role` (`engineer`, `verifier` or `owner`), `branch` and the full `commit`.

| Command | Request members besides the item | Result |
| --- | --- | --- |
| `init` | `reason`: `first_log` or `previous_log_lost`; `by` | The log, never over an existing one |
| `check` | `application`; optional `failing_tests`; to decide a `possible` match, `continues` with an item or `different: true` with a `reason`, and `by` | For each item: `match`, `item`, `failed`, `attempts_left`, `next` and `reasons` |
| `start` | `application`; `files` to copy before the edit; `approach`; `by` | `attempt_id`, the `copies` directory and each item's `attempt` of `limit` |
| `finish` | `result`: `passed` or `failed`; `attempt` with `changed`, `approach` and `test`; `by` | `failed`, `limit` and `stop` for each item |
| `record` | `application`, `by` and one of `outcome`, `note` (`strategy_gap`) or `verified` (`agrees`, `reason`) | The line number |
| `answer` | `decision`: `change`, `leave` or `more_attempts`; the owner's `words`; `entered_by`; `by` with role `owner` | Attempts left |
| `report` | `packets`: each a `packet` with optional `work_ids` | `DIR/REPORT.md` and the totals |

An `outcome` has `outcome` and `reachable`, what an attacker can still do or "nothing found". `repaired` adds
`still_reported`; `repaired` and `no_change` add `evidence` (`lines` with `file` and `text`, `tests`, `inputs`) and
`callers`, each with `reach` `no` and its `evidence`. `needs_owner` adds `question`, one to three `options` and a
`recommendation`. The tool refuses `repaired` and `no_change` with an open or missing reach answer; it checks what it
is told, and the verifier compares it with the code.

## Example

```json
{"schema": "zazzles.agent.review/v1", "packet": "/work/run-4/packet.json", "work_ids": ["sc-0f3a"],
 "application": "/work/app", "files": ["src/files.js"], "approach": "Resolve the name inside the upload folder",
 "by": {"role": "engineer", "branch": "fix/file-names", "commit": "4e1c0a8d2b7f9e6a5c3d1b0f8e7a6d5c4b3a2f1e"}}
```

This `start` copies `src/files.js` into `DIR/copies/` and returns `{"attempt_id": 12, "items": [{"attempt": 1,
"limit": 3, ...}]}`. Edit, test, then `finish` with `passed` or `failed`, and `record` the outcome.

## Matches and next

- `same`: the finding ID is in the log. `new`: nothing earlier is like it. `possible`: earlier items of the same kind
  on the same entry or file are listed under `candidates`. Compare the code, then repeat `check` with `continues` or
  with `different` and a reason. `start` waits for that decision. The report lists every `different`.
- `next` is `work`, `skip` or `recheck`, with the reasons.

## After a crash

- An attempt without `finish` blocks every agent. The lead ends an abandoned one with `finish` and `failed`.
- "Written but the head is not" means the line counts; the next command completes the head.
- Files under `DIR/copies/` that no `start` line names are left from a `start` that did not finish.
