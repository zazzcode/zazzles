# Code injection

[Analysis rules](README.md) · [Open redirect](open-redirect.md) · [Next.js](nextjs.md) · [Code injection coverage](../detection-capabilities/code-injection.md) · [Template injection coverage](../detection-capabilities/template-injection.md)

The `code` family asks whether request-derived text reaches the code operand of a verified
interpreter API. It uses `code_execution_candidate` and protocol `code-components-v2`. Reports map this claim to CWE-95.
Server-side template injection (CWE-1336) is a second kind in the same family, described below.
Browser eval is a code-injection claim with browser execution context; it does not produce a duplicate
XSS claim.

## Verified operations

- JavaScript global `eval`, including indirect eval, and `Function` / `new Function`. Every Function
  argument is code, including parameter declarations. Shadowed or reassigned globals are excluded.
- Browser string timers (`setTimeout`, `setInterval`, `setImmediate`); function callbacks are excluded.
  Node timers are not string evaluators.
- Imported Node `vm` execution/compilation APIs. The code string is the operand; request data passed
  only in a context object creates no code claim. Node explicitly says [vm is not a security
  mechanism](https://nodejs.org/api/vm.html).
- Verified evaluator imports from notevil, safe-eval, static-eval, mathjs and expr-eval, and immutable
  VM/NodeVM or Parser instances. Library isolation remains Review without an established advisory.
  notevil carries [CVE-2021-23771](https://github.com/advisories/GHSA-8g4m-cjm2-96wq), a sandbox
  escape affecting all published versions, and is poor practice.
- Python unshadowed `eval`, `exec`, and `compile`; `ast.literal_eval` is excluded. Flask and the
  other supported Python HTTP adapters reuse their existing request acquisition.
- PHP unshadowed `eval`, string `assert` and `create_function` under `php-eval-v1`
  (`whole_program` server execution context). A `file_get_contents` return carries its path's
  dependency paths — path control is content control — so `eval('?>' . file_get_contents($p) . '<?php ')`
  with a request-derived `$p` is a code claim alongside its filesystem read claim.

## Java script source

For an annotated HTTP handler the scanner can follow a named query or header string
into [ScriptEngine.eval(String)](https://docs.oracle.com/en/java/javase/21/docs/api/java.scripting/javax/script/ScriptEngine.html#eval(java.lang.String)).
The string supplies the script. The receiver must be a unique final instance field
declared as `javax.script.ScriptEngine` by full name or explicit import. A parameter
can hide that field. An explicit `this` still names the field.

The call can appear directly or in one non-overridable helper in the same class.
For each caller the scanner follows the actual argument into the helper parameter.
A fixed argument stays fixed even if another caller supplies request text to the
same helper. An earlier call that receives the same HTTP field leaves the path
in Review when its effect on reaching the evaluator is unknown.

Other overloads, aliases, chained receivers, inherited members and arbitrary
statement sequences fall outside this binding. A method called `eval` alone does
not establish which interface receives the call. The declaration cannot establish
an installed provider, language, sandbox, permissions or an execution result.

## Evidence and decisions

Each operand has source paths, verified binding evidence, callable/control-flow evidence, and its
own guards. Quoting request text inside executable JavaScript does not remove code injection: a
quote break-out remains possible. Numeric conversion is established only when the *entire operand*
is constrained. `eval(Number(q) + q)` retains a raw occurrence. `JSON.stringify` as the complete code
operand produces a literal; placing its output inside another quoted code string is a different
context and receives no such guarantee.

Questions separate code position (`whole_program`, `inside_string_literal`, `data_only`, `none`,
`unknown`), restriction (`allowlist_grammar`, `type_conversion`, `blacklist_only`, `sandbox_library`,
`none`, `unknown`) and protection coverage. A raw complete path with no effective restriction supports
Confirmed vulnerability. A path is recorded as guarded when a dominating or enclosing condition mentions the
operand; the scanner does not establish that the condition restricts it. When every path is guarded
and none is unresolved, a guarded path has a request origin, no conversion constrains the operand,
and the answers are restriction `none` with coverage `incomplete`, the record is also a Confirmed
vulnerability: the restriction answer settles that the conditions are not a protection. Coverage `unknown` or
`complete`, or any other restriction, leaves the record in Review. Complete enforcing grammar/conversion coverage supports Protected. Blacklists, type
annotations, exception handlers and sandbox branding do not establish protection. Inconsistent
answers, unresolved relevant transfers and missing bindings remain Review.

## Server-side template injection

`template_injection_candidate` is request text compiled as template source by a verified engine,
in a `template_engine` execution context. Verified operations: Python `jinja2.Template(source)`,
Flask `render_template_string(source)` and Mako `Template(text)` (`python-template-source-v1`);
PHP Twig `Environment::createTemplate(source)` and `template_from_string(env, source)`
(`php-template-source-v1`, the environment matched by its qualified class name); Node `ejs.render`/
`compile`, `Handlebars.compile`, `pug.render`/`compile`, `nunjucks.renderString` and lodash
`template` on an unshadowed import (`js-template-source-v1`). Request data passed only as render
variables creates no template claim; a constant template source is the protected sibling. A
sandboxed environment is a recorded control and never protection by itself. What happens inside an
engine (options reaching generated JavaScript) is not modelled here. The template claim and the XSS
claim of the same construction stay separate findings and are linked (`linked_use_ids`) when one
sink span contains the other in the same invocation. `Environment.from_string` on a Jinja
environment object is not yet recognised.

### Java inline templates

A [Handlebars compiler](https://experienceleague.adobe.com/en/tools/aem-api-documentation/6-5/javadoc/com/github/jknack/handlebars/Handlebars.html)
receives template source in `compileInline(String)`. The Java reader follows the named
HTTP field through the same [instance field and helper checks](#java-script-source)
as a script call. Here the declared type must resolve to
`com.github.jknack.handlebars.Handlebars`. The execution context is `template_engine`.

A location passed to `compile` names a resource. Data supplied to `Template.apply`
belongs to rendering. Neither identifies inline source. An inline compilation alone
establishes no HTML output or script operation. A complete input path can support a
template finding. Earlier unresolved operations on that field keep the path in Review.

## Bounds

This is bounded source analysis, without runtime execution. Arbitrary dynamic aliases, monkey
patches, sandbox object factories and unmodeled control flow remain unresolved. Module loading and
WebAssembly are outside these interpreter claims. Verified deserializers use the
[unsafe deserialization family](deserialization.md). Server-to-client props are
followed one imported component hop; deeper component chains and state transitions remain bounded.

A Sequelize stored value read by `findByPk`/finders can link back to its request writer
(`user.update({field: req.body.field})`) for a code operand, reusing the stored-XSS write/read link.
A model setter that only sanitizes HTML is a transfer, not a code restriction. Seed-only writers and
other columns remain unresolved. A browser `eval` records only the code claim; string timers and
`Function` keep their separate script-context XSS records.

Use `--only-family code` with a judged scan to select this family. Offline evidence and practice
observations do not consume model requests.

## Symfony

Symfony route dispatch reaches the existing PHP interpreter contracts in actions and services. A supported Twig function call can reach a verified template compiler in a project extension. Context-only render data remains distinct from the template source operand.

[Symfony analysis coverage](../symfony-support.md)
