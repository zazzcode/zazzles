# Zazzles

**Find security problems. Fix them with confidence.**

Zazzles checks your code, your dependencies and your live endpoints, and shows the evidence behind
every finding. Add Remediation Skills to your repository, and your coding agent can fix those
findings safely: it writes tests first, makes the change and opens a pull request for you to review.

Zazzles is a modular security system of four modules. Use one on its own, or combine them.

<a id="modules"></a>

[Code Scan](#code-scan) · [Dependency Audit](#dependency-audit) · [Remediation Skills](#remediation-skills) (in work) · [Endpoint Probe](#endpoint-probe) (in work)

Code Scan and Dependency Audit are available today, and releases from `main` will include
prebuilt binaries for both. Remediation Skills and Endpoint Probe are in work.

## How the modules fit together

| Module | What it checks | What you get | Status |
| --- | --- | --- | --- |
| [**Code Scan**](#code-scan) | Your application source: how untrusted input reaches databases, shells, files, templates and other sensitive operations, and whether the checks along the way protect them | Vulnerabilities, poor practices, open questions and protected code, each with its evidence | Available for JavaScript, TypeScript, Python and PHP |
| [**Dependency Audit**](#dependency-audit) | The packages your application installs | Known-vulnerable versions with advisory detail, dependency paths and fix targets | Available for npm, pnpm, Python and Composer |
| [**Remediation Skills**](#remediation-skills) | Findings from Zazzles modules and from other security tools | Skills, playbooks, guides and agent definitions that equip your coding agent to make tested fixes in draft pull requests you review | In work |
| [**Endpoint Probe**](#endpoint-probe) | Endpoints you own or are authorized to test | TLS and certificate issues with evidence and steps to fix and verify them | In work |

```mermaid
flowchart LR
    scan["Code Scan<br/>your source code"] --> findings
    audit["Dependency Audit<br/>your packages"] --> findings
    probe["Endpoint Probe, in work<br/>your live endpoints"] --> findings
    findings["Zazzles findings<br/>JSON, SARIF and HTML"] --> skills
    other["Other security tools<br/>SARIF files or SAST APIs"] --> skills
    skills["Your coding agent with<br/>Remediation Skills<br/>in work"] --> prs["Tests and<br/>draft pull requests"]
    prs --> you["You review<br/>and merge"]
```

Run any module on its own, in any order. The remediation skills do not need a fresh scan: your
coding agent can start from an existing report from Zazzles or another tool.

## What makes Zazzles different

- **Evidence behind every result.** Code Scan shows the input, the path, the operation and the
  controls behind each result. Dependency Audit names the tool and advisory source behind every
  fact and the dependency path that brings each package in. Endpoint Probe will record what it
  observed on the endpoint.
- **Judgment, not only pattern matching.** In Code Scan, static analysis gathers the facts and a
  decision model judges whether the checks on each path protect the operation. Zazzles verifies
  every answer against the source. [How Code Scan differs from traditional SAST](#how-code-scan-differs-from-traditional-sast)
- **It reports what holds, not only what fails.** Protected results name the control to keep.
  Review results name the fact that is missing. A failed run, a missing tool or an unassessed
  candidate is reported as such, never as a clean result, and an empty report is not a safety
  verdict.
- **Findings lead to fixes.** Remediation Skills guide your coding agent to fix every
  finding with tested changes that preserve intended behavior and existing protection. [Remediation philosophy](docs/philosophy.md)
- **Output for people, agents and pipelines.** Code Scan and Dependency Audit write HTML for
  people, JSON for coding agents, and SARIF or a Markdown summary for security platforms and CI.

## Code Scan

Code Scan traces how application inputs reach sensitive operations and records the security
checks along the way. A [decision model](#why-a-decision-model) answers focused questions about
that evidence, and Zazzles checks each answer against the source before reporting a result.

On four intentionally vulnerable applications, Code Scan with OpenAI `gpt-6-luna` found
**99 of 129** known vulnerabilities. Semgrep CE found 40 and Bearer found 33.
[See the comparison](#scanner-comparison) · [Open a real report](https://zazzcode.github.io/zazzles/)

<a id="how-the-decision-model-judges-a-result"></a>
<a id="how-it-works"></a>
<a id="how-scan-works"></a>

### How Code Scan differs from traditional SAST

Code Scan is not another rule-based SAST scanner. A traditional scanner decides with rules: a
pattern matches a source and a sink, and a sanitizer counts only if a rule names it. Code Scan
splits the work. Static analysis establishes the facts: where input enters, how it flows through
helper calls and transformations, and which checks sit on each path. A decision model then judges
whether those checks are enough. For example, it decides whether validation rejects untrusted
input before the application uses it in a database query.

| | Traditional rule-based SAST | Zazzles Code Scan |
| --- | --- | --- |
| **How a verdict is reached** | A rule matches a source-to-sink pattern | The scanner gathers evidence, a decision model judges it, and evidence validation checks the answer |
| **Custom validation** | An unrecognized helper usually counts as no protection, which produces false positives, unless someone writes a rule for it | The model reads the helper's actual code on the path and decides whether it rejects bad input before the operation |
| **New libraries and drivers** | Needs a rule or model for each driver, ORM, framework and version | Records an operation by what it does, so one SQL question covers any SQL driver |
| **Uncertain cases** | Reported as an alert or silently dropped | Kept in Review with the missing fact named |
| **Outcomes** | Alert or nothing | Confirmed vulnerability, poor practice, Review, or Protected, with the control to preserve |
| **Cost** | Runs offline at no per-scan cost | Model requests can incur provider charges; offline mode inspects evidence without them |

Static analysis still matters. Entry points, data flow and library argument roles are engineered,
and anything the scanner cannot trace never reaches the model.
[Technical approach](docs/technical-approach.md) · [Generalized detection](docs/technical-approach.md#generalize-detection)

### Why a decision model

Code Scan uses a decision model, not a general chat model. A chat model writes an open-ended
answer token by token. A decision model reads the input and picks one answer, from a list the
caller supplies, for each question it is asked. It writes no prose.

| | Chat model | Decision model |
| --- | --- | --- |
| **Input** | A prompt asking for an analysis | Evidence plus closed questions, each with its allowed answers |
| **Output** | Generated text that has to be parsed and interpreted | One listed choice per question |
| **Speed** | Waits for the full written answer | Returns as soon as it has chosen |
| **Cost** | Pays for the input and every generated token | Cost comes almost entirely from the input evidence |
| **Checking** | Wording can be vague or off-topic | An answer outside the list is rejected and recorded as a failed assessment |

Speed and cost are what let Code Scan judge every candidate in an application rather than a sample.
The trade-off is that a decision model can only answer the questions it is given. Zazzles has to
break each security concern into yes-or-no questions, or a short fixed set of answers such as
sufficient, insufficient, uncertain or not applicable, and supply the evidence each one needs. The
scanner does the tracing. The model makes narrow judgments, for example "can a request change
this SQL statement beyond the choices the code lists?". A confident answer never fills a gap in
the evidence. [How questions and answers work](docs/scan/decision-models.md#what-a-decision-model-does)

<a id="what-exists-today"></a>
<a id="scan-current-implementation"></a>
<a id="entry-use-cases-and-delivery-status"></a>

### Current coverage

| Languages | Application entry points |
| --- | --- |
| **JavaScript and TypeScript** | Node.js HTTP handlers, Next.js routes and Server Actions, browser entry points, Apollo GraphQL resolvers, and unary gRPC |
| **Python** | HTTP handlers in Flask, FastAPI, Django, and other supported Python frameworks |
| **PHP** | Server-mapped PHP files plus Symfony routes, controllers, Twig and Doctrine |

**Vulnerabilities Code Scan can identify**

- **Injection:** SQL, NoSQL, OS command, argument, code and server-side template injection.
- **Web and file operations:** cross-site scripting (XSS), server-side request forgery (SSRF),
  open redirect, path traversal and unrestricted file upload.
- **Data handling:** unsafe deserialization, prototype pollution and sensitive data in logs.
- **Application security:** information leaks through diagnostic output, mass assignment of
  properties chosen by a request, missing authorization for writes to stored data or files and
  reads of security-sensitive fields, account enumeration, weak password recovery and hashing,
  and insecure settings in supported configuration files and PHP session cookies.

**Code smells and poor practices** include building queries from untrusted strings, failing to
enforce declared input rules on the server, returning stack traces from Next.js API handlers,
and omitting security flags on cookies.

Coverage varies by language, framework and library. [Full detection coverage](docs/scan/detection-capabilities.md)

<a id="how-fast-is-a-scan"></a>
<a id="setup"></a>

### Quick start

<a id="1-build-the-scanner"></a>

#### 1. Get Code Scan

Put the `scan` executable on your PATH. Releases from `main` will include the prebuilt executable.
[User setup](docs/scan/getting-started.md) · [Contributor builds](docs/contributing.md#development-setup)

<a id="2-configure-openai-luna-decisions"></a>
<a id="optional-use-google-gemini-decisions-instead"></a>

#### 2. Configure a decision model

Choose a provider and use an account with access to its decision model. Set the provider's API
key and `JUDGE_DECISION_MODEL` in the shell. If you work from a checkout, you can keep these
settings in its Git-ignored `.env`, using [.env.sample](.env.sample) as a template.

```bash
test -e .env || cp .env.sample .env
```

| Provider | API key variable | `JUDGE_DECISION_MODEL` | Scan flag |
| --- | --- | --- | --- |
| [OpenAI Decisions](https://platform.openai.com/api-keys) | `OPENAI_API_KEY` | `gpt-6-luna` | `--judge openai` |
| [Google Gemini Decisions](https://aistudio.google.com/api-keys) | `GEMINI_API_KEY` | `gemini-decision-1` | `--judge gemini` |
| [TypeSafe Jev](https://console.typesafe.ai/) | `TYPESAFE_API_KEY` | Explicit catalog ID, for example `jev-1.14.0` | `--judge jev` |

Tests for the Jev adapter use a local stub. [Jev models](https://docs.typesafe.ai/models) ·
[Provider setup](docs/scan/decision-models.md#credentials-and-local-environment)

If you keep settings in a trusted `.env`, load them in the shell that will run Code Scan.

```bash
set -a
. ./.env
set +a
```

<a id="run"></a>
<a id="3-scan-and-open-the-report"></a>

#### 3. Run a scan with your model

Replace `/path/to/app` with your application directory and use the flag for your provider.

```bash
scan --analyze --judge openai --output-dir "$HOME/zazzles-findings" /path/to/app
```

Use `--judge gemini` or `--judge jev` for the other providers. Open the printed `findings.html`
path; the same folder contains JSON and SARIF. Provider requests may incur charges, and scan time
depends on the target and the number of assessment requests.
[Scan options](docs/scan/running-scans.md) · [Scan speed](docs/scan/running-scans.md#scan-speed)

#### Offline development and troubleshooting

Omit `--judge` to inspect source traces without calling a model provider. The report shows
the static evidence and leaves model assessments pending. [Offline evidence inspection](docs/scan/running-scans.md#offline-development-and-troubleshooting)

<a id="interpret-results"></a>
<a id="saved-results"></a>
<a id="explore-sample-findings"></a>
<a id="verify-a-sample-finding-yourself"></a>

### Read the results

Reports separate Confirmed vulnerabilities, poor-practice findings, unresolved Review records and
Protected claims. Protection applies to the specific operation and paths shown. Each entry opens
to the source code and the evidence behind the result. Published sample scans include HTML, JSON
and SARIF.
[Read report outcomes](docs/scan/interpreting-results.md) · [Hosted reports](https://zazzcode.github.io/zazzles/) ·
[Sample index](docs/samples/README.md) · [Verify a sample finding](docs/samples/README.md#verify-a-sample-finding)

### Scanner comparison

Each application has a reviewed answer key of known vulnerabilities. The table counts how many each
tool found.

| Application | In answer key | Code Scan, Gemini | Code Scan, gpt-6-luna | Semgrep CE | Bearer |
|---|---:|---:|---:|---:|---:|
| [OWASP Juice Shop](https://github.com/juice-shop/juice-shop) | 75 | 45 | 45 | 19 | 15 |
| [vuln-nextjs](https://github.com/zazzcode/vuln-nextjs) | 13 | Not rerun | 13 | 7 | 7 |
| [DVWA](https://github.com/digininja/DVWA) | 11 | 11 | 11 | 6 | 6 |
| [VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony) | 30 | 30 | 30 | 8 | 5 |
| [OSS OopsSec Store](https://github.com/kOaDT/oss-oopssec-store) | 13 | 13 | 13 | Not scored | Not scored |
| [ThreatByte](https://github.com/anotherik/ThreatByte) (Python) | 5 | 5 | 5 | Not scored | Not scored |

Across the four applications scored by all three tools, reviewers found 13 false positives for
Code Scan with `gpt-6-luna`, 93 for Semgrep CE, and 73 plus two groups of results for Bearer. The
Gemini runs on three of those applications had seven. These counts are lower bounds.

Code Scan missed the same 30 Juice Shop cases with both models. For `gpt-6-luna`, 18 of them were
in categories without an analyzer. The two Code Scan columns use different scanner revisions. Semgrep CE and Bearer ran
offline without a paid model. These applications were also used to develop Code Scan, so the
numbers describe these samples, not general accuracy.
[Full comparison, misses and false positives by application](docs/scan/scanner-comparison.md)

## Dependency Audit

Dependency Audit finds known-vulnerable dependencies in Node.js, Python and PHP projects. It runs
the audit tool your ecosystem already uses (npm, pnpm, pip-audit, OSV-Scanner or Composer) and
never installs or upgrades packages. Then it adds what those tools leave out:

- **Advisory detail** from OSV, NVD, CISA's Known Exploited Vulnerabilities catalog and FIRST's
  EPSS, ordered by CVSS severity with critical and high first, including known exploitation and
  exploitation likelihood.
- **Where each package comes from:** production or development scope, direct or transitive, and
  the dependency paths that bring each vulnerable version in.
- **Fix targets** and the size of the change when the evidence supports one.
- **Package maintenance** for npm and pnpm, on request: publication dates, stable updates,
  deprecation and Node.js support status.
- **A CI gate** such as `--fail-on high`, with a Markdown job summary. A missing tool, missing
  lockfile or tool error is reported and exits with code 3, never as a clean pass.

Each run writes `findings.json` for coding agents and other tools, `report.html` for people and
`summary.md` for CI. [Dependency Audit guide](docs/audit/README.md) · [Audit rules](docs/audit/rules.md)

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
[How PHP audits work](docs/audit/how-it-works.md#php-audits)

### Dependency Audit sample reports

See Dependency Audit and Code Scan side by side on OWASP Juice Shop (Node.js), ThreatByte (Python)
and VulnerableSymfony (PHP). The gallery links each report to its upstream revision and explains
coverage. [Dependency Audit sample reports](docs/samples/dependency-audit/README.md)

<a id="zazzles-agent"></a>

## Remediation Skills

**In work.** Remediation Skills are skills, playbooks, guides and agent definitions you
install in your repository. They are not a separate agent and run no model of their own. Your
coding agent follows them to fix security findings from any source: Code Scan, Dependency Audit
and Endpoint Probe reports, other scanners' SARIF files, or a SAST tool's API.

Other tools use reachability analysis to argue that a vulnerable dependency can wait because the
vulnerable code is never called. Security teams rarely accept that argument, and when a coding
agent does the work there is no reason to make it. With the skills installed, your coding agent:

- **fixes every finding.** It upgrades every dependency with a known vulnerability, or replaces it
  with built-in features or in-app code when that is simpler. It fixes every vulnerability and poor
  practice that Zazzles or another tool reports. Review items, where the evidence is incomplete,
  are investigated rather than guessed at.
- **splits the work into pull requests that suit you.** For example, it can open one pull request
  each for critical, high, medium and low CVEs so the most urgent changes merge first, or give an
  upgrade that forces refactoring its own pull request.
- **writes tests first.** Where the affected code has none, it adds tests on the current version
  so the change can be shown to keep behavior.
- **asks you before decisions that are yours:** how to split the pull requests, which tests to add,
  and before anything is pushed. It records your answers in its plan.
- **ends in draft pull requests** that connect each change to its finding, preserve existing
  protection and record how the fix was verified.

Together they form the Zazzles Remediation Agent Framework. **It is meant to be installed into
your repository, committed and kept there.** Dependency audits and code scans are repeated over
the life of a project, and each new report is remediated with the same committed skills, settings
and specifications, by any teammate or cloud session that checks the repository out. Update the
install when a new Zazzles revision is released. Plans, logs and audit output stay local in
ignored folders.

The skills install under `.zazzles/` in your repository, with entry files for the coding agent
tools found there. [Remediation Skills plans](docs/agent/README.md) · [Remediation philosophy](docs/philosophy.md)

## Endpoint Probe

**In work.** Endpoint Probe will check the externally visible security settings
of endpoints you own or are authorized to test, so you can verify issues of the kind security rating
services report.

- **Read-only, authorized checks** against endpoints you name.
- **TLS first:** supported TLS versions and configuration, expired certificates and certificate
  trust-chain problems.
- **Evidence and next steps:** each finding names the endpoint, what was observed, how to fix it
  and how to verify the fix.
- **More settings later,** such as HTTP security configuration.

Your coding agent can fix its findings with Remediation Skills, like those of any other module. [Endpoint Probe plans](docs/probe/README.md)

<a id="project-direction"></a>
<a id="project-goals-scan-inspect-audit-and-fix"></a>
<a id="project-goals-scan-audit-and-fix"></a>
<a id="project-goals-scan-quality-audit-and-fix"></a>
<a id="the-vision-scan-inspect-audit-and-fix"></a>
<a id="documentation"></a>

## Documentation and contributing

The [user documentation](docs/README.md) indexes the guides for every module. The
[analysis rules](docs/scan/analysis/README.md) describe how Code Scan evaluates source evidence,
and the [implementation plan](.zazz/project/implementation-plan.md) tracks upcoming work.

<a id="contributing"></a>

To contribute, build and test on a feature branch, then open a draft pull request against `stage`,
the integration branch. [Contributor guide](docs/contributing.md) · [Markdown lint guide](docs/markdown-linting.md)

## License

Zazzles is licensed under the [GNU General Public License, version 3](LICENSE), with an
[output exception](OUTPUT-EXCEPTION.md) that lets you use and share the reports it generates under
terms of your choice. Third-party material in [sample reports](docs/samples/README.md) and test
fixtures remains under its own terms; see the license files and notes beside it.
