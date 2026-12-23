# Other entries: GraphQL, gRPC, jobs, tools and functions that nobody calls

[How Code Scan works](../how-it-works.md) · [Entries: routes and frameworks](entries.md) · Next: [Middleware and shared
code](middleware-and-shared-code.md)

Not all data comes in through a web route. This page shows how the scanner finds a dangerous call in a resolver, a message handler, a job or
a tool for an AI model, and what it misses there. Every example under "How it works" is scanned by a test of the project.

## How it works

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
[who can set the values](following-values.md#who-can-set-the-values-of-a-function).

### What is no web route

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
([GraphQL](../analysis/node-inputs.md#bounded-apollo-graphql-analysis)).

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

The gRPC reader joins the server to its `.proto` file ([gRPC](../analysis/node-inputs.md#bounded-nodejs-unary-grpc-analysis)).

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

## What it does well

- **One rule finds them all.** A resolver, a job and a message handler of a library that the scanner has never heard of are found by the same
  rule: the project does not call the function.
- **A schema adds precision.** With Apollo Server and `@grpc/grpc-js` the entry has its name from the schema, and only the declared arguments
  count as data from outside.
- **Each such function keeps its own record.** A safe way through one route does not stand for the raw way through a job. How records are
  shared and counted is on the language pages: [Node.js](../analysis/node-inputs.md#functions-without-a-route),
  [Python](../python-support.md#functions-without-a-route) and [PHP](../php-support.md#functions-without-a-route).

## Limits and nuances

- **Never Protected.** What runs before the function, and who calls it, was not read (`function_origin_unread`).
- **No kind for messages, jobs and command lines.** They are `function` entries, without the name of the queue or the job.
- **GraphQL and gRPC with another library** are `function` entries too, so each parameter counts as data from outside.
- **Options of the server.** Plugins of Apollo Server leave the gap `graphql_config_unresolved` on its entries, and interceptors of a gRPC
  server the gap `grpc_interceptor_unresolved` ([GraphQL](../analysis/node-inputs.md#bounded-apollo-graphql-analysis),
  [gRPC](../analysis/node-inputs.md#bounded-nodejs-unary-grpc-analysis)). With plugins, a command, a file path, a request to another server or
  executed code in a resolver stays in Review, also after an unsafe answer.

### JavaScript and TypeScript

**Found, but an unsafe answer does not make it a Confirmed vulnerability** under a `function` entry:

- a raw query of Sequelize, a query of Mongoose, a template built from a value and a write that can change a prototype;
- a dangerous call in a function with a statement whose order the scanner does not follow, such as `switch` and most loops, or whose whole
  body is an expression other than a call: `async (job) => await exec(job.cmd)`;
- a dangerous call in a callback or in a function inside another one: `hosts.forEach((host) => exec('ping ' + host))`. What the code around it
  checks was not read;
- a value that the constructor of a class sets, that is changed under a condition (`if (!ok(job.cmd)) job.cmd = 'ls'`), that is written by
  a key (`job[key] = clean(job[key])`), or whose method gets a callback (`job.list.forEach(check)`);
- a value that reaches the call as the result of a method whose code was not read: `exec('ls ' + job.list.join(' '))`. The scanner has no list
  of harmless methods; only `trim`, `slice`, `substring`, `substr`, `replace` and
  `Number(...)` are followed, and in a file path or in deserialized data the operations of Node.js for that, such as `path.join` and `Buffer.from`;
- a value that reaches the call as the result of a function that comes with it (`const { load } = job; exec(load('x'))`), of `new`, also
  `fetch(new URL(job.url))`, of `yield`, of `String(...)` or of a copy through JSON.

**Not found:**

- a dangerous call at the top of a file, outside of all functions, in a file that no route uses: `exec('ls ' + process.argv[2])` in a script;
- a function that only code at the top of a file calls, with a value from outside: `run(process.argv[2])` after
  `function run(c) { exec(c) }` ([issue 317](https://github.com/zazzcode/zazzles/issues/317));
- what reaches a getter only through a property read: `job.cmd = req.query.c; res.send(job.output)` with
  `get output() { return exec('run ' + this.cmd) }`. The route does not follow the read into the getter, and a getter has no parameter;
  it gets a record of its own only when its class takes values in its constructor;
- a handler of `window` messages is no root: the browser calls it, as it calls other handlers of `window` and `document`. The entry
  `message on window` reads it as code for the browser, so a page that it writes gives a record, a `fetch` does not. Outside code for the
  browser, a dangerous call in it that has no record gets one under the handler, as in a callback of the language;
- a value of a `for…of` variable or array pattern: `for (const j of req.body.items) exec(j)` gives `j` no value, in a route as in a
  function ([issue 307](https://github.com/zazzcode/zazzles/issues/307)).

**Records too many, which the decision model sorts out:**

- tests in folders that are not named as tests, such as `cypress/` and `e2e/`: their functions are read as code of the project. Only
  `test`, `tests`, `__tests__` and `__mocks__` folders and `.test.` and `.spec.` files are tests;
- a file of snippets that nothing loads still gives its functions records, as the spec accepts: whether it runs is not read;
- in such a function, any method called on a value that holds outside data returns that value, whatever the method does
  (`user.getName()`);
- a `.query(...)` of an object that is no database gives an SQL record (`tree.inventory.query('packageName', arg)` in the npm package);
  the model's question about the family of the call decides whether it is SQL;
- a callback of a fixed list or of a folder that `fs` lists gives a record under the callback when its call has no other:
  `[1, 2].forEach((n) => exec('x' + n))`, `languageFiles.forEach((fileName) => fs.readFile('i18n/' + fileName))` after
  `readdir('i18n')` in juice-shop's `routes/languages.ts`. The record shows the statement that hands the callback, and the model answers
  who sets its values;
- a prototype write in a callback of a helper (`Object.keys(source).forEach((key) => { target[key] = source[key] })`) gets such a record
  beside the route's record, which stands at the call of the helper.

### Python

**Found under the function instead of the route:**

- Pyramid: `with Configurator() as config:` and `@view_config`.
- WSGI: an application that picks its handler in another way than from a table, see [WSGI applications](../python-support.md#wsgi-applications).
- FastAPI: a function in `Depends(...)`.
- A router that gets its path without a slash and is not from Django: `router.register('hosts', Hosts)`.
- Paths as the keys of a dictionary: `serve({'/files': show})`.
- A module beside the file in a subfolder, imported as `import pages`.

**Not right or not found:**

- Bottle: a method written as a string (`"POST"`) instead of a list (`["POST"]`) gives a `GET` entry.
- The prefix of a router in an unknown framework, see [mounts and prefixes](entries.md#python-mounts-and-prefixes).
- A function that the project calls only with constants gives no record, also when a text names it without its
  module (`globals()['job']`).
- A dangerous call whose value a root reads itself from a package, with no helper in between, gives no record:
  `serve(9000)` under `if __name__ == '__main__':` with `os.system(conn.recv(1024).decode())` in `serve`, or
  `poll('https://x')` with `os.system(cmd)` for each `cmd` of `requests.get(url).json()` (the request of `poll`
  has a record).
- A field of a class that no constructor takes from a parameter, such as a field of a dataclass or of a Pydantic model,
  or `self.host = host or 'b'`, is not data from outside in a method that has no other parameter.
- A call that a route has read with fixed values, or has a record of, is not read again for another way to it
  that the value flow does not follow, unless the language calls the function on that way (`map`, `Thread`) or a
  function that the project does not call is on it.
- When one function both records a call with a safe value (`go(shlex.quote(x))`) and hands the same function to
  `map` with raw values, the `map` way gets no record of its own: the existing record stands for it.
- A function that the project names only through the module object, `getattr(sys.modules[__name__], 'run')(c)`, is
  not found: the route gives no record there.
- A loop variable of a `while` with `:=` (`while (line := f.readline()):`) and a loop target that is an attribute or
  an item (`for s.c in items`, `for d['c'] in items`) do not carry the sources of the loop.
- A name that a text builds from `'_'` alone (`getattr(self, '_' + action)`) does not keep a private function.
- HTML that a Flask application made inside a function returns as text.
- `marshal.loads` and the name of an archive given to `zipfile.ZipFile`.

### PHP

**Found under the function instead of the route:** `Route::resource`, `Route::controller(...)->group(...)`,
routing by the name of the class (CodeIgniter, Yii, CakePHP), and routes in YAML files or comments outside Symfony.

**Not found:**

- A field that only a setter fills, or that the constructor of a subclass fills for a method of the base class.
- A public field of a class that extends no class of a package, and a field that the base class of a package makes
  (`class Job extends Model`, then `$this->dir`).
- An object in the constructor of a class that the project does not make: `__construct(private Video $v)`, then `$this->v->path`.
- Data that a service gives, such as `$this->queue->pop()`, and the arguments of a command line (`$argv`).
- Functions of a file with a syntax error.
- A function that only a function of a package calls, without a mark, an argument or a base class of that package.
- Functions beyond the bound of work in a large library: the gap `work_limit` names how many.

## Known cases in the samples

- **juice-shop, `routes/languages.ts`:** a callback over the files of a folder, `languageFiles.forEach((fileName) => fs.readFile(...))`, gives a
  record under the callback. No request chooses the file, so this is a record too many, and the model answers who sets its values.
- **juice-shop, `lib/webhook.ts`:** 43 routes and one `function` entry reach `notify()`
  ([the example](../interpreting-results.md#where-each-problem-is-shown)).
- Open cases are issues: [307](https://github.com/zazzcode/zazzles/issues/307) (a `for...of` variable has no value),
  [317](https://github.com/zazzcode/zazzles/issues/317) (functions that only code at the top of a file calls),
  [319](https://github.com/zazzcode/zazzles/issues/319) and [325](https://github.com/zazzcode/zazzles/issues/325) (calls with fixed values that
  stay in Review), and [339](https://github.com/zazzcode/zazzles/issues/339) (one rule for GraphQL and gRPC with every library).

## Read more

- [Who can set the values of a function](following-values.md#who-can-set-the-values-of-a-function): the extra question about these records.
- [A function that the project does not call](../findings-schema.md#a-function-that-the-project-does-not-call): the saved fields.
- [Select entries by kind](../running-scans.md#common-entry-selection-and-tagged-checks).
