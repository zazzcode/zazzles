// Package scanreceipt checks evidence shared by the two readers of a scan
// manifest without importing either reader's wire format.
package scanreceipt

import (
	"path"
	"slices"
	"strings"
)

// JavaInventory joins the syntax reads to the whole files and definitions in
// one saved run. Scan and Agent decode different wire types, but the required
// evidence is identical. Even an empty class needs its own source pin.
type JavaInventory struct {
	paths    map[string]javaPath
	entry    string
	selected bool
}

// A path either left the inventory (empty digest) or reached the Java reader.
type javaPath struct {
	digest  string
	regular bool
	size    int64
	listed  bool
}

// JavaScope records which source paths require a syntax read.
func JavaScope(runners []string, entry string) JavaInventory {
	return JavaInventory{entry: entry, selected: slices.Contains(runners, "java")}
}

// Observe records one inventory outcome per path. Other acquisition roles
// may share a read or exclude the same path independently.
func (j *JavaInventory) Observe(file, state string, roles []string, reason, digest *string, size *int64) bool {
	if !strings.EqualFold(path.Ext(file), ".java") {
		return !slices.Contains(roles, "java_syntax")
	}
	selected := j.selected && (j.entry == "" || j.entry == file)
	if selected && state == "read" && digest != nil && !slices.Contains(roles, "java_syntax") {
		return false // A generic read cannot replace even a zero-method source.
	}
	for _, role := range roles {
		var outcome javaPath
		switch role {
		case "walk":
			switch {
			case state == "read" && digest == nil:
				// A directory named *.java can have a listing, never a syntax read.
			case state != "excluded" || reason == nil:
				return false
			case *reason == "deploy_list_limit" || *reason == "config_list_limit":
				continue // Auxiliary list limits do not remove a source from the walk.
			default:
				outcome.regular = *reason == "artifact_size_limit"
			}
		case "runner":
			outcome.regular = true
			if state != "excluded" || j.selected {
				return false
			}
		case "registration":
			outcome.regular = true
			if state != "excluded" || !j.selected || selected {
				return false
			}
		case "java_syntax":
			if !selected || state != "read" || digest == nil || *digest == "" || size == nil || *size < 0 {
				return false
			}
			outcome = javaPath{regular: true, digest: *digest, size: *size}
		default:
			continue
		}
		if _, seen := j.paths[file]; seen {
			return false
		}
		if j.paths == nil {
			j.paths = make(map[string]javaPath)
		}
		j.paths[file] = outcome
	}
	return true
}

// Child reconciles the recorded walk with the inventory, even if both
// the read and the pin of a zero-method file were dropped. Legacy receipts
// without a Java runner retain their original directory checks.
func (j *JavaInventory) Child(dir, name, kind string) bool {
	if !j.selected || !strings.EqualFold(path.Ext(name), ".java") {
		return true
	}
	return j.paths[path.Join(dir, name)].regular == (kind == "file")
}

// File matches each syntax read to exactly one full file.
func (j *JavaInventory) File(file, kind, digest string, start, end int) bool {
	pin := j.paths[file]
	if kind != "java_source" {
		return pin.digest == ""
	}
	if pin.digest == "" || pin.listed || pin.digest != digest || start != 0 || int64(end) != pin.size {
		return false
	}
	pin.listed = true
	j.paths[file] = pin
	return true
}

// Callable checks that a Java definition belongs to the selected source.
func (j *JavaInventory) Callable(language, file, kind, digest string, start, end int) bool {
	javaKind := kind == "java_method" || kind == "java_returned_lambda"
	pin := j.paths[file]
	if language != "java" {
		return !javaKind && !pin.listed
	}
	return javaKind && pin.listed && pin.digest == digest && start >= 0 && end > start && int64(end) <= pin.size
}

// CanDispatch is checked in both native catalogs, including reports that
// have no receipt. Java definitions currently provide syntax only.
func CanDispatch(language, kind string) bool {
	return language != "java" && kind != "java_method" && kind != "java_returned_lambda"
}

// Matches requires a nonempty inventory exactly when Java was selected.
func (j *JavaInventory) Matches() bool {
	read := false
	for _, pin := range j.paths {
		if pin.digest == "" {
			continue
		}
		if !pin.listed {
			return false
		}
		read = true
	}
	return j.selected == read
}
