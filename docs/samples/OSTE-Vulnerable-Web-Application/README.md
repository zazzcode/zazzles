# OSTE-Vulnerable-Web-Application sample

[All samples](../README.md) · [Answer key](../../../.zazz/evaluation/oste-vulnerable-web-application-detection-guide.md)

[OSTE-Vulnerable-Web-Application](https://github.com/OSTEsayed/OSTE-Vulnerable-Web-Application) is a small application in plain PHP
and MySQL, made to test security scanners. These notes are for revision
[`00f65b1`](https://github.com/OSTEsayed/OSTE-Vulnerable-Web-Application/tree/00f65b1). Its `LICENSE` file is AGPL-3.0, while its README names GPL-3.0.

## Status

| Product | Result |
| --- | --- |
| Code Scan | Not scanned yet, so there is no report and no score |
| Dependency Audit | Nothing to audit. The application has no `composer.json`, lockfile or other package manifest |

Dependency Audit ran on 2026-12-30 with the build from `stage` at `588d6d9`, with recommendations on. It answered
“Audit found no project to audit. This is not a clean result.” So there are no findings, no upgrade plan and no package
list to publish. The versions of PHP and MySQL that a server would use are not stated in the application.

## Known vulnerabilities

We count the **16 vulnerabilities that we confirmed in the source**. Every score for this application uses that number.

| Kind | Upstream README | Confirmed in the source |
| --- | ---: | ---: |
| OS command injection | 4 | 4 |
| SQL injection | 5 | 4 |
| Cross-site scripting | 8 | 8 |
| **Total** | **17** | **16** |

The `SQL` folder has six pages. Four can be attacked. `SQL/page2.php` and `SQL/page3.php` cannot: they compare the
submitted number in PHP, and it never reaches the SQL text. A report of SQL injection there is a false positive.

The [answer key](../../../.zazz/evaluation/oste-vulnerable-web-application-detection-guide.md) gives the file and line of each one.
It was written by reading the source, before any scan. Nothing was run.
