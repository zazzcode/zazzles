# Settings and configuration

[How Code Scan works](../how-it-works.md) · [Decision model](decision-model.md) · Next: [Bounds and gaps](bounds-and-gaps.md)

Some weaknesses are a setting and not a dangerous call: a directory listing, a debug mode, a session cookie that a script can read. No value of
a request is needed for them. This page says where Code Scan reads settings and where it does not.

## How it works

1. The scanner reads a fixed list of framework and deployment files, and a few settings in code.
2. It joins each setting with facts of the application, for example which directory a listing shows and whether uploads land there.
3. The decision model answers three questions: is the setting in effect, do these facts make it a weakness, and does something recorded beside
   it remove the weakness?

| Where | What is read |
|---|---|
| Files, in a project with PHP | Apache, nginx, Dockerfile, cron and `php.ini` files, Symfony YAML, and two keys of an environment file |
| PHP code | `ini_set('session.cookie_httponly', ...)`, `session_set_cookie_params`, and `setcookie` for the session cookie |
| Express code | `serve-index`, and the cookie options of `express-session` and `cookie-session` |
| Python | Nothing |

The [list of files and checks](../detection-capabilities/insecure-configuration.md) is complete. A setting that holds for more than one entry is
shown once ([settings in the report](../interpreting-results.md#settings)).

## What it does well

- **A setting is judged with its surroundings.** A listing of a public folder is not the same as one of a folder with uploads.
- **It says which environment a setting belongs to,** so a setting for development alone is not reported for production.
- **Values of other environment variables are never read,** so no secret of such a file can reach a report or a request.

## Limits and nuances

- **Settings written in code are mostly not read:** a policy for other origins (CORS) that the code writes, a debug mode that the code switches
  on, and a cookie without `Secure` or `HttpOnly` other than those in the table. They give no record
  ([issue 480](https://github.com/zazzcode/zazzles/issues/480), [issue 212](https://github.com/zazzcode/zazzles/issues/212)).
- **The files are read only when the scan includes PHP files.** A JavaScript, TypeScript or Python project without them gets no record from
  these files, and the report shows no gap for that.
- **Not on the list:** Kubernetes, Helm, Terraform, Ansible, docker-compose and CI files
  ([not recorded](../detection-capabilities/insecure-configuration.md#not-recorded)).
- **What only the running system shows,** such as the settings of a live server, is outside of a source scan.
- **A list of middleware in the settings** is another topic ([middleware](middleware-and-shared-code.md#limits-and-nuances)).

## Known cases in the samples

- **Juice Shop, found:** the listing of `/support/logs`, with the log files that the application writes there ([sample
  notes](../../samples/juice-shop/README.md)).
- **Juice Shop, missed:** CORS, and session cookies set with `res.cookie` ([scanner comparison](../scanner-comparison.md#what-code-scan-misses)).
- **DVWA, found:** the session cookie without `Secure` (`dvwa/includes/dvwaPage.inc.php:72`) and `allow_url_include` in the root `php.ini:5`
  ([sample notes](../../samples/dvwa/README.md)).

## Read more

- [Insecure configuration](../detection-capabilities/insecure-configuration.md): files, checks, gaps and repairs.
- [Rules of the analysis](../analysis/configuration.md) and the [design](../../../.zazz/architecture/configuration-analysis.md).
- [Next.js practice checks](../nextjs-support.md#framework-practice-observations): checks of `next.config` and environment files without a model.
