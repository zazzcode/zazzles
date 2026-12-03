package langjs

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestOutboundConfigurationOrigin(t *testing.T) {
	const head = "import express from 'express'; import axios from 'axios'; import * as https from 'node:https'; import config from 'config'; const app=express();\n"
	cases := []struct {
		name, body, origin, source, step string
	}{
		{"environment read", "fetch(process.env['DESTINATION']);", analysis.DestinationEnvironment, "DESTINATION", ""},
		{"local aliases", "const first=process.env.UPSTREAM; const second=first; axios.get(second);", analysis.DestinationEnvironment, "UPSTREAM", "assignment"},
		{"configuration binding", "const target=config.get('integration.endpoint'); axios.post(target,req.body);", analysis.DestinationConfiguration, "integration.endpoint", "configuration_binding"},
		{"node options", "https.request({hostname:process.env.HOSTNAME, headers:{authorization:process.env.CREDENTIAL}});", analysis.DestinationEnvironment, "HOSTNAME", ""},
		{"configured body", "const url='https://api.invalid'; fetch(url,{body:process.env.OTHER});", analysis.DestinationConstant, "api.invalid", ""},
		{"configured headers", "axios.get('https://api.invalid',{headers:{authorization:process.env.SESSION}});", analysis.DestinationConstant, "api.invalid", ""},
		{"unresolved alias", "const target=choose(req.id); fetch(target);", analysis.DestinationUnestablished, "", ""},
		{"shadowed configuration", "const config={get(){return undefined}}; const target=config.get('port'); fetch(target);", analysis.DestinationUnestablished, "", ""},
		{"mixed alternatives", "const target=req.query.flag ? process.env.PRIMARY : 'https://api.invalid'; fetch(target);", analysis.DestinationMixed, "PRIMARY", branchTruePrecondition},
		{"fallback", "const target=process.env.PRIMARY ?? 'https://api.invalid'; fetch(target);", analysis.DestinationMixed, "PRIMARY", "destination_left_not_nullish"},
		{"request alternative", "const target=req.query.flag ? process.env.PRIMARY : req.query.target; fetch(target);", analysis.DestinationRequest, "PRIMARY", branchTruePrecondition},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			uses := outboundUses(t, map[string]string{"server.ts": head + "app.post('/events',(req,res)=>{" + tc.body + "res.end()});"})
			if len(uses) != 1 {
				t.Fatalf("got %d outbound records", len(uses))
			}
			u := uses[0]
			o := u.Outbound
			if o == nil || o.DestinationOrigin != tc.origin || o.Provenance == nil || o.Provenance.Operand.Span.File != "server.ts" || o.ContractID == "" {
				t.Fatalf("unexpected outbound facts: %+v", o)
			}
			if tc.source == "" {
				if len(o.Provenance.Origins) != 0 || !slices.ContainsFunc(o.Provenance.Gaps, func(g analysis.Gap) bool { return g.Kind == "destination_origin_unestablished" }) {
					t.Fatalf("unresolved origin lacks its explanation: %+v", o.Provenance)
				}
				return
			}
			wantOrigins := 1
			if tc.origin == analysis.DestinationMixed || tc.origin == analysis.DestinationRequest {
				wantOrigins = 2
			}
			if len(o.Provenance.Origins) != wantOrigins {
				t.Fatalf("expected %d origins, got %+v", wantOrigins, o.Provenance.Origins)
			}
			for _, path := range o.Provenance.Origins {
				if strings.Contains(path.Source.Text, tc.source) && (tc.step == "" || slices.ContainsFunc(path.Transfers, func(e analysis.Evidence) bool { return e.Kind == tc.step })) {
					return
				}
			}
			t.Fatalf("missing source %q or step %s in %+v", tc.source, tc.step, o.Provenance.Origins)
		})
	}

	t.Run("shared helper uses the effective argument", func(t *testing.T) {
		uses := outboundUses(t, map[string]string{"server.ts": head + `
import {dispatch} from './client'
app.post('/default',(req,res)=>{dispatch(req.body);res.end()})
app.post('/explicit-undefined',(req,res)=>{dispatch(req.body,undefined);res.end()})
app.post('/override',(req,res)=>{dispatch(req.body,'https://api.invalid');res.end()})
app.post('/request',(req,res)=>{dispatch(req.body,req.query.target);res.end()})
app.post('/unknown',(req,res)=>{dispatch(req.body,pick());res.end()})`, "client.ts": `
export function dispatch(payload: unknown, origin=process.env.INTEGRATION) {
  return fetch(origin,{method:'POST',body:JSON.stringify(payload)})
}
`})
		counts := map[string]int{}
		for _, u := range uses {
			o := u.Outbound
			counts[o.DestinationOrigin]++
			if o.DestinationOrigin == analysis.DestinationEnvironment {
				if o.Provenance == nil || len(o.Provenance.Origins) != 1 || len(o.Provenance.Gaps) != 0 {
					t.Fatalf("default not traced: %+v", o)
				}
				p := o.Provenance.Origins[0]
				if p.Source.Span.File != "client.ts" || !slices.ContainsFunc(p.Transfers, func(e analysis.Evidence) bool {
					return e.Kind == "configuration_default" && e.Span.File == "client.ts"
				}) {
					t.Fatalf("underlying source and default must both be visible: %+v", p)
				}
			}
		}
		if len(uses) != 5 || counts[analysis.DestinationEnvironment] != 2 || counts[analysis.DestinationConstant] != 1 ||
			counts[analysis.DestinationRequest] != 1 || counts[analysis.DestinationUnestablished] != 1 {
			t.Fatalf("origins=%v", counts)
		}
	})

	t.Run("unresolved alternative retains request claim", func(t *testing.T) {
		uses := outboundUses(t, map[string]string{"server.ts": head + "app.post('/x',(req,res)=>{fetch(req.query.flag ? req.query.target : pick());res.end()});"})
		if len(uses) != 1 || uses[0].Kind != "ssrf_candidate" || uses[0].Outbound.Provenance == nil {
			t.Fatalf("unresolved alternative missing from request observation: %+v", uses)
		}
		p := uses[0].Outbound.Provenance
		if !slices.ContainsFunc(p.Gaps, func(g analysis.Gap) bool { return g.Kind == "destination_origin_unestablished" }) {
			t.Fatalf("unresolved alternative lacks an operand gap: %+v", p)
		}
	})
}
