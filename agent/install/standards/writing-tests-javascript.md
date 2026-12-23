# Write tests in JavaScript and TypeScript

Read the [general rules](writing-tests.md) first. This file adds what differs
on Node.js.

- **Framework.** Keep the one in use, such as Jest, Vitest, Mocha or the Node.js
  test runner. Without one, use Vitest in a Vite project and otherwise the
  Node.js test runner, which adds no dependency.
- **Web requests.** Start the application on a free port, or use the project's
  request test client. Close servers, timers and database connections.
- **Browser.** Keep Playwright or Cypress if present. Add one only for behavior
  that no request can show. Check that a clean install also provides the
  browser: a package manager can skip install scripts without an error.
- **Promises.** Await or return every one. Otherwise a test can pass before its
  check has run.
- **False green.** The Node.js test runner succeeds with zero tests, so check
  the count. Leave no `.only` behind, and do not use `passWithNoTests` or a task
  runner option that continues after a failure.
