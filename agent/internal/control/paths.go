package control

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"reflect"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/input"
)

// A dependency trial must not quietly change scripts, exports or runtime policy.
func dependencyFieldsOnly(old, new []byte) bool {
	var protected [2]map[string]any
	for i, raw := range [][]byte{old, new} {
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		if !json.Valid(raw) || input.Unique(json.NewDecoder(bytes.NewReader(raw)), 0) != nil || decoder.Decode(&protected[i]) != nil || protected[i] == nil {
			return false
		}
		for _, key := range []string{"dependencies", "devDependencies", "peerDependencies", "optionalDependencies", "overrides"} {
			delete(protected[i], key)
		}
	}
	return reflect.DeepEqual(protected[0], protected[1])
}

type change struct {
	oldMode, newMode, before, after string
}

// Parse NUL-delimited raw records so names, modes and blobs share one observation.
func parseChanges(raw string) (map[string]change, error) {
	if !strings.HasSuffix(raw, "\x00") {
		return nil, errors.New("incomplete Git records")
	}
	fields := strings.Split(strings.TrimSuffix(raw, "\x00"), "\x00")
	if len(fields)%2 != 0 {
		return nil, errors.New("missing Git path")
	}
	files := make(map[string]change, len(fields)/2)
	for i := 0; i < len(fields); i += 2 {
		meta, name := strings.Fields(fields[i]), fields[i+1]
		_, duplicate := files[name]
		if duplicate || !safe(name) || len(meta) != 5 || !strings.HasPrefix(meta[0], ":") {
			return nil, errors.New("invalid, duplicate or protected Git path")
		}
		files[name] = change{strings.TrimPrefix(meta[0], ":"), meta[1], meta[2], meta[3]}
	}
	return files, nil
}

func (g Genesis) validateFiles(files map[string]change, paths []string, dependency bool) error {
	if len(files) != len(paths) {
		return errors.New("trial differs from reviewed file set")
	}
	for _, name := range paths {
		c, ok := files[name]
		if !ok {
			return fmt.Errorf("missing reviewed path %s", name)
		}
		for _, mode := range []string{c.oldMode, c.newMode} {
			if mode != "100644" && (dependency || mode != "000000" && mode != "100755") {
				return fmt.Errorf("unsafe file type or mode for %s", name)
			}
		}
		if dependency && path.Base(name) == "package.json" {
			before, e1 := g.git("cat-file", "blob", c.before)
			after, e2 := g.git("cat-file", "blob", c.after)
			if e1 != nil || e2 != nil || !dependencyFieldsOnly([]byte(before), []byte(after)) {
				return fmt.Errorf("manifest changes outside dependency fields require migration design: %s", name)
			}
		}
	}
	return nil
}
