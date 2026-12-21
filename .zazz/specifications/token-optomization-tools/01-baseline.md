# 01 · Establish worktree identity and a trustworthy baseline

**Branch** `token-tools-baseline` · **Deliverable** A read-only workspace check, an offline
usage parser and a scored baseline (A) for each client. No navigation or indexing changes.

Read [the stack contract and gates](README.md#verification-and-handoff),
[worktree setup](../../docs/worktree-setup.md#required-model),
[the usage protocol](../../proposals/agent-context-tools.md#collect-usage-without-keeping-conversations)
and [Go package layout](../../standards/code-structure.md#1-package-layout).

## Execution and decisions

1. Freeze the [task set](../../proposals/agent-context-tools.md#controlled-comparison), revision,
   prompt IDs, expected paths and facts, client versions, model settings and existing tool access
   before changing any client. Keep the score key outside the searchable corpus. Record any
   already enabled Go tools. Never silently disable an existing user integration.
2. Add `tools/context/` with a Go CLI, a root resolver and independent usage decoders. Separate
   command execution from parsing so tests can inject Git, Go and client outputs. Verify real
   paths against the registered sibling worktree, private Git directory, common Git directory,
   assigned root and root Go module. Reject a Go workspace spanning checkouts.
3. Derive the key from canonical root and per-worktree Git directory with an unambiguous
   encoding. Compare both original fields on reuse. Keep branch and HEAD as changing metadata.
   The helper cannot create a checkout, change branch, read credentials or start an agent.
4. Add `usage codex` and `usage claude` reading one run from standard input. Only a validated
   terminal result yields a version 1 record. Required fields are client, total input, cache
   reads, non-read input and output. Preserve known writes separately. Keep wall time, trial
   condition, task ID and outcome in the caller's private ledger. Reject missing mandatory
   fields, duplicate totals, invalid numeric ranges and truncated records.
5. Dry-run the parser with synthetic fixtures. When live usage is authorized, run one fresh
   task in each client and reconcile with its displayed totals before collecting A. Track
   failures as attempts. Avoid storing transcripts. Record Claude Code, Codex and Antigravity separately, including the exact surface.
   For Antigravity first verify the installed client's usage schema with a sanitized fixture.
   Until per-task input, cache and output can be reconciled, mark numerical A pending and use
   only qualitative observations. Never feed an unknown format to another client's decoder.
   An unavailable client does not block independent checks of the others.

## Tests and acceptance

- **Identity.** Table tests cover two roots at one SHA, a switch at one root, symlink escape,
  a bare parent and a mismatched module. Two roots yield different keys. A switch keeps the
  key and changes metadata. Invalid roots produce exit 2 with no usable record.
- **Accounting.** A Codex terminal record with 1,000 input and 700 cached yields 1,000 total
  and 300 non-read. A Claude result with 200 fresh, 100 writes and 700 reads yields the same
  totals. Repeated intermediate events never add tokens. Test unknown schema, zero usage,
  overflow, failed turns, missing counters and a synthetic secret in free text.
- **Isolation.** No output or logs contain prompts, tool bodies, environment values or absolute
  paths in the usage record. Local `doctor` alone shows the verified root. Invalid usage exits 2.
- **Evidence.** Run the shared Go gates and `go run ./tools/context doctor --json`.
  Save the selected baseline counts and grades by client. A tested parser can land independently,
  but no client enters the B comparison until its A record is valid.

## Implementation prompt and stop rule

Implement the resolver and parsers first. Keep all application paths and agent startup rules
unchanged. Stop measurement if client totals disagree. Report the failing fixture and correct
the accounting before scoring. Roll back by discontinuing the optional helper. No configuration
restoration is needed.

## Implementation and review change log

2026-12-21 · Added the [offline command and examples](../../../tools/context/README.md).
The optional `doctor --json --root` argument compares an independently supplied physical root
with the working directory. The default command reports the verified checkout for manual
comparison. Version 1 emits only normalized counters for Claude Code and Codex. Live scores
and the Antigravity usage format remain unverified. Keep each client's B comparison pending
until its own A records reconcile.
