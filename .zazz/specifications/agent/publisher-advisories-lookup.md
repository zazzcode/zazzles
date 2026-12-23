# Look up the publishers' own advisories

## 1. Capability

In the remediation runs of 2026-12-22, five of six applications had an installed package with an advisory that its
publisher had listed and Audit's sources had not. In two of them, Audit's own target was affected. The Audit part is
[issue 523](https://github.com/zazzcode/zazzles/issues/523). Until it exists, the remediating agent makes this check. The
owner accepted this on 2026-12-23. This deliverable adds a card to the installed `remediate` skill, the places that lead to
it and one paragraph in the user guide.

## 2. Required reading

- [Find what an upgrade changed in the application](check-upgrade-changes.md).

## 3. Rules

- Every installed package is checked, not only affected or changed ones: at the baseline, for each target with the
  versions it brings, and on the final head.
- At most eight requests at a time. Names of private packages never go to a public service. A package whose origin is
  unclear counts as private.
- An empty answer counts as zero, with two exceptions: a copy of a part of a larger repository, such as the packages of
  Symfony and Laravel, and a project with its own list, such as Django. Most repositories answer with an empty list, so
  the agent does not read the README of each one.
- An installed package can name a repository that no longer exists. The newest version in the public registry then gives
  the address.
- The request always goes to `github.com`, also when the GitHub tool is set to a company's own server.
- The agent rules advisories out for four named reasons instead of looking for matches. A comparison by exact name or
  range misses affected packages without an error: other spellings, renamed packages, and commas that separate release
  lines. What stays unclear is reported as undecided.
- A match is planned like a finding from Audit, names the publisher as its source, leaves out what Audit already lists and stays
  apart from Audit's counts and the signed records.
- The report names the sources that show zero, with the tool that Audit used, and the date, and lists what could not be
  checked. It never says only "all advisories cleared".

## 4. Decisions

**Decision.** The steps stand in a card of their own. **Why.** Three steps of the loop need them, and the card can go or
shrink in one place when Audit makes the check.

**Decision.** The card names no field of Audit's output for this check. **Why.** No released Audit has one.

**Decision.** Two sentences about held Yarn projects no longer say "by hand". **Why.** The owner wants texts for agents to
name the steps or the source instead.

## 5. Acceptance criteria

1. Both installed copies hold the card with the three moments, the five steps in order, the request limit, the rules for
   private packages, outdated addresses, empty answers, the four reasons to rule an advisory out, and the report text.
   `TestInstallPublisherLookup`.
2. The loop, the strategy, the review checklist and the skill's table lead to the card. `TestInstallPublisherLookup`.
3. The user guide names the lookup, and no installed text says "by hand". `TestInstallPublisherLookup`,
   `TestGuideNamesPublisherLookup`.

Not proved here: that an agent finds every such advisory.

## 6. Out of scope

The check inside Audit, and the change of this card once Audit has it.
