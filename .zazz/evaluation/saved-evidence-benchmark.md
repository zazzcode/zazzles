# Saved Code Scan evidence lookup benchmark

[Code Scan guide](../../docs/scan/README.md) · [Query saved evidence privately](../../docs/agent/code-scan-evidence.md#navigate-and-query-privately)

Use paired native evidence for review and verification. The compact private
intake from `remediate scan-inspect` helps find the caller, status and evidence
references before retrieving source excerpts for a coding agent. This lets the
agent limit how much context it sends to a model where input tokens affect charges.
Across four saved, unassessed applications, the work lists preserved all
894 items, including 216 callers grouped under another display row. The
complete intake is a starting point for local queries. Most tasks need
only a small part of it.

| Saved application | Items | Grouped callers | Native JSON (bytes) | Agent intake (bytes) |
| --- | ---: | ---: | ---: | ---: |
| vuln-nextjs-fixed | 435 | 32 | 15,686,602 | 764,054 |
| vulnerable-node-fixed | 87 | 4 | 2,391,581 | 159,436 |
| ThreatByte-fixed | 64 | 0 | 3,780,081 | 114,120 |
| DVWA | 308 | 180 | 50,957,674 | 564,999 |
| **Total** | **894** | **216** | **72,815,938** | **1,602,609** |

## Focused lookups on saved captures

An offline replay checked paired asset digests and saved CLI receipts for
DVWA and vulnerable-node-fixed. It compared native JSON and SARIF-based lookups with an experimental
local JSONL projection built from the intake. Each of seven in-process
repetitions per lookup checked matching caller identities, statuses and, where
applicable, scope or linked claim records. The projection used byte offsets to
retrieve selected rows. The resident case held the offset table in memory.
The reloaded case read that table for each lookup.

| Lookup | Rows | Native JSON | SARIF with companion | Resident offsets | Reloaded offsets |
| --- | ---: | ---: | ---: | ---: | ---: |
| DVWA endpoint | 24 | 51.0 MB | 63.3 MB | 17 kB | 94 kB |
| DVWA folded caller | 1 | 51.0 MB | 63.3 MB | 774 B | 77 kB |
| DVWA linked claims | 2 | 52.9 MB | 14.3 MB | 1.6 kB | 78 kB |
| DVWA selected entry with zero uses | 0 | 52.9 MB | 65.2 MB | 0 B | 76 kB |
| Node.js recorded exclusion | 0 | 2.9 MB | 5.8 MB | 0 B | 28 kB |

The table shows logical file reads using decimal MB and kB. Native JSON also
read the manifest for linked claims and the two zero-row controls. The
SARIF-based lookups used native JSON for individual caller attribution,
including folded members, and the manifest for claim descriptors or scope as
needed. In the resident zero-row cases, the already validated table held the
scope record. Zero returned rows and zero bytes read describe the lookup.
Coverage still depends on the saved evidence.

The 24-row query on macOS with Apple silicon took median times of about 116 ms for native JSON, 143 ms
for SARIF plus native JSON, 0.14 ms for resident offsets and 0.32 ms for
reloaded offsets. These timings cover the in-process lookup. The first
application-level DVWA preparation separately took about 175 ms to validate
the saved content, 10 ms to build the experimental projection and 3 ms to
validate the projection. Interpreter startup and preflight hashing were
outside the lookup timings. The operating system cache was uncontrolled.

## Startup and corpus checks

A separate check of the [two-caller fixture](../../scan/testdata/remediation/shared-helper/README.md)
measured one process per format with warm file caches, including startup. The prepared
projection, native JSON and SARIF with native attribution read about 3 kB,
87 kB and 146 kB respectively. All three elapsed times were about 90–95 ms.

A corpus replay used nine saved reports with 772 contextual rows, including
a corrected test derivative of the OopsSec Store report. Native JSON totaled
34.8 MB. The experimental JSONL projection with pointers to native evidence
totaled 428 kB. SARIF totaled 28.9 MB and directly represented 591 of the 772
rows. The medians across three workers for loading and indexing were about
95 ms for native JSON, 5 ms for the projection and 104 ms for SARIF. The
subsequent in-memory loops over about 2.3 million lookup requests per
worker took about 187 ms, 245 ms and 1.17 s respectively. Those timings
exclude initial trust verification, and standalone SARIF returned fewer
direct caller records.
[Published sample reports](../../docs/samples/README.md)

These measurements cover local reads and processing of saved evidence.
The experimental projections are lookup aids. The full native report and
manifest provide the scope and source evidence for verification. End-to-end
scan time, repair outcomes, model tokens and provider charges are outside
these measurements.
