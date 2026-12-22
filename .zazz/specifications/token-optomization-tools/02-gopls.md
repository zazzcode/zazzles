# 02 · Verify Go navigation separately in Claude Code, Codex and Antigravity

**Branch** `token-tools-gopls` · **Deliverable** Reproducible local navigation and an A/B
comparison for each client with a valid [live baseline](01b-live-baselines.md)
([PR #438](https://github.com/zazzcode/zazzles/pull/438), pending integration).

The owner selected six GPT-6.2 Sol medium sessions on Codex CLI for this comparison.
Do not spend Claude or Antigravity model quota. Installation, verified agent navigation
and a measured token benefit are separate decisions. Keep the other clients pending
until their agent checks and matched baselines are authorized.

Read [the stack gates](README.md#verification-and-handoff),
[the gopls guide](../../docs/gopls-setup.md) and
[the proposed checks](../../proposals/agent-context-tools.md#acceptance-for-all-three-clients).

## Execution and decisions

1. Locate gopls. If absent or incompatible, install a compatible pinned release using
   `go install golang.org/x/tools/gopls@VERSION` with the selected version. Record `gopls version`, `go version`, `go env GOMOD GOWORK` and the helper's identity
   result in the assigned checkout. Check available client tools before changing anything.
   A globally installed executable is insufficient evidence of a working integration.
2. Update the existing gopls guide's stale Claude example. Use the two scan commands as a
   stable definition test and the discovery verifier as a reference test. Keep registration in
   user settings. Preserve existing integrations and document how to reverse this trial.
3. Preserve working registrations. Install and enable the official Go LSP plugin in Claude
   Code if missing. Register `gopls mcp` in Codex user configuration when absent per the guide.
   In Antigravity verify agent-side Go navigation, adding a local stdio server for `gopls mcp`
   via [the client's MCP settings](https://antigravity.google/docs/mcp/) only when needed.
   Record the prior settings privately, preserve unrelated entries and use no fixed sibling path.
   Restart each client at the assigned root. In Claude verify definition, hover and references.
   Avoid a second server through MCP. In Codex verify the gopls MCP registration, workspace,
   symbol references and diagnostics. Start each client at the correct checkout with no fixed
   shared working directory. Test each independently.
4. Repeat the six A prompts and scoring key at the original revision with Go navigation
   available. Keep the two Go tasks as the primary comparison. Record actual tool calls
   separately from registration and do not force an extra lookup into any prompt.
   Replay a direct known-path lookup to measure startup cost. Record B even when it
   performs worse. Hold the chosen configuration constant for the document trial.

## Tests and acceptance

- Both the [canonical scan command](../../../scan/cmd/scan/main.go) and the
  [compatibility command](../../../cmd/scan/main.go) must resolve to
  [scan/cli/main.go](../../../scan/cli/main.go), never the Audit CLI. Verify
  `VerifyDiscovery` references include [the Node tests](../../../scan/internal/langjs/node_discovery_test.go).
- Check each client's actual returned paths against the verified root. If setup fails, a missing server must
  lead to scoped text search with the same correct result. A different root stops the session.
  Mark a client without a working plugin or MCP call pending. CLI-only success cannot pass it.
- Record input, non-read input, pass rate, tool calls and warm elapsed time per client using
  [the comparison rules](../../proposals/agent-context-tools.md#calculate-and-decide).
  Explicitly distinguish improved accuracy from confirmed token savings.
- Run the shared documentation checks, including `go test ./tools/mdlint` and
  `go run ./tools/mdlint -base token-tools-smoke -head HEAD`. The prompt injection
  and hidden character checks already come from stage. The parent diff leaves 01's accounting, client
  configuration files, application code and the Markdown search workflow untouched.

## Implementation prompt and stop rule

Correct and test the guide with each available client. Record the exact missing capability
when a live check cannot run. Restore only the trial's local setting if it causes regressions.
Leave QMD and Graphicle disabled during this phase.

## Verification record

The 2026-12-21 trial used Codex CLI 0.179.0 and gopls v0.24.0. The six paired tasks
used source `c39e3ac5`, identical prompts and fresh read-only sessions in one worktree.
In a separate Codex tool check, the workspace matched the checkout, symbol search and
package summaries worked, both entry points and all five verifier calls were found,
and diagnostics returned an unrelated style hint. Direct definitions and the bounded
text fallback agreed. The stage Markdown linter already covered this branch.

All six answers passed in both conditions. No explicit gopls MCP event was recorded
in the six replays. Complete tool counts are unavailable. The baseline did not record
calls and the replay excluded generic tool events. Paired warm task timings are also
unavailable. Session times include startup, and the separate repeated reference
lookup measured only that operation. Both checks need a separate trial.

The two Go questions
fell short of the proposed 15% median input saving and used more uncached input
in aggregate. Keep navigation optional. This screen measures availability and does
not establish a benefit from using the server. A separate targeted trial should
record explicit tool use before attributing any savings. Keep per-task counters
and local timings in the ignored worktree log.

The official Claude plugin was enabled. Claude agent calls and Antigravity navigation
remain unverified. Defer Antigravity registration until a native lookup establishes
whether a second integration is needed.
