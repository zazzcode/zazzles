package judge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// All examples have input in at least one member. A known fixed selection
// can rule out the supplemental request. Inconclusive projections must not.
func TestOpenProjection(t *testing.T) {
	for _, tc := range []struct {
		name, language, body string
		ask                  bool
		argument             string
	}{
		{"skipped member", "javascript", "const [ /* unused */ ,cmd]=[x,'date']", false, ""},
		{"keyed", "php", "$row=['other'=>$x,'action'=>'date']; ['action'=>$cmd]=$row;", false, ""},
		{"local result", "javascript", "function move(a,b,c){return [c,a,b]} const [,,cmd]=move('one',x,'two')", true, "x"},
		{"local result fixed", "javascript", "function move(a,b,c){return [c,a,b]} const [,,cmd]=move(x,'one','two')", false, ""},
		{"named return", "php", "function move($p,$q){return ['left'=>$q,'right'=>$p];} ['right'=>$cmd]=move($x,'date');", true, "$x"},
		{"named return fixed", "php", "function move($p,$q){return ['left'=>$q,'right'=>$p];} ['right'=>$cmd]=move('date',$x);", false, ""},
		{"spread", "javascript", "const [cmd]=[...[x],'date']", true, ""},
		{"mutation", "javascript", "const row=['date',x]; const alias=row; alias[0]=x; const [cmd]=row", true, ""},
		{"write through reference", "php", "$row=['date',$x]; $alias=&$row; $alias[0]=$x; [$cmd]=$row;", true, ""},
		{"competing returns", "javascript", "function move(a,b){if (b) return [b,a]; return [a,b]} const [cmd]=move('date',x)", true, ""},
		{"write inside return", "javascript", "function move(a,b){return [a=b,a]} const [,cmd]=move('date',x)", true, ""},
		{"hoisted replacement", "javascript", "function move(a,b){return [a,b]} const [cmd]=move('date',x); function move(a,b){return [b,a]}", true, ""},
		{"destructured write", "javascript", ";[move]=[(a,b)=>[b,a]]; function move(a,b){return [a,b]} const [cmd]=move('date',x)", true, ""},
		{"var replacement", "javascript", "var move=(a,b)=>[b,a]; function move(a,b){return [a,b]} const [cmd]=move('date',x)", true, ""},
		{"JS update", "javascript", "let [cmd,arg]=['date',x]; cmd+=arg", true, ""},
		{"JS callback write", "javascript", "let [cmd,arg]=['date',x]; [1].forEach(()=>{cmd=cmd+arg})", true, ""},
		{"JS closure write", "javascript", "let [cmd,arg]=['date',x]; function add(){cmd=cmd+arg} add()", true, ""},
		{"JS loop update", "javascript", "let [cmd,arg]=['date',x]; for(const p of arg.split(',')){cmd+=' '+p}", true, ""},
		{"JS prior container update", "javascript", "const pair=['date',x];let [cmd,arg]=pair;cmd+=arg", true, ""},
		{"JS opaque call", "javascript", "let [cmd,arg]=['date',x]; unknown()", true, ""},
		{"JS fixed immediate use", "javascript", "let [cmd,arg]=['date',x]; ;", false, ""},
		{"PHP update", "php", "[$cmd,$arg]=['date',$x]; $cmd.=$arg;", true, ""},
		{"PHP update through reference", "php", "[$cmd,$arg]=['date',$x]; $r=&$cmd; $r.=$arg;", true, ""},
		{"PHP closure write", "php", "[$cmd,$arg]=['date',$x]; $add=function() use (&$cmd,$arg){$cmd=$cmd.$arg;}; $add();", true, ""},
		{"PHP opaque call", "php", "[$cmd,$arg]=['date',$x]; unknown($cmd,$arg);", true, ""},
		{"earlier replacement", "javascript", "move = (a,b)=>[b,a]; function move(a,b){return [a,b]} const [cmd]=move('date',x)", true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := t.TempDir()
			code := "const app=require('express')()\nconst {exec}=require('child_process')\napp.get('/',(req,res)=>{\nconst x=req.query.arg\n" + tc.body + "\nexec(cmd)\n})\napp.listen(3000)\n"
			if tc.language == "php" {
				code = "<?php\n$x=$_GET['arg'];\n" + tc.body + "\nsystem($cmd);\n"
			}
			files := writtenLanguages[tc.language]
			for path, data := range map[string]string{files.file: code, files.manifest: files.dependencies} {
				if err := os.WriteFile(filepath.Join(d, path), []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			r, err := pipeline.Analyze(d, "")
			if err != nil {
				t.Fatal(err)
			}
			found := false
			c, err := New("gemini", "gemini-decision-1", "offline")
			if err != nil {
				t.Fatal(err)
			}
			for _, u := range r.Uses {
				if u.Kind != "command_execution_candidate" {
					continue
				}
				selectOperation(&u)
				if !u.OpenCall() {
					continue
				}
				found = true
				payload, err := c.payload(u)
				if err != nil {
					t.Fatal(err)
				}
				var request struct{ Input string }
				var data struct {
					Selection map[string]documentSpan `json:"selected_return"`
					Wire      string                  `json:"wire_version"`
				}
				if json.Unmarshal(payload, &request) != nil || json.Unmarshal([]byte(request.Input), &data) != nil {
					t.Fatal("invalid request")
				}
				if tc.argument == "" {
					if len(data.Selection) != 0 || data.Wire != "" {
						t.Fatal("uncertain selection stated as fact")
					}
				} else if data.Wire != "open-call-selection-v1" || len(data.Selection) != 4 || data.Selection["actual_argument"].Text != tc.argument || data.Selection["formal_parameter"].Text != data.Selection["returned_member"].Text {
					t.Fatalf("projection: %+v", data)
				}
			}
			if found != tc.ask {
				t.Fatalf("open request %v, want %v", found, tc.ask)
			}
		})
	}
}

// Passing request data to a renderer does not establish what it emits.
func TestUnreadOutputStaysInReview(t *testing.T) {
	for _, end := range []string{
		"return render_template_string('<p>{{ n }}</p>',n=d['n'])",
		"return render_template('page.html',n=d['n'])",
		"result=render_template('page.html',n=d['n']); return result",
	} {
		dir := t.TempDir()
		program := "from flask import Flask,request,render_template_string,render_template\napp=Flask(__name__)\n@app.route('/')\ndef home():\n    value=request.args['key']\n    d={}; d['n']=value\n    " + end + "\n"
		if err := os.WriteFile(filepath.Join(dir, "app.py"), []byte(program), 0600); err != nil {
			t.Fatal(err)
		}
		r, err := pipeline.Analyze(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, u := range r.Uses {
			selectOperation(&u)
			if !u.OpenCall() {
				continue
			}
			found = true
			if a, held := resolutionGate(u); !held || a.FindingStatus != "needs_evidence" {
				t.Fatalf("%s: renderer could confirm without output evidence", end)
			}
		}
		if !found {
			t.Fatalf("%s: missing review record", end)
		}
	}
}

func TestOpenCallDoesNotDuplicateFunction(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "page.php"), []byte("<?php\n$run=function ($c){system($c);}; $run('ls '.$_GET['x']);"), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := pipeline.Analyze(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, u := range r.Uses {
		if u.Kind == "command_execution_candidate" {
			count++
			if u.OpenCall() {
				t.Fatal("the precise record should own the call")
			}
		}
	}
	if count != 1 {
		t.Fatalf("got %d records for one call", count)
	}
}
