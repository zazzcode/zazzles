package cli_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var (
	updateRegistrationsParity = flag.Bool("update-registrations-parity", false, "rewrite the pinned Agent answers on the rule 3 captures (06.9)")
	dumpRegistrationsParity   = flag.String("registrations-parity-dump", "", "write each normalized answer to this folder, to compare two builds")
)

// registrationsParityFile pins, for each saved capture, the answers of the Agent's
// queries with every digest-bound value replaced by its key: written by the build of
// rule 3 (the parent of the rule 4 commit of step 06), read by every later build. Rule 5
// (step 07) rewrites packet v2 of each capture with a function without a name, which gains
// function_id and its row in functions, and every packet, whose first shared code note says
// that several entries reach the function, not each operation in it. The registration tables
// of packet v2 (07.8) add registrations_omitted to every packet v2; the capture with a
// registered function gains their rows and loses, in v1 too, the note that middleware is
// not listed. Evidence wire version 9 rewrites the four captures with a JavaScript SQL text
// record: their packets list the slices of source, and each such record has another ID.
const registrationsParityFile = "testdata/registrations-parity/pins.json"

// parityPin is one normalized answer: the exit code, the size and digest of the normalized
// stdout and stderr.
type parityPin struct {
	Exit   int    `json:"exit"`
	Bytes  int    `json:"stdout_bytes"`
	SHA256 string `json:"stdout_sha256"`
	Stderr string `json:"stderr"`
}

