# Zazzles documentation

[Project introduction](../README.md) · [Hosted sample reports](https://zazzcode.github.io/zazzles/)

Zazzles is a modular security system. Start with the module you want to use, or jump to a task
below.

<a id="table-of-contents"></a>
<a id="modules"></a>

| Module | What it does | Status | Guide |
|---|---|---|---|
| **Code Scan** | Traces how untrusted input reaches sensitive operations in JavaScript, TypeScript, Python and PHP source, and has a decision model judge the checks along the way | Available | [Code Scan guide](scan/README.md) |
| **Dependency Audit** | Finds known-vulnerable npm, pnpm, Python and Composer dependencies and adds advisory detail, dependency paths and fix targets | Available | [Dependency Audit guide](audit/README.md) |
| **Remediation Framework** | Dependency remediation skills, an opt-in signed workflow and Code Scan handoff | In work | [Remediation Framework](agent/README.md) |
| **Endpoint Probe** | Read-only checks of TLS and certificate settings on endpoints you own or are authorized to test | In work | [Endpoint Probe](probe/README.md) |

<a id="first-steps"></a>

## Try it

**See results first.** Open the [hosted sample reports](https://zazzcode.github.io/zazzles/) in a
browser; no install or API key is needed. The [Code Scan samples](samples/README.md) and
[Dependency Audit samples](samples/dependency-audit/README.md) explain what each report covers.

**Run Code Scan.**
[Build the scanner](scan/getting-started.md) ·
[configure a decision model](scan/decision-models.md#credentials-and-local-environment) ·
[run a judged scan](scan/running-scans.md#run)

**Run Dependency Audit.**
[Install the audit tools](audit/install-tools.md) ·
[run an audit](audit/README.md#first-steps)

<a id="run-and-read-a-scan"></a>
<a id="run-and-read-an-audit"></a>

## Read a report

| Module | Guide | What it covers |
|---|---|---|
| Code Scan | [Interpreting results](scan/interpreting-results.md) | Confirmed, poor-practice, Review and Protected outcomes, evidence, counts and remediation |
| Code Scan | [Finding categories and terminology](scan/glossary.md) | Labels used in reports |
| Code Scan | [Verify a sample finding](samples/README.md#verify-a-sample-finding) | Check a reported finding against the source yourself |
| Dependency Audit | [Audit rules](audit/rules.md) | Scope, advisory counts, dependency paths, fix targets and limits |
| Dependency Audit | [How audit works](audit/how-it-works.md) | Discovery, audit tools, artifacts and replay |
| Dependency Audit | [Findings schema](audit/findings-schema.md) | The findings file read by coding agents, CI and other tools |
| Dependency Audit | [Query a saved audit](audit/query.md) | Narrow questions about a saved run folder, offline, with `audit query` |

## Fix findings

- [From audit to fixed dependencies](dependency-remediation-flow.md) explains what Dependency Audit
  decides, what the Remediation Framework plans and what your coding agent does, and the three
  rule layers behind them.
- [Remediation philosophy](philosophy.md) explains how to fix a finding while preserving intended
  behavior and existing protection.
- [How remediation works](agent/how-it-works.md) describes the architecture, evidence and grouping algorithm.
- [Run a remediation](agent/running-a-remediation.md) covers the default skills and opt-in workflow.
- [Automate mixed runs](agent/remediation-program.md#unattended-mixed-runs) connects dependency and Code Scan work.

## Run in CI

- [Code Scan CI/CD reports](scan/ci.md) covers report artifacts in build pipelines.
- [Dependency Audit CI and exit codes](audit/README.md#ci-and-exit-codes) covers severity gates and
  job summaries.

<a id="look-up-coverage"></a>

## Look up coverage

- [Detection capabilities](scan/detection-capabilities.md) indexes weakness classes, CWE mappings,
  analyzer selectors and entry points.
- [Analysis rules](scan/analysis/README.md) explain how Code Scan interprets specific operations,
  guards and evidence.
- [Next.js](scan/nextjs-support.md), [Python](scan/python-support.md), [PHP](scan/php-support.md)
  and [Symfony](scan/symfony-support.md) describe their entry and language boundaries.
- [Advisory sources](audit/advisory-sources.md) explains what Dependency Audit looks up in OSV, NVD,
  KEV and EPSS.

<a id="shared-project-guides"></a>

## Understand the approach

- [How Code Scan differs from traditional SAST](../README.md#how-code-scan-differs-from-traditional-sast)
  and [what a decision model does](scan/decision-models.md#what-a-decision-model-does).
- [Technical approach](technical-approach.md) explains source-backed analysis, evidence validation
  and [generalized detection](technical-approach.md#generalize-detection).
- [Scanner comparison](scan/scanner-comparison.md) scores Code Scan, Semgrep CE and Bearer against
  the known vulnerabilities of sample applications, misses included.
- [Semgrep CE comparison](scan/semgrep-ce-cheat-sheet.md) explains how to run a local comparison.

## Contribute

- [Contributing](contributing.md) covers development setup, repository layout, verification, pull
  requests and documentation ownership.
- [Audit and remediation rules](contributing.md#audit-and-remediation-rules) explains where a new
  package-manager, framework or remediation rule belongs and how it is tested.
- [Markdown linting](markdown-linting.md) explains the documentation checks run in CI.
