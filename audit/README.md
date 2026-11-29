# Dependency Audit

[Zazzles modules](../README.md#modules) · [Dependency Audit user documentation](../docs/audit/README.md)

Dependency Audit finds known vulnerabilities in installed dependencies. The pure-Go `audit`
command runs npm, pnpm, pip-audit, or OSV-Scanner against supported lockfiles or pinned
requirements. It writes normalized findings, standalone HTML, a Markdown CI summary, and
raw evidence for replay. [Sample reports](../docs/samples/dependency-audit/README.md)

Each package record describes one installed version, with its advisories, dependency paths,
production or development scope, and available fix target. A repository can contain several
projects. The report shows which were audited and which need a different tool, configuration,
or lockfile.

Advisory coverage includes direct and transitive packages in the lockfile. Enrichment adds
evidence from OSV, NVD, KEV and EPSS. Opt-in maintenance focuses on direct dependencies and
reports publication dates, stable upgrades, deprecation and Node.js lifecycle.
Package maintenance checks apply to npm and pnpm. PHP support is planned.

Start with [installation and tool checks](../docs/audit/install-tools.md) and the
[user guide](../docs/audit/README.md). The [findings schema](../docs/audit/findings-schema.md)
defines the interface for Zazzles Agent and other consumers.

[Architecture](../.zazz/architecture/sca-design.md) ·
[Dependency Audit specifications](../.zazz/specifications/audit/README.md)
