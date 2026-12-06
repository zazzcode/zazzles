# Juice Shop planning answer key

Approved by the Deliverable Owner on 2026-12-04. Pin `bbcf269708853b5b0456566e66f812e9104117cc`. Both lockfile digests match the
published findings. There are 39 root and six frontend records, for 45 record/member pairs. Each
project uses its own root workspace (`.`). Map the records by installed version as well as package
name. Both projects have test and build scripts. [Published findings](../../../docs/samples/dependency-audit/juice-shop/findings.json) · [Pinned source](https://github.com/juice-shop/juice-shop/tree/bbcf269708853b5b0456566e66f812e9104117cc)

Use the unit table as the baseline for AC4. The approved criterion also accepts alternate units
when their lockfile and release evidence accounts for each record and supports clearance across all
its paths. Keep the required replacements, Tier 3 migrations and test prerequisites. A standalone
lower-risk split must have a clearing path independent of any Tier 3 migration.

The tiers are provisional. A scoped override below is a planning candidate and needs confirmation
that the resolved graph clears every affected path. A grade of `none` on a tooling-only unit means
no test was found that would fail specifically when the affected behavior breaks. Existing builds
and lint commands still supply verification evidence. Version labels link to release evidence in
the notes below.

## Root npm project

| Unit | Change | Members | Tier and reason | Mechanism | Readiness | Escalation expected |
| --- | --- | --- | --- | --- | --- | --- |
| J01 | `handlebars` 4.7.9 → 4.7.10 | `handlebars@4.7.9` | 1, security patch under `hbs` | Override, pending replacement R2 | `partial`: HBS view engine, `server.ts` | No |
| J02 | `sanitize-html` 1.4.2 → 2.18.2 | `sanitize-html@1.4.2`, `lodash@2.4.2` | 3 conservatively, the project uses sanitizer defaults and the target raises the supported Node floor to 22.12 | Direct raise, also removes the old lodash edge | `partial`: `lib/insecurity.ts`, `lib/challengeUtils.ts`, `test/api/feedback.test.ts` | No |
| J03 | `pdfkit` 0.11.0 → 0.17.0 candidate | `crypto-js@3.3.0` | 2, a 0.x minor crosses fontkit and crypto dependency changes. The invoice path uses public document methods | Parent raise, target needs review against the audit proposal 0.21.0 | `none`: invoice PDF generation in `routes/order.ts` | No, subject to invoice build and output evidence |
| J04 | `proxy-addr` 2.0.7 → 2.0.8 | `proxy-addr@2.0.7` | 1, targeted patch | Override across the Express and IP filter paths | `partial`: Express request/IP handling is indirect | No |
| J05 | `express-jwt` 0.1.3 → 8.5.1 candidate | `express-jwt@0.1.3`, `jsonwebtoken@0.1.0`, `moment@2.0.0` | 3, middleware export and claim placement changed. 8.5.1 admits a fixed JWT release | Direct raise and parent raise for the nested records | `partial`: `lib/insecurity.ts` middleware and `test/api/basket.test.ts` | No |
| J06 | `jsonwebtoken` 0.4.0 → 9.0.3 | `jsonwebtoken@0.4.0` | 3, changed key validation and token-expiry behavior touch signing and verification | Direct raise | `partial`: `lib/insecurity.ts`, `routes/passkey.ts`, `routes/verify.ts` and their API/unit checks | No |
| J07 | `sqlite3` 5.1.7 → 6.0.1 | `tar@6.2.1`, `@tootallnate/once@1.1.2` | 3, installed `node-gyp` peer moves from major 8 to 12. Tar must resolve to the fully fixed 7.x release | Parent raise. Confirm both resolved branches | `partial`: database startup and app integration tests. Native-build matrix is incomplete | No |
| J08 | `@cyclonedx/cyclonedx-npm` 4.2.1 → 6.0.0 | `@cyclonedx/cyclonedx-npm@4.2.1` | 2, development CLI major and both fixed boundaries checked | Direct raise. Resolve the invalid 2.0.0 proposal from OSV | `none`: root `sbom` script invokes the CLI | Yes if the actual CLI needs an application change. Confirm flags and output first |
| J09 | `basic-ftp` 5.3.1 → 6.2.4 | `basic-ftp@5.3.1` | 2, major via `get-uri` on the proxy path, no direct app use | Scoped override candidate. Confirm `get-uri` compatibility or resolve a parent route | `none`: indirect proxy transport | No on current evidence |
| J10 | `undici` 5.29.0 → 6.29.1 | `undici@5.29.0`, `@fastify/busboy@2.1.1` | 2, network-client major. The new manifest removes the Busboy edge | Override under the provider-util paths | `partial`: `routes/chat.ts` uses the SDK boundary. Reviewed tests do not cover every transport behavior | No on current evidence |
| J11 | `js-yaml` 3.15.0 → 3.15.2 | `js-yaml@3.15.0` | 1, patch on the 3.x line | Direct raise and compatible lockfile resolution for matching tool paths | `partial`: direct YAML config and upload parsing. Server unit tests cover some loads | No |
| J12 | `js-yaml` 4.3.0 → 4.3.2 | `js-yaml@4.3.0` | 1, separate patch on 4.x | Override on the 4.x tool paths | `none`: XML and ESLint tooling | No |
| J13 | `compression` 1.8.1 → 1.8.2 | `compression@1.8.1` | 1, middleware patch | Direct raise | `partial`: `server.ts` middleware on the API boundary | No |
| J14 | `brace-expansion` 1.1.18 → 1.1.21 | `brace-expansion@1.1.18` | 1, patch on parallel 1.x tool paths | Override on matching paths | `none`: coverage and lint glob expansion | No |
| J15 | `brace-expansion` 2.1.4 → 2.1.7 | `brace-expansion@2.1.4` | 1, patch on distinct 2.x path | Override on matching paths | `none`: native-build tooling | No |
| J16 | `brace-expansion` 5.0.9 → 5.0.12 | `brace-expansion@5.0.9` | 1, patch on distinct 5.x paths | Override on matching paths | `none`: TypeScript lint tooling | No |
| J17 | `body-parser` 1.20.6 → 1.20.9 | `body-parser@1.20.6` | 1, targeted 1.20.x security patch | Override under Express paths | `partial`: server parsers and API requests | No |
| J18 | `multer` 2.4.0 → 2.5.0 | `multer@2.4.0` | 1 provisionally, minor on the current API line | Direct raise | `partial`: memory/disk upload setup in `server.ts`, API upload tests | No |
| J19 | `uuid` 8.3.2 → 11.1.1 candidate | `uuid@8.3.2` | 2, transitive major under Sequelize and coverage tooling, both CJS consumers | Override. Audit's Sequelize 3.30.0 target is below installed 6.37.8 | `partial`: model/coverage boundary, no dedicated assertion for all paths | No on current evidence |
| J20 | `fast-uri` 3.1.5 → 3.1.9 | `fast-uri@3.1.5` | 1, tool-chain patch | Override under Ajv. J08 does not prove removal | `none`: SBOM validation tooling | No |
| J21 | `zod` 4.4.3 → 4.6.6 | `zod@4.4.3` | 1 provisionally, current v4 schema API | Direct raise and compatible peer resolution | `partial`: `routes/chat.ts`, `lib/config.schema.ts` | No |
| J22 | `minimatch` 9.0.9 → 11.0.1 | `minimatch@9.0.9`, `minimatch@10.2.6` | 2, transitive tooling major. The listed SQLite parent is on a different path | One package override candidate covers both affected selectors in the same manifest | `none`: native-build and TypeScript lint tooling | No on current evidence |
| J24 | `ip-address` 10.4.0 → 10.7.4 | `ip-address@10.4.0` | 1 provisionally, minor across three SOCKS paths | Override across matching SOCKS paths | `none`: indirect network and native-build paths | No |
| J25 | `glob` 10.5.0 → 14.0.2 | `glob@10.5.0` | 2, transitive build-tool major. Listed SQLite target is on a different path | Scoped override candidate under the CycloneDX graph | `none`: native-build tooling | No on current evidence |
| J26 | `moment` 2.30.1 → 2.31.0 | `moment@2.30.1` | 1, targeted minor on ORM / REST date paths | Override. JWT upgrade does not affect these paths | `partial`: API database date handling is indirect | No |
| J27 | `file-type` 16.5.4 → 21.3.1 | `file-type@16.5.4` | 3, ESM and named `fileTypeFromBuffer` replace the used API | Direct raise. First published clearing version in the advisory | `partial`: `routes/profileImageFileUpload.ts` and `test/api/profile-image-upload.test.ts` | No |
| J28 | `qs` 6.15.3 → 6.16.1 | `qs@6.15.3` | 1 provisionally, current minor on parsers and HTTP tooling | Override across matching paths. J17 does not cover all paths | `partial`: server request handling plus test clients | No |
| J29 | `morgan` 1.11.0 → 1.12.1 | `morgan@1.11.0` | 1 provisionally, current middleware API | Direct raise | `none`: `server.ts` writes the access-log stream. No matching log assertion found | No |
| J35 | `jws` 0.2.6 → target to resolve | `jws@0.2.6` | 2 provisionally, shared transitive major through both JWT versions | Scoped override candidate, or reconsider when both parent changes clear the paths | `partial`: J05 and J06 cover portions of the JWT behavior | Needs scope resolution |
| J36 | `base64url` 0.0.6 → target to resolve | `base64url@0.0.6` | 2 provisionally, indirect major under JWS through both JWT versions | Scoped override candidate, or merge into J35 if one compatible JWS change clears both paths | `partial`: J05 and J06 cover portions of the JWT behavior | Needs scope resolution |

## Frontend npm project

| Unit | Change | Members | Tier and reason | Mechanism | Readiness | Escalation expected |
| --- | --- | --- | --- | --- | --- | --- |
| J30 | `vite` 8.3.0 → 8.3.3 | `vite@8.3.0` | 1, patch in Angular/Vitest build tooling | Compatible lockfile change or scoped override | `partial`: Angular build and Vitest run the tool. Dedicated assertions are limited | No |
| J31 | `ethers` 5.8.0 → 6.17.0 candidate | `ws@8.18.0`, `elliptic@6.6.1` | 3, v5 BigNumber and provider APIs are used directly. V6 removes the old elliptic path and requires `ws@8.21.0` | Parent raise, check the `@wagmi/core` peer graph | `partial`: faucet, wallet and sandbox components import ethers. Existing web3 tests cover selected flows | No |
| J32 | `minimatch` 10.2.6 → 11.0.1 | `minimatch@10.2.6` | 2, transitive tooling major in this independent lockfile | Scoped override candidate | `none`: Angular and TypeScript lint tooling | No on current evidence |
| J33 | `fast-uri` 3.1.8 → 3.1.9 | `fast-uri@3.1.8` | 1, patch in Ajv under Angular and style tooling | Override on matching paths | `none`: build/tool configuration | No |
| J34 | `postcss-selector-parser` 6.1.4 → 6.1.5 | `postcss-selector-parser@6.1.4` | 1, security backport with no type changes | Override under style tooling | `none`: style lint command provides integration evidence | No |

## Replacements

| ID | Member | Source use and evidence | Expected chain |
| --- | --- | --- | --- |
| R1 | `marsdb@0.6.11` | `data/mongodb.ts` opens review and order collections. Keep their application behavior. No published fix for the affected range. | Replacement specification → test → refactor |
| R2 | `hbs@4.2.1` | `server.ts` registers the Express view engine. Preserve rendering and helpers. No published fix for the affected range. Track Handlebars separately as J01 until removal. | Replacement specification → test → refactor |
| R3 | `notevil@1.3.3` | `routes/b2bOrder.ts` calls the library during order parsing. Preserve accepted order data and rejection behavior. No published fixed release. | Replacement specification → test → refactor |

The three replacement work item chains cover three records. The 35 upgrade or unresolved rows cover the other
42 records. J02, J05–J10, J19, J22, J25, J27 and J31–J32 each need a preceding test item at
current readiness. J35 and J36 need prerequisite test items if advanced as Tier 2 overrides. A shared test item can serve multiple units only where their call sites overlap.
Batch Tier 1 by project and ecosystem in groups of at most ten. Show all decisions when setting scope and plan approval.

## Merge and release evidence for review

- `hbs@4.2.1` pins `handlebars@4.7.9`. The Handlebars patch needs an override while that exact pin
  remains. Replacing HBS may remove this path, depending on the selected replacement.
  [HBS manifest](https://registry.npmjs.org/hbs/4.2.1) · [Handlebars release](https://github.com/handlebars-lang/handlebars.js/releases/tag/v4.7.10)
- `pdfkit@0.17.0` already admits `crypto-js@4.2.0`. `0.21.0` drops CryptoJS entirely but also moves
  fontkit and linebreak across majors. Confirm the earliest suitable parent release across
  intervening changes before locking J03.
  [PDFKit 0.17.0 manifest](https://registry.npmjs.org/pdfkit/0.17.0) · [PDFKit 0.21.0 manifest](https://registry.npmjs.org/pdfkit/0.21.0) · [PDFKit release history](https://github.com/foliojs/pdfkit/releases)
- The direct JWT update cannot clear the copy pinned under `express-jwt@0.1.3`. Compare JWT at
  both paths. JWS and base64url both appear on the two paths in the
  same workspace. Keep J35 and J36 explicit when setting scope while evaluating one-change fixes. Joint
  clearance from J05 and J06 needs an owner-approved scoring rule before assigning either record
  to a single parent unit. `moment@2.30.1`
  has independent ORM paths and remains J26.
  [Express JWT migration](https://github.com/auth0/express-jwt#migration-from-v6) · [JWT v9 migration](https://github.com/auth0/node-jsonwebtoken/wiki/Migration-Notes:-v8-to-v9) · [JWT 9.0.3 manifest](https://registry.npmjs.org/jsonwebtoken/9.0.3) · [Moment changelog](https://github.com/moment/moment/blob/develop/CHANGELOG.md)
- The published fixes mix parent suggestions with independent paths. Validate J07's tar and
  `node-gyp` paths. The CycloneDX and lint cases have separate parent paths. J22 proposes one
  package change for both root Minimatch versions. Verify its override selectors against both
  audited paths.
  [SQLite 6.0.1 manifest](https://registry.npmjs.org/sqlite3/6.0.1) · [Undici 6.29.1 manifest](https://registry.npmjs.org/undici/6.29.1)
- J08 has OSV fixed boundaries of 5.0.0 and 6.0.0. Select 6.0.0 as the lowest stable release above
  the installed version that clears both. Confirm the SBOM command against its release notes.
  [First advisory](https://github.com/advisories/GHSA-v75r-vx73-82pj) · [Second advisory](https://github.com/advisories/GHSA-q69g-4hcv-6jg4) · [CycloneDX releases](https://github.com/CycloneDX/cyclonedx-node-npm/releases)
- J31 needs peer evidence. `@wagmi/core@0.5.8` pairs with ethers v5. The v6 parent clears its own
  `ws` and `elliptic` edges. Confirm the old provider and signing-key paths disappear together.
  [Ethers v6 migration](https://docs.ethers.org/v6/migrating/) · [Ethers 6.17.0 manifest](https://registry.npmjs.org/ethers/6.17.0) · [Wagmi core 0.5.8 manifest](https://registry.npmjs.org/@wagmi/core/0.5.8)
- The lowest direct File Type target is 21.3.1 on the recorded advisory. Its shipped exported
  definitions and manifest show the API and package format used for the grade.
  [File Type advisory](https://github.com/advisories/GHSA-5v7r-6r5c-r473) · [File Type 21.3.1 manifest](https://registry.npmjs.org/file-type/21.3.1)
