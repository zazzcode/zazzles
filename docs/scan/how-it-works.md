# How Code Scan works

[Code Scan documentation](README.md) · [Interpreting results](interpreting-results.md) · [Detection capabilities](detection-capabilities.md)

Code Scan looks for code in which data from outside can do harm. This page explains how it gets from your source to a result, why that works
for frameworks that it has never heard of, and what it does not see. Every example on this page is scanned by a test of the project, which
checks the entry, the record and the gaps that the page names.

| Step | Who | What happens |
|---|---|---|
| 1 | Scanner | Finds the **dangerous calls**, such as a database query or a command, and the **entries**: routes, and functions that something outside the project calls |
| 2 | Scanner | Follows the values of each call back to its entry and collects the code in between. What it could not read, it names as a **gap** |
| 3 | Decision model | Answers closed questions about that code, for example whether the caller can change what the command does |
| 4 | Scanner | Checks the answers against the code and sets the result: Confirmed vulnerability, Confirmed data exposure, Poor practice, Review, Protected or Not applicable |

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

## How an entry is found

Frameworks write the same thing in many ways, and new ones appear every month. So Code Scan looks for the **form** of the code first, and
uses the name of a framework only to add what the form cannot show, such as a login that runs before the route. It knows four forms:

| Form | Example |
|---|---|
| A call that gets a path and a function | `app.get('/files', list)`, `Route::get('/files', ...)` |
| A mark on a function | `@app.get('/files')`, `@Get('list')`, `#[Route('/files')]` |
| A table, a list or a file name | `[path('files/', show)]`, `app/files/route.js` |
| A function that the project itself never calls | a resolver, a job, a message handler, a tool for an AI model |

