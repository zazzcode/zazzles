# Vuln-nextjs planning answer key

Approved by the Deliverable Owner on 2026-12-04. Pin `335a717c9ac43b47595a4c78fdb44c80b9ee2fba`. The root pnpm lockfile SHA-256
matches the saved audit. One audited project (`.`), two workspace members, seven library records
and seven record/member pairs. No coverage gaps or replacement candidates. The root scripts name
`pnpm test` and `pnpm build`. The child has a separate build and no local `test` script. Root suite
coverage and the existence of a child scenario check do not establish coverage of its ordinary
rendering behavior. [Published findings](../../../docs/samples/dependency-audit/vuln-nextjs/findings.json)

## Approved expectation at the audit's Next.js target

| Unit | Workspace | Change | Size and tier | Members | Mechanism | Readiness and evidence | Escalation expected |
| --- | --- | --- | --- | --- | --- | --- | --- |
| N1 | `.` | `next` 13.4.19 → 15.5.29 | Major, 3 provisionally | `next@13.4.19`, `zod@3.21.4` | Direct raise for Next.js, parent raise for Zod | `partial`: root Pages Router uses Next links, server-rendered pages, API routes and a custom webpack hook. API and browser checks cover representative routes without establishing the full compatibility of this cross-major move. | No at provisional tier 3. Verify whether React can stay on 18 and which application edits the chosen approach actually needs. |
| N2 | `targets/react2shell` | `next` 15.0.4 → 15.5.29 | Minor, 2 conservatively | `next@15.0.4`, `sharp@0.33.5` | Direct raise for Next.js, parent raise for Sharp | `partial`: the child builds an App Router page and layout. Its scenario check covers the pinned lab scenario. Ordinary page rendering is not covered by a dedicated assertion. The Sharp 0.x minor crosses a breaking-change boundary and the child has no direct Sharp calls. | No on current evidence. Verify the new Sharp resolution and check the child build. |
| N3 | `.` | `postcss` 8.4.14 → 8.5.23 under Next.js | Minor, 2 conservatively | `postcss@8.4.14` | Workspace-scoped override candidate | `partial`: root CSS compilation comes through Next. The build checks compilation without asserting CSS behavior. The parent publishes an exact older pin. | No on current evidence. Validate the supported override and build. |
| N4 | `targets/react2shell` | `postcss` 8.4.31 → 8.5.23 under Next.js | Minor, 2 conservatively | `postcss@8.4.31` | Workspace-scoped override candidate | `none`: the project has test setup. No test was found for the child CSS behavior. | No on current evidence. Validate the supported override and build. |
| N5 | `.` | `minimatch` 9.0.3 → 11.0.1 under `eslint-config-next` | Major, 2 | `minimatch@9.0.3` | Scoped override candidate | `none`: development linting through `@typescript-eslint/typescript-estree`, no library imports in the app. `pnpm lint` provides the integration command. | No on current evidence. Verify lint configuration and glob handling. |

N1 merges Zod because the `next@13.4.19` manifest lists it as a dependency and `15.5.29` removes that
dependency. The project's direct, already fixed `zod@4.6.7` does not appear in the findings. N2 can
merge Sharp because the old version falls outside the new range and `0.35.5` satisfies it. Record
that clearing Sharp requires resolution on the fixed branch of the optional dependency range.
The root Next.js 15 peer declarations accept React 18, and the maintainer confirms Pages Router
compatibility. Tier 3 in N1 is a conservative planning grade for an unverified cross-major move
with the custom build hook. A required React 19 cascade needs evidence from the final target.
[Next.js 13.4.19 manifest](https://registry.npmjs.org/next/13.4.19) · [Next.js 15.5.29 manifest](https://registry.npmjs.org/next/15.5.29) · [Next.js 15 release notes](https://nextjs.org/blog/next-15#pages-router-on-react-18)

N3 and N4 stay separate when using these targets. `next@15.5.29` still pins `postcss@8.4.31`.
The audit requires at least `8.5.23`. `16.3.0` is the first stable release in the December 4 registry
snapshot that declares `postcss@8.5.23`. Selecting that parent version could merge more members. It would also turn the child
change into a major and pick a Next.js version above the individual clearing target. Its Sharp range allows `0.35.3` and `0.35.4`, so
clearing Sharp also requires verifying the selected resolution. Ask when setting scope before choosing a
higher target. The owner approved scoring the two separate PostCSS units for AC5.
[Next.js 16.3.0 manifest](https://registry.npmjs.org/next/16.3.0) · [Next.js 16 migration guide](https://nextjs.org/docs/app/guides/upgrading/version-16)

## Work-item expectations

- N1 has a prerequisite test item for root routing and representative page/API behavior.
- N2 and N3 have prerequisite test items for the portions with partial coverage, with shared
  items permitted when the call sites match.
- N4 and N5 need prerequisite test items for child CSS and root lint behavior, respectively.
  Keep the development-only unit separate from both Next.js upgrades.
- The sample's rule file preserves the intentionally vulnerable pins. Record that restriction
  and review the hypothetical plan in the disposable copy. Stop after plan approval.
