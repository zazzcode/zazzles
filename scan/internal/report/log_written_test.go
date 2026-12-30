package report

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// writtenPlaces are the places of code in which the reader gives a logged credential header a
// decided status, and that status. The body stands in %s.
var writtenPlaces = map[string]struct{ file, code, decided string }{
	"JavaScript, known route": {"depot.js", "const express = require('express');\nconst app = express();\n" + writtenJS + "app.post('/crates', (req, res) => {\n%s\n  res.end();\n});\n", "confirmed_data_exposure"},
	"JavaScript, unread package": {"depot.js", "const { dock } = require('harbor-kit');\nconst app = dock();\n" + writtenJS +
		"app.post('/crates', (req, reply) => {\n%s\n  reply.send('ok');\n});\n", "poor_practice"},
	"JavaScript, function that nobody calls": {"depot.js", "const { Hook } = require('harbor-kit');\n" + writtenJS +
		"class Guard extends Hook {\n  enter(req) {\n%s\n    return true;\n  }\n}\nmodule.exports = { Guard };\n", "poor_practice"},
	"TypeScript": {"depot.ts", "import express from 'express';\nconst app = express();\n" + writtenJS + "app.post('/crates', (req: any, res: any) => {\n%s\n  res.end();\n});\n", "confirmed_data_exposure"},
	"Flask": {"depot.py", "import logging\nfrom flask import Flask, request\napp = Flask(__name__)\nlog = logging.getLogger(__name__)\n" + writtenPython +
		"@app.post('/crates')\ndef show():\n%s\n    return 'ok'\n", "confirmed_data_exposure"},
	"Django": {"depot.py", "import logging\nfrom django.http import HttpResponse\nfrom django.urls import path\nlog = logging.getLogger(__name__)\n" + writtenPython +
		"def show(request):\n%s\n    return HttpResponse('ok')\n\nurlpatterns = [path('crates', show)]\n", "confirmed_data_exposure"},
	"PHP page": {"depot.php", "<?php\nfunction seal(&$v) { $v = 'x'; }\nfunction peek($v) { $v = 'x'; }\nfunction tidy($v) { if ($v) { $v = 'x'; } return $v; }\nfunction note($v) { error_log($v); return $v; }\nfunction wipe() { try { weigh(); } finally { unset($_SERVER['HTTP_AUTHORIZATION']); } }\n%s\n", "confirmed_data_exposure"},
	"Symfony": {"src/Depot.php", "<?php\nnamespace App\\Controller;\nuse Symfony\\Component\\HttpFoundation\\Request;\nuse Symfony\\Component\\HttpFoundation\\Response;\n" +
		"use Symfony\\Component\\Routing\\Attribute\\Route;\nuse Psr\\Log\\LoggerInterface;\nclass Depot {\n  public function __construct(private LoggerInterface $log) {}\n" +
		"  #[Route('/crates')]\n  public function show(Request $request) {\n%s\n    return new Response('ok');\n  }\n}\n", "poor_practice"},
	"Java": {"Depot.java", "import org.springframework.web.bind.annotation.RestController;\nimport org.springframework.web.bind.annotation.PostMapping;\nimport org.springframework.web.bind.annotation.RequestHeader;\n" +
		"import org.slf4j.Logger;\nimport org.slf4j.LoggerFactory;\n@RestController class Depot {\n  private static final Logger LOG = LoggerFactory.getLogger(Depot.class);\n" +
		"  @PostMapping(\"/crates\") public String show(@RequestHeader(\"Authorization\") String pass, @RequestHeader(\"Host\") String host) {\n%s\n    return \"ok\";\n  }\n}\n", "confirmed_data_exposure"},
}

const (
	writtenJS = "function seal(r) { r.headers.authorization = 'x'; }\nfunction tidy(v) { if (v) v = 'x'; console.log(v); }\nfunction note(v) { console.log(v); return v; }\nfunction wipe({ headers }) { delete headers.authorization; }\n" +
		"function hide(q) { for (const k of Object.keys(q)) { if (names.includes(k)) q[k] = 'x'; } }\nfunction weighed(q) { q.size = 2; }\nfunction strip({ req }) { delete req.headers.authorization; }\n"
	writtenPython = "def seal(r):\n    r.headers['Authorization'] = 'x'\n\ndef tidy(v):\n    if v:\n        v = 'x'\n    return v\n\ndef note(v):\n    log.info(v)\n    return v\n\ndef wipe(*, r):\n    del r.headers['Authorization']\n\n" +
		"def hide(q):\n    for k in q:\n        if k in names:\n            q[k] = 'x'\n\ndef weighed(q):\n    q['size'] = 2\n\ndef strip(ctx):\n    del ctx['req'].headers['Authorization']\n\n"
)

