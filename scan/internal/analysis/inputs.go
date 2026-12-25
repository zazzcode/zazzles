package analysis

import (
	"cmp"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/scan/internal/lang"
)

type InputDirectoryEntry struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type InputObservation struct {
	Path     string                `json:"path"`
	Roles    []string              `json:"roles"`
	State    string                `json:"state"`
	Bytes    *int64                `json:"bytes"`
	SHA256   *string               `json:"sha256"`
	Reason   *string               `json:"reason"`
	Children []InputDirectoryEntry `json:"children"`
}

type InputSet struct {
	Inputs       []InputObservation
	SHA256       string
	Limits       []string
	RootChildren []InputDirectoryEntry
	Runners      []string
	Exclusions   []InputExclusion
}

// GitBlobID is computed from bytes already consumed by acquisition. It stays
// private to the run and is never written into its report.
type GitBlobID struct {
	SHA1, SHA256 string
	Mode         string
}

type inputKey struct {
	path, state, digest, reason, children string
}

type inputEvent struct {
	record InputObservation
	roles  map[string]bool
}

type InputRecorder struct {
	root, canonicalRoot string
	mutex               sync.Mutex
	events              map[inputKey]*inputEvent
	limits              map[string]bool
	material            map[string]InputObservation
	typeProbes          map[string]InputObservation
	gitBlobs            map[string]map[GitBlobID]bool
	walkPaths           map[string]string
	rootChildren        []InputDirectoryEntry
	runners             []string
}

func NewInputRecorder(root string) *InputRecorder {
	abs, err := filepath.Abs(root)
	r := &InputRecorder{
		root: abs, events: map[inputKey]*inputEvent{}, limits: map[string]bool{},
		material: map[string]InputObservation{}, typeProbes: map[string]InputObservation{},
		gitBlobs: map[string]map[GitBlobID]bool{}, walkPaths: map[string]string{},
	}
	if err != nil {
		r.Limit("input_path_redacted")
	} else {
		r.canonicalRoot, err = filepath.EvalSymlinks(abs)
		if err != nil || r.canonicalRoot != abs {
			r.Limit("input_path_alias_unverified")
		}
	}
	return r
}

// SafeInputPath checks wire paths, without normalizing away aliases.
func SafeInputPath(path string) bool {
	if path == "" || !utf8.ValidString(path) || strings.ContainsAny(path, "\\:\x00") {
		return false
	}
	for part := range strings.SplitSeq(path, "/") {
		if part == "" || part == "." || part == ".." || strings.IndexFunc(part, func(c rune) bool { return c < ' ' || c == 127 }) >= 0 {
			return false
		}
	}
	return true
}

func (r *InputRecorder) relative(path string) (string, bool) {
	if filepath.IsAbs(path) {
		abs, err := filepath.Abs(path)
		if err != nil {
			return "", false
		}
		rel, err := filepath.Rel(r.root, abs)
		if err != nil {
			return "", false
		}
		path = filepath.ToSlash(rel)
	}
	if path == "." {
		return path, true
	}
	return path, SafeInputPath(path)
}

func (r *InputRecorder) Limit(code string) {
	if r == nil {
		return
	}
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.limits[code] = true
}

func (r *InputRecorder) Observe(path, role string, data []byte) {
	if r == nil {
		return
	}
	r.observeBytes(path, role, "read", "", "", data)
}

// ObserveRead retains the actual bytes even if a same-size replacement or
// restored modification time makes the named input unstable.
func (r *InputRecorder) ObserveRead(path, role string, data []byte, before, after os.FileInfo) {
	if r == nil {
		return
	}
	if !SameInputFile(before, after) || before.Size() != int64(len(data)) {
		r.observeBytes(path, role, "changed", "input_changed_during_read", "", data)
		return
	}
	mode := "100644"
	if before.Mode().Perm()&0100 != 0 {
		mode = "100755"
	}
	r.observeBytes(path, role, "read", "", mode, data)
}

// ReadFile observes the original pathname read and returns its original bytes
// and error. The additional metadata checks run only for opted-in scans.
func (r *InputRecorder) ReadFile(path, role string) ([]byte, error) {
	return r.readFile(path, role, os.ReadFile)
}

