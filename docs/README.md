# Zazzles documentation

[Project introduction](../README.md) · [Sample apps and project homes](samples/README.md) · [Hosted sample reports](https://zazzcode.github.io/zazzles/samples.html)

Start with a dependency audit of your repository, use its saved evidence to
plan and verify runtime and package fixes, then review Code Scan findings.
The tools also work independently.

| Question about Code Scan | Answer |
| --- | --- |
| What does it detect in my language? | [Weaknesses by language](scan/detection-capabilities.md#vulnerability-families) |
| Why is this in Review? | [How a result is decided](scan/interpreting-results.md#how-a-result-is-decided) |
| How do I run it in CI? | [Run in CI or on a schedule](automation.md) |
| How do I change a detector? | [Analyzer standard](../.zazz/standards/analyzers.md#decide-change-bind-add-a-form-or-create), after the [contributor setup](contributing.md#development-setup) |

<a id="table-of-contents"></a>
<a id="modules"></a>

| Area | Guide | Availability |
| --- | --- | --- |
| Dependency Audit | [Audit the repository and save a bundle](#dependency-audit) | Available for npm, pnpm, Yarn, Python, Composer and Maven, and for Gradle with an [inventory from the build](audit/guides/running.md#java-inventory-from-the-build). For Maven and Gradle: findings and fix targets, no upgrade plan yet |
| Remediation Framework | [Install the tools and verify fixes](#remediation-framework) | Available for findings of Dependency Audit and Code Scan. Fixes packages in npm, pnpm, Yarn 1 and 4, Python and PHP projects ([limits](remediation/README.md#when-these-rules-do-not-apply-in-full)) |
| Code Scan | [Scan source and review findings](#code-scan) | Available for JavaScript, TypeScript, Python and PHP |
| Recurring security maintenance | [Run Audit and Code Scan in CI or on a schedule](#recurring-security-maintenance) | Your own CI or scheduler |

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
- [Audit samples](samples/dependency-audit/README.md) include eleven reports with recommendation evidence
  and eleven [CycloneDX inventories](audit/guides/sbom.md). Check revision and coverage before comparing products.

<a id="fix-findings"></a>

## Remediation Framework

- [How the remediation agent works](remediation/README.md) lists its rules: what it does and why, what you
  see in a pull request and what you can change. It has separate parts for
  [packages and runtimes](remediation/audit/README.md) and for [your own code](remediation/scan/README.md).
- [Install Remediation Skills](agent/installing.md) for your local coding agent.
- [Check runtime support](agent/running-a-remediation.md#check-runtime-support-before-selecting-packages)
  before selecting package changes. Follow the [remediation walkthrough](agent/running-a-remediation.md)
  for trials, comparison, verification, agent review and owner approval.
- [From audit to fixed dependencies](dependency-remediation-flow.md) shows the whole way: audit, read the plan, let the
  agent make each pull request, merge or close it, audit again. It also says who does what. [Workflow coverage](agent/how-it-works.md)
  explains evidence, qualification and recovery.
- [Remediation philosophy](philosophy.md) describes repairs that preserve intended behavior
  and existing protection.

<a id="run-and-read-a-scan"></a>
<a id="look-up-coverage"></a>

## Code Scan

- [Build the scanner](scan/getting-started.md), [configure a decision model](scan/decision-models.md#credentials-and-local-environment)
  and [run a scan](scan/running-scans.md#run). Add `--run-manifest` for remediation and keep
  the complete run folder, including the manifest.
- [Interpret results](scan/interpreting-results.md) explains what each result means.
  [Glossary](scan/glossary.md) explains the labels in a report.
- [How Code Scan works](scan/how-it-works.md) follows one finding from start to end. Its
  [topic pages](scan/how-it-works.md#topics) give the strengths and limits of each part, from routes and middleware to the decision model.
- The [saved evidence workflow](agent/code-scan-evidence.md) lets a coding agent inspect each caller,
  compare rescans and prepare evidence for an independent review.
- [Detection capabilities](scan/detection-capabilities.md) lists what is found in which language and
  what is not. The [Code Scan index](scan/README.md) leads to every other guide.
- [Code Scan sample reports](samples/README.md) include instructions to
  [verify a sample finding](samples/README.md#verify-a-sample-finding).

<a id="run-in-ci"></a>

## Recurring security maintenance

- [Run in CI or on a schedule](automation.md) helps you choose what runs on pull requests and on
  a schedule, keep reports private and the provider key secret, and see what a judged scan costs.
  It has GitHub Actions and cron examples.
- [Dependency Audit CI and exit codes](audit/README.md#ci-and-exit-codes) covers severity gates
  and artifacts. [Code Scan CI/CD reports](scan/ci.md) covers source report artifacts.
- [From a fix to the owner's approval](agent/running-a-remediation.md#from-a-fix-to-the-owners-approval) describes the fix, its
  tests, the review by another agent, the fixes and the next review, until the owner approves.

<a id="shared-project-guides"></a>

## Understand the approach

- [How Code Scan differs from traditional SAST](../README.md#how-code-scan-differs-from-traditional-sast)
  and [what a decision model does](scan/decision-models.md#what-a-decision-model-does).
- [Technical approach](technical-approach.md) explains why Code Scan combines static analysis with a
  decision model, why it avoids [lists of libraries](technical-approach.md#generalize-detection), and how
  it compares with other tools. How it works inside is in the [architecture](../.zazz/architecture/README.md).
- [Scanner comparison](scan/scanner-comparison.md) scores Code Scan, Semgrep CE, Bearer, OpenGrep and CodeQL against
  known vulnerabilities in sample applications, in runs of 2026-11-24 to 2026-12-24. To run the others
  yourself: [Semgrep CE](../.zazz/evaluation/semgrep-ce-cheat-sheet.md),
  [Bearer](../.zazz/evaluation/bearer-cheat-sheet.md), [OpenGrep](../.zazz/evaluation/opengrep-cheat-sheet.md).

## Contribute

- [Contributor guide](contributing.md) covers setup, layout, verification and pull requests.
- [Audit and remediation rules](contributing.md#audit-and-remediation-rules) explains where new
  package-manager, framework and remediation rules belong.
- [Analyzer standard](../.zazz/standards/analyzers.md) says when to change, extend or add a Code Scan
  analyzer, and what such a change has to touch.
- [Markdown linting](markdown-linting.md) explains the documentation checks run in CI.