// writtenCases are bodies by language. In open a write to the name or field stands between the
// request and the log, or can: the record stays and is open. In decided there is no such write.
var writtenCases = []struct {
	places        []string
	open, decided map[string]string
}{
	{[]string{"JavaScript, known route", "JavaScript, unread package", "JavaScript, function that nobody calls", "TypeScript"}, map[string]string{
		// Another name of the object.
		"object, changed in a helper":      "const crate = { pass: req.headers.authorization, size: 1 };\nhide(crate);\nconsole.log(JSON.stringify(crate));",
		"object, changed by a second name": "const crate = { pass: req.headers.authorization };\nconst c2 = crate;\nif (size) c2.pass = 'x';\nconsole.log(crate);",
		"second name of a changed object":  "const crate = { pass: req.headers.authorization };\nconst c2 = crate;\nif (size) crate.pass = 'x';\nconsole.log(c2);",
		"list, changed in a loop":          "const rows = [{ pass: req.headers.authorization }];\nfor (const r of rows) r.pass = 'x';\nconsole.log(rows);",
		"list, changed in a function":      "const rows = [{ pass: req.headers.authorization }];\nrows.forEach((r) => { r[size.name] = 'x'; });\nconsole.log(rows);",
		"list, function by its name":       "const rows = [{ pass: req.headers.authorization }];\nrows.forEach(hide);\nconsole.log(rows);",
		"object in an object":              "const crate = { pass: req.headers.authorization };\nconst all = { crate };\ndelete all.crate.pass;\nconsole.log(crate.pass);",
		"field that is added":              "const crate = {};\ncrate.pass = req.headers.authorization;\nhide(crate);\nconsole.log(crate.pass);",
		// The request in an object.
		"request in an object":                    "const ctx = { req, size };\ndelete ctx.req.headers.authorization;\nconsole.log(req.headers.authorization);",
		"request in an argument":                  "strip({ req, size });\nconsole.log(req.headers.authorization);",
		"request in an argument, function inside": "const s = ({ req: r }) => { delete r.headers.authorization; };\ns({ req });\nconsole.log(req.headers.authorization);",
		"request from an unknown call":            "run(({ req: r }) => { delete r.headers.authorization; });\nconsole.log(req.headers.authorization);",
		"helper in a function inside":             "crates.forEach(() => { wipe(req); });\nconsole.log(req.headers.authorization);",
		// A function inside runs later than it stands.
		"log in a function inside":        "let pass = req.headers.authorization;\nconst say = () => console.log(pass);\nif (size) pass = 'x';\nsay();",
		"log in a function inside, field": "const say = () => console.log(req.headers.authorization);\ndelete req.headers.authorization;\nsay();",
		"log that runs later":             "let pass = req.headers.authorization;\nsetImmediate(() => console.log(pass));\npass = 'x';",
		"function called before its text": "cover();\nconsole.log(req.headers.authorization);\nfunction cover() { delete req.headers.authorization; }",
		// Nothing uses the result.
		"call under a condition":            "size && req.headers.delete('authorization');\nconsole.log(req.headers.authorization);",
		"call in a choice":                  "size ? void req.headers.delete('authorization') : stop();\nconsole.log(req.headers.authorization);",
		"call after a comma":                "stop(), req.headers.delete('authorization');\nconsole.log(req.headers.authorization);",
		"branch":                            "let pass = req.headers.authorization;\nif (pass) pass = 'x';\nconsole.log(pass);",
		"branch on another value":           "let pass = req.headers.cookie;\nif (req.ip) { pass = other; }\nconsole.log('p ' + pass);",
		"loop":                              "let pass = req.headers.authorization;\nfor (const c of crates) { pass = c; }\nconsole.log(pass);",
		"switch":                            "let pass = req.headers.authorization;\nswitch (size) { case 1: pass = ''; break; }\nconsole.log(pass);",
		"try":                               "let pass = req.headers.authorization;\ntry { pass = weigh(); } catch (e) { stop(); }\nconsole.log(pass);",
		"logical assignment":                "let pass = req.headers.authorization;\npass &&= 'set';\nconsole.log(pass);",
		"part of itself":                    "let pass = req.headers.authorization;\npass = pass.slice(7);\nconsole.log(pass);",
		"through another name":              "let pass = req.headers.authorization;\nconst part = pass.trim();\npass = part;\nconsole.log(pass);",
		"pattern":                           "let pass = req.headers.authorization;\nif (size) [pass] = ['x'];\nconsole.log(pass);",
		"destructured name":                 "let { authorization } = req.headers;\nif (authorization) authorization = 'x';\nconsole.log(authorization);",
		"function inside":                   "let pass = req.headers.authorization;\ncrates.forEach(() => { pass = 'x'; });\nconsole.log(pass);",
		"function inside, before":           "let pass;\nconst seal2 = () => { pass = 'x'; };\npass = req.headers.authorization;\nseal2();\nconsole.log(pass);",
		"function in a function":            "let pass = req.headers.authorization;\ncrates.forEach(() => { pass = 'x'; const g = () => { let pass = 1; }; });\nconsole.log(pass);",
		"parameter of one inside":           "const wipe = (r) => { delete r.headers.authorization; };\nwipe(req);\nconsole.log(req.headers.authorization);",
		"deleted field":                     "delete req.headers.authorization;\nconsole.log(req.headers.authorization);",
		"deleted under a condition":         "if (size) delete req.headers.authorization;\nconsole.log(req.headers.authorization);",
		"field of another name":             "const all = req.headers;\nall.authorization = 'x';\nconsole.log(req.headers.authorization);",
		"copy, then deleted":                "const pass = req.headers.authorization;\ndelete req.headers.authorization;\nconsole.log(pass);",
		"call on the headers":               "req.headers.set('authorization', 'x');\nconsole.log(req.headers.authorization);",
		"field of an object":                "const crate = { pass: req.headers.authorization };\nif (size) crate.pass = 'x';\nconsole.log(crate.pass);",
		"object with the field":             "const crate = { pass: req.headers.authorization };\ndelete crate.pass;\nconsole.log(crate);",
		"in a helper":                       "seal(req);\nconsole.log(req.headers.authorization);",
		"part given to a function inside":   "function set2(o, name) { o[name] = 'x'; }\nset2(req.headers, size.name);\nconsole.log(req.headers.authorization);",
		"computed key":                      "for (const z of crates) delete req.headers[z.toLowerCase()];\nconsole.log(req.headers.authorization);",
		"computed key of a computed part":   "req[part()].authorization = 'x';\nconsole.log(req.headers.authorization);",
		"computed key of an object":         "const crate = { pass: req.headers.authorization };\ncrate[size.name] = 'x';\nconsole.log(crate.pass);",
		"part or a new one":                 "(req.headers || {}).authorization = 'x';\nconsole.log(req.headers.authorization);",
		"element":                           "let pass = req.headers.authorization;\nconst all = [pass];\nall[0] = 'x';\nconsole.log(all[0]);",
		"start of a loop":                   "let pass = req.headers.authorization;\nfor (pass = 'x'; size(); ) {}\nconsole.log(pass);",
		"start of a loop, log in it":        "let pass = req.headers.authorization;\nfor (pass = 'x'; size(); ) { console.log(pass); }",
		"step of a loop":                    "let pass = req.headers.authorization;\nfor (let i = 0; i < 3; pass = 'x', i++) {}\nconsole.log(pass);",
		"finally":                           "let pass = req.headers.authorization;\ntry { weigh(); } finally { if (size) pass = 'x'; }\nconsole.log(pass);",
		"branch with a skipped part":        "let pass = 'a';\nif (size) { pass = req.headers.authorization; for (pass = 'x'; size(); ) {} }\nconsole.log(pass);",
		"method of a class inside":          "let pass = req.headers.authorization;\nclass Crate { seal() { pass = 'x'; } }\nnew Crate().seal();\nconsole.log(pass);",
		"function inside, skipped part":     "let pass = req.headers.authorization;\ncrates.forEach(() => { for (pass = 'x'; size(); ) {} });\nconsole.log(pass);",
		"function inside, before the log":   "let pass = req.headers.authorization;\ncrates.forEach(() => { pass = 'x'; }), console.log(pass);",
		"function inside, own name":         "crates.forEach((z) => { const { headers } = req; delete headers[z]; });\nconsole.log(req.headers.authorization);",
		"function inside, call":             "crates.forEach((z) => { req.headers.delete(z); });\nconsole.log(req.headers.authorization);",
		"destructured part":                 "const { headers } = req;\nheaders.authorization = 'x';\nconsole.log(req.headers.authorization);",
		"renamed part":                      "const { headers: all = {} } = req;\ndelete all.authorization;\nconsole.log(req.headers.authorization);",
		"request under another name":        "let r;\nr = req;\ndelete r.headers.authorization;\nconsole.log(req.headers.authorization);",
		"request under a chosen name":       "const r = size ? req : other;\nconst { headers } = r;\nheaders.authorization = 'x';\nconsole.log(req.headers.authorization);",
		"helper with a pattern":             "wipe(req);\nconsole.log(req.headers.authorization);",
		"helper with a pattern, other name": "const r = req;\nwipe(r);\nconsole.log(req.headers.authorization);",
		"helper with more arguments":        "seal(req, 1);\nconsole.log(req.headers.authorization);",
		"call on an object":                 "const crate = { pass: req.headers.authorization };\ncrate.clear();\nconsole.log(crate);",
	}, map[string]string{
		"other field, in a helper":              "const crate = { pass: req.headers.authorization };\nweighed(crate);\nconsole.log(crate);",
		"other field, second name":              "const crate = { pass: req.headers.authorization };\nconst c2 = crate;\nc2.size = 2;\nconsole.log(crate);",
		"other field, in a loop":                "const rows = [{ pass: req.headers.authorization }];\nfor (const r of rows) r.size = 2;\nconsole.log(rows);",
		"copied out of the object before":       "const crate = { pass: req.headers.authorization };\nconst pass = crate.pass;\ncrate.pass = 'x';\nconsole.log(pass);",
		"field of a new object":                 "const crate = { pass: req.headers.authorization };\nconst safe = { pass: crate.pass };\nsafe.pass = 'x';\nconsole.log(crate);",
		"other part of a request in an object":  "run(({ body }) => { body.x = 1; });\nconst ctx = { req };\nctx.req.body.x = 1;\nconsole.log(req.headers.authorization);",
		"function inside, no write":             "let pass = req.headers.authorization;\nconst say = () => console.log(pass);\nsay();",
		"own object with headers":               "const options = { headers: {} };\noptions.headers.authorization = req.headers.authorization;\nconsole.log(req.headers.authorization);",
		"call as a condition":                   "req.headers.accepts('x') && stop();\nconsole.log(req.headers.authorization);",
		"no write":                              "const pass = req.headers.authorization;\nconsole.log(pass);",
		"after the log":                         "let pass = req.headers.authorization;\nconsole.log(pass);\npass = 'x';",
		"after the log, loop":                   "let pass = req.headers.authorization;\nfor (const c of crates) { console.log(pass); pass = 'x'; }",
		"field, after the log":                  "console.log(req.headers.authorization);\ndelete req.headers.authorization;",
		"copy is written":                       "const pass = req.headers.authorization;\nlet part = pass;\nif (part) part = 'x';\nconsole.log(pass);",
		"copied before":                         "let pass = req.headers.authorization;\nconst raw = pass;\nif (pass) pass = 'x';\nconsole.log(raw);",
		"read again":                            "let pass = req.headers.authorization;\npass = req.headers.cookie;\nconsole.log(pass);",
		"name of an inner one":                  "const pass = req.headers.authorization;\ncrates.forEach((c) => { let pass = 'a'; pass = c; });\nconsole.log(pass);",
		"block of its own":                      "const pass = req.headers.authorization;\n{ let pass = 'a'; pass = 'b'; }\nconsole.log(pass);",
		"other object":                          "options.headers.authorization = req.headers.authorization;\nconsole.log(req.headers.authorization);",
		"other field of object":                 "const crate = { pass: req.headers.authorization };\ncrate.size = 1;\nconsole.log(crate.pass);",
		"addition":                              "let line = 'p ';\nline += req.headers.authorization;\nline += '.';\nconsole.log(line);",
		"call for other field":                  "req.headers.set('host', 'x');\nconsole.log(req.headers.authorization);",
		"other part given to a function inside": "function set2(o, name) { o[name] = 'x'; }\nset2(req.body, size.name);\nconsole.log(req.headers.authorization);",
		"item in another part":                  "req.body.items[size.name].size = 1;\nconsole.log(req.headers.authorization);",
		"computed key of another part":          "for (const z of crates) delete req.body[z.toLowerCase()];\nconsole.log(req.headers.authorization);",
		"computed key of another object":        "const crate = { pass: req.headers.authorization };\nconst other = {};\nother[size.name] = 'x';\nconsole.log(crate.pass);",
		"used as a key":                         "let pass = req.headers.authorization;\nseen[pass] = 1;\nconsole.log(pass);",
		"before the skipped part":               "let pass = req.headers.authorization;\nconsole.log(pass);\ntry { weigh(); } finally { pass = 'x'; }",
		"step of a loop, log in it":             "let pass = req.headers.authorization;\nfor (let i = 0; i < 3; pass = 'x', i++) { console.log(pass); }",
		"variable of a loop":                    "let pass = req.headers.authorization;\nfor (let pass = 0; pass < 3; pass++) {}\nconsole.log(pass);",
		"set after a skipped part":              "let pass;\nfor (pass = 'a'; size(); ) {}\npass = req.headers.authorization;\nconsole.log(pass);",
		"other destructured part":               "const { body } = req;\nbody.size = 1;\nconsole.log(req.headers.authorization);",
		"other field of a destructured part":    "const { headers } = req;\nheaders.host = 'x';\nconsole.log(req.headers.authorization);",
		"part of another object":                "const { headers } = options;\nheaders.authorization = 'x';\nconsole.log(req.headers.authorization);",
		"function inside, after the log":        "console.log(req.headers.authorization);\ncrates.forEach((z) => { const { headers } = req; delete headers[z]; });",
		"function inside, own object":           "const total = crates.reduce((all, z) => { all[z] = 1; return all; }, {});\nconsole.log(req.headers.authorization);",
		"object that has the request":           "const crate = { req, size: 1 };\ncrate[size.name] = 2;\nconsole.log(req.headers.authorization);",
		"name in an object":                     "let pass = req.headers.authorization;\nconst crate = { pass };\ncrate.pass = 'x';\nconsole.log(pass);",
		"call for another field of an object":   "const crate = { pass: req.headers.authorization };\ncrate.drop('size');\nconsole.log(crate.pass);",
		"call on a text":                        "let pass = req.headers.authorization;\npass.trim();\nconsole.log(pass);",
	}},
	{[]string{"JavaScript, known route", "TypeScript"}, map[string]string{
		"field":                   "req.headers.authorization = 'x';\nconsole.log(req.headers.authorization);",
		"field, with a key":       "req.headers['authorization'] = 'x';\nconsole.log(req.headers['authorization']);",
		"field under a condition": "if (size) req.headers.cookie = 'x';\nconsole.log(req.headers.cookie);",
		"all headers":             "req.headers = {};\nconsole.log(req.headers.authorization);",
		"key in a variable":       "req.headers[name] = 'x';\nconsole.log(req.headers.authorization);",
		"parameter of a helper":   "tidy(req.headers.authorization);",
	}, map[string]string{
		"other field":     "req.headers.host = 'x';\nconsole.log(req.headers.authorization);",
		"other part":      "req.body = {};\nconsole.log(req.headers.authorization);",
		"logged by right": "let pass = req.headers.authorization;\npass = note(pass);",
	}},
	{[]string{"Flask", "Django"}, map[string]string{
		"mapping, changed in a helper":  "    crate = {'key': request.headers['Authorization'], 'size': 1}\n    hide(crate)\n    log.info(crate)",
		"mapping, second name":          "    crate = {'key': request.headers['Authorization']}\n    c2 = crate\n    if size:\n        c2['key'] = 'x'\n    log.info(crate)",
		"list, changed in a loop":       "    rows = [{'key': request.headers['Authorization']}]\n    for r in rows:\n        r['key'] = 'x'\n    log.info(rows)",
		"request in an argument":        "    strip({'req': request})\n    log.info(request.headers['Authorization'])",
		"name in a condition":           "    if (every := request.headers):\n        every['Authorization'] = 'x'\n    log.info(request.headers['Authorization'])",
		"log in a function inside":      "    key = request.headers['Authorization']\n    def say():\n        log.info(key)\n    if size:\n        key = 'x'\n    say()",
		"log in a lambda":               "    say = lambda: log.info(request.headers['Authorization'])\n    del request.headers['Authorization']\n    say()",
		"log in a function given away":  "    def say():\n        log.info(request.headers['Authorization'])\n    run(say)\n    del request.headers['Authorization']",
		"call under a condition":        "    size and request.headers.pop('Authorization')\n    log.info(request.headers['Authorization'])",
		"case with a rest":              "    key = request.headers['Authorization']\n    match size:\n        case [_, *key]:\n            pass\n    log.info(key)",
		"case with a type":              "    key = request.headers['Authorization']\n    match size:\n        case str() as key:\n            pass\n    log.info(key)",
		"branch":                        "    key = request.headers['Authorization']\n    if key:\n        key = 'x'\n    log.info(key)",
		"branch, not None":              "    key = request.headers.get('Cookie')\n    if key is not None:\n        key = '-'\n    log.info('k %s', key)",
		"loop":                          "    key = request.headers['Authorization']\n    for crate in crates:\n        key = crate\n    log.info(key)",
		"loop over the name":            "    key = request.headers['Authorization']\n    for key in crates:\n        pass\n    log.info(key)",
		"try":                           "    key = request.headers['Authorization']\n    try:\n        key = weigh()\n    except ValueError:\n        pass\n    log.info(key)",
		"unpacking":                     "    key = request.headers['Authorization']\n    if size:\n        key, rest = 'x', 1\n    log.info(key)",
		"walrus":                        "    key = request.headers['Authorization']\n    if (key := 'x'):\n        pass\n    log.info(key)",
		"with":                          "    key = request.headers['Authorization']\n    if size:\n        with crate() as key:\n            pass\n    log.info(key)",
		"part of itself":                "    key = request.headers['Authorization']\n    key = key[7:]\n    log.info(key)",
		"deleted name":                  "    key = request.headers['Authorization']\n    if size:\n        del key\n    log.info(key)",
		"function inside":               "    key = request.headers['Authorization']\n    def seal2():\n        nonlocal key\n        key = 'x'\n    seal2()\n    log.info(key)",
		"field":                         "    request.headers['Authorization'] = 'x'\n    log.info(request.headers['Authorization'])",
		"field, other way to read":      "    request.headers['authorization'] = 'x'\n    log.info(request.headers.get('Authorization'))",
		"field under a condition":       "    if size:\n        request.headers['Cookie'] = 'x'\n    log.info(request.headers['Cookie'])",
		"deleted field":                 "    del request.headers['Authorization']\n    log.info(request.headers['Authorization'])",
		"all headers":                   "    request.headers = {}\n    log.info(request.headers['Authorization'])",
		"key in a variable":             "    request.headers[name] = 'x'\n    log.info(request.headers['Authorization'])",
		"call on the headers":           "    request.headers.pop('Authorization')\n    log.info(request.headers['Authorization'])",
		"field of another name":         "    every = request.headers\n    every['Authorization'] = 'x'\n    log.info(request.headers['Authorization'])",
		"field of a dictionary":         "    crate = {'key': request.headers['Authorization']}\n    crate['key'] = 'x'\n    log.info(crate['key'])",
		"dictionary with the field":     "    crate = {'key': request.headers['Authorization']}\n    del crate['key']\n    log.info(crate)",
		"result of a helper":            "    log.info(tidy(request.headers['Authorization']))",
		"in a helper":                   "    seal(request)\n    log.info(request.headers['Authorization'])",
		"computed key":                  "    for z in crates:\n        del request.headers[z.lower()]\n    log.info(request.headers['Authorization'])",
		"computed key of a mapping":     "    crate = {'key': request.headers['Authorization']}\n    crate[size.name] = 'x'\n    log.info(crate['key'])",
		"part or a new one":             "    (request.headers or {})['Authorization'] = 'x'\n    log.info(request.headers['Authorization'])",
		"while condition":               "    key = request.headers['Authorization']\n    while (key := weigh()):\n        pass\n    log.info(key)",
		"else of a for":                 "    key = request.headers['Authorization']\n    for z in crates:\n        pass\n    else:\n        key = 'x'\n    log.info(key)",
		"else of a while":               "    key = request.headers['Authorization']\n    while size:\n        pass\n    else:\n        key = 'x'\n    log.info(key)",
		"else of a loop, field":         "    for z in crates:\n        pass\n    else:\n        del request.headers['Authorization']\n    log.info(request.headers['Authorization'])",
		"except group":                  "    key = request.headers['Authorization']\n    try:\n        weigh()\n    except* ValueError:\n        key = 'x'\n    log.info(key)",
		"except name":                   "    key = request.headers['Authorization']\n    try:\n        weigh()\n    except ValueError as key:\n        pass\n    log.info(key)",
		"case name":                     "    key = request.headers['Authorization']\n    match size:\n        case key:\n            pass\n    log.info(key)",
		"body of a class":               "    class Crate:\n        request.headers['Authorization'] = 'x'\n    log.info(request.headers['Authorization'])",
		"function inside, skipped part": "    key = request.headers['Authorization']\n    def seal2():\n        nonlocal key\n        for z in crates:\n            pass\n        else:\n            key = 'x'\n    run(seal2)\n    log.info(key)",
		"function inside, own name":     "    def seal2():\n        every = request.headers\n        del every['Authorization']\n    run(seal2)\n    log.info(request.headers['Authorization'])",
		"request under another name":    "    r = request\n    del r.headers['Authorization']\n    log.info(request.headers['Authorization'])",
		"helper, argument by name":      "    wipe(r=request)\n    log.info(request.headers['Authorization'])",
		"call for the key":              "    crate = {'key': request.headers['Authorization']}\n    crate.pop('key', None)\n    log.info(crate)",
		"call on a mapping":             "    crate = {'key': request.headers['Authorization']}\n    crate.update(key='x')\n    log.info(crate)",
	}, map[string]string{
		"other key, in a helper":         "    crate = {'key': request.headers['Authorization']}\n    weighed(crate)\n    log.info(crate)",
		"other key, in a loop":           "    rows = [{'key': request.headers['Authorization']}]\n    for r in rows:\n        r['size'] = 2\n    log.info(rows)",
		"copied out of a mapping":        "    crate = {'key': request.headers['Authorization']}\n    key = crate['key']\n    crate['key'] = 'x'\n    log.info(key)",
		"function inside, called before": "    key = request.headers['Authorization']\n    def say():\n        log.info(key)\n    say()\n    key = 'x'",
		"loop over a call":               "    crate = {'key': request.headers['Authorization']}\n    for k in crate.keys():\n        pass\n    log.info(crate)",
		"no write":                       "    key = request.headers['Authorization']\n    log.info(key)",
		"after the log":                  "    key = request.headers['Authorization']\n    log.info(key)\n    key = 'x'",
		"after the log, loop":            "    key = request.headers['Authorization']\n    for crate in crates:\n        log.info(key)\n        key = 'x'",
		"field, after the log":           "    log.info(request.headers['Authorization'])\n    del request.headers['Authorization']",
		"copy is written":                "    key = request.headers['Authorization']\n    part = key\n    if part:\n        part = 'x'\n    log.info(key)",
		"copied before":                  "    key = request.headers['Authorization']\n    raw = key\n    if key:\n        key = 'x'\n    log.info(raw)",
		"local of an inner one":          "    key = request.headers['Authorization']\n    def other():\n        key = 'a'\n        return key\n    other()\n    log.info(key)",
		"comprehension":                  "    key = request.headers['Authorization']\n    sizes = [key for key in crates]\n    log.info(key)",
		"other field":                    "    request.headers['Host'] = 'x'\n    log.info(request.headers['Authorization'])",
		"other field by a call":          "    request.headers.pop('Host')\n    log.info(request.headers['Authorization'])",
		"other key of a mapping":         "    crate = {'key': request.headers['Authorization']}\n    crate['size'] = 1\n    log.info(crate['key'])",
		"addition":                       "    line = 'k '\n    line += request.headers['Authorization']\n    line += '.'\n    log.info(line)",
		"logged by right":                "    key = request.headers['Authorization']\n    key = note(key)",
		"computed key of another part":   "    request.form[size.lower()] = 'x'\n    log.info(request.headers['Authorization'])",
		"used as a key":                  "    key = request.headers['Authorization']\n    seen[key] = 1\n    log.info(key)",
		"before the skipped part":        "    key = request.headers['Authorization']\n    log.info(key)\n    for z in crates:\n        pass\n    else:\n        key = 'x'",
		"other name in an else":          "    key = request.headers['Authorization']\n    for z in crates:\n        pass\n    else:\n        other = 'x'\n    log.info(key)",
		"other name in an except group":  "    key = request.headers['Authorization']\n    try:\n        weigh()\n    except* ValueError:\n        other = 'x'\n    log.info(key)",
		"set after a skipped part":       "    for z in crates:\n        pass\n    else:\n        key = 'a'\n    key = request.headers['Authorization']\n    log.info(key)",
		"name of a class":                "    key = request.headers['Authorization']\n    class Crate:\n        key = 'x'\n    log.info(key)",
		"other part under another name":  "    r = request\n    r.form['key'] = 'x'\n    log.info(request.headers['Authorization'])",
		"name in a mapping":              "    key = request.headers['Authorization']\n    crate = {'key': key}\n    crate['key'] = 'x'\n    log.info(key)",
		"call for another key":           "    crate = {'key': request.headers['Authorization']}\n    crate.pop('size')\n    log.info(crate['key'])",
		"call that adds":                 "    crate = [request.headers['Authorization']]\n    crate.append('x')\n    log.info(crate)",
		"call on a text":                 "    key = request.headers['Authorization']\n    key.strip()\n    log.info(key)",
	}},
	{[]string{"PHP page"}, map[string]string{
		"closure that logs":          "$key = $_SERVER['HTTP_AUTHORIZATION'];\n$say = function () use (&$key) { error_log($key); };\nif ($size) $key = 'x';\n$say();",
		"reference of a closure":     "$crate = ['key' => $_SERVER['HTTP_AUTHORIZATION']];\n$hide = function (&$c) { $c['key'] = 'x'; };\n$hide($crate);\nerror_log(implode($crate));",
		"branch":                     "$key = $_SERVER['HTTP_AUTHORIZATION'];\nif ($key) { $key = 'x'; }\nerror_log($key);",
		"loop":                       "$key = $_SERVER['HTTP_COOKIE'];\nforeach ($crates as $c) { $key = $c; }\nerror_log('k ' . $key);",
		"loop over the name":         "$key = $_SERVER['HTTP_AUTHORIZATION'];\nforeach ($crates as $key) { }\nerror_log($key);",
		"loop over references":       "foreach ($_SERVER as $name => &$value) { $value = 'x'; }\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"switch":                     "$key = $_SERVER['HTTP_AUTHORIZATION'];\nswitch ($size) { case 1: $key = ''; break; }\nerror_log($key);",
		"try":                        "$key = $_SERVER['HTTP_AUTHORIZATION'];\ntry { $key = weigh(); } catch (\\Exception $e) { }\nerror_log($key);",
		"list":                       "$key = $_SERVER['HTTP_AUTHORIZATION'];\nif ($size) { [$key, $rest] = ['x', 1]; }\nerror_log($key);",
		"unset name":                 "$key = $_SERVER['HTTP_AUTHORIZATION'];\nif ($size) unset($key);\nerror_log($key);",
		"null assignment":            "$key = $_SERVER['HTTP_AUTHORIZATION'];\n$key ??= 'x';\nerror_log($key);",
		"reference":                  "$key = $_SERVER['HTTP_AUTHORIZATION'];\n$other = &$key;\n$other = 'x';\nerror_log($key);",
		"by reference":               "$key = $_SERVER['HTTP_AUTHORIZATION'];\nseal($key);\nerror_log($key);",
		"field":                      "$_SERVER['HTTP_AUTHORIZATION'] = 'x';\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"field under a condition":    "if ($size) $_SERVER['HTTP_AUTHORIZATION'] = 'x';\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"unset field":                "unset($rest, $_SERVER['HTTP_AUTHORIZATION']);\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"all of it":                  "$_SERVER = [];\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"key in a variable":          "$_SERVER[$name] = 'x';\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"unset key of an array":      "$crate = ['key' => $_SERVER['HTTP_AUTHORIZATION']];\nunset($crate['key']);\nerror_log($crate['key']);",
		"result of a helper":         "error_log(tidy($_SERVER['HTTP_AUTHORIZATION']));",
		"computed key":               "foreach ($crates as $z) unset($_SERVER['HTTP_' . strtoupper($z)]);\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"key in a constant":          "unset($_SERVER[CRATE]);\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"computed key of an array":   "$crate = ['key' => $_SERVER['HTTP_AUTHORIZATION']];\n$crate[strtolower($z)] = 'x';\nerror_log($crate['key']);",
		"finally":                    "$key = $_SERVER['HTTP_AUTHORIZATION'];\ntry { weigh(); } finally { if ($size) $key = 'x'; }\nerror_log($key);",
		"finally, field":             "try { weigh(); } finally { unset($_SERVER['HTTP_AUTHORIZATION']); }\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"catch name":                 "$key = $_SERVER['HTTP_AUTHORIZATION'];\ntry { weigh(); } catch (\\Exception $key) { }\nerror_log($key);",
		"count":                      "$key = $_SERVER['HTTP_AUTHORIZATION'];\n$key++;\nerror_log($key);",
		"closure":                    "array_walk($crates, function ($z) { unset($_SERVER[$z]); });\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"closure, before":            "$key = '';\n$seal = function () use (&$key) { $key = 'x'; };\n$key = $_SERVER['HTTP_AUTHORIZATION'];\n$seal();\nerror_log($key);",
		"skipped part of a function": "wipe();\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
	}, map[string]string{
		"other element, in a closure":  "$crate = ['key' => $_SERVER['HTTP_AUTHORIZATION']];\n$weighed = function (&$c) { $c['size'] = 2; };\n$weighed($crate);\nerror_log(implode($crate));",
		"no write":                     "$key = $_SERVER['HTTP_AUTHORIZATION'];\nerror_log($key);",
		"after the log":                "$key = $_SERVER['HTTP_AUTHORIZATION'];\nerror_log($key);\n$key = 'x';",
		"after the log, loop":          "$key = $_SERVER['HTTP_AUTHORIZATION'];\nforeach ($crates as $c) { error_log($key); $key = 'x'; }",
		"field, after the log":         "error_log($_SERVER['HTTP_AUTHORIZATION']);\nunset($_SERVER['HTTP_AUTHORIZATION']);",
		"copy is written":              "$key = $_SERVER['HTTP_AUTHORIZATION'];\n$part = $key;\nif ($part) $part = 'x';\nerror_log($key);",
		"copied before":                "$key = $_SERVER['HTTP_AUTHORIZATION'];\n$raw = $key;\nif ($key) $key = 'x';\nerror_log($raw);",
		"other field":                  "$_SERVER['HTTP_HOST'] = 'x';\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"other key of an array":        "$crate = ['key' => $_SERVER['HTTP_AUTHORIZATION']];\n$crate['size'] = 1;\nerror_log($crate['key']);",
		"by value":                     "$key = $_SERVER['HTTP_AUTHORIZATION'];\npeek($key);\nerror_log($key);",
		"addition":                     "$line = 'k ';\n$line .= $_SERVER['HTTP_AUTHORIZATION'];\n$line .= PHP_EOL;\nerror_log($line);",
		"logged by right":              "$key = $_SERVER['HTTP_AUTHORIZATION'];\n$key = note($key);",
		"computed key of another part": "$_POST[strtolower($z)] = 'x';\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"before the skipped part":      "$key = $_SERVER['HTTP_AUTHORIZATION'];\nerror_log($key);\ntry { weigh(); } finally { $key = 'x'; }",
		"set after a skipped part":     "$key = 'a';\ntry { weigh(); } finally { $key = 'x'; }\n$key = $_SERVER['HTTP_AUTHORIZATION'];\nerror_log($key);",
		"closure, other field":         "array_walk($crates, function ($z) { unset($_SERVER['HTTP_HOST']); });\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"function that is not called":  "function later() { unset($_SERVER['HTTP_AUTHORIZATION']); }\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"element that is added":        "$crate = ['key' => $_SERVER['HTTP_AUTHORIZATION']];\n$crate[] = 'x';\nerror_log($crate['key']);",
	}},
	{[]string{"Symfony"}, map[string]string{
		"call under a condition":  "$size && $request->headers->remove('Authorization');\n$this->log->info($request->headers->get('Authorization'));",
		"call with and":           "$size and $request->headers->remove('Authorization');\n$this->log->info($request->headers->get('Authorization'));",
		"call without a warning":  "@$request->headers->remove('Authorization');\n$this->log->info($request->headers->get('Authorization'));",
		"request in an array":     "$ctx = ['req' => $request];\n$ctx['req']->headers->remove('Authorization');\n$this->log->info($request->headers->get('Authorization'));",
		"branch":                  "$key = $request->headers->get('Authorization');\nif ($key) { $key = 'x'; }\n$this->log->info($key);",
		"field by a call":         "$request->headers->set('Authorization', 'x');\n$this->log->info($request->headers->get('Authorization'));",
		"removed":                 "if ($size) $request->headers->remove('Cookie');\n$this->log->info($request->headers->get('Cookie'));",
		"all headers":             "$request->headers->replace([]);\n$this->log->info($request->headers->get('Authorization'));",
		"property under a branch": "$this->key = $request->headers->get('Authorization');\nif ($size) $this->key = 'x';\n$this->log->info($this->key);",
		"closure":                 "array_map(function ($z) use ($request) { $request->headers->remove($z); }, $crates);\n$this->log->info($request->headers->get('Authorization'));",
		"closure, own name":       "array_map(function ($z) use ($request) { $every = $request->headers; $every->remove($z); }, $crates);\n$this->log->info($request->headers->get('Authorization'));",
		"finally":                 "try { weigh(); } finally { $request->headers->remove('Authorization'); }\n$this->log->info($request->headers->get('Authorization'));",
		"computed part":           "$request->$size = new HeaderBag();\n$this->log->info($request->headers->get('Authorization'));",
	}, map[string]string{
		"no write":                 "$this->log->info($request->headers->get('Authorization'));",
		"after the log":            "$this->log->info($request->headers->get('Authorization'));\n$request->headers->remove('Authorization');",
		"other field":              "$request->headers->set('Host', 'x');\n$this->log->info($request->headers->get('Authorization'));",
		"other property":           "$this->key = $request->headers->get('Authorization');\nif ($size) $this->size = 'x';\n$this->log->info($this->key);",
		"closure, other part":      "array_map(function ($z) use ($request) { $request->query->remove($z); }, $crates);\n$this->log->info($request->headers->get('Authorization'));",
		"headers of a response":    "$out = new Response();\n$out->headers->set('Authorization', 'x');\n$this->log->info($request->headers->get('Authorization'));",
		"call on the request":      "$request->setLocale('de');\n$this->log->info($request->headers->get('Authorization'));",
		"other call of the object": "$this->key = $request->headers->get('Authorization');\n$this->log->debug('x');\n$this->log->info($this->key);",
	}},
	// The Java reader follows a value up to the first write or branch and records nothing after it.
	{[]string{"Java"}, nil, map[string]string{
		"no write":      "    LOG.info(pass);",
		"after the log": "    LOG.info(pass);\n    pass = \"x\";",
	}},
}

