<a id="dependency-audit-user-documentation"></a>

# Dependency Audit

Audit checks the dependency versions of npm, pnpm, Yarn, Python, Composer-based PHP, Maven and
Gradle projects against known advisories. It reports which projects it could check
and can suggest upgrades. You review and apply any changes separately.

**Already have results?** [Read the report](guides/results.md) or [query a saved run as an agent](agents/README.md).

## Known limitations

Audit does not check these two groups of dependencies for known security problems.
[Issue 611](https://github.com/zazzcode/zazzles/issues/611) asks for this support.

- **GitHub Actions.** Audit reads workflow files for runtime versions and image declarations.
  It does not check the actions and reusable workflows that they use for known advisories.
- **Container images.** Audit lists the images that Dockerfiles, Compose files, supported CI jobs
  and `package.json` scripts declare. It does not scan them. It adds operating system findings for
  an image only when you supply a Trivy report for it with [`--image-report`](image-os-evidence.md),
  and only for Debian and Alpine. It does not check a Dockerfile or Compose file for risky settings.
  (Code Scan reads [a few Dockerfile settings](../scan/detection-capabilities/insecure-configuration.md),
  but only when the scan includes PHP files. It does not check Compose settings.)

So "No known advisories found" says nothing about the actions, or about an image for which you
supplied no report. Until Audit supports these checks, use another tool, for example Dependabot for
actions and Trivy for images.
[Dependabot sends no alert ↗](https://docs.github.com/en/code-security/concepts/supply-chain-security/dependabot-alerts)
for an action that a workflow pins to a commit SHA.

For a **Maven** project, Audit reports the vulnerable packages, the paths to them and a version that
fixes each, where there is one. It does not plan the upgrades yet
([Maven rules](reference/rules/ecosystems.md#maven)). For a **Gradle** project it does the same, but
only with an [inventory that you let the build write](guides/running.md#java-inventory-from-the-build);
without one, the project is listed as `unsupported`. [How Audit works for Java](java.md) has the whole
way in one page.

## Explore sample reports

Start with a [short walkthrough](guides/results.md#worked-example) to see how to read
the verdict and check what a proposed change would leave open.

Browse the shared [Dependency Audit sample gallery](../samples/dependency-audit/README.md)
for HTML reports, Remediation Plan pages, saved findings, recommendations and [CycloneDX inventories](guides/sbom.md).

| Language and tool | Example | What to look for |
|---|---|---|
| JavaScript · npm | [Juice Shop](https://github.com/juice-shop/juice-shop) | Check the root and Angular frontend separately. Each has its own lockfile. |
| JavaScript · pnpm | [Vulnerable Next.js](https://github.com/zazzcode/vuln-nextjs) | Follow a transitive dependency back to its parent. |
| PHP · Composer | [VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony) | Review the PHP prerequisite and blocked package changes. |
| Python · pip-audit | [ThreatByte](https://github.com/anotherik/ThreatByte) | A small project: four affected packages, each with a candidate. |
| Python · pip-audit and JavaScript · Yarn | [Capital](https://github.com/Checkmarx/capital) | Check the Python runtime assumption. The Remediation Plan page shows the Yarn 1 commands. |
| Python · pip-audit | [Damn Vulnerable GraphQL Application](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application) | Review the 46 PyPI pins. The Git dependency and frontend assets are outside this report. |

Use the [paired Audit and Code Scan reports](../samples/dependency-audit/README.md#apps-with-matching-code-scan-reports)
to compare dependency findings with source findings. ThreatByte,
VulnerableSymfony, Vulnerable Next.js and Capital use matching revisions. Juice Shop uses different revisions across products.

## First steps

1. [Check your project's inputs](guides/running.md#choose-an-input) and [install the tools](install-tools.md).
2. From the Zazzles checkout, replace the example path below with the absolute path
   to a trusted application. For a workspace, use the root that owns the lockfile.
   If Audit is on your `PATH`, use `audit` in place of `./bin/audit` throughout these guides.
3. Choose a new or empty output folder outside the application. The commands below
   write to `./audit-results` in your current directory.

A live run can [contact registries and advisory services](advisory-sources.md#network-activity).
This example uses `--no-input` to skip prompts to create missing Node lockfiles.
If you plan to verify a change, [capture comparison context](reference/compare.md#capture-context)
in the baseline run **before editing dependencies**.

```bash
export TARGET="/path/to/your/project"
./bin/audit tools
./bin/audit run --target "$TARGET" --out ./audit-results --no-input
```

Open `audit-results/report.html` in a browser. [Check project coverage](guides/results.md#check-coverage-before-counting)
and [choose the right count](guides/results.md#choose-the-right-count) for your ecosystem
before reading the verdict. New reports default to **Expandable rows**. Switch to **Report cards** or
**Split view** to [explore the results](guides/results.md#read-the-first-screen).
This command sets no severity
threshold, so **exit 0 can include vulnerabilities**. If the report is missing or
coverage is incomplete, [troubleshoot the run](guides/troubleshooting.md).

Use [the CycloneDX SBOM](guides/sbom.md) in `sbom.cdx.json` to exchange component versions.
Keep the full folder for [queries](query.md) and [replay](guides/saved-audits.md).
Review [sharing guidance](guides/ci.md#sharing-results) before publishing results.

## Guides

| I want to… | Start here |
|---|---|
| Check prerequisites | [Installation](install-tools.md) · [Supported inputs](guides/running.md#choose-an-input) |
| Choose projects or scopes | [Running an audit](guides/running.md) · [Workspace members](guides/running.md#workspace-members) |
| Interpret findings | <a id="read-the-digest"></a><a id="vulnerability-coverage-and-upgrade-guidance"></a>[Report and digest](guides/results.md) · [Worked example](guides/results.md#worked-example) · [Terminology](reference/terms.md) |
| Evaluate a change | <a id="usage-scan"></a><a id="read-candidate-recommendations"></a>[Recommendations](guides/recommendations.md) · [Compare two runs](reference/compare.md) |
| Repair what Audit found, from the plan to the last merge | [From audit to fixed dependencies](../dependency-remediation-flow.md) |
| Decide what to merge | [The plan's page](guides/remediation-plan.md), `remediation-plan.html`, and its [record](reference/records.md#remediation-plan), `remediation-plan.json` |
| Work with saved evidence | [Replay and migration](guides/saved-audits.md) · [Import tool JSON](guides/saved-audits.md#import-tool-output) · [Query one run](query.md) |
| Automate a decision | <a id="ci-and-exit-codes"></a>[Agent workflow](agents/README.md) · [CI and exit codes](guides/ci.md) |
| Manage data sent or retained | <a id="setup-nvd-api-key"></a><a id="shared-cache"></a><a id="advisory-enrichment"></a>[Network activity](advisory-sources.md#network-activity) · [Shared cache](advisory-sources.md#shared-cache) · [NVD setup](advisory-sources.md#setup-nvd-api-key) |
| Investigate other evidence | <a id="runtime-and-dependency-maintenance"></a>[Runtime and maintenance](guides/maintenance.md) · [Container OS evidence](image-os-evidence.md) |
| Diagnose a problem | [Troubleshooting](guides/troubleshooting.md) |

## Reference

- [Commands and options](reference/commands.md) and [run folder inventory](how-it-works.md#files-in-a-run)
- [How Audit works](how-it-works.md) and [rules by topic](rules.md)
- [Data formats and schemas](findings-schema.md) and [compatibility](guides/saved-audits.md#compatibility)

## Related Zazzles documentation

The sample gallery and the guides below are outside `docs/audit/`.
Links marked ↗ open third-party sites.

- [Zazzles documentation](../README.md) covers the full solution.
- [Automation examples](../automation.md) show how to run Audit and Code Scan on pull requests, on a schedule or with cron.
- [From audit to fixed dependencies](../dependency-remediation-flow.md#the-three-rule-layers) explains how Audit, the coding agent and the remediation workflow divide the work.
- [Fix packages and runtimes](../remediation/audit/README.md) has the rules that the remediation agent follows when it applies Audit's suggestions.
- [Remediation Framework qualification and recovery](../agent/how-it-works.md) covers the checks required for a remediation trial. For read-only use of an Audit bundle, start with the [Audit agent guide](agents/README.md).
