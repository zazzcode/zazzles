# Zazzles

Zazzles is a modular, open-source toolkit for improving application security and code quality.
It detects vulnerabilities in third-party dependencies and application code, flags risky coding
practices, and gives your coding agent a framework for automating fixes.

## Why use Zazzles with a coding agent?

Asking a coding agent to fix a repository leaves it to choose what to inspect and how to
check its own work. A second pass can reach a different conclusion or skip a caller.
If five routes share a database query, a passing test for one route leaves four to verify.

Zazzles uses deterministic Go code to inventory dependencies and trace supported callers.
[Code Scan](#code-scan) records findings, protections and coverage gaps in a common report
across supported languages. When judgment is needed, a [decision model](docs/scan/decision-models.md)
can assess a focused question, such as whether an existing check protects a particular caller.

With the same evidence, tool version and policy, deterministic checks repeat the same
comparisons. A model's answer can vary. Zazzles records those judgments separately so
reviewers can distinguish a change in the code from a different assessment or a gap in
coverage. A missing finding alone cannot prove that a repair worked.

Your coding agent can [look up just the relevant evidence](#focused-lookup-for-coding-agents)
and spend its context on the repair, tests and draft pull request. This avoids sending the
whole repository back to a high-end model for every verification pass. The complete
records stay available for [independent verification](docs/agent/code-scan-evidence.md)
against a fresh scan and behavior tests. You decide what to merge.

<a id="modules"></a>

## How the modules fit together

1. Run [Dependency Audit](#dependency-audit) on your repository and save the complete evidence bundle.
2. Install the [Remediation Framework](#remediation-framework) in your application repository so your coding agent can verify runtime and dependency fixes.
3. Run [Code Scan](#code-scan) and review the saved findings with the owner to prioritize issues.
4. Set up [recurring security maintenance](#recurring-security-maintenance) to repeat audits and use fresh evidence to review and refresh remediation drafts.

Dependency Audit and Code Scan also run independently.

<a id="what-makes-zazzles-different"></a>

## Dependency Audit

Audit a repository with npm, pnpm, pinned Python inputs or Composer lockfiles.
Dependency Audit reports affected versions, advisory sources, dependency paths,
production and development scope, and possible fix targets. It also reports
Node.js, Python and PHP runtime lifecycle evidence from repository declarations
and supplied observations. Check project coverage and unresolved evidence before
acting on the totals. [Dependency Audit guide](docs/audit/README.md) · [Audit rules](docs/audit/rules.md)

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
companion files, including `remediation.json` when available. Keep a separate
directory for each new audit. Retain the baseline revision and restrict access
to raw evidence, which may contain private paths or registry data. CI can keep
the full directory as an artifact even when a threshold is met or coverage is incomplete.
[Run folder contents](docs/audit/how-it-works.md#files-in-a-run) · [Replay and storage rules](docs/audit/rules.md#run-folders)

Use the following examples from a directory outside the target if you want to
limit the audit to one ecosystem.
[Audit setup](docs/audit/install-tools.md) · [Contributor builds](docs/contributing.md#development-setup)

With `--remediation-facts`, Audit explains the newest compatible maintained runtime target
and the fallback with at least twelve months of support when one qualifies.

#### Audit a Node.js app with npm or pnpm

Install the package manager your app uses. Audit runs npm for `package-lock.json` and pnpm for
`pnpm-lock.yaml`. Set `TARGET` to the app or repository directory.
[Node.js setup](docs/audit/install-tools.md#nodejs-npm-and-pnpm)

```bash
audit run --target "$TARGET" --ecosystems npm,pnpm --no-input --out ./audit-results
```

Open `audit-results/report.html` to review advisories for direct and transitive dependencies.
Add `--remediation-facts` for candidate recommendations and `--package-freshness` for
npm and pnpm publication and update evidence.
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

Compare Dependency Audit and Code Scan on the same sample application revisions.
[Dependency Audit sample reports](docs/samples/dependency-audit/README.md)

<a id="zazzles-agent"></a>
<a id="remediation-skills"></a>

## Remediation Framework

Run the installer from a trusted Zazzles checkout against an authorized
application checkout. It installs the `remediate` skill and target-local Go tools
on macOS or Linux. Open the installed `.zazzles/SETUP.md` guide, select the `remediate`
skill in your coding agent, and give it the full Audit baseline path.
[Installer and supported platforms](docs/agent/installing.md)

```bash
installer=/path/to/trusted/zazzles/agent/install/install.sh
"$installer" install --target "$TARGET"
"$installer" verify --target "$TARGET"
```

Check runtime support before selecting package updates. Verify any required
runtime move first and keep dependent package actions behind it. Trial changes
in an authorized environment, run clean installs and behavior tests, and verify
both production and all-dependency outcomes with fresh Audit evidence for the
exact revision. The quick-start bundle above supports planning. Signed
promotion for locked npm and pnpm requires qualified evidence for both scopes,
a comparison context and a pinned frozen advisory source. Python and Composer
evidence can inform planning and requires separate qualification.
[Runtime prerequisites](docs/agent/running-a-remediation.md#check-runtime-support-before-selecting-packages) ·
[Qualify the baseline](docs/agent/running-a-remediation.md#capture-and-inspect-the-baseline) ·
[Coverage limits](docs/agent/how-it-works.md#coverage-limits)

An authorized agent can prepare, test and publish draft PRs. Independent review,
the workflow's signed checks and the owner's approval apply to the exact changes.
[Draft PR workflow](docs/agent/running-a-remediation.md#work-in-draft-prs) ·
[From audit to fixed dependencies](docs/dependency-remediation-flow.md) · [Remediation philosophy](docs/philosophy.md)

## Code Scan

Code Scan reviews application source in JavaScript, TypeScript, Python and PHP.
Once the runtime and dependency foundation is stable, scan the revision you plan
to review. Navigate saved findings from an HTTP endpoint and method, a GraphQL resolver or a gRPC
service and method. Follow the caller and Finding ID to the evidence for that context.
[Coverage by language and framework](docs/scan/detection-capabilities.md) ·
[Find the exact caller](docs/scan/interpreting-results.md#entry-identities-and-coverage)

<a id="setup"></a>
<a id="1-build-the-scanner"></a>
<a id="2-configure-openai-luna-decisions"></a>
<a id="optional-use-google-gemini-decisions-instead"></a>
<a id="run"></a>
<a id="3-scan-and-open-the-report"></a>

### Quick start

Put `scan` on your PATH and configure an authorized decision model. This
example uses OpenAI. Use the matching flag for Gemini or Jev. A judged run sends
bounded source evidence to the selected provider and has no default candidate cap.
[Code Scan setup](docs/scan/getting-started.md) ·
[Provider and credential setup](docs/scan/decision-models.md#credentials-and-local-environment) ·
[Request and spending controls](docs/scan/running-scans.md#judge-rate-and-spending-controls)

```bash
scan --analyze --judge openai --run-manifest --repository-id my-app \
  --output-dir "$EVIDENCE/scan" "$TARGET"
```

Use a stable, opaque repository label in place of `my-app`. Keep an independent
[run record](docs/agent/code-scan-evidence.md#bind-a-retained-run) for verification.
Open the printed `findings.html` path. Keep the complete `<repository>/run-<id>/` folder,
including `findings.json`, `findings.sarif` and the `scan-run.json` manifest written by
`--run-manifest`. Omit `--judge` for offline evidence inspection. Model-dependent results
remain unassessed.
[Output paths and scan options](docs/scan/running-scans.md#run) ·
[Offline inspection](docs/scan/running-scans.md#offline-development-and-troubleshooting)

<a id="interpret-results"></a>
<a id="saved-results"></a>
<a id="explore-sample-findings"></a>
<a id="verify-a-sample-finding-yourself"></a>
<a id="read-the-results"></a>

### Review findings and prioritize issues

Work through the saved report with the owner or reviewer. Prioritize confirmed
security findings by impact, exposure and existing controls, then schedule
established poor practices. Bring forward a small preventive change, such as
server-side input validation on an exposed entry, when it materially reduces
risk. Keep unresolved Review records explicit and preserve supported controls.

Create approved work items in your issue tracker, such as GitHub Issues. Include
the target revision, scan scope, report reference, finding or use ID, affected
entry and source locations, the evidence behind the priority, and a verification
check. Keep sensitive report contents in appropriate storage and link only what
the tracker audience can access. Authorize repair work separately.

**A smaller finding count can hide a gap in coverage.** Suppose five endpoints call
the same database helper. After an edit, the rescan shows two findings. If the scan
skipped the other three endpoints, their findings stay open. To verify the repair,
account for all five callers in a comparable scan of the integrated revision and
independently test the expected behavior of each one.
[Read report outcomes](docs/scan/interpreting-results.md) ·
[Code Scan evidence workflow](docs/agent/code-scan-evidence.md) ·
[Hosted samples](https://zazzcode.github.io/zazzles/) ·
[Verify a sample finding](docs/samples/README.md#verify-a-sample-finding)

### Focused lookup for coding agents

Start with an HTTP endpoint, GraphQL resolver, gRPC method, caller or Finding ID.
Use `remediate scan-inspect` to build a compact private work list. Filter it locally
and send the model only the relevant rows and supporting evidence. This limits
input tokens when a provider charges by usage. Keep the full report, manifest
and independent run records for `remediate scan-compare` and `remediate scan-verify`.
All three commands are read-only.

While editing a handler, [rescan its registration file and select the route or resolver](docs/scan/running-scans.md#rescan-one-caller-during-a-repair).
This narrows the work for each iteration. A final scan still needs to cover
the full repair objective.

In the [saved evidence benchmark](docs/scan/saved-evidence-benchmark.md), a 51 MB
DVWA report produced a 565 kB work list. With a prepared experimental index,
one endpoint lookup read 17 kB for 24 rows. The benchmark measures local reads
and timing. Actual charges depend on the context sent to the model.
[Query by caller or finding](docs/agent/code-scan-evidence.md#navigate-and-query-privately)

<a id="how-the-decision-model-judges-a-result"></a>
<a id="how-it-works"></a>
<a id="how-scan-works"></a>
<a id="why-a-decision-model"></a>
<a id="what-exists-today"></a>
<a id="scan-current-implementation"></a>
<a id="entry-use-cases-and-delivery-status"></a>
<a id="current-coverage"></a>

### How Code Scan differs from traditional SAST

Code Scan uses static application security testing (SAST) to trace supported inputs,
operations and controls for each caller. Optional model judgment extends that analysis
with focused questions about the source evidence. Zazzles checks each answer for
completeness and consistency. The report distinguishes confirmed
vulnerabilities, established poor practices, unresolved
questions and supported protection. The saved record connects each decision to
its source evidence and coverage, so an agent can check the same claim across
revisions even when several callers share one report row.
[Technical approach](docs/technical-approach.md) ·
[How decision models work](docs/scan/decision-models.md#what-a-decision-model-does) ·
[How Code Scan decides a result](docs/scan/interpreting-results.md#how-a-result-is-decided) ·
[Analysis rules](docs/scan/analysis/README.md)

<a id="how-fast-is-a-scan"></a>
<a id="offline-development-and-troubleshooting"></a>
<a id="1-get-code-scan"></a>
<a id="2-configure-a-decision-model"></a>
<a id="3-run-a-scan-with-your-model"></a>

### Scanner comparison

On four intentionally vulnerable applications, Code Scan with OpenAI
`gpt-6-luna` found 99 of 129 known vulnerabilities. Semgrep CE found 40 and Bearer
found 33 on the same application set.
[Results, misses, false positives and evaluation limits](docs/scan/scanner-comparison.md) ·
[Scan speed and provider costs](docs/scan/running-scans.md#scan-speed)

## Recurring security maintenance

Run Dependency Audit nightly or weekly using your own CI or scheduler. Audit the
intended revision, write a new bundle per run, and retain it even when the
configured advisory gate fails or coverage is incomplete. Review new advisories
and runtime changes against the previous baseline. Revisit tracked Code Scan
issues and rescan changed source on an authorized cadence.
[Audit in CI](docs/audit/README.md#ci-and-exit-codes) · [Code Scan in CI](docs/scan/ci.md)

An operator or separately authorized automation can use fresh evidence to
refresh an existing remediation draft. Recheck the current base, rerun the
affected installs, tests and comparisons, then verify CI and obtain independent
review for the new head. Only the owner marks the PR ready and decides whether
to merge. Built-in scheduling and automatic draft refresh are future capabilities.
[Work in draft PRs](docs/agent/running-a-remediation.md#work-in-draft-prs)

<a id="project-direction"></a>
<a id="project-goals-scan-inspect-audit-and-fix"></a>
<a id="project-goals-scan-audit-and-fix"></a>
<a id="project-goals-scan-quality-audit-and-fix"></a>
<a id="the-vision-scan-inspect-audit-and-fix"></a>

## Editions

**Zazzles** is free and open source. This repository includes Dependency Audit,
the Remediation Framework and Code Scan. You can use all three without a Pro license.
[Decision model providers](docs/scan/decision-models.md#rate-and-spending-configuration) may charge for usage.

**Zazzles Pro** is the separate paid, licensed edition for enterprise teams.
Planned capabilities include support for additional language ecosystems and
skills to migrate or replatform unmaintained Java or PHP applications and
websites to Go, JavaScript, TypeScript, or a combination of those languages.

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
