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
	sources  map[string]javaSource
	entry    string
	selected bool
}

type javaSource struct {
	digest string
	size   int64
	listed bool
}

// JavaScope records which source paths require a syntax read.
func JavaScope(runners []string, entry string) JavaInventory {
	return JavaInventory{entry: entry, selected: slices.Contains(runners, "java")}
}

// Observe records a whole source read. Other roles can share the same bytes.
func (j *JavaInventory) Observe(file, state string, roles []string, digest *string, size *int64) bool {
	syntax := slices.Contains(roles, "java_syntax")
	if !j.selected || !strings.EqualFold(path.Ext(file), ".java") {
		return !syntax
	}
	selected := j.entry == "" || j.entry == file
	// An applied selector can be redacted. Use the normalized report path
	// for both halves of selection, including zero-method files.
	if state == "excluded" && slices.Contains(roles, "registration") {
		return !selected && !syntax
	}
	// A generic read cannot replace a selected Java file, even when the
	// file has no callables. Directory observations have no digest.
	if !syntax {
		return !selected || state != "read" || digest == nil
	}
	if !selected || state != "read" || digest == nil || *digest == "" || size == nil || *size < 0 {
		return false
	}
	if _, seen := j.sources[file]; seen {
		return false
	}
	if j.sources == nil {
		j.sources = make(map[string]javaSource)
	}
	j.sources[file] = javaSource{digest: *digest, size: *size}
	return true
}

// File matches each syntax read to exactly one full file.
func (j *JavaInventory) File(file, kind, digest string, start, end int) bool {
	pin, seen := j.sources[file]
	if kind != "java_source" {
		return !seen
	}
	if !seen || pin.listed || pin.digest != digest || start != 0 || int64(end) != pin.size {
		return false
	}
	pin.listed = true
	j.sources[file] = pin
	return true
}

// Callable checks that a Java definition belongs to the selected source.
func (j *JavaInventory) Callable(language, file, kind, digest string, start, end int) bool {
	javaKind := kind == "java_method" || kind == "java_returned_lambda"
	pin := j.sources[file]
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
	for _, pin := range j.sources {
		if !pin.listed {
			return false
		}
	}
	return j.selected == (len(j.sources) > 0)
}
