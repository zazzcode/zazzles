# Saved bundles for the record of the remediation plan

Three bundles without a record and without reports. The tests write the record into a copy.
No test and no command writes into this folder, apart from new files under `expected/`.

| Folder | What it shows | How it was made |
|---|---|---|
| `DVWA` | PHP: steps from the saved plan, one lockfile, counts of packages | The output of a replay, unchanged |
| `ThreatByte` | Python with pinned requirements: no order of steps, and the reason | The output of a replay, then edited (way 2 below) |
| `node-ordering` | npm: steps from the saved rows, counts of installed copies | A copy of `audit/testdata/agent-intake/node-ordering`, which is made up |
| `expected/<algorithm>/` | The bytes of the record of each folder under that algorithm | `-update`, see below |

## The two real bundles

They come from the runs of the published samples DVWA at `a1978a2fed195acd093010af6395f86a281537ca` and ThreatByte at
`ede28f27e7e5061866a67b19b6088df4dd11c569`. Each saved run was evaluated again with evaluator 14, without the network:

```bash
audit ingest --raw <saved run> --reevaluate --out <new folder>
```

Then `report.html`, `summary.md`, `sbom.cdx.json`, `evidence.json` and `remediation-plan.json` were left out.

## No path of a person

A fixture must not name a folder of a person's computer. There are two ways to get one that does not:

1. Take a project whose saved text has no such path. `DVWA` is one.
2. Replace the path. The saved output of the audit tool for ThreatByte (`raw/projects/1/python/1/stdout.json`) quotes a
   published advisory that has a local path twice. After the replay each was replaced by `[local path]`, the text of
   Audit's own cleaning. Then every digest that depends on the file was corrected: in `findings.json`, in
   `raw/comparison-context.json`, and in `raw/run.json` for all three.

In way 2 the folder is an edited copy and not the output of a run. When a repaired reader refuses a folder, the folder
and its file under the current number are made again in one pull request, with the test change alert. A change of an
existing fixture needs the owner's approval, and the pull request starts with the alert. The number stays, because no
rule of the plan changed. The old file under the number is deleted first, because `-update` writes over none.

`TestPlanFixturesNameNobody` searches every file here, a compressed one after it is unpacked.
`TestLifecycleLegacyBundles` replays each of the three folders.

## The bytes under a number

`TestPlanBytesChangeOnlyWithAlgorithm` fails with "the bytes changed: raise `algorithm`" when a record differs from its
file. After the number went up, this command writes the files of the new number. The files of an older number stay.

```bash
go test ./audit/cli -run TestPlanBytesChangeOnlyWithAlgorithm -update
```

**A green result does not say that the number may stay.** It covers only evidence like that of these three folders. They
have two steps in all, and none of a forced version, a step that needs another one, a fork, or steps in two places. The
number goes up for every change of a record's bytes for the same evidence, also for one that no folder here shows. When
a test of the record's bytes in `internal/remediationplan` or `audit/internal/plansteps` fails after a change of a rule,
raise `algorithm` too. Those tests do not say so themselves.
