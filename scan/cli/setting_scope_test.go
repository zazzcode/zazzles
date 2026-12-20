package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/judge"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

var updateSettingScope = flag.Bool("update-setting-scope", false, "rewrite testdata/setting-scope pins")

// settingScopeRoot is absolute, because a scan changes the working directory.
var settingScopeRoot, _ = filepath.Abs("testdata/setting-scope")

// settingStub answers every question of a local stub judge with unknown, or
// with the last choice when unknown is not offered, and keeps each request
// body it receives.
type settingStub struct {
	mu     sync.Mutex
	bodies [][]byte
	// answers replaces the choice of the questions it names.
	answers map[string]string
}

func (s *settingStub) client(t *testing.T) func(string, string, string) (*judge.Client, error) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := new(bytes.Buffer)
		_, _ = raw.ReadFrom(r.Body)
		s.mu.Lock()
		s.bodies = append(s.bodies, raw.Bytes())
		s.mu.Unlock()
		var body struct {
			Questions []struct {
				Name    string `json:"name"`
				Choices []struct {
					Value string `json:"value"`
				} `json:"choices"`
			} `json:"questions"`
		}
		_ = json.Unmarshal(raw.Bytes(), &body)
		answers := []map[string]any{}
		for _, q := range body.Questions {
			choice := "unknown"
			if strings.HasPrefix(q.Name, "resolve_") {
				choice = "cite_none"
			}
			if a, ok := s.answers[q.Name]; ok {
				choice = a
			}
			if len(q.Choices) > 0 && !slices.ContainsFunc(q.Choices, func(c struct {
				Value string `json:"value"`
			}) bool {
				return c.Value == choice
			}) {
				choice = q.Choices[len(q.Choices)-1].Value
			}
			answers = append(answers, map[string]any{"name": q.Name, "type": "choice", "choice": choice,
				"probabilities": []map[string]any{{"value": choice, "probability": 0.97}}, "confidence": 0.5})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"model": "fixture-model", "answers": answers})
	}))
	t.Cleanup(server.Close)
	return func(provider, model, key string) (*judge.Client, error) {
		c, err := judge.New(provider, model, "synthetic-key")
		if err == nil {
			c.UseEndpoint(server.URL, server.Client())
		}
		return c, err
	}
}

// scanSettingFixture scans a fixture tree of testdata/setting-scope with the
// configuration family judged by the local stub. It returns the saved
// findings bytes and the request bodies the stub received.
func scanSettingFixture(t *testing.T, fixture string, extra ...string) ([]byte, [][]byte) {
	t.Helper()
	return scanSettingAnswers(t, nil, fixture, extra...)
}

// scanSettingAnswers is scanSettingFixture with a stub that gives the named
// questions the given answers.
func scanSettingAnswers(t *testing.T, answers map[string]string, fixture string, extra ...string) ([]byte, [][]byte) {
	t.Helper()
	stub := &settingStub{answers: answers}
	old := newJudgeClient
	t.Cleanup(func() { newJudgeClient = old })
	raw := scanWithClient(t, fixture, stub.client(t), extra...)
	return raw, stub.bodies
}

