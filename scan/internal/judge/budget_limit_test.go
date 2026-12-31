package judge

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// TestRequestBudgetProductionLimit scales the middleware fixtures past the
// real limit. Each header has a unique name and its body needs no JSON escapes,
// so a lossless omission can be checked against the actual request bytes.
func TestRequestBudgetProductionLimit(t *testing.T) {
	const limit = 64 << 10
	if requestLimit != limit {
		t.Fatalf("expected production request limit %d, got %d", limit, requestLimit)
	}
	c, err := New("openai", "fixture-model", "offline")
	if err != nil {
		t.Fatal(err)
	}
	var mounts strings.Builder
	for i := range 12 {
		fmt.Fprintf(&mounts, "app.use((req,res,next)=>{res.setHeader('x-h%d','%s');next()});\n", i, strings.Repeat("a", 4608))
	}
	for _, tc := range []struct{ name, kind, header, call string }{
		{"command", "command_execution_candidate", "import { exec } from 'child_process';", "exec('ls '+v);"},
		{"path", "path_traversal_candidate", "import fs from 'fs';", "fs.readFile('/srv/'+v,()=>{});"},
		{"nosql", "nosql_query_candidate", "import * as MarsDB from 'marsdb';const users=new MarsDB.Collection('users');", "users.find({name:v});"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "import express from 'express';" + tc.header + "const app=express();\n" + mounts.String() +
				"app.post('/x',(req,res)=>{const v=req.query.v;" + tc.call + "res.send('ok')});"
			u, _ := familyFixtureUse(t, map[string]string{"server.ts": source}, tc.kind)
			full, err := c.payloadForm(u, true)
			if err != nil || len(full) <= limit {
				t.Fatalf("expected oversized compact request, got %d bytes, err=%v", len(full), err)
			}
			sent, omitted, err := c.budgetedPayload(u)
			if err != nil || len(sent) > limit || !bytes.Contains(sent, []byte("req.query.v")) {
				t.Fatalf("expected the input in a bounded request, got %d bytes, err=%v", len(sent), err)
			}
			lossless, lossyBytes := 0, 0
			for _, o := range omitted {
				if !o.Lossless {
					lossyBytes += o.Bytes
					continue
				}
				lossless++
				if !bytes.Contains(sent, []byte(source[o.Span.StartByte:o.Span.EndByte])) {
					t.Errorf("missing lossless %s at line %d", o.Kind, o.Span.StartLine)
				}
			}
			t.Logf("compact=%d sent=%d lossless=%d lossy=%d lossy_bytes=%d", len(full), len(sent), lossless, len(omitted)-lossless, lossyBytes)
			if lossless == 0 || lossyBytes == 0 {
				t.Error("fixture must exercise both lossless and lossy omissions")
			}
			again, records, err := c.budgetedPayload(u)
			if err != nil || !bytes.Equal(sent, again) || !slices.Equal(omitted, records) {
				t.Errorf("budgeting the same input twice changed the request or its omissions: %v", err)
			}
		})
	}
}
