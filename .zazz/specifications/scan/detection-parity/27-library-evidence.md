# 27 — Which library, and which version

Branch `scan-library-evidence`, base `stage` after wave 1. Wave 3, evidence lane. Pattern 30.
Parent: [plan](README.md) · [shared contract](contract.md)

## 1. Capability

A request that asks about the effect of a library function shows where the function comes from and which version the project uses, in every language and on every kind of entry.

## 2. Behavior

1. **Binding as source**: the import or `use` line of the function that the value passes, for each entry kind. Today a page rendered by Next.js leaves it out and Express sends it.
2. **Version**: the exact version from a lock file of the project, or the declared range, with the file as evidence: npm, pnpm and Yarn lock files and `package.json`; `requirements.txt`, Poetry, Pipenv and uv lock files; `composer.lock`. The readers exist in part (`langjs/package_lock.go`, `package_manifest.go`, `langpy/package_versions.go`). If several versions are possible, all are listed.
3. **One neutral item** in the request: `libraries: [{name, version, defined_in}]` for the sanitizers and validators on the value's way, at most 8. No sentence says that a version is safe. A version that is not found is left out, not called unknown.
4. **A known form with a version condition** (`analysispacks/protection_forms_xss.go:51-61`) is checked by Go where the version is exact: the static protection holds only then. Where the version is lower or a range, the protection is `unknown`.
5. Only requests that show such a function change. They take a new protocol version for each record.

## 3. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Import line and version for a sanitizer on Express, Next.js, Flask, Django, plain PHP and Symfony, and for an invented sanitizer |
| AC-2 | Version exact, range, missing, two versions in one lock file, workspace packages |
| AC-3 | A version below the condition is never Protected, also with strong stubbed answers |
| AC-4 | Requests without a library function keep their bytes |

## 4. Measurement, rule fixed now

All judged records with a sanitizer or validator on the way, before and after, plus 15 safe and 15 vulnerable forms: at most 150 requests. Pass: no finding becomes Protected; no safe record gets worse beyond the neutral movement; at least a third of the safe records that are in Review because the sanitizer was unknown get a clear answer. Earlier work:
the declared version raised both misses of an experiment and moved no control.

## 5. What stays specific, and why

The catalog of protection forms: which version of which sanitizer works is knowledge about that library. It is data with a source, not code. For an unknown library the model sees name, version and import, and the record is at most Review for Protected.

## 6. Cost

Manifests are read once and kept. Each request grows by at most 400 bytes. No more requests.

## 7. Out of scope

Advisories for versions: Dependency Audit. The SQL conversions of pattern 34.

## 8. Change log

- 2026-12-15 · Drafted. About 24 counted files.
