# Code Scan user documentation

[Zazzles documentation](../README.md) · [Code Scan module](../../scan/README.md) · [Project introduction](../../README.md)

**Code Scan** (`scan/`) analyzes JavaScript, TypeScript, Python, and PHP source for security
vulnerabilities, evidence gaps, and code smells or poor coding practices that can impact security
or performance. Static analysis records evidence for individual security claims.
An optional decision model assesses those claims, and Code Scan checks its answers
against the recorded evidence before classifying them.

## Run and read a scan

| Guide | What it covers |
|---|---|
| [Getting started](getting-started.md) | Compiler requirements, building the scanner, and local configuration |
| [Running scans](running-scans.md) | Judged scans, offline troubleshooting, scope, report output, and scan limits |
| [Decision models](decision-models.md) | Providers, credentials, bounded request evidence, and rate controls |
| [Interpreting results](interpreting-results.md) | Report outcomes and evidence by endpoint, resolver, method, caller or Finding ID |
| [Saved evidence for remediation](../agent/code-scan-evidence.md) | Private intake, comparison, and verification with independently retained evidence |
| [Rescan one caller](running-scans.md#rescan-one-caller-during-a-repair) | Choose a registration file and exact entry while iterating on a repair |
| [Saved evidence lookup benchmark](saved-evidence-benchmark.md) | Measured file reads, preparation, and lookup timing |
| [Saved findings JSON](findings-schema.md) | Version and export compatibility, persisted evidence, and the reader contract |
| [CI/CD reports](ci.md) | Producing and retaining report artifacts in build pipelines |
| [Sample reports](../samples/README.md) | Saved HTML, JSON, and SARIF outputs, target revisions, and a verification walkthrough |

## Coverage and analysis rules

- [Detection capabilities](detection-capabilities.md) indexes weakness classes, CWE mappings,
  `--only-family` selectors, supported entry points, and framework practice checks.
- [Analysis rules](analysis/README.md) explain how Scan interprets operations, guards, evidence,
  and poor-practice findings.
- [Protection forms](protection-forms.md) lists the JavaScript and TypeScript repair shapes a
  rescan records as protection, those the decision model judges, and common ones it does not
  recognize.
- [Finding categories and terminology](glossary.md) defines labels used in reports.
- [Next.js](nextjs-support.md), [Python](python-support.md), [PHP](php-support.md), and
  [Symfony](symfony-support.md) describe their entry and language boundaries.
- [Scanner comparison](scanner-comparison.md) scores Code Scan (with Gemini and gpt-6-luna), Semgrep CE
  and Bearer against the known vulnerabilities of four sample applications, and Code Scan alone on
  two more.
- [Semgrep CE comparison](semgrep-ce-cheat-sheet.md) explains how to run a local comparison.

## Shared project guides

- [How Code Scan works](../technical-approach.md#source-backed-analysis-with-constrained-semantic-judgment) explains security claims, source-backed analysis, decision validation and
  [why detection is generalized](../technical-approach.md#generalize-detection) rather than listed per driver or framework.
- [Remediation philosophy](../philosophy.md) explains how to preserve behavior and existing protections.
- [Contributing](../contributing.md) covers repository layout, verification, and pull requests.
