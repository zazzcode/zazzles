# How Code Scan works

[Code Scan documentation](README.md) · [Interpreting results](interpreting-results.md) · [Detection capabilities](detection-capabilities.md)

Code Scan looks for code in which data from outside can do harm. This page follows one finding from your source to the result. The
[topic pages](#topics) then explain each part, and each of them says next to it what that part does well and what it does not see.

New here? Read the [introduction](how-it-works/introduction.md) first, then [static analysis](how-it-works/static-analysis.md).

| Step | Who | What happens | Topic |
|---|---|---|---|
| 1 | Scanner | Finds the **dangerous calls**, such as a database query or a command, and the **entries**: routes, and functions that something outside the project calls | [Entries](how-it-works/entries.md), [other entries](how-it-works/other-entries.md) |
| 2 | Scanner | Follows the values of each call back to its entry and collects the code in between. What it could not read, it names as a **gap** | [Following values](how-it-works/following-values.md), [bounds and gaps](how-it-works/bounds-and-gaps.md) |
| 3 | Decision model | Answers closed questions about that code, for example whether the caller can change what the command does | [Decision model](how-it-works/decision-model.md) |
| 4 | Scanner | Checks the answers against the code and sets the result: Confirmed vulnerability, Confirmed data exposure, Poor practice, Review, Protected or Not applicable | [The results](how-it-works/decision-model.md#the-results) |

Nothing is run, and no package of yours is installed or loaded. Without a decision model you get steps 1 and 2, and what the scanner's own
rules settle ([decision models](decision-models.md#what-a-decision-model-does)).

## One finding from start to end

```js
// app.js: GET /files
const express = require('express')
const { exec } = require('child_process')
const app = express()
app.get('/files', (req, res) => {
  exec('ls ' + req.query.folder, (error, out) => res.send(out))
})
```

1. **Dangerous call:** `exec` runs a command in a shell. Its text contains `req.query.folder`.
2. **Entry:** a call puts the path `/files` beside the function that holds `exec`. The entry is `GET /files`, and the scanner knows that
   `req.query` is set by the caller.
3. **Questions to the model:** can text from the request change the shell syntax of this command? Does a check on the way stop it? Here,
   nothing stops it.
4. **Result:** Confirmed vulnerability, command injection, with the line of the route, the line of the call and the way between them.

With `execFile('ls', ['--', folder])` and a check of `folder` against a fixed list that ends the request when it fails, the answers change,
and the result can be Protected: the scanner read everything between the entry and the call.

## Start at the dangerous call

A dangerous call is one whose harm depends on the value it gets: an SQL or NoSQL query, a command, a file path, a request to another server,
code or a template, a redirect, HTML output, deserialization, an upload, a log line ([weaknesses by language](detection-capabilities.md#vulnerability-families)).
The scan starts there, and goes back only to collect the code that the model needs: the function, the helpers on the way and the checks. It
does not try to prove in its own code that a value is safe. That is the model's question, and the scanner checks the answer.

<a id="express"></a><a id="fastify"></a><a id="koa"></a><a id="hono"></a><a id="hapi"></a>
<a id="restify"></a><a id="nestjs"></a><a id="nextjs"></a><a id="flask"></a><a id="fastapi"></a>
<a id="django"></a><a id="laravel"></a><a id="symfony"></a><a id="slim"></a><a id="a-framework-that-nobody-knows"></a>
<a id="how-an-entry-is-found"></a><a id="web-frameworks"></a><a id="the-function-that-nobody-calls"></a>
<a id="what-is-no-web-route"></a><a id="graphql"></a><a id="grpc"></a><a id="messages-and-jobs"></a><a id="tools-for-ai-models"></a>
<a id="operations-known-by-their-name"></a><a id="from-the-answers-to-a-result"></a><a id="what-the-decision-model-is-asked"></a>
<a id="who-can-set-the-values-of-a-function"></a><a id="the-results"></a><a id="why-a-gap-means-never-protected"></a>
<a id="functions-handed-to-the-server"></a><a id="what-is-not-found"></a><a id="time-and-memory-stay-bounded"></a>

## Topics

| Page | What it answers |
|---|---|
| [Introduction](how-it-works/introduction.md) | What the parts are, what is new about asking a decision model, what it brings and what it costs. One small shop as the example |
| [Static analysis](how-it-works/static-analysis.md) | What the scanner proves from the code, how it finds routes and SQL without the name of the framework or the driver, and what still comes from a list |
| [Entries: routes and frameworks](how-it-works/entries.md) | How a route is found, with an example for each web framework and for one that nobody knows |
| [Other entries](how-it-works/other-entries.md) | GraphQL, gRPC, messages, jobs, tools for AI models, and the function that nobody calls |
| [Shared code](how-it-works/shared-code.md) | How a function that several entries reach is shown once, with each weakness and each caller |
| [Middleware](how-it-works/middleware.md) | How a weakness is found in a function that is handed to the server once, and where it stands in the report |
| [The routes of a middleware](how-it-works/middleware-routes.md) | Why the report says "Routes: not established", what was tried, and what you do instead |
| [Middleware by language](how-it-works/middleware-by-language.md) | Which lines are saved in JavaScript, TypeScript, Python and PHP, and for HTTP, GraphQL, gRPC and queues |
| [Following values](how-it-works/following-values.md) | How a value is followed to the dangerous call, operations known by their name, and who can set a value |
| [Decision model](how-it-works/decision-model.md) | What the model is asked, how answers become results, and why a gap means never Protected |
| [Settings and configuration](how-it-works/settings-and-configuration.md) | Which settings are read, and which are not |
| [Bounds and gaps](how-it-works/bounds-and-gaps.md) | What is not found, and the limits of time and memory |

Most topic pages after the first two have the same five parts: how it works, what it does well, limits and nuances, known cases in the sample
applications, and where to read more. The four pages on shared code and middleware each start with the answer to one question. What each
language reads is on its own page: [Node.js](analysis/node-inputs.md), [Next.js](nextjs-support.md), [Python](python-support.md),
[PHP](php-support.md) and [Symfony](symfony-support.md).

The example on this page, and those on the pages for entries, other entries and following values, are scanned by a test of the project. It
checks the entry, the record and the gaps that the page names.
