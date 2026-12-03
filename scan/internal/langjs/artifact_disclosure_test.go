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
