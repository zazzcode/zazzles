# Zazzles

Zazzles is a modular security project for analyzing application code, auditing dependencies,
checking deployed endpoints, and remediating findings.

[Code Scan](#code-scan) · [Dependency Audit](#dependency-audit) · [Modules](#modules) · [Contributing](#contributing) · [Documentation](#documentation)

Releases from `main` will include prebuilt binaries for Code Scan and Dependency Audit.
See [Contributing](#contributing) for development setup and pull requests.

## Code Scan

Code Scan traces how application inputs reach sensitive operations and records the security
checks along the way. A language model reviews the evidence for vulnerabilities and poor
practices. Zazzles checks the model's assessment against the source before reporting a result.

<a id="what-exists-today"></a>
<a id="scan-current-implementation"></a>
<a id="entry-use-cases-and-delivery-status"></a>

### Current coverage

Code Scan analyzes the following application entry points.

| Languages | Application entry points |
| --- | --- |
| **JavaScript and TypeScript** | Node.js HTTP handlers, Next.js routes and Server Actions, browser entry points, Apollo GraphQL resolvers, and unary gRPC |
| **Python** | HTTP handlers in Flask, FastAPI, Django, and other supported Python frameworks |
| **PHP** | Server-mapped PHP files plus Symfony routes, controllers, Twig and Doctrine |

**Vulnerabilities Code Scan can identify**

- **Injection** includes SQL injection, NoSQL injection, OS command injection, argument injection,
  code injection, and server-side template injection.
- **Web and file operations** include cross-site scripting (XSS), server-side request forgery (SSRF),
  open redirect, path traversal, and unrestricted file upload.
- **Data handling** includes unsafe deserialization, prototype pollution, and sensitive data in logs.
- **Application security** includes information leaks through diagnostic output, mass assignment
  of properties chosen by a request, and missing authorization for writes to stored data or
  files and reads of security-sensitive fields. It also covers account enumeration, weak password
  recovery and hashing, and insecure settings in supported configuration files and PHP session
  cookies. Examples include `allow_url_include` in a root `php.ini` and Symfony server-side request
  forgery through shell calls to `curl` or `wget`.

**Code smells and poor practices** include building queries from untrusted strings, failing to
enforce declared input rules on the server, returning stack traces from Next.js API handlers,
and omitting security flags on cookies.

Reports point to the relevant code and show the input, operation, and controls behind each result.
Coverage varies by language, framework, and library. [Full detection coverage](docs/scan/detection-capabilities.md) · [See a sample report](docs/samples/README.md)

<a id="how-the-decision-model-judges-a-result"></a>

<a id="how-it-works"></a>

### How Scan works

Code Scan finds supported entry points and follows data through helper calls and transformations
to sensitive operations. The model reviews the checks along each path. For example, it can assess
whether validation rejects untrusted input before the application uses it in a database query.
The same analysis applies across supported database drivers. When evidence is incomplete,
the finding stays in Review.
[Technical approach](docs/technical-approach.md) · [Decision models](docs/scan/decision-models.md)

<a id="how-fast-is-a-scan"></a>

Scan timings vary with the target and the number of assessment requests. [Scan speed](docs/scan/running-scans.md#scan-speed)

<a id="setup"></a>

### Quick start

<a id="1-build-the-scanner"></a>

#### 1. Get Code Scan

Put the `scan` executable on your PATH. Releases from `main` will include the prebuilt executable.
[User setup](docs/scan/getting-started.md) · [Contributor builds](docs/contributing.md#development-setup)

<a id="2-configure-openai-luna-decisions"></a>
<a id="optional-use-google-gemini-decisions-instead"></a>

#### 2. Configure a decision model

Choose OpenAI or Google Gemini and use an account with access to the selected decision model.
Set the provider's API key and `JUDGE_DECISION_MODEL` in the shell. If you work from a checkout,
you can keep these settings in its Git-ignored `.env`. Use [.env.sample](.env.sample) as a template
when creating the file.

```bash
test -e .env || cp .env.sample .env
```

| Provider | API key variable | `JUDGE_DECISION_MODEL` | Scan flag |
| --- | --- | --- | --- |
| [OpenAI Decisions](https://platform.openai.com/api-keys) | `OPENAI_API_KEY` | `gpt-6-luna` | `--judge openai` |
| [Google Gemini Decisions](https://aistudio.google.com/api-keys) | `GEMINI_API_KEY` | `gemini-decision-1` | `--judge gemini` |
| [TypeSafe Jev](https://console.typesafe.ai/) | `TYPESAFE_API_KEY` | Explicit catalog ID, for example `jev-1.14.0` | `--judge jev` |

Tests for the Jev adapter use a local stub. Choose a model ID from TypeSafe's catalog. [Jev models](https://docs.typesafe.ai/models) · [Provider setup](docs/scan/decision-models.md#credentials-and-local-environment)

If you keep settings in a trusted `.env`, load them in the shell that will run Code Scan.

```bash
set -a
. ./.env
set +a
```

<a id="run"></a>
<a id="3-scan-and-open-the-report"></a>

#### 3. Run a scan with your model

Replace `/path/to/app` with your application directory and run the command for your provider.

```bash
# OpenAI
scan --analyze --judge openai --output-dir "$HOME/zazzles-findings" /path/to/app

# Google Gemini
scan --analyze --judge gemini --output-dir "$HOME/zazzles-findings" /path/to/app

# TypeSafe Jev
scan --analyze --judge jev --output-dir "$HOME/zazzles-findings" /path/to/app
```

Open the printed `findings.html` path. The same folder contains JSON and SARIF. Provider requests
may incur charges. A request cap leaves candidates outside it unassessed. [Scan options](docs/scan/running-scans.md)

#### Offline development and troubleshooting

Omit `--judge` to inspect source traces without calling a model provider. The report shows
the static evidence and leaves model assessments pending. [Offline evidence inspection](docs/scan/running-scans.md#offline-development-and-troubleshooting)

### Interpret results

Reports distinguish Confirmed vulnerabilities, poor-practice findings, unresolved Review records
and Protected claims. Protection applies to the specific operation and paths shown. [Read report outcomes](docs/scan/interpreting-results.md) · [Remediation philosophy](docs/philosophy.md)

<a id="explore-sample-findings"></a>
<a id="verify-a-sample-finding-yourself"></a>

### Saved results

Open a Code Scan report to see the relevant source code and the evidence behind each result.
The sample index also links to JSON and SARIF for the published scans.
[Hosted reports](https://zazzcode.github.io/zazzles/) · [Sample index](docs/samples/README.md) ·
[Verify a sample finding](docs/samples/README.md#verify-a-sample-finding)

### Scanner comparison

The comparison measures how many vulnerabilities each tool found against a reviewed answer key
for each intentionally vulnerable application. The review also counted false positives.
The Code Scan results come from Google Gemini runs on 2026-11-27 and earlier published runs
using OpenAI `gpt-6-luna`.

| Application | In answer key | Code Scan, Gemini | Code Scan, gpt-6-luna | Semgrep CE | Bearer |
|---|---:|---:|---:|---:|---:|
| [OWASP Juice Shop](https://github.com/juice-shop/juice-shop) | 75 | 45 | 45 | 19 | 15 |
| [OSS OopsSec Store](https://github.com/kOaDT/oss-oopssec-store) | 13 | 13 | 13 | Not scored | Not scored |
| [vuln-nextjs](https://github.com/zazzcode/vuln-nextjs) | 13 | Not rerun | 13 | 7 | 7 |
| [DVWA](https://github.com/digininja/DVWA) | 11 | 11 | 11 | 6 | 6 |
| [VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony) | 30 | 30 | 30 | 8 | 5 |
| [ThreatByte](https://github.com/anotherik/ThreatByte) (Python) | 5 | 5 | 5 | Not scored | Not scored |

Across the four applications scored by all three tools, reviewers found 13 false positives
for Code Scan with `gpt-6-luna`, 93 for Semgrep CE, and 73 plus two groups of results for Bearer.
The Gemini runs on three of those applications had seven reviewed false positives (three in
Juice Shop, four in DVWA, and zero in VulnerableSymfony). These counts are lower bounds. Review of OopsSec Store and ThreatByte was limited to the keyed findings.

Each answer key covers a reviewed subset of vulnerabilities. The Juice Shop key draws on the
application's documented challenges. The other keys emphasize vulnerability classes that Code
Scan covers. Code Scan missed the same 30 Juice Shop cases across both model configurations. For `gpt-6-luna`, 18 misses were in categories without an analyzer and
12 were in categories with an analyzer that missed the case. The two Code Scan columns also
use different scanner revisions.

Semgrep CE and Bearer ran offline without a paid model. A Code Scan run with a hosted model
can incur provider charges. The comparison measures performance on these samples, which
were also used during Code Scan development.
[Full comparison, misses and false positives by application](docs/scan/scanner-comparison.md) ·
[Sample reports](docs/samples/README.md)

## Dependency Audit

Dependency Audit checks Node.js apps that use npm or pnpm and Python apps with supported
lockfiles or pinned requirements. The report lists affected dependency versions, the advisories
behind each finding, and candidate fixes when the evidence supports one.

### Run Dependency Audit

Put the `audit` executable on your PATH.
[Audit setup](docs/audit/install-tools.md) · [Contributor builds](docs/contributing.md#development-setup)

#### Audit a Node.js app with npm or pnpm

Install the package manager your app uses. Audit runs npm for `package-lock.json` and pnpm for
`pnpm-lock.yaml`. Set `TARGET` to the app or repository directory.
[Node.js setup](docs/audit/install-tools.md#nodejs-npm-and-pnpm)

```bash
audit run --target "$TARGET" --ecosystems npm,pnpm --no-input --out ./audit-results
```

Open `audit-results/report.html` to review advisories for direct and transitive dependencies.
Add `--package-freshness` to check when your direct dependencies were published and whether
updates are available.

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
direct and transitive Composer packages in production and development. PHP runtime support,
components installed outside Composer and source-level reachability are outside this audit.
[PHP setup](docs/audit/install-tools.md#php-and-composer) ·
[How PHP audits work](docs/audit/how-it-works.md#php-audits) ·
[VulnerableSymfony sample](docs/samples/dependency-audit/README.md#apps-with-matching-code-scan-reports)

### Dependency Audit sample reports

Compare Dependency Audit and Code Scan on OWASP Juice Shop (Node.js), ThreatByte (Python),
and VulnerableSymfony (PHP). The gallery links each report to its upstream revision and
explains coverage. Juice Shop's Audit report uses a later revision with committed npm lockfiles.
[Dependency Audit sample reports](docs/samples/dependency-audit/README.md)

## Modules

| Module | Purpose | User docs | Status |
|---|---|---|---|
| [**Code Scan**](scan/README.md) (`scan/`) | Analyzes application code and uses a language model to assess the evidence. | [Scan docs](docs/scan/README.md) | In active development |
| [**Dependency Audit**](audit/README.md) (`audit/`) | Checks dependency versions for known vulnerabilities. Adds advisory context from OSV, NVD, KEV and EPSS. Optional npm and pnpm maintenance checks show release dates, available updates and Node.js support status. | [Audit docs](docs/audit/README.md) · [Sample reports](docs/samples/dependency-audit/README.md) | npm, pnpm, Python, and Composer-based PHP supported |
| [**Zazzles Agent**](agent/README.md) (`agent/`) | Helps a coding agent use security findings to plan fixes, verify reachability, write tests, and open pull requests for review. Starts with Dependency Audit findings, followed by Code Scan and other tools' SARIF reports. | [Agent docs](docs/agent/README.md) | Planned, after Dependency Audit |
| [**Endpoint Probe**](probe/README.md) (`probe/`) | Checks security settings on endpoints you have permission to test. Initial coverage will include TLS configuration and certificate issues. | [Probe docs](docs/probe/README.md) | Planned |

<a id="project-direction"></a>
<a id="project-goals-scan-inspect-audit-and-fix"></a>
<a id="project-goals-scan-audit-and-fix"></a>
<a id="project-goals-scan-quality-audit-and-fix"></a>
<a id="the-vision-scan-inspect-audit-and-fix"></a>

The implementation plan tracks upcoming language support and the Zazzles Agent and Endpoint Probe
modules. [Implementation plan](.zazz/project/implementation-plan.md)

## Contributing

Build and test your changes on a feature branch or in your assigned worktree. Open a draft pull
request against `stage`, the integration branch, for review. [Contributor guide](docs/contributing.md) · [Markdown lint guide](docs/markdown-linting.md)

## Documentation

Start with the [user guide index](docs/README.md) or the [Scan documentation](docs/scan/README.md).
The [analysis rules](docs/scan/analysis/README.md) describe how Scan evaluates source evidence.

## License

Zazzles is licensed under the [GNU General Public License, version 3](LICENSE), with an
[output exception](OUTPUT-EXCEPTION.md) that lets you use and share the reports it generates under
terms of your choice. Third-party material in [sample reports](docs/samples/README.md) and test
fixtures remains under its own terms; see the license files and notes beside it.
