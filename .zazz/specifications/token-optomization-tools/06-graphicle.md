# 06 · Conditional Graphicle experiment

**Branch if justified** `token-tools-graphicle` · **Deliverable** Evidence for retaining or
rejecting an explicit graph lookup. Open this phase only if [05](05-rollout.md) establishes at
least three recurring cross-package investigations and the owner chooses to proceed.

Read [the Graphicle proposal](../../proposals/agent-context-tools.md#d-optional-graphicle-integration),
[the shared boundaries](README.md#how-the-pieces-fit) and
[the two readers](../../architecture/saved-results.md#the-two-readers).

## Execution and decisions

1. Turn the unresolved questions into held-out cases with reviewer-verified target paths.
   Keep C fixed. Start on a synthetic corpus with a pinned release, private data directory
   per root, no provider keys, no remote store and no model-backed operations.
2. Prove file scope before extracting real source. Permit tracked Go and relevant tests only.
   Check that local caches and source stores exclude secrets, reports, samples, fixtures and
   other roots. Avoid broad setup, session capture, Git hooks, startup changes and automatic
   document ingestion. If these boundaries cannot be enforced, record a no-go and stop.
3. Expose one optional `graph` lookup using the verified root, freshness checks and an
   independent off switch. Return one hop first, at most eight cited locations and 4 KiB.
   Verify claims against current source and gopls. An absent edge cannot clear a consumer
   from review. Keep QMD responsible for document discovery.
4. Compare D versus C on identical tasks in each eligible client (Claude Code, Codex and Antigravity). Keep unsupported metrics pending. Record setup and refresh time, local
   storage, memory, intervention count, tokens and quality. Apply the existing decision rule
   and estimate break-even within a worktree's useful lifetime.

## Tests and acceptance

- An excluded sentinel never appears in persisted sources or output. An index copied from a
  sibling, a stale graph or changing source produces no unverified citations. The disabled
  command cannot start a graph process. Run race and failure tests with an offline fake.
- For the report-header example, locate the shared reader and both consumers. A separately
  implemented validation rule must still be checked against the contract. Grade omissions
  as failures even if the answer consumed fewer tokens.
- Run the [shared checks](README.md#verification-and-handoff). Check the parent diff leaves
  startup, usage accounting, Go navigation and QMD ranking unchanged. Verify the graph can
  be disabled without changing the results of a known Go lookup and an active spec query.
- Retain only with the [incremental benefit and correctness evidence](../../proposals/agent-context-tools.md#calculate-and-decide).
  A negative result is sufficient to finish. Publish the decision without shipping an unused
  adapter. If retained, document opt-in setup and removal separately for all three clients.

## Implementation prompt and stop rule

Check the entry gate first. Restrict any approved trial to one verified checkout until
isolation is proven. Stop on unbounded ingestion or cross-root hits. Retire only the pilot's
own data and preserve all earlier tools.
