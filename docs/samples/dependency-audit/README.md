# Dependency Audit sample reports

[Dependency Audit guide](../../audit/README.md) · [Sample results](../README.md)

These saved reports show advisory findings, dependency scope, and upgrade candidates. The
HTML reports open on GitHub Pages after the sample files merge into `stage`. To preview a report
from a checkout, open its local HTML file in a browser.

## Apps with matching Code Scan reports

ThreatByte and VulnerableSymfony use matching upstream revisions in both tools. Juice Shop's
Audit report uses a later upstream revision with committed lockfiles.

| Application | Input and coverage | Reports |
| --- | --- | --- |
| [OWASP Juice Shop](https://github.com/juice-shop/juice-shop/tree/bbcf269708853b5b0456566e66f812e9104117cc) · Node.js | npm 12.2.0 on the root and Angular frontend `package-lock.json` files, including production and development packages. | [Audit HTML](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/report.html) · [Audit JSON](juice-shop/findings.json) · [Code Scan](https://zazzcode.github.io/zazzles/juice-shop/findings.html) |
| [ThreatByte](https://github.com/anotherik/ThreatByte/tree/ede28f27e7e5061866a67b19b6088df4dd11c569) · Python | pip-audit 2.10.1 on the packages pinned in `requirements.txt`. | [Audit HTML](https://zazzcode.github.io/zazzles/dependency-audit/threatbyte/report.html) · [Audit JSON](threatbyte/findings.json) · [Code Scan](https://zazzcode.github.io/zazzles/ThreatByte/findings.html) |
| [VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony/tree/086f81f941501bd1170b249e01107ba99beb2962) · PHP | Composer 2.11.3 on `composer.lock`. Covers 96 production and 35 development packages, including transitive packages. The report records 75 advisories and one abandoned package. | [Audit HTML](https://zazzcode.github.io/zazzles/dependency-audit/vulnerable-symfony/report.html) · [Audit JSON](vulnerable-symfony/findings.json) · [Code Scan](https://zazzcode.github.io/zazzles/vuln-symfony/findings.html) |

## Additional Audit examples

| Sample | Input and coverage | Reports |
| --- | --- | --- |
| vuln-nextjs | pnpm 11.25.0 on `pnpm-lock.yaml`. Production and development, direct and transitive dependencies. | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/report.html) · [JSON](vuln-nextjs/findings.json) |
| Capital | pip-audit 2.10.1 on `requirements.txt`. The Yarn frontend is outside this Python-only run. | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/capital/report.html) · [JSON](capital/findings.json) |
| Python lockfile fixtures | OSV-Scanner 2.7.1 on uv, Poetry, Pipenv, PDM and `pylock.toml` fixtures. The Pipenv input shows development scope. | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/python-lockfiles/report.html) · [JSON](python-lockfiles/findings.json) |

## Provenance

- Juice Shop uses upstream revision `bbcf269` (20.5.0), with lockfiles for the
  [root](https://github.com/juice-shop/juice-shop/blob/bbcf269708853b5b0456566e66f812e9104117cc/package-lock.json)
  and [frontend](https://github.com/juice-shop/juice-shop/blob/bbcf269708853b5b0456566e66f812e9104117cc/frontend/package-lock.json).
  npm queried the public registry. The root and frontend audits completed with 112 and 15
  advisories, respectively. Some dependency paths and one upgrade's change size could
  not be established. Enrichment used OSV, KEV and EPSS. The [Code Scan sample](../juice-shop/README.md) uses the earlier revision `f189f52`.
- VulnerableSymfony ran with `--ecosystems php --no-input` on a disposable copy, using PHP 8.6.0
  and public Packagist. Advisory enrichment used OSV, NVD, KEV and EPSS. The report link credits
  [Secureaks](https://github.com/Secureaks/VulnerableSymfony).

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
as `findings.json`, then run `audit report --out <directory>`. For an attributed sample, add
`--source-url` with the upstream repository URL. The renderer regenerates the HTML offline.
