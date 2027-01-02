# Zazzles

Zazzles audits your dependencies, scans your code, and guides your coding agent through the fixes.
It finds known vulnerabilities in the packages you use, and weaknesses, security code smells and
poor practices in the code you wrote. It's free and open source.

## Why use Zazzles with a coding agent?

Asking a coding agent to fix a repository leaves it to choose what to inspect and how to
check its own work. A second pass can reach a different conclusion or skip a caller.
If five routes share a database query, a passing test for one route leaves four to verify.

Zazzles uses traditional, deterministic algorithms to inventory dependencies and trace
supported callers.
[Code Scan](#code-scan) records findings, protections and coverage gaps in a common report
across supported languages. When judgment is needed, a [decision model](docs/scan/decision-models.md)
can assess a focused question, such as whether an existing check protects a particular caller.

With the same evidence, tool version and policy, deterministic checks repeat the same
comparisons. A model's answer can vary. Zazzles records those judgments separately so
reviewers can distinguish a change in the code from a different assessment or a gap in
coverage. A missing finding alone cannot prove that a repair worked.

Your coding agent can [look up just the relevant evidence](docs/agent/code-scan-evidence.md)
and spend its context on the repair, its tests and the review. This avoids sending the
whole repository back to a high-end model for every verification pass. The complete
records stay available for [independent verification](docs/agent/code-scan-evidence.md)
against a fresh scan and behavior tests. You decide what to merge.

<a id="modules"></a>

## How the modules fit together

A list of problems is only the start. Zazzles takes you from the list to fixes that are tested,
reviewed and ready for your approval:

- **Know which packages put you at risk.** [Dependency Audit](#dependency-audit) shows the known
  vulnerabilities in the packages you use, how each one got into your project and what you can upgrade to.
- **Find the weak spots in your own code.** [Code Scan](#code-scan) shows where a request can reach a
  dangerous operation, what already protects it and what is still open, with the source beside it.
- **Get them fixed.** The [Remediation Framework](#remediation-framework) guides your own coding agent
  through both lists: it repairs, tests and has every change reviewed. You decide what to merge.
- **Catch what is new.** [Run both again](#recurring-security-maintenance) in your CI or on a schedule,
  because your code changes, and new vulnerabilities are published for packages that you already use.

Start where you need it most: Dependency Audit and Code Scan also run on their own.

<a id="what-makes-zazzles-different"></a>

## Dependency Audit

Audit a repository with npm, pnpm, Yarn, pinned Python inputs, Composer lockfiles, or Maven projects.
A Gradle project needs an [inventory that its build writes](docs/audit/guides/running.md#java-inventory-from-the-build).
Dependency Audit reports affected versions, advisory sources, dependency paths,
production and development scope, and possible fix targets. It also reports
Node.js, Python, PHP and Java runtime lifecycle evidence from repository declarations
and supplied observations. Check project coverage and unresolved evidence before
acting on the totals. Audit does not check GitHub Actions or scan container images
([known limitations](docs/audit/README.md#known-limitations)).
[Dependency Audit guide](docs/audit/README.md) · [Audit rules](docs/audit/rules.md)

### Run Dependency Audit

Put the `audit` executable and the target's package-manager audit tools on your
PATH. Set `TARGET` to the trusted application repository, and choose a new or
empty run directory outside both the target and the Zazzles checkout.

```bash
TARGET=/path/to/application
EVIDENCE="$HOME/zazzles-evidence/my-app"
AUDIT_RUN="$EVIDENCE/audit-baseline"
audit run --target "$TARGET" --out "$AUDIT_RUN" --no-input --remediation-facts
```

Open `$AUDIT_RUN/report.html` in your browser and start with the run conditions,
coverage and runtime lifecycle. Keep the **complete run directory** as the
baseline. It includes `findings.json`, `summary.md`, `digest.md`, `raw/` and any
companion files, including `remediation.json` when available. The plan of the repair is
`remediation-plan.json`, and its page for you is `remediation-plan.html`. Keep a separate
directory for each new audit. Retain the baseline revision and restrict access
to raw evidence, which may contain private paths or registry data. CI can keep
the full directory as an artifact even when a threshold is met or coverage is incomplete.
[Run folder contents](docs/audit/how-it-works.md#files-in-a-run) · [Replay and storage rules](docs/audit/rules.md#run-folders)

Use the following examples from a directory outside the target if you want to
limit the audit to one ecosystem.
[Audit setup](docs/audit/install-tools.md) · [Contributor builds](docs/contributing.md#development-setup)

With `--remediation-facts`, Audit names the runtime version line to move to when a
runtime has reached its end of life or is close to it.

#### Audit a Node.js app with npm, pnpm or Yarn

Install the package manager your app uses. Audit runs npm for `package-lock.json` and pnpm for
`pnpm-lock.yaml`. For `yarn.lock`, Yarn 1 or later, it runs OSV-Scanner and Yarn need not be
installed. Set `TARGET` to the app or repository directory.
[Node.js setup](docs/audit/install-tools.md#nodejs-npm-and-pnpm) · [Yarn](docs/audit/install-tools.md#yarn)

```bash
audit run --target "$TARGET" --ecosystems npm,pnpm,yarn --no-input --out ./audit-results
```

Open `audit-results/report.html` to review advisories for direct and transitive dependencies.
Add `--remediation-facts` for candidate recommendations and `--package-freshness` for
npm, pnpm and Yarn publication and update evidence.
[Read candidate recommendations](docs/audit/README.md#read-candidate-recommendations)

#### Audit a Python app

Install pip-audit for pinned requirements or OSV-Scanner for Python lockfiles. If a project
has both, Audit uses its lockfiles. Point `TARGET` at the application or repository root.

```bash
audit run --target "$TARGET" --ecosystems python --no-input --out ./audit-python
```

Open `audit-python/report.html` and check coverage before reviewing findings.
[Python setup](docs/audit/install-tools.md#python) ·
[How Python audits work](docs/audit/how-it-works.md#python-audits)

#### Audit a PHP app with Composer

Install PHP and Composer. Set `TARGET` to the app or repository directory containing
`composer.json` and `composer.lock`.

```bash
audit run --target "$TARGET" --ecosystems php --no-input --out ./audit-php
```

Open `audit-php/report.html` to review advisory findings and abandoned packages. The audit covers
direct and transitive Composer packages in production and development. It reports PHP runtime
lifecycle separately from its assessment of locked packages.
[PHP setup](docs/audit/install-tools.md#php-and-composer) ·
[How PHP audits work](docs/audit/how-it-works.md#php-audits) ·
[Runtime lifecycle](docs/audit/how-it-works.md#runtime-lifecycle)

### Dependency Audit sample reports

[Browse the eleven examples](docs/samples/dependency-audit/README.md) or open the [hosted reports](https://zazzcode.github.io/zazzles/samples.html).
[Juice Shop](https://github.com/juice-shop/juice-shop), [Vulnerable Next.js](https://github.com/zazzcode/vuln-nextjs), [VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony), [ThreatByte](https://github.com/anotherik/ThreatByte), [Capital](https://github.com/Checkmarx/capital),
[Damn Vulnerable GraphQL Application](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application),
[vulnapp-python](https://github.com/AquilaX-AI/vulnapp-python), [vuln-django-play-plus](https://github.com/zazzcode/vuln-django-play-plus), [DVWA](https://github.com/digininja/DVWA)
and [two Yarn workspace samples](docs/samples/dependency-audit/README.md#yarn-samples) include [Audit reports, findings and recommendation evidence](docs/samples/dependency-audit/README.md)
and a separate [CycloneDX SBOM](docs/audit/guides/sbom.md). Check revision and scope before comparing products.

<a id="zazzles-agent"></a>
<a id="remediation-skills"></a>

## Remediation Framework

Run the installer from a trusted Zazzles checkout against an authorized
application checkout. It installs the `remediate` skill and target-local Go tools
on macOS or Linux. Commit the installed files, then let your coding agent open the
installed `.zazzles/SETUP.md` and follow it. It begins with the project's text, runs the
Audit and remediates from its result.
[Install step by step](docs/agent/installing.md#start-here)

```bash
installer=/path/to/trusted/zazzles/agent/install/install.sh
"$installer" install --target "$TARGET"
"$installer" verify --target "$TARGET"
```

Check runtime support before selecting package updates. Audit's plan gives the order, mostly
the updates that run on today's version, then the runtime, then the packages that need it. Trial changes
in an authorized environment, run clean installs and behavior tests, and verify
both production and all-dependency outcomes with fresh Audit evidence for the
exact revision. The quick-start bundle above supports planning.

The framework fixes packages in npm, pnpm, Yarn 1 and 4, Python and PHP projects, and no Maven or Gradle projects yet.
[Limits](docs/remediation/README.md#when-these-rules-do-not-apply-in-full)

The framework also has steps that sign each result. They do not work with an
ordinary Audit run yet, so the agent reports its result as unsigned.
[Signed steps today](docs/agent/running-a-remediation.md#signed-steps-and-a-real-capture)

[Runtime prerequisites](docs/agent/running-a-remediation.md#check-runtime-support-before-selecting-packages) ·
[Qualify the baseline](docs/agent/running-a-remediation.md#capture-and-inspect-the-baseline) ·
[Coverage limits](docs/agent/how-it-works.md#coverage-limits)

An authorized agent fixes a finding, adds the tests that are missing and opens a
pull request. Another agent reviews it, problems are fixed, and the new version is
reviewed again. Once the review passes, the pull request waits for the owner, who
approves it and decides what to merge.
[What the agent does, and why](docs/remediation/README.md) ·
[From a fix to the owner's approval](docs/agent/running-a-remediation.md#from-a-fix-to-the-owners-approval) ·
[From audit to fixed dependencies, step by step](docs/dependency-remediation-flow.md) · [Remediation philosophy](docs/philosophy.md)

## Code Scan

Code Scan reads the source of an application and never runs it. It finds operations that can be
dangerous, such as a database query, a shell command or a redirect. It follows the values and checks
that lead to them and reports each operation under the entry that reaches it: an HTTP endpoint and
method, a page, a GraphQL resolver or a gRPC method.

It reads JavaScript, TypeScript, Python and PHP. Coverage is not equal: some weaknesses have no check
for Python or PHP, and only the listed frameworks and forms are found.
[What it detects in each language](docs/scan/detection-capabilities.md#vulnerability-families) ·
[Supported frameworks and entries](docs/scan/detection-capabilities.md#languages-and-entry-points)

<a id="how-the-decision-model-judges-a-result"></a><a id="how-it-works"></a><a id="how-scan-works"></a>
<a id="why-a-decision-model"></a><a id="what-exists-today"></a><a id="scan-current-implementation"></a>
<a id="entry-use-cases-and-delivery-status"></a><a id="current-coverage"></a>

**How it decides.** The scanner records what it can show in the source: the operation, the values that
reach it, the checks on the way and what it could not follow. A [decision model](docs/scan/decision-models.md#what-a-decision-model-does)
answers closed questions about that evidence, for example whether a request can change what a query
does or only which value it looks up. Scanner rules compare the answers with the evidence and set the
result, and a question that stays open becomes Review, never a safe result.
[How Code Scan decides a result](docs/scan/interpreting-results.md#how-a-result-is-decided)

<a id="setup"></a><a id="1-build-the-scanner"></a><a id="2-configure-openai-luna-decisions"></a>
<a id="optional-use-google-gemini-decisions-instead"></a><a id="run"></a><a id="3-scan-and-open-the-report"></a>
<a id="1-get-code-scan"></a><a id="2-configure-a-decision-model"></a><a id="3-run-a-scan-with-your-model"></a>

### Quick start

[Build `scan`](docs/scan/getting-started.md), put it on your PATH and
[set the key of one provider](docs/scan/decision-models.md#credentials-and-local-environment). The example uses Gemini,
which we recommend; with an OpenAI key write `--judge openai` and set
`JUDGE_DECISION_MODEL=gpt-6-luna`. If you also update dependencies, do that first and scan the updated revision.

```bash
TARGET=/path/to/application
EVIDENCE="$HOME/zazzles-evidence/my-app"
scan --analyze --judge gemini --run-manifest --repository-id my-app \
  --output-dir "$EVIDENCE/scan" "$TARGET"
```

- `--judge` sends excerpts of your source to the provider, which charges for the requests. Every finding
  that needs a judgment is judged. [Providers, pacing and spending](docs/scan/decision-models.md).
  Without `--judge` nothing is sent, and only what the scanner's own rules settle is decided.
- `--run-manifest` writes `scan-run.json`, which records what was read and judged. It needs macOS or
  Linux. Replace `my-app` with a stable label for your repository.

Open `findings.html` in the folder that the scan prints. Keep the whole folder: `findings.json` holds all
evidence, and `findings.sarif` is for other tools. Reports contain source code, so protect them like
your source. Exit status 0 means that the scan ran, not that the application is safe.
[All options](docs/scan/running-scans.md) · [Keep a run as proof](docs/agent/code-scan-evidence.md#bind-a-retained-run)

<a id="interpret-results"></a><a id="saved-results"></a><a id="explore-sample-findings"></a>
<a id="verify-a-sample-finding-yourself"></a><a id="read-the-results"></a><a id="review-findings-and-prioritize-issues"></a><a id="focused-lookup-for-coding-agents"></a>

### Read the result

| Result | What it says | What to do |
| --- | --- | --- |
| Confirmed vulnerability | The source establishes a weakness that an attacker can use | Repair it and check the repair with a test |
| Confirmed data exposure | The code sends sensitive data to a place or a person that should not get it | Stop the disclosure and check the repair with a test |
| Poor practice | The construction is weak; its effect on security is not shown | Repair it and check the repair with a test |
| Review | Neither a problem nor a protection is established | Answer the open question that the record names |
| Protected | A control covers this operation for the named weakness | Keep the control |
| Not applicable | The named weakness does not apply to this operation | Nothing for this weakness |

Each result holds for one weakness at one operation, not for the whole entry or application. Put findings
in order by impact, exposure and existing controls: the report has no severity. A shorter list after a
change can also mean that the new scan covered less, so compare the coverage of both runs before you
close a finding. In an issue for a finding, name the revision, the Finding ID and the entry, and copy no
source into a tracker that more people can read. A coding agent can read
[one entry or finding](docs/agent/code-scan-evidence.md) of a saved report instead of the whole report.
[Interpreting results](docs/scan/interpreting-results.md) ·
[Compare two runs](docs/agent/code-scan-evidence.md#compare-two-saved-runs) ·
[Hosted samples](https://zazzcode.github.io/zazzles/samples.html) ·
[Verify a sample finding](docs/samples/README.md#verify-a-sample-finding)

### How Code Scan differs from traditional SAST

Like other static analysis (SAST), Code Scan follows values through source without running it. What differs
is how the work is split: **the scanner records facts from the code, and a decision model judges what they
mean.**

- **The scanner does the reliable part.** It parses the code, follows values to an operation, and records the
  checks on the way and everything that it could not follow. It records SQL text that reaches any call, and in
  JavaScript and TypeScript calls on a MongoDB client traced to the package, without a list of drivers or methods.
  Other operations still need a library or framework that it knows.
- **The model judges the project's own code.** Whether your own validator stops an attack depends on reading
  the code the way a reviewer does, and a validator that the project wrote is on no list of rules.
- **Closed questions keep it checkable.** The model chooses from a fixed set of answers, and the scanner sets
  the result from the answer and the evidence. "Cannot tell" becomes Review, never Protected, and code that the
  scan did not read never counts as a protection. Open questions and protections are shown beside the findings,
  each with its source.
- **Missing protections (planned, no result today).** The same split is planned for controls that are absent,
  such as a limit on login attempts or an XML parser that loads external entities: the scanner will record what
  is registered and which options a call gets, and the model will judge whether the control is missing. The
  design needs no list of the libraries that provide a control.
  [The design and the planned checks](docs/technical-approach.md#missing-protections)
- **A better model can improve it without new detection rules.** The judgment is in the model, not in
  hand-written rules, so a better model can raise accuracy with the same facts and questions. That is not
  automatic: a new model is measured on the same requests before it becomes the standard, the provider's adapter
  must accept its name ([which names](docs/scan/decision-models.md#credentials-and-local-environment)), and one
  scan always uses one model. [Decision models](docs/scan/decision-models.md)

The model can be wrong and its answers can vary between runs. Mature tools read more languages and
frameworks. [Technical approach](docs/technical-approach.md)

<a id="how-fast-is-a-scan"></a><a id="offline-development-and-troubleshooting"></a>

### Scanner comparison

On five JavaScript and PHP applications that are vulnerable on purpose, one of them our own, Code Scan with Google Gemini
`gemini-decision-1`, the model we recommend, detected most of the known vulnerabilities with the fewest
false positives:

| Scanner | Detected, of 206 known | False positives |
|---|---:|---:|
| **Zazzles Code Scan** | **165** | **18** |
| OpenGrep | 52 | 78 |
| Semgrep CE | 47 | 75 |
| Bearer | 45 | 74 |

CodeQL is not in this table because it cannot read PHP; the full comparison has its results. Python support
is still being tuned: on three Python applications Code Scan detected 62 of 277, and the other scanners 59
to 91. The runs are of 2026-12-22 to 2026-12-24. Code Scan ran once on each application, and its model can
answer differently in another run. Code Scan was developed on the five applications, and most of their answer keys hold only kinds of weakness that it checks. So the numbers do not
show how it does on other code.
[Results, misses, false positives and limits](docs/scan/scanner-comparison.md) ·
[Scan speed](docs/scan/running-scans.md#scan-speed)

## Recurring security maintenance

Run Dependency Audit and Code Scan in your own CI or scheduler. Audit can gate pull
requests; a full judged scan runs on a schedule your team chooses. Keep the reports
where only people who may read the source can see them. Zazzles has no built-in
scheduler. A person starts remediation and decides which reviewed pull requests to merge. To see what
changed since the last run, compare two kept Audit folders with
`audit compare --before <previous run>/audit --after <this run>/audit`.
[Run in CI or on a schedule](docs/automation.md) · [Compare two saved audits](docs/audit/query.md#compare-two-saved-audits) ·
[From a fix to the owner's approval](docs/agent/running-a-remediation.md#from-a-fix-to-the-owners-approval)

<a id="project-direction"></a>
<a id="project-goals-scan-inspect-audit-and-fix"></a>
<a id="project-goals-scan-audit-and-fix"></a>
<a id="project-goals-scan-quality-audit-and-fix"></a>
<a id="the-vision-scan-inspect-audit-and-fix"></a>

## Editions

**Zazzles** is free and open source. This repository includes Dependency Audit,
the Remediation Framework and Code Scan. You can use all three.
Finding and fixing your vulnerabilities is always open source and free.
[Decision model providers](docs/scan/decision-models.md#rate-and-spending-configuration) may charge for usage.

**Zazzles Platform** is the planned paid product for enterprises. It is for analyzing, tracking and
visualizing reports and remediation across the whole organization.

<a id="documentation"></a>
<a id="contributing"></a>

## Documentation and contributing

Use the [user documentation](docs/README.md) for task guides and the
[implementation plan](.zazz/project/implementation-plan.md) for delivery status.
Contributors open draft pull requests against `stage`.
[Contributor guide](docs/contributing.md) · [Markdown lint guide](docs/markdown-linting.md)

## License

Zazzles is licensed under the [GNU General Public License, version 3](LICENSE), with an
[output exception](OUTPUT-EXCEPTION.md) that lets you use and share the reports it generates under
terms of your choice. Third-party material in [sample reports](docs/samples/README.md) and test
fixtures remains under its own terms; see the license files and notes beside it.
