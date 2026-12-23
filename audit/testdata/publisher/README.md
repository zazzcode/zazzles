Recorded answers of `GET https://api.github.com/repos/OWNER/REPO/security-advisories`, taken on
2026-12-23 without a token from public repositories. Each advisory keeps only the fields Audit reads.

- `urllib3.json`, `email-validator.json`, `phpunit.json`, `marked.json`: every advisory of
  `urllib3/urllib3`, `egulias/EmailValidator`, `sebastianbergmann/phpunit` and `markedjs/marked`.
- `undici.json`: the advisories of `nodejs/undici` that name 8.14.1 as a fix.
- `laravel.json`: the advisories of `laravel/framework` that name `illuminate/database`, in one field
  with `laravel/framework`.
- `symfony.json`: the advisories of `symfony/symfony` that name `symfony/http-foundation`.

`origins.json` is recorded from `GET https://api.github.com/advisories?affects=...` on the same day: the
reviewed advisories for `phpunit/phpunit` and two of those for `django`, with the fields Audit reads.
