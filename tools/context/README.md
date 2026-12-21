# Local context checks

Run these tools from the physical root of the assigned Zazzles checkout. The Go CLI works
offline without Claude Code, Codex, Antigravity, gopls or QMD. It never launches a client,
installs tools or stores a transcript.

## Verify the checkout

```sh
go run ./tools/context doctor --json
```

The version 1 local result contains `root`, `key`, `branch`, `head` and `module`. Compare the
root with the assignment before work. An automation with a known physical absolute path can
enforce that match with `doctor --json --root "$assigned_root"`. Supplying the current directory
as the expected root would defeat that independent check.

The resolver checks the linked Git directory in both directions, the common sibling `.bare`,
the Git worktree registry and the root module. A detached checkout, symlink alias, mismatched
root or Go workspace spanning other checkouts fails closed. A local `go.work` can select
the root alone. Keep the output private because it includes the local path.

The key identifies a root and its private Git directory. It stays fixed across a branch
switch. It says nothing about freshness or dirty files. Future cache consumers must compare
the original paths before reuse and independently verify the current files.

## Normalize one completed run

Use fresh, single-turn client output on standard input. These offline examples use synthetic
counts. They do not invoke paid services.

```sh
printf '%s\n' '{"type":"turn.completed","usage":{"input_tokens":1000,"cached_input_tokens":700,"output_tokens":11}}' |
  go run ./tools/context usage codex
printf '%s\n' '{"type":"result","subtype":"success","is_error":false,"usage":{"input_tokens":200,"cache_creation_input_tokens":100,"cache_read_input_tokens":700,"output_tokens":11}}' |
  go run ./tools/context usage claude
```

Both yield 1,000 total input, 700 cache reads, 300 non-read input and 11 output tokens.
The Claude result also includes 100 writes. The output schema uses `version`, `client`,
`total_input`, `cache_reads`, `non_read_input`, `output` and optional `cache_writes`.
Counts must fit nonnegative signed 64-bit integers. Zero is valid. An absent optional write
count remains absent.

- Codex expects the JSON event stream from `codex exec --json`. Use the one successful
  `turn.completed` record. Cached input is already included. Keep reported writes separate.
- Claude Code expects one successful result from `claude -p --output-format json`. Input,
  creation and read counts are disjoint. The result's per-model breakdown is redundant.
- Antigravity measurements remain pending until an installed surface exposes a verified
  per-run schema. Do not convert context occupancy or quota into token counts.

When collecting an authorized run, check the producer and parser exit statuses. On failure
record an unsuccessful attempt and no invented counters. Store only the normalized numbers and
reviewed metadata from the [measurement protocol](../../.zazz/proposals/agent-context-tools.md#collect-usage-without-keeping-conversations).
Keep the task key outside the search corpus. Repeat a smoke task and reconcile the displayed
totals before accepting a new client version. The helper does not grade answers or combine runs.

The compiled command exits 0 on success, 2 for invalid arguments, scope or input, and 3 on
output failure. `go run` can wrap a nonzero exit code. Build a binary to check exact exit
statuses. Run `go test -race ./tools/context/...` for the offline checks.
