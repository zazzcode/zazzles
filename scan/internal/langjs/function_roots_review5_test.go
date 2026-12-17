package langjs

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// functionRecords are the records of function entries, with the place of their function.
func functionRecords(r *analysis.AnalysisReport) map[*analysis.CandidateUse]analysis.Span {
	at := map[string]analysis.Span{}
	for _, e := range r.Entries {
		if e.Kind == analysis.FunctionEntryKind {
			at[e.ID] = e.Location.Span
		}
	}
	out := map[*analysis.CandidateUse]analysis.Span{}
	for i := range r.Uses {
		if span, ok := at[r.Uses[i].EntryID]; ok {
			out[&r.Uses[i]] = span
		}
	}
	return out
}

func contextHas(u *analysis.CandidateUse, text string) bool {
	return slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Text == text })
}

// TestFunctionRootAroundByPlace: what a root inherits from the code around it shares one
// budget whatever its kind: a try, for, if, switch, class or function around the root is
// cut to its head, and a statement that ends before the root is not attached whole; what
// the budget cuts gives a work_limit gap (review 5 of pull request 284).
func TestFunctionRootAroundByPlace(t *testing.T) {
	long := "  for (let i = 0; i < opts.n; i++) {\n" + strings.Repeat("    console.log(i);\n", 80) + "  }\n"
	// The class is read from its method: the loop of setup is no part of its flow, so
	// nothing is cut there.
	for _, tt := range []struct {
		name, around, head string
		cut                bool
	}{
		{"try", "  try {\n    bus.on('a', (m) => { exec('x ' + m.cmd); });\n  } catch (e) { console.log(e); }\n", "try {", true},
		{"for", "  for (const k of opts.list) {\n    bus.on(k, (m) => { exec('x ' + m.cmd); });\n  }\n", "for (const k of opts.list) {", true},
		{"if", "  if (opts.on) {\n    bus.on('a', (m) => { exec('x ' + m.cmd); });\n  }\n", "if (opts.on) {", true},
		{"switch", "  switch (opts.kind) {\n    case 'a':\n      bus.on('a', (m) => { exec('x ' + m.cmd); });\n  }\n", "case 'a':", true},
		{"class", "  class Worker {\n    start() {\n      bus.on('a', (m) => { exec('x ' + m.cmd); });\n    }\n  }\n  new Worker().start();\n", "class Worker {", false},
		{"function", "  function inner() {\n    bus.on('a', (m) => { exec('x ' + m.cmd); });\n  }\n  inner();\n", "function inner() {", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := scanAll(t, map[string]string{"a.js": runHeader + "import bus from 'bus';\nexport function setup(opts) {\n" + long + tt.around + "}\n"})
			records := functionRecords(r)
			if len(records) == 0 {
				t.Fatalf("no record of the root: %s", commandRecords(r))
			}
			for u, root := range records {
				outside := 0
				for _, e := range u.Context {
					if e.Span.StartByte >= root.StartByte && e.Span.EndByte <= root.EndByte || e.Kind == "sink_binding" || e.Kind == "package_import" {
						continue // the root and what binds its names
					}
					outside += len(e.Text)
					if e.Span.EndLine-e.Span.StartLine >= 80 {
						t.Errorf("%s: %s of lines %d-%d is attached whole", tt.name, e.Kind, e.Span.StartLine, e.Span.EndLine)
					}
				}
				if outside > 4096 {
					t.Errorf("%s: %d bytes of code around the root", tt.name, outside)
				}
				if !contextHas(u, tt.head) || !contextHas(u, "export function setup(opts) {") {
					t.Errorf("%s: no head %q in %v", tt.name, tt.head, texts(u.Context))
				}
				if tt.cut && !slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool {
					return g.Kind == "work_limit" && strings.HasPrefix(g.Detail, "the code around this function is shown within 40 lines and 4096 bytes; cut to its first line: a.js:4")
				}) {
					t.Errorf("%s: no gap for the loop cut to its first line: %v", tt.name, u.Gaps)
				}
			}
		})
	}
}

func texts(es []analysis.Evidence) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Text)
	}
	return out
}

