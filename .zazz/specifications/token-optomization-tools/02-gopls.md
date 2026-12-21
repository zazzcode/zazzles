# 02 · Verify Go navigation separately in Claude Code and Codex

**Branch** `token-tools-gopls` · **Deliverable** Reproducible local navigation and an A/B
comparison for each client with a valid [baseline](01-baseline.md).

Read [the stack gates](README.md#verification-and-handoff),
[the gopls guide](../../docs/gopls-setup.md) and
[the proposed checks](../../proposals/agent-context-tools.md#acceptance-for-both-clients).

## Execution and decisions

1. Record `gopls version`, `go version`, `go env GOMOD GOWORK` and the helper's identity
   result in the assigned checkout. Check available client tools before changing anything.
   A globally installed executable is insufficient evidence of a working integration.
2. Update the existing gopls guide's stale Claude example. Use the two scan commands as a
   stable definition test and the discovery verifier as a reference test. Keep registration in
   user settings. Preserve existing integrations and document how to reverse this trial.
3. In a supported Claude Code session verify the Go LSP plugin, definition, hover and references.
   Avoid a second server through MCP. In Codex verify the gopls MCP registration, workspace,
   symbol references and diagnostics. Start each client at the correct checkout with no fixed
   shared working directory. Test each independently.
4. Run the same Go questions and score key as A, changing only Go navigation. Replay a direct
   known-path lookup to measure startup cost. Record B even when it performs worse. Hold
   the chosen configuration constant for the document trial.

## Tests and acceptance

- Both the [canonical scan command](../../../scan/cmd/scan/main.go) and the
  [compatibility command](../../../cmd/scan/main.go) must resolve to
  [scan/cli/main.go](../../../scan/cli/main.go), never the Audit CLI. Verify
  `VerifyDiscovery` references include [the Node tests](../../../scan/internal/langjs/node_discovery_test.go).
- Check each client's actual returned paths against the verified root. A missing server must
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
