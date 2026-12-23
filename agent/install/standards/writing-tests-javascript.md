# Write tests in JavaScript and TypeScript

Read the [general rules](writing-tests.md) first. This file adds what differs
on Node.js.

- **Framework.** Keep the one in use, such as Jest, Vitest, Mocha or the Node.js
  test runner. Without one, use Vitest in a Vite project and otherwise the
  Node.js test runner, which adds no dependency. It needs Node.js 16.17 or
  later; for an older application, follow rule 1 of the general rules.
- **Web requests.** Start the application on a free port, or use the project's
  request test client. Close servers, timers and database connections.
- **Browser.** Keep Playwright or Cypress if present. Add one only for behavior
  that no request can show. Check that a clean install also provides the
  browser: a package manager can skip install scripts without an error.
- **Promises.** Await or return every one. Otherwise a test can pass before its
  check has run.
- **False green.** The Node.js test runner succeeds when no file matches, and
  counts a file without any test as one passed test: check the test names, not
  only the count. Run Mocha 9.1 or later with `--fail-zero --forbid-only`; older
  versions reject or ignore `--fail-zero`, so check which tests ran. Leave no
  `.only` behind, and do not use `passWithNoTests` or a task runner option that continues
  after a failure.
