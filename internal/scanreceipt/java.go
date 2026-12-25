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
	sources map[string]javaSource
	ids     map[string]bool
}

type javaSource struct {
	digest string
	size   int64
	listed bool
}

// Observe records a whole source read. Other roles can share the same bytes.
func (j *JavaInventory) Observe(entry, file, state string, roles []string, digest *string, size *int64) bool {
	if !slices.Contains(roles, "java_syntax") {
		return true
	}
	if state != "read" || digest == nil || *digest == "" || size == nil || *size < 0 || !strings.EqualFold(path.Ext(file), ".java") || entry != "" && file != entry {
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
func (j *JavaInventory) Callable(id, language, file, kind, digest string, start, end int) bool {
	javaKind := kind == "java_method" || kind == "java_returned_lambda"
	pin := j.sources[file]
	if language != "java" {
		return !javaKind && !pin.listed
	}
	if !javaKind || !pin.listed || pin.digest != digest || start < 0 || end <= start || int64(end) > pin.size {
		return false
	}
	if j.ids == nil {
		j.ids = make(map[string]bool)
	}
	j.ids[id] = true
	return true
}

// CanDispatch excludes syntax definitions from the set of execution targets.
func (j *JavaInventory) CanDispatch(id string) bool { return !j.ids[id] }

// Matches requires a nonempty inventory exactly when Java was selected.
func (j *JavaInventory) Matches(runners []string) bool {
	for _, pin := range j.sources {
		if !pin.listed {
			return false
		}
	}
	return slices.Contains(runners, "java") == (len(j.sources) > 0)
}
