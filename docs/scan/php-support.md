# PHP analysis

[Code Scan documentation](README.md) · [Detection capabilities](detection-capabilities.md) · [Symfony](symfony-support.md) · [Twig](detection-capabilities/twig.md)

This page lists which entries and request values Code Scan reads in plain PHP, how it follows
values, what is checked there, and the limits. Routes, services and Doctrine are in
[Symfony](symfony-support.md). No other framework has its own support: Laravel or Drupal routes, for
example, are not found, and their files count only as files that the server can serve. The scan
reads source only. It does not run PHP, install packages or open a database.

[Build the scanner](getting-started.md#compile) and
[set the key of a provider](decision-models.md#credentials-and-local-environment). Then
[run a scan](running-scans.md#run):

```sh
./bin/scan --routes /path/to/php-app
./bin/scan --analyze --judge openai --entry admin/search.php --output-dir /path/to/findings /path/to/php-app
```

Without `--entry` every `.php` and `.phtml` file that a web server can serve is an entry.

## Entries and request values

| What | What is read |
| --- | --- |
| Entries | Each served `.php` and `.phtml` file |
| Request values | `$_GET`, `$_POST`, `$_REQUEST`, `$_COOKIE`, `$_SERVER` and `$_FILES`, by key or as a whole, such as `foreach ($_POST as …)`; the body from `php://input`, also after `json_decode` |
| Stored values | `$_SESSION`, linked to the writes of every entry; database columns, when the statements are literal |
| Configuration files | A fixed list: Apache, nginx, Dockerfile, cron and `php.ini` files, and two environment keys ([insecure configuration](detection-capabilities/insecure-configuration.md)) |

## What is checked

The [class table](detection-capabilities.md#vulnerability-families) shows which weaknesses are read
in PHP. Each links to its page with the recorded forms, the Review cases and the gaps. `nosql` and
`pollution` do not read PHP: a `MongoDB\Client` query gives no NoSQL record.

Details that apply to PHP only:

- **SQL.** mysqli (object and function style), PDO and SQLite3 are known drivers, with `prepare`,
  the bind calls and `execute`. A bound parameter does not repair a name that was put into the text.
- **Commands.** `escapeshellarg` is a control. Removing a few characters with `str_replace` is not, when a
  character that the shell acts on is left. `is_numeric` on the parts of an `explode` limits them.
- **HTML output.** `echo`, `print` and `<?= ?>` are read with the place in the surrounding HTML:
  text, attribute, URL, script or style. `htmlspecialchars` and `htmlentities` encode for HTML text.
  `urlencode` protects only in markup and URL positions, not in a script.
- **Files.** A variable `include` or `require` is a path operation. `move_uploaded_file` gives an
  upload record and a path record. `basename` and a fixed list of names are controls.
- **SSRF.** In plain PHP only a literal `curl` or `wget` shell command is recorded.
  `file_get_contents`, `fopen` and the cURL functions give an SSRF record only in a Symfony project.
- **Mass assignment.** `foreach ($_POST as $k => $v) { $obj->$k = $v; }` and the same with `set…`
  methods of a class of the project. Which fields are sensitive is only a hint from their names.
- **Authorization.** An address check as the only guard of a file that writes to the database or to
  files, and an `UPDATE` or `DELETE` whose `WHERE` uses a request value. Symfony routes get the
  fuller check.
- **Accounts.** Different answers after a lookup of an account, recovery secrets sent with `mail()`,
  and fast password digests.
- **Logging.** `error_log`, and PSR-3 and Monolog loggers.

## How values are followed

Values are followed through assignments, string building, conditions, `switch`, loops, `die` and
`exit`, helper functions with global variables, constants, and `include` and `require` with a path
that the source fixes.

**Classes.** A class is found by its namespace and `use` lines, when exactly one declaration has the
name. Otherwise `php_class_unresolved` gives the reason. `new C(...)`, `$obj->m()`, `$this->m()`,
`self::`, `static::` and `parent::` are followed through traits and up to 4 parent classes, and
properties are tracked. A class or property name that is chosen at run time is not followed.

**Stored values.** A read of a column is linked to the writes of the same column. The link shows
that the value can flow there, not that a row exists or which request came first. A write whose
values do not match its column list is not linked. A value with no known writer stays in Review, and
one that only the server generates is no request value.

## Limits

- Not followed completely: loops, references, functions called by a variable name, calls through an
  interface, and includes whose path is not fixed (`php_dynamic_include`). Composer's autoload
  mapping is not read; namespaces are. A limit that was reached stays visible as a gap and never
  counts as protection.
- Helper calls are followed to depth 4 and 256 calls per entry, includes to depth 8. A source file
  can have 2 MiB and a value 64 paths. [Limits for Symfony](symfony-support.md#bounds)
- **Scan time grows with optional conditions.** A file that adds 22 optional filters to one query
  scans in seconds; 26 take one to two minutes, and each further one multiplies the time.

References: [mysqli](https://www.php.net/manual/en/book.mysqli.php) ·
[PDO](https://www.php.net/manual/en/book.pdo.php) ·
[SQLite3](https://www.php.net/manual/en/book.sqlite3.php) ·
[escapeshellarg](https://www.php.net/manual/en/function.escapeshellarg.php) ·
[htmlspecialchars](https://www.php.net/manual/en/function.htmlspecialchars.php). Results on DVWA:
[PHP evaluation](../../.zazz/evaluation/php-support-results.md)
