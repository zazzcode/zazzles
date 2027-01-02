# How the remediation agent works

[Zazzles documentation](../README.md) · [Install and run it](../agent/README.md) · [Audit rules](../audit/rules.md)

The remediation agent is your own coding agent, working with the `remediate` skill that Zazzles
installs in your project. It fixes what Zazzles found, adds the tests that are missing and opens a
pull request. Another agent reviews it. Problems are fixed, and the new version is reviewed again. Once
the review passes, the pull request waits for your approval. You decide what is merged.

These pages explain its rules: what it does, why, what you see in a pull request and what you can
change. To install or run it, or to look up commands and file formats, open the
[Remediation framework](../agent/README.md) guides.

## Two kinds of findings

| The finding | Comes from | Open |
|---|---|---|
| A package with a known weakness, or a Node.js, Python or PHP version that gets no more security fixes | Dependency Audit | [Fix packages and runtimes](audit/README.md) |
| A weakness in the code that your team wrote | Code Scan | [Fix your own code](scan/README.md) |

The two are fixed in different ways, so each has its own rules. The [shared rules](shared/README.md)
apply to both.

Audit also draws its [remediation plan as a page](../audit/guides/remediation-plan.md) for you to read.
The agent saves that plan in your project, under `.zazzles/plans/audit/`, and works from it. So its pull requests are the ones on the page, and the page shows what became of each one.

## From start to end

For packages and runtimes, [From audit to fixed dependencies](../dependency-remediation-flow.md) shows these steps with the plan and its page.

1. The agent prepares the project's texts and reads your team's rules.
2. It makes your tests work and then fixes packages and runtimes, in the order of Audit's plan. This comes before your own code,
   because an upgrade can change the code that a finding is in.
