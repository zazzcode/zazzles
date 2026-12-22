# 02B · Direct Go lookups in agent sessions

**Branch** `token-tools-go-routing` on `token-tools-gopls`.
[Phase 02](02-gopls.md) ([PR #440](https://github.com/zazzcode/zazzles/pull/440), pending
integration) established baseline navigation checks. The owner selected direct LSP
after a noninteractive session needed an approval it could not request. Verify that
the agent actually uses gopls and measure the two Go tasks again.

## Scope and execution

1. Keep [AGENTS.md](../../../AGENTS.md#load-context-by-task) short. Ask agents to
   resolve Go calls and references through their native LSP tool or gopls's built-in
   command-line client. Read known lines directly. No benchmark answers in startup
   instructions. Keep the [guide](../../docs/gopls-setup.md) as the home for examples.
2. Update the [plan](README.md#review-order), [index](../spec-index.md#4-repository-and-release),
   Phase 02, setup guides and [proposal](../../proposals/agent-context-tools.md)
   ([PR #421](https://github.com/zazzcode/zazzles/pull/421), pending integration).
   Update the proposal summary and local reading copy as well. Keep user profiles,
   measurement scripts and private records outside Git. No new skill, application
   changes or changes to the measurement CLI.
3. Check that a fresh Codex Go session loads no optional tool servers. Use a
   read-only source tree, private writable scratch for both caches and temporary
   files, local dependencies and no command network access. Verify an actual
   agent-issued lookup on a separate symbol before running the measured tasks.
4. Run the frozen G1 and G2 prompts once each with GPT-6.2 Sol medium, Codex CLI
   0.179.0 and gopls v0.24.0. Use new ephemeral sessions at one clean revision,
   no delegation, no automatic retries, no Claude or Antigravity model calls.
   Keep the original response limit and private grading key.
5. Compare against the same tasks from [the original baseline](01b-live-baselines.md)
   ([PR #438](https://github.com/zazzcode/zazzles/pull/438), pending integration)
   and the prior routing trial. Check the product source, Go module and orientation
   against the original revision. Report any changes in instructions, tools and cache
   state. Keep diagnostic probes separate from the measured pair.

## Verification and decision

- Verify root, commit, clean checkout and versions before and after each task.
  Inspect successful commands and returned paths in memory. For G1 require both
  entry points and their shared definition. For G2 require the declaration and all
  five test calls. A version check, startup, an empty result or correct text search
  alone cannot pass the language-server check.
- Keep tool success separate from answer grade. Inspect stderr even on exit zero.
  On unavailable tools or broken package loading, verify the bounded search in
  the guide and record the fallback. Stop on a wrong worktree or invalid counts.
- Grade before inspecting token usage. Reconcile the terminal record with the helper.
  Record total and non-read input, cache reads, output, elapsed time and tool counts
  without raw transcripts. Keep failures visible. Two observations with changed
  configuration do not establish typical savings.
- Run [shared checks](README.md#verification-and-handoff) including docguard, stage
  Markdown lint, branch diff, PR size and product isolation. Check both proposal
  copies and all phases for obsolete setup instructions.

## Implementation prompt

Verify the diagnosis, use direct gopls on demand, check the isolated profile, then
perform the agent probe and two authorized runs. Record outcomes and leave QMD for
a separate decision. For rollback, remove the routing paragraph and use the previous
session profile.

## Earlier evidence

At `a5ea5c3f`, both answers passed but neither session reached the language server.
An isolated probe reproduced a cancelled interactive approval. Narrow per-run approval
verified the diagnosis. No permanent approval exceptions were added. The direct
path supersedes that trial. Historical counters remain in the private run log.

## Direct lookup results

At `e078545d`, a separate Sol Medium probe resolved a declaration across packages.
The two fresh tasks then passed both accuracy and navigation checks. The agent ran
three successful `gopls definition` commands for G1 and one `gopls references -d`
command for G2. Returned locations matched both entry points, the shared implementation,
the verifier declaration and all five callers. Neither task needed a fallback.

| Two tasks | Input | Cache reads | Non-read input | Output | Seconds |
| --- | ---: | ---: | ---: | ---: | ---: |
| Original baseline | 185,046 | 160,718 | 24,328 | 967 | 30.761 |
| Earlier routing | 219,724 | 198,981 | 20,743 | 984 | 33.545 |
| Direct gopls | 209,992 | 187,904 | 22,088 | 1,082 | 33.091 |

| Paired task | Baseline input | Direct input | Input saving |
| --- | ---: | ---: | ---: |
| G1 · Scan entry points | 97,219 | 106,123 | −9.16% |
| G2 · Verifier callers | 87,827 | 103,869 | −18.27% |

Compute each saving as (baseline minus direct) divided by baseline. The median
of the unrounded pair is −13.71%, with a range of −18.27% to −9.16%.
Negative savings mean more input tokens.

Product sources, module files, orientation and task prompts matched the baseline.
The routing instructions, active integrations and cache state differed. Only the
private scratch directory was writable during the direct lookups. Sessions used
warm local caches. The table excludes the diagnostic probes.

Keep direct navigation for symbol accuracy. The 15% median input saving target
was missed. Overall input rose 13.5% against the original pair while non-read input
fell 9.2%. The small sample cannot isolate the effect of server startup or caching.
Claude Code and Antigravity still need separate agent-side verification.
