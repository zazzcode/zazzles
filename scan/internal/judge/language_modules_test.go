package judge

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

func TestLanguageModuleRequestMultiplicity(t *testing.T) {
	a, b := []byte("A"), []byte("B")
	sent := [][]byte{a, b}
	if sameModuleRequests(map[string][]byte{"first": a, "second": a}, sent) {
		t.Error("one sent body matched two traces")
	}
	if !sameModuleRequests(map[string][]byte{"first": b, "second": a}, sent) {
		t.Error("reordered bodies should match")
	}
}

func sameModuleRequests(traces map[string][]byte, sent [][]byte) bool {
	if len(traces) != len(sent) {
		return false
	}
	remaining := make(map[string]int, len(sent))
	for _, body := range sent {
		remaining[string(body)]++
	}
	for _, body := range traces {
		key := string(body)
		if remaining[key] == 0 {
			return false
		}
		remaining[key]--
	}
	return true
}

func TestLanguageModulesRequests(t *testing.T) {
	js := `import express from 'express';
import {Sequelize} from 'sequelize';
const app=express();
const db=new Sequelize('sqlite::memory:');
function lookup(value){db.query('SELECT name FROM items WHERE id='+value)}
app.get('/first',(req,res)=>lookup(req.query.firstID));
app.get('/second',(req,res)=>lookup(req.query.secondID));`
	py := `from flask import Flask, request
import sqlite3
app=Flask(__name__)
def lookup(value):
    db=sqlite3.connect(':memory:')
    cur=db.cursor()
    cur.execute('SELECT name FROM items WHERE id='+value)
@app.get('/first')
def first():
    return lookup(request.args.get('firstID'))
@app.get('/second')
def second():
    return lookup(request.args.get('secondID'))
`
	global := strings.Replace(py, `def lookup(value):
    db=sqlite3.connect(':memory:')
    cur=db.cursor()
    cur.execute`, `db=sqlite3.connect(':memory:')
def lookup(value):
    db.execute`, 1)
	for _, tc := range []struct {
		name, operation string
		files           map[string]string
	}{
		{"JS", "db.query", map[string]string{"app.js": js}},
		{"TS", "db.query", map[string]string{"app.ts": strings.Replace(js, "lookup(value)", "lookup(value: string)", 1)}},
		{"Python", "cur.execute", map[string]string{"app.py": py}},
		{"Python connection", "db.execute", map[string]string{"app.py": global}},
		{"PHP", "mysqli_query", map[string]string{
			"lookup.php": `<?php
function lookup($value) {
    $db=mysqli_connect('localhost');
    mysqli_query($db,'SELECT name FROM items WHERE id='.$value);
}`,
			"first.php":  `<?php require 'lookup.php'; lookup($_GET['firstID']);`,
			"second.php": `<?php require 'lookup.php'; lookup($_GET['secondID']);`,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for file, source := range tc.files {
				if err := os.WriteFile(filepath.Join(root, file), []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
			}
			first := recordLanguageModuleRequests(t, root, tc.operation)
			second := recordLanguageModuleRequests(t, root, tc.operation)

			for id, body := range first {
				if !bytes.Equal(body, second[id]) {
					t.Errorf("%s: changed request", id)
				}
			}
		})
	}
}

func recordLanguageModuleRequests(t *testing.T, root, operation string) map[string][]byte {
	t.Helper()
	r, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	client, err := New("gemini", "gemini-decision-1", "test-key")
	if err != nil {
		t.Fatal(err)
	}
	provider := &requestRecorder{}
	client.UseEndpoint("http://provider.invalid", &http.Client{Transport: provider})
	callers := map[string]string{}

	previews := map[string][]byte{}
	for _, u := range r.Uses {
		if u.Kind != writtenKinds["sql"] {
			continue
		}
		e := u.EntryFacts
		if e == nil || e.HTTP == nil {
			t.Fatal("missing caller")
		}
		name := strings.TrimSuffix(strings.TrimPrefix(e.HTTP.Path, "/"), ".php")
		if name != "first" && name != "second" || slices.Contains(slices.Collect(maps.Values(callers)), name) {
			t.Fatalf("unexpected or repeated caller %q", name)
		}
		callers[u.ID] = name
		if sqlTextOperation(u) {
			for _, d := range u.Dependencies {
				t.Logf("%s SQL text dependency %q", name, d.Source.Text)
			}
		}
		preview, err := client.Preview(u)
		if err != nil {
			t.Fatal(err)
		}
		previews[u.ID] = preview.Request
	}
	if len(provider.sent) != 0 {
		t.Fatal("preview sent a request")
	}
	bodies := map[string][]byte{}
	client.AssessScheduled(context.Background(), r, ScheduleOptions{Limit: 10, OnlyFamilies: []string{"sql"}, SaveTrace: func(id string, trace DecisionTrace) error {
		if len(trace.Request) > 0 {
			bodies[id] = trace.Request
		}
		return nil
	}})
	t.Logf("callers %d, transports %d, traces %d", len(callers), len(provider.sent), len(bodies))
	if len(provider.sent) != 2 || len(callers) != 2 || len(bodies) != 2 {
		t.Fatalf("expected two SQL callers with one request apiece")
	}
	if bytes.Equal(provider.sent[0], provider.sent[1]) {
		t.Log("identical request bodies for both callers")
	}
	if !sameModuleRequests(bodies, provider.sent) {
		t.Fatal("trace and transport bodies differ")
	}
	for id, body := range bodies {
		if !bytes.Equal(previews[id], body) {
			t.Errorf("preview and trace differ for %s", id)
		}
		var value any
		if err := json.Unmarshal(body, &value); err != nil {
			t.Fatal(err)
		}
		text := requestText(value)
		t.Logf("%s %d bytes", callers[id], len(body))
		if !strings.Contains(text, callers[id]+"ID") {
			t.Errorf("missing input for %s", callers[id])
		}
		other := "first"
		if callers[id] == "first" {
			other = "second"
		}
		if strings.Contains(text, other+"ID") {
			// The connection probe also measures whole-file SQL text excerpts.
			if operation == "db.execute" {
				t.Logf("%s request also includes %sID", callers[id], other)
			} else {
				t.Errorf("%s request also includes %sID", callers[id], other)
			}
		}
		if !strings.Contains(text, operation) {
			t.Errorf("%s: missing operation", id)
		}
	}
	return bodies
}
