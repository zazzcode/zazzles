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

One general rule of form beside the existing group rule. A closure is the body of a group only when every
statement of its body is an expression statement that is one chain of calls on one of the closure's own parameters,
with the result unused, and at least one of these calls registers a route: it hands over a path text and after it a
target (an array or a text that is no path), or a path text and after it a closure that is a group body by this same
rule (a group in a group). Then the outer call gives no route. Anything else in the body makes the closure a
handler, as on `stage`: an assignment, a condition, a loop, a `return`, an `echo`, a call of a function, a call on
`$this`, on a field, on a class or on the object of the call around it. The rule is asked only when the outer call
names no HTTP verb and no route: a call with a verb is a route. The routes inside are read as they are today, with
the prefix the reader already gives a group. The JavaScript and Python readers have no group callback rule of this
kind, so the PHP reader's own group rule stays the one owner.

### Review model

One independent pull request against `stage`. No paid request; the lead runs the free 15-application parity.

## 1. Required reading

This file. [Tracing](../../standards/tracing.md), [general detection](../../standards/general-detection.md), the
[06](06-middleware.md) span rule (section 4), [testing evidence](../../standards/testing.md) and the PHP guide's
[routes of any framework](../../../docs/scan/php-support.md#routes-of-any-framework).

## 2. Invariants

- **No framework name in Go.** The rule reads the form of the code only.
- **A handler stays a handler.** A closure handed to a call that names a verb or a route is a handler. So is every
  closure whose body holds one statement that is no chain of calls on its own parameters with the result unused
  (`$id = $req->id;`, `exec(...)`, `return $res->render(...)`, `Gate::render(...)`, `$this->app->render(...)`), or
  whose calls on its parameters hand over no path and target. The one exception is limit 3.
- **Nothing is lost.** A closure taken for a group keeps its dangerous calls as a function without a route.
- **Routes inside are read as before**, with the prefix of the existing group rule only.
- Request bytes, IDs and every other reader are unchanged.

## 3. Scope

| Change | Files | Purpose |
| --- | --- | --- |
| M | `P/general_routes.go` | `groupBody` and `registers` of the route reader; asked before a route without a verb and with a closure is recorded |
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
- **One rule of form, no search for reads.** A group body is made only of calls on the router it gets as a
  parameter, each call by a plain name, and their arguments are fixed values. The rule lists what an argument
  may be, not the ways to read: texts without a variable in them, numbers, `true`, `false`, `null`, arrays of
  these, names of constants and classes, class constants, these joined or negated, values the closure took with
  `use` (by value or by reference), and a closure handed over whose own `use` takes only such values. Anything
  else (a variable, a field, a call, `new`, `include`, `yield`, a command, an arrow function) leaves the closure a
  handler, so a new way of reading needs no new rule. Review pass 3: a list of the ways to read (variable, call,
  `new`, command) missed a closure handed over that takes the handler's parameter, `include` and `yield`. Review
  passes 1 and 2: a rule that looked for what a handler reads ("a group body
  tells, a handler reads") needed every way to read an object (a field, `self`, a closure inside, another spelling
  of a class, `compact`), and each pass found one more. That is the warning sign of the owner rules, so the
  search for reads is gone.
- **The proof is on the closure's own parameters only.** A registration on the object of the call around it
  (`$app->group('/v1', function () use ($app) { $app->register('/a', [...]); })`), on `$this`, on a field or on a
  class is no proof: a handler makes the same calls on the same objects. Such groups stay `ANY <path>` as on
  `stage` (limit 2).
- **A path and a target, the result unused.** A path alone is a redirect (`$res->redirect('/b', 301)`) or a read; a
  used result is a response. The target is an array or a text that is no path. A closure counts only after a path
  and only when it is a group body itself (`$res->stream(function ($out) { ... })` is no registration). A function
  beside a path is a route that the reader records, so the existing group rule already owns that case.
- **Asked only where a route would be recorded**, so other calls that get a closure cost no walk.
- **Not chosen.** A list of method names of route builders (`connect`, `resources`, `scope`), or of response
  calls that are no registration (`render`, `setCookie`, `download`): the warning sign of the owner rules.

## 5. Limits

1. An arrow function is never a group body: it has no statements and returns what its call gives, as a handler
   returns its response.
2. A group body stays a handler `ANY <path>`, as on `stage`, when:
   - its calls hand over no path text with a slash (a route named only by a name), or a path or a target that is
     built (`'/' . $name`, `['target' => 'x'] + $opts`);
   - its body holds any other statement: a kept result (`$x = $r->connect(...)`), a condition, a loop, a call of a
     function (`more_routes($r);`);
   - an argument of a call in its body is no fixed value (section 4): `new` (`$r->registerMiddleware('csrf', new
     Csrf([...]))`, the most common set-up form), `self::T` or `static::T`, a heredoc, a cast, a choice between
     constants, `$this` or its own parameter as a value;
   - it registers on something that is no parameter of its own: the object of the call around it
     (`function () use ($app) { $app->register(...); }`), `$this`, a field (`$this->router`, `$app->router`), a
     class (`Gate::connect(...)`);
   - its only registration is a group whose call has no path (`$r->resources('articles', function ($r) { ... })`);
   - the call around it names a route (`$app->route('/v1', function ($r) { ... })`);
   - in general: whenever the body is not made only of chains of calls by plain names on its own parameters with
     fixed values as arguments (section 4), or is not given as a closure (a body given by name, `'routes'` or
     `[$this, 'routes']`). The cases above are examples of this rule, not a list to extend.
3. A handler is taken for a group body when all of this holds: the call that gets it names no verb the reader
   can read and no route (a verb given by a constant, `$app->map([Request::METHOD_GET], '/a', ...)`, or a word the
   reader does not know, `$app->all('/a', ...)`, counts as none; any call: a method, a function, `new`); its body is made only of chains of calls on its own parameters, with
   the results unused; and one of these calls hands over a path text and after it an array or a text that is no
   path, or a closure that is such a body itself. The parameter can be any object the closure gets: a response
   (`Gate::register('/a', function ($res) { $res->render('/a.html', ['d' => 1]); })`, a cookie with a path and a
   domain), a logger (`function ($log) { $log->info('/a', ['ip' => 1]); }`), a validator
   (`$req->validate('/rules', ['d' => 'required'])`), and every argument is a fixed value (section 4): a text,
   a number, an array of these, a constant, or a value the closure took with `use` as a whole
   (`function ($res) use ($d) { $res->render('/a.html', ['d' => $d]); }`). Such a body makes no dangerous call
   in its own lines; one it reaches through a method of the project called on its parameter is kept under
   `function (no name)`, where `stage` had it under the route. One statement of another kind keeps
   the route, and so does an argument that is no fixed value (`$req->id`, `$_GET['d']`, `exec(...)`,
   `Input::get('d')`, `new Clock()`, `include 'x.php'`, `yield`, an arrow function, a closure that takes a
   parameter with `use`), a call by a variable name (`$res->$m(...)`), or a variable after the path
   (`$res->render('/a.html', $data)`).
   A handler taken for a group body inside a group makes that group a group too, so neither gives a route
   (`$app->group('/v1', function () use ($app) { $app->register('/a', function ($res) { $res->render(...); }); })`
   gives none, where `stage` gave `ANY /v1/a`); the handler's records are under the function. Review pass 4: before
   this, the group around it became a route `ANY /v1`, which `stage` never gave.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| G.1 | A static group whose closure registers two routes with targets in arrays gives no route. | `TestGeneralRouteGroupBody/static_group_on_its_parameter` |
| G.2 | A group that holds a group with a path gives no route. | `TestGeneralRouteGroupBody/nested_group` |
| G.3 | NO, LIMIT: a group whose closure registers on the object of the call around it stays `ANY <path>`, as on `stage`. | `TestGeneralRouteGroupBodyLimits/group_on_the_object_of_the_call` |
| G.4 | A route inside a group that the reader records keeps its prefix. | `TestGeneralRouteGroupBody/group_with_a_read_route_keeps_its_prefix` |
| G.5 | A handler closure stays a route: its body holds a statement that is no call on its own parameters (an assignment, a condition, a `return`, an `echo`, a call of a function, a call on a field, a class, `self`, `$this` or a variable taken over), or its calls on its parameters hand over no path and target. | `TestGeneralRouteGroupBody/handler_*` |
| G.6 | A registration line beside a group body in a class is saved (the span rule no longer drops it). | `TestRegistrationsBesideAGroupBody` |
| G.7 | A group body's arguments read nothing; a closure handed over in it keeps the records of its dangerous calls under the function. | `TestGeneralRouteGroupBodyKeepsItsRecords` |
| G.8 | A call that names a verb or a route is a route, whatever its closure calls. The two rows whose closure is made only of a call on its parameter fail without the rule "only a call without a verb is asked". | `TestGeneralRouteGroupBody/verb*`, `/word_for_a_route*` |
| G.9 | NO, LIMIT: each form of limits 1 to 3 has the stated result. | `TestGeneralRouteGroupBodyLimits` |
| G.D | The PHP guide states the rule and its limits. | Docs diff |
| G.P | The 15-application parity changes only PHP routes `ANY <path>` whose handler registers routes, and the registration rows beside them. | The lead's comparison in the pull request |
| G.G | Build, vet, tests, race on `P/`, format, diff check, mdlint and pr-size pass. | [Implementation gates](README.md#implementation-gates) |

## 7. Test strategy

Synthetic fixtures with an invented router (`Gate`, `Builder`, `connect`, `resources`); no sample name. Each of
G.1, G.2, G.6 and G.7 fails on `stage`. The rows of G.5 and G.8 are routes on `stage` and stay routes. Focused run: `go test ./scan/internal/langphp/ -count=1`.
