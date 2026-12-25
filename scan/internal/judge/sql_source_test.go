package judge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

func TestSQLSourceDependencies(t *testing.T) {
	for _, ext := range []string{"py", "js", "ts"} {
		shapes := []string{"nested", "member", "spaced", "competing", "shadow", "imported", "ordered"}
		if ext == "py" {
			shapes = append(shapes, "local", "duplicate", "qualified")
		} else {
			shapes = append(shapes, "namespace", "require", "missing")
		}
		for _, shape := range shapes {
			t.Run(ext+"/"+shape, func(t *testing.T) {
				files, want := sourceDependencies(ext, shape)
				root := t.TempDir()
				for name, code := range files {
					if err := os.WriteFile(filepath.Join(root, name), []byte(code), 0600); err != nil {
						t.Fatal(err)
					}
				}
				r, err := pipeline.Analyze(root, "")
				if err != nil {
					t.Fatal(err)
				}
				c, err := New("gemini", "gemini-decision-1", "offline")
				if err != nil {
					t.Fatal(err)
				}
				count := 0
				for _, u := range r.Uses {
					if !sqlTextOperation(u) {
						continue
					}
					count++
					wire, err := c.sqlTextPayload(u)
					if err != nil {
						t.Fatal(err)
					}
					q, ok := invocationEnvelope(wire)
					if !ok {
						t.Fatal("unreadable question")
					}
					var shown []string
					for _, e := range q.Source {
						shown = append(shown, e.Text)
					}
					source := strings.Join(shown, "\n")
					for _, part := range append(want, "read(n)", "SELECT id FROM items") {
						if !strings.Contains(source, part) {
							t.Errorf("lost %s in %s", part, source)
						}
					}
					if strings.Contains(source, "unrelated") {
						t.Error("included unrelated function")
					}
					limited := shape == "competing" || shape == "duplicate" || shape == "missing"
					if strings.Contains(string(wire), "source_limits") != limited {
						t.Errorf("want source limit %v, got %s", limited, source)
					}
				}
				if count != 1 {
					t.Fatalf("wanted one SQL invocation, got %d", count)
				}
			})
		}
	}
}

