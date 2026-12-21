# Reducing agent context costs in Zazzles

**Draft for review · 2026-12-21 · Claude Code, Codex and Antigravity**

## Decision requested

Approve a staged trial. Build the measurement and worktree checks once. Improve **gopls** in the
first integration session, introduce **QMD** in a second session, then use both for at least five
working days. Reserve **Graphicle** for a separate experiment if multi-package investigations still
consume substantial context. Stop after QMD if those investigations are already inexpensive.

**Plan for three active worktrees and three persistent QMD indexes.** Claude Code, Codex and Antigravity
share the index in each checkout across sessions and the usual 5–10 stacked PRs. Each client runs
its own gopls process when needed. On a branch switch, keep the index, update changed documents
and select the new layer's active specification and applicable standards first.

The objective is fewer input tokens per correct engineering task. Preserve the quality of changes,
the ability to find every affected reader, and the ability to work without these tools. The proposal
covers developer tooling only. It makes no change to the scanner, installed remediation tools,
decision-model requests, project dependencies or CI requirements.

| Stage | What changes | Evidence required to proceed |
| --- | --- | --- |
| A · First session | Record the existing workflow before enabling anything. Establish the shared worktree check and run ledger. | A valid baseline for each client, including cache counters and scored answers |
| B · Same session, after A | Verify Go navigation in each client. Keep the existing Markdown workflow. | Definition, references and worktree checks pass. Compare B with A on Go tasks. |
| C · Next session | Pilot automatic QMD refresh in one stack, then enable it in the other two active worktrees after isolation checks. | Compare C with B on documentation and mixed tasks. Observe all three worktrees for a week. |
| D · Conditional | Add Graphicle only for recurring cross-package questions. | Compare D with C on the same investigations. Keep it only if the incremental benefit justifies its upkeep. |

The owner can accept different combinations for the three clients. A useful Go navigation improvement
can be retained for its accuracy even if it saves few tokens. Record that as a quality decision.

## Why start here

At the reviewed snapshot the repository had 2,066 Go files and 784 Markdown files. Specifications
accounted for 318 files and 6.15 MB of the 10.62 MB of Markdown. Searching all documents equally can
surface an old plan before the source of current behavior.

