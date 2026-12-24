# Checking an upgrade

[How the remediation agent works](../README.md) · [Packages and runtimes](README.md)

The [shared rules on proof](../shared/proof.md) apply first. The rules here are for upgrades only.

## Compare the old and the new version

**What the agent does.** When an upgrade crosses a major version, it takes four steps:

1. Read the publisher's upgrade guide and the changes up to the new version. If a later small release
   repairs a fault or a weakness of the new version, take that release.
2. List what was removed, got a new default or became stricter, and what that affects in your application.
3. Send the same requests to the old and the new application: normal and wrong input, data that was
   already stored, and a page opened by a second user.
4. Report every difference.

For a smaller upgrade it takes only step 1, unless the notes mention changed behavior. For a runtime, a
new release line such as PHP 8.2 to 8.4 counts as a major version.

**Why.** Tests can pass although an upgrade changed your application, for example through a new default
that no code mentions.

**Example.** A new framework version keeps pages in a cache by default. The first user sees the right
page, and the second user sees the page of the first one.

**In the pull request.** You find "the differences we found". The text never says "the only difference",
because nobody can be sure of that.

**Can you change it?** No setting turns this off. In your preferences you can name what must stay the
same for existing users.

[Instructions for the agent](../../../agent/assets/remediate/references/behavior.md#compare-the-old-and-the-new-version)

## Check each command that it gives you

**What the agent does.** It checks every command, update step and undo step that it gives you. It does
the same for each command in your README, Dockerfile, scripts or CI that uses an upgraded package:

1. It leaves out a command that you do not need. Otherwise it chooses the one that changes the least.
2. It reads in full what the new version changed about the command.
3. If the command can delete or change data, it warns you first and gives a backup step and a preview step.
4. It writes "not tried" if it did not run the command.

The reviewer of the draft checks the same four points.

**Why.** A command that was right for the old version can do more with the new one. Your team may run it
on real data.

**Example.** Your project updates its database schema with one command. With the new version, the command
also deletes tables that the application does not know.

**In the pull request.** A warning stands before a command that can delete or change data. A command that
was not run is marked "not tried". For a command that your project already has, both stand in the overview
at the top. The agent changes such a command only when the upgrade needs it.

**Can you change it?** No. The agent does not have to run these commands, and it sets up no extra
environment for them.

[Instructions for the agent](../../../agent/assets/remediate/references/behavior.md#commands-that-you-give-the-team)

## Start the application

**What the agent does.** This applies when an upgrade touches the framework, or a tool that builds or
starts the application. The agent starts the application as a developer does, opens one page and stops it.
The application is reachable only from the same computer, with invented secrets.
It checks whether a project file changed, and compares the messages before and after. It does not follow
instructions that a package writes for agents.

**Why.** Some tools rewrite project files at the first start or print warnings that no test sees.

**Example.** A new build tool changes a configuration file when it starts. The agent switches that off,
or keeps the change and gives the reason.

**In the pull request.** Each new warning is named. The agent also tells you about instructions that a package
wrote for agents.

**Can you change it?** No.

[Instructions for the agent](../../../agent/assets/remediate/references/behavior.md)

## Accept proof by version for upgrades only

**What the agent does.** Sometimes [an attack cannot be tested](../shared/proof.md#stop-when-an-attack-cannot-be-tested).
For a package upgrade, the agent then shows four things:

- The fixed version is in the lockfile and installed.
- The running application, or the tool that uses the package, loads that version.
- No other copy with the weakness is installed.
- Normal use of the feature still works.

For a removed or replaced package, it shows that no copy with the weakness is left and that the feature still
works. For a new runtime, it shows that the application really runs on it.

**Why.** The publisher fixed the code of the package. If the fixed version really runs, that is good
evidence, but it is not a test of the attack.

**Example.** The agent may not build the attack for a parser. It shows that the application loads the
fixed parser and still reads an ordinary file.

**In the pull request.** The text says "Cleared by version. Attack test: not done" and gives the reason.

**Can you change it?** No. This proof does not count for your own code or for an unsafe setting.

[Instructions for the agent](../../../agent/assets/remediate/references/behavior.md)

## Run Audit again before calling it fixed

**What the agent does.** It runs Audit again on the exact new version of your project, for production
packages and for all packages. It compares every affected copy and advisory with the first audit. It also
checks the versions in the lockfile and looks for new findings. An advisory counts as fixed only when the new
audit completed every check, no longer lists it, and the new version is outside the affected range.
When Audit cannot check certain packages, a fix of a package that it did check still counts. If the search for
advisories itself failed, nothing counts.

Your main branch can get new commits during the run. If they change no list of packages, no lockfile and no
runtime version, the first audit still counts, and the agent records both commits. Otherwise it runs Audit on
the new state of your project.

**Why.** An advisory can be missing from a report because a project was not checked. That does not prove
that the weakness is gone.

**Example.** Two copies of a package are installed, and the upgrade replaced one. The advisory stays open
until the other copy is replaced too.

**In the pull request.** You see the results for both groups of packages, new findings and what is still open.
A runtime without support stays open, even when all package findings are gone.

**Can you change it?** No.

[How grouping and comparing works](../../agent/how-it-works.md#compare-and-reconcile) ·
[Instructions for the agent](../../../agent/assets/remediate/references/dependencies.md)

## Report what an upgrade does not fix

**What the agent does.** It reads what each critical or high advisory is about. Sometimes the weakness is
in how your application uses the package. An upgrade does not change that. The agent checks your setting.
If it is still unsafe, the advisory does not count as fixed. The draft gets a "Required follow-up".
The same holds when the new version only adds a warning or documentation, and your application still does
the unsafe thing. The reviewer of the draft checks this too.

**Why.** Audit compares versions. It cannot see an unsafe setting, so its result can look clean too early.

**Example.** An advisory warns about short signing keys. The package is upgraded, but your application
still uses a key of eight characters. In another case, the new release only adds a warning to the
documentation of a function, and your application still passes user input to it.

**In the pull request.** The text says "Required follow-up, not fixed here" and names the advisory and the
reason. It describes the problem, the risk, the change in the code, what needs access to servers
or secrets, and how to see that it is done.

**Can you change it?** No. If the run also repairs your code, the agent
[proposes the change in the code](../scan/choosing-findings.md#take-over-follow-ups-from-upgrades).
It never creates, asks for or shows a production key. That part is always yours.

[Instructions for the agent](../../../agent/assets/remediate/references/behavior.md#required-follow-up)
