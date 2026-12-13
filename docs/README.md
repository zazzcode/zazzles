# Zazzles documentation

[Project introduction](../README.md) · [Hosted sample reports](https://zazzcode.github.io/zazzles/)

Start with a dependency audit of your repository, use its saved evidence to
plan and verify runtime and package fixes, then review Code Scan findings.
The tools also work independently.

<a id="table-of-contents"></a>
<a id="modules"></a>

| Area | Guide | Availability |
| --- | --- | --- |
| Dependency Audit | [Audit the repository and save a bundle](#dependency-audit) | Available for npm, pnpm, Python and Composer |
| Remediation Framework | [Install the tools and verify fixes](#remediation-framework) | Signed workflows for qualified locked npm and pnpm projects |
| Code Scan | [Scan source and review findings](#code-scan) | Available for JavaScript, TypeScript, Python and PHP |
| Recurring security maintenance | [Schedule audits and refresh drafts](#recurring-security-maintenance) | Operator-managed workflow |
| Endpoint Probe | [Review planned endpoint checks](#endpoint-probe) | Future Zazzles Pro module |

<a id="try-it"></a>
<a id="first-steps"></a>
<a id="run-and-read-an-audit"></a>
<a id="read-a-report"></a>

## Dependency Audit

- [Install the audit tools](audit/install-tools.md), [run an audit](audit/README.md#first-steps)
  and [keep the complete run folder](audit/rules.md#run-folders) for replay and remediation.
- [Audit rules](audit/rules.md) explains scope, counts, dependency paths and fix targets.
  [Advisory sources](audit/advisory-sources.md) covers OSV, NVD, KEV and EPSS.
- [How Audit works](audit/how-it-works.md) covers discovery, tools, artifacts and replay.
  See also the [findings schema](audit/findings-schema.md) and [saved-bundle queries](audit/query.md).
- [Audit sample reports](samples/dependency-audit/README.md) includes paired Code Scan reports
  with coverage and revision notes.

<a id="fix-findings"></a>

## Remediation Framework

- [Install Remediation Skills](agent/installing.md) for your local coding agent.
- [Check runtime support](agent/running-a-remediation.md#check-runtime-support-before-selecting-packages)
  before selecting package changes. Follow the [remediation walkthrough](agent/running-a-remediation.md)
  for trials, comparison, verification and draft review.
- [From audit to fixed dependencies](dependency-remediation-flow.md) explains Audit, the
  controller and the coding agent's responsibilities. [Workflow coverage](agent/how-it-works.md)
  explains evidence, qualification and recovery.
- [Remediation philosophy](philosophy.md) describes repairs that preserve intended behavior
  and existing protection.

<a id="run-and-read-a-scan"></a>
<a id="look-up-coverage"></a>

## Code Scan

- [Build the scanner](scan/getting-started.md), [configure a decision model](scan/decision-models.md#credentials-and-local-environment)
  and [run a scan](scan/running-scans.md#run). Keep the HTML, JSON and SARIF in the printed run folder.
- [Interpret results](scan/interpreting-results.md) and use the [source handoff](agent/how-it-works.md#code-scan-handoff)
  to carry approved findings into issue tracking and independent verification.
  [Finding categories](scan/glossary.md) explains report labels.
- [Detection capabilities](scan/detection-capabilities.md) and the [analysis rules](scan/analysis/README.md)
  cover claim evidence and applicability. See language and framework guides for
  [Next.js](scan/nextjs-support.md), [Python](scan/python-support.md), [PHP](scan/php-support.md)
  and [Symfony](scan/symfony-support.md).
- [Code Scan sample reports](samples/README.md) include instructions to
  [verify a sample finding](samples/README.md#verify-a-sample-finding).

<a id="run-in-ci"></a>

## Recurring security maintenance

- [Recurring maintenance workflow](../README.md#recurring-security-maintenance) explains
  scheduling periodic Audit runs and using fresh evidence in authorized draft updates.
- [Dependency Audit CI and exit codes](audit/README.md#ci-and-exit-codes) covers severity gates
  and artifacts. [Code Scan CI/CD reports](scan/ci.md) covers source report artifacts.
- [Work in draft PRs](agent/running-a-remediation.md#work-in-draft-prs) describes verification,
  independent review and owner approval on the latest head.

## Endpoint Probe

[Endpoint Probe scope](probe/README.md) describes authorized TLS and certificate checks planned
for Zazzles Pro. [Zazzles editions](../README.md#editions) explains the edition roadmap.

<a id="shared-project-guides"></a>

## Understand the approach

- [How Code Scan differs from traditional SAST](../README.md#how-code-scan-differs-from-traditional-sast)
  and [what a decision model does](scan/decision-models.md#what-a-decision-model-does).
- [Technical approach](technical-approach.md) explains source evidence, validation and
  [generalized detection](technical-approach.md#generalize-detection).
- [Scanner comparison](scan/scanner-comparison.md) scores Code Scan, Semgrep CE and Bearer against
  known vulnerabilities in sample applications. [Semgrep CE comparison](scan/semgrep-ce-cheat-sheet.md)
  explains how to run a local comparison.

## Contribute

- [Contributor guide](contributing.md) covers setup, layout, verification and pull requests.
- [Audit and remediation rules](contributing.md#audit-and-remediation-rules) explains where new
  package-manager, framework and remediation rules belong.
- [Markdown linting](markdown-linting.md) explains the documentation checks run in CI.
