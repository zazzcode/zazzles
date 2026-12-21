# 02B · Direct Go lookups to the language server

**Branch** `token-tools-go-routing` on `token-tools-gopls`.
[Phase 02](02-gopls.md) ([PR #440](https://github.com/zazzcode/zazzles/pull/440), pending
integration) verified Codex navigation separately. Its six model sessions exposed no
explicit gopls events and left generic calls unclassified. Can a short instruction
route real definition and caller questions to gopls without changing the prompts?

## Scope and sequence

1. Add a concise rule to [AGENTS.md](../../../AGENTS.md#load-context-by-task). Distinguish
   Go symbol resolution from known-line reads. Use available language tools, confirm
   workspace identity, inspect small source ranges and fall back to bounded text search
   when tools are unavailable. A different root stops the lookup. Keep setup procedures
   in [the existing guide](../../docs/gopls-setup.md). Keep startup free of unconditional
   tool calls, answer hints and benchmark-specific rules.
2. Update the [plan](README.md#review-order) and [index](../spec-index.md#4-repository-and-release).
   No new skill, shipped harness, client settings, product code, document search, or
   changes to the measurement CLI. Keep instrumentation in ignored local scratch.
3. Pin a clean head containing the rule. Compare Go sources, module files and orientation
   with the [baseline](01b-live-baselines.md) ([PR #438](https://github.com/zazzcode/zazzles/pull/438),
   pending integration). The new instructions require a different commit. Record it
   and any other changes that could affect the comparison.
4. Use the frozen G1 and G2 prompts once each, in order, with GPT-6.2 Sol medium in
   fresh ephemeral read-only Codex CLI sessions at the assigned root. Keep the same
   response limit, tool permissions and grading key. Never pass the key to the model.
   No automatic repeats, delegation, Claude or Antigravity model sessions.
5. Compare against the same two Phase 02 runs with the server available and no routing
   rule. Retain the original baseline separately. Report both correctness and observed
   navigation, total and non-read input, cache reads, output and session time. Record
   failed or missing calls. Two single observations cannot establish typical savings.

## Verification and decision

- Run the [shared checks](README.md#verification-and-handoff), including docguard, the
  stage Markdown linter, parent diff, size and product isolation. Verify the plain-text
  fallback against tracked Go files. Confirm missing tools permit fallback, unrelated
  tasks require no server, and a mismatched root stops navigation.
- Verify the worktree, revision, clean status and versions before and after each run.
  Confirm that a real local MCP request and matching successful response can be counted
  independently of the CLI event type. Exercise the observer on a separate probe first.
  Record only allowlisted tool names, counts, grades, settings and measurements. Keep
  request arguments, returned text, prompts, and client identifiers out of the ledger.
- Grade against the private key before viewing counters. Require both command paths and
  their common implementation for G1. Require the declaration and every test caller for G2.
  Verify the cited lines. A workspace query or tool listing alone cannot demonstrate
  navigation. Require an actual successful symbol lookup for G1 and a reference lookup
  for G2. Score fallback answers separately from tool adoption.
- Reconcile one terminal usage record per attempt. Report the effect of the observer and
  the absence of paired warm timings. Keep the rule only if it gives useful, correct
  navigation. Narrow it if calls add disproportionate cost. Roll back by removing the
  new routing paragraph. Leave Phase 03 for a separate decision.

## Implementation prompt

Verify the missing guidance, add the rule, check the observer, run the two authorized
Go tasks, then record the evidence and recommendation. Stop on a wrong worktree,
unexpected sensitive output or an invalid measurement.