// ReadFileLimit reads at most limit+1 bytes. A file that grows past the size
// observed before the read is recorded as changed.
func (r *InputRecorder) ReadFileLimit(path, role string, limit int64) ([]byte, error) {
	return r.readFile(path, role, func(name string) ([]byte, error) {
		file, err := os.Open(name)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		return io.ReadAll(io.LimitReader(file, limit+1))
	})
}

func (r *InputRecorder) readFile(path, role string, read func(string) ([]byte, error)) ([]byte, error) {
	if r == nil {
		return read(path)
	}
	abs, absErr := filepath.Abs(path)
	if absErr != nil {
		r.Limit("input_path_redacted")
		return read(path)
	}
	info, _ := os.Lstat(abs)
	relative, underRoot := r.relative(abs)
	canonical := underRoot && r.resolvesInput(abs, relative)
	data, err := read(path)
	if err != nil {
		state := "unreadable"
		if errors.Is(err, os.ErrNotExist) {
			state = "missing"
		}
		r.ObserveFailure(abs, role, state, "input_"+state)
		return data, err
	}
	after, _ := os.Lstat(abs)
	if !canonical || !r.resolvesInput(abs, relative) || info != nil && !info.Mode().IsRegular() {
		r.Limit("input_path_alias_unverified")
		r.observeBytes(abs, role, "changed", "input_path_alias_unverified", "", data)
	} else {
		r.ObserveRead(abs, role, data, info, after)
	}
	return data, nil
}

// SameInputFile compares passive metadata before and after an existing read.
func SameInputFile(a, b os.FileInfo) bool {
	return a != nil && b != nil && os.SameFile(a, b) && a.Size() == b.Size() && a.Mode() == b.Mode() &&
		a.ModTime().Equal(b.ModTime()) && sameInputChangeTime(a, b)
}

type inputContextKey struct{}

// WithInputRecorder carries optional run-local evidence through existing judge
// context propagation without changing the request payload or scheduler.
func WithInputRecorder(ctx context.Context, r *InputRecorder) context.Context {
	if r == nil {
		return ctx
	}
	return context.WithValue(ctx, inputContextKey{}, r)
}

func InputRecorderFromContext(ctx context.Context) *InputRecorder {
	r, _ := ctx.Value(inputContextKey{}).(*InputRecorder)
	return r
}

// ObserveDirectoryAlias checks existing directory reads against the same
// lexical-to-canonical root mapping, without listing or opening their contents.
func (r *InputRecorder) ObserveDirectoryAlias(path string) {
	if r == nil {
		return
	}
	rel, ok := r.relative(path)
	if !ok || !r.resolvesInput(filepath.Join(r.root, filepath.FromSlash(rel)), rel) {
		r.Limit("input_path_alias_unverified")
	}
}

func (r *InputRecorder) resolvesInput(path, rel string) bool {
	real, err := filepath.EvalSymlinks(path)
	return err == nil && r.canonicalRoot != "" &&
		real == filepath.Join(r.canonicalRoot, filepath.FromSlash(rel))
}

func sameInputChangeTime(a, b os.FileInfo) bool {
	left, right := reflect.ValueOf(a.Sys()), reflect.ValueOf(b.Sys())
	if left.Kind() != reflect.Pointer || right.Kind() != reflect.Pointer || left.IsNil() || right.IsNil() ||
		left.Elem().Kind() != reflect.Struct || right.Elem().Kind() != reflect.Struct {
		return false
	}
	for _, name := range []string{"Ctim", "Ctimespec"} {
		x, y := left.Elem().FieldByName(name), right.Elem().FieldByName(name)
		if x.IsValid() && y.IsValid() && x.CanInterface() && y.CanInterface() {
			return reflect.DeepEqual(x.Interface(), y.Interface())
		}
	}
	return false
}

func (r *InputRecorder) observeBytes(path, role, state, reason, mode string, data []byte) {
	rel, ok := r.relative(path)
	if !ok || rel == "." {
		r.Limit("input_path_redacted")
		return
	}
	length := int64(len(data))
	sha := fmt.Sprintf("%x", sha256.Sum256(data))
	event := InputObservation{Path: rel, State: state, Bytes: &length, SHA256: &sha}
	if reason != "" {
		event.Reason = &reason
	}
	var blob GitBlobID
	if state == "read" {
		prefix := []byte("blob " + strconv.Itoa(len(data)) + "\x00")
		s1, s256 := sha1.New(), sha256.New()
		for _, writer := range []hash.Hash{s1, s256} {
			writer.Write(prefix)
			writer.Write(data)
		}
		blob = GitBlobID{SHA1: fmt.Sprintf("%x", s1.Sum(nil)), SHA256: fmt.Sprintf("%x", s256.Sum(nil)), Mode: mode}
	}
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.addEvent(event, role)
	if state == "read" {
		if r.gitBlobs[rel] == nil {
			r.gitBlobs[rel] = map[GitBlobID]bool{}
		}
		r.gitBlobs[rel][blob] = true
	}
}