func sourceDependencies(ext, shape string) (map[string]string, []string) {
	header := "const express=require('express'); const app=express();\n"
	receiver := "const db=factory();\n"
	read := "function read(v){\n db.query('SELECT id FROM items WHERE id = ' + v);\n if (v) { other() }\n}\n"
	route := "app.get('/x',(req,res)=>{\n"
	call := "const n=Number(req.query.a);\nif(n>0) read(n);\n})\n"
	member := "const client={}; client.db=storage.connect();\n"
	imp := "const {db,check}=require('./rules');\n"
	rules := "const storage=require('storage');\nconst db=storage.connect();\nfunction check(v){return v>0}\nfunction unrelated(){return 9}\nmodule.exports={check,db};\n"
	guard := "if(!check(v)) return; "
	want := []string{"Number(req.query.a)", "if(n>0)"}
	if ext == "py" {
		header = "from flask import Flask, request\napp=Flask(__name__)\n"
		receiver = "db=factory()\n"
		read = "def read(v):\n    db.run('SELECT id FROM items WHERE id = '+str(v))\n    if v: other()\n"
		route = "@app.get('/')\ndef entry():\n"
		call = "    n=int(request.args.get('a'))\n    if n>0: read(n)\n"
		member = "class Box: pass\nclient=Box()\nclient.db=storage.connect()\n"
		imp = "from rules import db, check\n"
		rules = "import storage\ndb=storage.connect()\nMIN=5\ndef check(v): return v>MIN\ndef unrelated(): return 9\n"
		guard = "if not check(v): return\n    "
		want = []string{"int(request.args.get('a'))", "if n>0"}
	}
	files := map[string]string{}
	switch shape {
	case "nested":
		if ext == "py" {
			read = "    " + strings.ReplaceAll(strings.TrimSuffix(read, "\n"), "\n", "\n    ") + "\n"
		}
		route += read
		read = ""
	case "member", "spaced", "competing", "shadow":
		setup := "client.db=storage.connect()"
		if shape == "spaced" || shape == "competing" {
			setup = "client . db=storage.connect()"
			member = strings.Replace(member, "client.db=storage.connect()", setup, 1)
		}
		if shape == "competing" {
			member += "client.db=other()\n"
			want = append(want, "client.db=other()")
		}
		if shape == "shadow" {
			if ext == "py" {
				member += "def unrelated(client): client.db=other()\n"
			} else {
				member += "{const client={}; client.db=unrelated()}\n"
			}
		}
		receiver = "const storage=require('storage');\n" + member
		if ext == "py" {
			receiver = "import storage\n" + member
		}
		read = strings.Replace(read, "db.", "client.db.", 1)
		want = append(want, setup)
		if ext == "py" {
			want = append(want, "import storage")
		} else {
			want = append(want, "require('storage')")
		}
	case "local", "duplicate", "qualified":
		receiver = "from rules import db\n"
		guard = "from rules import check\n    " + guard
		if shape == "qualified" {
			guard = "import rules\n    if not rules.check(v): return\n    "
		}
		if shape == "duplicate" {
			rules += "def check(v): return v<20\n"
			want = append(want, "return v<20")
		}
		files["rules.py"] = rules
		read = strings.Replace(read, "db.", guard+"db.", 1)
		want = append(want, "MIN=5", "return v>MIN", "db=storage.connect()", "import storage")
	case "namespace", "require", "missing":
		receiver = "import * as rules from './rules';\n"
		if shape == "require" {
			receiver = "const rules=require('./rules');\n"
		} else {
			rules = "import storage from 'storage';\nexport const db=storage.connect();\nexport function check(v){return v>0}\nfunction unrelated(){return 9}\n"
		}
		if ext == "ts" {
			rules = strings.Replace(rules, "check(v)", "check(v:number)", 1)
			read = strings.Replace(read, "read(v)", "read(v:number)", 1)
		}
		if shape == "missing" {
			rules = strings.Replace(rules, "export const db", "const db", 1)
		} else {
			want = append(want, "db=storage.connect()", "'storage'", "return v>0")
		}
		files["rules."+ext] = rules
		read = strings.Replace(read, "db.", "if(!rules.check(v)) return; rules.db.", 1)
	case "imported":
		files["rules."+ext] = rules
		receiver = imp
		read = strings.Replace(read, "db.", guard+"db.", 1)
		want = append(want, "check(v)", "db=storage.connect()")
		if ext == "py" {
			want = append(want, "MIN=5", "return v>MIN")
		} else {
			want = append(want, "return v>0")
		}
	case "ordered":
		if ext != "py" {
			call = strings.Replace(call, "const n=", "let n=req.query.a; n=", 1)
		}
	}
	files["app."+ext] = header + receiver + read + route + call
	return files, want
}

func TestSQLInvocationEarlyReturn(t *testing.T) {
	for _, ext := range []string{"js", "ts"} {
		t.Run(ext, func(t *testing.T) {
			files, _ := sourceDependencies(ext, "ordered")
			file := "app." + ext
			code := strings.Replace(files[file], "if (v) { other() }", "if (!v) return;\n db.query('SELECT id FROM later WHERE id = ' + v);", 1)
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, file), []byte(code), 0600); err != nil {
				t.Fatal(err)
			}
			r, err := pipeline.Analyze(root, "")
			if err != nil {
				t.Fatal(err)
			}
			c, err := New("gemini", "gemini-decision-1", "offline")
			if err != nil {
				t.Fatal(err)
			}
			var early, late int
			for _, u := range r.Uses {
				if !sqlTextOperation(u) {
					continue
				}
				wire, err := c.sqlTextPayload(u)
				if err != nil {
					t.Fatal(err)
				}
				q := decodeInvocation(t, wire)
				var shown string
				for _, e := range q.Source {
					shown += e.Text
				}
				isLater := strings.Contains(q.Call.Text, "FROM later")
				if isLater {
					late++
				} else {
					early++
				}
				if !strings.Contains(shown, "FROM items") || !strings.Contains(shown, "read(n)") ||
					strings.Contains(shown, "FROM later") != isLater ||
					strings.Contains(shown, "if (!v) return") != isLater {
					t.Errorf("wrong source for %s", q.Call.Text)
				}
			}
			if early != 1 || late != 1 {
				t.Fatalf("got %d early, %d late", early, late)
			}
		})
	}
}