func TestLogAfterAWriteStaysOpen(t *testing.T) {
	for _, group := range writtenCases {
		for _, place := range group.places {
			at := writtenPlaces[place]
			for want, cases := range map[string]map[string]string{"needs_review": group.open, at.decided: group.decided} {
				for name, body := range cases {
					t.Run(place+"/"+want+"/"+name, func(t *testing.T) {
						if got := writtenStatuses(t, at.file, strings.Replace(at.code, "%s", body, 1)); !slices.Equal(got, []string{want}) {
							t.Errorf("%v, want %s", got, want)
						}
					})
				}
			}
		}
	}
}

// Python reads some parts of a function in a second walk. That gives no second record of a line.
func TestLogAfterAWriteInAPartThatIsReadLater(t *testing.T) {
	at := writtenPlaces["Flask"]
	for name, write := range map[string]string{
		"else of a loop": "    for z in crates:\n        pass\n    else:\n        key = 'x'\n",
		"except group":   "    try:\n        weigh()\n    except* ValueError:\n        key = 'x'\n",
	} {
		body := "    key = request.headers['Authorization']\n" + write + "    log.info(key)"
		if got := writtenRecords(t, at.file, strings.Replace(at.code, "%s", body, 1)); !slices.Equal(got, []string{"needs_review"}) {
			t.Errorf("%s: %v, want one record that needs review", name, got)
		}
	}
}

