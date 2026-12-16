package langjs

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestConfiguredSecretLogging(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "server.ts", `
import express from 'express'
import { publish } from './integration'
const app = express()
app.post('/events', async (req, res) => {
  await publish(req.body.record)
  res.end()
})
`)
	writeSource(t, root, "integration.ts", `
import logger from './reporter'
export async function publish(payload: unknown, target = process.env['DELIVERY_CHANNEL']) {
  const endpoint = target
  await fetch(endpoint, { method: 'POST', body: JSON.stringify(payload) })
  logger.info('Dispatched to ' + target)
}

`)
	writeSource(t, root, "reporter.ts", `import winston from 'winston'; export default winston.createLogger({})`)
	report, err := Analyze(root, "server.ts")
	if err != nil {
		t.Fatal(err)
	}
	uses := logUses(report)
	if len(uses) != 1 {
		t.Fatalf("expected one configured-secret log record, got %d", len(uses))
	}
	u := uses[0]
	if len(u.Dependencies) != 2 || u.Dependencies[0].Source.Kind != "configuration_source" ||
		!strings.Contains(u.Dependencies[0].Source.Text, "DELIVERY_CHANNEL") ||
		u.Dependencies[0].SinkSlot != "log_content" || u.Dependencies[1].SinkSlot != "configured_destination" ||
		u.Dependencies[0].Source != u.Dependencies[1].Source {
		t.Fatalf("configuration provenance missing: %+v", u.Dependencies)
	}
}

func TestConfiguredSecretLoggingControls(t *testing.T) {
	cases := []struct{ name, prefix, body, slot, role string }{
		{"logging before HTTP call", "", "const x=process.env.CHANNEL; console.info({target:x}); fetch(x)", analysis.ConfiguredContent, analysis.ConfiguredDestination},
		{"URL hostname", "", "const x=process.env.X; fetch(x); console.info(new URL(x).hostname)", analysis.ConfiguredURLMetadata, analysis.ConfiguredDestination},
		{"mixed URL metadata and raw content", "", "const x=process.env.X; fetch(x); console.info(new URL(x).hostname,x)", analysis.ConfiguredContent, analysis.ConfiguredDestination},
		{"bound config and auth header", "import config from 'config';", "const x=config.get('service.identity'); fetch('https://api.example',{headers:{'Authorization':'Bearer '+x}}); console.error(x)", analysis.ConfiguredContent, analysis.ConfiguredAuthorization},
		{"derived length", "", "const x=process.env.X; fetch(x); console.info(x.length)", analysis.ConfiguredNonContent, analysis.ConfiguredDestination},
		{"unresolved mask", "", "const x=process.env.X; fetch(x); console.info(sanitize(x))", analysis.ConfiguredUnknownContent, analysis.ConfiguredDestination},
		{"unverified URL parser", "const URL = class { constructor(value){this.hostname=value} };", "const x=process.env.X; fetch(x); console.info(new URL(x).hostname)", analysis.ConfiguredUnknownContent, analysis.ConfiguredDestination},
		{"module alias", "const configured=process.env.X;export const alias=configured;", "fetch(alias);console.log(alias)", analysis.ConfiguredContent, analysis.ConfiguredDestination},
		{"signing key", "import jwt from 'jsonwebtoken';", "const x=process.env.MATERIAL;jwt.sign({id:1},x);console.warn(x)", analysis.ConfiguredContent, analysis.ConfiguredSigningKey},
		{"unused environment", "", "console.info(process.env.PORT)", "", ""},
		{"body only", "", "const x=process.env.X; fetch('https://api.example',{body:x}); console.info(x)", "", ""},
		{"non-authentication header", "", "const x=process.env.X; fetch('https://api.example',{headers:{'User-Agent':x}}); console.info(x)", "", ""},
		{"distinct read of same key", "", "const x=process.env.X; fetch(x); console.info(process.env.X)", "", ""},
		{"separate helper acquisitions", "function configValue(){return process.env.X}", "const a=configValue(), b=configValue();fetch(a);console.info(b)", "", ""},
		{"explicit helper override", "function publish(x=process.env.X){fetch(x);console.info(x)}", "publish('https://api.example')", "", ""},
		{"explicit undefined", "function publish(x=process.env.X){fetch(x);console.info(x)}", "publish(undefined)", analysis.ConfiguredContent, analysis.ConfiguredDestination},
		{"opposing branches", "", "const x=process.env.X; if(req.query.flag){fetch(x)}else{console.info(x)}", "", ""},
		{"reassigned operand", "", "let x=process.env.X;fetch(x);x='changed';console.info(x)", "", ""},
		{"fake fetch", "const fetch=(v)=>v;", "const x=process.env.X; fetch(x); console.info(x)", "", ""},
		{"fake logger", "const log={info(){}};", "const x=process.env.X; fetch(x); log.info(x)", "", ""},
		{"shadowed configuration read", "", "const process={env:{X:'public'}}; const x=process.env.X; fetch(x); console.info(x)", "", ""},
		{"unrelated field in same object", "", "const x=process.env.X; const o={x,label:'sent'}; fetch(x); console.info(o.label)", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeSource(t, root, "server.js", "import express from 'express';"+tc.prefix+"\nconst app=express();app.post('/event',(req,res)=>{"+tc.body+";res.end()})")
			report, err := Analyze(root, "server.js")
			if err != nil {
				t.Fatal(err)
			}
			uses := logUses(report)
			if tc.slot == "" {
				if len(uses) != 0 {
					t.Fatalf("unexpected log use at %s", uses[0].Sink.Text)
				}
				return
			}
			if len(uses) != 1 {
				t.Fatalf("expected one log record, got %d", len(uses))
			}
			slots := map[string]bool{}
			for _, d := range uses[0].Dependencies {
				slots[d.SinkSlot] = true
			}
			if !slots[tc.slot] || !slots[tc.role] {
				t.Fatalf("slots=%v, expected %s and %s", slots, tc.slot, tc.role)
			}
		})
	}
}