// TestFunctionRecordBudget: the text of the evidence of the records of one function entry,
// and of all of them, has a budget; the records past it are counted in the gap of the
// limits, never dropped without a word.
func TestFunctionRecordBudget(t *testing.T) {
	defer func(entry, scan int) { maxEntryEvidence, maxScanEvidence = entry, scan }(maxEntryEvidence, maxScanEvidence)
	src := runHeader + "export function run(m) {\n"
	for i := range 300 {
		src += fmt.Sprintf("  exec('x%d ' + m.c%d);\n", i, i)
	}
	src += "}\n"
	for _, tt := range []struct {
		name        string
		entry, scan int
	}{{"per function", 200_000, 16 << 20}, {"per scan", 1 << 20, 150_000}} {
		t.Run(tt.name, func(t *testing.T) {
			maxEntryEvidence, maxScanEvidence = tt.entry, tt.scan
			r := scanAll(t, map[string]string{"a.js": src})
			n := len(strings.Split(commandRecords(r), ", "))
			if commandRecords(r) == "" {
				n = 0
			}
			var left int
			for _, g := range r.Gaps {
				if g.Kind == "work_limit" && strings.Contains(g.Detail, "passed the limit of the text of their evidence") {
					fmt.Sscanf(g.Detail[strings.Index(g.Detail, ", and ")+6:], "%d records", &left)
				}
			}
			if n == 0 || left == 0 || n+left != 300 {
				t.Errorf("%d records and %d left out in the gap, want 300 in all: %v", n, left, r.Gaps)
			}
		})
	}
}