// The value that reaches the log without a write decides, also beside one with a write.
func TestLogOfAWrittenAndAnUnwrittenValue(t *testing.T) {
	for place, body := range map[string]string{
		"JavaScript, known route": "let pass = req.headers.authorization;\nif (pass) pass = 'x';\nconsole.log(pass, req.headers.cookie);",
		"Flask":                   "    key = request.headers['Authorization']\n    if key:\n        key = 'x'\n    log.info('%s %s', key, request.headers['Cookie'])",
		"PHP page":                "$key = $_SERVER['HTTP_AUTHORIZATION'];\n$raw = $key;\nif ($key) $key = 'x';\nerror_log($key . $raw);",
	} {
		at := writtenPlaces[place]
		if got := writtenStatuses(t, at.file, strings.Replace(at.code, "%s", body, 1)); !slices.Equal(got, []string{at.decided}) {
			t.Errorf("%s: %v, want %s", place, got, at.decided)
		}
	}
}

// Code that puts a value into itself doubles the parts of the value with each line. The walk
// that marks them must not.
func TestLogWriteIntoAValueThatHoldsItself(t *testing.T) {
	for place, body := range map[string]string{
		"JavaScript, known route": "let crate = { a: req.headers.authorization };\n" + strings.Repeat("crate = { a: crate, b: crate };\n", 60) + "console.log(crate);",
		"Flask":                   "    crate = {'a': request.headers['Authorization']}\n" + strings.Repeat("    crate = {'a': crate, 'b': crate}\n", 60) + "    log.info(crate)",
		"PHP page":                "$crate = ['a' => $_SERVER['HTTP_AUTHORIZATION']];\n" + strings.Repeat("$crate = ['a' => $crate, 'b' => $crate];\n", 60) + "error_log(implode($crate));",
	} {
		at := writtenPlaces[place]
		if got := writtenStatuses(t, at.file, strings.Replace(at.code, "%s", body, 1)); !slices.Equal(got, []string{"needs_review"}) {
			t.Errorf("%s: %v, want needs_review", place, got)
		}
	}
}

