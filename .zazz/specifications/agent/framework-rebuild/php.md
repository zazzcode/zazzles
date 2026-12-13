# PHP and Composer remediation adapter

## Scope

Implement the PHP part of the [shared plan](ecosystem-plan.md). Symfony uses
the Composer adapter with extra application checks. Follow the
[Audit Composer contract](../../../../docs/audit/how-it-works.md#php-audits).
Start with a locked public Packagist project and a separate Symfony rehearsal.

## Read-only preview

The Agent CLI and intake package extend the [coverage diagnostic](python.md#read-only-preview)
to Composer. Inventory committed manifest and lock pairs independently
at each root. Compare both digests against replayed evidence. Require
all and production passes in an all-scope bundle and the production pass
in a production-only bundle. Retain separate advisory and abandonment
observations. Hold missing or mismatched evidence and Symfony recipes.
This diagnostic makes no signed decision.

Exercise `TestReadOnlyComposerCoverage` locally and through the installed
launcher. Check nested and mixed roots, partial results, changed bytes,
missing passes and tampered evidence. Recheck the Python and signed journeys.

## Deterministic contract

- Bind each composer.json and composer.lock pair, content hash, Composer and
  PHP versions, platform overrides, actual extensions, package names, versions,
  source and distribution references. Preserve packages and packages-dev.
  Verify approved origins and artifact bytes against trusted digests. Hold
  unverifiable archives. Keep abandonment independent of advisory identity.
- Require consistent locked all and no-dev Audit evidence for the same input.
  Delegate version and compound constraint semantics to a qualified Composer
  matcher. Retain aliases, provides, replaces, conflicts and branch stability.
  An unversioned branch or unsupported policy cannot establish clearance.
- Preview a targeted update with plugins and scripts off. Inspect blocked
  parents before widening the allowed dependency set. Review every changed
  package. Validate the manifest and reproduce installs with and without
  development packages in separate empty vendor directories. Compare the
  installed graph and real platform to the lock in each environment.
- For Symfony capture the Flex version constraint, plugin allowlist, recipes,
  symfony.lock and affected configuration. Treat recipe, code and runtime
  migrations as reviewed changes. Never automatically enable plugins, run
  post-install commands, relax platform checks or overwrite user configuration.

## Acceptance tests

1. Start red on an indirect package with a restrictive parent. Prove a
   targeted update, supported parent change and an unchanged control against
   the same base. Check resolved versions and both fresh Audit passes.
2. Refuse a stale content hash, missing pass, wrong PHP or extension, changed
   plugin policy, substituted archive with unchanged references,
   unversioned branch and unresolved replacement. Exercise a
   compound advisory with a safe gap between affected ranges. A development
   residual and an abandoned package must remain distinguishable.
3. Exercise a real Symfony app with a Flex constraint and a reviewed migration.
   Verify console boot, container lint, production cache warmup in isolation,
   PHPUnit, representative route behavior and expected rejection. Prove a
   missing extension or incompatible bundle blocks qualification.
4. Replay after interruption and after a parent update. Require installed
   launcher evidence, retained source holds and independent review before
   enabling each supported combination.