func (r *InputRecorder) ObserveError(path, role string, err error) {
	if r == nil || err == nil {
		return
	}
	state := "unreadable"
	if errors.Is(err, os.ErrNotExist) {
		state = "missing"
	}
	r.ObserveFailure(path, role, state, "input_"+state)
}

func InputDirEntry(entry fs.DirEntry) InputDirectoryEntry {
	kind := "other"
	switch {
	case entry.Type().IsRegular():
		kind = "file"
	case entry.IsDir():
		kind = "directory"
	case entry.Type()&fs.ModeSymlink != 0:
		kind = "symlink"
	}
	return InputDirectoryEntry{Name: entry.Name(), Type: kind}
}

func (r *InputRecorder) ObserveFailure(path, role, state, reason string) {
	if r == nil {
		return
	}
	rel, ok := r.relative(path)
	if !ok || rel == "." {
		r.Limit("input_path_redacted")
		return
	}
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.addEvent(InputObservation{Path: rel, State: state, Reason: &reason}, role)
}

func (r *InputRecorder) ObserveDirectory(path, role string, entries []InputDirectoryEntry) {
	if r == nil {
		return
	}
	rel, ok := r.relative(path)
	if !ok {
		r.Limit("input_path_redacted")
		return
	}
	copied := make([]InputDirectoryEntry, 0, len(entries))
	for _, e := range entries {
		if !SafeInputPath(e.Name) || strings.Contains(e.Name, "/") {
			r.Limit("input_path_redacted")
			continue
		}
		copied = append(copied, e)
	}
	slices.SortFunc(copied, func(a, b InputDirectoryEntry) int {
		if c := cmp.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return cmp.Compare(a.Type, b.Type)
	})
	copied = slices.Compact(copied)
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if rel == "." {
		if r.rootChildren != nil && !slices.Equal(r.rootChildren, copied) {
			r.limits["input_changed"] = true
			return
		}
		r.rootChildren = copied
		return
	}
	r.addEvent(InputObservation{Path: rel, State: "read", Children: copied}, role)
}

func (r *InputRecorder) addEvent(observation InputObservation, role string) {
	key := inputKey{path: observation.Path, state: observation.State}
	if observation.SHA256 != nil {
		key.digest = *observation.SHA256
	}
	if observation.Reason != nil {
		key.reason = *observation.Reason
	}
	if observation.Children != nil {
		data, _ := json.Marshal(observation.Children)
		key.children = string(data)
	}
	if key.state != "excluded" {
		material, hasMaterial := r.material[key.path]
		probe, hasProbe := r.typeProbes[key.path]
		if hasMaterial && InputObservationsConflict(material, observation) ||
			hasProbe && InputObservationsConflict(probe, observation) {
			r.limits["input_changed"] = true
		}
		// Completeness gaps and type-only probes must not erase each other.
		if IsInputTypeProbe(observation) {
			r.typeProbes[key.path] = observation
		} else {
			r.material[key.path] = observation
		}
	}
	switch key.state {
	case "excluded":
		if limit := InputPathCutLimit(key.path, key.reason); limit != "" {
			r.limits[limit] = true
		}
	case "unreadable", "partial", "changed":
		r.limits["input_"+key.state] = true
	}
	if key.reason != "" && (key.state == "partial" || key.state == "changed") {
		r.limits[key.reason] = true
	}
	if r.events[key] == nil {
		r.events[key] = &inputEvent{record: observation, roles: map[string]bool{}}
	}
	r.events[key].roles[role] = true
}

// IsInputTypeProbe identifies an existing metadata-only path test.
func IsInputTypeProbe(o InputObservation) bool {
	reason := inputString(o.Reason)
	return o.State == "partial" && (reason == "path_type_directory" || reason == "path_type_nondirectory")
}

