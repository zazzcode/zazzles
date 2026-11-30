# Composer audit fixtures

Composer 2.11.3 and PHP 8.6.0 captured the Symfony all-packages and production
outputs on 2026-11-29 using isolated copies of the files from
`vuln-symfony` at `086f81f941501bd1170b249e01107ba99beb2962`. Both audits exited 1.

DVWA at `a1978a2fed195acd093010af6395f86a281537ca` supplies the nested discovery
fixture. The root manifest from `vuln-drupal` at `de97ae7430f3c8c8223eeb76af4331178bcffefb`
supplies the no-lockfile case.

- `outputs/abandoned.json` is the capture auditing only the locked
  `sensio/framework-extra-bundle` package from the Symfony fixture. Composer exited 1.
- `outputs/policy.json` is the Symfony all-packages run with
  `config.policy.advisories.audit` set to `ignore`. Composer exited 1.
- `outputs/trimmed.json` keeps two real advisories for one package, clears the first CVE,
  and adds a hand-written abandonment record without a replacement.
- `outputs/clean.json` reproduces the captured empty-array shape for a nonempty lock
  with no findings.
