# Project standards

The files in this folder tell people and coding agents how this project
wants security repairs and the code around them written. The team owns
them. Edit them like any other project file and commit them with the
application.

Work with Zazzles in this project begins with
[step 0](../docs/remediation/references/prepare-text.md), before any audit,
scan or repair. No preference and no standard switches it off.

## What is here

- **Team preferences.** [project-preferences.md](project-preferences.md)
  records how code is written here: who may read and change which records,
  the data layer, dependencies, validation and errors, tests, style, pull
  requests and compatibility. Agents read it before every repair.
- **A rule for one topic.** Each other Markdown file says how this project
  handles one kind of repair, as the table below shows. Replace their general
  advice with the project's own choices.
- **Routing.** [index.yaml](index.yaml) says which file applies to which
  paths and tasks. An agent reads the files whose paths or tasks match its
  change. A file the index does not list is not used, except
  `project-preferences.md`, which agents always read.

| Topic | File |
|---|---|
| Team preferences | [project-preferences.md](project-preferences.md) |
| Incoming data | [input-validation.md](input-validation.md) |
| SQL queries | [query-binding.md](query-binding.md) |
| Document database queries | [document-queries.md](document-queries.md) |
| Text on a page | [text-output.md](text-output.md) |
| Logs | [sensitive-data-logging.md](sensitive-data-logging.md) |
| Coding guidelines | One file for each language: [Python](coding-guidelines-python.md) |
| Tests | [writing-tests.md](writing-tests.md), with one more file each for [JavaScript and TypeScript](writing-tests-javascript.md), [Python](writing-tests-python.md) and [PHP](writing-tests-php.md) |

## Let every coding agent read them

Coding agents read `AGENTS.md` or `CLAUDE.md` in the root of the project. The
installer adds a short section to them, with the heading
"Zazzles: security work and standards". It sends every agent to this folder before a change to
code, and to the remediation guide before an audit, a scan or a repair. All
other text in these files is yours and stays as it is. If you edit the section,
the installer keeps your text. To do without it, leave only its first and last
line.

## Add a standard

1. Write a Markdown file in this folder about one topic. State the rule,
   where it applies, and show one example from this project.
2. Add an entry under `standards` in `index.yaml` with `file`, `purpose`
   and `applies_to`. Under `applies_to`, list `paths` (folders or files
   from the repository root) and `activities` (tasks in plain words). Use
   `[]` for a list you do not need.
3. Commit both files together.

```yaml
  - file: request-handlers.md
    applies_to:
      paths: [src/handlers/]
      activities: [Changing how requests are parsed]
    purpose: Parse and check requests in handlers before calling services.
```

## How these files relate to the installed guides

Zazzles installs its own guides under `.zazzles/docs/remediation/`,
starting with the [remediation guide](../docs/remediation/SKILL.md). Zazzles
manages those guides and replaces them on upgrade, so do not edit them.

- The guide decides whether the weakness is gone and what proof the repair
  needs.
- The standard decides how this project does the repair: its libraries,
  patterns, tests and style.
- A standard or preference that would leave the weakness open, skip a
  finding or switch off a check the guide requires is recorded, not
  followed. The agent names the conflict in the pull request, so that the team
  can fix the file.

The [project settings guide](../docs/remediation/references/project-settings.md)
explains the routing and logging settings in more detail. These links stop
working if Zazzles is removed; the files here stay.

## Upgrades

An upgrade adds starter files that are missing. It updates a file only when it
still has an earlier starter text, and never changes a file that you edited:
copy what you want, such as a new entry in the preferences, from the new
starter. Without the entry, agents follow the rule for an open answer. When it
adds a starter beside an index that you edited, it lists the new file and asks
you to review the routes. Add the route yourself. Verify, rollback and remove leave this folder as it
is. To retire a topic starter, remove its entry from the index. To stop
using a preference, set it back to `Not decided`.

## Keep secrets out

These files are tracked with the application. Put no secrets, passwords,
keys, private host names or details of weaknesses that are still open in
them.