// InputObservationsConflict reports contradictory observations of one path.
// Type-only probes bind no bytes and can coexist with compatible full reads.
func InputObservationsConflict(a, b InputObservation) bool {
	if a.State == "excluded" || b.State == "excluded" {
		return false
	}
	if a.State == "changed" || b.State == "changed" {
		return true
	}
	if IsInputTypeProbe(b) {
		a, b = b, a
	}
	if IsInputTypeProbe(a) {
		directory := inputString(a.Reason) == "path_type_directory"
		if IsInputTypeProbe(b) {
			return directory != (inputString(b.Reason) == "path_type_directory")
		}
		switch b.State {
		case "read":
			return directory != (b.Children != nil)
		case "missing":
			return true
		default:
			return false
		}
	}
	return a.State != b.State || inputString(a.SHA256) != inputString(b.SHA256) ||
		(a.Bytes == nil) != (b.Bytes == nil) || a.Bytes != nil && b.Bytes != nil && *a.Bytes != *b.Bytes ||
		(a.Children == nil) != (b.Children == nil) || !slices.Equal(a.Children, b.Children)
}

// CompareInputExclusions returns the canonical order for recorded scope cuts.
func CompareInputExclusions(a, b InputExclusion) int {
	for _, order := range []int{cmp.Compare(a.Stage, b.Stage), cmp.Compare(inputString(a.Path), inputString(b.Path)),
		cmp.Compare(inputString(a.EntryID), inputString(b.EntryID)), cmp.Compare(a.Reason, b.Reason)} {
		if order != 0 {
			return order
		}
	}
	return 0
}

// RunInputPathExclusions projects path cuts from the same observations the
// manifest retains. A stage-specific cut takes precedence over a generic cut.
func RunInputPathExclusions(inputs []InputObservation) []InputExclusion {
	exclusions := []InputExclusion{}
	for _, observation := range inputs {
		if observation.State != "excluded" || observation.Reason == nil {
			continue
		}
		before := len(exclusions)
		for _, role := range observation.Roles {
			switch role {
			case "walk", "runner", "registration", "source_store_probe":
				exclusions = append(exclusions, InputExclusion{Stage: role, Path: &observation.Path, Reason: *observation.Reason})
			}
		}
		if len(exclusions) == before {
			exclusions = append(exclusions, InputExclusion{Stage: "acquisition", Path: &observation.Path, Reason: *observation.Reason})
		}
	}
	return exclusions
}

// CompleteRegistrationInputReads checks that a registration selection and its
// acquisition cuts still have full file observations. Callers verify tree
// membership and Git identity separately.
func CompleteRegistrationInputReads(entry string, inputs []InputObservation) bool {
	if !SafeInputPath(entry) {
		return false
	}
	required := map[string]bool{entry: true}
	for _, o := range inputs {
		if o.State != "excluded" {
			continue
		}
		reason := inputString(o.Reason)
		if o.Path == ".git" && reason == "skipped_directory" {
			continue
		}
		if len(o.Roles) != 1 || (o.Roles[0] != "registration" || reason != "entry_not_selected") &&
			(o.Roles[0] != "runner" || reason != "runner_not_selected") {
			return false
		}
		required[o.Path] = true
	}
	for _, o := range inputs {
		if o.State == "read" && o.SHA256 != nil && o.Bytes != nil {
			delete(required, o.Path)
		}
	}
	return len(required) == 0
}

// InputRunner maps a recognized source language to its analysis runner.
func InputRunner(language lang.Language) string {
	switch language {
	case lang.JavaScript, lang.TypeScript:
		return "javascript"
	case lang.Python, lang.PHP, lang.Java:
		return string(language)
	default:
		return ""
	}
}

// InputPathCutLimit reports when a known path cut makes acquisition incomplete.
func InputPathCutLimit(path, reason string) string {
	switch reason {
	case "skipped_directory":
		if path != ".git" {
			return "directory_inventory_unrecorded"
		}
	case "config_list_limit":
		return "walk_config_truncated"
	case "deploy_list_limit":
		return "walk_deploy_truncated"
	case "store_package_already_found":
		return "source_probe_truncated"
	case "artifact_size_limit", "tsconfig_depth_limit", "file_type_or_size", "bounded_text_read":
		return reason
	}
	return ""
}

