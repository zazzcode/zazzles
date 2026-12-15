# 05 — How the route is used

Parent: [Remediation evidence](README.md).
Recommendation: **follow-up** — it prevents functional regressions (a repair that rejects what an ordinary client
sends, or changes what it receives), but it is new JS/TS analysis whose bounds need their own review, and the agent can
still read client code and tests itself in the meantime.

## 1. Capability

For each HTTP entry, Code Scan records three entry-level facts from source, never by running target code:

- **(a) Client calls.** Call sites inside the repository that request this entry (`fetch`, `axios` and the client
  forms the scanner already resolves, JSX forms with a literal action), with the method and the literal field names
  they send in the body, query or form, where statically visible.
- **(b) Response contract.** Each exit of the handler: status code (literal, default or dynamic), body kind (JSON,
  text, HTML, redirect, empty, error passed on) and the top-level keys of a literal JSON body.
- **(c) Request fields.** Each request field the handler reads, where it is read and what the scanner saw happen to
  it: reaches a recorded operation (with use IDs), passed to a call, compared in a condition, or only read.

The facts are saved on `entries[]`, shown in HTML and in the packet, and not sent to the decision model.

## 2. Required reading

- [Node input acquisition](../../../../docs/scan/analysis/node-inputs.md) and
  [Next.js acquisition](../../../../docs/scan/analysis/nextjs.md): request sources and Web Request API origins.
- [XSS guide, cross-tier rendering](../../../../docs/scan/analysis/xss.md): the existing client-to-server join.
- Code: `scan/internal/langjs/xss_client_http.go` (`clientURL`, `fetchMethod`, `clientHTTPValue`, `ownAPICall`),
  `xss_client_calls.go` (`clientCall`, `clientMethod`), `xss_cross_tier.go` (`routePatternMatch`,
  `linkCrossTierXSS`), `xss_data.go` (`jsonProducer`, `recordProducer`), `response_disclosure.go`
  (`noteDisclosureEmission`), `query_shape.go` (`inputFacts`: `inputs`, `touched`, `sunk`, `weak`),
  `node_input_facts.go`, `zod_field_reads.go`, `next_handlers.go`, `node_http.go`;
  `scan/internal/analysis/entries.go` (`EntryPoint`).
