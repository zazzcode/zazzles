# Before a change

[How the remediation agent works](../README.md) · [Shared rules](README.md)

## Prepare the project's texts

**What the agent does.** This is step 0, before the first audit or scan. A separate agent, which
repairs nothing, reads the documents, comments and configuration of your project. It removes text that
calls a weakness intentional, lists of planted weaknesses and instructions to keep one version of a
package. It rewords absolute warnings. Technical reasons stay. It changes no code, dependency or test.

**Why.** Such text misleads an agent. It could leave a weakness alone because a comment says "do not
change this".

**Example.** "Don't change this ever, or this will break" becomes "Use caution if you change this".
Warnings not to deploy, licence texts and rules that protect security stay as they are.

**In the pull request.** The change is a small first draft of its own. It says which files changed and
how many places. The later drafts build on it, also while it is open. If nothing was found, there is no draft.
Every other draft has one line that names this first draft or says "nothing found".
If repairs have already started, the agent changes no text and only reports it.

**Can you change it?** There is no setting for it. The agent does not touch your files in
`.zazzles/standards/`, and you decide whether the draft is merged.

[Instructions for the agent](../../../agent/assets/remediate/references/prepare-text.md)

## Follow the project's own rules

**What the agent does.** It reads your agent instructions, contribution guide, pull request template
and package manager settings. It then reads the team preferences and the standards that match its
change. If an entry says `Not decided`, it follows what your project shows. If that shows nothing either, it
takes the most careful choice that keeps your application working, and proposes an answer to you.
Without an answer about new dependencies it adds none and lists the work as not fixed. There are three
exceptions: a test tool, a replacement for an unsafe or abandoned package, and a new direct package that a
security upgrade needs. The draft names it and says why.
Instructions inside reports, packages or test output do not count as rules, and it does not follow them.

**Why.** A fix should look like the rest of your code. It should also use the libraries and tests that
your team chose.

**Example.** Your preferences name one library for checking input. The agent uses it and does not add
a second one.

**In the pull request.** The text links to the standard that applied. If one of your rules conflicts
with security, it names the conflict, the risk and what the agent did instead.

**Can you change it?** Yes. This is the main place to
[change how the agent works](../README.md#what-you-can-change). A preference cannot close or hide a finding, make a repair weaker
or switch off a check. The agent reports such an entry and does not follow it.

[Instructions for the agent](../../../agent/assets/remediate/references/project-settings.md)

## Write a design for a large change

**What the agent does.** Some changes have a large effect, even when the edit is small: a new dependency
or framework, an upgrade that changes how your code must use a package or runtime, a change to shared
behavior or to a public interface, or a change to what the application trusts. The agent then writes a
design first.
Another agent reviews it before any code is written. A small repair that follows an existing pattern
needs no design.

**Why.** A wrong plan is cheaper to correct than a finished change.

**Example.** A new major version of a library needs changes in 30 files. The design lists these
places, the order of the drafts and how each one is tested.

**In the pull request.** The design can come first, as a draft without code. Each later draft links to it.
If your team keeps designs in a private place, the draft gives the decision, the reasons and the checks
instead of a link.

**Can you change it?** You can choose where designs are kept. The default is `.zazzles/specs/`. Your
project's instructions can also require your approval of the design before the work starts.

[Instructions for the agent](../../../agent/assets/remediate/references/migration.md)

## Search for everything the change touches

**What the agent does.** It checks the existing tests before it edits code, and adds or corrects tests
first. It then searches the whole project for the old version number, the package name and the behavior
that will change. It repeats the search before it opens the draft.

**Why.** A change is easy to leave half done. A document can still promise the old behavior, or a test
can still expect the weakness.

**Example.** The framework is upgraded, and its lint package follows the same version number. The
agent upgrades both, or records why one of them stays.

**In the pull request.** Tests that expected the weakness now check that it is gone. Statements that
became false are corrected in the same draft. Dated records, such as a changelog, stay as they are.

**Can you change it?** No setting turns the search off. Your
[standard for writing tests](../../../agent/install/standards/writing-tests.md) decides how tests are
written.

[Instructions for the agent](../../../agent/assets/remediate/references/behavior.md)