// RecordPathExclusion preserves a known path cut without removing any read
// observations for that path from another acquisition stage.
func (r *InputRecorder) RecordPathExclusion(path, stage, reason string) {
	if r == nil {
		return
	}
	if !SafeInputPath(path) {
		r.Limit("input_path_redacted")
		return
	}
	r.mutex.Lock()
	defer r.mutex.Unlock()
	key := inputKey{path: path, state: "excluded", reason: reason}
	if prior := r.events[key]; prior != nil && prior.roles[stage] {
		return
	}
	r.addEvent(InputObservation{Path: path, State: "excluded", Reason: &reason}, stage)
}

func (r *InputRecorder) RecordWalkPath(path, kind string) {
	if r == nil {
		return
	}
	rel, ok := r.relative(path)
	if !ok || rel == "." {
		r.Limit("input_path_redacted")
		return
	}
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if prior, ok := r.walkPaths[rel]; ok && prior != kind {
		r.limits["input_changed"] = true
	}
	r.walkPaths[rel] = kind
}

func (r *InputRecorder) RecordRunners(names []string) {
	if r == nil {
		return
	}
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.runners = append(r.runners, names...)
}

func (r *InputRecorder) GitBlobIDs() map[string][]GitBlobID {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	out := make(map[string][]GitBlobID, len(r.gitBlobs))
	for path, ids := range r.gitBlobs {
		for id := range ids {
			out[path] = append(out[path], id)
		}
	}
	return out
}

func (r *InputRecorder) WalkPaths() map[string]string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	out := make(map[string]string, len(r.walkPaths))
	for p, t := range r.walkPaths {
		out[p] = t
	}
	return out
}

func (r *InputRecorder) Snapshot() InputSet {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	out := InputSet{Inputs: make([]InputObservation, 0, len(r.events)), Limits: make([]string, 0, len(r.limits)),
		Runners: append([]string{}, r.runners...), RootChildren: slices.Clone(r.rootChildren)}
	for _, e := range r.events {
		record := e.record
		record.Children = slices.Clone(record.Children)
		record.Bytes = cloneReceiptPointer(record.Bytes)
		record.SHA256 = cloneReceiptPointer(record.SHA256)
		record.Reason = cloneReceiptPointer(record.Reason)
		for role := range e.roles {
			record.Roles = append(record.Roles, role)
		}
		slices.Sort(record.Roles)
		out.Inputs = append(out.Inputs, record)
	}
	for code := range r.limits {
		out.Limits = append(out.Limits, code)
	}
	slices.Sort(out.Limits)
	slices.Sort(out.Runners)
	slices.SortFunc(out.Inputs, CompareInputObservations)
	out.Exclusions = RunInputPathExclusions(out.Inputs)
	slices.SortFunc(out.Exclusions, CompareInputExclusions)
	out.SHA256 = InputDigest(out.Inputs)
	return out
}

func cloneReceiptPointer[T any](value *T) *T {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func CompareInputObservations(a, b InputObservation) int {
	for _, result := range []int{cmp.Compare(a.Path, b.Path), cmp.Compare(a.State, b.State),
		cmp.Compare(inputString(a.SHA256), inputString(b.SHA256)), slices.Compare(a.Roles, b.Roles),
		cmp.Compare(inputString(a.Reason), inputString(b.Reason))} {
		if result != 0 {
			return result
		}
	}
	return slices.CompareFunc(a.Children, b.Children, func(x, y InputDirectoryEntry) int {
		if c := cmp.Compare(x.Name, y.Name); c != 0 {
			return c
		}
		return cmp.Compare(x.Type, y.Type)
	})
}

func inputString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func InputDigest(inputs []InputObservation) string {
	type tuple struct{ path, sha string }
	list := make([]tuple, 0, len(inputs))
	for _, i := range inputs {
		if i.State == "read" && i.SHA256 != nil {
			list = append(list, tuple{i.Path, *i.SHA256})
		}
	}
	slices.SortFunc(list, func(a, b tuple) int {
		if c := cmp.Compare(a.path, b.path); c != 0 {
			return c
		}
		return cmp.Compare(a.sha, b.sha)
	})
	h := sha256.New()
	field := func(s string) {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(s)))
		h.Write(n[:])
		h.Write([]byte(s))
	}
	field("scan-inputs/v1")
	for _, t := range slices.Compact(list) {
		field(t.path)
		field(t.sha)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