- Standards: as in [01](01-work-item-packet.md#2-required-reading).

## 3. Invariants

1. **Never execute.** Facts come from syntax and the existing resolvers only.
2. **Literal truth.** A client call says which call site was read and which fields its literal body names; a body
   built dynamically is `fields: null` with `fields_reason`, never "no fields". A response list says
   `read: handler_body` (plus the one helper step when taken) and is not a claim about middleware or error handlers.
3. **Entry identity unchanged.** New fields are additive on `entries[]`; entry, registration and instance IDs keep
   their derivation.
4. **Reported, not sent.** Request bytes are unchanged.

## 4. Semantics

### 4.1 Record

```json
"usage": {
  "client_calls": {
    "read": "repository_client_modules",
    "calls": [
      { "at": { "kind": "client_call", "span": {} }, "transport": "fetch", "method": "POST",
        "url": { "pattern": "/api/items/:id", "match": "pattern" },
        "body_fields": ["name", "qty"], "query_fields": [], "fields_reason": null, "via_helper": false }
    ],
    "calls_omitted": 0
  },
  "responses": {
    "read": "handler_body",
    "exits": [
      { "at": { "kind": "response_exit", "span": {} }, "status": "400", "status_source": "literal",
        "body": "json", "keys": ["error"], "keys_reason": null }
    ],
    "exits_omitted": 0
  },
  "request_fields": [
    { "source": "body", "field": "name", "read_at": [{ "span": {} }],
      "seen": ["reaches_operation", "compared"], "use_ids": ["…"] }
  ]
}
```

### 4.2 Client calls (a)

- Scan client modules (browser entries' modules and every module the scanner classifies as client code) once per
  run. Resolve the URL with `clientURL` and the method with `fetchMethod` or the client-service resolver. Match to
  HTTP entries with `routePatternMatch`; `match` is `exact` or `pattern`. A URL with an unresolved prefix (a base from
  configuration or a variable the resolver cannot read) matches on its path part only and gets `match:
  path_suffix`; with no resolvable path it is not listed.
- `body_fields` lists the literal keys of an object literal body, of `JSON.stringify` of one, or of a `FormData`
  built by literal `append` calls; spreads and computed keys set `fields: null` with `fields_reason:
  dynamic_body`. JSX `<form action="/literal" method="post">` lists the `name` attributes of literal inputs inside it.
- One helper step: a call through an application wrapper that `ownAPIHelperCall` already resolves sets
  `via_helper: true`. Deeper wrappers are not followed.
- Bounds: 32 calls per entry, `calls_omitted`; file then byte order.

### 4.3 Response contract (b)

- Exits read in the handler body (and one helper the handler calls directly when it receives the response object):
  Express `res.status(N)` chains with `json`, `send`, `end`, `sendStatus(N)`, `redirect`, `next(err)`, `throw`;
  Next.js `NextResponse.json(x, { status })`, `Response.json`, `new Response`, `redirect`, `notFound`; Pages
  `res.status(N).json`.
- `status_source`: `literal`, `default` (no status call on that chain), or `dynamic` (status is not a literal).
  `body`: `json`, `text`, `html`, `redirect`, `empty`, `error_passed`, or `unknown`. `keys` lists the top-level keys
  of an object literal body; a non-literal body gives `keys: null` and `keys_reason: body_not_literal`.
- Bounds: 32 exits, `exits_omitted`. Middleware and framework error handlers are out of scope and the `read` value says so.

### 4.4 Request fields (c)

From the per-entry `inputFacts` and the input-fact acquisition the scanner already records. `seen` uses a closed
list: `reaches_operation` (the field is a dependency source of a use of this entry; `use_ids` lists them),
`passed_to_call`, `compared` (appears in a condition), `converted` (passed to a conversion the scanner recognizes),
`read_only`. A field may have several. Bounds: 64 fields.

### 4.5 Presentation and Agent exposure

- HTML entry panel: "Called from N client sites", the exits table and the fields table. SARIF: `scan.entryUsage` on
  each result of the entry. No recommendation change.
- `scan-packet`: `entry.usage` for the packet's entry, unchanged in shape. `scan-inspect` is unchanged.
- Installed guidance (`behavior.md` regression checklist and `sources.md`): before changing validation or the response,
  check `client_calls` for the fields ordinary clients send and `responses` for the statuses and keys they receive;
  keep them working or record the intended change. A missing client call proves nothing about external clients.

## 5. Scope and review shape

**Allowed directories:** `scan/internal/analysis/`, `scan/internal/langjs/`, `scan/internal/report/`,
`scan/internal/judge/` (tests only), `agent/internal/codescan/`, `agent/assets/remediate/references/`,
`agent/install/`, `docs/scan/`, `docs/agent/`. Three draft PRs to `stage` in order: (c) `scan-request-fields`, (b)
`scan-response-exits`, (a) `scan-client-calls`.

| File | New or modified | Reason |
| --- | --- | --- |
| `scan/internal/analysis/entry_usage.go` | new | `EntryUsage` and its parts, closed values, validation |
| `scan/internal/analysis/entries.go`, `saved_evidence.go` | modified | `EntryPoint.Usage`, JSON `usage`; saved validation |
| `scan/internal/langjs/entry_request_fields.go` | new | (c) from `inputFacts` |
| `scan/internal/langjs/entry_responses.go` | new | (b) exit census |
| `scan/internal/langjs/entry_client_calls.go` | new | (a) client-module pass reusing the resolvers |
| `scan/internal/report/html.go`, `sarif.go` | modified | Presentation |
| `agent/internal/codescan/wire_scan.go`, `packet.go` | modified | Decode and carry |
| Tests | new | One `_test.go` per producer; request-bytes test; packet row |
| `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md`, `docs/scan/analysis/node-inputs.md`, `docs/agent/code-scan-evidence.md` | modified | Projection and meaning |
| `agent/assets/remediate/references/behavior.md`, `sources.md`, `agent/install/source_navigation_test.go` | modified | §4.5 guidance |

**Non-goals.** Python and PHP (later phases); GraphQL and gRPC clients; template-engine forms other than JSX;
OpenAPI or schema files as response contracts; any inference about external clients.

**Risks.** The client pass reads client modules the scanner already parses; it must not widen the walked file set.
Entry records grow; the per-entry bounds keep the saved report within the existing limits.

## 6. Decisions

**D-1. Entry-level facts, not use-level.**
**Why.** Client calls, exits and fields describe the route; every use of the entry shares them, and the packet reads
them once per entry.

**D-2. Reuse the cross-tier resolvers.**
**Why.** `clientURL` and `routePatternMatch` already decide which server route a browser call reaches for XSS; a
second matcher could disagree.

**D-3. Literal keys only.**
**Why.** A field list inferred from a dynamic body would be a guess; `fields: null` with a reason is true.

## 7. Agent implementation rules

Shared rules: [README](README.md#agent-implementation-rules-shared-by-every-slice). (a) and (b) need `[opus]`; (c) may
go to `[sonnet]`. Slice-specific halt: a resolver change would alter an existing XSS cross-tier outcome.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | (c) A handler reading three body fields lists each with `reaches_operation` (with use IDs), `compared` or `read_only` as written; a renamed copy gives the same result | `TestEntryRequestFields` |
| AC-2 | (b) Exits: literal 400 JSON with keys, default-status JSON, dynamic status, `sendStatus`, redirect, `next(err)`, Next.js `NextResponse.json` with status; a non-literal body gives `keys: null` with its reason | `TestEntryResponses` |
| AC-3 | (a) A `fetch` with literal URL and object body, an `axios.post` with a template URL matching a parameterized route, a call through one resolved wrapper, a dynamic body (`fields: null`), a base URL from configuration (`path_suffix`), a JSX form; a call to another route is not listed | `TestEntryClientCalls` |
| AC-4 | Existing cross-tier XSS outcomes are byte-identical | existing `xss_cross_tier` tests |
| AC-5 | Request bytes unchanged; saved round trip; entry IDs unchanged on every fixture | `TestRequestIgnoresEntryUsage`, `TestSavedEntryUsage` |
| AC-6 | Packet carries `entry.usage`; guidance present in both installed copies | `TestScanPacketEntryUsage`, `TestInstallSourceNavigation` |
| AC-7 | Gates in the README pass | Run log |

## 9. Test strategy

Synthetic Express and Next.js fixtures with client modules, written inline with the existing `nextRepo` helper and
the Express helpers. One table per AC. AC-4 relies on the existing suite.

## 10. TDD entry point and execution sequence

First failing test: `TestEntryRequestFields`. Phases follow the three PRs: (c), then (b), then (a), each with its
presentation and packet rows.

```go
type EntryUsage struct {
	ClientCalls   *ClientCalls   `json:"client_calls,omitempty"`
	Responses     *ResponseExits `json:"responses,omitempty"`
	RequestFields []RequestField `json:"request_fields,omitempty"`
}
```

## 11. Definition of done

- [ ] AC-1 to AC-7 verified per PR; scope diff matches §5; run-log section complete; independent `[opus]` review PASS.

## 12. Open questions

None.

## 13. Run log protocol

`.zazz/ephemeral/remediation-evidence-run-log.md`, section "05 route usage".

## 14. Agent implementation prompt

```text
In the assigned worktree read AGENTS.md, README.md and 05-route-usage.md in
.zazz/specifications/scan/remediation-evidence/. Act as [opus] lead. Build (c), (b), (a) as three draft PRs.
Start with TestEntryRequestFields failing. Never execute target code. Delegate (c) only, to [sonnet] with an
explicit model; report an agent/role/model table. Append evidence to .zazz/ephemeral/remediation-evidence-run-log.md.
```

## 15. Implementation and review change log

No changes recorded.
