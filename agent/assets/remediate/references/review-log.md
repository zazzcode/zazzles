# Review log

[Code Scan handoff](sources.md#limit-attempts-and-report-to-the-owner)

The rules are in the handoff. This card shows the commands. Run them from the target root as
`./.zazzles/bin/remediate review COMMAND DIR REQUEST.json`; `review schema` prints every request and log line.

## The directory

- The lead decides `DIR` once per application and gives every agent the same absolute path, also in other worktrees
  or clones. The default is `.zazzles/runs/review` in the lead's checkout. Git ignores it, so a fresh clone does not
  have it. On a new machine, restore the whole directory at the same absolute path before any agent starts: the first
  line names the log's ID and directory, and a copy used from another directory is an error.
- `DIR` is private (mode `0700`). It keeps the operation's lines while their file is unchanged, the protective lines
  you record, and copies of the files named at `start`, under content digests that no scanner reads. `.env`, key and
  certificate files are never copied.
- Never edit or delete a file in `DIR`. A damaged log stops every command; ask the owner.

## Requests

Every request has `"schema": "zazzles.agent.review/v1"`. Item requests name a saved `scan-packet` response as an
absolute `packet` path and its `work_ids`. `application` is the absolute directory the packet's paths are relative to.
`by` names `role` (`engineer`, `verifier` or `owner`), `branch`, the full `commit` and a `name`, so that a verifier can
be told apart from the engineer.

| Command | Request members besides the item | Result |
| --- | --- | --- |
| `init` | `reason`: `first_log` or `previous_log_lost`; `by` | The log, never over an existing one |
| `check` | `application`; `failing_tests` with `by`; to decide a `possible` match, `continues` with an item or `different: true` with a `reason`, and `by` | For each item: `match`, `item`, `failed`, `attempts_left`, `next` and `reasons` |
| `start` | `application`; `files`: every file the attempt edits; `approach`; `by` | `attempt_id`, each file's `copy` and each item's `attempt` of `limit` |
| `finish` | `result`: `passed` or `failed`; `attempt` with `changed`, `approach` and `test`; `by` | `failed`, `limit` and `stop` for each item |
| `record` | `application`, `by` and one of `outcome`, `note` (`strategy_gap`) or `verified` (`agrees`, `reason`) | The line number |
| `answer` | `decision`: `change`, `leave` or `more_attempts`; the owner's `words`; `entered_by`; `by` with role `owner`. `scope: "log"` without items answers the lost-log question for every item | Attempts left |
| `report` | `packets`: each a `packet` with optional `work_ids`; a later packet is the newer one | `DIR/REPORT.md` and the totals |

An `outcome` has `outcome` and `reachable`, what an attacker can still do or "nothing found". `repaired` adds
`still_reported`; `repaired` and `no_change` add `evidence` (`lines` with `file` and `text`, `tests`, `inputs`) and
`callers`, each with `reach` `no` and its `evidence`. `needs_owner` adds `question`, one to three `options` and a
`recommendation`. The tool checks what it is told; the verifier compares it with the code.

`change` and `more_attempts` are accepted only while the item waits for the owner. A later attempt, a rejection or a
failing pinning test supersedes an outcome and its verification.

## Examples

```json
{"schema": "zazzles.agent.review/v1", "packet": "/work/run-4/packet.json", "work_ids": ["sc-0f3a"],
 "result": "failed", "attempt": {"changed": "src/files.js", "approach": "Resolve the name inside the upload folder",
 "test": "refuses a name with two dots"},
 "by": {"role": "engineer", "name": "engineer 2", "branch": "fix/file-names", "commit": "4e1c0a8d2b7f9e6a5c3d1b0f8e7a6d5c4b3a2f1e"}}
```

```json
{"schema": "zazzles.agent.review/v1", "packet": "/work/run-4/packet.json", "work_ids": ["sc-0f3a"],
 "application": "/work/app", "outcome": {"outcome": "repaired", "still_reported": false, "reachable": "nothing found",
 "evidence": {"lines": [{"file": "src/files.js", "text": "if (!inside(root, full)) throw new Error('outside');"}],
 "tests": ["refuses a name with two dots"], "inputs": ["../secret"]},
 "callers": [{"caller": "GET /files", "reach": "no", "evidence": "only the caller's own folder is read"}]},
 "by": {"role": "engineer", "name": "engineer 2", "branch": "fix/file-names", "commit": "4e1c0a8d2b7f9e6a5c3d1b0f8e7a6d5c4b3a2f1e"}}
```

## Undo a failed attempt

- Undo only this item's own changes. A neighbor's change in the same file stays.
- Compare each file with the copy that the start of the failed attempt took. After the third failure, compare with
  the copy of the item's first start and keep what is proven.
- Removing a protection for a negative control needs no `start` when it is restored in the same step.

## Matches and next

- `same`: the finding ID is in the log. `new`: nothing earlier is like it. `possible`: earlier items of the same kind
  on the same entry or file are listed under `candidates`. Compare the code, then repeat `check` with `continues` or
  with `different` and a reason. `start` waits for that decision.
- An earlier item whose first entry is another finding of the same scan is another item; `check` lists it under
  `excluded` and says so in `decided_by`. A wrong `continues` is undone with `corrects`, `different` and a reason; the
  new item keeps the failed attempts. The report lists every decision.
- `next` is `work`, `skip` or `recheck`, with the reasons.

## After a crash

- An attempt without `finish` blocks every agent. The lead ends an abandoned one with `finish` and `failed`.
- "Written but the head is not" means the line counts; the next command completes the head.
- An unfinished last line that no command reported is removed by the next command, which says so.
