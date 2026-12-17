package langjs

import "testing"

// TestLogOfRouteForms: a logged password is recorded however the application is made,
// and also on a route that is known by its shape only.
func TestLogOfRouteForms(t *testing.T) {
	const invented = "import { Site } from 'invented'; const site = new Site();\n"
	for _, tt := range []struct{ name, source string }{
		{"application in two lines", "const express = require('express'); const app = express();\napp.get('/x', (req, res) => { console.log('password ' + req.query.password); res.end(); });"},
		{"application in one line", "const app = require('express')();\napp.get('/x', (req, res) => { console.log('password ' + req.query.password); res.end(); });"},
		{"router in one line", "const r = require('express').Router();\nr.get('/x', (req, res) => { console.log('password ' + req.query.password); res.end(); });\nmodule.exports = r;"},
		{"route by its shape", invented + "site.get('/x', (ctx) => { console.log('password ' + ctx.query.password); });"},
		{"route by its shape, deeper", invented + "site.get('/x', (ctx) => { console.log('password ' + ctx.request.body.password); });"},
		{"route by its shape, by a call", invented + "site.get('/x', (c) => { console.log('password ' + c.req.query('password')); });"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			report := scanSources(t, map[string]string{"server.js": tt.source + "\n"})
			found := false
			for _, u := range report.Uses {
				found = found || (u.Kind == "log_sink_candidate" && gapKind(u.Gaps, "log_sensitive_field_hint"))
			}
			if !found {
				t.Errorf("no record of the logged password: %d records", len(report.Uses))
			}
		})
	}
}
