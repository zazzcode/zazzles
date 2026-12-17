# Common forms of Python web code

## Capability and authorization

Templates, SQL and logs of Python web code are found in the forms that real applications use, without code for one framework. The owner asked on
2026-12-16 for 80% of the weaknesses in each framework, extra attention for Python, and at most 25% more scan time. The Django sample
`vuln-django-play-plus` holds an answer key; on it, 31 of the 79 weaknesses of the kinds that Python Code Scan reads were found.

## Required reading

[Agent rules](../../../AGENTS.md#authorization-and-delivery), [general detection](../../standards/general-detection.md), [scan design](../../standards/scan-design.md),
[operations known by their name](operations-known-by-name.md), [functions called from outside](functions-called-from-outside.md), [testing](../../standards/testing.md).

## Problem

```python
return render(request, 'polls/search.html', {'q': q})   # {% autoescape off %}{{ q }}: nothing, only Flask's render_template was read
cursor.execute(request.GET['sql'])                       # nothing: the text holds no SQL of its own
logger.info('sign-in %s', request.POST.dict())           # nothing: request.POST was a field named POST
```

## Behavior

1. **A template that a call names.** A call that names a template file of the project in a text argument, by position or as the keyword
   `template_name`, `name` or `template`, and hands values over as keywords or in a dictionary, renders that file. The template's names are the
   keywords and the fields of each dictionary handed over, by position or by keyword (`render(request, 'x.html', context={'q': q})`,
   `TemplateResponse(request=request, name='t.html', context={'q': q})`). The file is looked up in the folders named `templates` beside the
   modules and above them. Django's `render`, FastAPI's `TemplateResponse` and others are read so; no framework is named. The template is read
   by name only when every value handed over is a name, a literal or a dictionary; a call (`build(request)`), `dict(...)`, a splat (`**ctx`,
   `{**extra}`) or a name whose value is not known (`ctx = pkg.make(request.GET)`) has fields that are not known, and the call keeps its data on
   its way, as a call that is not read. Data handed over that no read output writes goes on the same way: a name that no read output uses
   (written only in an `{% include %}`, a parent's own output, a loop or a `with`), a value without fields (`ctx = dict(q=...)`) and a
   dictionary with a key that is not a literal. A dictionary that is merged into the template's names (a positional or `context=` dictionary, and a keyword value that is a dictionary) counts as used through its fields; any other value with data that no read output uses goes on, also a list of dictionaries or a nested dictionary. A template settles data only when it is read whole: every tag writes nothing and pulls in no other text (`block`, `extends` of a parent read whole, up to 4 levels, `autoescape`, `comment`, `load`, `csrf_token`, `if`/`elif`/`else`), every output is a field with filters whose arguments are literals, and no parent's own output writes a value handed over. Any other tag (an include, a loop, a `with`) or output makes every value with data go on as unknown, beside the records of the outputs that were read; a tag that is not known, a second `extends`, and a `{# #}` comment that holds `{%` or `{{` count as not whole, so no list of tags that write is needed and the work stays linear. A call of a function of the project is followed instead, and a
   template name that the function gets as a constant is read where it renders. A name from a table of constants (rule 5) is each of its
   values, up to 8: every template is read, or, when one is no template that can be read, none.
2. **Escaping decides at the output.** `{% autoescape off %}` and `on` are read like `false` and `true`; every tag and output is read without
   Jinja's whitespace control (`{%- autoescape false -%}`, `{{- q -}}`). In a template of rule 1, an output that
   escapes in HTML text or a quoted attribute, with no value marked as markup, gets no record: it is settled where it is written. Other outputs
   keep their records; Flask's `render_template` keeps a record of an escaped output too. The output decides only when the value's own way was
   read: a `work_limit`, `dependency_limit` or `transfer_limit` on the value (a function past the limit of followed calls) leaves it unknown;
   limits of the function elsewhere do not. A value is marked as markup by `markupsafe.Markup`, Django's `mark_safe`, `SafeString` and the
   `safe` filter, and by a call that is not read whose last name is `Markup`, `mark_safe`, `SafeString` or `SafeText`, the names under which
   packages give the wrapper (`flask.Markup`, `jinja2.Markup`, `django.utils.html.mark_safe`). A template that extends others is read when
   they can be read, up to 4 levels, and none changes escaping; the output is then where the parents place its block (`{% block name %}`),
   and its context is that of the place followed by the block's text before it. An output in no block, a block that no parent places, or a
   parent that cannot be read leaves its escaping unknown. Code of the project that sets `autoescape` to `False` (`'autoescape': False`,
   `autoescape=False`) makes the escaping of every template unknown.
3. **SQL known by the name of the call.** Text from outside without a statement of its own is SQL when every word of the call's name is a database
   word and one of them is `raw` or `execute` (`cursor.execute(q)`, `objects.raw(q)`, `RawSQL(q)`), or when it is a `where`, `select`,
   `order_by`, `having` or `group_by` part of a query, or a `tables` part whose text compares or orders. The record has the contract
   `sql-text-v1` and the gap `operation_from_name`. When a call gets SQL text and has the text record, a call known by its name in the function
   it calls, with the same data, gets no record of its own (`fetch_all(sql)` and its `cursor.execute(sql)`). Only data in the SQL text of the
   text record counts: a value that the call binds as a parameter (`run('… = %s', q)` with `cursor.execute(q)` inside) keeps the inner record.
   The same data is the same path: the inner record's path goes on from a path of the SQL text (the same source, field and steps). Another
   field of the same request is other data (`run("… '" + request.GET['a'] + "'", request.GET['b'])`), also in Django, where every field has
   the source `request`.
4. **Whole parts of a request.** In a route of a framework found by its form, `request.POST`, `GET`, `form`, `data`, `body`, `json`, `args`,
   `query`, `query_params`, `params`, `query_string`, `headers`, `META`, `environ` and `cookies` are the whole part when that attribute is the
   last step that selects a field (`request.POST`, `request.POST.dict()`). Logging one is logging every field of it. `request.POST['data']` and
   `request.POST.get('data')` are one field.
5. **Tables of constants.** `TABLE.get(key, 'default')` and `TABLE[key]` on a dictionary of the module whose values are all constants give a
   constant when the table is only read: every use of its name in every module of the scan (`TABLE`, `module.TABLE`, an imported name) is the
   definition, an import, `TABLE[key]` that is no target of an assignment, augmented assignment, `for`, `with` or `del`, `TABLE.get(...)` or
   `key in TABLE`; and no module that sees it uses `globals()`, `vars()`, `__dict__`, `setattr`, `getattr` or the name in a text. Any other use
   keeps the request data; no list of the ways to change a table is kept. The key is still read, so a call in it keeps its own records. This is
   a fact of the code, not a judgment of the check. The value is no single constant: when the values differ it has no literal text, only the
   list of them (up to 8), which rule 1 reads.
6. **Logs in functions that the project does not call.** A log call that writes a credential, a sensitive field, a whole part of a request or a
   value through a call that was not read (`log_transform_unresolved`) is a dangerous call for [rule B](functions-called-from-outside.md); this
   finds logs in middleware.

## Out of scope

A context dictionary changed after it is written (`ctx['q'] = …`, `ctx.update(…)`) and a whole part of a request handed over as the
context (`render_to_string('x.html', request.GET)`): their fields are not read. Values stored in the database and shown later (`{{ comment.body }}` of a model), `mark_safe` in code that is not read, template values handed on
with `**kwargs` (`env.get_template(name).render(**kw)` in a function of the project), Django `Template(text)`, the
values of `TemplateView.get_context_data`, `FilteredRelation` aliases, `Func(function=...)`, `importlib` and zip members (issue 282), and log
injection (CWE-117).

## Acceptance

| Check | Result |
| --- | --- |
| Django sample, kinds that Python reads, offline | 31 → 49 of 79 found |
| Django sample judged by `gemini-decision-1` (58 requests) | 49 of 79 Confirmed or Review; the two safe twins that were Confirmed (`ranking_board`, `table_view`, both a table lookup) give no record with rule 5 |
| Review 1, Django sample offline | 131 → 122 records: the `mark_safe` output of the notes route is recorded (rule 2); 10 records of `cursor.execute(sql)` in a helper whose caller has the SQL text record are dropped (rule 3); the table twins stay without a record |
| Review 1, write and read forms | a key with brackets, an alias, a function that gets the table, another module, `globals()`, `%=`, a tuple target and `del` keep the SQL record; `key in TABLE` and reads from another module do not |
| Review 2, wrappers under other names | `flask.Markup`, `jinja2.Markup`, `django.utils.html.mark_safe` (also aliased), `SafeText`, the `safe` filter as a function: raw, was encoded (Flask) or no record (Django) |
| Review 2, limits and places | a helper past the limit that marks markup: unknown, was encoded or no record; a parent that puts the block in `<script>` or an unquoted attribute: unknown with that context, was no record; a quoted attribute: no record |
| Review 2, SQL and names | `run('… = %s', q)` with `cursor.execute(q)` inside keeps the inner record; a template name from a table reads every template (`raw.html` beside `plain.html`) |
| Review 2, Django sample and 13 applications offline | Django 122 → 122; 13 applications: no record lost, new or changed; same time |
| Review 3, values handed over | `context={...}` by keyword (Django `render`, `render_to_string`, FastAPI `TemplateResponse(request=…, name=…, context=…)`): raw, was no record; a call, `dict(...)`, a splat or a name from a package call: a record at the call (unknown), was no record; `{%- autoescape false -%}`: raw, was no record |
| Review 3, SQL of another field | `run("… '" + request.GET['a'] + "'", request.GET['b'])` and a helper that reads `request.GET['b']` keep the inner record, was dropped |
| Review 3, Django sample and 13 applications offline | Django 122 → 122; 13 applications: no record lost, new or changed; same time; golden unchanged |
| Review 4, data no read output writes | `HttpResponse(render_to_string(...))` with the value in an include, a parent's output, a loop, a `with`, `dict(...)` or a key that is not a literal: unknown at the call, as the base (11 of 11); Django 122 → 122; 13 applications unchanged |
| Review 5, data inside other values | a list of dictionaries in a loop, a nested dictionary in an include, a value from a call that took a dictionary: unknown at the call, as the base (11 of 11); Django 122 → 122; 13 applications unchanged |
| Review 6, read whole | a value escaped in one output and written again in an include, by the parent, in a filter argument, a loop or a `with`: unknown at the call, as the base (11 of 11); a template with only `if` and escaped outputs: no record; Django 122 → 122; 13 applications unchanged |
| Look-alikes | `parse_raw_body(request.body)`, `get_raw(x)`, `pool.submit(x)`, `filter(title=x)`, a single plain field in a log: no record |
| 13 sample applications | no record lost, new or changed; same time |
| Tests | `TestNamedTemplates` (Django and FastAPI), `TestNamedTemplatesEscaping`, `TestNamedTemplatesThroughProjectFunctions`, `TestConstantTables`, `TestConstantTableKey`, `TestRequestPartsInLogs`, `TestSQLByNameAfterText`, `TestPythonSQLTextPastTheHelpers`, `TestTemplateOutputWrappers`, `TestNamedTemplatesHandedOver`, `TestSQLByNameOtherField`, `TestNamedTemplatesDataNotWritten`, updated SQL text and log tests |