// TestFunctionRootLanguageCallbackRule: a method named like a callback of the language is
// the language first, whatever it is called on. A dangerous call in such a callback that
// has no record after the way up is read in its own function, with the question of its
// origin only and the statement that hands the function. A call that has a record through
// the function around it gets no second one.
func TestFunctionRootLanguageCallbackRule(t *testing.T) {
	probes := map[string]map[string]string{
		"P2": {"a.js": "const { exec } = require('child_process');\nconst kstreams = require('kafka-streams');\nconst { Telegraf } = require('telegraf');\nconst Agenda = require('agenda');\n" +
			"class Worker {\n  constructor() { this.stream = kstreams.getKStream('topic'); this.bot = new Telegraf('t'); }\n  start() {\n    this.stream.forEach((msg) => { exec('r1 ' + msg.value); });\n    this.bot.catch((err, ctx) => { exec('r2 ' + ctx.message.text); });\n  }\n}\nnew Worker().start();\n" +
			"function wire(agenda) {\n  agenda.every('5 minutes', (job) => { exec('r3 ' + job.attrs.data.cmd); });\n}\nwire(new Agenda());\n" +
			"function makeStream() { return kstreams.getKStream('t2'); }\nmakeStream().forEach((msg) => { exec('r4 ' + msg.value); });\n" +
			"const holder = { stream: kstreams.getKStream('t3') };\nholder.stream.forEach((msg) => { exec('r5 ' + msg.value); });\n" +
			"const { consumer } = require('some-queue');\nconsumer.forEach((msg) => { exec('r6 ' + msg.value); });\n" +
			"const streams = [kstreams.getKStream('a')];\nstreams[0].forEach((msg) => { exec('r7 ' + msg.value); });\n" +
			"let later;\nlater = kstreams.getKStream('t8');\nlater.forEach((msg) => { exec('r8 ' + msg.value); });\n" +
			"const sub = kstreams.getKStream(process.env.TOPIC);\nsub.forEach((msg) => { exec('r9 ' + msg.value); });\n" +
			"async function main() {\n  const c = await require('amqplib').connect('amqp://x');\n  const ch = await c.createChannel();\n  ch.consume('q', (m) => { exec('r10 ' + m.content); });\n  const s = await kstreams.connect();\n  s.forEach((m) => { exec('r11 ' + m.value); });\n}\nmain();\n" +
			"module.exports = function plugin(bot) {\n  bot.catch((err, ctx) => { exec('r12 ' + ctx.message.text); });\n};\n",
			"b.ts": "import { exec } from 'child_process';\nimport { Observable } from 'rxjs';\nimport { Injectable } from '@nestjs/common';\n@Injectable()\nexport class Svc {\n  constructor(private readonly source: Observable<any>, private bus: any) {}\n" +
				"  onModuleInit() {\n    this.source.forEach((m) => { exec('t1 ' + m.cmd); });\n    this.bus.messages().filter((m: any) => { exec('t2 ' + m.cmd); return true; });\n  }\n}\n"},
		"P5": {"a.js": "const { exec } = require('child_process');\nconst { stream, make } = require('./kafka');\nstream.forEach((msg) => { exec('s1 ' + msg.value); });\nmake().forEach((msg) => { exec('s2 ' + msg.value); });\n" +
			"class Repo {\n  constructor(redis) { this.redis = redis; }\n  load() { this.redis.get('cmd').then((v) => { exec('s3 ' + v); }); }\n}\nmodule.exports = new Repo(require('redis').createClient());\nbus.forEach((msg) => { exec('s4 ' + msg.value); });\n",
			"kafka.js": "const kstreams = require('kafka-streams');\nexports.stream = kstreams.getKStream('t');\nexports.make = () => kstreams.getKStream('u');\n"},
		"r4D2": {"a.js": "const { exec } = require('child_process');\nconst kstream = require('kafka-streams');\nconst stream = kstream.getKStream('topic');\nstream.forEach((msg) => { exec('k1 ' + msg.value); });\nstream.map((msg) => { exec('k2 ' + msg.value); return msg; });\n" +
			"const bot = require('telegraf');\nbot.catch((err, ctx) => { exec('k3 ' + ctx.message.text); });\nconst agenda = require('agenda');\nagenda.every('5 minutes', (job) => { exec('k4 ' + job.attrs.data.cmd); });\n" +
			"const Rx = require('rxjs');\nconst src = Rx.fromEvent(sock, 'message');\nsrc.filter((m) => { exec('k5 ' + m.data); return true; });\nsrc.subscribe((m) => { exec('k6 ' + m.data); });\n" +
			"const client = require('redis').createClient();\nclient.get('cmd').then((v) => { exec('k7 ' + v); });\nconst router = require('find-my-way')();\nrouter.find('GET', (req, res) => { exec('k8 ' + req.url); });\n" +
			"const str = require('lib').text;\nstr.replace(/x/, (m) => { exec('k9 ' + m); return m; });\n"},
	}
	for name, want := range map[string]int{"P2": 14, "P5": 4, "r4D2": 9} {
		r := scanAll(t, probes[name])
		if got := len(commandUses(r)); got != want {
			t.Errorf("%s: %d records, want %d: %s", name, got, want, commandRecords(r))
		}
	}
	r := scanAll(t, map[string]string{"a.js": runHeader + "[1, 2].forEach((n) => exec('x' + n));\n"})
	if got := recordsOf(r, "command_execution_candidate"); got != "function (no name) (a.js:2)" {
		t.Fatalf("records %q, want the callback without work_limit", got)
	}
	if u := commandUses(r)[0]; !gapKind(u.Gaps, "function_origin_unread") || !contextHas(&u, "[1, 2].forEach(") {
		t.Errorf("record of the callback: gaps %v, context %q", u.Gaps, texts(u.Context))
	}
	r = scanAll(t, map[string]string{"a.js": runHeader + "export const c = (job) => { job.items.forEach((k) => exec('c ' + k)); };\nexport function d(job) { Object.keys(job).map(function each(k) { exec('d ' + job[k]); }); }\n"})
	if got := commandRecords(r); got != "function c (a.js:2), function d (a.js:3)" {
		t.Errorf("records %q, want those of the functions around the callbacks only", got)
	}
	// A callback in a callback: the read of the outer one gives the inner call its record
	// (npm's lib/commands/ci.js).
	r = scanAll(t, map[string]string{"a.js": runHeader + "[1, 2].map((dir) => {\n  exec('ls ' + dir);\n  return [3].map((name) => {\n    return exec('rm ' + dir + name);\n  });\n});\n"})
	if got := recordsOf(r, "command_execution_candidate"); got != "function (no name) (a.js:2), function (no name) (a.js:2)" {
		t.Errorf("records %q, want both calls under the outer callback only", got)
	}
}

