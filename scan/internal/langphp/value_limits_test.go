package langphp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Code that puts a value into itself, as caches, parsers and trees do, made the scan run
// out of memory. Each case must end soon, keep its record and name the limit it reached.
func TestValuesThatGrow(t *testing.T) {
	lines := func(n int, format string) string {
		var b strings.Builder
		for i := range n {
			b.WriteString(strings.ReplaceAll(format, "%d", fmt.Sprint(i)) + "\n")
		}
		return b.String()
	}
	for _, tc := range []struct{ name, body, gap string }{
		{"closure made from itself", `$f = $f(...); $f($x); exec($x);`, ""},
		{"two closures made from each other", `$g = $f(...); $f = $g(...); $f($x); exec($x);`, ""},
		{"array that holds itself", `$a['d'] = $x; $a['me'] = $a; $this->each($a); exec($a['me']);`, ""},
		{"two arrays that hold each other", `$a['d'] = $x; $b['a'] = $a; $a['b'] = $b; $b['c'] = $a; $this->each($b); exec($b['c']);`, ""},
		{"array that doubles", `$a['d'] = $x;` + lines(40, `$a['l%d'] = $a; $a['r%d'] = $a;`) + `$this->each($a); exec($a['l39']);`, "work_limit"},
		{"object that holds itself", `$n = new Node(); $n->d = $x;` + lines(40, `if ($f) { $n->l%d = $n; } else { $n->r%d = $n; }`) + `exec($x);`, ""},
		{"branches that join a value with itself", lines(60, `if ($f) { $x = $x . $this->more($x); } else { $x = $x . $x; }`) + `exec($x);`, ""},
		{"loops in loops", strings.Repeat(`foreach ($f as $i) { $x = $x . other($x) . $i; `, 14) + strings.Repeat("}", 14) + `exec($x);`, ""},
		{"more steps than the limit", `$n = new Node();` + lines(phpListLimit+50, `$x .= $n->p%d;`) + `exec($x);`, "work_limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			code := "<?php\nclass Node { public $d; }\nclass A { private function each(array $all) {} public function a($x, $f, $a, $b) {\n" + tc.body + "\n} }\n"
			if err := os.WriteFile(filepath.Join(root, "a.php"), []byte(code), 0o600); err != nil {
				t.Fatal(err)
			}
			done := make(chan *analysis.AnalysisReport, 1)
			go func() {
				r, _ := Analyze(root, "")
				done <- r
			}()
			select {
			case <-time.After(20 * time.Second):
				t.Fatal("the scan did not end")
			case r := <-done:
				if r == nil || len(r.Uses) != 1 {
					t.Fatalf("want one record, got %+v", r)
				}
				if tc.gap != "" && !strings.Contains(fmt.Sprintf("%+v", r.Uses[0].Gaps), tc.gap) {
					t.Errorf("no %s in %+v", tc.gap, r.Uses[0].Gaps)
				}
			}
		})
	}
}
