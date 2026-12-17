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

1. **A template that a call names.** A call that names a template file of the project in a text argument, and hands values over as keywords or in a
   dictionary, renders that file. The file is looked up in the folders named `templates` beside the modules and above them. Django's `render`,
   FastAPI's `TemplateResponse` and others are read so; no framework is named.
2. **Escaping decides at the output.** `{% autoescape off %}` and `on` are read like `false` and `true`. An output that escapes in HTML text or a
   quoted attribute, with no value marked as markup, gets no record: it is settled where it is written. Other outputs keep their records. A
   template that extends another is read when the other one does not change escaping.
3. **SQL known by the name of the call.** Text from outside without a statement of its own is SQL when every word of the call's name is a database
   word and one of them is `raw` or `execute` (`cursor.execute(q)`, `objects.raw(q)`, `RawSQL(q)`), or when it is a `where`, `select`,
   `order_by`, `having` or `group_by` part of a query. The record has the contract `sql-text-v1` and the gap `operation_from_name`.
4. **Whole parts of a request.** In a route of a framework found by its form, `request.POST`, `GET`, `form`, `args`, `headers`, `META`, `cookies`,
   `body`, `json` and `query_params` are the whole part. Logging one is logging every field of it.
5. **Tables of constants.** `TABLE.get(key, 'default')` and `TABLE[key]` on a dictionary of the module whose values are all constants give a
   constant, unless the module writes into the table. This is a fact of the code, not a judgment of the check.
6. **Logs in functions that the project does not call.** A log call that writes a credential, a sensitive field or a whole part of a request is a
   dangerous call for [rule B](functions-called-from-outside.md); this finds logs in middleware.

## Out of scope

Values stored in the database and shown later (`{{ comment.body }}` of a model), `mark_safe` in code that is not read, Django `Template(text)`, the
values of `TemplateView.get_context_data`, `FilteredRelation` aliases, `Func(function=...)`, `importlib` and zip members (issue 282), and log
injection (CWE-117).

## Acceptance

| Check | Result |
| --- | --- |
| Django sample, kinds that Python reads, offline | 31 → 49 of 79 found |
| Django sample judged by `gemini-decision-1` (58 requests) | 49 of 79 Confirmed or Review; the two safe twins that were Confirmed (`ranking_board`, `table_view`, both a table lookup) give no record with rule 5 |
| Look-alikes | `parse_raw_body(request.body)`, `get_raw(x)`, `pool.submit(x)`, `filter(title=x)`, a single plain field in a log: no record |
| 13 sample applications | no record lost, new or changed; same time |
| Tests | `TestNamedTemplates` (Django and FastAPI), `TestPythonSQLTextPastTheHelpers`, updated SQL text and log tests |
