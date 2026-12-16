# Next.js: pages that are classes

## Capability and authorization

Fixes S16 of the [standalone fixes](detection-parity/standalone-fixes.md), ordered by the owner, under the [shared
contract](detection-parity/contract.md). Branch `scan-nextjs-class-pages`, one draft pull request to `stage`.

## Required reading

[Agent rules](../../../AGENTS.md#authorization-and-delivery), [scan design](../../standards/scan-design.md),
[testing](../../standards/testing.md) and the [Next.js guide](../../../docs/scan/nextjs-support.md).

## Problem

Older applications write a page as a class. It gave no entry, no record and no gap:

```jsx
export default class Page extends React.Component {
  static async getInitialProps({ query }) { return { html: query.html } }
  render() { return <div dangerouslySetInnerHTML={{ __html: this.props.html }} /> }
}
```

## Behavior

1. The default export is resolved to its class: written there, by name, by import, or as an argument of a call such as `withRouter(Page)`.
2. `getInitialProps` is a static method or field of that class, or of a class of the project that it extends. The entry is the same as for
   `Page.getInitialProps = ...`.
3. `render()` is read with `this.props` as the value that `getInitialProps` returns, and `this.method(...)` up to three calls deep.
4. Not read, with a gap on the entry: the function around the page (`unresolved_wrapper`), a class above that is not of the project and not
   from `react` (`unresolved_handler`), a `render` method in another file, and other values of `this`, such as `this.state`.
5. A class page without `getInitialProps` has no input of a request and gives no entry, as before.

No question, choice, protocol, saved field or status rule changes.

## Out of scope

`getInitialProps` of `_app` and `_document`: they give no entry, as a function or as a class.

## Tests

`next_class_pages_test.go` in `scan/internal/langjs`: each form with its record and gap, a class without request data, and a class above that is
not read.

## Results

- 13 saved applications against `stage`: no change. None has such a page.
- Paid, 4 requests with `gpt-6-luna`: raw HTML and a command with a value of the query are Confirmed. The page that cleans the value with DOMPurify
  is not. The page inside `withRouter` is not Confirmed while its wrapper is not read.
