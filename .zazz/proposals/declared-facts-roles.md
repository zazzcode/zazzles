# How should Declared Facts grow across languages?

**Decision owner** Michael · **Decided** 2026-12-30 · [Track 1 plan](../specifications/initiatives/scan-declared-facts/implementation-plan.md#shared-design) · [First use](../specifications/initiatives/scan-declared-facts/54-control-flow.md)

## Why now?

The [Python reader](../../scan/internal/langpy/guard_lang.go) has to decide whether a
statement ends a path. A [second reader](../../scan/internal/langpy/path_guards.go)
collects the import for calls inside a guard. Before this change, adding a fifth
name to only one list could make the readers disagree. Both ask the same question
of the same qualified name. Their next steps differ.

Sharing every list would have a different cost. Of 18 JavaScript methods that
the reader treats as leaving the receiver unchanged, eight also occur among
26 callback names. The [write check](../../scan/internal/langjs/route_values.go)
and [callback check](../../scan/internal/langjs/function_uses.go) need four answers.

| Name | Leaves receiver unchanged for the write check | In the callback list |
| --- | --- | --- |
| `map` | Yes | Yes |
| `slice` | Yes | No |
| `sort` | No | Yes |
| `push` | No | No |

The [catalog](../../scan/internal/analysispacks/declared_facts.go) already supports
this distinction. Group the inventory at [the merged starting point](https://github.com/zazzcode/zazzles/commit/2bd04ea823164caa8d25c6b09cccd3628a3aea98)
by language and tag. Ten of the 34 groups have multiple row types.
Group by language and spelling instead. Twelve spellings occur in several tables.
Changing all 52 tables would put existing decisions at risk.

## Options

Keep binding local, preserve the cost of a lookup and make a future edit easy
to locate and verify. Compare each option against those goals.

| Option | How a new name reaches callers | Cost and risk |
| --- | --- | --- |
| Keep separate lists | Find and edit each list | A missed comparison can survive a count check. Current speed is the baseline. |
| Combine all roles in one record per spelling | Give every reader a field or role to select | A bare method and a qualified function can require different keys. Unused fields grow with the number of questions. |
| Route calls through a shared runtime registry | Select language and role at each use | Adds work on every call. Binding rules would still need a language reader. There is no requirement to load plugins. |
| Extend the existing typed tables | Add a row to the table that answers the question. Share an accessor when both callers need the same membership. | Direct lookup. Separate questions can reuse a spelling. A compiled comparison needs an extra agreement check. |

## Decision

Michael requested an additive Track 1 extension and chose `control_flow` for
names used to decide whether execution can continue. The specific role is
`PythonExitCall`. The independent design review favored `exit_call`, which
would describe the first use more narrowly. The broader category lets another
role share the subject. To avoid treating every future entry as an exit,
only the specific role can answer the question. Tags organize the inventory.

Keep the existing file per language and the [typed lookup](../architecture/analysis-packs.md#declared-facts).
When a call names an import alias, Python resolves the alias for membership
and keeps its source spelling to locate the import. An unrelated import with
the same final name follows the existing fallback. If one caller later needs
a subset, record that answer in a field it actually reads. If the key or the
question changes, separate the roles. Never infer a shared rule from spelling
alone.

## Cost and limits

A local comparison tested membership only. Each pair used the same shuffled
1,000 strings with 10%, 50% or 90% hits, cloned keys and same-length misses
ending in `~`. On Go 1.27.3, darwin/arm64, with one worker, each observation
made one million lookups. After warmup, 24 groups alternated table, switch,
switch, table and the reverse. Both paths allocated zero on the lookup.
These are medians at 50% hits.

| Keys | Map read in ns | Compiled switch in ns | Bytes of the switch loop |
| --- | ---: | ---: | ---: |
| Four Python names | 7.54 | 1.84 | 592 |
| 18 JavaScript names | 5.93 | 2.92 | 1,024 |
| 74 Java servlet names | 6.88 | 3.50 | 7,152 |
| 256 synthetic names | 6.82 | 5.38 | 27,776 |

Each table loop occupied 224 bytes of machine code. Symbol sizes exclude
table data and the rest of the executable. The tight loop favors a small
switch. It omits parsing and binding and cannot predict scan time.
Use direct table access by default. Compare the real callers before choosing
a compiled comparison. Repeat on the submitted build and investigate increases.
A larger switch can cost substantial code space and duplicate membership.

## Rollout

[Contract 54](../specifications/initiatives/scan-declared-facts/54-control-flow.md)
starts with the four Python names and makes the guidance available to users,
contributors and agents. Revisit the JavaScript overlap in its own slice.
Java already has [typed servlet rows](../../scan/internal/analysispacks/declared_facts_java.go).
Future Go support would first need a reader that can distinguish a local
binding from a builtin. The same extension would then fit in a Go rows file.
This decision adds no language support, detection rule or runtime configuration.
Earlier tables stay in place.
