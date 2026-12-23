# Review log

[Code Scan handoff](sources.md#limit-attempts-and-report-to-the-owner)

The rules are in the handoff. This card shows the commands. Run them from the target root as
`./.zazzles/bin/remediate review COMMAND DIR REQUEST.json`; `review schema` prints every request and log line.

## The directory

- The lead decides `DIR` once per application and gives every agent the same absolute path, also in other worktrees
  or clones. The default is `.zazzles/runs/review` in the lead's checkout. Git ignores it, so a fresh clone does not
  have it. On a new machine, restore the whole directory before any agent starts.
- `DIR` is private (mode `0700`). It keeps the operation's lines while their file is unchanged, the protective lines
  you record, and copies of the files named at `start`, under content digests that no scanner reads. `.env`, key and
  certificate files are never copied.
- Never edit or delete a file in `DIR`. A damaged log stops every command: treat it like a [missing one](sources.md#limit-attempts-and-report-to-the-owner).

## Requests

Every request has `"schema": "zazzles.agent.review/v1"`. Item requests name a saved `scan-packet` response as an
absolute `packet` path and its `work_ids`. Packet v1 and v2 are accepted; only `packets` are items, never context.
`application` is the absolute directory the packet's paths are relative to. `by` names `role` (`engineer`, `verifier`
or `owner`), `branch`, the full `commit` and a `name`, so that a verifier can be told apart from the engineer.

| Command | Request members besides the item | Result |
| --- | --- | --- |
| `init` | `reason`: `first_log` or `previous_log_lost`; `by` | The log, never over an existing one |
| `check` | `application`; `failing_tests` with `by`; to decide a `possible` match, `continues` with an item or `different: true` with a `reason`, and `by` | For each item: `match`, `item`, `failed`, `attempts_left`, `next`, `reasons`, `outcome_seq` and `attempt_files` |
| `start` | `application`; `files`: every file the attempt edits; `approach`; `by` | `attempt_id`, each file's `copy` and each item's `attempt` of `limit` |
| `finish` | `result`: `passed` or `failed`; `attempt` with `changed`, `approach` and `test`; `by` | `failed`, `limit` and `stop` for each item |
| `record` | `application`, `by` and one of `outcome`, `note` (`strategy_gap`) or `verified` (`agrees`, `reason`, `outcome_seq`, optional `unlisted_files`) | The line number |
| `answer` | `decision`: `change`, `leave` or `more_attempts`; the owner's `words`; `entered_by`; `by` with role `owner` | Attempts left |
| `report` | `packets`: each a `packet` with optional `work_ids`; a later packet is the newer one | `DIR/REPORT.md` and the totals |

An `outcome` has `outcome` and `reachable`, what an attacker can still do or "nothing found". `repaired` adds
`still_reported`; `repaired` and `no_change` add `evidence` (`lines` with `file` and `text`, `tests`, `inputs`) and
`callers`, each with `reach` `no` and its `evidence`. `needs_owner` adds `question`, one to three `options` and a
`recommendation`. The tool checks what it is told; the verifier compares it with the code.

`change` and `more_attempts` are accepted only while the item waits for the owner. A later attempt, a rejection or a
failing pinning test supersedes an outcome; a claim recorded again after a rejection stays open until accepted.

## Examples

The lead creates the log once with `init` (role `engineer`, or `owner`); an engineer then starts an attempt:

```json
{"schema": "zazzles.agent.review/v1", "reason": "first_log", "by": {"role": "engineer", "name": "lead", "branch": "fix/file-names", "commit": "4e1c0a8d2b7f9e6a5c3d1b0f8e7a6d5c4b3a2f1e"}}
```

```json
{"schema": "zazzles.agent.review/v1", "packet": "/work/run-4/packet.json", "work_ids": ["sc-0f3a"],
 "application": "/work/app", "files": ["src/files.js"], "approach": "Resolve the name inside the upload folder",
 "by": {"role": "engineer", "name": "engineer 2", "branch": "fix/file-names", "commit": "4e1c0a8d2b7f9e6a5c3d1b0f8e7a6d5c4b3a2f1e"}}
```

```json
{"schema": "zazzles.agent.review/v1", "packet": "/work/run-4/packet.json", "work_ids": ["sc-0f3a"],
 "result": "failed", "attempt": {"changed": "src/files.js", "approach": "Stay inside the folder", "test": "refuses two dots"},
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

The verifier uses the engineer's packet, because a rescan after the repair gives new IDs. It runs `check`, compares
the branch with the base it started from, and records the result for the returned `outcome_seq`, naming any changed
file that `attempt_files` does not hold:

```json
{"schema": "zazzles.agent.review/v1", "packet": "/work/run-4/packet.json", "work_ids": ["sc-0f3a"],
 "application": "/work/app", "verified": {"agrees": false, "reason": "a second caller still reads the parent folder",
 "outcome_seq": 41, "unlisted_files": ["src/routes.js"]},
 "by": {"role": "verifier", "name": "verifier 1", "branch": "fix/file-names", "commit": "4e1c0a8d2b7f9e6a5c3d1b0f8e7a6d5c4b3a2f1e"}}
```

A pinning test that fails is logged by `check`, which reopens the outcome:

```json
{"schema": "zazzles.agent.review/v1", "packet": "/work/run-4/packet.json", "work_ids": ["sc-0f3a"],
 "application": "/work/app", "failing_tests": ["refuses a name with two dots"],
 "by": {"role": "engineer", "name": "engineer 2", "branch": "fix/file-names", "commit": "4e1c0a8d2b7f9e6a5c3d1b0f8e7a6d5c4b3a2f1e"}}
```

## Undo a failed attempt

- Undo only this item's own changes; a neighbor's change in the same file stays. Compare each file with the copy that
  the failed attempt's start took, after the third failure with the item's first one, and keep what is proven.
- Removing a protection for a negative control needs no `start` when it is restored in the same step.

## Matches and next

- `same`: the finding ID is in the log. `new`: nothing earlier is like it. `possible`: earlier items of the same kind
  on the same entry or file are listed under `candidates`. Compare the code, then repeat `check` with `continues` or
  with `different` and a reason. `start` waits for that decision. Settle every `possible` before `report`.
- An earlier item whose first entry is another finding of the same scan is another item: `check` lists it under
  `excluded`, says so in `decided_by`, and the next write logs it. Two findings of one scan at the same operation stay
  `possible` (`same_operation`): they may be one weakness in shared code. Start one repair at a shared place for all
  its items together.

## Rare cases

- **Abandoned attempt.** An attempt without `finish` blocks every agent. The lead ends it with `finish` and `failed`.
- **Crash.** "Written but the head is not" means the line counts. The next command removes an unfinished last line.
- **Wrong `continues`.** Undo it with `corrects`, `different` and a reason; the new item keeps the failed attempts.
- **Moved or restored log.** A log used from another directory is refused until `review move DIR REQUEST.json` with
  `reason` and `by` records the old and new place. While the recorded place still holds the log, the other directory
  is a copy: commands and `move` are refused there; use the original, or move a damaged one away once the
  owner agreed. Restore one copy only and delete the others: two moved copies, or an original that returns, count apart.
- **Lost log.** The owner may answer the lost-log question once with `scope: "log"` and the `packet` of the scan
  asked about: `leave` covers that scan's results, `more_attempts` also later findings, never a scan to be left. A
  new answer for that scan replaces it. Other questions need an answer per item, or one sentence naming several.
- **The old log turns up.** Keep both, stop the Code Scan work and ask in the [overview](behavior.md#start-with-the-overview).
  With the owner's yes, continue the older one, with `review move` if it moved and the newer log's ID in the reason. Never merge their lines.
