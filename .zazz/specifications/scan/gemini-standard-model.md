# Gemini is the standard decision model

## Capability and authorization

Examples, live checks and measurements use `gemini-decision-1`. Decided by the owner on 2026-12-16, after both models judged eleven applications
([comparison](../../learnings/detection-generalization/judge-model-comparison.md#eleven-applications-all-families-2026-12-16)).

## Behavior

1. The user guides, the README and `.env.sample` show Gemini first. OpenAI stays supported, and no provider is chosen without `--judge`.
2. The SSRF guidance of JavaScript, Python and PHP says that a host compared with another value of the same request is not restricted:

```js
if (new URL(url).host !== req.headers.host) return res.status(400).end()   // the caller sends both values: not Protected
await fetch(url)
```

3. Agents run the owner's live check with Gemini ([agent rules](../../../AGENTS.md#credentials-and-live-model-calls)).

## Not changed

Saved sample reports and measured numbers keep the name of the model that gave them. There is no fallback to another model.

## Acceptance

- [x] The sentence is in the SSRF guidance of every language (`TestSSRFGuidanceNamesValuesOfTheSameRequest`).
- [x] The SSRF sentence is the only cause of the changed report digests: with the old guidance the old digests hold.
- [x] A judged scan of `vuln-nextjs` gives Review for `pages/secure/ssrf.js` (Protected before) and Confirmed for `pages/vulnerable/ssrf.js`.
- [x] Of the 12 SSRF records of the eleven applications only that one changes.

## Known limit

The SSRF sentence was measured with JavaScript and Python. PHP has the same sentence, but no PHP check of a host was measured.

Gemini answers rightly that `routes/fileServer.ts` of Juice Shop stays in its folder. That its check of the file ending can be bypassed is a question
that Code Scan does not ask yet ([issue 274](https://github.com/zazzcode/zazzles/issues/274)).
