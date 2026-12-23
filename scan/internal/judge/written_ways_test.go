package judge

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

var (
	updateWrittenWays = flag.Bool("update-written-ways", false, "write gaps.txt of the programs from the results")
	writtenWaysDir    = flag.String("written-ways", filepath.Join("testdata", "written_ways"), "the folder of the programs")
)

// writtenWay is one small program: one weakness, or harmless code, written in one ordinary way.
type writtenWay struct {
	name, group, kind string
	// source is the line with the value from outside, call the dangerous line, handedOver the
	// line that hands a middleware over.
	source, call, handedOver string
	program                  string
}

var writtenLanguages = map[string]struct{ file, manifest, dependencies string }{
	"python":     {"app.py", "requirements.txt", "flask==3.0.0\nrequests==2.31.0\n"},
	"php":        {"index.php", "composer.json", `{"require":{"slim/slim":"4.12.0"}}`},
	"javascript": {"app.js", "package.json", `{"name":"m","dependencies":{"express":"4.18.0","axios":"1.0.0","mysql2":"3.0.0"}}`},
}

var writtenKinds = map[string]string{
	"command": "command_execution_candidate", "sql": "sql_query_candidate", "path": "path_traversal_candidate", "ssrf": "ssrf_candidate",
	"redirect": "open_redirect_candidate", "code": "code_execution_candidate", "html": "xss_candidate",
}

func readWrittenWays(t *testing.T, language string) []writtenWay {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(*writtenWaysDir, language+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	var out []writtenWay
	for _, part := range strings.Split("\n"+string(text), "\n== ")[1:] {
		head, program, ok := strings.Cut(part, "\n--\n")
		lines := strings.Split(head, "\n")
		group, way, named := strings.Cut(lines[0], " ")
		weakness, _, _ := strings.Cut(way, "/")
		w := writtenWay{name: language + " " + lines[0], group: group, kind: writtenKinds[weakness], program: program + "\n"}
		if !ok || !named || w.kind == "" {
			t.Fatalf("%s: %q is no program", language, lines[0])
		}
		for _, line := range lines[1:] {
			switch value := line[2:]; line[:2] {
			case "< ":
				w.source = value
			case "> ":
				w.call = value
			case "@ ":
				w.handedOver = value
			}
		}
		out = append(out, w)
	}
	return out
}

// requestText is every text of a request, also of the JSON that it holds as a text.
func requestText(v any) string {
	switch v := v.(type) {
	case string:
		var inner any
		if strings.HasPrefix(v, "{") && json.Unmarshal([]byte(v), &inner) == nil {
			return requestText(inner)
		}
		return v + "\n"
	case []any:
		var b strings.Builder
		for _, x := range v {
			b.WriteString(requestText(x))
		}
		return b.String()
	case map[string]any:
		var b strings.Builder
		for _, k := range slices.Sorted(maps.Keys(v)) {
			b.WriteString(requestText(v[k]))
		}
		return b.String()
	}
	return ""
}

// requestRecorder takes the place of the provider: it keeps each request and refuses it.
type requestRecorder struct{ sent [][]byte }

func (r *requestRecorder) RoundTrip(req *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	r.sent = append(r.sent, body)
	return &http.Response{StatusCode: http.StatusBadRequest, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("{}")), Request: req}, nil
}

// result says what is missing for a program, or nothing, and whether the model would be asked.
func (w writtenWay) result(language string) (missing string, asked bool, err error) {
	root, err := os.MkdirTemp("", "written")
	if err != nil {
		return "", false, err
	}
	defer os.RemoveAll(root)
	files := writtenLanguages[language]
	for name, text := range map[string]string{files.file: w.program, files.manifest: files.dependencies} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o600); err != nil {
			return "", false, err
		}
	}
	r, err := pipeline.Analyze(root, "")
	if err != nil {
		return "", false, err
	}
	records := map[string]bool{}
	for _, u := range r.Uses {
		if u.Kind == w.kind {
			records[u.ID] = true
		}
	}
	c, err := New("gemini", "gemini-decision-1", "test-key")
	if err != nil {
		return "", false, err
	}
	provider := &requestRecorder{}
	c.http, c.endpoint = &http.Client{Transport: provider}, "http://provider.invalid"
	var requests [][]byte
	c.AssessScheduled(context.Background(), r, ScheduleOptions{Limit: 100, SaveTrace: func(id string, trace DecisionTrace) error {
		if records[id] && slices.ContainsFunc(provider.sent, func(sent []byte) bool { return bytes.Equal(sent, trace.Request) }) {
			requests = append(requests, trace.Request)
		}
		return nil
	}})
	report.Enrich(r)
	asked = len(requests) > 0
	if w.group == "harmless" {
		for _, f := range r.Findings {
			if strings.HasPrefix(f.Status, "confirmed_") {
				return "confirmed without the model", asked, nil
			}
		}
		return "", asked, nil
	}
	if len(records) == 0 {
		return "no record", false, nil
	}
	if len(requests) == 0 {
		// The reason starts with its code, such as blocker_unresolvable.
		for _, u := range r.Uses {
			if code, _, _ := strings.Cut(u.Assessment.Reason, " fixes this record"); records[u.ID] {
				return "no request, " + strings.ReplaceAll(code, ": ", " "), false, nil
			}
		}
	}
	complete := false
	for _, request := range requests {
		var body any
		if err := json.Unmarshal(request, &body); err != nil {
			return "", false, err
		}
		text := requestText(body)
		complete = complete || strings.Contains(text, w.source) && strings.Contains(text, w.call)
	}
	switch {
	case !complete:
		return "the request lacks the code", true, nil
	case w.handedOver != "" && !w.listed(r):
		return "the line that hands it over is not listed", true, nil
	}
	return "", true, nil
}

