# Configuration analysis

[Architecture overview](README.md#overview)

This page owns the design of the configuration family: which files are read, how a setting is joined to application facts, and
where the code stands. The [configuration rules](../../docs/scan/analysis/configuration.md) own the questions, the joined facts
and the outcomes.

| Records | Code |
| --- | --- |
| PHP, Symfony and deployment files | `scan/internal/langphp/configuration*.go`, readers in `scan/internal/deployconf` |
| Express session cookies | `scan/internal/langjs/configuration.go` |
| Express directory listing with an inventory of the directory, with a protocol of its own | `scan/internal/langjs/configuration.go`, `directory_artifacts.go` |

`ConfigurationProtocolFor` (`analysispacks/configuration.go`) chooses the protocol; the versions are in the
[analyzer table](analysis-packs.md#current-implementation-status). The policy is `judge/configuration.go`.

A setting is a defect only together with application facts: which directory a listing exposes, which entries change state, which
file a privileged schedule runs. That is why the family is in Code Scan. It stops at a closed list of files and a closed list of
checks. It is not a scanner for infrastructure as code. Nothing is executed and no variable is expanded.

**Deployment files are read only when the scan includes PHP files.** The PHP runner owns the reader, and it runs only when the
target has PHP files or the selected entry is one. In a project of only JavaScript, TypeScript or Python, an `autoindex on` in an
nginx file gives no record and no gap. There is no Python producer for this family.

## Files that are read

The walk (`scan/internal/walk/walk.go`) collects two lists: `Result.Config` for files of a Composer project and `Result.Deploy`
for deployment files. A file is at most 256 KiB and a list holds at most 200 files. Symbolic links are not opened. The directories
in `walk.DefaultSkipDirs`, such as `vendor` and `node_modules`, and the `var/` directory of a Composer project are not read.

| List | Paths that the checks use |
| --- | --- |
| Config | `config/packages/framework.yaml`, `config/packages/web_profiler.yaml`, `.env`, `.env.local`, `.env.prod`, `.env.prod.local` |
| Deploy | `Dockerfile`, `Dockerfile.*`, `*.dockerfile`; `.htaccess` anywhere; `*.conf` and `php.ini` under `docker/`, `.docker/`, `deploy/`, `config/apache/`, `config/nginx/`, `apache/`, `nginx/` and `etc/`; a `php.ini` at the scan root; `crontab`, `*.cron` and `cron.d/` |

The Config list also holds routing, service and template files that other parts of the PHP adapter read.

A deployment file can name another file: a `COPY` source, or the script of a schedule line. Such a path goes through
`containedPath`, the same rule as for a walked file: it stays inside the scan root, and no part of it is a symbolic link or a
skipped directory. Each file is read once for each scan (`fileText`) and parsed once for each project (`deployment`). All checks
and the address-trust reader share that view.

## Environment files

An environment file contributes `APP_ENV` and `APP_DEBUG` only. Every other line is discarded before a value is stored. The reader
takes one physical line at a time, because dotenv has no line continuation, and keeps a value only when it is one plain word.
Joining a continuation line would put the next variable's value into the kept key.

The deployed value is built in order: the project's `.env`, then `.env.local`, each only when the image copies it or the project
has no Dockerfile, then each file that a `COPY` places at the project root as `.env` or `.env.local`. A file placed under another
name, such as `.env.prod`, is not applied. When a placed file cannot be read, no value is recorded.

## Why the records are judged

Each record carries the setting, its scope and the joined application facts. The model answers `setting_effect`, `weakness` and
`mitigation`. A hardened value makes no record. The scanner does not decide that a setting is a defect. The instruction of the
request says what each kind of joined fact means and what the directive does as documented, and prescribes no answer. Whether the
setting is in effect rests on recorded facts: the `COPY` that ships the file, the `a2enconf` or `a2ensite` that enables an Apache
file under an `-available` directory, and the `environment` fact for a framework setting.

The `scope` evidence role is the place that fixes where a setting applies: the `<Directory>` or `location` line, the `.htaccess`
file, the `when@` block or the project manifest, the `COPY` that deploys an environment file, the image or cron file of a
schedule. A setting with no such place keeps the role empty, and the policy holds the claim for evidence. Each setting is anchored
at its own line and byte range, so two settings of one file are two findings.

The policy keeps the [order of every family](../standards/analyzers.md#what-protected-needs). Each check has its own SARIF rule,
`scan/insecure-configuration/<check>`.

## Checks in PHP and deployment files

| Check | Recorded when | Joined facts | No record when |
| --- | --- | --- | --- |
| `directory_listing` | Apache `Options` whose effective list includes `Indexes`, or nginx `autoindex on` | Scope directory, whether it maps to the document root, upload destinations inside it | `-Indexes`, `Options None`, `autoindex off`, or the directive absent |
| `csrf_disabled` | `framework.csrf_protection: false` at the top level or under `when@prod`, which overrides the top level for every framework key. `when@dev` and `when@test` are not read | Up to eight session-authenticated state-changing entries, and any `isCsrfTokenValid` or `csrf_token_id` mitigation | `true`, `~`, or the key absent |
| `session_cookie_script_readable` | `cookie_httponly: false`, or `session.cookie_httponly` of `0`, `Off` or `false` in a read `php.ini`, or `ini_set` of it to a literal false, or the `httponly` flag of `session_set_cookie_params` or of a `setcookie` named by `session_name()` when it is false or a variable assigned false earlier in the same scope | Whether a session-authenticated entry exists (`unknown` in plain PHP, which has no access model), and each false assignment of a variable flag | `true`, absent, or `On` |
| `session_cookie_insecure_transport` | `cookie_secure: false`, or `session.cookie_secure` of `0`, `Off` or `false` in a read `php.ini`, or the `secure` flag of the same PHP calls. `ini_set` of it is not read | The same | `true`, `auto`, absent |
| `debug_enabled` | Deployed `APP_DEBUG` of `1` or `true`, `APP_ENV=dev`, `display_errors` of `On`, `1` or `stdout`, or `web_profiler` enabled outside `when@dev` and `when@test` | Which file is the deployed one | `prod`, `0`, `Off`, or a `when@dev` block |
| `remote_include_enabled` | `allow_url_include` of `On`, `1`, `true` or `yes` in a read `php.ini` | Up to eight `include` or `require` operations whose operand a request reaches (`php-include-v1` path candidates), or a fact that none is recorded | `Off`, `0`, absent. `allow_url_fopen` is not a check |
| `scheduled_privileged_writable` | A schedule, an execution chain and a writable link all exist | The schedule, the chain and the ownership line | No file of the chain is writable by another user |

## JavaScript and TypeScript

The producer reads `app.use` calls of an Express receiver and records three of the same checks:

- `directory_listing` for a verified `serve-index`. It joins the mount path, the directory, the access of the mount, the
  middleware before it, up to eight names in the directory (`directory_contents`), and up to eight places in the source that name
  a path inside it. It also looks at up to 48 visible entries of at most 64 KiB each and records their structure, never their
  values, and the application's own writers into the directory.
- `session_cookie_script_readable` and `session_cookie_insecure_transport` for an explicit `false` of `httpOnly` or `secure` in
  the options of `express-session` or `cookie-session`. An absent option is not recorded, nor is `res.cookie`, because a name does
  not show that a cookie carries the session.

For the listing, `judge/configuration.go` gives Confirmed vulnerability only with a recorded sensitive artifact or writer. Names alone stay in
Review.

## Deployment mapping

`WORKDIR`, `COPY` and `ADD` with literal operands map container paths to project paths. The mappings are a list in `COPY` order,
because the output must not depend on the order of a map. The longest destination wins and, between equal ones, the later `COPY`.
Only the last build stage is read. A build argument, a glob, a `COPY --from` or a source outside the build context records
`deploy_mapping_unresolved`. A web-server file copied under `/etc/apache2/`, `/etc/httpd/`, `/usr/local/apache2/conf/` or
`/etc/nginx/`, or a `.htaccess` under the document root, is `config_installed`. An `.htaccess` scope is its own directory, a
project path that needs no mapping. With no Dockerfile, a scope path matches an existing project directory by its trailing
segments, longest first, or the record carries `deploy_mapping_unresolved`. The document root is a stated `DocumentRoot` or
server-level nginx `root` that maps to the project, else the framework's public directory, else the project root, which plain PHP
serves whole.

## Readers

`deployconf` has one file per format over a shared lexer. The formats differ in ways that a single reader would get wrong. `;` is
a comment only in `php.ini`; it ends a statement in nginx and separates commands in a `RUN`. A trailing backslash continues a line
in Apache and Dockerfile syntax and nowhere else. Apache `Options` merges a relative list with the list in force in the same
scope, compares names without case and expands `All`. nginx is read as statements and nested blocks, and a prefix `location`
resolves under the `root` in force wherever in the block that `root` is written.

## Scheduled commands

A system crontab line has six fields, the sixth a user. A five-field line installed by `crontab` runs as the Dockerfile `USER`,
default `root`. `cd <dir> &&` sets the working directory for the rest of the line and for one level of `bash`, `sh`, `php` or `./`
script. A relative path with no `cd` is not resolved, because cron's own directory is not in the files. Only a word that is a
plain path counts as a file of the chain. The last `chown` that covers a file names its owner, so a later `chown` back to the
schedule user removes the link. A link is writable when the same Dockerfile `chown`s it, or a directory that contains it with
`-R`, to a user other than the schedule user, or `chmod` gives group or other write, or `COPY --chown=` names such a user.
`writableLink` compares names and no privileges: any other owner counts, and two equal names record nothing.

## Address trust

For each `address_check` whose source is `framework_client_ip`, the record gains `address_trust` of `configured`,
`not_configured`, `partial` or `unread` from `trusted_proxies`, `trusted_headers`, Apache `remoteip` and nginx `real_ip`. The
values ride the existing evidence text. The gap `address_trust_configuration_unread` is recorded when no file that could state the
trust is on the lists, or when one of them could not be read.

## Shell URL client

`api.php-shell-url-client-v1` is a second record at a command sink whose literal program is `curl` or `wget` and whose request
value is in a URL position. Quoting the argument does not remove the request. The command candidate and its request are unchanged.

A string value built by concatenation or interpolation keeps its parts in order, each literal text or a value (`phpValue.pieces`).
The contract splits those parts into shell words and reads the option table. It evaluates nothing, so a sink inside the command
argument is recorded once, and a command held in a variable keeps each word's own value. A join of two branches and the result of
a call drop the parts. Plain PHP selects the input component `source.php-input-ssrf-v1`.

## Gaps

| Gap | Recorded when |
| --- | --- |
| `config_file_unread` | A listed file is too large, unreadable or a symbolic link. It blocks the claim when it is on the record |
| `config_list_truncated` | A list passed 200 files |
| `deploy_mapping_unresolved` | A container path could not be mapped to the project. It blocks the claim |
| `configuration_entry_missing` | A setting was read in PHP or a deployment file, but the project has no entry to report it under |
| `address_trust_configuration_unread` | [Address trust](#address-trust) is not known |
