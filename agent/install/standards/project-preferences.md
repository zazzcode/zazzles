# Project preferences

Work with Zazzles in this project begins with
[step 0](../docs/remediation/references/prepare-text.md), before any audit,
scan or repair. No preference and no standard switches it off.

The team owns this file. It records how code is written in this project,
so that people and coding agents make the same choices. Replace
`Not decided` with the team's answer and commit the change. Keep each
answer short and point to the code or document that shows it. Agents
read this file before every repair, whether or not the index lists it. To
stop using an entry, set it back to `Not decided`. The [README](README.md)
explains how the files in this folder work.

## How to read an entry

- `Not decided` means unknown. It does not mean that any choice is fine.
  Look in the project for the answer: its code, tests, configuration and
  documents. Follow what the project shows and cite where you found it.
  When the project shows nothing, record the question, take the narrowest
  choice that keeps existing callers working, say so in the pull request
  and propose an answer. For records, follow the
  [remediation guide](../docs/remediation/references/sources.md#check-what-a-plain-value-reaches)
  instead. Some entries name their own rule for an open answer. An entry left `Not decided` never stops the work.
- Agents never fill in an answer here. An agent may propose one in the
  pull request for the team to accept or change.
- A preference cannot permit closing, hiding or skipping a finding. It
  cannot lower a repair rule or switch off verification. If an answer here
  would do that, record the conflict and follow the remediation guide.
- This file is tracked with the application. Put no secrets, keys,
  private host names or details of open weaknesses here.

## Records and access

### Who may read and change which records?

Say which records each kind of caller may read and change: by owner,
tenant or role, and which data is public. Name where the check is made.
An answer counts only as committed before the repair starts. An answer that
allows more than the code shows is reported as a contradiction, and an
answer alone never proves that a caller cannot reach a record.

Not decided

## Data and dependencies

### Which data access layer does new code use?

Name the layer, driver or query builder to use, and any to avoid.

Not decided

### Which libraries should code use or avoid?

List preferred libraries for common needs and libraries not to add.

Not decided

### May a change add a new dependency, and who approves it?

Say whether new dependencies are allowed and who agrees to one. Without an
answer, agents add none and list the work as not fixed in the pull request.
There are three exceptions: a test tool, a replacement for a package that
has no safe version or is no longer maintained, and a new direct package
that a security upgrade needs. The pull request names it and says why.

Not decided

### May a change replace a package that is unsafe or abandoned?

This is about a package that has no safe version or is no longer maintained.
Say whether agents may replace it with your own code, with another package,
or not at all, and any stricter limit. Without an answer, they may write one
file of simple functions under 500 lines, or use another package when the
change is small and users notice no difference. Each replacement is a
separate draft. Whatever you answer here, agents never write their own code
for encryption, sign-in, sessions, cleaning HTML or parsing untrusted data.

Not decided

### How old must a release be before a change uses it?

Give a period of 24 hours or more. Without an answer, it is 24 hours, or a
longer limit in your package manager's settings. A younger release that is the only fix gets a separate draft with a warning.

Not decided

## Input and errors

### How is incoming data validated?

Name the validation library or pattern and where the check runs.

Not decided

### What does an error response look like?

Give the status codes, body shape and message rules for rejected input.

Not decided

## Tests and style

### How are tests written and run?

Name the test framework, where tests live, how fixtures are made and the
command that runs them.

Not decided

### Which code style applies?

Name the formatter, linter and conventions that changed code follows.

Not decided

### Which places must changes not edit?

List generated, copied or separately owned code not to edit, and why.
A finding there is held as `needs_owner`, never closed or skipped, and
the place is not edited.

Not decided

## Pull requests

### How much does a pull request say about open weaknesses?

This is about weaknesses in the application's own code that are not fixed
yet. A team with a public application can choose number and kind only. The
details then stay in the private run records, and the pull request says so.
Without an answer, it shows everything. Secrets, private data and working
attacks stay out in both cases.

Not decided

## Compatibility

### What must stay the same for existing callers?

Name the interfaces, response fields, stored formats and behavior that
existing callers rely on.

Not decided
