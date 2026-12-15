package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

const pathModules = "const path = require('path');\nconst BASE = '/srv/files';\n"

const symlinkNote = "Containment is lexical: a symbolic link inside the directory can still lead outside it."

// pathForms are the path traversal rows, one per enforcing guard kind.
var pathForms = []ProtectionForm{
	{ID: "path.js.allowlist", Summary: "a constant allow-list of file names", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "Declare the allowed file names at module level as an array of plain names, with no `/` and no `..`, and never change it. Read the request value into a `const`. Stop the request unless `ALLOWED.includes(name)`, then pass `path.join(BASE, name)` to the file call, with BASE a constant directory.",
		Example:     express + pathModules + "const ALLOWED = ['report.pdf', 'terms.pdf'];\napp.get('/file', (req, res) => {\n  const name = req.query.name;\n  if (!ALLOWED.includes(name)) return res.status(404).end();\n  res.download(path.join(BASE, name));\n});\n",
		Environment: "any", Contexts: []string{analysis.PathSlotFile}, Effect: "contained", NeedsModel: true,
		Limit: "`SET.has(name)` on a module-level `new Set([...])` and `name in OBJ` on a module-level object literal are accepted too. Also accepted, but not this form: a list with an entry that holds `/` or `..`, because the scanner does not read the entries; such an entry leaves BASE. " +
			"Not recognized: a subscript test such as `OBJ[name]`, a collection declared inside the function, and `ALLOWED.indexOf(name) === -1`, which is recorded as inverted_containment.",
		Recognizer: "parse.ClassifyPathGuardAST"},
	{ID: "path.js.prefix_boundary", Summary: "`path.resolve`, then `startsWith(BASE + path.sep)`", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "Resolve first: `const p = path.resolve(BASE, value)`, with BASE a constant absolute directory. Stop the request unless `p.startsWith(BASE + path.sep)`. Pass `p` to the file call.",
		Example:     express + pathModules + "app.get('/file', (req, res) => {\n  const p = path.resolve(BASE, req.query.name);\n  if (!p.startsWith(BASE + path.sep)) return res.status(404).end();\n  res.download(p);\n});\n",
		Environment: "any", Contexts: []string{analysis.PathSlotFile}, Effect: "contained", NeedsModel: true,
		Limit: "Also accepted, but not this form: `startsWith('/')` or `startsWith(path.sep)` alone, which every absolute path passes; a base chosen by the request, which lets the request choose the directory; and a value that was never resolved, such as `BASE + '/' + value`, which `..` segments leave. " + symlinkNote + " " +
			"Not recognized: a literal prefix that already ends in `/`, such as `startsWith('/srv/files/')`, recorded as the non-enforcing prefix_bare.",
		Recognizer: "parse.ClassifyPathGuardAST"},
	{ID: "path.js.relative", Summary: "`path.resolve`, then a `path.relative` check", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "Resolve the value with `const p = path.resolve(BASE, value)`, with BASE a constant absolute directory. Compute `const rel = path.relative(BASE, p)`. Stop the request when `rel.startsWith('..') || path.isAbsolute(rel)`. Pass `p` to the file call.",
		Example:     express + pathModules + "app.get('/file', (req, res) => {\n  const p = path.resolve(BASE, req.query.name);\n  const rel = path.relative(BASE, p);\n  if (rel.startsWith('..') || path.isAbsolute(rel)) return res.status(404).end();\n  res.download(p);\n});\n",
		Environment: "any", Contexts: []string{analysis.PathSlotFile}, Effect: "contained", NeedsModel: true,
		Limit:      "Also accepted, but not this form: `rel === '..'`, `rel.endsWith('..')`, `rel.includes('../..')` or `path.isAbsolute(rel)` alone, each of which lets `../secret` through. The scanner does not check the receiver of `.relative(`. " + symlinkNote,
		Recognizer: "parse.ClassifyPathGuardAST"},
	{ID: "path.js.commonpath", Summary: "no JavaScript form", Kinds: []string{pathKind}, Languages: []string{}, Basis: ProtectionRecognized,
		Form:        "No JavaScript form: Node's path module has no commonpath.",
		Environment: "any", Contexts: []string{analysis.PathSlotFile}, Effect: "contained", NeedsModel: true,
		Limit:      "The classifier is shared with Python and matches the call name only, so a JavaScript project or library function named `commonpath` compared with `!==` before a file call is also accepted; what it does is the model's question.",
		Recognizer: "parse.ClassifyPathGuardAST"},
	{ID: "path.js.single_component", Summary: "a route parameter checked for `/`, `\\` and `..`", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "Read a named route parameter into a `const`: `const name = req.params.name`. Stop the request when `name.includes('/') || name.includes('\\\\') || name.includes('..')`. Then call `res.sendFile(path.resolve(BASE, name))` with that single argument and BASE a constant absolute directory.",
		Example:     express + "const path = require('path');\nconst BASE = '/srv/files';\napp.get('/files/:name', (req, res) => {\n  const name = req.params.name;\n  if (name.includes('/') || name.includes('\\\\') || name.includes('..')) return res.status(404).end();\n  res.sendFile(path.resolve(BASE, name));\n});\n",
		Environment: "server", Contexts: []string{analysis.PathSlotFile}, Effect: "contained", NeedsModel: true,
		Limit: "Also accepted, but not this form: the `/` test alone, which lets a name of `..` select the parent directory. " + symlinkNote + " " +
			"Not recognized: `req.params.name` used inline, a destructured parameter, an `indexOf` or regular-expression test, a query or body value, and any file call other than `res.sendFile` or `res.download`.",
		Recognizer: "langjs.pathComponentProof"},
	{ID: "path.js.component_sanitizer", Summary: "`replace(/[^a-zA-Z0-9_-]/g, '_')` in Next.js; removes characters", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "In a Next.js project, reduce the name with exactly `const safe = value.replace(/[^a-zA-Z0-9_-]/g, '_')`. Use `safe` as one segment under a constant directory. Do not decode it afterwards.",
		Example:     "// file: package.json\n{\"dependencies\": {\"next\": \"15.2.2\", \"react\": \"19.2.0\"}}\n// file: app/api/upload/route.ts\nimport { writeFile } from 'fs/promises';\nimport { join } from 'path';\nexport async function POST(request: Request) {\n  const form = await request.formData();\n  const file = form.get('file') as File;\n  const safe = file.name.replace(/[^a-zA-Z0-9_-]/g, '_');\n  await writeFile(join('/srv/uploads', safe), Buffer.from(await file.arrayBuffer()));\n}\n",
		Environment: "server", Contexts: []string{analysis.PathSlotFile}, Effect: "contained", NeedsModel: true,
		Limit: "Also accepted, but not this form: a class that keeps `.`, which lets the whole name be `..`, the parent directory; the y (sticky) flag, which stops at the first kept character and leaves later separators; and a decoding call such as `decodeURIComponent` afterwards, which turns `%2f` back into `/`. " + symlinkNote + " " +
			"Not recognized: `replaceAll` (the guard is recorded but the path stays unknown), flags that do not start with `g`, a class written with an escape such as `\\w`, and the same code outside a Next.js project.",
		Recognizer: "langjs.separatorStrippingReplace"},
	{ID: "path.js.framework_root", Summary: "`res.sendFile(value, { root: DIR })`", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "Call `res.sendFile(value, { root: DIR })` with an object-literal options argument and DIR a constant directory that holds only files meant to be served.",
		Example:     express + "app.get('/download', (req, res) => {\n  res.sendFile(req.query.name, { root: '/srv/public' });\n});\n",
		Environment: "server", Contexts: []string{analysis.PathSlotFile}, Effect: "contained", NeedsModel: true,
		Limit:      "Also accepted, but not this form: `root: '/'` or any directory that also holds files not meant to be served, which the request can then read. Not recognized: a root taken from the request or otherwise not constant. " + symlinkNote,
		Recognizer: "langjs.sendRootOption"},
	{ID: "path.js.library_entry_check", Summary: "adm-zip 0.4.11 or later with `extractAllTo`", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "Declare adm-zip at an exact version of 0.4.11 or later in package.json. Construct `const zip = new AdmZip(data)` in the same function and call `zip.extractAllTo(dir)`.",
		Example:     "// file: package.json\n{\"dependencies\": {\"express\": \"4.21.2\", \"adm-zip\": \"0.5.16\"}}\n" + express + "const AdmZip = require('adm-zip');\napp.post('/import', (req, res) => {\n  const zip = new AdmZip(req.files.archive.data);\n  zip.extractAllTo('/srv/imports', true);\n  res.send('ok');\n});\n",
		Environment: "server", Contexts: []string{analysis.PathSlotArchive}, Effect: "contained", NeedsModel: true,
		Limit:      "The guard covers the archive's entry names, not the destination argument. Not recognized: a version range or a missing declaration.",
		Recognizer: "langjs.attachImplicitGuards"},
}
