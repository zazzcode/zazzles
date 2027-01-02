# Choosing an upgrade

[How the remediation agent works](../README.md) · [Packages and runtimes](README.md)

Audit suggests versions. [How targets are chosen](../../audit/rules.md#how-targets-are-chosen-on-real-graphs)
explains its rules. The rules here say what the agent does with these suggestions.

## Follow one plan

**What the agent does.** It uses one plan for the whole run, made from the first audit. It starts with
updates that need no change in your code. It tries each step in a separate copy and compares it with the
fix that your package manager offers, where there is one. A later audit checks what was fixed. It does not
replace the plan without a reason. The updates that need a new runtime come after it in the plan, and an
audit on that runtime checks them.

**Why.** Each new audit can suggest something different. Without one plan, later drafts could undo
earlier ones.

**Example.** The first audit suggests version 4.2 of a package. After another upgrade, Audit suggests
4.3 for the same package. The agent keeps 4.2 if it works and leaves nothing open.

**In the pull request.** You see which suggestions the agent used, rejected or left for later, with the
reasons.

**Can you change it?** Yes, in part. Your preferences can name libraries to use or avoid, and say who
approves a new one. There is no setting to skip the trials.

[Instructions for the agent](../../../agent/assets/remediate/references/dependencies.md#keep-one-plan-for-the-stack)

## Ask the publishers for their advisories

**What the agent does.** Every installed package is looked up in the package's own source repository, also
the packages that the agent does not change. Audit does this when your version of it can, and the agent looks up
what Audit left open. It does this at the start, for each version that it wants to
take and on the final version. It never sends the name of a private package to a public service.

**Why.** A project often publishes an advisory in its own repository days before the public databases
have it. Until then an audit can report zero for a weak package, or suggest a weak version.

**Example.** Audit suggests version 2.8.0 of a package. Its publisher has already listed a weakness that
2.8.1 fixes. The agent takes 2.8.1.

**In the pull request.** You see which sources show no advisory, on which date, and which packages could not
be checked. The text never says only "all advisories cleared".

**Can you change it?** No. Your registry settings decide which packages count as private. If all packages come
through a private registry, none of them is looked up, and the draft says so.

[Instructions for the agent](../../../agent/assets/remediate/references/publisher-advisories.md)

## Look up a package that Audit cannot check

**What the agent does.** Audit can list a package that it does not check, for example one that comes straight
from a Git repository. The agent finds the exact commit that you use and reads which packages it needs,
without running its code. Then it searches the repository's advisories and the public OSV database.

**Why.** Without this, a package that nobody checked looks like a clean one.

**Example.** A Python project installs a library from a Git address. The agent names the commit, the
two sources that it searched and the date.

**In the pull request.** The package stands under "Not fixed, and why" as "not audited by Audit", with what was
found. If nothing was found, the text says "no advisory found in these sources". The project is never called
clean. Fixes of the packages that Audit did check still count.

**Can you change it?** No. You can replace the package with a published release, which Audit can check.

[Instructions for the agent](../../../agent/assets/remediate/references/dependencies.md#look-up-a-package-that-audit-does-not-check)

## Fix a package from Git to one commit

**What the agent does.** When a package follows a branch or a tag of a Git repository, the agent replaces the
branch or tag with the exact commit that your application uses now. In a PHP project it does this only for a
branch: a version stays, because the lockfile already holds its commit.

**Why.** A branch can change at any time. Then the next installation brings code that nobody tested.

**Example.** `my-library@main` becomes `my-library@` and the full commit. The installed code stays the same.

**In the pull request.** The text says that changes from that branch, also security fixes, no longer arrive by
themselves. If the commit could not be found, nothing is changed and the text says that.

**Can you change it?** The agent does this without asking, unless your project's instructions require
approval. You can later move to a newer commit, or better, to a published release.

[Instructions for the agent](../../../agent/assets/remediate/references/dependencies.md#pin-a-package-from-git-to-a-commit)

## Remove a package that nothing uses

**What the agent does.** Before it upgrades, replaces or forces a package, the agent finds out whether
anything uses it. A report from Audit that it found no use is only a hint. The agent searches your code,
scripts, configuration and hosted checks, and checks what other packages need. If nothing uses the package, it
removes it and the packages that only it needs. If something does, or if the removal breaks the installation or the tests, it takes the
other action that Audit's plan names, such as an upgrade.

**Why.** A package that is gone needs no more upgrades. A package that is used only by a script is
easy to miss.

**Example.** No code imports a formatting tool, but a script calls it. The agent finds the call and
upgrades the package instead.

**In the pull request.** Removals have a draft of their own, before the upgrades. It lists each removed
package with the reason. The tests pass before and after.

**Can you change it?** Yes. The agent does this without asking, unless your project's instructions
require approval.

[How Audit finds uses](../../audit/reference/rules/maintenance.md#usage-evidence) ·
[Instructions for the agent](../../../agent/assets/remediate/references/dependencies.md#find-out-whether-anything-uses-a-package)

## Move packages together only when they block each other

**What the agent does.** Some packages cannot be upgraded alone, because another installed package does not
allow the new version. The agent then moves exactly these packages together. It never upgrades everything at
once.

**Why.** A plan that names one package can fail to install. A large upgrade hides which package caused a
problem.

**Example.** A new Flask needs a newer blinker, and your list holds blinker on an old version. The agent moves
both, although blinker has no weakness.

**In the pull request.** You see each package that moved, and what it was blocking.

**Can you change it?** You can hold a package on its version in your project's instructions. A fix that needs it
to move is then listed as not fixed.

[Instructions for the agent](../../../agent/assets/remediate/references/recommendations.md)

## Look at the higher major version too

**What the agent does.** This applies when an upgrade crosses a major version, or when the suggested
version loses security support within twelve months. The agent then looks at the newest supported version
as well. It compares support, remaining findings and the work in your code. It tries the higher version
in a separate copy.

| What it finds | What it takes |
|---|---|
| Similar work for both | The higher version |
| More work for the higher one, and the lower one still gets security fixes | The lower version. The end date and the remaining work become a follow-up |
| More work for the higher one, and nobody knows how long the lower one is supported | The lower version. The report says that its support is unknown |
| The lower one gets no more security fixes | Not the lower version. You get the size of the move to the higher one |

**Why.** The smallest fix can lead to the next upgrade a few months later.

**Example.** Your framework is on version 3. Version 4 fixes the weakness, and version 5 is the newest.
The build and the tests pass on both with similar changes, so the agent takes version 5.

**In the pull request.** You see the end of support for a lower version, or that it is unknown, and the work
that a later move needs.

**Can you change it?** There is no setting. The draft gives you the comparison, and you can ask for the
other version.

[Instructions for the agent](../../../agent/assets/remediate/references/strategy.md#choose-the-major-version-before-you-build-the-stack)

## Prove a forced version

**What the agent does.** Sometimes a weak package comes in through another package, its parent. The agent
always upgrades the parent when a release of it brings in a safe version. If nothing uses the parent, it removes
it. Only when neither works, it forces a safe version with a setting of the package manager, which is called an
override. It checks that your application really loads the forced version, and that the
weak version is gone and that no other version moved without a reason. It then runs the code of the parent
that uses the forced package.

**Why.** The parent was made for another version. The installation can succeed and the parent can still
fail.

**Example.** A PDF package needs an old image package. The agent forces the safe image package and creates
a PDF with an image in it.

**In the pull request.** A section "Forced versions" near the top names each one: the parent, why upgrading or
removing it did not work, the test, and what lets the forced version go away. If your application never reaches that code,
the text says so. If the agent cannot test the version at all, it holds the change and reports it as not
proven.

**Can you change it?** Yes. The agent forces a version without asking, unless your project's instructions
require approval. The proof stays.

[How Audit suggests overrides](../../audit/reference/rules/candidates.md#overrides) ·
[Instructions for the agent](../../../agent/assets/remediate/references/dependencies.md#prove-an-override)

## Wait a day before using a new release

**What the agent does.** It takes no release that is younger than 24 hours, or than the longer limit that your
project sets. This is the cooldown period. It applies to every package that an upgrade brings in. If the only fix
is younger, the agent checks it and puts it into a draft of its own. What you get depends on the releases:

| Situation | What you get |
|---|---|
| You ask for the younger release, for any reason | One draft with the mark 🚨 and your reason |
| Only a release younger than the limit fixes the weakness | One draft with the mark 🚨 |
| An older release fixes it, and the younger one also closes another CVE | Two drafts: "✅ OPTION A" with the older release, the default, and "🚨 OPTION B" with the younger one |
| An older release fixes it, and the younger one closes no other CVE | The usual draft with the older release. One line names the younger one |

The other CVE is often new and published together with the younger release. It can also be an older one that no
release fixed before. In both cases Option A leaves it open and says so.

**Why.** A harmful release is often found within hours. A fix for a weakness that attackers already use can still
be worth the risk, but whoever merges decides that.

**Example.** A fix came out three hours ago, and no older release has it. The other upgrades go on without it.
Its own draft tells you when the 24 hours end.

**In the pull request.** The title of that draft begins with "🚨 UNDER 24 HOURS OLD" and names the CVE. A red box at
the top links the advisory. It says when the period ends and why the fix should not wait, for example because
attackers already use the weakness. The conditions for a merge are the same for a person and for an agent: wait until
the period ends and test again, or accept the risk and write down why. The box warns; it does not block a merge.

The title of Option B names the CVE that only the younger release closes. Both options say "merge only one": merge
one and close the other. No other work builds on either of them, so work that needs this package waits for your choice.

The other drafts list the finding as not fixed, with a link to the draft or drafts that fix it. If the young
release looks suspicious, it gets no draft, and the other drafts say what the agent saw. If an older release also
fixes the weakness, you then get only the draft with the older one.

**Can you change it?** Yes. Set a longer limit in your preferences or your package manager. You can merge the draft earlier if you
accept the risk, or ask the agent for a younger release.

[How Audit applies the limit](../../audit/reference/rules/candidates.md#release-age) ·
[Instructions for the agent](../../../agent/assets/remediate/references/cooldown.md)

## Replace a package that has no safe version

**What the agent does.** Sometimes no release fixes the weakness, or nobody maintains the package any more. If the
package comes in through another one, the agent first tries to upgrade or remove that parent. If that fails,
the parent is the package to replace. Then it goes in this order:

1. It lists what your application really uses from the package.
2. It replaces that part with what your language or platform offers, or with a small module of its own: one file,
   under 500 lines.
3. If that does not fit, it uses another maintained package, but only when the change is small and your users notice
   no difference.
4. If neither fits, it does not start the work.

It runs the old and the new code on the same input and explains every difference. It writes no code of its own for
encryption, sign-in, sessions, cleaning HTML or reading untrusted data.

**Why.** Many applications use only a few functions of a large library. Newer versions of Node.js, Python and PHP
often have them built in. Waiting for a release that may never come leaves the weakness open.

**Example.** A package that only creates random IDs is abandoned. Your runtime can create them itself, so the agent
changes the places that use the package and removes it.

**In the pull request.** Each replacement has a draft of its own, with the comparison. When own code and another
package are both good, you get two drafts, "Option A" and "Option B": merge only one. If the work was not started, the
finding stands under "Not fixed, and why" with what a replacement would need.

**Can you change it?** Yes. Your preferences can forbid such a replacement or set stricter limits, and name
libraries to use or avoid.

[Instructions for the agent](../../../agent/assets/remediate/references/substitution.md#choose-the-replacement)
