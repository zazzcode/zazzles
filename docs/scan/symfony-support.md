# Symfony analysis

[Code Scan documentation](README.md) · [PHP](php-support.md) · [Symfony coverage](detection-capabilities/symfony.md) · [Twig coverage](detection-capabilities/twig.md)

This page covers how to scan a Symfony application and where the analysis stops. Every form of
route, request value, service, stored value and operation that is read is in [Symfony
coverage](detection-capabilities/symfony.md). Template output is in [Twig
coverage](detection-capabilities/twig.md). Everything on the [PHP page](php-support.md) applies too.

## Scan an application

Point the scanner at the directory that holds the application's `composer.json`.
[Build the scanner](getting-started.md#compile) first.

```sh
./bin/scan --routes /path/to/symfony-app
./bin/scan --analyze --entry src/Controller/ArticleController.php \
  --route '/articles/{slug}' --judge gemini --output-dir /path/to/findings /path/to/symfony-app
```

`--entry` selects the routes that a controller file declares. `--route` is the route pattern with its
placeholder braces.

<a id="entries-and-inputs"></a>

**When a project counts as Symfony.** The nearest `composer.json` names `symfony/framework-bundle` in
`require`. PHP files are then entries only in `public/` or in the folder that `extra.public-dir` names.

**What a Symfony project adds** to plain PHP: routes with the access that the security configuration
requires, typed request readers, services, Doctrine entities and queries, Twig output, HttpClient
and other Symfony operations, SSRF through PHP URL functions and cURL, and the checks for accounts,
mass assignment and authorization that use the security configuration. `nosql` and `pollution` do
not read Symfony; Doctrine MongoDB ODM is not supported.

A value that depends on the environment is shown as a condition on the path, not as protection.
Protection always belongs to one operation and the value that reaches it.

## Bounds

- **Not read:** `vendor/` and the project's `var/`. Nothing is executed: no Composer, no console, no
  controller, no template and no service container.
- **Configuration files** can have 1 MiB. Symbolic links, unreadable files, unknown YAML tags and unresolved
  values are gaps. Values for other environments are kept apart from the base values.
- **Helper calls** are followed to depth 4 and 256 calls per entry.
- **Not found as routes:** routes in XML or PHP files and API Platform. Console commands, event
  subscribers and Messenger handlers are no routes: a dangerous call in them is found under a
  `function` entry, as a [function without a route](php-support.md#functions-without-a-route). A
  console command can also count as a writer of a stored value.
- **Not used as controls or inputs:** Symfony Forms and Validator constraints, voters and custom
  authenticators.
- **Twig:** macro bodies, `embed` overrides, templates chosen at run time, sandbox policy and HTML
  of mails are not read. A macro and its call are recorded as gaps.
- **Doctrine:** mappings in XML or YAML, custom naming strategies, full DQL parsing and lifecycle
  listeners are not modeled.
- **Secrets** committed to the repository are not looked for.

[What is recorded in Review and what is not recorded](detection-capabilities/symfony.md#recorded-in-review)

References: [routing](https://symfony.com/doc/6.4/routing.html) · [request and
response](https://symfony.com/doc/6.4/components/http_foundation.html) · [service
container](https://symfony.com/doc/6.4/service_container.html) ·
[Process](https://symfony.com/doc/6.4/components/process.html) ·
[HttpClient](https://symfony.com/doc/6.4/http_client.html) ·
[Twig](https://twig.symfony.com/doc/3.x/) · [Doctrine
DBAL](https://www.doctrine-project.org/projects/doctrine-dbal/en/3.10/reference/data-retrieval-and-manipulation.html)
· [Doctrine ORM
QueryBuilder](https://www.doctrine-project.org/projects/doctrine-orm/en/2.20/reference/query-builder.html)
· [PSR-3](https://www.php-fig.org/psr/psr-3/)
