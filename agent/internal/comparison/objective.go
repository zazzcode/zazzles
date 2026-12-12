package comparison

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/intake"
)

const objectiveSchema = "zazzles.audit.comparison-objective/v1"
const comparisonSchema = "zazzles.audit.comparison/v1"
const objectiveLimit = 1 << 20

// ObjectivePin is the public Audit identity and exact target set of a bounded objective.
type ObjectivePin struct {
	BeforeID        string   `json:"before_id"`
	ObjectiveID     string   `json:"objective_id"`
	ExpectedTargets []string `json:"expected_targets"`
}

type objective struct {
	Schema   string    `json:"schema"`
	Kind     string    `json:"kind"`
	BeforeID string    `json:"before_id"`
	Projects []project `json:"projects"`
	Scope    string    `json:"scope"`
	Targets  []target  `json:"targets"`
}

type project struct {
	Dir       string   `json:"dir"`
	Ecosystem string   `json:"ecosystem"`
	Members   []string `json:"members"`
}

type target struct {
	Dir       string `json:"dir"`
	Ecosystem string `json:"ecosystem"`
	Unit      string `json:"unit"`
	ID        string `json:"id"`
	Advisory  string `json:"advisory"`
}

func projectKey(dir, ecosystem string) string { return ecosystem + ":" + dir }

func (t target) key() string {
	return t.Unit + "|" + projectKey(t.Dir, t.Ecosystem) + "|" + t.ID + "|" + t.Advisory
}

// PinObjective checks and identifies the complete objective without rendering an Audit report.
func PinObjective(objectiveFile string) (ObjectivePin, error) {
	o, err := readObjective(objectiveFile)
	if err != nil {
		return ObjectivePin{}, err
	}
	return o.pin()
}

func readObjective(file string) (objective, error) {
	var o objective
	data, err := readFile(file, objectiveLimit)
	if err != nil {
		return o, fmt.Errorf("objective: %w", err)
	}
	if err := uniqueJSON(json.NewDecoder(bytes.NewReader(data)), 0); err != nil {
		return o, fmt.Errorf("objective: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&o); err != nil {
		return o, fmt.Errorf("objective: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return o, errors.New("objective has trailing data")
	}
	if o.Schema != objectiveSchema || o.Kind != "bounded" || !validID(o.BeforeID, "s-") ||
		(o.Scope != "all" && o.Scope != "prod") || len(o.Projects) == 0 || len(o.Targets) == 0 {
		return o, errors.New("expected nonempty Audit v1 bounded objective with baseline and scope")
	}
	projects := make(map[string]bool, len(o.Projects))
	for _, p := range o.Projects {
		k := projectKey(p.Dir, p.Ecosystem)
		if !safePath(p.Dir) || !keyComponent(p.Ecosystem) || strings.Contains(p.Dir, "|") || len(p.Members) == 0 || projects[k] {
			return o, fmt.Errorf("invalid or duplicate project %q", k)
		}
		projects[k] = true
		slices.Sort(p.Members)
		for i, member := range p.Members {
			if !safePath(member) || (i > 0 && member == p.Members[i-1]) {
				return o, fmt.Errorf("invalid or duplicate member %q of %s", member, k)
			}
		}
	}
	slices.SortFunc(o.Projects, func(a, b project) int {
		return cmp.Compare(projectKey(a.Dir, a.Ecosystem), projectKey(b.Dir, b.Ecosystem))
	})
	slices.SortFunc(o.Targets, func(a, b target) int { return cmp.Compare(a.key(), b.key()) })
	for i, t := range o.Targets {
		k := t.key()
		if !projects[projectKey(t.Dir, t.Ecosystem)] || (t.Unit != "copy" && t.Unit != "record") ||
			!keyComponent(t.ID) || !keyComponent(t.Advisory) || (i > 0 && k == o.Targets[i-1].key()) {
			return o, fmt.Errorf("invalid or duplicate target %q", k)
		}
	}
	return o, nil
}

func (o objective) pin() (ObjectivePin, error) {
	data, err := canonicalJSON(o)
	if err != nil {
		return ObjectivePin{}, err
	}
	keys := make([]string, len(o.Targets))
	for i, t := range o.Targets {
		keys[i] = t.key()
	}
	return ObjectivePin{o.BeforeID, "o-" + framedHash(comparisonSchema+" objective", data), keys}, nil
}

func safePath(name string) bool {
	return name != "" && !path.IsAbs(name) && name != ".." && !strings.HasPrefix(name, "../") &&
		!strings.ContainsAny(name, "\\\x00") && path.Clean(name) == name
}

func keyComponent(s string) bool {
	return s != "" && !strings.ContainsAny(s, "|\x00")
}

func validID(value, prefix string) bool {
	return strings.HasPrefix(value, prefix) && validDigest(strings.TrimPrefix(value, prefix))
}

func validDigest(value string) bool {
	if len(value) != 64 || strings.ToLower(value) != value {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func canonicalJSON(v any) ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(out.Bytes(), []byte{'\n'}), nil
}

func framedHash(domain string, parts ...[]byte) string {
	h := sha256.New()
	for _, b := range append([][]byte{[]byte(domain)}, parts...) {
		var length [8]byte
		binary.BigEndian.PutUint64(length[:], uint64(len(b)))
		h.Write(length[:])
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func sum(data []byte) string {
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func uniqueJSON(dec *json.Decoder, depth int) error {
	if depth > 128 {
		return errors.New("JSON nesting exceeds limit")
	}
	token, err := dec.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	keys := map[string]bool{}
	for dec.More() {
		if delim == '{' {
			k, err := dec.Token()
			if err != nil {
				return err
			}
			key, ok := k.(string)
			if !ok || keys[key] {
				return fmt.Errorf("duplicate or invalid JSON key %q", key)
			}
			keys[key] = true
		}
		if err := uniqueJSON(dec, depth+1); err != nil {
			return err
		}
	}
	_, err = dec.Token()
	return err
}

func readFile(name string, limit int64) ([]byte, error) {
	info, err := os.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("%s is not a bounded regular file", name)
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !os.SameFile(info, actual) {
		return nil, fmt.Errorf("%s changed identity while opening", name)
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s exceeds the byte limit", name)
	}
	return data, err
}

// Bounded builds the full all-scope objective used by both the CLI and replay.
func Bounded(projects []intake.Project, before string, ids []string) (objective, error) {
	o := objective{Schema: objectiveSchema, Kind: "bounded", BeforeID: before, Scope: "all"}
	if !validID(before, "s-") || len(projects) == 0 || len(ids) == 0 {
		return o, errors.New("missing projects, baseline or targets")
	}
	for _, p := range projects {
		o.Projects = append(o.Projects, project{p.Dir, p.Ecosystem, slices.Sorted(slices.Values(p.Members))})
	}
	slices.SortFunc(o.Projects, func(a, b project) int {
		return cmp.Compare(projectKey(a.Dir, a.Ecosystem), projectKey(b.Dir, b.Ecosystem))
	})
	for _, id := range ids {
		fields := strings.Split(id, "|")
		if len(fields) != 4 || fields[0] != "copy" {
			return o, errors.New("invalid association")
		}
		eco, dir, ok := strings.Cut(fields[1], ":")
		if !ok {
			return o, errors.New("invalid project")
		}
		o.Targets = append(o.Targets, target{dir, eco, fields[0], fields[2], fields[3]})
	}
	slices.SortFunc(o.Targets, compareTargets)
	return o, nil
}