// A function that leads to more writes than the reader looks at can write to any field.
func TestLogAfterMoreWritesThanTheReaderLooksAt(t *testing.T) {
	at := writtenPlaces["JavaScript, known route"]
	for want, writes := range map[string]int{"confirmed_data_exposure": 1000, "needs_review": 5000} {
		body := "const crate = {};\ncrates.forEach(() => {\n" + strings.Repeat("crate.size = 1;\n", writes) + "});\nconsole.log(req.headers.authorization);"
		if got := writtenStatuses(t, at.file, strings.Replace(at.code, "%s", body, 1)); !slices.Equal(got, []string{want}) {
			t.Errorf("%d writes: %v, want %s", writes, got, want)
		}
	}
}

// An entry looks at 65,536 writes that its walk does not meet, over all the functions that it enters.
// pack0 writes 500 fields of the body in a function inside, and each further function calls the one
// before it seven times.
func TestLogAfterMoreWritesThanOneEntryLooksAt(t *testing.T) {
	for place, code := range map[string]struct{ first, write, end, next, call, body string }{
		"JavaScript, known route": {"function pack0(box) { box.parts.forEach(() => {\n", "box.f%d = 1;\n", "}); }\n", "function pack%d(box) {\n%s}\n", "pack%d(box);\n",
			"pack%d(req.body);\nconsole.log(req.headers.authorization);"},
		"Flask": {"def pack0(box):\n    def fill():\n", "        box['f%d'] = 1\n", "    run(fill)\n\n", "def pack%d(box):\n%s\n", "    pack%d(box)\n",
			"    pack%d(request.form)\n    log.info(request.headers['Authorization'])"},
	} {
		at := writtenPlaces[place]
		for want, levels := range map[string]int{at.decided: 2, "needs_review": 3} {
			var all strings.Builder
			all.WriteString(code.first)
			for i := range 500 {
				fmt.Fprintf(&all, code.write, i)
			}
			all.WriteString(code.end)
			for i := range levels {
				fmt.Fprintf(&all, code.next, i+1, strings.Repeat(fmt.Sprintf(code.call, i), 7))
			}
			source := strings.Replace(at.code, "%s", fmt.Sprintf(code.body, levels), 1)
			source = strings.Replace(source, writtenHeads[place], all.String()+writtenHeads[place], 1)
			if got := writtenRecords(t, at.file, source); !slices.Equal(got, []string{want}) {
				t.Errorf("%s, %d levels: %v, want one record with %s", place, levels, got, want)
			}
		}
	}
}