// TestRegistrationsOutputsUnchanged is 06.9 for the Agent: on every saved capture, the
// intake with and without evidence and packets v1 and v2, by work and by entry, answer
// as they answered on the rule 3 capture of the same scan, apart from the values bound
// to the digest of findings.json. Those are verified on their own (parityNormalize)
// before they are replaced: the findings digest, its size and each work ID recomputed
// from the digest and the finding ID. Work is selected by finding ID, so the selection
// does not follow the order of the digest-bound IDs.
func TestRegistrationsOutputsUnchanged(t *testing.T) {
	t.Parallel()
	got := map[string]parityPin{}
	for label, dir := range noLossCaptures(t) {
		raw, report := savedScanObject(t, dir, "findings.json")
		ask := func(name string, args []string, request map[string]any) {
			code, stdout, stderr := runAgentRequest(t, args, request)
			normal := parityNormalize(t, label+" "+name, dir, raw, report, stdout)
			if *dumpRegistrationsParity != "" {
				file := strings.NewReplacer("/", "_", " ", "_").Replace(label+" "+name) + ".json"
				if err := os.WriteFile(filepath.Join(*dumpRegistrationsParity, file), normal, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got[label+" "+name] = parityPin{Exit: code, Bytes: len(normal), SHA256: sha256Hex(normal), Stderr: string(parityNormalize(t, label+" "+name, dir, raw, report, []byte(stderr)))}
		}
		ask("inspect", []string{"scan-inspect"}, intakeRequest(dir))
		ask("inspect evidence", []string{"scan-inspect", "--evidence"}, intakeRequest(dir))
		byFinding := intakeWorkIDs(t, dir)
		findings := make([]string, 0, len(byFinding))
		for id := range byFinding {
			findings = append(findings, id)
		}
		slices.Sort(findings)
		var work []string
		for _, id := range findings[:min(len(findings), 256)] {
			work = append(work, byFinding[id])
		}
		slices.Sort(work)
		var entries []string
		for _, v := range report["entries"].([]any) {
			entries = append(entries, v.(map[string]any)["id"].(string))
		}
		slices.Sort(entries)
		entries = slices.Compact(entries)
		for _, version := range []string{"v1", "v2"} {
			schema := "zazzles.agent.scan-packet/" + version
			if len(work) > 0 {
				request := packetRequest(intakeRequest(dir), "work_ids", work...)
				request["schema"] = schema
				ask("packet "+version+" work", []string{"scan-packet"}, request)
			}
			request := packetRequest(intakeRequest(dir), "entry_ids", entries[:min(len(entries), 256)]...)
			request["schema"] = schema
			ask("packet "+version+" entries", []string{"scan-packet"}, request)
		}
	}
	raw, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if *updateRegistrationsParity {
		if err := os.MkdirAll(filepath.Dir(registrationsParityFile), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(registrationsParityFile, append(raw, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	saved, err := os.ReadFile(registrationsParityFile)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]parityPin
	if err := json.Unmarshal(saved, &want); err != nil {
		t.Fatal(err)
	}
	for name, pin := range want {
		if got[name] != pin {
			t.Errorf("%s: answered %+v, pinned on the rule 3 capture %+v", name, got[name], pin)
		}
	}
	if len(got) != len(want) {
		t.Errorf("asked %d queries, pinned %d", len(got), len(want))
	}
}

// parityNormalize replaces, in an answer, the values that depend on the bytes of
// findings.json and nothing else, after checking each on its own: the SHA-256 of the
// file, its size in bytes where the answer names it, and the work ID of each finding,
// recomputed as "sc-" and the framed digest of "scan-work/v1", the file's digest and
// the finding ID. Beside a run manifest, which a regenerated capture rewrites with the
// findings digest and the binary that wrote it, the manifest's SHA-256 and the scanner
// binary it names are replaced too, each checked against the manifest. Any other byte
// stays as it is, apart from the order of what the Agent orders by work ID
// (parityCanonical).
func parityNormalize(t *testing.T, name, dir string, findings []byte, report map[string]any, answer []byte) []byte {
	t.Helper()
	digest := fmt.Sprintf("%x", sha256.Sum256(findings))
	out := string(answer)
	var ids []string
	if list, ok := report["findings"].([]any); ok {
		for _, f := range list {
			ids = append(ids, f.(map[string]any)["id"].(string))
		}
	}
	for _, id := range ids {
		out = strings.ReplaceAll(out, "sc-"+parityFramed("scan-work/v1", digest, id), "<work "+id+">")
	}
	if stray := parityWorkID.FindString(out); stray != "" {
		t.Fatalf("%s: the work ID %s is not derived from the findings digest and a finding ID", name, stray)
	}
	out = strings.ReplaceAll(out, digest, "<findings sha256>")
	if manifest, err := os.ReadFile(filepath.Join(dir, "scan-run.json")); err == nil {
		var run struct {
			Producer struct {
				BinarySHA256 *string `json:"binary_sha256"`
			} `json:"producer"`
		}
		if err := json.Unmarshal(manifest, &run); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out = strings.ReplaceAll(out, `"manifest_sha256":"`+fmt.Sprintf("%x", sha256.Sum256(manifest))+`"`, `"manifest_sha256":"<manifest sha256>"`)
		if run.Producer.BinarySHA256 != nil {
			out = strings.ReplaceAll(out, `"scanner_sha256":"`+*run.Producer.BinarySHA256+`"`, `"scanner_sha256":"<scanner binary>"`)
		}
	}
	size := strconv.Itoa(len(findings))
	for _, key := range []string{`"bytes":`, `"findings_bytes":`, `"artifact_bytes":`} {
		out = strings.ReplaceAll(out, key+size+",", key+"<findings bytes>,")
		out = strings.ReplaceAll(out, key+size+"}", key+"<findings bytes>}")
	}
	return parityCanonical([]byte(out))
}

// parityCanonical puts back in one order what the Agent orders by work ID: an array of
// work IDs, and an array of objects with a work ID, are sorted by the replaced ID, which
// names the finding. The tables of a packet v2 hold their rows in the order the items
// first name them, which is the order of the work IDs, so each position that names a
// row is replaced by the row itself and each table is sorted (parityTables). Any other
// order stays. An answer that is no JSON stays as it is.
func parityCanonical(answer []byte) []byte {
	d := json.NewDecoder(bytes.NewReader(answer))
	d.UseNumber()
	var v any
	if len(bytes.TrimSpace(answer)) == 0 || d.Decode(&v) != nil {
		return answer
	}
	if top, ok := v.(map[string]any); ok && top["schema"] == "zazzles.agent.scan-packet/v2" {
		parityTables(top)
	}
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			for _, item := range x {
				walk(item)
			}
		case []any:
			for _, item := range x {
				walk(item)
			}
			key := func(item any) (string, bool) {
				switch y := item.(type) {
				case string:
					return y, strings.HasPrefix(y, "<work ")
				case map[string]any:
					id, ok := y["work_id"].(string)
					return id, ok && strings.HasPrefix(id, "<work ")
				}
				return "", false
			}
			for _, item := range x {
				if _, ok := key(item); !ok {
					return
				}
			}
			slices.SortStableFunc(x, func(a, b any) int {
				ka, _ := key(a)
				kb, _ := key(b)
				return strings.Compare(ka, kb)
			})
		}
	}
	walk(v)
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if enc.Encode(v) != nil {
		return answer
	}
	return out.Bytes()
}

// parityFramed is the framed digest of the Agent, written again here so that the test
// verifies each work ID independently: each field is preceded by its length as eight
// bytes, big endian.
func parityFramed(fields ...string) string {
	h := sha256.New()
	for _, field := range fields {
		var size [8]byte
		binary.BigEndian.PutUint64(size[:], uint64(len(field)))
		h.Write(size[:])
		io.WriteString(h, field)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

var parityWorkID = regexp.MustCompile(`sc-[0-9a-f]{64}`)

// parityPositions names, for each key of a packet v2 that holds a position, the table
// whose row it names (packet_v2.go, packet_tables.go): a location, a member, a site, a
// group or a hold trigger. Replacing a position by its row loses nothing, so a
// difference between two answers stays a difference. The keys of parityPositionLists
// name positions only as a list: alone, the same key is a count. The keys under
// entries_by_source are counts too.
var parityPositionLists = map[string]bool{"members": true, "linked": true, "peers": true, "triggers": true}

var parityPositions = map[string]string{
	"location": "locations", "at": "locations", "definition": "locations", "registration": "locations",
	"caller_definition": "locations", "operation": "locations",
	"members": "members", "linked": "members", "peers": "members", "representative": "members",
	"site": "sites", "roster": "groups", "triggers": "hold_triggers",
}

// parityTables replaces each position of a packet v2 by the row it names, the rows of
// the tables included, and sorts each table and each list of rows by their JSON.
func parityTables(top map[string]any) {
	tables := map[string][]any{}
	for _, name := range parityPositions {
		if rows, ok := top[name].([]any); ok {
			tables[name] = slices.Clone(rows)
		}
	}
	var resolve func(v any, depth int) any
	row := func(table string, n any, depth int) (any, bool) {
		number, ok := n.(json.Number)
		if !ok {
			return nil, false
		}
		i, err := strconv.Atoi(number.String())
		if err != nil || i < 0 || i >= len(tables[table]) {
			return nil, false
		}
		if depth > 4 {
			return "<row>", true
		}
		return resolve(tables[table][i], depth+1), true
	}
	resolve = func(v any, depth int) any {
		switch x := v.(type) {
		case map[string]any:
			out := make(map[string]any, len(x))
			for key, item := range x {
				if key == "entries_by_source" {
					// Counts by source: its keys are no positions.
					out[key] = item
					continue
				}
				table, named := parityPositions[key]
				if named {
					if r, ok := row(table, item, depth); ok && !parityPositionLists[key] {
						out[key] = r
						continue
					}
					if list, ok := item.([]any); ok && len(list) > 0 {
						rows := make([]any, 0, len(list))
						for _, n := range list {
							r, ok := row(table, n, depth)
							if !ok {
								break
							}
							rows = append(rows, r)
						}
						if len(rows) == len(list) {
							parityByJSON(rows)
							out[key] = rows
							continue
						}
					}
				}
				out[key] = resolve(item, depth)
			}
			return out
		case []any:
			out := make([]any, len(x))
			for i, item := range x {
				out[i] = resolve(item, depth)
			}
			return out
		}
		return v
	}
	resolved := map[string]any{}
	for key, item := range top {
		if _, table := tables[key]; table {
			rows := resolve(item, 0).([]any)
			parityByJSON(rows)
			resolved[key] = rows
			continue
		}
		resolved[key] = resolve(item, 0)
	}
	for key, item := range resolved {
		top[key] = item
	}
}

func parityByJSON(rows []any) {
	slices.SortStableFunc(rows, func(a, b any) int {
		ja, _ := json.Marshal(a)
		jb, _ := json.Marshal(b)
		return bytes.Compare(ja, jb)
	})
}
