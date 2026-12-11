# Dependency Audit

[Zazzles modules](../README.md#modules) · [Dependency Audit user documentation](../docs/audit/README.md)

This directory holds **Dependency Audit**, the `audit` command. It runs the audit tool each
ecosystem already uses (npm, pnpm, pip-audit, OSV-Scanner or Composer), never installs or upgrades
packages, and adds advisory detail from OSV, NVD, KEV and EPSS, dependency paths, scope and fix
targets. Each run writes `findings.json`, `report.html`, `summary.md` and the raw evidence for
replay. [What Dependency Audit does](../README.md#dependency-audit)

## PHP and Python prerequisites

| Project input | Tools to put on the trusted PATH used by Audit |
| --- | --- |
| PHP with `composer.json` and `composer.lock` | PHP CLI with JSON, OpenSSL and cURL, plus **Composer 2.11.4** for remediation work. Bound capture was qualified on PHP 8.6.0. |
| Python with pinned requirements and no supported lockfile | An isolated environment with **pip-audit 2.10.1** and `filelock`. Python 3.12 is the tested interpreter. |
| Python with `uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock` or `pylock.toml` | **OSV-Scanner 2.7.1**. Audit reads the existing lock directly. |

Run `audit tools` from the shell that starts the audit. Select the detector for the project input.
A Python project with only `pyproject.toml` needs a reviewed lockfile or exact requirements.
[PHP and Python tool setup](../docs/audit/install-tools.md)

## Module layout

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