An exploratory SQLite BM25 search split tracked Markdown at headings and weighted titles four times
as heavily as body text. For `saved AND field AND readers`, the first match in
[Saved results](../architecture/saved-results.md) moved from seventh to first when the search was
limited to architecture, standards and Code Scan guides. That file's
[two readers section](../architecture/saved-results.md#the-two-readers) occupied 4,982 of 36,770
bytes. This measures search scope and excerpt size only. We have no measured QMD, Graphicle or
end-to-end token savings yet.

The example also explains why all three tools need different jobs. Go references can trace the
shared `reportversion.ReadHeader`. The scanner and Agent independently implement other checks.
Only the contract tells us that changing a saved field requires both readers to agree.
A graph edge alone cannot establish that requirement.

### What changes within a stack

Across ten consecutive merged PRs in the report-columns series, the median change touched seven
Markdown files. Eight PRs updated the same [result columns specification](../specifications/report-shared-code-middleware/350-result-columns.md).
This is a sample of merge diffs, not a timing study of branch switches. It illustrates why the
helper should keep most of the index and recheck the active contract even when its path stays fixed.

An exploratory local test built an in-memory SQLite full-text index of all 784 Markdown files
in a median 81 ms over five runs. Checking file contents took about 12 ms and updating changed
rows about 7 ms. The index occupied about 15 MiB. These figures exclude QMD startup, disk writes,
model downloads and embeddings. Measure actual QMD costs in the trial before budgeting storage
or predicting time savings across the three worktrees.

## How an agent chooses a tool

Keep [startup and mandatory task reading](../../AGENTS.md#start-here) and the
[documentation map](../docs/zazzles-agent-orientation.md#documentation-map) in charge.
An assigned specification, matched standard or required analysis guide always takes precedence
over search ranking. Keep [the standards index](../standards/index.yaml) available directly as YAML.

| Question | First action | When to expand |
| --- | --- | --- |
| What applies to this PR? | Open the active contract and matched standards for the current layer. | Include shared invariants, prerequisites and required guides as directed by the contract. |
| Which file or section owns this known topic? | Open the mapped section directly. | Follow the relevant contract link if the answer depends on a rule. |
| Where is a Go symbol defined or used? | Ask gopls for a definition or references with package and location. | Read the target function and relevant callers. Check text-based references separately. |
| Which guide owns an unfamiliar concept? | Search one QMD collection for three snippets. | Try one adjacent collection, then use scoped text search. |
| Which packages and entry points participate in a workflow? | Start with the package map and gopls. | In D, request one short Graphicle result when multiple hops remain unclear. |
| Does the change meet its contract? | Inspect current source, matched standards, tests and validation results. | Run all checks required by the assigned work. |

For routine discovery start with three excerpts of at most 20 lines each and a combined 4 KiB
of returned text. For long lists show counts grouped by package plus the first page, with an
explicit way to fetch the rest. These are initial display limits. Expand for missing conditions,
complete impact lists or required reading. Do not truncate a rule and assume the missing text.
Limit speculative searches to two attempts before returning to the existing workflow.

**Example.** For a new saved field, open the two readers section, locate the scanner and Agent
validators, inspect the schema and tests named there, then check the assigned contract. If the
mapped section answers the question, skip both search engines. The measurement includes every
follow-up read, including any repeated context.

## Worktree isolation and freshness

Use the [maintained layout](../docs/worktree-setup.md#required-model) for all three clients. Open the
assigned sibling as the workspace, including in desktop clients. A terminal changing directories
inside a session launched at the parent cannot rebind an already running language server.

### Three active worktrees

Use the [existing stacked PR workflow](../docs/using-gh-stack.md). A, B and C stand for the
three active sibling checkouts. Each stack advances at its own pace. Enroll only the assigned
roots as they are used. Leave other registered worktrees, the parent and `.bare/` unindexed.

| Active checkout | Typical work | Shared by Claude Code, Codex and Antigravity in that checkout |
| --- | --- | --- |
| A | PRs 1–10 of one initiative | Index A and its own stack manifest |
| B | PRs 1–5 of a second initiative | Index B and its own stack manifest |
| C | PRs 1–8 of a third initiative | Index C and its own stack manifest |

These counts are illustrative. The 23 example PRs still use three indexes. A switch from A4
to A5 changes only A. When reviewing A4 again, select A4's contract and rules from the files
currently checked out. For a comparison with another revision use an explicit Git diff or
revision-qualified read. Keep the live index tied to the current files.

### Resolve the workspace before lookup

A proposed local helper, `zazz-context`, would be a small CLI shared by all three clients. Its commands
below are design targets. No helper is installed by this proposal. Start with this manual check
from the assigned worktree root.

```sh
pwd -P
git rev-parse --show-toplevel
git rev-parse --absolute-git-dir
git rev-parse --path-format=absolute --git-common-dir
git branch --show-current
git status --short --branch
git worktree list --porcelain
git rev-parse HEAD
go env GOMOD GOWORK
```

1. Resolve real paths. Match the assigned checkout against the registered worktree list, its direct
   parent, the expected shared `.bare` and the root module `github.com/zazzcode/zazzles`. Reject the
   container, the bare directory, nested repositories and a workspace file spanning other checkouts.
   The helper never creates, switches, resets or pulls a worktree.
2. Use a stable key derived from the canonical root and its **per-worktree** Git directory. Store
   the full values in a private manifest and compare them before reusing the key. Branch, HEAD,
   tool version, collection rules and content fingerprints identify the indexed state. A branch
   name or commit alone cannot distinguish two dirty worktrees at the same revision.
3. Keep per-key state in a user-only cache outside the repository and outside directories copied
   by Worktrunk. Bind QMD's named index and Graphicle's data folder to that key. Share installed
   binaries and read-only model weights only. Never share a running language server across roots.
4. Resolve every returned repository path against that root. Reject escaping symlinks and sibling
   paths. Label Go standard library and module-cache definitions as external. On root mismatch
   disable retrieval for that session, relaunch in the correct checkout and recheck before edits.

### Automatic incremental refresh

Use the same helper at client startup or resume and before every documentation lookup. Start
with lazy refresh so the first lookup after any change catches it even when the session stays
open. A client without a startup integration runs this check on its first request. Normal use
needs no manual update command, background daemon or shared Git hooks.

| Event | Required behavior of the proposed helper |
| --- | --- |
| First use in an active checkout | Verify identity and build its named index once. Save the eligible file list, fingerprints and stack manifest privately. |
| Session restart or parallel clients | Reuse the index. If the inputs match, skip QMD updates. Run only one writer per index and recheck after acquiring its lock. |
| Switch layers, merge a lower branch, rebase or pull | Recheck the current layer, parent and document fingerprints. Reuse the same index even when branch or HEAD changes. Refresh the task manifest even on a code-only change. |
| Edit, add, rename or delete a document | Compare eligible paths and on-disk hashes, including staged and unstaged edits at unchanged HEAD. Update changed content and remove obsolete paths. Read explicitly assigned untracked drafts directly. |
| Refresh fails or a file changes mid-query | Suppress stale results. Fall back to direct files and scoped search, log the failure and retry on the next lookup. |
| Worktree removed or moved | Stop its processes. List orphaned keys against the Git registry. After review, retire only the selected key's config, databases and logs. Preserve other worktrees. |

When eligible Markdown changes, reconcile collection membership and run
`qmd --index "$index" update` once for the batch. QMD can scan the collection to detect
[unchanged content](https://github.com/tobi/qmd/blob/main/src/cli/qmd.ts). Record files scanned
separately from files rewritten. Verify membership and recheck the branch and fingerprints
before publishing the new manifest. Keep readers out during updates. A failed update marks
the index unusable until a successful retry. Rebuild only a missing, corrupt or incompatible
index. Expose `doctor`, `status` and `refresh` for troubleshooting.

**Isolation test.** Before expansion, test three synthetic roots at the same revision, three
simultaneous clients and a branch switch during refresh. Cover deletion, path escape and
interrupted updates. Then verify three distinct keys in the active checkouts. Use a harmless
temporary edit in an approved pilot file. All three clients should see it only in A, then lose it
after restoration. Confirm B and C keep their own active specs and unchanged indexes. Never
edit the integration checkout for the test.

## B. Improve gopls first

Follow the [gopls setup guide](../docs/gopls-setup.md) for installation and the
[agent integration guide](../docs/agent-tool-integrations.md) for session settings. Check
`command -v gopls`, `gopls version`, `go version` and the module selected by `go env GOMOD`.
The review machine had gopls v0.24.0. A CLI reference lookup worked. A working CLI alone
does not establish that either client can call the server.

### Claude Code

Install the [official Go language plugin](https://code.claude.com/docs/en/plugins/code-intelligence)
using `/plugin install gopls-lsp@claude-plugins-official` in a supported local session.
Reopen the assigned checkout and verify that the LSP tool can resolve a symbol. Use LSP definitions,
references, implementations and hover before broad reads. Keep the gopls MCP server off in this
client to avoid indexing twice. Treat pushed diagnostics as feedback. Preserve the normal Go gates.

### Codex

Use [Codex MCP](https://developers.openai.com/codex/mcp) with the
[Go MCP server](https://go.dev/gopls/features/mcp). Merge the following into the user's existing
configuration once if absent. Check for an existing entry under another name first. Avoid a fixed
working directory and repository-wide configuration changes.

```toml
[mcp_servers.gopls]
command = "gopls"
args = ["mcp"]
disabled_tools = ["go_vulncheck"]
```

Verify with `codex mcp list`, then open a new session at the assigned root. Confirm
`go_workspace` identifies the intended module and path, then try `go_search`,
`go_symbol_references` and package summaries. Use `go_diagnostics` after Go edits. The detached
server sees saved files. Check actual tool names against the installed version and leave network
checks out of routine startup. If the client cannot see the right binary, set its absolute path
only in the user's configuration.

### Google Antigravity

Identify the actual surface (app, IDE or CLI) and version. Try an agent definition lookup first.
If it cannot navigate Go, add a user-local stdio server through the
[Antigravity MCP configuration](https://antigravity.google/docs/mcp/) with command `gopls`
and arguments `["mcp"]`. Preserve unrelated servers. Restart in the assigned checkout and
verify the returned paths. An editor hover alone does not establish agent access. If the
surface cannot bind to the assigned root, turn off that registration and record a pending check.

### Acceptance for all three clients

- Resolve `cli.Run` from [the canonical entry](../../scan/cmd/scan/main.go) and
  [the compatibility entry](../../cmd/scan/main.go) to [scan/cli/main.go](../../scan/cli/main.go).
  Exclude the unrelated [Audit Run](../../audit/cli/main.go).
- Ask for references to `VerifyDiscovery` in
  [discovery_verify.go](../../scan/internal/langjs/discovery_verify.go). Require calls in
  [node_discovery_test.go](../../scan/internal/langjs/node_discovery_test.go). Check the returned
  root in all three clients. Verify even if a server is listed as enabled.
- Update the existing guide's Claude smoke test during B. The reviewed checkout has the call to
  `NewDiscoveryVerifier` within `VerifyDiscovery` in the same file. The older example points to
  `scan/cli/discovery.go`. Keep the working example in one guide.
- Record a failed lookup separately. If the plugin or MCP server cannot run, use a scoped search
  such as `git grep -n -w VerifyDiscovery -- '*.go'` and inspect each relevant definition.
  Preserve [the required verification steps](../../docs/contributing.md#verification).

## C. Add QMD and observe normal use

Use [QMD](https://github.com/tobi/qmd) as a local search utility. Select and record one tested
release of `@tobilu/qmd` in user tooling. Check `qmd --version` and help for named indexes,
collections and result options. Begin with BM25 keyword search. Defer embeddings, model downloads,
reranking and a persistent MCP service until there is evidence that keyword retrieval misses
important paraphrases. Evaluate a hybrid mode separately if necessary.

### Active specifications and standards first

After the required startup reading, all three clients use the same private worktree manifest to
locate current work. Keep a mapping from each stack branch to its immediate parent, assigned
specification paths and layer headings. Seed it from the assigned contract and stack plan.
Validate it against the checked-out branch and current task on every resume. Store pointers and
fingerprints only. Keep the specification and standards themselves in their existing homes.

1. Resolve the active layer. Use the explicit assignment and the current stack plan. The bottom
   layer compares against `stage`, each higher layer against the branch immediately below it.
   When the mapping is missing or disagrees with the assignment, discard stale pointers. Read
   the assigned files directly and resolve ambiguity before relying on a layer-specific result.
2. Read the assigned contract, including required reading, shared constraints and the current
   layer's acceptance criteria. Use its heading map to return to a section during the session.
   Open the local run log directly when required. Keep it out of QMD.
3. Match [the standards index](../standards/index.yaml) against the planned activity, assigned
   paths, current layer's diff against its parent and local edits. Load every applicable standard.
   Recompute when task scope, files, parent, specification or standards change. Keep task-specific
   selections separate for concurrent sessions so one client's review cannot change the other's
   implementation scope.
4. Show the active layer, spec links and matched standards ahead of ranked search results. Read
   these paths directly even if a keyword search returns nothing. Search current architecture
   and guides next. Only expand to other specifications or research for a stated dependency or
   historical question. A cached pointer never satisfies a required read by itself.

For example, moving from PR 4 to PR 5 may leave the specification path unchanged. Resolve
the PR 5 heading and updated acceptance criteria, keep shared requirements in scope and match
the PR 5 changes against PR 4. If only Go files changed, the QMD index stays warm. If the
specification changed in place, all three clients see the updated text on their next lookup.

### Document collections

| Collection | Source in this checkout | Retrieval policy |
| --- | --- | --- |
| `specs` | `.zazz/specifications/` | Prioritize active paths from the manifest. Other contracts are opt-in. |
| `standards` | `.zazz/standards/` Markdown | Prioritize all standards selected by the YAML index and task rules. |
| `architecture` | `.zazz/architecture/` | Current behavior and package ownership |
| `workflow` | `.zazz/docs/` | Agent setup and process |
| `scan`, `audit`, `agent` | Corresponding directories under `docs/` | Current user contracts scoped to the affected module |
| `project` | Reviewed current pages in `.zazz/project/` and selected root guides | Planning and product questions only |
| `research` | `.zazz/learnings/` and `.zazz/evaluation/` as separate sources | Opt in to background evidence when needed |

Keep the eligible specs in one collection per worktree. Apply active-path priority in the helper
without moving files between collections when a branch changes. Default searches exclude
proposal drafts, sample reports, fixtures, generated output, local logs, secrets, all ephemeral
files and the parent directory. The proposal itself and any benchmark answer keys stay out of
the retrieval corpus. Explicitly include the hidden `.zazz` subdirectories by their individual
paths. Opening the repository root with a generic Markdown glob risks both omissions and noise.

### Implementation for all three clients

The proposed helper generates a named QMD configuration from a tracked Markdown allowlist
intersected with files present on disk. Reject symlinks. Use a private `QMD_CONFIG_DIR` and
a distinct `--index` name for each worktree. Generate exact patterns or tested exclusions for
the selected release. Compare indexed path membership with the allowlist before returning any
hits. If necessary, feed QMD only the eligible Markdown text through its collection processor.
Avoid update hooks and automatic pulls.

The following illustrates the underlying QMD commands for an architecture directory that has
already passed the scope check. `root` and `index` come from the verified helper. Register the
collection once and refresh only when inputs change.

```sh
qmd --index "$index" collection add "$root/.zazz/architecture" --name architecture
qmd --index "$index" update
qmd --index "$index" search "saved readers" -c architecture -n 3 --json --line-numbers
```

Use one shared shell interface from Claude Code, Codex and Antigravity. For example,
`zazz-context docs architecture "saved readers"` would return a relative path, matching heading,
line range and short excerpt. Resolve QMD hits against the current file, expand to the relevant
heading when needed and show omissions. On ambiguous matches show heading choices. Validate
that a given hit still matches on disk. Do not automatically read every document returned.

Keep the routing rule short in [AGENTS.md](../../AGENTS.md) if adopted. The existing
[Claude entry point](../../CLAUDE.md) imports that file. Put setup details in one linked guide.
CLI-first access lets all three clients use the same limits without loading another permanent tool
catalog. If later testing MCP, bind a separate stdio process to each verified key and repeat
the token comparison including tool definitions.

### Five working days of observation

After C passes the controlled comparison, collect at least ten ordinary tasks per client over
at least five working days. Extend the window if the task mix is too narrow. Record the chosen
tool, empty results, wrong-owner hits, follow-up reads, refresh waits and outcomes. Keep the
controlled comparison separate from these observations. Real tasks have different difficulty.

Sample all three active worktrees and at least one forward and backward layer transition. Track
initial QMD build time and disk use once per worktree, then measure unchanged startup, a spec
edit, a standards edit and a branch switch separately. Record skipped updates, documents changed,
refresh time, unexpected rebuilds and duplicate writers. Require zero stale or cross-worktree
hits, correct contract selection in both directions and no full rebuild for a normal stack switch.

Review the misses. Fix a wrong collection, stale index or outdated map in C before considering
another tool. Proceed to D only if at least three observed investigations still require repeated
manual tracing across packages and the team can state what evidence the graph should retrieve.
Otherwise finish with B and C, and retain the evidence for reconsideration.

## D. Optional Graphicle integration

**Recommendation.** Test a code graph for discovery across packages. Keep QMD responsible for
document retrieval and gopls responsible for exact Go relationships. Start with the same explicit
CLI operation in all three clients. An always-on memory service would introduce a second source of
decisions and extra context on unrelated tasks.

1. Pin a release and verify its [configuration](https://github.com/Graphicle-AI/graphicle/blob/main/docs/configuration.md)
   and [setup behavior](https://github.com/Graphicle-AI/graphicle/blob/main/docs/quickstart.md).
   Use the verified root as the working directory, a distinct `GRAPHICLE_DATA_DIR` for each key,
   local SQLite and `GRAPHICLE_NO_UPDATE_NOTIFIER=1`. Start with a clean environment without
   provider keys, remote database settings or model profiles.
2. Check the release's input filters on a synthetic fixture before indexing the project. Limit the
   graph to tracked Go source and relevant tests. Exclude generated material, test data, reports,
   credentials and unrelated documents. Verify both the graph and any persisted source store.
   Code-only extraction controls model use. File scope needs its own check. If independent
   scoping cannot be enforced, leave D disabled.
3. Use the [code-only graph path](https://github.com/Graphicle-AI/graphicle) and verify its query
   commands against the pinned binary. Start with `graphicle graph extract . --code-only` only
   after the scope test passes. Confirm output paths stay private and the source checkout stays
   clean. Avoid broad `setup`, full-source sync, session capture, Git hooks, edits to agent
   instructions, model-backed answers, prompt injection hooks and automatic client configuration.
4. Expose a proposed `zazz-context graph` command for neighbors, paths and affected symbols.
   Request one hop first, then a second on demand. Limit the first response to eight distinct
   locations and 4 KiB including labels. Require file and line evidence. Use `graphicle context`
   only if it can query the same restricted store in read-only mode without ingesting other
   sources. Otherwise use native graph queries only. Verify suggested edges with gopls or source.
5. On change, refresh the eligible graph under the writer lock. Reject stale or mismatched results.
   Count graph build time, disk growth, memory and prompt overhead alongside token use. Roll back
   the graph independently if it duplicates QMD or gopls results or causes cross-worktree hits.

A useful trial question is which consumers would need review after changing the report header.
An acceptable result reaches both readers and the shared version package. A missing edge is never
evidence that the other reader is unaffected.

## Measuring token savings

### Controlled comparison

Use a fixed, clean revision with the evaluation key and this proposal excluded from searches.
Prepare a small external score sheet before each comparison. Pick fresh equivalent tasks for
confirmation so the examples below do not become the answer key. No production edits, live scans
or paid benchmark calls are part of preparing this proposal.

| Task to give the agent | What a reviewer verifies | Primary comparison |
| --- | --- | --- |
| Find both command entry points for a scan and their common implementation. | Both commands reach the same Go declaration. Audit is excluded. | B vs A |
| Locate the discovery verifier's callers, including tests. | All saved reference locations under the selected build configuration are accounted for. | B vs A |
| Find the current contract for an offline replay of a saved audit. | The [Audit replay guide](../../docs/audit/guides/saved-audits.md#replay-or-render-without-a-network) and compatibility rules are cited. | C vs B |
| Find the owner of answer meanings and where shared meanings live. | The [current architecture section](../architecture/decisions.md#one-owner-for-each-meaning) and corresponding source are identified. | C vs B |
| Review a hypothetical change to function metadata in a saved report. | Both validators, their tests, schema and current reader contract are covered. | C vs B, D vs C |
| Trace refusal of an incompatible report header from both consumers. | Scanner and Agent paths, the shared header reader and a refusal test are covered. | C vs B, D vs C |

For each client keep the model identifier, effort, tool permissions, output format, response limit,
source revision and instructions fixed except for the capability being tested. Use a fresh session
for each run with no resume, session memory or delegation. Provide the same prompt and require
path and line citations. Disable unrelated tools consistently. Record tools actually called and
the active configuration. Rerun any pair with mismatched versions or missing counters.

Start with one paired run per task on its primary comparison. Three clients × six tasks × two
conditions gives **36 sessions** for screening B and C. Repeat the pairs twice in balanced order
for **108 sessions total** before deciding. If D qualifies, two mixed tasks × three clients × two
conditions × three attempts adds **36 sessions**. Run a small smoke pair first and estimate spend
before expanding. Stop at the approved budget. Treat a small or inconsistent sample as inconclusive.
If a result depends on one task, add held-out examples before adopting it.

Alternate baseline-first and treatment-first runs. Separate cold local builds from warm queries
and log actual provider cache hits. Starting a new thread does not guarantee a cold provider cache.
For each comparison report the paired median, range, sample count and aggregate totals separately
per client. Do not add stage percentages. For overall impact replay A and the chosen configuration
on the same held-out mix. Include a simple known-path task to detect added startup overhead.

Include a held-out stack-resume task in the final replay. Ask each client which acceptance
criteria, shared invariants and standards govern the next layer. Compare the answer with a
reviewer-prepared list for that revision. Record repeated spec and standards reads, bytes
returned and total session input separately. Bytes help explain the result, while usage
counters determine token savings. Charge the initial build once per worktree and spread that
cost over completed tasks across its stack. Report refresh waits per task and combined disk
use for the three indexes. Include these additional replay runs in the budget separately.

### Collect usage without keeping conversations

Use the local CLIs for repeatability. Run from the verified checkout with the chosen model and
conditions pinned by the runner. Pass ordinary read-only prompts only. These examples illustrate
the output formats. A future runner should consume the stream directly and retain only allowed
numeric fields, exit status and reviewed result metadata.

```sh
codex exec --sandbox read-only --json "$prompt"
claude -p "$prompt" --output-format json
```

Restrict Claude to the read-only operations needed for that condition using the client's permission
settings. Prepare indexes separately and verify that the sandbox can read them. Do not relax
permissions silently to make a test pass. If desktop sessions do not expose comparable counts,
keep them in the usability observations and label measured results as CLI results.

| Client | Usage record for a fresh, single-turn run | Total input I | Input other than cache reads U |
| --- | --- | --- | --- |
| Codex | One successful `turn.completed.usage` in [JSON Lines](https://developers.openai.com/codex/noninteractive) | `input_tokens` | `I - cached_input_tokens` |
| Claude Code | Final result `usage` in [JSON output](https://code.claude.com/docs/en/headless) | `input_tokens + cache_creation_input_tokens + cache_read_input_tokens` | `input_tokens + cache_creation_input_tokens` |
| Antigravity | Check [session usage](https://antigravity.google/docs/cli/reference/) on the installed surface in a fresh session. Record version and provenance. | Only verified total input | Only when cache reads are separately verified |

The counts above budget for three eligible clients. For a client without reproducible per-run
input, output and cache counters, keep usability observations separate and mark token savings
inconclusive. Skip its numerical comparisons until the schema is verified. Never treat quota,
context occupancy or a resumed session total as a task count. The initial offline parsers cover
Codex and Claude. Validate an Antigravity adapter against a sanitized fixture before relying on it.

The [Codex calculation](https://github.com/openai/codex/blob/main/codex-rs/tui/src/token_usage.rs)
includes cache reads in reported input. [Claude's cache fields](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
are separate. Preserve cache writes, reads, ordinary input and output as available. Record any
additional write counter separately and check the pinned version's accounting before using it.
Never sum cumulative totals with per-message counters, or add reasoning tokens twice. Test available
parsers with saved synthetic JSON and reconcile a smoke run with the client totals. Unknown fields,
absent usage, negative counts or multiple possible totals require review. Never substitute zero.

Keep a private, per-worktree JSONL ledger of numeric results. Include run and pair IDs, date,
client and model versions, effort, task class, condition, revision, tool versions, warm or cold
state, input, cache reads and writes, output, wall time, refresh time, tool calls, fallback count,
pass or fail, missing evidence and estimated cost when available. Use anonymous task IDs and short
reason codes. Keep prompts, code, absolute paths, raw events, session identifiers, keys and tool
outputs out of the ledger. Publish only reviewed aggregates. Retire raw local counters after the
decision and a proposed 30-day review window.

### Calculate and decide

Score completeness against the prepared key before looking at usage. Count failures, retries,
fallbacks and timeouts. Require all critical facts, valid current citations and no invented claims.
Keep failed attempts in the cost of completing the task. Show incomplete pairs and pass rates even
when savings can only be calculated for pairs completed correctly in both conditions.

```text
paired input saving (%) = 100 × (I_before - I_after) / I_before
paired non-read saving (%) = 100 × (U_before - U_after) / U_before
input per correct task = sum(input across all attempts) / number of correct tasks
break-even tasks = one-time setup cost / net saving per task after recurring cost
```

Mark percentage changes with a zero baseline unavailable. With positive setup cost and zero
or negative net savings, report “never breaks even”. For example, a two-second slowdown cannot
repay a 120-second build. Otherwise divide by positive net savings and round up to whole tasks.
Use one consistent unit for break-even, such as seconds or
dollars. Report total input, non-read input, output and elapsed time separately. Include setup,
MCP definitions, retries, local indexing time and maintenance. Estimate API cost only with a dated
rate card for the correct model and separate read, write and output rates. Avoid inferring a
subscription bill from token counts.

**Illustrative example.** A run drops from 40,000 input tokens with 30,000 cache reads to 26,000
with 18,000 reads. Total input falls 35%, while input excluding reads falls from 10,000 to 8,000,
a 20% saving. A 120-second index build followed by a net six seconds saved per task breaks even
after 20 tasks. These are hypothetical numbers.

| Proposed decision rule | Action |
| --- | --- |
| Wrong-worktree hit, excluded material returned or missing critical evidence | Stop that configuration immediately, investigate and repeat the affected checks. |
| B or C saves at least 15% median input on its intended tasks | Adopt for that client if correctness holds, non-read input per correct task does not increase and median warm time rises by at most 10%. |
| D saves at least 15% more than C on cross-package tasks | Retain on demand only if the same safeguards hold and build time pays back within expected worktree use. |
| Correctness improves without a clear token saving | Document the accuracy benefit and let the owner decide separately. |
| Results are mixed or a launch adds overhead on simple tasks | Narrow the routing rule, repeat on held-out tasks or roll back. |

### Delivery and rollback

- **First change.** Add the worktree check, counter parsers with synthetic tests, benchmark rubric
  and revised smoke tests in the existing gopls guide. Keep client installation local. Record A
  before changing client settings, then publish a B versus A summary.
- **Second change.** Add QMD, the stack manifest, automatic incremental refresh and a short routing
  entry in the existing agent instructions. Verify one checkout before enabling the other two.
  Publish C versus B and the three-worktree observation summary. Preserve required contract
  loading and existing verification gates.
- **Optional third change.** Add a separately switchable graph adapter only after the observation
  review. Record the incremental comparison and a keep or remove decision. Leave optional tools
  out of the shipped application, dependency manifests and mandatory contributor setup.
- **Rollback.** Disable the most recent adapter, restore only the user settings changed by the trial,
  restart the affected client and verify scoped file search still works. Retire only the selected
  worktree's generated state. Recheck the other clients’ configurations and the sibling's index.

The final decision record should show the client, comparison, task count, pass rate, median input
saving, non-read input per success, output change, cold build time, warm median time, observed
failures and decision. Keep a blank result until a measured run exists.
