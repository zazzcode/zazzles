# 09 · Missing security headers and settings of frameworks no reader knows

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
evidence limit. Steps 01–08 leave it unchanged.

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

**Why we need this.** [01](01-app-wide-settings.md) gives each recorded setting its place.
It records no new setting. In the NestJS development application the GraphQL server is told to answer
introspection, to accept a list of operations in one request and to send stack traces. These
are options in an object handed to a package. No reader names that package, so a scan of
today records none of them, and the new settings part stays empty for that application.

```ts
GraphQLModule.forRoot({ introspection: true, includeStacktraceInErrorResponses: true })
```

A reader for each server library would be the list that grows. The general form is the
same as for registrations: Go collects, the decision model judges.

- **Go collects** an options object with literal values that is handed to a call on an
  imported name, with the import line. It names no library and no option.
- **The model answers a closed question** about one option: does this value weaken the
  server for every request, yes, no or cannot tell, and which kind of weakness from the
  existing finding types.
- **The scope comes from 01.** The producer is the collector of this options object, and it
  passes `application` only for a proven root. Otherwise the scope is unknown.
- **A header that code removes** is the same case seen from a registered function. In that
  sample one hook deletes the security headers for a path prefix. The problem is inside a
  registered function of [06](06-middleware.md), and the report already counts the entries behind it.

This is new detection with a new request. It needs its own specification, a free count of
such objects on the pinned applications with a pass rule written first, and a paid check.
The seven settings of the sample's catalog are its first measured examples.

## Measure first

On pinned, already documented examples count response categories, known scope, conflicting
layers and cases with an external deployment dependency. Compare the proposed wording with
independently documented effective behavior. Record false claims of absence and unknowns
separately. Prefer leaving an observation unknown whenever evidence is incomplete.
Measure repeated records per scope, output bytes and reader cost with [00](00-performance.md).

A later specification must name its evidence owner, analysis guide, applicability decisions,
two readers, version check and tests. Under [the general rule](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)
it collects lines and asks a closed question. It holds no list of header libraries or option
names. Keep new judgment and detection outside steps 01 through 08.
