# 03 · Add persistent QMD keyword search in one checkout

**Branch** `token-tools-qmd` · **Deliverable** Explicit, bounded document lookup with automatic
freshness checks and one persistent named index per enrolled root. Begin with the tooling checkout.

Read [the shared contract](README.md#how-the-pieces-fit),
[the identity check](01-baseline.md), [the frozen Go configuration](02-gopls.md) and
[the collection rules](../../proposals/agent-context-tools.md#document-collections).

## Execution and decisions

1. Add a QMD command adapter in `tools/context/`. Pin a tested release in the setup guide.
   Use a fake executable for automated tests. Keep the real binary optional and use keyword
   search only. No embeddings, automatic model downloads, shared Git hooks or auto-pulls.
2. Install the pinned QMD release locally if missing, verify `qmd --version` and each client's
   ability to invoke it, then enroll the assigned pilot checkout. Initialize the named collections
   from the approved paths only after validating scope. Generate a private configuration using the verified workspace key. Enumerate eligible tracked
   Markdown present on disk. Verify canonical paths before reading. Exclude secrets, ephemeral
   logs, proposals, sample reports, fixtures, generated files and symlinks. Test the index
   membership against the allowlist before allowing a search. If scope cannot be enforced
   before ingest, do not index. Keep both configuration and data outside copied checkout files.
3. On startup or first use, resume and every lookup compare membership and content fingerprints
   with the last verified generation. On a change acquire one writer lock per key, recheck,
   reconcile paths and run a single named-index update for the batch. Serialize queries with
   publication and reject stale results after a concurrent change. Keep an invalid marker across
   interruptions. Rebuild only a missing, corrupt or incompatible index.
4. Implement `docs architecture "saved readers"` and other approved collections through the
   same interface in all three clients. Start with three excerpts, up to 20 lines each and 4 KiB
   combined. Include file, heading and line range. Make truncation visible and support explicit
   expansion. Validate every location against disk. Keep required direct reads available.

## Tests and acceptance

| Test | Expected outcome |
| --- | --- |
| Start three clients at once | One initial build. Same key, complete results, no duplicate writer. |
| Switch branches with identical Markdown | Same index, zero QMD updates, refreshed branch metadata. |
| Edit a tracked spec without committing, rename a guide and remove another | One refresh for the batch. New content is visible and old paths are absent. |
| Change root, copy a manifest or return an escaping path | Reject the stale identity or invalid hit before returning text. |
| Kill a writer, change files mid-query or remove QMD | No stale snippets. Exit 3 for unavailable search and direct-file fallback in a verified root. |
| Search for a known current topic and a missing one | Valid bounded citations for the first, an empty success for the second. |

Run the [shared checks](README.md#verification-and-handoff) including race tests. In a live
single-root trial from Claude Code, Codex and Antigravity compare one cold build, a warm no-op and an edited-file lookup with direct
text. Mark any unreachable client pending. Record time, disk bytes, scanned and changed counts separately. Publish no performance
claim from the fake executable. No changes to the baseline parser, client setup or default
agent reading policy belong here.

## Implementation prompt and stop rule

Implement the adapter behind an explicit command. Verify the negative cases before using real
project files. Disable the adapter on excluded content, contamination or stale hits. Retire only
its own failed generation and keep Go navigation available.

## Pilot evidence

The [setup guide](../../docs/context-tools.md) covers the shared command and recovery.
The implementation separates file eligibility in `tools/context/corpus.go` and uses
`lock_unix.go` and `lock_other.go` to isolate OS locking from the portable CLI. The
pilot supports Linux and macOS. Other systems retain the earlier commands.

The local Codex shell ran QMD 2.9.0 with Node 24.21.0 in the tooling checkout
based on `930261f1`. These single observations preceded adding the setup guide.
Times are helper measurements in milliseconds. Disk bytes cover the active cache.

| Lookup | Scanned | Changed | Updates | Refresh | Total | Disk bytes |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| First architecture search | 559 | 559 | 1 | 1,706 | 2,008 | 32,263,276 |
| Repeat | 559 | 0 | 0 | 297 | 611 | 32,263,276 |
| Missing marker | 559 | 0 | 0 | 324 | 848 | 32,263,276 |
| Temporary spec edit | 559 | 1 | 1 | 1,335 | 1,719 | 32,263,301 |
| Restored spec | 559 | 1 | 1 | 1,052 | 1,359 | 32,263,276 |

Direct reads matched the reported ranges. The marker appeared only during the edit.
All nine expanded collection lookups returned current paths without another update.
Synthetic race tests covered simultaneous startup, branch reuse, path changes,
interruption, contamination, corrupt data and a change during search.

Claude Code and Antigravity QMD checks remain pending to preserve client quotas.
No model sessions ran for this phase. These local timings do not measure token
savings. Default reading instructions and the other worktrees remain unchanged.
