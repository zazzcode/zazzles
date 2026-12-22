# 09 · Missing security headers and deployment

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
evidence limit. Steps 01–08 leave it unchanged, and so do steps 10 to 13.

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

## Settings of frameworks no reader knows

This part moved to [10 · Options of a call](10-call-options.md) (owner, 2026-12-21). 10 saves
the whole argument list of a call and asks one closed question. This outline keeps headers and
deployment.

## Measure first

On pinned, already documented examples count response categories, known scope, conflicting
layers and cases with an external deployment dependency. Compare the proposed wording with
independently documented effective behavior. Record false claims of absence and unknowns
separately. Prefer leaving an observation unknown whenever evidence is incomplete.
Measure repeated records per scope, output bytes and reader cost with [00](00-performance.md).

A later specification must name its evidence owner, analysis guide, applicability decisions,
two readers, version check and tests. Under [the general rule](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)
it collects lines and asks a closed question. It holds no list of header libraries or option
names. Keep new judgment and detection outside steps 01 through 08. The detection steps
[10](10-call-options.md) to [13](13-login-attempts.md) have their own contracts.
