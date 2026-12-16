# 07 Bindings, parts and objects

Branch `scan-bindings-and-objects`, base `scan-function-values`. Package 1, wave 4, third. Patterns 4, 5 and 6.
Parent: [package 1](README.md) · [shared contract](../contract.md)

## 1. Capability

A request value keeps its way when the code stores it in a field, a list or an object, takes it apart again, or calls a method of an object that the code
created. The same form gives the same result in JavaScript, TypeScript, Python and PHP.

## 2. Why

`o["c"] = value` is lost in Python without a word. Renamed and rest names are lost in JavaScript, `[$a, $b] = …` in PHP, and methods of the project's
own classes in JavaScript and Python ([patterns 4 to 6](../01-patterns.md#4-a-value-written-into-a-part)). Service and repository classes are the usual
structure of larger applications, so whole layers are unread.

## 3. Required reading

[Shared contract](../contract.md) · [06](06-functions-and-elements.md) · the learnings on database package operations in the
[learnings index](../../../../learnings/detection-generalization/README.md): binding a renamed property in the main flow changed judged requests. Code:
`langjs/flow.go:143-208,578-700,822-860,1406-1448,1519-1578`, `langjs/package_origin_flow.go` (`noteStoreAlias`), `langjs/modules.go:397-441`;
`langpy/values.go:149-168,210-316`, `langpy/calls.go:108-111,251-310`; `langphp/values.go`, `langphp/assignments.go`, `langphp/class_index.go`,
`langphp/calls.go:666-725,766-817` (the model to follow for objects).

## 4. Behavior

### 4.1 Places

A **place** is a name followed by fields: `o`, `o.a`, `o["a"]`, `o[i]`, `this.a`, `self.a`, `$o->a`.

- **Write**: the field gets the value; the whole gets the dependencies in addition, as `withField` does in JavaScript (`langjs/flow.go:1435-1448`). An index or a key that is
  not a literal writes the field `[]`, "some element".
- **Read**: what today's reading gives, joined with the field if it is known, and with `[]` if a write with an unknown key happened. A read never gives less than today: a field that the code overwrote with a constant still carries the sources that today's reading gives ([contract, rule 1.2](../contract.md#1-invariants)).
- A write through an unknown key never removes what is known about other fields.
- **Methods that write into their receiver**, as the language defines them: `push unshift splice fill set add` and `Object.assign(target, …)`; `append extend insert update
  setdefault add`; `array_push array_unshift` and `$a[] =`. The argument joins the element `[]` or, for a key and value, the field.
- **Two names for one object**: `b = o` copies the value today. A write through `b` then does not reach `o`. This change adds one step: a name assigned directly from another
  name shares its place until one of them is assigned again. In PHP this holds for objects only, because arrays are copied by the language.

### 4.2 Taking apart

| Form | JavaScript | Python | PHP |
| --- | --- | --- | --- |
| Same name, renamed, with a default, nested | `{ a }`, `{ a: b = 'x' }`, `{ a: { b } }` | does not exist for mappings outside `match` | `['a' => $b] = $v` |
| By position, with a rest | `[a, , b]`, `[a, ...r]` | `a, *r = v`, `(a, (b, c)) = v` | `[$a, , $b] = $v`, `list($a) = $v` |
| Rest of the fields | `{ a, ...r }` | does not exist | does not exist |
| In an expression | `({ a } = v)` | `(a := v)` | `[$a] = $v` inside an `if` |
| In a parameter list | all of the above, and `(...args)` | `*args`, `**kwargs`, keyword arguments | `...$args`, named arguments |

- A bound name gets the known field or element; if unknown, the dependencies of the whole. A default joins.
- A rest gets everything except the fields that are named beside it.
- A computed name in a pattern gives all dependencies and the gap of today.
- The special path for database operations (`noteStoreAlias`) is removed, because the main flow now binds these names. The gap `unsupported_binding` stays on the records that have it, also where the name is now bound: this change adds sources and takes no uncertainty away. [08](08-standard-operations.md) removes the gap for the forms that the language defines.
- `req['query']['h']` is the same source as `req.query.h`.

### 4.3 Objects that the code creates

- `new C(args)` in JavaScript, `C(args)` in Python, when `C` is one class of the project. PHP has this.
- The constructor runs as a helper; its writes to `this` or `self` are fields of the object. Class fields with a value count as writes before it.
- A method call finds the method in the class, then in its superclasses inside the project, up to eight levels, and runs as a helper with the object as receiver. Its writes to fields
  reach the object of the caller.
- An object created at module level and used in a handler, the usual service object, runs its constructor once with the values of the module. Request values never enter it: a write during one
  request is not visible to another entry. That stays a stated limit.
- The **value of a method call** that is followed for the first time stays what it is today, with the sources that the method returns added. Records inside the method and writes to fields are new.
- Entering a constructor or a method that today's walk does not enter is new following: only inside a followed region of [03](03-work-budget.md), while the allowance lasts; otherwise the stop `work_limit`.
- **No target**: two classes that may be meant, a class from a package, a method that is replaced at run time, a decorator on the method that is not from the language, or a computed method name. The call
  stays unresolved and leaves the stop record `unresolved_method`.
- Getters, setters and Python properties run as methods without arguments.
- Where the object is created by a project function, that function is followed and its result carries the object.

### 4.4 When unsure

An unread write may hide a check, or add a source. Therefore any unresolved method call on an object that holds request data marks all its fields as `unknown` and keeps their
dependencies, as PHP does with `propsUnknown` (`langphp/calls.go:741-745`).

## 5. Cost and bounds

| Walk | Cost | Bound | At the bound |
| --- | --- | --- | --- |
| Fields of one value | one step for each field copied | 64 fields at one level, 8 levels | later fields join `[]` |
| Constructor and methods | as helpers | the allowance, depth 8, call limit | stop record |
| Superclasses | one look-up for each level | 8 levels | unresolved |
| Shared places | one map for each function | names of the function | none |

Copying: a write copies the map on its way only, not the sibling fields. The last JavaScript fix went from one second to two minutes by copying members into members; a step test with 8 levels of 8
fields guards that. More requests for a typical application: 0 to 15, because service classes become readable.

## 6. Code places

`langjs/bindings.go`, `langjs/instances.go` (new), `flow.go`, `package_origin_flow.go` (alias path removed), `call_index.go`; `langpy/places.go`,
`langpy/instances.go` (new), `values.go`, `calls.go`; `langphp/assignments.go`, `langphp/calls.go` (patterns and variadics). Neutral helpers for field maps go to
`parse/places.go` if at least two languages use them unchanged.

## 7. Tests

Three languages, with command, SQL text and a file read; a form that does not exist is listed in 4.2.

| Form | Case |
| --- | --- |
| Literal key, variable key, nested key, index, append, then read of the same and of another key | vulnerable; other literal key: safe |
| Constant written over the request value before use; in one branch only | today's result, no new source; vulnerable |
| Each form of 4.2 in a statement, an expression and a parameter list | vulnerable |
| Rest without the dangerous field | safe |
| Value held in the constructor; passed to the method; set by a setter; inherited method; method that overrides | vulnerable |
| Service object at module level whose method gets the request value | vulnerable |
| Two classes with the same name in two files; class from an invented package; method replaced by assignment | stop record, broad fallback |
| `self`/`this` passed to a project function; object returned by a factory function | vulnerable |
| An object field checked in one method and used in another | unclear: Review |
| Steps: 8 × 8 fields; 10, 20, 40 writes to one object; a class with 40 methods that call each other | within the contract |

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Rows of patterns 4 to 6 have no `now` | `TestParity` |
| AC-2 | No record is lost. A changed record gains sources and keeps its gaps | Test with the change off and on, `recorddiff` |
| AC-3 | A field overwritten with a constant on every path gains no new source and keeps the sources of today's reading | Package tests, test with the change off and on |
| AC-4 | The alias path is gone; its records are equal | `recorddiff` |
| AC-5 | Steps, times and sizes of the contract hold; the allowance of 03 is not used up on any saved application | Step tests, offline comparison |

## 9. Measurement

Judged records whose request changes are sent before and after, plus the new ones: at most 120 requests. Standard pass rule. Above the cap, the sample rule of the [contract](../contract.md#5-measurement-with-the-model) applies.

## 10. Documents

The flow parts of the [analysis guide](../../../../../docs/scan/analysis/README.md), the Python and PHP support pages, and the limitations text in `langjs/analysis.go:87-92`.

## 11. What stays specific, and why

Nothing is added. One database-only special path in JavaScript goes away. A class from a package stays unresolved here; its operations are the subject of
[12](../package-2-records-and-access/12-operation-names.md) and [15](../package-2-records-and-access/15-record-operations.md).

## 12. Out of scope

Prototype changes, proxies, metaclasses, `__getattr__`, PHP magic methods beyond today, state that lives from one request to the next.

## 13. Size

About 34 counted files. Split if it passes 50: 4.1 and 4.2 first, 4.3 second.

## 14. Change log

- 2026-12-15 · Drafted.
- 2026-12-15 · Review 1: a read never gives less than today; constructors and methods spend from the reserve; base is 06b.
