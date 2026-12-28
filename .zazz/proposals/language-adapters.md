# Language Adapters: a declined proposal

This page is a short record. It is not a plan, an assignment or a prerequisite for any work.

## Outcome

**Declined by the owner on 2026-12-27.** The trial proved too fragile. Keep the
[existing language packages and shared core](../architecture/README.md#language-adapters-and-the-shared-core).
See [design principle 2](../standards/design-principles.md#2-one-rule-for-every-programming-language)
for the current rule.

## What was proposed

The draft of 2026-12-24 proposed one standard structure for every language package: small tables of
syntax answers, one for each language and shared function. A shared function in `scan/internal/parse`
would hold the algorithm and write the record. The table would only tell it how one language writes
the forms that the function reads.

The draft's requested decisions, terms, file layout and migration steps were removed from this page
on 2026-12-28, so that nobody takes them for current guidance. The
[original draft](https://github.com/zazzcode/zazzles/blob/a292a47c108e4fc79b502e5bfb785fc3c92c836f/.zazz/proposals/language-adapters.md)
has them.

## What is recorded about the trial

- The owner's decision, in [what we tried and dropped](../learnings/tried-and-dropped.md#language-package-structure).
- The [earlier module experiments](language-module-hybrid-architecture/research-findings.md#layout-and-behavior):
  what was compared, and the limits of that evidence.

**Not recorded:** which specific problems the trial ran into. Neither this page nor the learnings name
them. They say only that the trial was too fragile.

## Before proposing it again

Start from a concrete problem with the
[current package boundaries](../architecture/README.md#why-the-files-live-here), and compare on real
applications record by record. A new structure for its own sake has been declined.
