# Write tests in PHP

Read the [general rules](writing-tests.md) first. This file adds what differs
in PHP.

- **Framework.** Keep PHPUnit or Pest if present. Without one, add PHPUnit as a
  development dependency, in a version that supports the project's PHP version.
- **Web requests.** Use the framework's test client, such as Symfony's
  `WebTestCase`. Without a framework, send requests to a locally started
  application.
- **Data.** Use a separate test database and separate settings. Undo each test's
  changes.
- **Production mode.** Also load the main pages once with production settings.
  Debug mode can hide a failure or cause one.
- **False green.** PHPUnit can succeed when no test ran and when a test raised a
  warning or checked nothing. Use `--fail-on-empty-test-suite`,
  `--fail-on-warning` and `--fail-on-risky`, or the same settings in
  `phpunit.xml`. If the installed version does not know an option, check how many
  tests ran.
