package judge

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// builtRequests scans files and returns the input of each request that the scan would send,
// with the digest of the whole request.
func builtRequests(t *testing.T, files map[string]string) (inputs, digests []string) {
	t.Helper()
	r, err := pipeline.Analyze(writeFixture(t, files), "")
	if err != nil {
		t.Fatal(err)
	}
	c, err := New("gemini", "gemini-decision-1", "offline")
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range r.Uses {
		if !AssessableUse(u) {
			continue
		}
		p, err := c.payload(u)
		if err != nil {
			t.Fatal(err)
		}
		var body struct {
			Input string `json:"input"`
		}
		if err := json.Unmarshal(p, &body); err != nil {
			t.Fatal(err)
		}
		inputs, digests = append(inputs, body.Input), append(digests, requestDigest(u, p))
	}
	return inputs, digests
}

// originLines are the places that a request lists as mentions, and all places at which it
// shows the function named elsewhere.
func originLines(t *testing.T, input string) (mentions, shown []string) {
	t.Helper()
	var in struct {
		Origin struct {
			Mentions   []struct{ At string } `json:"mentions"`
			HandedOver []struct{ At string } `json:"handed_over"`
		} `json:"function_origin"`
	}
	if err := json.Unmarshal([]byte(input), &in); err != nil {
		t.Fatal(err)
	}
	for _, m := range in.Origin.Mentions {
		mentions, shown = append(mentions, m.At), append(shown, m.At)
	}
	for _, m := range in.Origin.HandedOver {
		shown = append(shown, m.At)
	}
	return mentions, shown
}

// uncalled is one program for each language with a function that no route reaches: a command
// with its parameter, and one line of the application that names it.
var uncalled = map[string]struct {
	code, app        string // the files
	source, call     string // their text
	note             string // a line of a test that no reader resolves, so only the search finds it
	tests, lookalike []string
}{
	"JavaScript": {"lib/pack.js", "jobs/latest.js",
		"const { exec } = require('child_process')\nfunction packBox(size) {\n  exec('pack ' + size)\n}\nmodule.exports = { packBox }\n", "queue.push('packBox', job.size)\n", "log.info('see packBox now')\n",
		[]string{"test/a.js", "tests/a.js", "lib/__tests__/a.js", "lib/__mocks__/a.js", "spec/a.js", "specs/a.js", "e2e/a.js", "lib/a.test.js", "lib/a.spec.js", "lib/a_test.js", "lib/a_tests.js", "lib/test_a.js", "lib/conftest.js"},
		[]string{"fixtures/load.js", "lib/test.js"}},
	"TypeScript": {"lib/pack.ts", "jobs/latest.ts",
		"import { exec } from 'child_process'\nexport function packBox(size: string) {\n  exec('pack ' + size)\n}\n", "queue.push('packBox', job.size)\n", "log.info('see packBox now')\n",
		[]string{"test/a.ts", "tests/a.ts", "lib/__tests__/a.ts", "lib/__mocks__/a.ts", "spec/a.ts", "specs/a.ts", "e2e/a.ts", "lib/a.test.ts", "lib/a.spec.ts", "lib/a_test.ts", "lib/a_tests.ts", "lib/test_a.ts", "lib/conftest.ts"},
		[]string{"fixtures/load.ts", "lib/test.ts"}},
	"Python": {"box/pack.py", "jobs/run.py",
		"import os\n\ndef pack_box(size):\n    os.system('pack ' + size)\n", "queue.push('pack_box', job.size)\n", "log.info('see pack_box now')\n",
		[]string{"test/a.py", "tests/a.py", "box/__tests__/a.py", "box/__mocks__/a.py", "spec/a.py", "specs/a.py", "e2e/a.py", "box/a.test.py", "box/a.spec.py", "box/a_test.py", "box/a_tests.py", "box/test_a.py", "box/conftest.py", "box/tests.py"},
		[]string{"contest.py", "fixtures/load.py"}},
	"PHP": {"lib/pack.php", "jobs/Latest.php",
		"<?php\nfunction pack_box($size) {\n  exec('pack ' . $size);\n}\n", "<?php\n$queue->push('pack_box', $job->size);\n", "<?php\n$log->info('see pack_box now');\n",
		[]string{"test/a.php", "tests/a.php", "lib/__tests__/a.php", "lib/__mocks__/a.php", "spec/a.php", "specs/a.php", "e2e/a.php", "lib/a.test.php", "lib/a.spec.php", "lib/a_test.php", "lib/a_tests.php", "lib/test_a.php", "lib/conftest.php", "lib/BoxTest.php", "lib/BoxCest.php"},
		[]string{"admin/test.php", "fixtures/load.php"}},
}

func place(file, text string) string {
	if strings.HasPrefix(text, "<?php") {
		return file + ":2"
	}
	return file + ":1"
}

// No mention in a request is a line of a test, in every language and for every name of a test
// file on the shared list. A call that a reader resolves is in another list and not tested here.
func TestRequestsShowNoLineOfATest(t *testing.T) {
	for language, p := range uncalled {
		for _, test := range p.tests {
			t.Run(language+" "+test, func(t *testing.T) {
				inputs, _ := builtRequests(t, map[string]string{p.code: p.source, p.app: p.call, test: p.note})
				if len(inputs) != 1 {
					t.Fatalf("%d requests", len(inputs))
				}
				mentions, shown := originLines(t, inputs[0])
				if slices.Contains(mentions, place(test, p.note)) {
					t.Errorf("the line of the test is a mention: %q", mentions)
				}
				if !slices.Contains(shown, place(p.app, p.call)) {
					t.Errorf("the line of the application is not shown: %q", shown)
				}
			})
		}
	}
}

// A file whose name only looks like a test is shown as before.
func TestRequestsShowFilesThatOnlyLookLikeTests(t *testing.T) {
	for language, p := range uncalled {
		t.Run(language, func(t *testing.T) {
			files := map[string]string{p.code: p.source, p.app: p.call}
			for _, file := range p.lookalike {
				files[file] = p.call
			}
			inputs, _ := builtRequests(t, files)
			if len(inputs) != 1 {
				t.Fatalf("%d requests", len(inputs))
			}
			_, shown := originLines(t, inputs[0])
			for _, file := range append([]string{p.app}, p.lookalike...) {
				if !slices.Contains(shown, place(file, p.call)) {
					t.Errorf("%s is not shown: %q", file, shown)
				}
			}
		})
	}
}

// A test that changes no order of the names changes no request.
func TestRequestsAreTheSameWithoutTheTests(t *testing.T) {
	java := `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import java.lang.Runtime;
@RestController class Pack {
 @GetMapping("/pack")
 public void pack(@RequestParam("size") String size) throws java.io.IOException {
  Runtime.getRuntime().exec(new String[]{"/opt/pack", size});
 }
}`
	programs := map[string][2]map[string]string{
		"Java": {{"src/main/java/Pack.java": java}, {"src/test/java/PackCheck.java": "class PackCheck { void run() { runner.check(\"Pack\", \"safe\"); } }\n"}},
	}
	for language, p := range uncalled {
		programs[language] = [2]map[string]string{{p.code: p.source, p.app: p.call}, {p.tests[1]: p.call}}
	}
	for language, p := range programs {
		t.Run(language, func(t *testing.T) {
			_, without := builtRequests(t, p[0])
			for file, text := range p[1] {
				p[0][file] = text
			}
			_, with := builtRequests(t, p[0])
			if len(with) != 1 || !slices.Equal(with, without) {
				t.Errorf("requests with the test %q, without %q", with, without)
			}
		})
	}
}
