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
	"strings"
	"sync"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/judge"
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
	stub := &settingStub{}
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
	copyTree(t, filepath.Join(settingScopeRoot, fixture), filepath.Join(parent, "app"))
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
