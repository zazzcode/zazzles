# A large project gets its run manifest

## Capability and authorization

Owner direction, 2026-12-15: one of the small scanner fixes. It is fix S8 of the detection parity plan
([standalone fixes](detection-parity/standalone-fixes.md#s8-run-manifest-over-its-size-limit)) and follows its
[shared contract](detection-parity/contract.md). Branch `scan-manifest-limit`, one draft pull request to `stage`.

## Problem

A scan of a large project writes `findings.json` and then fails:

```text
scan: output bundle incomplete at …/run-3901500306: size_limit: encoded manifest exceeds byte limit
```

The run has no manifest, no HTML and no SARIF, and remediation cannot use it. The limit is 16 MiB. The largest saved application
(2,214 entries, 3,470 records) already needs 15.5 MiB.

## Measurement

| Project | Entries | Records | Findings | Manifest |
| --- | ---: | ---: | ---: | ---: |
| Generated PHP pages, three records each | 5,000 | 15,000 | 287 MiB | 67 MiB |
| Largest saved application | 2,214 | 3,470 | 229 MiB | 15.5 MiB |
| The other saved applications | up to 193 | up to 350 | up to 49 MiB | up to 2.6 MiB |

About two thirds of the largest manifest is one row for each claim, so it grows with the findings. In the saved applications it has 4 to 21 percent of their size, and 29 percent in one small set of test pages.

## Behavior

1. The manifest may have 128 MiB, for the scanner and for the Agent. Findings keep 512 MiB. The form of the manifest does not change,
   so there is no new version. A scanner or Agent from before this change refuses a manifest over 16 MiB.
2. Limits of other files that shared the number keep 16 MiB: one tracked file or Git object of the target, and the output of one Git
   command in the Agent.
3. A manifest over the limit still ends the run with exit 1. The message gives the size and the limit, says that `findings.json` is
   complete, and names the way out: a scan of a part of the project.

## Limits

The Agent also reads at most 1,000,000 references in one request. The largest saved application has between 500,000 and 750,000. The generated
project has more than 1,000,000 and is refused there with `size_limit: indexed relations exceed limit`. A comparison reads two scans
under the same limit. This is S17 of the [standalone fixes](detection-parity/standalone-fixes.md).

## Tests and acceptance

1. A run over a lowered limit: the message, complete findings and no manifest. The Agent reads a file at the limit of the scanner and
   refuses one byte more.
2. The generated project: a valid manifest that `--validate-run` accepts. Before the change the same scan fails.
3. The saved applications give the same records and manifests.
4. The checks of the [contributor guide](../../../docs/contributing.md#verification). No paid check: no request changes.