// A write in a called function keeps eight keys behind the name. With more, any field there is meant.
func TestLogAfterAWriteBehindManyKeys(t *testing.T) {
	for want, keys := range map[string]int{"confirmed_data_exposure": 7, "needs_review": 8} {
		for place, form := range map[string][3]string{
			"JavaScript, known route": {"{ k: ", "const crate = %s{ pass: req.headers.authorization }%s;\nweighed(crate%s);\nconsole.log(crate%[3]s.pass);", ".k"},
			"Flask":                   {"{'k': ", "    crate = %s{'pass': request.headers['Authorization']}%s\n    weighed(crate%s)\n    log.info(crate%[3]s['pass'])", "['k']"},
		} {
			at := writtenPlaces[place]
			body := fmt.Sprintf(form[1], strings.Repeat(form[0], keys), strings.Repeat("}", keys), strings.Repeat(form[2], keys))
			if got := writtenRecords(t, at.file, strings.Replace(at.code, "%s", body, 1)); !slices.Equal(got, []string{want}) {
				t.Errorf("%s, %d keys: %v, want one record with %s", place, keys+1, got, want)
			}
		}
	}
}

// Where such a path is cut, the part of the request that it names still counts, and so does a request
// that stands behind the cut.
func TestLogAfterAWriteToThePartBehindManyKeys(t *testing.T) {
	for _, place := range []string{"JavaScript, known route", "JavaScript, unread package", "TypeScript", "Flask"} {
		at := writtenPlaces[place]
		for keys := 4; keys < 13; keys++ {
			bodies := []string{
				"run((ctx) => { wipe(ctx" + strings.Repeat(".a", keys) + "); });\nconsole.log(req.headers.authorization);",
				"const ctx = " + strings.Repeat("{ a: ", keys) + "req" + strings.Repeat(" }", keys) + ";\nwipe(ctx" + strings.Repeat(".a", keys) + ");\nconsole.log(req.headers.authorization);",
			}
			if place == "Flask" {
				bodies = []string{"    def fill(ctx):\n        seal(ctx" + strings.Repeat(".a", keys) + ")\n    run(fill)\n    log.info(request.headers['Authorization'])"}
			}
			for _, body := range bodies {
				if got := writtenRecords(t, at.file, strings.Replace(at.code, "%s", body, 1)); !slices.Equal(got, []string{"needs_review"}) {
					t.Errorf("%s, %d keys: %v, want one record that needs review:\n%s", place, keys, got, body)
				}
			}
		}
	}
}

// writtenWebs are functions that hand their arguments on to two others, with a function inside or a
// loop that writes. In %[1]d, %[2]d and %[3]d stand the numbers of the function and of the two, and in
// %[4]s the writes.
var writtenWebs = map[string]struct{ function, writes, start, log string }{
	"JavaScript, known route": {
		"function load%[1]d(deck, box, kit) { const rows = deck.rows || kit; box.parts.forEach((p) => { %[4]s load%[2]d(rows, p, kit); }); load%[3]d(deck, box, rows); }\n",
		"rows[p.id] = p; deck.last = rows;", "load0(req, res, req.headers);", "console.log(req.headers.authorization);"},
	"JavaScript, unread package": {
		"function load%[1]d(deck, box, kit) { const own = box.own, rows = kit; own.go = function (p) { %[4]s return load%[2]d(rows, own, p); }; load%[2]d(deck, own, rows); load%[3]d(own, deck, kit); }\n",
		"for (let i = 0; i < p.length; i++) { rows[i] = p[i]; deck.last = rows; }", "load0(req, reply, req.headers);", "console.log(req.headers.authorization);"},
	"Flask": {
		"def load%[1]d(deck, box, kit):\n    rows = deck['rows'] or kit\n    for p in box['parts']:\n        %[4]s\n        load%[2]d(rows, p, kit)\n    load%[3]d(deck, box, rows)\n\n",
		"rows[p['id']] = p; deck['last'] = rows", "    load0(request.form, request.args, request.headers)", "    log.info(request.headers['Authorization'])"},
	"PHP page": {
		"function load%[1]d(&$deck, &$box, &$kit) { $rows = &$deck['rows']; array_walk($box, function (&$p) use (&$rows, &$deck, &$kit) { %[4]s load%[2]d($rows, $p, $kit); }); load%[3]d($deck, $rows, $kit); }\n",
		"$rows[$p['id']] = $p; $deck['last'] = $rows; $kit[$p['id']] = 1;", "load0($_POST, $_GET, $_SERVER);", "error_log($_SERVER['HTTP_AUTHORIZATION']);"},
}

// Many small functions that call each other lead to the same few writes on many paths. To read them
// takes about as long as the same functions without the writes. The test compares the two, so a slow
// machine or the race detector does not change the answer.
func TestLogAfterManyFunctionsThatWrite(t *testing.T) {
	const functions = 200
	calls := map[string]func(i int) (int, int){
		"one after another": func(i int) (int, int) { return i + 1 + i*7%24, i + 1 + i*5%19 },
		"in circles":        func(i int) (int, int) { return (i*7 + 3) % functions, (i*5 + 1) % functions },
	}
	for place, web := range writtenWebs {
		for shape, next := range calls {
			t.Run(place+"/"+shape, func(t *testing.T) {
				at := writtenPlaces[place]
				read := func(writes, want string) time.Duration {
					var all strings.Builder
					for i := range functions {
						a, b := next(i)
						fmt.Fprintf(&all, web.function, i, a, b, writes)
					}
					source := strings.Replace(at.code, "%s", web.start+"\n"+web.log, 1)
					before, handler, _ := strings.Cut(source, writtenHeads[place])
					start := time.Now()
					got := writtenRecords(t, at.file, before+all.String()+writtenHeads[place]+handler)
					took := time.Since(start)
					if !slices.Equal(got, []string{want}) {
						t.Errorf("%v, want one record with %s", got, want)
					}
					return took
				}
				plain := read(map[string]string{"Flask": "pass"}[place], at.decided)
				if took := read(web.writes, "needs_review"); took > 8*plain+2*time.Second {
					t.Errorf("%d functions took %s, and %s without the writes", functions, took, plain)
				}
			})
		}
	}
}

