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

var updateRegistrationsParity = flag.Bool("update-registrations-parity", false, "rewrite the pinned Agent answers on the rule 3 captures (06.9)")

// registrationsParityFile pins, for each saved capture, the answers of the Agent's
// queries with every digest-bound value replaced by its key: written by the build of
// rule 3 (the parent of the rule 4 commit of step 06), read by every later build.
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
			normal := parityNormalize(t, label+" "+name, raw, report, stdout)
			got[label+" "+name] = parityPin{Exit: code, Bytes: len(normal), SHA256: sha256Hex(normal), Stderr: string(parityNormalize(t, label+" "+name, raw, report, []byte(stderr)))}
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
// the finding ID. Any other byte stays as it is.
func parityNormalize(t *testing.T, name string, findings []byte, report map[string]any, answer []byte) []byte {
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
	size := strconv.Itoa(len(findings))
	for _, key := range []string{`"bytes":`, `"findings_bytes":`, `"artifact_bytes":`} {
		out = strings.ReplaceAll(out, key+size+",", key+"<findings bytes>,")
		out = strings.ReplaceAll(out, key+size+"}", key+"<findings bytes>}")
	}
	return parityCanonical([]byte(out))
}

// parityCanonical puts back in one order what the Agent orders by work ID: an array of
// work IDs, and an array of objects with a work ID, are sorted by the replaced ID, which
// names the finding. Any other order stays. An answer that is no JSON stays as it is.
func parityCanonical(answer []byte) []byte {
	d := json.NewDecoder(bytes.NewReader(answer))
	d.UseNumber()
	var v any
	if len(bytes.TrimSpace(answer)) == 0 || d.Decode(&v) != nil {
		return answer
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
