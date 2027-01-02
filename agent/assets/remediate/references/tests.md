# Make the tests work before the first upgrade

Do this after [step 0](prepare-text.md) and before the first dependency or
runtime change. "All tests pass" proves something only when the tests run and
cover the code that the upgrade touches.
Write tests as the project's indexed standards for tests say (starters
`.zazzles/standards/writing-tests.md` and its file for the language).

## Check what is there

On the unchanged project, record:

- which test suites exist, the command that runs each, and how many tests ran;
- whether a wrong expected value makes the command fail
  ([check the test runner](strategy.md#check-the-test-runner-before-comparing-upgrades));
- whether the hosted checks start and run the same suites.

A command that succeeds with zero tests counts as no tests.

If a suite does not run on the unchanged project, find the first failing step
and repair the setup without changing application code. Record tests that
already fail. Do not delete or skip them.

Save the log of every test run on the old application, also of failed runs, with
the commit and each setting that differs from the project's own. Keep the logs
with your private run records, not in the project.

- If tests fail at the start, find the cause first. Compare with the new version
  only after one passing run with the same settings.
- A known failure may stay when you name it, explain it and show that it fails in
  the same way before and after.
- Run a changed test tool once on a clean setup, without anything already
  downloaded.

## Upgrade the test tool if needed

Upgrade the test tool first when it does not install or run on the runtime
version that the plan moves to.

- Change no application code in this step.
- Run the old and the new tool against the same unchanged application. Compare
  the number of tests and each result. Explain every test that was dropped,
  skipped or reworded. If the old tool cannot run anywhere, say so and rely on
  the next check.
- Break the application once on purpose, in a throwaway copy. The new suite
  must fail.
- If the new tool cannot run on the old runtime, upgrade the tool and the
  runtime in the same draft. That draft is then the tests draft, and
  [one rule](stack.md#what-a-draft-stands-on) places it and the removals of unused packages. Test the
  removals with the old tool on the old runtime. If no test runs there, the PR says so.

## Add the missing tests

Write and run them on the old version, before any upgrade. Cover only the code
that uses a package that will change, and only when a version is forced, or when you have to change
application code for an upgrade or a new runtime. For any other update or removal the tests that exist
are enough: run them before and after, and show both results.

New tests go into the draft of that change, as its first commit: write and run them there before you
change anything else. If only the trial shows that code must change, go back to the commit below, add the
tests and start again. They cover all four points. A project without any test gets the first two in every
case, in its tests draft:

- the application starts ([safely](behavior.md#run-the-application-safely)), and sign-in
  works if there is one;
- the main page or request of each such place gives its normal result;
- a request that must be refused is refused;
- missing, empty and wrong-typed input is handled.

Record what the application does today, not what it should do. Mark a test that
shows a flaw, and turn it around in the draft that fixes the flaw.

## Deliver the tests

- A few files in a project that had tests, and every later draft builds on the first one: a commit of their
  own at the start of that draft, before it removes or upgrades anything.
- Otherwise: a draft of their own. It has what makes the tests of the project work, and the first tests of
  a project that had none. It can
  be merged alone. [One rule](stack.md#what-a-draft-stands-on) says what stands on it.
  Compare Audit results with the original baseline as before.
- Every later draft must be able to run these tests, also in the hosted checks.
- Write in the PR how tests are written and run, so the team can put the answer in
  `.zazzles/standards/project-preferences.md`.
