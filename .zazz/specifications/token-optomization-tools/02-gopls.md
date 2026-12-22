# 02 · Verify direct Go language-server navigation

**Branch** `token-tools-gopls`. The owner selected direct LSP for Go navigation.
Use the [setup guide](../../docs/gopls-setup.md), [worktree checks](../../docs/agent-tool-integrations.md#worktree-checks-for-go-sessions)
and [live baseline](01b-live-baselines.md) ([PR #438](https://github.com/zazzcode/zazzles/pull/438),
pending integration). The [routing trial](02b-go-routing.md) owns the focused follow-up.

## Execution and decisions

1. Check the assigned physical worktree, revision and module with `doctor` and
   `go env GOMOD GOWORK`. Record Go and gopls versions. Use the pinned install in
   the guide only when necessary. Keep executable paths and caches out of Git.
2. Use Claude Code's official Go LSP plugin. Codex uses the gopls command-line
   client to call language-server methods directly. In Antigravity verify agent-side
   LSP or use the same local commands if terminal access is available. Avoid duplicate
   indexes and shared working directories. Protect unrelated user settings.
3. Test each client independently at the assigned root. Record the call, outcome and
   returned source locations. CLI checks by an operator cannot verify agent behavior.
   The owner limited live sessions to Codex. Keep Claude and Antigravity pending.
4. Compare only matching tasks and settings. Distinguish correctness and observed
   tool use from savings. Keep Go navigation fixed before measuring document lookup.

## Tests and acceptance

- Resolve both [canonical](../../../scan/cmd/scan/main.go) and
  [compatibility](../../../cmd/scan/main.go) commands to [the shared implementation](../../../scan/cli/main.go).
  Verify references to `VerifyDiscovery` include all five [Node test calls](../../../scan/internal/langjs/node_discovery_test.go).
  Use the commands in the guide. Verify hover where supported and saved-file diagnostics.
- Reject a wrong root. On a missing tool or package load error verify the bounded
  fallback. Keep diagnostics unrelated to the assignment out of the change.
- Run [shared checks](README.md#verification-and-handoff) including docguard and
  the stage Markdown linter. Preserve application code and Phase 01 accounting.

## Verification record

The earlier six-task Codex screen used `c39e3ac5`. Both conditions scored 6/6. The
two Go tasks missed the proposed 15% median input saving and used more non-read
input overall. Complete call counts and paired warm timings were unavailable.
That screen cannot establish savings for the new direct path. Keep the historical
measurements separate. The official Claude plugin is enabled. No live Claude or
Antigravity model calls were made.

## Implementation prompt and stop rule

Follow the client guide and verify real navigation before repeating a comparison.
Record failures, preserve the scoped fallback and stop on a different checkout.
Use the guide's rollback steps if a trial regresses. Leave document and graph
search unchanged.