// A log call that also writes a configured value whose use is not known is never
// recorded as a log of derived facts only.
func TestLogOfAConfiguredValueWithoutAKnownUse(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		onlyFact   bool
	}{
		{"method", "new Client().send(url); console.info(url, key.length)", false},
		{"unknown client", "client.post(url); console.info(`${url} ${key.length}`)", false},
		{"unknown call before the log", "client.post(url); console.info(mask(url), key.length)", false},
		{"two calls of one log line", "note(key.length); note(url)", false},
		{"length alone", "client.post(url); console.info(key.length)", true},
		{"two lengths", "client.post(url); console.info(url.length, key.length)", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeSource(t, root, "server.js", `import express from 'express'; import client from 'some-client';
class Client { send(u) { return fetch(u) } }
function note(x) { console.info(x) }
const app = express();
app.post('/event', (req, res) => {
  const url = process.env.HOOK_URL, key = process.env.API_KEY;
  fetch('https://api.example', { headers: { Authorization: key } });
  `+tc.body+`;
  res.end();
})`)
			report, err := Analyze(root, "server.js")
			if err != nil {
				t.Fatal(err)
			}
			uses := logUses(report)
			if len(uses) != 1 {
				t.Fatalf("expected one log record, got %d", len(uses))
			}
			fact := true
			for _, d := range uses[0].Dependencies {
				fact = fact && d.SinkSlot != analysis.ConfiguredContent && d.SinkSlot != analysis.ConfiguredUnknownContent
			}
			if fact != tc.onlyFact {
				t.Errorf("only a derived fact = %v, want %v", fact, tc.onlyFact)
			}
		})
	}
}

