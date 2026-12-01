# Dependency Audit

[Zazzles modules](../README.md#modules) · [Dependency Audit user documentation](../docs/audit/README.md)

This directory holds **Dependency Audit**, the `audit` command. It runs the audit tool each
ecosystem already uses (npm, pnpm, pip-audit, OSV-Scanner or Composer), never installs or upgrades
packages, and adds advisory detail from OSV, NVD, KEV and EPSS, dependency paths, scope and fix
targets. Each run writes `findings.json`, `report.html`, `summary.md` and the raw evidence for
replay. [What Dependency Audit does](../README.md#dependency-audit)

| Path | Contents |
|---|---|
| [cmd/audit](cmd/audit/) | The `audit` command, built with `CGO_ENABLED=0` from the Go standard library only |
| [cli](cli/) | Commands, ecosystem runners for npm, pnpm, Python and Composer, enrichment, freshness, ingest, replay and reports |
| [internal](internal/) | Advisory enrichment, package freshness, the findings model and lockfile parsing |
| [testdata](testdata/) | Fixtures and saved tool output for offline tests |

**Use it:** [install the audit tools](../docs/audit/install-tools.md) · [user guide](../docs/audit/README.md) ·
[audit rules](../docs/audit/rules.md) · [findings schema](../docs/audit/findings-schema.md), the interface
for Remediation Skills and other consumers · [sample reports](../docs/samples/dependency-audit/README.md)

**Change it:** [contributor guide](../docs/contributing.md) · [design](../.zazz/architecture/sca-design.md) ·
[specifications](../.zazz/specifications/audit/README.md)