// listed reports whether the report has the line that hands the middleware over.
func (w writtenWay) listed(r *analysis.AnalysisReport) bool {
	if r.SharedCode == nil {
		return false
	}
	lines := strings.Split(w.program, "\n")
	for _, reg := range r.SharedCode.Registrations {
		for i := reg.Site.StartLine; i > 0 && i <= reg.Site.EndLine && i <= len(lines); i++ {
			if strings.TrimSpace(lines[i-1]) == w.handedOver {
				return true
			}
		}
	}
	return false
}

// TestWrittenWays scans small programs that have the same weakness in many ordinary ways of
// writing. Each weak one has to give a request to the model with the line of the value from
// outside and the dangerous line. A middleware also needs the line that hands it over, and
// harmless code must not be confirmed without the model. No model is asked here.
//
// A weakness counts, not a way of writing: the same rule has to hold for ways that are not here.
//
// testdata/written_ways/gaps.txt lists what does not work yet. The test fails for a program
// that is missing there, and for one that is there although it works.
func TestWrittenWays(t *testing.T) {
	gapsFile := filepath.Join(*writtenWaysDir, "gaps.txt")
	known := map[string]string{}
	if text, err := os.ReadFile(gapsFile); err == nil {
		for line := range strings.Lines(string(text)) {
			if name, what, ok := strings.Cut(strings.TrimSpace(line), ": "); ok && !strings.HasPrefix(line, "#") {
				known[name] = what
			}
		}
	}
	var mu sync.Mutex
	gaps, count := map[string]string{}, map[string][3]int{}
	t.Run("programs", func(t *testing.T) {
		work := make(chan struct{}, runtime.GOMAXPROCS(0))
		var wg sync.WaitGroup
		for language := range writtenLanguages {
			for _, w := range readWrittenWays(t, language) {
				wg.Add(1)
				work <- struct{}{}
				go func() {
					defer func() { <-work; wg.Done() }()
					what, asked, err := w.result(language)
					mu.Lock()
					defer mu.Unlock()
					if err != nil {
						t.Errorf("%s: %v", w.name, err)
					}
					n := count[language+" "+w.group]
					n[1]++
					if what == "" {
						n[0]++
					} else {
						gaps[w.name] = what
					}
					if asked {
						n[2]++
					}
					count[language+" "+w.group] = n
				}()
			}
		}
		wg.Wait()
	})
	for _, k := range slices.Sorted(maps.Keys(count)) {
		t.Logf("%-22s %3d of %3d as wanted, the model asked for %3d", k, count[k][0], count[k][1], count[k][2])
	}
	if *updateWrittenWays {
		var b strings.Builder
		b.WriteString("# What TestWrittenWays (written_ways_test.go) finds missing today. The goal is an empty list.\n")
		for _, k := range slices.Sorted(maps.Keys(gaps)) {
			fmt.Fprintf(&b, "%s: %s\n", k, gaps[k])
		}
		if err := os.WriteFile(gapsFile, []byte(b.String()), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	for _, k := range slices.Sorted(maps.Keys(gaps)) {
		if known[k] != gaps[k] {
			t.Errorf("%s: %s (in gaps.txt: %q)", k, gaps[k], known[k])
		}
	}
	for _, k := range slices.Sorted(maps.Keys(known)) {
		if gaps[k] == "" {
			t.Errorf("%s works now: take it out of gaps.txt", k)
		}
	}
}
