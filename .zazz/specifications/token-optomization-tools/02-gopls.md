# 02 · Verify Go navigation separately in Claude Code, Codex and Antigravity

**Branch** `token-tools-gopls` · **Deliverable** Reproducible local navigation and an A/B
comparison for each client with a valid [baseline](01-baseline.md).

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
4. Run the same Go questions and score key as A, changing only Go navigation. Replay a direct
   known-path lookup to measure startup cost. Record B even when it performs worse. Leave an unmeasured client pending for comparison. Hold
   the chosen configuration constant for the document trial.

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
- Run the shared documentation checks. The parent diff leaves 01's accounting, client
  configuration files, application code and the Markdown search workflow untouched.

## Implementation prompt and stop rule

Correct and test the guide with each available client. Record the exact missing capability
when a live check cannot run. Restore only the trial's local setting if it causes regressions.
Leave QMD and Graphicle disabled during this phase.
