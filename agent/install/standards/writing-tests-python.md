# Write tests in Python

Read the [general rules](writing-tests.md) first. This file adds what differs
in Python.

- **Framework.** Keep the one in use. Without one, use pytest. Pin it with the
  development requirements, not with the production ones.
- **Web requests.** Use the framework's own test client, such as those of Flask,
  Django and FastAPI. Also start the application once the way production does.
- **Data.** Use a test database and fixtures that clean up. Never use the
  development database file.
- **Outside services.** When an HTTP library changes, send its requests to a
  small local server. A mocked library call does not test the library's upgrade.
- **Warnings.** Show them. Name new warnings after an upgrade in the pull
  request.
- **False green.** Set `xfail_strict = true` for pytest: without it, a test that
  is expected to fail and passes stays green. Check how many tests ran:
  `unittest` succeeds with zero tests before Python 3.12.
