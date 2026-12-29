# 29 — Python directory and archive calls

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-29

## Why we need this

Adding a Python archive opener currently requires checking a name table, a prefix
test and a separate index of function names. Store each qualified name with its
argument rules and the kind of object it returns. A single table also avoids probing
both directory and archive maps for a miss.

Michael owns the project and deliverable. No milestone applies. This begins T1-5
of [Track 1](implementation-plan.md#track-1--the-roadmap) from the merged
[shared table design](20-python-command-calls.md#d-3--the-shared-types-and-the-lookup).
It is independent of the performance and PHP changes. Keep every saved byte,
including operation names, evidence, gaps and argument order.

## Inventory at `e7aae1c11`

Search each name as a fixed string in non-test Go files in `scan/internal/langpy`
and `scan/internal/parse`. These are all hits in the reader's `path.go`.
The shared helpers have none.

| Lines | Names | Data |
| --- | --- | --- |
| 37 | `tarfile.open`, `tarfile.TarFile`, `tarfile.TarFile.open` | `name`, mode selects the role, returns a tar object |
| 38–39 | `bz2.open`, `bz2.BZ2File`, `gzip.open`, `gzip.GzipFile`, `lzma.open`, `lzma.LZMAFile` | `filename`, mode selects the role, no tar object |
| 44 | `os.listdir`, `os.scandir`, `os.walk` | Read `path`, except `top` for the last |
| 45 | `os.mkdir`, `os.makedirs` | Write `path`, then `name` respectively |
| 46 | `os.rmdir`, `os.removedirs`, `shutil.rmtree` | Delete `path`, `name`, `path` respectively |
| 47 | `os.rename`, `os.replace`, `shutil.copytree` | Write with `src` and `dst` |
| 207 | `tarfile.TarFile` also occurs in the saved operation `tarfile.TarFile.extractall` | Derive that label from the class name. It is a separate method, outside the table. |

The old maps feed `pathOperation` and the startup index in `dangerous_calls.go`.
The archive map and the prefix in `calls.go` also control the receiver binding.
Keep this last decision independent of whether a path was recorded. The reader
owns imports, shadowing, receiver checks, positional arguments before keywords,
missing arguments, spread handling and mode interpretation. Leave unrelated
operations, existing model descriptions and all behavior changes outside this slice.

## Files in scope

| Directory | New | Modified |
| --- | --- | --- |
| `scan/internal/analysispacks` | `declared_facts_python_test.go` for lookup cost and membership | `declared_facts_python.go` for the rows and label, `declared_facts_test.go` for one additional count |
| `scan/internal/langpy` | `path_call_shapes_test.go` for original reader behavior | `path.go`, `calls.go`, `dangerous_calls.go` for the three consumers above |
| [Initiative](index.md) | This contract | [Index](index.md), [plan](implementation-plan.md) and [specification history](../../index.md) |

## Acceptance and review

1. Pin all names against the original reader with independent expectations for
   roles, keywords, destinations, mode, tar binding, startup membership and misses.
   Run before changing product code. Keep those assertions unchanged.
2. Register one typed Python path table with `declare`. Use one map read per
   lookup and no allocation. Enumerate names only at startup. Check the count,
   hits and misses and run the existing scoped names test. Compare the words
   that left and entered the reader.
3. Require the unchanged architecture golden and byte equality in
   `TestCompareApplications` across the Python projects in `scan/internal/langpy/testdata`.
   Time alternating runs of the old and new builds and investigate a slower median.
   These are the [owner-approved in-worktree checks](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures).
   No outside project, key or live model is part of this run.
4. Run the affected tests normally and under race, build, vet and check the
   documentation. Record results in the initiative run log. Preserve existing
   scanner expectations, test selection and thresholds. Stop on any unexplained
   change. Review all consumers independently under the [PR process](../../../standards/pr-process.md)
   before human approval and merge.

## Implementation and review change log

The plan estimated quoted strings. Counting keys separates each qualified name
from its role and argument labels. The two tables share one lookup because
they use the same first argument and cannot match the same qualified call.

The proof in `862ccaa00` ran on the original reader. The implementation uses
`PythonPathCalls` in the same position between the existing early returns and
the receiver checks. `TarReceiver` replaces the separate module prefix test.
The reader no longer quotes any of the keys, the full extraction label or the
keyword `top`. No new word or exception entered the reader's names check.

Pass 1 identified the difference between the fixture projects and the initiative's
eight external samples. On 2026-12-29 the [owner accepted the fixture comparison
and accompanying checks](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182) for this
move and subsequent behavior-preserving Track 1 moves. The index links the active review.