// TestFunctionRootBrowserScript: a plain script of the browser also exports nothing to Node
// and no file of the project loads it. A helper that the server loads, or that exports with
// exports.name, keeps its records also when it names window.
func TestFunctionRootBrowserScript(t *testing.T) {
	leaf := "exports.callback = async function (msg) { return fetch(msg.url); };\nexports.find = function (db, msg) { return db.query(\"select * from t where id = '\" + msg.id + \"'\"); };\n"
	r := scanAll(t, map[string]string{
		"leaf.js":  "const isBrowser = typeof window !== 'undefined';\n" + leaf,
		"leaf2.js": "const isBrowser = false;\n" + leaf,
		"leaf3.js": "const root = typeof window !== 'undefined' ? window : globalThis;\nexports.handle = function (msg) { return root.fetch(msg.url) || fetch(msg.url); };\n",
		"job.js":   "const { handle } = require('./leaf3');\nrequire('some-queue').subscribe('jobs', (msg) => handle(msg));\n",
		"sw.js":    "export default {\n  async fetch(request, env) {\n    const u = new URL(request.url).searchParams.get('u');\n    if (typeof document !== 'undefined') console.log('never');\n    return fetch(u);\n  },\n};\n",
	})
	if got := recordsOf(r, "ssrf_candidate"); got != "function (no name) (job.js:2), function callback (leaf.js:2), function callback (leaf2.js:2)" {
		t.Errorf("SSRF records %q, want leaf.js, leaf2.js and the job that loads leaf3.js; none of sw.js", got)
	}
	if got := recordsOf(r, "sql_query_candidate"); got != "function find (leaf.js:3), function find (leaf2.js:3)" {
		t.Errorf("SQL records %q, want leaf.js and leaf2.js", got)
	}
}

// TestFunctionRootAroundHeadAndNames: a head over several lines is shown up to the body;
// a head too long for the budget shows its first line and the gap. Each statement of a
// function around that names a name the root uses is shown: a later assignment and a
// destructuring too, not the statements that hand other functions.
func TestFunctionRootAroundHeadAndNames(t *testing.T) {
	r := scanAll(t, map[string]string{"a.js": runHeader + "import Bus from 'bus';\nmodule.exports = function setup(\n  bus,\n  { prefix, mode: startMode },\n  opts,\n) {\n" +
		"  let mode;\n  mode = startMode;\n  const { only } = opts;\n  const unused = 1;\n  bus.on('z', (m) => { exec('z ' + m.cmd); });\n" +
		"  bus.on('x', (m) => { if (mode === 'safe' || m.cmd !== only) return; exec(prefix + m.cmd); });\n};\n"})
	var found bool
	for u := range functionRecords(r) {
		if !strings.Contains(u.Sink.Text, "prefix") {
			continue
		}
		found = true
		for _, want := range []string{"module.exports = function setup(\n  bus,\n  { prefix, mode: startMode },\n  opts,\n) {", "let mode;", "mode = startMode;", "const { only } = opts;", "bus.on('x',"} {
			if !contextHas(u, want) {
				t.Errorf("no %q in %q", want, texts(u.Context))
			}
		}
		if contextHas(u, "const unused = 1;") || slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return strings.HasPrefix(e.Text, "bus.on('z'") }) {
			t.Errorf("statements that name nothing the root uses, or hand another function: %q", texts(u.Context))
		}
	}
	if !found {
		t.Fatalf("no record of the root: %s", commandRecords(r))
	}
	params := strings.Repeat("  p,\n", 50)
	r = scanAll(t, map[string]string{"a.js": runHeader + "import bus from 'bus';\nexport function setup(\n" + params + ") {\n  bus.on('x', (m) => { exec(p + m.cmd); });\n}\n"})
	for u := range functionRecords(r) {
		if !contextHas(u, "export function setup(") || !slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool {
			return g.Kind == "work_limit" && strings.Contains(g.Detail, "cut to its first line: a.js:3")
		}) {
			t.Errorf("long head: context %q gaps %v", texts(u.Context), u.Gaps)
		}
	}
}

// TestFunctionRootAroundOneGap: handlers nested 60 deep, each a root. The record of the
// innermost one names what its budget left out in one gap, not one gap for each root around
// it (review 5 of pull request 284).
func TestFunctionRootAroundOneGap(t *testing.T) {
	src := "const { exec } = require('child_process');\nconst bus = require('bus');\n"
	for i := range 60 {
		src += fmt.Sprintf("bus.on('y', (m%d) => {\n", i)
	}
	src += "exec('deep ' + m0.cmd + m59.cmd);\n" + strings.Repeat("});\n", 60)
	r := scanAll(t, map[string]string{"a.js": src})
	uses := commandUses(r)
	if len(uses) != 1 {
		t.Fatalf("records %s, want one", commandRecords(r))
	}
	around := 0
	for _, g := range uses[0].Gaps {
		if g.Kind == "work_limit" && strings.HasPrefix(g.Detail, "the code around this function is shown within 40 lines and 4096 bytes; not shown: a.js:") {
			around++
		}
	}
	if around != 1 {
		t.Errorf("%d gaps of the code around the root, want one: %v", around, uses[0].Gaps)
	}
}
