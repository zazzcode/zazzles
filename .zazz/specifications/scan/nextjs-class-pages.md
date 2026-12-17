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

1. **The component of a page** is found from the default export: a function or class written there, by name, by import, re-exported from another
   file, behind a decorator, or as the one component among the arguments of a call such as `withRouter(Page)`.
2. **`getInitialProps`** is a static method or field of that class, or of a class of the project that it extends. The first class that has the
   name decides. Otherwise it is an assignment `Page.getInitialProps = ...` in the file of the page or of the component.
3. **`render()`** is read with `this.props` as the returned value. `this.method(...)` is followed like every other function of the project, with the
   same limits on depth and number.
4. **Code around the component that is not read** leaves the gap `unresolved_wrapper`: a wrapper, a decorator, a class above that is not of the
   project. The model is asked and an unsafe answer stands, but the result is never Protected, as in [rule 5 and 8 of the general
   routes](general-node-routes.md#behavior). This holds for function pages too.
5. **One gap for the rest of `this`:** when `render`, one of its methods or `getInitialProps` uses `this` or `super` for anything but `this.props` and
   methods that are read, the entry has the gap `unknown_value` once. There is no list of such uses. Examples: `this.state`, `const self = this`.
6. **A component or `render` method in another file** than the data function leaves `unresolved_handler`.
7. A page without a function that gets request data gives no entry, as before. When its class extends one that is not read, it gives the entry
   with `unresolved_handler`.

No question, choice, protocol, saved field or status rule changes. This stands on the pull request of the general routes, which has the rule for
`unresolved_wrapper`.

## Out of scope

- `getInitialProps` of `_app` and `_document` ([issue 270](https://github.com/zazzcode/zazzles/issues/270)).
- A `getInitialProps` that a wrapper adds to the page, `withAuth(Page)`: no entry and no gap.

## Tests

`next_class_pages_test.go` in `scan/internal/langjs`: each form with its record and gap, pages that stand in another file, a method that the page
replaces, the limit on methods, a class without request data, and a class above that is not read.

## Results

- The rebuilt reader also ends a crash that `stage` has: `export { default } from '../views/Page'` with a component far down in its file ended
  the whole scan.
- 13 saved applications: no change. None has such a page.
- Paid, 8 requests with `gpt-6-luna` (4 for each build): raw HTML and a command with a value of the query are Confirmed. The page that cleans the
  value with DOMPurify is not. For the page inside `withRouter`, the model did not confirm the raw HTML; it is shown as Poor Practice.
