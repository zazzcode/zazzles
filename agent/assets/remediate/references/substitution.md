# Replace or remove a library

Use this path when functionality moves to a different provider or disappears.
For a release of the same package, use the [upgrade strategy](strategy.md).
A package that [nothing uses](dependencies.md#find-out-whether-anything-uses-a-package)
is removed without this path.
Keep the [dependency loop](dependencies.md) active for runtime prerequisites,
permissions, original associations and final verification.

## Compare options on the same base

Check the actual blocker and Audit publication facts. A year without publication
warrants considering replacement. Unknown history stays unknown. The installed
version's age alone says nothing about maintenance.

Trace each direct and transitive copy to its owner, import sites, generated
artifacts and runtime consumers. For a transitive copy, use this card only when its
[parent cannot be upgraded or removed](dependencies.md#prove-an-override). The package
to replace is then the parent: own code in the application does not change what the
parent loads.

## Choose the replacement

Do this when no safe version exists, or when the package is no longer maintained.
Make the [tests work](tests.md) first. Finish a runtime upgrade first only when the replacement needs the
new version. Then:

1. **List what the application really uses:** functions, options, defaults, and
   protection that the package gave without being asked, such as escaping. If it uses
   nothing, [remove the package](dependencies.md#find-out-whether-anything-uses-a-package).
2. **First choice: replace the used part in the application.**
   - Look first at what the language or platform offers in the version that the
     application now runs on. Read its documentation and test it there. Examples:
     `fetch`, `structuredClone`, `crypto.randomUUID` and `Object.groupBy` in Node.js,
     `zoneinfo` and `tomllib` in Python.
   - Otherwise write a small module: one file with some straightforward functions,
     under 500 lines.
3. **Second choice: another maintained package,** only when the change is small and
   users notice no difference. Compare at least two if they exist: known weaknesses,
   including those that the [publisher lists](publisher-advisories.md), support, license
   and new dependencies.
4. **Weigh the two.** A small module of its own can be less work to maintain than one
   more package. Give your reason in the PR.
5. **Compare old and new on the same input:** the application's own, and missing, empty,
   wrong-typed, very large and hostile input. Explain every difference. A platform
   function can behave differently: `structuredClone` throws on functions.

Never write own code for encryption, sign-in, sessions, cleaning HTML or parsing
untrusted data. Never copy the package's source: that hides the finding and keeps the
flaw.

Every replacement gets a draft of its own, with the comparison in its text, and the same
review as any other draft. When own code and another package are both good, you may open
one draft for each, as [mutually exclusive options](stack.md#compare-mutually-exclusive-options):
call them "Option A" and "Option B", and say "merge only one".

**When not to start.** Do not do the work when neither choice fits: own code is not
allowed or needs more than one such file, and no other package is suitable or it means a
large change or a difference that users notice. The same holds when users would lose a
function. List the finding under
["Not fixed, and why"](behavior.md#start-with-the-overview) and add a
[required follow-up](behavior.md#required-follow-up): what you tried, why it did not
work, and what the replacement would need.

## Plan the move

Record compatibility, maintenance responsibility, new dependencies and rollback.
For a dependency plan use the applicable route from the
[signed inputs](records.md) and pin the independently reviewed
[migration design](migration.md) before changing callers.

## Move and verify callers

Map each old API to its replacement or reviewed retirement. Include defaults,
errors, side effects, resource cleanup and public behavior. Run the
[behavior checks](behavior.md) before moving the first group. Keep a working
baseline for each group. Exercise each replacement through its real callers.

Remove obsolete imports, configuration and lock entries when the last consumer
moves. Verify clean installs and the resolved graph in both scopes. Account for
every original copy, remaining transitive paths and newly introduced findings.
A missing package name alone cannot prove that the replacement works. Return
to the dependency loop for comparison against the original and immediate parent.
Keep any separate Code Scan obligations open for their own verification.