3. It takes a new Code Scan of the upgraded application and repairs the application's own code.
4. It proves each change with tests and opens a pull request for it, first marked as a draft.
5. Another agent reviews it. Problems are fixed, and the new version is reviewed again
   ([how the review loop works](shared/pull-requests.md#have-every-change-reviewed)).
6. Once the review passes, the pull request waits for you. It says what is fixed, what is still open and why.
   You approve and merge it.

The last review can still find problems after four rounds, or no other agent may be available. The pull request
then says so.

You can also ask for only one kind of work. For your own code, say clearly that packages and runtimes are
not part of it. Without that, the agent does both.

## Words used here

| Word | Meaning |
|---|---|
| Advisory | A public notice that some versions of a package have a weakness |
| Draft | A pull request that is marked as not ready to merge |
| Decision model | An AI model that Code Scan can ask about code that its own rules cannot settle |
| Hosted checks | Tests and other checks that run automatically on a pull request, also called CI |
| Lockfile | The file that records the exact version of each installed package |
| Route | An address of your application that answers requests, such as `/orders/17` |
| Runtime | The program that runs your application: Node.js, Python or PHP |
| Major version | The first part of a version number. A new one can break existing code |
| Owner | The person in your team who decides about the pull requests |

## Phrases in a draft

| Phrase | Meaning |
|---|---|
| Cleared by version. Attack test: not done | The fixed version is in use, but [nobody tested the attack](audit/checking-an-upgrade.md#accept-proof-by-version-for-upgrades-only) |
| Required follow-up | A weakness is still there, and [your team has to change something](audit/checking-an-upgrade.md#report-what-an-upgrade-does-not-fix) |
| Integration only, do not merge | A draft that only joins the package drafts, so that the work on your own code can build on all of them |
| Code Scan: not run | There was no Code Scan report, so the weaknesses in your own code were not looked at |
| `needs_owner` | The agent needs [an answer from the owner](scan/checking-a-repair.md#end-with-one-of-three-results) |
| `no_change` | The agent claims that [the code was already safe](scan/checking-a-repair.md#end-with-one-of-three-results), and a test shows it |

## Rules at a glance

Each group follows the order in which things happen.

### Shared rules

| Rule | In short |
|---|---|
| [Prepare the project's texts](shared/before-a-change.md#prepare-the-projects-texts) | Text that calls a weakness intentional is removed before the first audit or scan. |
| [Follow the project's own rules](shared/before-a-change.md#follow-the-projects-own-rules) | Your team's rules decide how a fix is written. They cannot make a weakness acceptable. |
| [Write a design for a large change](shared/before-a-change.md#write-a-design-for-a-large-change) | A change to shared behavior gets a reviewed design before any code. |
| [Search for everything the change touches](shared/before-a-change.md#search-for-everything-the-change-touches) | Related packages, tests and documents change together with the code. |
| [Run the same test before and after](shared/proof.md#run-the-same-test-before-and-after) | The test must fail on the old code and pass on the new code. |
| [Show what stopped the attack](shared/proof.md#show-what-stopped-the-attack) | A status code such as 500 is not proof. |
| [Test every new limit](shared/proof.md#test-every-new-limit) | The application must survive input over a new limit. |
| [Stop when an attack cannot be tested](shared/proof.md#stop-when-an-attack-cannot-be-tested) | The agent does not look for a way around a refusal. |
| [Keep each pull request small](shared/pull-requests.md#keep-each-pull-request-small) | One topic for each draft. A draft builds on another one only when it needs it, or when the plan of the dependency repair puts it there. |
| [Offer two solutions only when both are good](shared/pull-requests.md#offer-two-solutions-only-when-both-are-good) | Each solution gets its own draft, with a comparison and a recommendation. |
| [Never weaken a check to get a green result](shared/pull-requests.md#never-weaken-a-check-to-get-a-green-result) | A failing check is explained and repaired, not skipped. |
| [Have every change reviewed](shared/pull-requests.md#have-every-change-reviewed) | Another agent reviews the final version of each draft. |
| [Call in a stronger model when the work is stuck](shared/pull-requests.md#call-in-a-stronger-model-when-the-work-is-stuck) | After two failed attempts, a stronger model may help, with the same limits. |
| [Keep secrets out](shared/pull-requests.md#keep-secrets-out) | Drafts hold no passwords, keys or real user data. |
| [Leave every decision to merge to you](shared/pull-requests.md#leave-every-decision-to-merge-to-you) | The agent opens drafts only. It never marks one ready, merges or closes it. |
| [Say what is fixed, what is not and why](shared/pull-requests.md#say-what-is-fixed-what-is-not-and-why) | Each draft starts with two tables. A problem stops only the work that depends on it. |
| [Check the whole run before the last message](shared/pull-requests.md#check-the-whole-run-before-the-last-message) | Reviews, the final audit, published branches and the final state are checked at the end. |

### Packages and runtimes

| Rule | In short |
|---|---|
| [Make the tests work first](audit/before-an-upgrade.md#make-the-tests-work-first) | Working tests come before the first upgrade. |
| [Upgrade an old runtime](audit/before-an-upgrade.md#upgrade-an-old-runtime) | A runtime near or past its end of support is upgraded after the updates that run on today's version, and before the packages that need it. |
| [Write down everything that a Python project installs](audit/before-an-upgrade.md#write-down-everything-that-a-python-project-installs) | Packages that no list names are written down, so that Audit can check them. |
| [Follow one plan](audit/choosing-an-upgrade.md#follow-one-plan) | Audit's plan guides the work, and each step is tried before it is accepted. |
| [Ask the publishers for their advisories](audit/choosing-an-upgrade.md#ask-the-publishers-for-their-advisories) | Every installed package is looked up at its publisher, because databases can be days behind. |
| [Look up a package that Audit cannot check](audit/choosing-an-upgrade.md#look-up-a-package-that-audit-cannot-check) | A package that was not checked is reported as such, never as clean. |
| [Fix a package from Git to one commit](audit/choosing-an-upgrade.md#fix-a-package-from-git-to-one-commit) | A branch or tag is replaced by the commit that you use now. |
| [Remove a package that nothing uses](audit/choosing-an-upgrade.md#remove-a-package-that-nothing-uses) | A package goes only after a search confirms that nothing uses it. |
| [Move packages together only when they block each other](audit/choosing-an-upgrade.md#move-packages-together-only-when-they-block-each-other) | Only packages that do not allow each other's new version move in one step. |
| [Look at the higher major version too](audit/choosing-an-upgrade.md#look-at-the-higher-major-version-too) | With similar work, the agent takes the higher version. |
| [Prove a forced version](audit/choosing-an-upgrade.md#prove-a-forced-version) | The parent is upgraded or removed first. A forced version is the exception and is named near the top. |
| [Wait a day before using a new release](audit/choosing-an-upgrade.md#wait-a-day-before-using-a-new-release) | A fix that is younger than 24 hours gets a draft of its own with a red warning. If it closes another CVE, you choose between two drafts. |
| [Replace a package that has no safe version](audit/choosing-an-upgrade.md#replace-a-package-that-has-no-safe-version) | Your own code first if the used part is small, then another package. Otherwise it is listed as not fixed. |
| [Compare the old and the new version](audit/checking-an-upgrade.md#compare-the-old-and-the-new-version) | Four steps find what an upgrade changed in your application. |
| [Check each command that it gives you](audit/checking-an-upgrade.md#check-each-command-that-it-gives-you) | A command gets a warning if it can change data, and "not tried" if it was not run. |
| [Start the application](audit/checking-an-upgrade.md#start-the-application) | After a framework upgrade, the agent starts the application as a developer does. |
| [Accept proof by version for upgrades only](audit/checking-an-upgrade.md#accept-proof-by-version-for-upgrades-only) | When an attack cannot be tested, the loaded version is checked instead. |
| [Run Audit again before calling it fixed](audit/checking-an-upgrade.md#run-audit-again-before-calling-it-fixed) | A missing advisory alone proves nothing. |
| [Report what an upgrade does not fix](audit/checking-an-upgrade.md#report-what-an-upgrade-does-not-fix) | An unsafe use stays open as a required follow-up, also when the new version only adds a warning. |

### Your own code

| Rule | In short |
|---|---|
| [Work in the order of the report](scan/choosing-findings.md#work-in-the-order-of-the-report) | The repair that helps the most routes comes first. |
| [Look into open questions](scan/choosing-findings.md#look-into-open-questions) | For some Review findings the agent decides whether a repair is needed. |
| [Take over follow-ups from upgrades](scan/choosing-findings.md#take-over-follow-ups-from-upgrades) | A required follow-up gets its own draft. |
| [Check that the weakness is real](scan/repairing-code.md#check-that-the-weakness-is-real) | The agent tries a harmless input on the old code first. |
| [Find every caller](scan/repairing-code.md#find-every-caller) | One repair can affect many routes. Each one is checked. |
| [Repair shared code once](scan/repairing-code.md#repair-shared-code-once) | Shared code is repaired in its own draft, before the code that calls it. |
| [Check what an ordinary request can reach](scan/repairing-code.md#check-what-an-ordinary-request-can-reach) | A repair is not finished while one user can read another user's data. |
| [Keep ordinary input working](scan/repairing-code.md#keep-ordinary-input-working) | A repair must not refuse input that your application uses. |
| [Stop after three failed attempts](scan/repairing-code.md#stop-after-three-failed-attempts) | The agent undoes its change and asks the owner. |
| [End with one of three results](scan/checking-a-repair.md#end-with-one-of-three-results) | Repaired, no change needed, or a question for the owner. |
| [Scan again](scan/checking-a-repair.md#scan-again) | The same place is scanned again after the repair. |
| [Call it fixed only after an independent check](scan/checking-a-repair.md#call-it-fixed-only-after-an-independent-check) | A finding that disappears is not closed by that alone. |

## What you can change

- **Team preferences.** `.zazzles/standards/project-preferences.md` in your project says how your team
  writes code, which dependencies it accepts and how much a pull request says about open weaknesses. An
  entry marked `Not decided` never stops the work. Planned: answers to the
  [decisions that need the owner](../agent/owner-decisions.md), such as a runtime raise.
- **Standards.** The other files in `.zazzles/standards/` hold rules for one topic, such as tests or
  database queries. You can edit them and add your own. A new file counts only when `index.yaml` in the
  same folder lists it.
- **Sensitive fields.** `.zazzles/policies/sensitive-data-fields.yaml` names the fields that must not
  appear in logs. You can add the names that your project uses. Code Scan reads the same list, so it no
  longer reports a name that you remove.
- **Your project's instructions.** The agent also follows your contribution guide and your agent
  instructions, also when they are stricter than these rules.

[How to customize the rules](../agent/installing.md#customize-remediation-policy) has the details. No
preference or standard can hide a finding or switch off the proof.

## When these rules do not apply in full

- **Packages.** The rules cover npm, pnpm 11 and 12, most Yarn 1 and Yarn 4 projects, Python and PHP. Package work
  for other Yarn projects, such as Yarn 2 and 3, and for any other package manager is on hold, and the
  agent reports that. Read the [coverage limits](../agent/how-it-works.md#coverage-limits).
- **Signed results.** Zazzles has steps in which each participant signs the result. They do not work
  with an ordinary Audit run yet, so the agent reports its result
  [as unsigned](../agent/running-a-remediation.md#signed-steps-and-a-real-capture). These steps are
  made for npm, pnpm 11 and Yarn, and do not cover Python and PHP.

The exact instructions that the agent reads are in the
[installed skill](../../agent/assets/remediate/SKILL.md).