// writtenHeads is where the handler starts.
var writtenHeads = map[string]string{"JavaScript, known route": "app.post(", "JavaScript, unread package": "app.post(", "Flask": "@app.post(", "PHP page": "load0("}

// writtenLoops are functions that call each other. first calls one of them, and log calls another one
// and logs after it. In %s of the functions stands the write.
var writtenLoops = map[string]struct {
	ext, head, functions, share, use, route, first, log string
	write, other                                        string
}{
	"JavaScript": {"js", "const express = require('express');\nconst app = express();\n",
		"function clearCrate(c) { %s; (c.parts || []).forEach((p) => clearAny(p)); }\nfunction clearAny(c) { if (c) clearCrate(c); }\n",
		"module.exports = { clearCrate, clearAny };\n", "const { clearCrate, clearAny } = require('./shared');\n", "app.post('/%s', (req, res) => {\n%s\n  res.end();\n});\n",
		"  clearCrate(req.body);", "  const crate = { pass: req.headers.authorization, parts: [] };\n  for (const c of [crate, req.query]) clearAny(c);\n  console.log(crate);",
		"delete c.pass", "c.size = 1"},
	"JavaScript, unread package": {"js", "const { dock } = require('harbor-kit');\nconst app = dock();\n",
		"function clearCrate(c) { %s; if (c.next) clearAny(c.next); }\nfunction clearAny(c) { return c && clearCrate(c); }\n",
		"module.exports = { clearCrate, clearAny };\n", "const { clearCrate, clearAny } = require('./shared');\n", "app.post('/%s', (req, reply) => {\n%s\n  reply.send('ok');\n});\n",
		"  clearCrate(req.body);", "  const crate = { pass: req.headers.authorization };\n  crates.forEach(() => clearAny(crate));\n  console.log(crate);",
		"c.pass = 'x'", "c.size = 1"},
	"TypeScript, three functions": {"ts", "import express from 'express';\nconst app = express();\n",
		"function pack(c: any) { %s; load(c.next); }\nfunction load(c: any) { stow(c); }\nfunction stow(c: any) { if (c) pack(c); }\n",
		"export { pack, load, stow };\n", "import { pack, load, stow } from './shared';\n", "app.post('/%s', (req: any, res: any) => {\n%s\n  res.end();\n});\n",
		"  pack(req.body);", "  const crate = { pass: req.headers.authorization };\n  [crate].forEach(stow);\n  console.log(crate);",
		"delete c.pass", "c.size = 1"},
	"Flask": {"py", "import logging\nfrom flask import Flask, request\napp = Flask(__name__)\nlog = logging.getLogger(__name__)\n",
		"def clear_crate(c):\n    %s\n    for p in c['parts']:\n        clear_any(p)\n\ndef clear_any(c):\n    if c:\n        clear_crate(c)\n\n",
		"", "from shared import clear_crate, clear_any\n", "@app.post('/%s')\ndef %[1]s():\n%s\n    return 'ok'\n\n",
		"    clear_crate(request.form)", "    crate = {'key': request.headers['Authorization'], 'parts': []}\n    def later():\n        clear_any(crate)\n    run(later)\n    log.info(crate)",
		"del c['key']", "c['size'] = 1"},
	"PHP page": {"php", "<?php\n",
		"function clear_crate(&$c) { %s; foreach ($c['parts'] as &$p) clear_any($p); }\nfunction clear_any(&$c) { if ($c) clear_crate($c); }\n",
		"", "", "/* %s */\n%s\n",
		"clear_crate($_POST);", "array_map(function ($i) { clear_any($_SERVER); }, $crates);\nerror_log($_SERVER['HTTP_AUTHORIZATION']);",
		"unset($c['HTTP_AUTHORIZATION'])", "$c['HTTP_HOST'] = 1"},
}

// Functions that call each other lead to the same writes, whichever of them is read first. So
// neither the order of routes, files and functions nor another call changes the record.
func TestLogAfterFunctionsThatCallEachOther(t *testing.T) {
	for place, code := range writtenLoops {
		decided := "confirmed_data_exposure"
		if place == "JavaScript, unread package" {
			decided = "poor_practice"
		}
		for want, write := range map[string]string{"needs_review": code.write, decided: code.other} {
			functions := fmt.Sprintf(code.functions, write)
			first, log := fmt.Sprintf(code.route, "first", code.first), fmt.Sprintf(code.route, "second", code.log)
			shared := functions + code.share
			if code.ext == "php" {
				shared = code.head + shared
			}
			apart := func(before, after string) map[string]string {
				return map[string]string{"shared." + code.ext: shared, "a_dock." + code.ext: code.head + code.use + before, "z_dock." + code.ext: code.head + code.use + after}
			}
			one := func(parts ...string) map[string]string {
				return map[string]string{"depot." + code.ext: code.head + strings.Join(parts, "")}
			}
			for order, files := range map[string]map[string]string{
				"log alone":                  one(functions, log),
				"log after the other route":  one(functions, first, log),
				"log before the other route": one(functions, log, first),
				"both in one route":          one(functions, fmt.Sprintf(code.route, "second", code.first+"\n"+code.log)),
				"log in the last file":       apart(first, log),
				"log in the first file":      apart(log, first),
			} {
				if got := writtenProject(t, files); !slices.Equal(got, []string{want}) {
					t.Errorf("%s, %s, %s: %v, want one record with %s", place, write, order, got, want)
				}
			}
		}
	}
}

// A helper that goes down a tree writes one field at any depth. Only a value in a field of that name
// is open.
func TestLogAfterAFunctionThatCallsItself(t *testing.T) {
	at := writtenPlaces["JavaScript, known route"]
	tree := "function trim(n) { %s; if (n.left) trim(n.left); if (n.right) trim(n.right); if (n.body) trim(n.body); if (n.next) trim(n.next); }\n"
	down := "function trim(n) { %s; for (const k in n) if (n[k]) trim(n[k]); }\n"
	for name, c := range map[string]struct{ function, write, crate, want string }{
		"field":                {tree, "delete n.pass", "{ pass: req.headers.authorization }", "needs_review"},
		"field, deep":          {tree, "delete n.pass", "{ left: { right: { next: { pass: req.headers.authorization } } } }", "needs_review"},
		"any key":              {down, "delete n.pass", "{ box: { box: { pass: req.headers.authorization } } }", "needs_review"},
		"other field":          {tree, "n.size = 1", "{ pass: req.headers.authorization }", "confirmed_data_exposure"},
		"other field, deep":    {tree, "n.size = 1", "{ left: { right: { next: { pass: req.headers.authorization } } } }", "confirmed_data_exposure"},
		"other field, any key": {down, "n.size = 1", "{ pass: req.headers.authorization }", "confirmed_data_exposure"},
	} {
		source := fmt.Sprintf(c.function, c.write) + strings.Replace(at.code, "%s", "trim(req.body);\nconst crate = "+c.crate+";\nfor (const c of [crate, req.query]) trim(c);\ncrates.forEach((c) => trim(c));\nconsole.log(crate);", 1)
		if got := writtenRecords(t, at.file, source); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s: %v, want one record with %s", name, got, c.want)
		}
	}
}

// writtenVisitors are a function that calls one of its own for each kind of crate, and those functions.
// In kind stand the number of the kind, the write of the value or nothing, and the calls that go down.
var writtenVisitors = map[string]struct{ open, each, end, kind, down, write, visit, entry, log string }{
	"JavaScript, known route": {"function tour(crate, tally) {\n  if (!crate) return;\n", "  if (crate.kind === %[1]d) tourKind%[1]d(crate, tally);\n", "}\n",
		"function tourKind%[1]d(crate, tally) { crate.mark%[1]d = tally.next; tally.seen%[1]d = 1; %[2]s%[3]s }\n", "tour(crate.%s, tally); ", "delete crate.pass; ",
		"tour(%s, { next: 1 });", "const load = { pass: req.headers.authorization, kind: 0 };", "console.log(%s);"},
	"JavaScript, unread package": {"const tour = (crate, tally) => {\n", "  if (crate.is%[1]d) return tourKind%[1]d(tally, crate);\n", "};\n",
		"function tourKind%[1]d(tally, crate) { crate.mark%[1]d = 1; tally.seen%[1]d = crate.size; %[2]s%[3]s }\n", "if (crate.%[1]s) tour(crate.%[1]s, tally); ", "crate.pass = 'x'; ",
		"crates.forEach(() => tour(%s, {}));", "const load = { pass: req.headers.authorization };", "console.log(%s);"},
	"Flask": {"def tour(crate, tally):\n    if not crate:\n        return\n", "    if crate['kind'] == %[1]d:\n        tour_kind%[1]d(crate, tally)\n", "\n",
		"def tour_kind%[1]d(crate, tally):\n    crate['mark%[1]d'] = tally['next']\n    tally['seen%[1]d'] = 1\n%[2]s%[3]s\n", "    tour(crate['%s'], tally)\n", "    del crate['pass']\n",
		"    tour(%s, {'next': 1})", "    load = {'pass': request.headers['Authorization'], 'kind': 0}", "    log.info(%s)"},
	"PHP page": {"function tour(&$crate, &$tally) {\n", "  if ($crate['kind'] === %[1]d) tour_kind%[1]d($crate, $tally);\n", "}\n",
		"function tour_kind%[1]d(&$crate, &$tally) { $crate['mark%[1]d'] = $tally['next']; $tally['seen%[1]d'] = 1; %[2]s%[3]s }\n", "tour($crate['%s'], $tally); ", "unset($crate['pass']); ",
		"tour(%s, $tally);", "$load = ['pass' => $_SERVER['HTTP_AUTHORIZATION'], 'kind' => 0];", "error_log(%s);"},
}

