# A route-group closure is no handler

PHP route reader (`scan/internal/langphp`) · 2026-12-22. The project owner is the deliverable owner. One tracked
contract, one draft from `php-route-group-closure` to `stage`, human merge only. It sends no request to the decision
model. It changes PHP entries of routes known by their form only.

In this file `P/` stands for `scan/internal/langphp/`.

## 0. Capability

### Why we need this

The PHP reader of routes of any framework took a closure handed to a route-building call for the handler of a route,
when the call had a path with a slash and the routes inside the closure named no function of the project:

```php
Gate::scope('/', function (Builder $routes) {
    $routes->connect('/articles', ['target' => 'articles', 'do' => 'index']);
});
```

gave an entry `ANY /` whose handler is the closure. The reader already knew a group, but only by the routes inside
that it records, and it records none whose target is a name in text or an array. Then the
[06](06-middleware.md) span rule ("inside a class whose methods are entries, its marks only") dropped every other
registration line of a class that held such a closure. The session-14 held-out check found both in one application: four such
entries, and ten expected registration lines dropped beside them.

### What changes

One general rule beside the existing group rule: a closure is the body of a group when its body registers a route. A
call in its body registers a route when it is made on one of the closure's parameters, or on the object of the call
that gets the closure, does nothing with its result, and hands over a path text and after it a target: a function,
an array, a text or a closure. A closure handed to such a call that is a group body itself counts too (a group in a
group). Then the outer call gives no route. The routes inside are read as they are today, with the prefix the reader
already gives a group. A closure that registers nothing stays a handler. The JavaScript and Python readers have no
group callback rule of this kind, so the PHP reader's own group rule stays the one owner.

### Review model

One independent pull request against `stage`. No paid request; the lead runs the free 15-application parity.

## 1. Required reading

This file. [Tracing](../../standards/tracing.md), [general detection](../../standards/general-detection.md), the
[06](06-middleware.md) span rule (section 4), [testing evidence](../../standards/testing.md) and the PHP guide's
[routes of any framework](../../../docs/scan/php-support.md#routes-of-any-framework).

## 2. Invariants

- **No framework name in Go.** The rule reads the form of the code only.
- **A handler stays a handler.** A closure whose calls on its parameters do not hand over a path and a target, or use
  the result (`return $res->render(...)`), is a handler as before.
- **Nothing is lost.** A closure taken for a group keeps its dangerous calls as a function without a route.
- **Routes inside are read as before**, with the prefix of the existing group rule only.
- Request bytes, IDs and every other reader are unchanged.

## 3. Scope

| Change | Files | Purpose |
| --- | --- | --- |
| M | `P/general_routes.go` | `groupBody`, `registers` and `receiver` of the route reader; asked before a route with a closure is recorded |
| M | `P/general_routes_test.go` | Rows G.1 to G.5 and G.7 |
| M | `P/registrations_test.go` | Row G.6 |
| M | `docs/scan/php-support.md` | The rule and its limits under routes of any framework |
| N | this file; M `README.md` of this bundle, `.zazz/specifications/spec-index.md` | Contract, delivery row, index row |

**Not in scope** · Reading the routes inside such a group whose targets are names in text or arrays; a prefix rule
for groups beyond the existing one; the "positive sign" rule of 06 for lines on `$this` or a parameter.

## 4. Decisions

- **The proof is a registration on the group's own objects.** Its parameters (the router it gets) or the object of
  the call around it (`$app->group('/v1', function () use ($app) { $app->register('/a', [...]); })`). A call on
  another object proves nothing.
- **A path and a target, the result unused.** A path alone is a redirect (`$res->redirect('/b', 301)`) or a read; a
  used result is a response.
- **Asked only where a route would be recorded**, so other calls that get a closure cost no walk.
- **Not chosen.** A list of method names of route builders (`connect`, `resources`, `scope`): the warning sign of the
  owner rules.

## 5. Limits

- An arrow function is never a group body: it returns what its call gives, as a handler returns its response.
- A group whose calls hand over no path text with a slash and no group body (a route named only by a name) stays a
  handler, as today.
- A handler that hands a path and a target to its own parameter without using the result
  (`$res->render('/a.html', $data);`) is taken for a group; its dangerous calls are then found under the function.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| G.1 | A static group whose closure registers two routes with targets in arrays gives no route. | `TestGeneralRouteGroupBody/static_group_on_its_parameter` |
| G.2 | Nested groups give no route: a group in a group with a path, and one without a path. | `TestGeneralRouteGroupBody/nested_group`, `/group_in_a_group_without_a_path` |
| G.3 | A group whose closure registers on the object of the call around it gives no route. | `TestGeneralRouteGroupBody/group_on_the_object_of_the_call` |
| G.4 | A route inside a group that the reader records keeps its prefix. | `TestGeneralRouteGroupBody/group_with_a_read_route_keeps_its_prefix` |
| G.5 | A handler closure stays a route: it registers nothing, redirects, returns what its parameter gives, or registers on another object. | `TestGeneralRouteGroupBody/handler_*` |
| G.6 | A registration line beside a group body in a class is saved (the span rule no longer drops it). | `TestRegistrationsBesideAGroupBody` |
| G.7 | A group body's own dangerous call keeps a record under the function. | `TestGeneralRouteGroupBodyKeepsItsRecords` |
| G.D | The PHP guide states the rule and its limits. | Docs diff |
| G.P | The 15-application parity changes only PHP routes `ANY <path>` whose handler registers routes, and the registration rows beside them. | The lead's comparison in the pull request |
| G.G | Build, vet, tests, race on `P/`, format, diff check, mdlint and pr-size pass. | [Implementation gates](README.md#implementation-gates) |

## 7. Test strategy

Synthetic fixtures with an invented router (`Gate`, `Builder`, `connect`, `resources`); no sample name. Each of
G.1 to G.3, G.6 and G.7 fails on `stage`. Focused run: `go test ./scan/internal/langphp/ -count=1`.
