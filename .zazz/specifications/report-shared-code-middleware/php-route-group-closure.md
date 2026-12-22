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

One general rule beside the existing group rule: a closure is the body of a group when it only tells its objects
what to do and one of these calls registers a route. Its objects are its parameters and the object of the call that
gets the closure. It only tells them when every use of them in its body is a call whose result is not used. Such a
call registers a route when it hands over a path text and after it an array or a text that is no path, or a closure
that is a group body itself (a group in a group). Then the outer call gives no route. The rule is asked only when
the outer call names no HTTP verb and no route: a call with a verb is a route. The routes inside are read as they
are today, with the prefix the reader already gives a group. A closure that registers nothing, or that reads from
its objects, stays a handler. The JavaScript and Python readers have no group callback rule of this kind, so the
PHP reader's own group rule stays the one owner.

### Review model

One independent pull request against `stage`. No paid request; the lead runs the free 15-application parity.

## 1. Required reading

This file. [Tracing](../../standards/tracing.md), [general detection](../../standards/general-detection.md), the
[06](06-middleware.md) span rule (section 4), [testing evidence](../../standards/testing.md) and the PHP guide's
[routes of any framework](../../../docs/scan/php-support.md#routes-of-any-framework).

## 2. Invariants

- **No framework name in Go.** The rule reads the form of the code only.
- **A handler stays a handler.** A closure handed to a call that names a verb or a route is a handler. So is a
  closure that reads from its objects (`$req->d`, `check($req)`), that uses the result (`return $res->render(...)`),
  or whose calls on its objects hand over no path and target. The one exception is limit 3.
- **Nothing is lost.** A closure taken for a group keeps its dangerous calls as a function without a route.
- **Routes inside are read as before**, with the prefix of the existing group rule only.
- Request bytes, IDs and every other reader are unchanged.

## 3. Scope

| Change | Files | Purpose |
| --- | --- | --- |
| M | `P/general_routes.go` | `groupBody`, `registers` and `phpCallObject` of the route reader; asked before a route without a verb and with a closure is recorded |
| M | `P/general_routes_test.go` | Rows G.1 to G.5, G.7 to G.9 |
| M | `P/registrations_test.go` | Row G.6 |
| M | `docs/scan/php-support.md` | The rule and its limits under routes of any framework |
| N | this file; M `README.md` of this bundle, `.zazz/specifications/spec-index.md` | Contract, delivery row, index row |

**Not in scope** · Reading the routes inside such a group whose targets are names in text or arrays; a prefix rule
for groups beyond the existing one; the "positive sign" rule of 06 for lines on `$this` or a parameter.

## 4. Decisions

- **Only a call without a verb is asked.** A call that names an HTTP verb (by its name, in the text of the path, in
  an argument or in its chain) or a route (`route`, `any`, `match`, `addRoute`, the words the reader already knows)
  registers a route, so its closure is the handler. Review pass 1: without this, ordinary response calls in a
  handler (`$res->setCookie(..., '/', 'example.com')`, `$res->download('/f.pdf', 'f.pdf')`) took the route away.
- **A group body tells, a handler reads.** A group body calls its router and uses nothing it gets back. A handler
  reads its request: a property, a result, or the object itself as a value handed on. One read makes the closure a
  handler. A function inside has variables of its own; what a closure inside takes over (`use ($req)`) and what an
  arrow function inside names is a read. This is one rule about every use, not a list of response calls.
- **The proof is a registration on the group's own objects.** Its parameters (the router it gets) or the object of
  the call around it (`$app->group('/v1', function () use ($app) { $app->register('/a', [...]); })`). A call on
  another object proves nothing.
- **A path and a target, the result unused.** A path alone is a redirect (`$res->redirect('/b', 301)`) or a read; a
  used result is a response. The target is an array or a text that is no path. A function or a closure beside a
  path is a route that the reader records, so the existing group rule already owns that case.
- **Asked only where a route would be recorded**, so other calls that get a closure cost no walk.
- **Not chosen.** A list of method names of route builders (`connect`, `resources`, `scope`), or of response
  calls that are no registration (`render`, `setCookie`, `download`): the warning sign of the owner rules.

## 5. Limits

1. An arrow function is never a group body: it returns what its call gives, as a handler returns its response.
2. A group body stays a handler `ANY <path>`, as today, when its calls hand over no path text with a slash and no
   group body (a route named only by a name, or a path that is built: `'/' . $name`), when it keeps a result
   (`$x = $r->connect(...)`), when it reads from its objects or hands them on (`more_routes($r)`), or when the call
   around it names a route (`$app->route('/v1', function ($r) { ... })`).
3. A handler is taken for a group body when all of this holds: the call that gets it names no verb and no route;
   it reads nothing from its parameters and nothing from the object of the call around it; and a call on one of
   them hands over a path text and after it an array or a text that is no path, without using the result. Examples:
   `Gate::register('/a', function ($res) { $res->render('/a.html', ['d' => 1]); })`,
   `Gate::register('/a', function () { Gate::render('/a.php', ['d' => 1]); })`, a cookie with a path and a domain.
   Its dangerous calls are then found under the function, without the route. A variable after the path
   (`$res->render('/a.html', $data)`) is no target, so that closure stays a handler.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| G.1 | A static group whose closure registers two routes with targets in arrays gives no route. | `TestGeneralRouteGroupBody/static_group_on_its_parameter` |
| G.2 | Nested groups give no route: a group in a group with a path, and one without a path. | `TestGeneralRouteGroupBody/nested_group`, `/group_in_a_group_without_a_path` |
| G.3 | A group whose closure registers on the object of the call around it gives no route. | `TestGeneralRouteGroupBody/group_on_the_object_of_the_call` |
| G.4 | A route inside a group that the reader records keeps its prefix. | `TestGeneralRouteGroupBody/group_with_a_read_route_keeps_its_prefix` |
| G.5 | A handler closure stays a route: it registers nothing, redirects, returns what its parameter gives, registers on another object, reads from its objects, or has a registration only in a function inside. | `TestGeneralRouteGroupBody/handler_*` |
| G.6 | A registration line beside a group body in a class is saved (the span rule no longer drops it). | `TestRegistrationsBesideAGroupBody` |
| G.7 | A group body's own dangerous call keeps a record under the function. | `TestGeneralRouteGroupBodyKeepsItsRecords` |
| G.8 | A call that names a verb or a route is a route, whatever its closure calls. Each case fails without the rule "only a call without a verb is asked". | `TestGeneralRouteGroupBody/verb*`, `/word_for_a_route` |
| G.9 | NO, LIMIT: each form of limits 1 to 3 has the stated result. | `TestGeneralRouteGroupBodyLimits` |
| G.D | The PHP guide states the rule and its limits. | Docs diff |
| G.P | The 15-application parity changes only PHP routes `ANY <path>` whose handler registers routes, and the registration rows beside them. | The lead's comparison in the pull request |
| G.G | Build, vet, tests, race on `P/`, format, diff check, mdlint and pr-size pass. | [Implementation gates](README.md#implementation-gates) |

## 7. Test strategy

Synthetic fixtures with an invented router (`Gate`, `Builder`, `connect`, `resources`); no sample name. Each of
G.1 to G.3, G.6 and G.7 fails on `stage`. The rows of G.5 and G.8 are routes on `stage` and stay routes. Focused run: `go test ./scan/internal/langphp/ -count=1`.
