# Dependency Audit

[Zazzles modules](../README.md#modules) · [Dependency Audit user documentation](../docs/audit/README.md)

Dependency Audit finds known vulnerabilities in installed dependencies. The pure-Go `audit`
command runs npm, pnpm, pip-audit, OSV-Scanner, or Composer against supported lockfiles or pinned
requirements. It writes normalized findings, standalone HTML, a Markdown CI summary, and
raw evidence for replay. [Sample reports](../docs/samples/dependency-audit/README.md)

Each package record describes one installed version, with its advisories, dependency paths,
production or development scope, and available fix target. A repository can contain several
projects. The report shows which were audited and which need a different tool, configuration,
or lockfile.

Advisory coverage includes direct and transitive packages in the lockfile. Enrichment adds
evidence from OSV, NVD, KEV and EPSS. Opt-in maintenance focuses on direct dependencies and
reports publication dates, stable upgrades, deprecation and Node.js lifecycle.
Package maintenance checks apply to npm and pnpm. PHP projects with `composer.lock` receive
advisory and abandonment findings for direct and transitive packages. It uses private input snapshots
and checks public Packagist with Composer plugins and scripts disabled. [PHP setup](../docs/audit/install-tools.md#php-and-composer) ·
[PHP audit workflow](../docs/audit/how-it-works.md#php-audits)

Start with [installation and tool checks](../docs/audit/install-tools.md) and the
[user guide](../docs/audit/README.md). The [findings schema](../docs/audit/findings-schema.md)
defines the interface for Remediation Skills and other consumers.

[Architecture](../.zazz/architecture/sca-design.md) ·
[Dependency Audit specifications](../.zazz/specifications/audit/README.md)
