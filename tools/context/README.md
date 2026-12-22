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
the root alone. Local replacements in either Go file must resolve inside this checkout,
including through symlinks. Keep the output private because it includes the local path.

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
count remains absent. Unknown fields inside terminal usage cause rejection until the schema
has been reviewed. Unrelated client metadata never appears in a usage record.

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

## Record one Sol baseline attempt

For [Phase 01B](../../.zazz/specifications/token-optomization-tools/01b-live-baselines.md),
run only Codex CLI with `--model gpt-6.2-sol -c 'model_reasoning_effort="medium"'`,
`--no-subagents --sandbox read-only --ephemeral --json`. Before and after every run, use
`doctor` to verify the assigned root, compare `git rev-parse HEAD` with the pinned commit
and require empty `git status --porcelain` output. Stop on any mismatch.
Review the final answer in memory and compare the single terminal usage
with the helper output before retaining the record. The example below uses synthetic data.

```sh
printf '%s\n' '{"type":"turn.completed","usage":{"input_tokens":1000,"cached_input_tokens":700,"output_tokens":11}}' |
  go run ./tools/context collect -task G1 -revision "$(git rev-parse HEAD)" -cli 0.179.0 \
    -model gpt-6.2-sol -effort medium -ms 1200 -exit 0 -grade pass
```

Supply each option once with a separate value. Use the actual producer version, elapsed
milliseconds and exit code. Both numbers use decimal notation. The reviewer supplies
`pass` or `fail` on exit 0. Both retain usage. For a nonzero exit use `error` with empty
stdin and retain the attempt without counts. Unknown settings or malformed successful
streams yield no record. Keep one private JSON line per attempt in the ignored worktree
directory `.zazz/ephemeral/`. Each record has a random ID and condition A. Use G1 once for
the initial check and keep it if verified, then G2, M1, M2, X1 and X2 once each.

## Reference for future client comparisons

Live client calls can consume account quota. For an authorized trial use one new session
per task in the assigned checkout. Verify the source revision, client version, model, effort,
existing tools and read-only permissions. Leave those settings fixed for the paired comparison.
Start with the same question in each client, for example “Find both scan command entry points
and their shared implementation. Cite paths and lines. Read only.”

| Client | Producer for one authorized task | Validation |
| --- | --- | --- |
| [Codex CLI](https://developers.openai.com/codex/noninteractive) | `codex exec --sandbox read-only --ephemeral --json "$prompt"` | Check the single completed turn against `usage codex`. |
| [Claude Code](https://code.claude.com/docs/en/headless) | `claude -p "$prompt" --output-format json` with read-only tool permissions | Check the successful result against `usage claude`. |
| [Antigravity CLI](https://antigravity.google/docs/cli/headless/) | `agy -p "$prompt" --output-format json` in a read-only project | Inspect the single successful turn's usage and verify input, cache reads, output, thinking and total against the installed version. No decoder here yet. |

Review the answer and terminal counters in memory before discarding the raw stream. Piping
straight into the parser is useful for a smoke check but discards the answer needed for grading.
Record pass or fail, elapsed time, retries and the counters under the same anonymous task ID.
Desktop results and CLI results are separate observations. Do not replace a missing desktop
measurement with a CLI number. Run the [controlled task set](../../.zazz/proposals/agent-context-tools.md#controlled-comparison)
only after the smoke result reconciles. A missing or rejected count leaves the client pending.
