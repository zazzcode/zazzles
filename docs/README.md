# Zazzles user documentation

Zazzles is organized into four modules under one repository: **Code Scan** (`scan/`, available
today), **Dependency Audit** (`audit/`, npm, pnpm, Python, and Composer-based PHP), **Remediation Skills** (`agent/`, in work), and
**Endpoint Probe** (`probe/`, planned).

<a id="table-of-contents"></a>

## Modules

| Module | Documentation | What it covers |
|---|---|---|
| **Code Scan** | [Code Scan user documentation](scan/README.md) | Setup, [decision-model](scan/decision-models.md#what-a-decision-model-does) judgment, result interpretation, coverage, and analysis rules |
| **Dependency Audit** | [Dependency Audit user documentation](audit/README.md) | Known vulnerable dependencies from npm, pnpm, Python, and Composer, with findings, HTML, and CI summaries. [Samples](samples/dependency-audit/README.md) |
| **Remediation Skills** | [Remediation Skills user documentation](agent/README.md) | Skills and playbooks your coding agent follows to fix findings from any source (Zazzles reports, other scanners' SARIF files or a SAST tool's API) through reviewed pull requests. In work |
| **Endpoint Probe** | [Endpoint Probe user documentation](probe/README.md) | Planned authorized endpoint checks starting with TLS and certificates (similar to TLS & certificate scanners such as Nuclei), with remediation guidance |

## Run and read a scan

| Guide | What it covers |
|---|---|
| [Getting started](scan/getting-started.md) | Compiler requirements, building the scanner and local configuration |
| [Running scans](scan/running-scans.md) | Judged scans, offline troubleshooting, scope, report output and scan limits |
| [Decision models](scan/decision-models.md) | Providers, credentials, bounded request evidence and spending controls |
| [Interpreting results](scan/interpreting-results.md) | Finding, poor-practice, Review and Protected outcomes, evidence, counts and remediation |
| [Sample reports](samples/README.md) | Saved HTML, JSON and SARIF, target revisions and a verification walkthrough |

## Run and read an audit

Dependency Audit supports npm, pnpm, Python, and Composer-based PHP projects.
[PHP setup](audit/install-tools.md#php-and-composer) · [PHP audit workflow](audit/how-it-works.md#php-audits)

| Guide | What it covers |
|---|---|
| [Dependency Audit overview](audit/README.md) | Run commands, flags and exit codes |
| [How audit works](audit/how-it-works.md) | Discovery, audit tools, artifacts and replay |
| [Install the audit tools](audit/install-tools.md) | Build, tool checks, lockfiles and CI |
| [Audit rules](audit/rules.md) | Scope, advisory counts, paths, fixes and limits |
| [Findings schema](audit/findings-schema.md) | Findings and run manifest formats |

## Look up coverage

- [Detection capabilities](scan/detection-capabilities.md) indexes weakness classes, CWE mappings, analyzer selectors and entry points.
- [Analysis rules](scan/analysis/README.md) explain how Zazzles interprets specific operations, guards and evidence.
- [Finding categories and terminology](scan/glossary.md) defines labels used in reports.
- [Next.js](scan/nextjs-support.md), [Python](scan/python-support.md), [PHP](scan/php-support.md), and [Symfony](scan/symfony-support.md) describe their entry and language boundaries.

## Shared project guides

- [Technical approach](technical-approach.md) explains source-backed analysis, decision validation and [generalized detection](technical-approach.md#generalize-detection).
- [Remediation philosophy](philosophy.md) explains how to preserve behavior and existing protection when fixing a finding.
- [CI/CD reports](scan/ci.md) covers report artifacts in build pipelines.
- [Contributing](contributing.md) covers repository layout, verification, pull requests and documentation ownership.
- [Scanner comparison](scan/scanner-comparison.md) scores Code Scan (with Gemini and gpt-6-luna), Semgrep CE and Bearer against the known vulnerabilities of four sample applications, and Code Scan alone on two more.
- [Semgrep CE comparison](scan/semgrep-ce-cheat-sheet.md) explains how to run a local comparison.

## First steps

[Build the scanner](scan/getting-started.md#compile), [configure a decision model](scan/decision-models.md#credentials-and-local-environment),
and [run a judged scan](scan/running-scans.md#run). Open the printed HTML path to inspect results.
