# Data layers: PHP

Shared notes for the cards that touch a store: [bind-values](bind-values.md),
[map-names-to-a-list](map-names-to-a-list.md), [build-structure-in-code](build-structure-in-code.md),
[copy-named-fields](copy-named-fields.md), [limit-records-to-the-caller](limit-records-to-the-caller.md) and
[remove-dynamic-code](remove-dynamic-code.md). The card says what must hold. This page says how each layer does it.

**First rule.** Find the data layer the project already uses and repair with it. Do not add a library or mix in a
second one. Hold work that needs an unauthorized dependency. Using an ORM does not make a query safe by itself: each
layer below has a raw form that brings the weakness back.

**What a rescan shows.** Code Scan has contracts for PDO, mysqli, SQLite3 and Doctrine DBAL and ORM queries, and
records any other call when SQL statement text reaches it as an argument. A query built with the Eloquent builder is
not recorded, and neither is an Eloquent `create` or `fill`. In those cases a rescan neither finds nor confirms the
repair; behavior tests decide.

Each note was checked against the version named in brackets, by a local run or the library's documentation or source.

## PDO

Safe: `prepare` with `?` or `:name`, then `execute` with the values [PHP 8.6, local]. A placeholder cannot name a
column: `ORDER BY ?` sorts by a constant.

```php
<?php
$stmt = $pdo->prepare('SELECT id FROM docs WHERE id = ? AND owner_id = ?');
$stmt->execute([$docId, $_SESSION['user_id']]);
```

Escape hatch: a value joined into the string given to `query`, `exec` or `prepare`. An array bound where a string
belongs is sent as the text `Array` with a warning, not refused; check the type first.

## mysqli

Safe: `prepare` with `?`, `bind_param`, then `execute` [PHP manual, documentation].

```php
<?php
$stmt = $mysqli->prepare('SELECT id FROM docs WHERE id = ? AND owner_id = ?');
$stmt->bind_param('ii', $docId, $userId);
$stmt->execute();
```

Escape hatch: `real_escape_string` adds no quotes, so an escaped value placed outside quotes stays open. With the
`NO_BACKSLASH_ESCAPES` mode only `'` is escaped, so a value inside double quotes stays open as well.

## Doctrine DBAL

Safe: `executeQuery($sql, $params)`, and query-builder values through `setParameter` or `createNamedParameter`
[doctrine/dbal 3.10.7 source; 4.2 documentation]. The documentation treats the rest of the query builder as unsafe
for outside input, apart from `setFirstResult` and `setMaxResults`.

```php
<?php
$qb->select('d.id')->from('docs', 'd')
    ->where('d.owner_id = ' . $qb->createNamedParameter($userId))
    ->andWhere('d.id = ' . $qb->createNamedParameter($docId));
```

Escape hatches: a value joined into `where`, `orderBy` or `select`; `orderBy` places its argument in the statement as
written. The table name and the array keys given to `insert`, `update` and `delete` are not escaped, so a request
array passed there chooses columns.

## Doctrine ORM

Safe: DQL with `:name` or `?1` parameters set through `setParameter` [Doctrine DBAL 4.2 security documentation, which
covers DQL].

```php
<?php
$query = $em->createQuery('SELECT d FROM App\Entity\Doc d WHERE d.id = :id AND d.owner = :owner');
$query->setParameter('id', $docId)->setParameter('owner', $user);
```

Escape hatch: a value joined into the DQL text. DQL is not safe against outside input on its own.

## Eloquent and the Laravel query builder

Safe: `where('column', $value)` and raw methods with a bindings array, such as `whereRaw('price > ?', [$min])`
[Laravel 12, documentation]. `$fillable` limits `create`, `fill` and a model's own
`update`; other names are discarded.

```php
<?php
$doc = Doc::where('id', $docId)->where('owner_id', $request->user()->id)->firstOrFail();
```

Escape hatches: a value joined into `DB::raw`, `whereRaw`, `selectRaw` or `orderByRaw`. Column names are not bound,
so a request-chosen column, also in `orderBy`, reaches the statement. With `whereNot`, `whereNone`, `whereRelation` or
`wherePivot`, write the operator explicitly; without it a value such as `<>` can be read as the operator.
`$guarded = []` makes every attribute fillable, and `forceFill`, `forceCreate` and `Model::unguard()` go around
`$fillable`. A query's `update($array)`, such as `Doc::where(...)->update($request->all())`, never reads `$fillable`
and writes every column the array names.
