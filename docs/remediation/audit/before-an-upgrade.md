# Before an upgrade

[How the remediation agent works](../README.md) · [Packages and runtimes](README.md)

## Make the tests work first

**What the agent does.** It runs your tests on the unchanged application. It checks that they really run,
and that a wrong value makes them fail. It repairs the test setup before the first upgrade. If your test tool does
not run on the new runtime, the agent upgrades that tool first. New tests come where the risk is: for a version that the
agent forces, and where your code must change. For every other update, the tests that you have run before and after.
An application without any test gets a few basic ones first.

**Why.** "All tests pass" means nothing when no test runs. Without working tests, nobody can see what an
upgrade broke.

**Example.** An application has no tests. The agent adds a few on the old version: the application
starts, sign-in works, the main pages answer and a forbidden request is refused.

**In the pull request.** The first draft makes the tests work and has the basic ones. New tests for a forced version or
for changed code are the first commit of that draft. A test that already failed is named and explained. It is not deleted or skipped.

**Can you change it?** You decide how tests are written, with your preferences and your
[standard for writing tests](../../../agent/install/standards/writing-tests.md). You cannot switch off
the step.

[Instructions for the agent](../../../agent/assets/remediate/references/tests.md)

<a id="upgrade-an-old-runtime-first"></a>

## Upgrade an old runtime

**What the agent does.** It checks your Node.js, Python and PHP versions in every run, even when Audit
found no weak package. First come the updates that run on today's version. Then the agent upgrades a version that gets no
more security fixes, or soon gets none, and on top of it only the packages that need the new one. The agent uses the version that Audit
suggests. It runs Audit on the new runtime before it changes a package that depends on it, so the effect of
the runtime and the effect of the packages stay apart.

If your project cannot use that version, the agent looks at the supported versions above it, takes the smallest one
that fits, and says why.

In a Python project, it first installs your old packages on the new Python version. It moves only the packages
that fail there.

**Why.** A runtime without support gets no more security fixes. It also decides which package versions
can be installed.

**Example.** Your image uses a Node.js version that is out of support. The agent moves the image, the
hosted checks and the version files together. Then it chooses the packages that need the newer version.

**In the pull request.** You see the old and the new version, the dates when support ends and the tests on the
new version. If the agent took another version than Audit suggested, it gives the reason.

**Can you change it?** You cannot switch off the check. An old version with longer support from a vendor
counts as supported only with dated proof for exactly your version. If your hosting supports only some
versions, write that in your project's instructions. The agent then takes the smallest supported version above
it that fits and says why.

[How Audit judges runtimes](../../audit/reference/rules/lifecycle.md) ·
[Instructions for the agent](../../../agent/assets/remediate/references/runtimes.md)

## Write down everything that a Python project installs

**What the agent does.** Many Python projects list only the packages that they use directly. Audit then cannot
check what those packages bring in. The agent installs your list in a throwaway container without passwords or
keys, and saves every installed package with its exact version in a separate file.
In a project of any language that needs a lockfile and has none, it first creates one, in a draft of its own.

**Why.** A package that no list names can hold a weakness that no audit sees. It can also change with every
installation.

**Example.** Your list names only `requests`. The full list also names `urllib3` and `idna`, and Audit finds
weaknesses in both.

**In the pull request.** You see the new file, how it is made and how it is used. Your own list stays as it is.

**Can you change it?** If your project already has a lockfile tool, the agent uses that one instead.

[Instructions for the agent](../../../agent/assets/remediate/references/ecosystems/python.md#write-down-the-full-installed-list)
