package langjs

import (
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
