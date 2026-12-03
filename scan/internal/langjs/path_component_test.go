package langjs

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestPathComponentConstraintThroughHelpers(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "shorten.ts", `
export function shorten(input: string) {
  const marker = 'ignored';
  if (input.includes(marker)) {
    return input.substring(0, input.indexOf(marker));
  }
  return input;
}
export function replace(input: string) {
  return input.replace('separator', '/');
}
`)
	writeSource(t, root, "server.ts", `
import express from 'express';
import path from 'node:path';
import fs from 'node:fs';
import * as text from './shorten';
const app = express();
function component() {
  return ({params}, res) => {
    const name = params.name;
    if (!name.includes('/')) serve(name, res);
  };
  function serve(part, reply) {
    part = text.shorten(part);
    reply.sendFile(path.resolve('fixed', part));
  }
}
app.get('/component/:name', component());
app.get('/raw/:name', (req, res) => {
  const name = req.params.name;
  const part = text.shorten(name);
  res.sendFile(path.resolve('fixed', part));
});
app.get('/decoded/:name', (req, res) => {
  const name = req.params.name;
  if (name.includes('/')) return;
  res.sendFile(path.resolve('fixed', decodeURIComponent(name)));
});
app.get('/replacement/:name', (req, res) => {
  const name = req.params.name;
  if (name.includes('/')) return;
  res.sendFile(path.resolve('fixed', text.replace(name)));
});
app.get('/wrong-value/:name', (req, res) => {
  const name = req.params.name;
  const other = req.query.other;
  if (other.includes('/')) return;
  res.sendFile(path.resolve('fixed', name));
});
app.get('/assignment-in-guard/:name', (req,res) => {
  let name = req.params.name;
  if (!name.includes('/') && (name = req.query.other)) {
    res.sendFile(path.resolve('fixed', name));
  }
});
app.get('/directory/:name', (req, res) => {
  const name = req.params.name;
  if (name.includes('/')) return;
  fs.readdir(path.resolve('fixed', text.shorten(name)), () => {});
});
function alternate() {
  return (req, res) => {
    const name = req.params.name;
    if (!name.includes('/')) serveOther(name,res);
    else serveOther(name,res);
  };
  function serveOther(part, reply) {
    reply.sendFile(path.resolve('fixed', text.shorten(part)));
  }
}
app.get('/alternate/:name', alternate());
`)
	out, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]string{}
	for _, entry := range out.Entries {
		if entry.HTTP != nil {
			paths[entry.ID] = entry.HTTP.Path
		}
	}
	found := map[string]bool{}
	for _, use := range out.Uses {
		if use.Kind != "path_traversal_candidate" || use.Completeness == nil {
			continue
		}
		path := paths[use.EntryID]
		found[path] = true
		if got, want := len(use.Completeness.Evidence[analysis.PathComponentProof]) > 0, path == "/component/:name"; got != want {
			t.Errorf("%s: component proof = %t, want %t; facts=%+v; gaps=%v", path, got, want, use.Path, use.Completeness.Blockers)
		} else if got && len(use.Completeness.Blockers) != 0 {
			t.Errorf("%s: verified component still blocked: %v", path, use.Completeness.Blockers)
		}
	}
	for _, path := range []string{"/component/:name", "/raw/:name", "/decoded/:name", "/replacement/:name", "/directory/:name", "/alternate/:name", "/wrong-value/:name", "/assignment-in-guard/:name"} {
		if !found[path] {
			t.Errorf("missing path candidate for %s", path)
		}
	}
}
