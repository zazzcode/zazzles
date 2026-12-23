# Write tests before remediation

Use this standard when you add or change tests before an upgrade or a code
repair. Read the file for the project's language too:
[JavaScript and TypeScript](writing-tests-javascript.md),
[Python](writing-tests-python.md) or [PHP](writing-tests-php.md). Replace this
general advice with the project's own choices.

1. Use the project's test framework, folders, names and command. Without a
   framework, choose the usual one for the language, in a version that runs on
   both the old and the new runtime, and propose recording it here. If no
   version runs on both, start the old application on its old runtime and send
   it requests from tests that run on a newer one. Do not add a second framework
   beside a working one.
2. Write and run the test on the old version first. Test what a user or caller
   can see: the status, the content of the page or response, stored data and
   refused requests. Do not test private functions or the library itself.
3. For each place that will change, cover the normal case, a request that must
   be refused, and missing, empty and wrong-typed input. Add sign-in and access
   by a second user where the place depends on them.
4. Give each test one behavior and a name that says it. Check exact values. "No
   error" or a status code alone is not enough. Put many inputs for the same
   behavior in one table of cases, each with the smallest input that shows it.
5. Make each test independent. Create its own data and clean it up. Use no
   production data, real secrets or live outside services. Replace an outside
   service with a local stand-in, and also test its timeout and a bad answer.
   Fix the time and random values where they matter. Wait for a condition, not
   for seconds. The test must pass on any machine and in any order.
6. Break the expected result once and see the test fail. Then restore it.
7. Never delete, skip or loosen a test to get a green result. If a test expects
   the flaw, change it in the pull request that fixes the flaw, and say why.
8. Run the tests with one command, locally and in the hosted checks. The command
   must fail when a test fails or when no tests run. In the pull request, give
   the command, the number of tests that ran and the result.
