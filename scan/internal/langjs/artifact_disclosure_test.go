package langjs

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestDirectoryArtifactDisclosureEvidence(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "server.ts", `
import express from 'express';
import list from 'serve-index';
import path from 'node:path';
import accessLog from 'morgan';
import {getStream as rotate} from 'file-stream-rotator';
const app = express();
const stream = rotate({filename: path.resolve('run-records/request-%DATE%.log')});
app.use(accessLog('combined', {stream}));
app.use('/policy', list('announcements'));
app.use('/operator', list('runtime-copy', {filter: file => file !== 'exclude.key'}));
app.use('/request-history', list('run-records'));
app.use('/unparsed', list('runtime-copy', {filter: name => decideVisibility(name)}));
`)
	writeSource(t, root, "announcements/contact.txt", "Contact: mailto:security@example.invalid\nExpires: 2099-11-01\n")
	writeSource(t, root, "runtime-copy/service.json.bak", `{"name":"test-service","dependencies":{"sample":"1.0.0"}}`)
	writeSource(t, root, "runtime-copy/exclude.key", "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz\n")
	out, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"/policy": 0, "/operator": 1, "/request-history": 1, "/unparsed": 0}
	for _, u := range out.Uses {
		if !analysis.DirectoryListingDisclosure(u) {
			continue
		}
		scope := u.Configuration.Scope
		sensitive := u.Completeness.Evidence[analysis.DirectorySensitiveEvidence]
		if len(sensitive) != want[scope] {
			t.Errorf("%s: sensitive sources = %d, want %d", scope, len(sensitive), want[scope])
		}
		if scope == "/policy" && len(u.Completeness.Evidence[analysis.DirectoryPublicationEvidence]) != 1 {
			t.Errorf("missing content-backed publication evidence")
		}
		for _, e := range sensitive {
			if strings.Contains(e.ModelText, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
				t.Errorf("artifact evidence unexpectedly contains credential content")
			}
		}
		delete(want, scope)
	}
	if len(want) != 0 {
		t.Fatalf("missing listing candidates: %v", want)
	}
}

func TestRenderedDocumentationProvenance(t *testing.T) {
	const api = "openapi: 3.0.0\ninfo: {title: Service, version: '1.0'}\npaths: {}\n"
	const syntheticValue = "fixture-only-Zm5Kb28"
	for _, tc := range []struct {
		name, source, file string
		resolved, private  bool
	}{
		{"static schema", `const source = yaml.load(fs.readFileSync('documents/contract.yaml','utf8')); const doc = source; app.use('/reference', ui.serve, ui.setup(doc));`, api, true, false},
		{"artifact with embedded authentication material", `const doc = yaml.load(fs.readFileSync('documents/contract.yaml','utf8')); app.use('/reference', ui.serve, ui.setup(doc));`, api + "x-runtime: {dsn: 'https://identity:" + syntheticValue + "@test.invalid/data'}\n", true, true},
		{"inline diagnostics", `const doc = {openapi:'3.0.0',info:{title:'Service'},paths:{},'x-runtime':process.env}; app.use('/reference', ui.serve, ui.setup(doc));`, "", true, true},
		{"schema with dynamic modification", `const doc = yaml.load(fs.readFileSync('documents/contract.yaml','utf8')); doc.runtime = process.env; app.use('/reference', ui.serve, ui.setup(doc));`, api, false, false},
		{"unresolved loader", `app.use('/reference', ui.serve, ui.setup(loadRuntimeDocument()));`, "", false, false},
		{"separate loaded artifact", `app.use('/reference', ui.serve, ui.setup(yaml.load(fs.readFileSync('documents/contract.yaml','utf8'))));`, api + "components: {schemas: {X: {'$ref': './elsewhere.yaml'}}}\n", false, false},
		{"page alone", `app.use('/reference', ui.setup({openapi:'3.0.0',info:{},paths:{}}));`, "", false, false},
		{"competing shared initializer", `ui.generateHTML(runtimeDoc); app.use('/reference', ui.serve, ui.setup({openapi:'3.0.0',info:{},paths:{}}));`, "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeSource(t, root, "server.ts", `import express from 'express'; import ui from 'swagger-ui-express'; import fs from 'node:fs'; import yaml from 'js-yaml'; const app = express();`+tc.source)
			if tc.file != "" {
				writeSource(t, root, "documents/contract.yaml", tc.file)
			}
			out, err := Analyze(root, "")
			if err != nil {
				t.Fatal(err)
			}
			for _, u := range out.Uses {
				if !analysis.RenderedDocumentDisclosure(u) {
					continue
				}
				resolved := len(u.Completeness.Evidence[analysis.DocumentContentEvidence]) != 0 && len(u.Completeness.Blockers) == 0
				witness := u.Completeness.Evidence[analysis.DocumentSensitiveEvidence]
				if resolved != tc.resolved || (len(witness) > 0) != tc.private {
					t.Fatalf("resolved=%t private=%t blockers=%v", resolved, len(witness) > 0, u.Completeness.Blockers)
				}
				for _, e := range witness {
					if strings.Contains(e.Text+e.ModelText, syntheticValue) {
						t.Errorf("expected projected witness without credential material")
					}
				}
				return
			}
			t.Fatal("missing rendered document candidate")
		})
	}
}
