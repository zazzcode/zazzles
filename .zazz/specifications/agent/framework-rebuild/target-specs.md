# Target-owned refactor specifications

The installer prepares `.zazzles/specs/` in the target. A refactor has a
reviewable specification in that repository. Routine repairs keep the rationale
and verification plan in the work record. Keep all target details out of the
framework. This change is independent of the comparison command.

## Acceptance

1. Start with a failing install test. A real install creates the directory
   and seeds editable `README.md` and `specs-index.md` only when missing.
   Preview makes no changes. Reject file and symlink collisions safely.
   Repeated installs, verification, update, rollback and removal preserve
   target files. Keep user files outside installer ownership and the ignore list.
2. Show a reviewer how to select the target path, write a specification,
   pin the independently reviewed revision and link authorized design and
   implementation drafts. Implement and test before owner approval unless
   stricter instructions apply. Keep PRs in draft through fixes and passing
   independent agent review of the final head. Only the satisfied owner can
   mark ready. Preserve signed gates and keep evidence private.
3. Check the installed guides and actual installer lifecycle in an empty
   target and one with existing specifications. Run race tests, vet, Markdown
   checks, and independent review before draft publication.

## Remediation design skill and project standards

Ship `zazzles-spec-builder` as a managed skill with an identical local guide.
One complex design covers all its layers. Pin independent review in the index
and link the spec in implementation drafts. Keep project structure, library
choice, validation policy and architecture in editable target standards.
Seed input validation, query binding and text output beside logging. Preserve
custom rules and indexes. On adding standards beside an existing index,
prompt the operator to review routes without modifying the index.

Check preview, clean installation, legacy transaction recovery, rollback,
modified files, collisions, removal and both copies. Reject unpaired skills
and require real references even after adding the builder. Use the installer
suite, race tests, vet and a real installed replay before publication.