// A log call of a derived fact that also writes a value that is not known is never
// recorded as a log of derived facts only, and the record says why.
func TestLogOfAnUnknownValueBesideAFact(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		onlyFact   bool
	}{
		{"name of the module", "console.info(made, key.length)", false},
		{"name that a function sets again", "console.info(token, key.length)", false},
		{"imported name", "console.info(IMPORTED, key.length)", false},
		{"table entry", "console.info(URLS[req.query.k], key.length)", false},
		{"property", "console.info(S.url, key.length)", false},
		{"exception", "try { load() } catch (e) { console.info(e.message, key.length) }", false},
		{"exception with a name that had a value", "const e = 1; try { load() } catch (e) { console.info(e, key.length) }", false},
		{"result of an unknown call", "console.info(load('x'), key.length)", false},
		{"result of a project function", "console.info(stored(), key.length)", false},
		{"local variable", "const x = made; console.info(x, key.length)", false},
		{"loop variable with a name that had a value", "let x = 'a'; for (x of made) { console.info(x, key.length) }", false},
		{"list that gets the value", "const x = []; x.push(made); console.info(x, key.length)", false},
		{"object that gets the value", "const x = { a: 'b' }; x.a = made; console.info(x.a, key.length)", false},
		{"template", "console.info(`${made} ${key.length}`)", false},
		{"json", "console.info(JSON.stringify(made), key.length)", false},
		{"field of a logger", "logger.info('x', { n: key.length, hook: made })", false},
		{"two runs of one log line", "note(key.length); note(made)", false},
		{"configured value stored deep in an object", "const x = { a: {} }; x.a.hook = process.env.HOOK; console.info(x, key.length)", false},
		{"Object.assign", "const x = {}; Object.assign(x, { hook: process.env.HOOK }); console.info(x, key.length)", false},
		{"function of a library that fills an object", "const x = {}; _.merge(x, { hook: process.env.HOOK }); console.info(x, key.length)", false},
		{"Reflect.set", "const x = {}; Reflect.set(x, 'hook', made); console.info(x, key.length)", false},
		{"second name of a list", "const x = [], y = x; y.push(made); console.info(x, key.length)", false},
		{"object target", "let x = 'a'; ({ x } = made); console.info(x, key.length)", false},
		{"list target", "let y, x = 'a'; [y, x] = made; console.info(x, key.length)", false},
		{"list target in a branch", "let y, x = 'a'; if (req.query.q) { [y, x] = made } console.info(x, key.length)", false},
		{"target with a property", "const x = {}; ({ a: x.a } = made); console.info(x, key.length)", false},
		{"inner function that sets the name", "let x = 'a'; const set = () => { x = made }; set(); console.info(x, key.length)", false},
		{"later round of a loop", "let x = 'a'; while (load()) { console.info(x, key.length); x = made }", false},
		{"name that a try sets before it fails", "let x = 'a'; try { x = made; load() } catch (e) { console.info(x, key.length) }", false},
		{"names of a loop over a list", "let x = 'a'; for (const { x } of made) { console.info(x, key.length) }", false},
		{"the request", "console.info(req, key.length)", false},
		{"property of the request", "console.info(req.user.token, key.length)", false},
		{"session of the request", "console.info(req.session.token, key.length)", false},
		{"application of the request", "console.info(req.app.locals.secret, key.length)", false},
		{"raw headers of the request", "console.info(req.rawHeaders, key.length)", false},
		{"address of the request", "console.info(req.url, key.length)", false},
		{"request field without a record", "console.info(req.params.id, key.length)", false},
		{"values of a child logger", "child.info('sent ' + key.length)", false},
		{"base values of a logger", "based.info('sent ' + key.length)", false},
		{"default values of a logger", "meta.info('sent ' + key.length)", false},

		{"length alone", "console.info(key.length)", true},
		{"literal and constants", "console.info('a', VERSION, LIMIT, true, null, undefined, key.length)", true},
		{"template with known parts", "console.info(`a ${VERSION} ${key.length}`)", true},
		{"local number", "const n = 5; console.info(n, key.length)", true},
		{"length of an unknown value", "console.info(made.length, key.length)", true},
		{"boolean of an unknown value", "console.info(Boolean(made), !made, made === 'a', typeof made, key.length)", true},
		{"choice by an unknown value", "console.info(made ? 'a' : 'b', key.length)", true},
		{"object and json", "console.info(JSON.stringify({ n: key.length, v: VERSION }))", true},
		{"level", "logger.log('info', 'length ' + key.length)", true},
		{"constant of numbers", "console.info(WEEK, key.length)", true},
		{"text that a function gets", "const x = 'a'; load(x); console.info(x, key.length)", true},
		{"child logger with known values", "named.info('sent ' + key.length)", true},

		{"copy of an array that gets the key", "const a = ['x'], b = a.slice(0); b.push('--token', key); console.info(b, key.length)", false},
		{"entries that get the key", "const x = made; x.forEach(r => { r.token = key }); console.info(x, key.length)", false},
		{"constant of a block", "{ const HIDDEN = 'a' } console.info(HIDDEN, key.length)", false},
		{"second constant with the name", "const n = 5; { const n = made; console.info(n, key.length) }", false},
		{"spread", "console.info(...made, key.length)", false},
		{"object in the place of the level", "logger.log({ level: 'info', message: made }, key.length)", false},
		{"spread in the place of the level", "logger.log(...made, 'length ' + key.length)", false},
		{"property of an object that is made with a length", "const x = load(key.length); console.info(x.token, key.length)", false},
		{"entry of a list with a length", "const x = [made, key.length]; console.info(x[0], key.length)", false},
		{"key that is computed", "console.info({ [made]: 1 }, key.length)", false},
		{"prefix of a logger", "prefixed.info('sent ' + key.length)", false},
		{"second logger with the name of the first", "switch (made) { case 'a': const base = pino({ base: { hook: process.env.HOOK } }); base.info('sent ' + key.length) }", false},
		{"function with the name of a builtin", "{ const { String } = made; console.info(String('a'), key.length) }", false},
		{"class with the name of a builtin", "{ const Boolean = made; console.info(Boolean(made), key.length) }", false},
		{"console with a second binding", "class console {} console.info(key.length)", false},
		{"TypeScript: type with the name of a builtin object", "type String = number; type T = [String, keyof JSON]; console.info(String(1), key.length)", true},
		{"class with the name of a builtin object", "class JSON { static stringify(x) { return made } } console.info(JSON.stringify(1), key.length)", false},
		{"options that another package makes", "routed.info('sent ' + key.length)", false},
		{"prefix of a child logger", "renamed.info('sent ' + key.length)", false},
		{"options of a logger that can change", "late.info('sent ' + key.length)", false},

		{"host of an address", "console.info(new URL(process.env.HOOK).hostname, key.length)", true},
		{"local length", "const n = key.length; console.info(`${n}`, { n })", true},
		{"length among two choices", "console.info(made === 'a' ? key.length : 0)", true},

		// Harmless, but the line does not show it. These lines stay in Review.
		{"project function with a constant result", "console.info(fixed(), key.length)", false},
		{"variable that is no const", "let x = 'a'; console.info(x, key.length)", false},
		{"time", "console.info(Date.now(), key.length)", false},
		{"request field", "console.info(req.body.email, req.path, req.method, key.length)", false},
		{"name that a closed loop has too", "for (const x of made) { load() } const x = 'a'; console.info(x, key.length)", false},
		{"counter of a loop", "for (let i = 0; i < 3; i++) { console.info(i, key.length) }", false},
		{"date", "console.info(new Date(), new Date().toISOString(), key.length)", false},
		{"method of known text", "console.info('*'.repeat(key.length))", false},
		{"object that gets known values", "const x = {}; x.n = key.length; x.v = VERSION; console.info(x, key.length)", false},
		{"object that changes after the line", "const x = { a: 'b' }; console.info(x, key.length); x.a = made; load(x)", false},
		{"facts of the request", "console.info(req.method, req.path, req.ip, key.length)", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, file := range []string{"server.js", "server.ts"} {
				if file == "server.js" && strings.HasPrefix(tc.name, "TypeScript") {
					continue
				}
				root := t.TempDir()
				writeSource(t, root, file, `import express from 'express'; import winston from 'winston'; import { IMPORTED } from 'other';
import pino from 'pino'; import _ from 'lodash';
const logger = winston.createLogger({});
const base = pino({ level: process.env.LEVEL }), child = base.child({ hook: process.env.HOOK }), named = base.child({ module: 'a' });
const based = pino({ base: { hook: process.env.HOOK } }), meta = winston.createLogger({ defaultMeta: { hook: process.env.HOOK } });
const prefixed = pino({ msgPrefix: process.env.HOOK }), renamed = base.child({}, { msgPrefix: process.env.HOOK });
const options = { level: 'info' }, late = pino(options), routed = pino(_.transport({ base: made }));
options.base = { hook: process.env.HOOK };
const WEEK = 60 * 60 * 24 * 7;
const URLS = { a: process.env.HOOK }, VERSION = '1.2', LIMIT = 5;
const made = load();
let token = '';
export function init() { token = process.env.HOOK }
class S { static url = process.env.HOOK }
function stored() { return made }
function fixed() { return 'x' }
function note(x) { console.info(x) }
function other(VERSION, n = LIMIT) { return n }
const app = express();
app.post('/event', (req, res) => {
  const key = process.env.API_KEY;
  fetch('https://api.example', { headers: { Authorization: key } });
  `+tc.body+`;
  res.end();
})`)
				report, err := Analyze(root, file)
				if err != nil {
					t.Fatal(err)
				}
				found := 0
				for _, u := range report.Uses {
					if !analysis.ConfiguredLog(u) {
						continue
					}
					found++
					fact, noted := true, false
					for _, d := range u.Dependencies {
						fact = fact && d.SinkSlot != analysis.ConfiguredContent && d.SinkSlot != analysis.ConfiguredUnknownContent
					}
					for _, g := range u.Gaps {
						noted = noted || strings.Contains(g.Detail, "The same call also writes")
					}
					if fact != tc.onlyFact || noted == tc.onlyFact {
						t.Errorf("%s: only a derived fact = %v, gap of the value that is not known = %v, want %v and %v", file, fact, noted, tc.onlyFact, !tc.onlyFact)
					}
				}
				if found != 1 {
					t.Errorf("%s: %d log records of the key, want 1", file, found)
				}
			}
		})
	}
}

