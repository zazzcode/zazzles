# 08 · Missing security headers

## Why we need this

A report could say that a header is missing when a reverse proxy adds it to every
response. Before adding such a check we need to decide what observation would support
that claim and when the only honest answer is “unknown”.

**Outline only.** This is a later scope decision after [01](01-app-wide-settings.md).
Adding a finding would require a separate analysis contract and owner approval.

The [Next.js guide](../../../docs/scan/nextjs-support.md#framework-practice-observations)
already describes NX-BP-12 as a framework practice observation. It cannot establish
the final response across deployments. A future proposal must explain the relationship
to that observation, avoid double counting and include a public guide example of the
evidence limit. Steps 01–07 leave it unchanged.

## Goal

Give a header observation one [setting scope](design.md#21-settings-and-applications) with
its deployment qualifier, evidence and limits. Avoid telling readers a header is missing
based only on the absence of a record. Example · “Deployment header behavior unknown.
The proxy configuration is outside this scan.” This statement carries no new verdict.

## Open questions and recommendation

- Which headers belong in the first review? Inventory the existing documented response
  policies and sample coverage. Choose a small set with an agreed applicability statement
  per response type. Defer a general checklist.
- What establishes the effective response? Distinguish direct application observations,
  library defaults, overrides and separately operated proxies. Require evidence of the
  applicable version, deployment and scope before treating a default as effective.
- How should conflicting or unavailable evidence appear? Preserve each observation and
  mark uncertainty. A proxy outside the capture, conflicting environments or an unknown
  library version cannot support a claim of absence.
- Where does it belong? Use one qualified setting for an application or group, an exact
  registration for a local setting, and no attributed routes for unknown scope. Confirm
  the wording with a reader and an Agent user before defining a new status or repair task.

## Measure first

On pinned, already documented examples count response categories, known scope, conflicting
layers and cases with an external deployment dependency. Compare the proposed wording with
independently documented effective behavior. Record false claims of absence and unknowns
separately. Prefer leaving an observation unknown whenever evidence is incomplete.
Measure repeated records per scope, output bytes and reader cost with [00](00-performance.md).

A later specification must name its evidence owner, analysis guide, applicability decisions,
two readers, compatibility and tests. Keep new judgment, detection and model requests outside
steps 01 through 07.