The path, the method and the function do not have to stand in the call. In JavaScript they can come from a constant, a list, a loop or
another file ([values of a route](analysis/node-inputs.md#values-of-a-route)), and in every language the function can stand in another file.

When no reader knows the framework, the entry has the gap `framework_unknown`. Each parameter of the function then counts as data from
outside, and the code that runs before the function, such as a login or a check of the body, was not read. Such a record is sent to the
model, an unsafe answer can be a Confirmed vulnerability, and the result is never Protected ([why](#why-a-gap-means-never-protected)).

### The function that nobody calls

A dangerous call is sometimes in a function without a route. Code Scan then goes up from the call, from caller to caller, until it reaches a
function that the project does not call. Something outside the project must call it, so its parameters can hold data from outside. The entry
has the kind `function`, its name and place, and the gap `function_origin_unread`. It claims no path and no method.

```js
// worker.js: function resize (worker.js:4)
const { Worker } = require('bullmq')
const { exec } = require('child_process')
async function resize (job) {
  exec('convert ' + job.data.file + ' out.png')
}
new Worker('images', resize)
```

These functions are not taken as called from outside: a function that the project calls (the scan goes on to its callers), a callback of the
language such as `map`, `sorted` or `setTimeout`, dead code that nothing names or exports, tests and code for the browser. When it is not
clear whether the project calls a function, it counts as called from outside. Whether an attacker can set the values of such a function is
often not visible in the code. So the model gets one more question about it:
[who can set the values](#who-can-set-the-values-of-a-function).

## Web frameworks

Each example has the same weakness, a command that contains a value of the caller. The first comment line names the file and the entry that
the report shows.

### Express

```js
// app.js: GET /v1/files
const express = require('express')
const { exec } = require('child_process')
const files = express.Router()
files.get('/files', (req, res) => { exec('ls ' + req.query.folder) })
const app = express()
app.use('/v1', files)
```

A router gets the path of every place that mounts it. A login in front of a route is read and shown with the entry ([Node.js
servers](analysis/node-inputs.md#supported-http-boundary)).

### Next.js

```js
// app/api/files/route.js: GET /api/files
import { exec } from 'node:child_process'
export async function GET (request) {
  exec('ls ' + request.nextUrl.searchParams.get('folder'))
}
```

```jsonc
// package.json
{ "dependencies": { "next": "15.1.0" } }
```

Next.js has its own reader, because the name of the file is the path. A project counts as Next.js when its `package.json` names `next` or it
has a `next.config` file. The reader also finds pages, Server Actions, rewrites and older `pages/` applications ([Next.js
support](nextjs-support.md)). Without `next`, the same `GET` is found as a function that nobody calls.

### Fastify

```js
// app.js: GET /files
const fastify = require('fastify')()
const { exec } = require('child_process')
fastify.route({ method: 'GET', url: '/files', handler: async (request) => { exec('ls ' + request.query.folder) } })
```

Plugins, their `prefix` and the hooks that run before a route are read.

### Hapi

```js
// app.js: GET /files
const Hapi = require('@hapi/hapi')
const { exec } = require('child_process')
const server = Hapi.server({ port: 3000 })
server.route([{ method: 'GET', path: '/files', handler: (request) => { exec('ls ' + request.query.folder); return 'ok' } }])
```

Plugins, `request.payload` and the validation of a route are read.

### Koa

```js
// app.js: GET /v1/files
const Router = require('@koa/router')
const { exec } = require('child_process')
const router = new Router({ prefix: '/v1' })
router.get('/files', (ctx) => { exec('ls ' + ctx.query.folder) })
```

Koa, Hono, Restify and NestJS have no reader of their own. Their routes are found by their form, with the prefix of the router, and have the
gap `framework_unknown` ([routes of other frameworks](analysis/node-inputs.md#routes-of-other-frameworks)). Each parameter of the handler
counts as data from outside, so `ctx.query` and `c.req.query('folder')` need no rule for Koa or Hono.

### Hono

```js
// app.js: GET /files
import { Hono } from 'hono'
import { exec } from 'node:child_process'
const app = new Hono()
app.get('/files', (c) => { exec('ls ' + c.req.query('folder')); return c.text('ok') })
```

### Restify

```js
// app.js: GET /files
const restify = require('restify')
const { exec } = require('child_process')
const server = restify.createServer()
server.get('/files', (req, res, next) => { exec('ls ' + req.query.folder); next() })
```

### NestJS

```ts
// files.controller.ts: GET /files/list
import { Controller, Get, Query } from '@nestjs/common'
import { exec } from 'node:child_process'
@Controller('files')
export class FilesController {
  @Get('list')
  list (@Query('folder') folder: string) { exec('ls ' + folder) }
}
```

A mark that names an HTTP method makes a route. The mark of the class adds the first part of the path.

### Flask

```python
# app.py: GET /v1/files
import os
from flask import Blueprint, Flask, request
files = Blueprint('files', __name__)
@files.route('/files')
def show():
    os.system('ls ' + request.args['folder'])
app = Flask(__name__)
app.register_blueprint(files, url_prefix='/v1')
```

Flask, FastAPI and the other frameworks in the [Python table](python-support.md#entries-and-request-values) have readers of their own.

### FastAPI

```python
# app.py: GET /files
import os
from fastapi import FastAPI
app = FastAPI()
@app.get('/files')
def show(folder: str):
    os.system('ls ' + folder)
```

### Django

```python
# shop/urls.py: ALL /files/
from django.urls import path
from shop import views
urlpatterns = [path('files/', views.show)]
```

```python
# shop/views.py
import os
def show(request):
    os.system('ls ' + request.GET['folder'])
```

Paths in Django start without a slash, so `path`, `re_path`, `url` and `include` are known by name, with the prefixes of included files. A
view in another file, as here, is found by the form of the list and has the gap `framework_unknown`. `ALL` means that the list does not say
which methods the view answers. A class view belongs to its route with the methods of the project that Django calls, such as `form_valid`.

### Symfony

```php
<?php
// src/Controller/Files.php: GET /files
namespace App\Controller;
use Symfony\Component\HttpFoundation\Request;
use Symfony\Component\Routing\Attribute\Route;
class Files {
  #[Route('/files', methods: ['GET'])]
  public function show(Request $request) { shell_exec('ls ' . $request->query->get('folder')); }
}
```

```jsonc
// composer.json
{ "require": { "symfony/framework-bundle": "^7.1" } }
```

A project counts as Symfony when its `composer.json` requires `symfony/framework-bundle`. Its reader adds the access that the security
configuration requires, services, Doctrine and Twig ([Symfony support](symfony-support.md)). Without it, the same route is found by its mark
and has the gap `framework_unknown`.

### Laravel

```php
<?php
// routes/web.php: GET /files
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;
Route::get('/files', function (Request $request) { shell_exec('ls ' . $request->query('folder')); });
```

Laravel and Slim have no reader of their own. Their routes and groups are found by their form and have the gap `framework_unknown` ([PHP
routes of any framework](php-support.md#routes-of-any-framework)).

### Slim

```php
<?php
// index.php: GET /files
use Slim\Factory\AppFactory;
$app = AppFactory::create();
$app->get('/files', function ($request, $response) {
  shell_exec('ls ' . $request->getQueryParams()['folder']);
  return $response;
});
```

### A framework that nobody knows

```python
# app.py: GET /files
import os
from housemade import server
@server.get('/files')
def show(call):
    os.system('ls ' + call.value('folder'))
```

Nothing in Code Scan names `housemade`. The mark has a path and a method, so this is a route with the gap `framework_unknown`.

## What is no web route

GraphQL resolvers, gRPC methods, messages, jobs and tools for AI models are found by the same rule as above: the project does not call the
function. Only Apollo GraphQL and gRPC in JavaScript and TypeScript have a reader of their own, which gives the entry the name of the
schema.

### GraphQL

```python
# schema.py: function Query.files (schema.py:7)
import os
import strawberry
@strawberry.type
class Query:
    @strawberry.field
    def files(self, folder: str) -> str:
        os.system('ls ' + folder)
```

```js
// server.js: Query.files
const { ApolloServer } = require('@apollo/server')
const { exec } = require('child_process')
const typeDefs = 'type Query { files(folder: String): String }'
const resolvers = { Query: { files: (parent, args) => { exec('ls ' + args.folder); return '' } } }
const server = new ApolloServer({ typeDefs, resolvers })
```

The Apollo reader reads the schema, so the entry has the kind `graphql` and only the declared arguments count as data from outside
([GraphQL](analysis/node-inputs.md#bounded-apollo-graphql-analysis)).

### gRPC

```python
# service.py: function Files.List (service.py:5)
import os
import files_pb2_grpc
class Files(files_pb2_grpc.FilesServicer):
    def List(self, request, context):
        os.system('ls ' + request.folder)
```

```js
// server.js: files.Files/List
const grpc = require('@grpc/grpc-js')
const loader = require('@grpc/proto-loader')
const { exec } = require('child_process')
const proto = grpc.loadPackageDefinition(loader.loadSync('files.proto'))
const server = new grpc.Server()
server.addService(proto.files.Files.service, { List: (call, done) => { exec('ls ' + call.request.folder); done(null, {}) } })
```

```proto
// files.proto
syntax = "proto3"; package files;
service Files { rpc List (ListRequest) returns (ListReply); }
message ListRequest { string folder = 1; } message ListReply { string out = 1; }
```

The gRPC reader joins the server to its `.proto` file ([gRPC](analysis/node-inputs.md#bounded-nodejs-unary-grpc-analysis)).

### Messages and jobs

```php
<?php
// src/ResizeHandler.php: function ResizeHandler::__invoke (src/ResizeHandler.php:6)
use Symfony\Component\Messenger\Attribute\AsMessageHandler;
#[AsMessageHandler]
class ResizeHandler {
  public function __invoke(Resize $message) { shell_exec('convert ' . $message->file . ' out.png'); }
}
```

```python
# tasks.py: function resize (tasks.py:6)
import os
from celery import Celery
app = Celery('tasks')
@app.task
def resize(file):
    os.system('convert ' + file + ' out.png')
```

The model is told that a queue counts as outside unless the source shows that only fixed values are queued.

### Tools for AI models

```python
# tools.py: function files (tools.py:6)
import os
from mcp.server.fastmcp import FastMCP
mcp = FastMCP('files')
@mcp.tool()
def files(folder: str):
    os.system('ls ' + folder)
```

```js
// tools.js: function files (tools.js:6)
import { McpServer } from '@modelcontextprotocol/sdk/server/mcp.js'
import { exec } from 'node:child_process'
import { z } from 'zod'
const server = new McpServer({ name: 'files', version: '1.0.0' })
async function files ({ folder }) {
  exec('ls ' + folder)
}
server.tool('files', { folder: z.string() }, files)
```

What a model sends to a tool can come from a web page or a document that the model read, so it counts as data from outside.

## Operations known by their name

The dangerous call can belong to a package that Code Scan does not know. In Python and PHP such a call is recorded when its name says what
it does: `get`, `post` or `request` on an object whose class, module or variable is named after HTTP sends a request, and a function or
class with `redirect` in its name redirects. Python also reads SQL by the name of the call, and PHP files, HTML, SQL parts and logs.

```python
# app.py: GET /fetch
import httpx
from flask import Flask, request
app = Flask(__name__)
@app.get('/fetch')
async def fetch():
    async with httpx.AsyncClient() as client:
        answer = await client.get(request.args['url'])
    return answer.text
```

```php
<?php
// routes/web.php: GET /fetch
use GuzzleHttp\Client;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;
Route::get('/fetch', function (Request $request) {
  $client = new Client();
  return $client->get($request->query('url'))->getBody();
});
```

Both give a record of a request to another server with the gap `operation_from_name`: what the call does is taken from its name, and the
code of the package was not read. The model sees the line that makes the object. The result is never Protected. A function of the project is
never taken for a package; it is read instead. In JavaScript and TypeScript only the known packages are read
([Python](python-support.md#operations-that-are-known-by-their-name), [PHP](php-support.md#operations-that-are-known-by-their-name)).

## From the answers to a result

### What the decision model is asked

The model gets the code of one record: the entry, the dangerous call, the functions on the way and the checks, with comments masked. It gets
the facts that the scanner established, and questions with a fixed list of answers. For a command, one question is "Can text from outside
change the shell syntax of this command?", with the answers `vulnerable`, `protected`, `not_applicable` and `unknown`. The model never names
a result. It cannot answer outside the list, and an answer that contradicts the facts gives Review ([how a status is
decided](../../.zazz/architecture/decisions.md)).

When the scanner cannot read a form, the first choice is to send the code and ask a closed question, not to add a rule for one framework.
That is why a route of an unknown framework, a function that nobody calls and an operation known by its name still get a record.

### Who can set the values of a function

A record below a function that nobody calls gets one more question: **who can set the values that the dangerous call receives?** The model
sees the function, the lines that hand it over, the calls that the scanner found in the project, and up to 8 other lines that name the
function, its class or its file. A command started by its name, such as `call_command('export', ...)`, shows there.

| Answer | Example | Result of an unsafe call |
|---|---|---|
| `outside` | a request, a message, a job with user data, a tool for an AI model | Confirmed vulnerability |
| `operator`: only the person who runs the program | the arguments of a command line tool, a migration | Not applicable, "Not reachable from outside" |
| `project_code_only`: only the project, with fixed values | a helper for a nightly job with a fixed folder | Not applicable, "Not reachable from outside" |
| `cannot_tell` | nothing shows how it is called | Review |

An unsure answer counts as `cannot_tell`: one with a probability below 0.50, a closing answer that gives `outside` more than 0.25, and a
closing answer when calls of the function were left out. Without a model the record stays in Review. Not applicable keeps the reason, so a
wrong answer can be seen. It applies only to weaknesses whose harm needs a value from outside, such as an injection. An exposed `phpinfo()`
page keeps its result whoever calls it ([saved fields](findings-schema.md#a-function-that-the-project-does-not-call)).

### The results

| Result | When |
|---|---|
| Confirmed vulnerability | A value from outside reaches the dangerous call, the answers say that nothing stops it, and they agree with the code |
| Confirmed data exposure | Sensitive data reaches a log, an output or a response that should not have it, from the answers or, for a credential of the request in a log, from a scanner rule ([when a result is Exposed](interpreting-results.md#confirmed-data-exposure)) |
| Poor practice | A weak construction, from a scanner rule or from the answers, such as SQL text built from a request value |
| Review | Something stays open: the model could not tell, the answers contradict each other or the code, the evidence was too large, or no model ran |
| Protected | The answers name a protection, the scanner has the evidence for it, and everything between the entry and the call was read |
| Not applicable | The question does not arise here, for example because only the operator sets the value |

A question that stays open becomes Review, never a safe result. Real weaknesses can be in Review ([what Review means for
you](interpreting-results.md#what-review-means-for-you)).

### Why a gap means never Protected

Protected says that every way from the entry to the call is safe. A gap says that part of that way was not read: the code before the handler
of an unknown framework (`framework_unknown`), a wrapper around it (`unresolved_wrapper`), the caller of a function
(`function_origin_unread`) or the inside of a package (`operation_from_name`). A login, a check or a change of the value could be there, or
be missing. So such a record is sent to the model, an unsafe answer can be a Confirmed vulnerability because the model saw the unsafe code, and a safe
answer gives Review.

## Functions handed to the server

Many applications hand a function to the server once, and the server then runs it for many routes: a login check, a request logger, a
guard named in a mark on a controller. No route calls such a function, so a problem inside it would reach every route without any of
them showing it. Code Scan records these hand-overs from the form of the code, with no list of frameworks.

What this build does:

- **It saves the hand-overs that the code proves, and nothing else.** A function named in a route's own registration is tied to that
  route. A function handed to the same object that routes are registered on is tied to that object and its routes. Each row is saved
  in `findings.json` under `shared_code.registrations` ([JSON reference](findings-schema.md#registered-functions)).
- **It shows them nowhere yet and changes no result.** No page, text export, SARIF result or Agent packet shows a row, and no row
  changes the status of a finding. A judged scan asks the decision model nothing about them.

Planned work, not in this build:

- A later step shows a registered function beside a route, only when the code proves the tie or the decision model's answer settles it.
  A scan without a decision model will show the hand-overs that are not settled only as a count.
- A further step asks the decision model what the code cannot prove, such as a router mounted on another, a hook on a server, a list of
  providers or a list in the settings, at a high bar of confidence, so that its answer filters out code that does not run for requests.

## What is not found

- **A weakness without a dangerous call.** A missing login or a missing check of an owner has no such call. These checks need a route whose
  framework has a reader ([issue 269](https://github.com/zazzcode/zazzles/issues/269)).
- **Fewer kinds below a function that nobody calls.** A field without a check, a log line or the HTML of an answer gives no record or fewer
  records there than below a route.
- **Code that is built while the program runs,** such as a function whose name is put together from text.
- **Code inside packages.** Only your project is read.
- **Rare ways to write a route.** The dangerous call is then usually still found under the function instead of the route. The support pages
  list the known cases for [Node.js](analysis/node-inputs.md#values-of-a-route), [Next.js](nextjs-support.md#limits),
  [Python](python-support.md#functions-without-a-route) and [PHP](php-support.md#functions-without-a-route).

The report names what it did not read: each entry and record has its gaps, and the report has a list of the rest. No finding means that
nothing was found, not that the application is safe ([coverage boundaries](detection-capabilities.md#coverage-boundaries)).

## Time and memory stay bounded

The scan does not try to read everything. It stops at fixed limits, and each limit that is reached leaves a gap with the place and, where it
can, the number that was left out. A gap is never counted as protection.

| What | Limit |
|---|---|
| Functions that nobody calls | 2,000 in a scan, each looked at once; above it a `work_limit` gap gives the number left out |
| Helpers on the way | Python: 3 levels and 24 calls for each route. PHP: 4 levels and 256 calls for each entry |
| Values in Python and PHP | 64 ways for one value, and 2 MiB for a source file |
| Routes in JavaScript | 128 for one call, 128 mounts for one router, 32 levels of mounts, 2,000 routes made by mounts |
| GraphQL and gRPC | 10,000 records made from schemas in a scan |
| One request to the model | A record whose evidence is over the size limit is not sent and stays in Review, `evidence_too_large` |

Each limit is on the page of its language: [Node.js](analysis/node-inputs.md#values-of-a-route), [Python](python-support.md#limits),
[PHP](php-support.md#limits) and [Symfony](symfony-support.md#bounds). Some code is still slow: a generated Python file with thousands of
functions, or a handler that adds more than 25 optional conditions to one query ([scan speed](running-scans.md#scan-speed)).
