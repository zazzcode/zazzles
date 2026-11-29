# Dependency Audit sample reports

[Dependency Audit guide](../../audit/README.md) · [Sample results](../README.md)

These saved reports show advisory findings, dependency scope, and upgrade candidates. The
HTML reports open on GitHub Pages after the sample files merge into `stage`. To preview a report
from a checkout, open its local HTML file in a browser.

| Sample | Input and coverage | Reports |
| --- | --- | --- |
| vuln-nextjs | pnpm 11.25.0 on `pnpm-lock.yaml`. Production and development, direct and transitive dependencies. | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/report.html) · [JSON](vuln-nextjs/findings.json) |
| ThreatByte | pip-audit 2.10.1 on `requirements.txt`. The report covers listed pins. | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/threatbyte/report.html) · [JSON](threatbyte/findings.json) |
| Capital | pip-audit 2.10.1 on `requirements.txt`. The Yarn frontend is outside this Python-only run. | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/capital/report.html) · [JSON](capital/findings.json) |
| Python lockfile fixtures | OSV-Scanner 2.7.1 on uv, Poetry, Pipenv, PDM and `pylock.toml` fixtures. The Pipenv input shows development scope. | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/python-lockfiles/report.html) · [JSON](python-lockfiles/findings.json) |

## Provenance

- The pnpm report uses the saved Dependency Audit 02 run against the public
  [vuln-nextjs revision](https://github.com/zazzcode/vuln-nextjs/commit/335a717c9ac43b47595a4c78fdb44c80b9ee2fba).
- The Python requirements runs used Python 3.12.16 on Darwin arm64. The inputs were copied
  from these public revisions. [ThreatByte](https://github.com/anotherik/ThreatByte/commit/ede28f27e7e5061866a67b19b6088df4dd11c569) ·
  [Capital](https://github.com/Checkmarx/capital/commit/70c0bfd93d83b266f8e85fb7b21509718b657ac0)
- The synthetic lockfile run used the [OSV-Scanner fixtures](../../../audit/testdata/osv-scanner/README.md).
- The Python reports were enriched using OSV, KEV and EPSS. The findings files preserve
  per-source status, including the skipped NVD lookups. The reports show the advisory
  data available at capture time.

The Python samples include old pinned releases with known advisories. ThreatByte pins Flask
2.2.5, released in May 2023, and the lockfile fixtures include Requests 2.19.1, released in
June 2018. [Flask release](https://pypi.org/project/Flask/2.2.5/) ·
[Requests release](https://pypi.org/project/requests/2.19.1/)

Python coverage does not measure release age, publication cadence or publisher deprecation. Audit currently
offers those package maintenance checks for npm and pnpm. See the
[maintenance guide](../../audit/README.md#runtime-and-dependency-maintenance).

To rebuild the HTML from a saved findings file, copy the JSON into a scratch directory
as `findings.json`, then run `audit report --out <directory>`. The normalized findings
are sufficient to render the report offline.