// scanWithClient scans a copy of a fixture tree, under the root label app,
// with the given judge client.
func scanWithClient(t *testing.T, fixture string, client func(string, string, string) (*judge.Client, error), extra ...string) []byte {
	t.Helper()
	t.Setenv("SCAN_FINDINGS_DIR", "")
	t.Setenv("JUDGE_SKIP_FAMILY", "")
	t.Setenv("JUDGE_ONLY_FAMILY", "")
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	from := fixture
	if !filepath.IsAbs(from) {
		from = filepath.Join(settingScopeRoot, fixture)
	}
	copyTree(t, from, filepath.Join(parent, "app"))
	t.Chdir(parent)
	newJudgeClient = client
	t.Setenv("OPENAI_API_KEY", "synthetic-key")
	outDir := t.TempDir()
	var out, errOut bytes.Buffer
	args := append([]string{"--analyze", "--judge", "openai", "--judge-model", "gpt-6-luna", "--only-family", "configuration", "--output-dir", outDir}, extra...)
	if code := run(append(args, "app"), &out, &errOut); code != exitOK {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	var found []string
	_ = filepath.WalkDir(outDir, func(path string, d os.DirEntry, err error) error {
		if err == nil && d.Name() == "findings.json" {
			found = append(found, path)
		}
		return nil
	})
	if len(found) != 1 {
		t.Fatalf("findings files: %v", found)
	}
	raw, err := os.ReadFile(found[0])
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// settingParityRecord is what the parity pin keeps of one result record.
type settingParityRecord struct {
	Use           string `json:"use"`
	Entry         string `json:"entry"`
	Invocation    string `json:"invocation"`
	Finding       string `json:"finding"`
	Kind          string `json:"kind"`
	RecordType    string `json:"record_type"`
	Status        string `json:"status"`
	Assessment    string `json:"assessment"`
	GroupedInto   string `json:"grouped_into,omitempty"`
	RequestDigest string `json:"request_digest,omitempty"`
}

type settingParity struct {
	Entries  []string              `json:"entries"`
	Records  []settingParityRecord `json:"records"`
	Requests []string              `json:"requests"`
}

func settingParityOf(t *testing.T, raw []byte, bodies [][]byte) settingParity {
	t.Helper()
	saved, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	var p settingParity
	for _, e := range saved.Entries {
		p.Entries = append(p.Entries, e.ID)
	}
	finding := map[string]analysis.Finding{}
	for _, f := range saved.Findings {
		finding[f.UseID] = f
	}
	for _, u := range saved.Uses {
		f := finding[u.ID]
		p.Records = append(p.Records, settingParityRecord{Use: u.ID, Entry: u.EntryID, Invocation: u.InvocationContextID, Finding: f.ID,
			Kind: u.Kind, RecordType: f.RecordType, Status: f.Status, Assessment: u.Assessment.Status, GroupedInto: f.GroupedInto,
			RequestDigest: u.Assessment.RequestDigest})
	}
	for _, b := range bodies {
		sum := sha256.Sum256(b)
		p.Requests = append(p.Requests, hex.EncodeToString(sum[:]))
	}
	slices.Sort(p.Entries)
	slices.SortFunc(p.Records, func(a, b settingParityRecord) int { return strings.Compare(a.Use, b.Use) })
	slices.Sort(p.Requests)
	return p
}

// settingParityRuns are the scans the parity pin covers: four synthetic
// applications, and the first again with only the entry that carries its
// settings and with only another entry.
var settingParityRuns = []struct {
	name, fixture string
	args          []string
}{
	{"php", "php", nil},
	{"express", "express", nil},
	{"function-carrier", "function-carrier", nil},
	{"form-carrier", "form-carrier", nil},
	{"php-carrier-only", "php", []string{"--route", "/posts"}},
	{"php-other-only", "php", []string{"--route", "/locked/media"}},
}

// TestSettingScopeParity pins, for synthetic applications with settings,
// the entry, use, invocation and finding IDs with their statuses and the
// exact request bodies the stub judge received. The pins were written before
// settings had a scope of their own: a change to how settings are saved or
// shown keeps every byte of them.
func TestSettingScopeParity(t *testing.T) {
	for _, c := range settingParityRuns {
		t.Run(c.name, func(t *testing.T) {
			raw, bodies := scanSettingFixture(t, c.fixture, c.args...)
			got, err := json.MarshalIndent(settingParityOf(t, raw, bodies), "", " ")
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, '\n')
			pin := filepath.Join(settingScopeRoot, "parity-"+c.name+".json")
			if *updateSettingScope {
				if err := os.WriteFile(pin, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(pin)
			if err != nil || !bytes.Equal(want, got) {
				t.Fatalf("%s differs from the scanner's records and requests; IDs, statuses and requests must not change", pin)
			}
		})
	}
}

// settingScopeLine is what the scope pin keeps of one setting.
type settingScopeLine struct {
	Setting     string   `json:"setting"`
	Kind        string   `json:"kind"`
	Application string   `json:"application,omitempty"`
	Qualifier   string   `json:"qualifier,omitempty"`
	Entries     []string `json:"entries,omitempty"`
}

// TestSettingScopeJourney scans each synthetic application with the stub
// judge and pins the reach of every setting, the saved report of the full PHP
// and Express runs (which the Agent's tests read), and the order of the
// report: settings first, in HTML and in text.
func TestSettingScopeJourney(t *testing.T) {
	for _, c := range settingParityRuns {
		t.Run(c.name, func(t *testing.T) {
			raw, _ := scanSettingFixture(t, c.fixture, c.args...)
			saved, err := analysis.ReadSaved(raw)
			if err != nil {
				t.Fatal(err)
			}
			labels := map[string]string{}
			for _, e := range saved.Entries {
				labels[e.ID] = reportpkg.EntryLabel(e)
			}
			roots := map[string]string{}
			for _, a := range saved.Applications {
				roots[a.ID] = a.Root
			}
			var lines []settingScopeLine
			for _, u := range saved.Uses {
				if u.Configuration == nil {
					continue
				}
				s := u.SettingScope
				if s == nil {
					t.Fatalf("setting %s has no scope", u.ID)
				}
				l := settingScopeLine{Setting: u.Configuration.Check + " " + u.Sink.Span.File + ":" + strconv.Itoa(u.Sink.Span.StartLine),
					Kind: s.Kind, Application: roots[s.ApplicationID], Qualifier: s.Qualifier}
				for _, id := range s.EntryIDs {
					l.Entries = append(l.Entries, labels[id])
				}
				lines = append(lines, l)
			}
			slices.SortFunc(lines, func(a, b settingScopeLine) int { return strings.Compare(a.Setting+a.Kind, b.Setting+b.Kind) })
			lines = slices.CompactFunc(lines, func(a, b settingScopeLine) bool {
				return a.Setting == b.Setting && a.Kind == b.Kind && a.Application == b.Application && a.Qualifier == b.Qualifier && slices.Equal(a.Entries, b.Entries)
			})
			got, err := json.MarshalIndent(lines, "", " ")
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, '\n')
			pins := map[string][]byte{filepath.Join(settingScopeRoot, "scope-"+c.name+".json"): got}
			if c.args == nil && (c.name == "php" || c.name == "express") {
				pins[filepath.Join(settingScopeRoot, "capture-"+c.name+".json")] = raw
			}
			for pin, body := range pins {
				if *updateSettingScope {
					if err := os.WriteFile(pin, body, 0o644); err != nil {
						t.Fatal(err)
					}
					continue
				}
				want, err := os.ReadFile(pin)
				if err != nil || !bytes.Equal(want, body) {
					t.Fatalf("%s differs from the scanner's output; run go test ./scan/cli -run 'TestSettingScope' -update-setting-scope", pin)
				}
			}
			var page, text bytes.Buffer
			if err := reportpkg.HTML(&page, saved); err != nil {
				t.Fatal(err)
			}
			reportpkg.Text(&text, saved)
			html, settings, rows := page.String(), strings.Index(page.String(), `id="settings"`), strings.Index(page.String(), `id="source-rows"`)
			if settings < 0 || rows >= 0 && settings > rows {
				t.Fatalf("the settings part is missing or not first")
			}
			if len(lines) == 0 && (!strings.Contains(html, `data-settings="none-selected"`) || !strings.Contains(text.String(), "settings: 0\nNo settings recorded in this selection.\n")) {
				t.Fatal("a selection without settings does not say so in HTML and text")
			}
			if shared := strings.Index(html, `class="shared-code"`); shared >= 0 && shared < settings {
				t.Fatal("shared code comes before settings")
			}
			// The header (counts, sensitive fields, totals, repair problems,
			// start here) comes first, then the settings part.
			first := strings.SplitN(text.String(), "\n", 7)
			for _, line := range first {
				if strings.HasPrefix(line, "settings: ") {
					break
				}
				if !strings.HasPrefix(line, "entries: ") && !strings.HasPrefix(line, "sensitive fields: ") && !strings.HasPrefix(line, "problems to check: ") &&
					!strings.HasPrefix(line, "repair problems: ") && !strings.HasPrefix(line, "start here: ") {
					t.Fatalf("text does not start with settings: %q", first)
				}
			}
		})
	}
}

// TestSettingScopeKeptOnJudgedRun shows that a judged run, whose stub answers
// every question, keeps the producer's scope on each setting.
func TestSettingScopeKeptOnJudgedRun(t *testing.T) {
	raw, bodies := scanSettingFixture(t, "php")
	if len(bodies) == 0 {
		t.Fatal("the stub received no request")
	}
	saved, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, u := range saved.Uses {
		if u.Configuration != nil {
			kinds = append(kinds, u.SettingScope.Kind)
		}
		if u.Configuration != nil && u.Assessment.Status == "not_run" {
			t.Fatalf("setting %s was not judged", u.ID)
		}
	}
	if !slices.Contains(kinds, analysis.SettingApplication) || !slices.Contains(kinds, analysis.SettingGroup) {
		t.Fatalf("kinds %v", kinds)
	}
}

// settingFixtureWith copies a fixture of testdata/setting-scope and writes
// the given files over it, for a scan of a changed application.
func settingFixtureWith(t *testing.T, fixture string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "src")
	copyTree(t, filepath.Join(settingScopeRoot, fixture), dir)
	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// unsaveableFixture is the PHP application with three settings whose reach
// the scanner cannot save.
func unsaveableFixture(t *testing.T) string {
	t.Helper()
	long := "when@" + strings.Repeat("a", 130)
	return settingFixtureWith(t, "php", map[string]string{
		"config/packages/framework.yaml": "framework:\n  csrf_protection: false\n" + long + ":\n  framework:\n    session:\n      cookie_secure: false\n" +
			"\"when@a\\tb\":\n  framework:\n    session:\n      cookie_httponly: false\n",
		"docker/extra.conf": "<Directory /var/www/shared>\n    Options Indexes\n</Directory>\n",
	})
}

// TestSettingScopeUnsaveable scans settings whose reach the scanner cannot
// save: an environment block whose key is 130 letters long, one whose key
// holds a control character, and a web server directory that matches no
// project directory. Each setting is saved with kind unknown and a gap, and
// the scanner reads its own report back. The report with the unresolved
// directory is pinned for the Agent's reader.
func TestSettingScopeUnsaveable(t *testing.T) {
	raw, _ := scanSettingFixture(t, unsaveableFixture(t))
	saved, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatalf("the scanner cannot read its own report: %v", err)
	}
	unknown := map[string]bool{}
	for _, u := range saved.Uses {
		if u.Configuration != nil && u.SettingScope.Kind == analysis.SettingUnknown {
			unknown[u.Configuration.Check+" "+u.Sink.Span.File] = true
			if u.SettingScope.Qualifier != "" || u.SettingScope.ApplicationID != "" {
				t.Fatalf("unknown scope keeps %+v", u.SettingScope)
			}
		}
	}
	for _, want := range []string{"session_cookie_insecure_transport config/packages/framework.yaml", "session_cookie_script_readable config/packages/framework.yaml", "directory_listing docker/extra.conf"} {
		if !unknown[want] {
			t.Fatalf("%s is not unknown: %v", want, unknown)
		}
	}
	gaps := 0
	for _, g := range saved.Gaps {
		if g.Kind == "setting_scope_unrecorded" {
			gaps++
			if strings.Contains(g.Detail, "aaaa") || strings.Contains(g.Detail, "\t") {
				t.Fatalf("the gap repeats source text: %q", g.Detail)
			}
		}
	}
	if gaps != 2 {
		t.Fatalf("setting_scope_unrecorded gaps: %d, want 2", gaps)
	}
	var page bytes.Buffer
	if err := reportpkg.HTML(&page, saved); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(page.String(), "Scope not recorded: the reach is missing, contradictory or unresolved.") || !strings.Contains(page.String(), " · Scope not recorded ") || strings.Contains(page.String(), " · Scope not recorded 0.") {
		t.Fatal("unknown settings are not shown under Scope not recorded")
	}
	pin := filepath.Join(settingScopeRoot, "capture-php-unknown.json")
	if *updateSettingScope {
		if err := os.WriteFile(pin, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if want, err := os.ReadFile(pin); err != nil || !bytes.Equal(want, raw) {
		t.Fatalf("%s differs from the scanner's output; run go test ./scan/cli -run TestSettingScope -update-setting-scope", pin)
	}
}

// TestSettingsCompatibility selects entries of an application whose
// deployment and project settings ride one entry, A (POST /posts), and apply
// to the others. A alone keeps every setting record of the full run; B alone
// (/locked/media) has none, because a selection drops the carrier's records
// and never moves them to a remaining entry. Each selected run's records and
// requests are the full run's for those entries. The two selected reports
// are pinned for the Agent's intake.
func TestSettingsCompatibility(t *testing.T) {
	parentRaw, parentBodies := scanSettingFixture(t, "php")
	parent := settingParityOf(t, parentRaw, parentBodies)
	byUse := map[string]settingParityRecord{}
	settings := 0
	for _, r := range parent.Records {
		byUse[r.Use] = r
		if r.Kind == analysis.ConfigurationKind {
			settings++
		}
	}
	requests := map[string]bool{}
	for _, d := range parent.Requests {
		requests[d] = true
	}
	for _, c := range []struct {
		name, route string
		settings    int
	}{{"php-carrier-only", "/posts", settings}, {"php-other-only", "/locked/media", 0}} {
		t.Run(c.name, func(t *testing.T) {
			raw, bodies := scanSettingFixture(t, "php", "--route", c.route)
			got := settingParityOf(t, raw, bodies)
			n := 0
			for _, r := range got.Records {
				if want, ok := byUse[r.Use]; !ok || want != r {
					t.Fatalf("record %s differs from the full run: %+v, want %+v", r.Use, r, want)
				}
				if r.Kind == analysis.ConfigurationKind {
					n++
				}
			}
			if n != c.settings {
				t.Fatalf("setting records: %d, want %d", n, c.settings)
			}
			for _, d := range got.Requests {
				if !requests[d] {
					t.Fatalf("request %s is not one of the full run's", d)
				}
			}
			if _, err := analysis.ReadSaved(raw); err != nil {
				t.Fatal(err)
			}
			pin := filepath.Join(settingScopeRoot, "capture-"+c.name+".json")
			if *updateSettingScope {
				if err := os.WriteFile(pin, raw, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			if want, err := os.ReadFile(pin); err != nil || !bytes.Equal(want, raw) {
				t.Fatalf("%s differs from the scanner's output; run go test ./scan/cli -run TestSettings -update-setting-scope", pin)
			}
		})
	}
}

// settingRepairCapture is the saved report of TestSettingScopeRepair.
const settingRepairCapture = "capture-php-repair.json"

// TestSettingScopeRepair scans the application of TestSettingScopeUnsaveable
// with a stub that answers every setting as in effect, weakening and not
// mitigated. The policy then confirms each setting that no rule holds back,
// so the report has settings to repair of recorded reach (an application
// with its members) and of unrecorded reach. It is pinned for the page pin
// and the Agent's readers: no other capture holds a setting to repair.
func TestSettingScopeRepair(t *testing.T) {
	raw, _ := scanSettingAnswers(t, map[string]string{"setting_effect": "in_effect", "weakness": "weakens", "mitigation": "none"}, unsaveableFixture(t))
	saved, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatalf("the scanner cannot read its own report: %v", err)
	}
	recorded, unrecorded := 0, 0
	status := map[string]string{}
	for _, f := range saved.Findings {
		status[f.UseID] = f.Status
	}
	members := map[string]int{}
	for _, a := range saved.Applications {
		members[a.ID] = len(a.EntryIDs)
	}
	for _, u := range saved.Uses {
		if u.Configuration == nil || status[u.ID] != "confirmed_vulnerability" {
			continue
		}
		if s := u.SettingScope; s.Kind == analysis.SettingApplication && members[s.ApplicationID] > 1 {
			recorded++
		} else if s.Kind == analysis.SettingUnknown {
			unrecorded++
		}
	}
	if recorded == 0 || unrecorded == 0 {
		t.Fatalf("confirmed settings: %d of an application with members, %d of unrecorded reach", recorded, unrecorded)
	}
	pin := filepath.Join(settingScopeRoot, settingRepairCapture)
	if *updateSettingScope {
		if err := os.WriteFile(pin, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if want, err := os.ReadFile(pin); err != nil || !bytes.Equal(want, raw) {
		t.Fatalf("%s differs from the scanner's output; run go test ./scan/cli -run TestSettingScope -update-setting-scope", pin)
	}
}