// How a logger is made counts only when one call in the same file makes it.
func TestLoggerThatAnotherFileMakes(t *testing.T) {
	for _, tc := range []struct{ name, imported, log string }{
		{"logger of another file", "import { log } from './log';", "import pino from 'pino'; export const log = pino();"},
		{"child of a logger of another file", "import { base } from './log'; const log = base.child({ module: 'a' });", "import pino from 'pino'; export const base = pino();"},
		{"logger of the package", "const log = require('winston');", ""},
		{"TypeScript: harmless logger with its type", "import pino from 'pino'; const log: pino.Logger = pino(); type L = pino.LoggerOptions; export function f(l: pino.Logger): pino.Logger { return l }", ""},
		{"maker with a second binding", "var { createLogger } = require('winston'); var make = createLogger; var createLogger = () => make({ defaultMeta: { hook: process.env.HOOK } }); const log = createLogger();", ""},
		{"second logger with the name", "import pino from 'pino'; var log = pino(); var log = pino({ base: { hook: process.env.HOOK } });", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeSource(t, root, "log.js", tc.log)
			file, harmless := "server.js", strings.HasPrefix(tc.name, "TypeScript")
			if harmless {
				file = "server.ts"
			}
			writeSource(t, root, file, "import express from 'express'; "+tc.imported+`
const app = express();
app.post('/event', (req, res) => {
  const key = process.env.API_KEY;
  fetch('https://api.example', { headers: { Authorization: key } });
  log.info('sent ' + key.length);
  res.end();
})`)
			report, err := Analyze(root, file)
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, u := range report.Uses {
				if !analysis.ConfiguredLog(u) {
					continue
				}
				found++
				fact := !slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return d.SinkSlot == analysis.ConfiguredUnknownContent })
				if fact != harmless {
					t.Errorf("the logger counts as harmless: %t, want %t", fact, harmless)
				}
			}
			if found != 1 {
				t.Errorf("%d log records of the key, want 1", found)
			}
		})
	}
}
