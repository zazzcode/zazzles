# Code Scan

[Zazzles modules](../README.md#modules) · [Code Scan user docs](../docs/scan/README.md)

This directory holds **Code Scan**, the `scan` command. It traces how untrusted input reaches
sensitive operations in JavaScript, TypeScript, Python, PHP and
[selected Java handlers](../docs/scan/running-scans.md#java-scan-scope-and-coverage).
An optional decision model assesses the checks along each path. [What Code Scan does](../README.md#code-scan)

| Path | Contents |
|---|---|
| [cmd/scan](cmd/scan/) | The canonical `scan` command. The root [cmd/scan](../cmd/scan/) is a compatibility entry point that builds the same executable |
| [cli](cli/) | Flag parsing, pipeline wiring, request pacing and export modes |
| [internal](internal/) | Language adapters, analyzers, pipeline, decision-model judge and reporting packages |

**Use it:** [setup](../docs/scan/getting-started.md) · [running scans](../docs/scan/running-scans.md) ·
[reading results](../docs/scan/interpreting-results.md) · [coverage](../docs/scan/detection-capabilities.md) ·
[sample reports](../docs/samples/README.md)

**Change it:** [contributor guide](../docs/contributing.md) ·
[where to change Scan](../.zazz/architecture/README.md#changing-a-language-reader-or-analyzer) ·
[package map](../.zazz/architecture/README.md#11-implemented-package-boundaries) ·
[analysis rules](../docs/scan/analysis/README.md)
