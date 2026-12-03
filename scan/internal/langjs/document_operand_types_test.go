package langjs

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestVerifiedDocumentOperandTypes(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "server.ts", `
import express from 'express';
import * as MarsDB from 'marsdb';
const app = express(), records = new MarsDB.Collection('records');
const gate = () => { return (req, res, next) => req.headers.authorization ? next() : res.sendStatus(403); };
app.put('/typed/:key', gate(), async (req,res) => {
  const enabled = !req.body.status;
  const state = enabled ? 'on' : 'off';
  await records.update({lookup:req.params.key}, {$set:{enabled,state}});
  res.sendStatus(200);
});
app.put('/parsed/:key', (req,res) => records.update({lookup:JSON.parse(req.params.key)}, {$set:{valid:true}}));
app.put('/object/:key', (req,res) => records.update({lookup:req.body.filter}, {$set:{valid:true}}));
app.put('/dynamic/:key', (req,res) => records.update({[req.body.key]:req.params.key}, {$set:{valid:true}}));
app.put('/rewritten/:key', (req,res,next) => {req.params.key=req.body.filter; next()}, (req,res) => records.find({lookup:req.params.key}));
app.get('/typed-read/:key', (req,res) => records.find({lookup:req.params.key}));
app.get('/option/:key', (req,res) => records.find({lookup:req.params.key},req.query));
app.get('/alias/:key', (req,res) => {
  const id = req.params.key;
  return records.find({lookup:id});
});
`)
	out, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	entries := map[string]string{}
	for _, entry := range out.Entries {
		if entry.HTTP != nil {
			entries[entry.ID] = entry.HTTP.Path
		}
	}
	seen := map[string]bool{}
	for _, use := range out.Uses {
		if use.Kind != "nosql_query_candidate" || use.Completeness == nil {
			continue
		}
		path := entries[use.EntryID]
		seen[path] = true
		evidence := use.Completeness.Evidence[analysis.DocumentScalarOperands]
		if got, want := len(evidence) > 0, path == "/typed/:key" || path == "/typed-read/:key" || path == "/alias/:key"; got != want {
			t.Errorf("%s: scalar document operands = %t, want %t", path, got, want)
		}
		if path == "/typed/:key" {
			types := map[string]string{}
			for _, fact := range use.InputFacts.Values {
				types[fact.Origin] = fact.SinkType
			}
			if types["http.path"] != "string" || types["http.body"] != "boolean" {
				t.Errorf("query sink types: %v", types)
			}
		}
	}
	for _, path := range []string{"/typed/:key", "/typed-read/:key", "/alias/:key", "/parsed/:key", "/object/:key", "/rewritten/:key", "/option/:key"} {
		if !seen[path] {
			t.Errorf("missing NoSQL candidate for %s", path)
		}
	}
}