// A visitor has one function for each kind of crate. Each writes a field, and many ways lead to it. The
// field is listed once, so a value in another one stays decided, however many kinds there are.
func TestLogAfterAVisitorWithManyKinds(t *testing.T) {
	down := [][]string{{"body"}, {"first", "rest"}, {"params", "body"}, {"callee", "args"}, {"object", "property"}, {"left", "right"}, {"cond", "yes", "no"}, {"init", "step"}}
	// The form of a body and a log, and the names of what is visited and logged.
	header := map[string][2]string{"Flask": {"request.form", "request.headers['Authorization']"}, "PHP page": {"$_POST", "$_SERVER['HTTP_AUTHORIZATION']"}}
	entry := map[string]string{"PHP page": "$load"}
	for place, code := range writtenVisitors {
		at := writtenPlaces[place]
		for _, kinds := range []int{4, 6, 7, 8, 20, 60} {
			if kinds > 20 && place != "Flask" {
				continue // enough to see that the number does not matter
			}
			visited, logged, load := "req.body", "req.headers.authorization", "load"
			if h, ok := header[place]; ok {
				visited, logged = h[0], h[1]
			}
			if e, ok := entry[place]; ok {
				load = e
			}
			functions := func(writes int) []string {
				all := []string{code.open}
				for i := range kinds {
					all[0] += fmt.Sprintf(code.each, i)
				}
				all[0] += code.end
				for i := range kinds {
					write, calls := "", ""
					if i == writes {
						write = code.write
					}
					for _, key := range append([]string{fmt.Sprintf("part%d", i)}, down[i%len(down)]...) {
						calls += fmt.Sprintf(code.down, key)
					}
					all = append(all, fmt.Sprintf(code.kind, i, write, calls))
				}
				return all
			}
			visit := func(what string) string { return fmt.Sprintf(code.visit, what) }
			log := func(what string) string { return fmt.Sprintf(code.log, what) }
			for name, c := range map[string]struct {
				writes int
				body   string
				want   string
			}{
				"log after":                    {-1, visit(visited) + "\n" + log(logged), at.decided},
				"log before":                   {-1, log(logged) + "\n" + visit(visited), at.decided},
				"visited value":                {-1, code.entry + "\n" + visit(load) + "\n" + log(load), at.decided},
				"visited value, field written": {kinds - 1, code.entry + "\n" + visit(load) + "\n" + log(load), "needs_review"},
			} {
				if place == "PHP page" && c.body == code.entry+"\n"+visit(load)+"\n"+log(load) {
					c.body = code.entry + "\n" + visit(load) + "\n" + log("implode($load)")
				}
				all := functions(c.writes)
				for _, order := range []string{"in order", "backwards"} {
					source := strings.Replace(at.code, "%s", c.body, 1)
					if head := writtenHeads[place]; place != "PHP page" {
						source = strings.Replace(source, head, strings.Join(all, "")+head, 1)
					} else {
						source = strings.Replace(source, c.body, strings.Join(all, "")+c.body, 1)
					}
					if got := writtenRecords(t, at.file, source); !slices.Equal(got, []string{c.want}) {
						t.Errorf("%s, %d kinds, %s, %s: %v, want one record with %s", place, kinds, name, order, got, c.want)
					}
					slices.Reverse(all)
				}
			}
		}
	}
}

// Functions that call each other come to a value at some depth. A write there counts, whatever stands
// in front of the value, and a write to another field does not.
func TestLogAfterALoopThatComesToTheValue(t *testing.T) {
	at := writtenPlaces["JavaScript, known route"]
	const header, entry = "console.log(req.headers.authorization);", "const load = { pass: req.headers.authorization, rows: [] };\n"
	for name, c := range map[string]struct{ write, before, given, log, want string }{
		"headers in a field":             {"delete c.head.authorization", "", "{ head: req.headers }", header, "needs_review"},
		"headers in fields":              {"delete c.head.authorization", "", "{ next: { body: { head: req.headers } } }", header, "needs_review"},
		"headers behind the name body":   {"delete c.body.authorization", "", "{ next: { next: { body: req.headers } } }", header, "needs_review"},
		"headers in a known object":      {"delete c.head.authorization", "const dock = { next: { head: req.headers } };\n", "dock", header, "needs_review"},
		"call on the headers":            {"c.head.delete('authorization')", "", "{ next: { head: req.headers } }", header, "needs_review"},
		"call, the same name in front":   {"c.next.next.drop('authorization')", "const dock = { next: { body: { next: { next: req.headers } } } };\n", "dock", header, "needs_review"},
		"request in a field":             {"c.from.headers = {}", "", "{ next: { from: req } }", header, "needs_review"},
		"call on the headers of one":     {"c.headers.delete('authorization')", "", "{ next: { body: req } }", header, "needs_review"},
		"value in a field":               {"delete c.box.pass", entry, "{ next: { box: load } }", "console.log(load);", "needs_review"},
		"call on a value in a field":     {"c.box.drop('pass')", entry, "{ body: { box: load } }", "console.log(load);", "needs_review"},
		"value in a field body":          {"if (c.body) delete c.body.pass", entry, "{ next: { body: load } }", "console.log(load);", "needs_review"},
		"value in fields body":           {"if (c.body && c.body.body) c.body.body.drop('pass')", entry, "{ next: { body: { body: load } } }", "console.log(load.pass);", "needs_review"},
		"any field of a value":           {"c.box[size.name] = 1", entry + "const dock = { next: { box: load } };\n", "dock", "console.log(load);", "needs_review"},
		"other field of the headers":     {"delete c.head.host", "", "{ next: { head: req.headers } }", header, "confirmed_data_exposure"},
		"other field, known object":      {"c.head.size = 1", "const dock = { next: { head: req.headers } };\n", "dock", header, "confirmed_data_exposure"},
		"other field of the request":     {"c.size = 1", "", "req", header, "confirmed_data_exposure"},
		"other field of a value":         {"c.box.size = 1", entry, "{ next: { box: load } }", "console.log(load);", "confirmed_data_exposure"},
		"call on a list, not the value":  {"c.rows.push(1)", entry, "load", "console.log(load);", "confirmed_data_exposure"},
		"call for another field, deeper": {"c.box.drop('size')", entry, "{ next: { box: load } }", "console.log(load);", "confirmed_data_exposure"},
	} {
		functions := []string{"function load1(c) { if (c) load2(c); }\n", "function load2(c) { " + c.write + "; load3(c); }\n", "function load3(c) { load1(c.next); load1(c.body); }\n"}
		for _, order := range []string{"in order", "backwards"} {
			body := c.before + "crates.forEach(() => load1(" + c.given + "));\n" + c.log
			if got := writtenRecords(t, at.file, strings.Join(functions, "")+strings.Replace(at.code, "%s", body, 1)); !slices.Equal(got, []string{c.want}) {
				t.Errorf("%s, %s: %v, want one record with %s", name, order, got, c.want)
			}
			slices.Reverse(functions)
		}
	}
}

// writtenStatuses are the different statuses of the log records.
func writtenStatuses(t *testing.T, file, source string) []string {
	t.Helper()
	got := writtenRecords(t, file, source)
	slices.Sort(got)
	return slices.Compact(got)
}

func writtenRecords(t *testing.T, file, source string) []string {
	t.Helper()
	return writtenProject(t, map[string]string{file: source})
}

func writtenProject(t *testing.T, files map[string]string) []string {
	t.Helper()
	root := t.TempDir()
	for file, source := range files {
		path := filepath.Join(root, file)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	Enrich(r)
	var got []string
	for i, u := range r.Uses {
		if u.Kind == "log_sink_candidate" {
			got = append(got, r.Findings[i].Status)
		}
	}
	return got
}
