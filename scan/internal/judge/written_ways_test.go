package judge

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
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
	updateWrittenWays = flag.Bool("update-written-ways", false, "write the two lists beside the programs from the results")
	writtenWaysDir    = flag.String("written-ways", filepath.Join("testdata", "written_ways"), "the folder of the programs")
)

// writtenWay is one small program: one weakness, or harmless code, written in one ordinary way.
type writtenWay struct {
	name, group, kind string
	// source is the value from outside, calls the dangerous call, and after it another line where its
	// record may stand, handedOver the line that hands a middleware over.
	source, handedOver string
	calls              []string
	program            string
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
				w.calls = append(w.calls, value)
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
	requests := map[string][]byte{}
	c.AssessScheduled(context.Background(), r, ScheduleOptions{Limit: 100, SaveTrace: func(id string, trace DecisionTrace) error {
		if records[id] && slices.ContainsFunc(provider.sent, func(sent []byte) bool { return bytes.Equal(sent, trace.Request) }) {
			requests[id] = trace.Request
		}
		return nil
	}})
	report.Enrich(r)
	asked = len(requests) > 0
	if w.group == "harmless" {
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
	// The best request counts: at the dangerous call, with the code that matters, and for a record
	// whose outcome the answer can still change.
	missing = "the record stands at another line"
	for _, u := range r.Uses {
		request, ok := requests[u.ID]
		if !ok {
			continue
		}
		var body any
		if err := json.Unmarshal(request, &body); err != nil {
			return "", false, err
		}
		text := requestText(body)
		_, fixed := resolutionGate(u)
		for _, call := range w.calls {
			switch {
			case !w.at(call, u.Sink.Span, true):
			case fixed:
				missing = "no answer could change the outcome"
			case !strings.Contains(text, w.source) || !strings.Contains(text, w.calls[0]):
				missing = "the request lacks the code"
			case w.handedOver != "" && !w.listed(r, u.EntryID):
				missing = "the line that hands it over is not listed"
			default:
				return "", true, nil
			}
		}
	}
	return missing, true, nil
}

// at reports whether a span stands at the line of a text of the program: a record on that line
// alone, a route or a registered function from that line on.
func (w writtenWay) at(text string, span analysis.Span, alone bool) bool {
	for i, line := range strings.Split(w.program, "\n") {
		if strings.Contains(line, text) && span.StartLine == i+1 && (!alone || span.EndLine == i+1) {
			return true
		}
	}
	return false
}

// listed reports whether the report names the line that hands the middleware over: as the
// line of a registered function, or as the place of the route that the record stands under.
func (w writtenWay) listed(r *analysis.AnalysisReport, entry string) bool {
	for _, e := range r.Entries {
		if e.ID == entry && e.Kind != "function" && w.at(w.handedOver, e.Location.Span, false) {
			return true
		}
	}
	return r.SharedCode != nil && slices.ContainsFunc(r.SharedCode.Registrations, func(reg analysis.Registration) bool {
		return w.at(w.handedOver, reg.Site.Span, false)
	})
}

// writtenLists are the saved results beside the programs, with their first line.
var writtenLists = map[string]string{
	"gaps.txt":           "# What TestWrittenWays (written_ways_test.go) finds missing today. The goal is an empty list.",
	"harmless_asked.txt": "# Harmless programs that the model is asked about today. That is allowed; a longer list costs requests and can bring false positives.",
}

func readWrittenList(file string) map[string]string {
	out := map[string]string{}
	text, _ := os.ReadFile(filepath.Join(*writtenWaysDir, file)) // no file is an empty list
	for line := range strings.Lines(string(text)) {
		if name, what, ok := strings.Cut(strings.TrimSpace(line), ": "); ok && !strings.HasPrefix(line, "#") {
			out[name] = what
		}
	}
	return out
}

// TestWrittenWays scans small programs that have the same weakness in many ordinary ways of
// writing. Each weak one has to give a record at the dangerous call and a request to the model
// that holds this call and the value from outside. For a middleware the report also has to name
// the line that hands it over. No model is asked here, so nothing says how it would answer.
//
// The weakness counts, not the way of writing: a rule has to hold for ways that are not here.
//
// gaps.txt lists what does not work yet, and harmless_asked.txt the harmless programs that lead
// to a request. The test fails when a result differs from its list, also for the better, so that
// each change is seen in the diff.
func TestWrittenWays(t *testing.T) {
	var mu sync.Mutex
	count := map[string][3]int{}
	results := map[string]map[string]string{"gaps.txt": {}, "harmless_asked.txt": {}}
	t.Run("programs", func(t *testing.T) {
		work := make(chan struct{}, runtime.GOMAXPROCS(0))
		var wg sync.WaitGroup
		for language := range writtenLanguages {
			for _, w := range readWrittenWays(t, language) {
				wg.Add(1)
				work <- struct{}{}
				go func() {
					defer func() { <-work; wg.Done() }()
					missing, asked, err := w.result(language)
					mu.Lock()
					defer mu.Unlock()
					if err != nil {
						t.Errorf("%s: %v", w.name, err)
					}
					n := count[language+" "+w.group]
					n[1]++
					if missing == "" {
						n[0]++
					} else {
						results["gaps.txt"][w.name] = missing
					}
					if asked {
						n[2]++
						if w.group == "harmless" {
							results["harmless_asked.txt"][w.name] = "the model is asked"
						}
					}
					count[language+" "+w.group] = n
				}()
			}
		}
		wg.Wait()
	})
	for _, k := range slices.Sorted(maps.Keys(count)) {
		n := count[k]
		if strings.HasSuffix(k, "harmless") {
			t.Logf("%-22s the model is asked about %3d of %3d", k, n[2], n[1])
		} else {
			t.Logf("%-22s %3d of %3d work", k, n[0], n[1])
		}
	}
	for file, got := range results {
		if *updateWrittenWays {
			lines := []string{writtenLists[file]}
			for _, k := range slices.Sorted(maps.Keys(got)) {
				lines = append(lines, k+": "+got[k])
			}
			if err := os.WriteFile(filepath.Join(*writtenWaysDir, file), []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			continue
		}
		saved := readWrittenList(file)
		for _, k := range slices.Sorted(maps.Keys(got)) {
			if saved[k] != got[k] {
				t.Errorf("%s: %s (in %s: %q)", k, got[k], file, saved[k])
			}
		}
		for _, k := range slices.Sorted(maps.Keys(saved)) {
			if got[k] == "" {
				t.Errorf("%s is in %s and no longer true: take it out", k, file)
			}
		}
	}
}
