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
