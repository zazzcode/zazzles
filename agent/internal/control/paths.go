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

func (g Genesis) validateFiles(head string, files []string, dependency bool) error {
	changes, err := g.git("diff-tree", "--raw", "-r", "--no-renames", "--no-commit-id", "-z", g.Base, head)
	if err != nil {
		return err
	}
	fields := strings.Split(strings.TrimSuffix(changes, "\x00"), "\x00")
	if len(fields) != 2*len(files) {
		return errors.New("inconsistent Git change records")
	}
	for i := 0; i < len(fields); i += 2 {
		meta, name := strings.Fields(fields[i]), fields[i+1]
		if len(meta) != 5 {
			return errors.New("invalid Git record")
		}
		old, new := strings.TrimPrefix(meta[0], ":"), meta[1]
		for _, mode := range []string{old, new} {
			if mode != "100644" && (dependency || mode != "000000" && mode != "100755") {
				return fmt.Errorf("unsafe file type or mode for %s", name)
			}
		}
		if dependency && path.Base(name) == "package.json" {
			before, e1 := g.git("cat-file", "blob", meta[2])
			after, e2 := g.git("cat-file", "blob", meta[3])
			if e1 != nil || e2 != nil || !dependencyFieldsOnly([]byte(before), []byte(after)) {
				return fmt.Errorf("manifest changes outside dependency fields require migration design: %s", name)
			}
		}
	}
	return nil
}
