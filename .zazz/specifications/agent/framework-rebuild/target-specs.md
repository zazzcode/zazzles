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
   open a specification-only draft when authorized, obtain acceptance of
   the exact revision and link the later implementation. Keep normal plan
   requirements and signed decisions intact. Separate private evidence.
3. Check the installed guides and actual installer lifecycle in an empty
   target and one with existing specifications. Run race tests, vet, Markdown
   checks, and independent review before draft publication.
