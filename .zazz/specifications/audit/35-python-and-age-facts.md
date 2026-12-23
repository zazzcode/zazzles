# Dependency Audit 35: facts beside the plan

**Branch:** `audit-python-and-age-facts`, from `stage`; one draft pull request.
**Requested by:** the lead of the end-to-end runs, 2026-12-23, from the accepted recommendations of those runs.
**Evaluator change:** none. No recommendation, count or exit code changes because of a note.

## Problem

- Audit held back releases younger than a day, but its npm commands let npm take any release for the
  packages that a target newly needs. The report did not say when a held release can be installed.
- A Python upgrade was proposed without a word about native packages that have no wheel for that Python.
- Nothing said that the declared Node or Python is lower than what locked packages support.
- Runtime evidence said Python 3.13, but markers were read for the Python of the audit tool.
- `path-to-regexp` 1.2.1 was shown under an advisory record whose range ends at 0.1.13.

## Decisions

- **`--before`:** npm's `install`, `update` and `--package-lock-only` commands carry the saved assessment
  time minus the effective minimum, so a replay prints the same command. `npm uninstall` chooses nothing.
  Yarn commands carry no limit: Yarn 1 has no setting and the exact Yarn 4 version is not known.
- **Notes:** the end of the wait, the wheels and the floors are text of the run conditions in `digest.md` and
  `report.html`. They are not in `findings.json` or `remediation.json`, so older bundles still replay.
- **Wheels:** the candidate inputs hold the Python and ABI tags of each PyPI release (`wheels`, `wheels_read`),
  from the file list that Audit reads anyway. No new request. Only affected packages are read, and the note
  counts the others. The operating system is not checked.
- **Floors:** Node from the lockfile's `engines`; Python from the PyPI records of affected packages.
- **Markers:** `python_markers.measured` holds the measured release when the project has exactly one. `version`
  stays the audit tool's interpreter. A bundle without the field reads as before. A limit names the packages
  that pip-audit left out for its own Python.
- **Comparison:** one rule. An advisory of a Python package is cleared only when Audit can place every pin of the
  package on both sides and each marker gives the same result on the audit tool's Python and the measured one,
  before and after. A false "cleared" is worse than an "undecided". For a package that is gone, the pins that the
  changed state still lists decide, so that removing a pin settles it. An advisory is new only when the
  baseline's pins hold alike on both of its Pythons.
- **Reasons:** `pin_dropped_by_marker` (remove the pin), `audit_python_differs` (run pip-audit on the application's
  Python), `environment_changed` (`--parent`), `after_graph_incomplete` (a pin that cannot be placed).
- **Changes without a measured Python:** a pin that only its marker drops on another Python is undecided, not
  cleared, and its next step is to remove the pin. A replacement beside a pin that cannot be placed is undecided;
  the random test found that false clear.
- **Shown record:** `id` and `ids` stay. `url` and `title` come from the record that covers the installed
  version, and the display takes its name from `url`. No schema change. An older Yarn bundle with this case
  cannot be replayed by a newer build; the message says to make the audit again.

## Acceptance

| ID | Check | Test |
|---|---|---|
| AC1 | Every npm command that chooses versions carries the limit, `uninstall` and `pkg set` do not | `TestDigestCommands` |
| AC2 | Real npm 12 takes no release younger than the limit, also not for a new dependency, and keeps a locked one | `TestTemplatesIntegration`, run by hand |
| AC3 | `digest.md` and the report say when the wait ends, and a replay gives the same | `TestNPMReleaseAgeRawReplay` |
| AC4 | Tags of native, `abi3`, pure and free-threaded wheels are read correctly | `TestPythonWheels` |
| AC5 | A planned version without a wheel is named with the first later release that has one; `abi3`, source only and older bundles give no note | `TestPythonWheelNote`, `TestWheelNoteVersions` |
| AC6 | A locked package above the declared Node or Python is named | `TestAgentIntakeBundlesCurrent`, `TestPythonFloorNote` |
| AC7 | One measured Python binds the markers, two do not; packages left out are named; a replay gives the same | `TestMeasuredPythonMarkers`, `TestReported`, `TestLeftOutSeveralInputs` |
| AC8 | A plain pin that moves to a fixed version stays cleared; no other pair of Pythons, markers and pins gives a false clear; each reason names its way out | `TestCompareMeasuredPython`, `TestCompareMeasuredPythonBundles`, `TestComparePythonForms`, `TestCompareRandomPython` |
| AC9 | The covering record is shown and its details are looked up; the ID stays | `TestReadNPMCoveringRecord`, `TestShownAdvisoryRecord`, `TestShownRecordIsLookedUp`, `TestQueryShownID` |

Not in this contract: a target whose new dependencies can only be met by releases that are too young. It
needs an evaluator change.
