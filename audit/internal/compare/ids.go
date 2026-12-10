// Package compare binds two audited dependency states and describes the delta between them:
// installed-copy and record lineage, advisory transitions, movement, scope, policy, source and
// coverage. It is pure: callers load and validate the bundles and pass their evidence in.
package compare

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"slices"
)

// Wire identifiers and the algorithm revision of this comparator.
const (
	Schema          = "zazzles.audit.comparison/v1"
	ObjectiveSchema = "zazzles.audit.comparison-objective/v1"
	ContextSchema   = "zazzles.audit.comparison-context/v1"
	SchemaMajor     = "1"
	// Algorithm names the matching and counting rules; any change to claims, identity or
	// counting increments it.
	Algorithm = "audit-compare-1"
)

// Domain tags keep the hash of one kind of identity from colliding with another.
const (
	tagSide       = "zazzles.audit.comparison/v1 side"
	tagObjective  = "zazzles.audit.comparison/v1 objective"
	tagRow        = "zazzles.audit.comparison/v1 row"
	tagComparison = "zazzles.audit.comparison/v1 comparison"
	// WholeScope is the canonical objective of a descriptive comparison.
	WholeScope = "zazzles.audit.comparison/v1 whole-scope"
)

// Hash is SHA-256 over the domain tag and each component, each prefixed with its length as an
// 8-byte big-endian integer, in hex.
func Hash(tag string, parts ...[]byte) string {
	h := sha256.New()
	var n [8]byte
	for _, part := range append([][]byte{[]byte(tag)}, parts...) {
		binary.BigEndian.PutUint64(n[:], uint64(len(part)))
		h.Write(n[:])
		h.Write(part)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Sum is the plain SHA-256 of data in hex.
func Sum(data []byte) string {
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}

// Evidence is one consumed bundle file: its bundle-relative path and SHA-256.
type Evidence struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// Provenance kinds of a side ID.
const (
	// ProvenanceManifest hashes the validated run manifest and every file it records.
	ProvenanceManifest = "manifest"
	// ProvenanceFiles hashes the named files of a bundle without a run manifest: weaker.
	ProvenanceFiles = "files"
)

// SideID identifies one bundle by its manifest digest (empty without one) and the sorted
// path/digest pairs of the evidence the comparison consumed. Host paths never enter it.
func SideID(provenance, manifestSHA256 string, evidence []Evidence) string {
	sorted := slices.Clone(evidence)
	slices.SortFunc(sorted, func(a, b Evidence) int {
		if a.Path != b.Path {
			if a.Path < b.Path {
				return -1
			}
			return 1
		}
		return bytes.Compare([]byte(a.SHA256), []byte(b.SHA256))
	})
	sorted = slices.Compact(sorted)
	parts := [][]byte{[]byte(provenance), []byte(manifestSHA256)}
	for _, e := range sorted {
		parts = append(parts, []byte(e.Path), []byte(e.SHA256))
	}
	return "s-" + Hash(tagSide, parts...)
}

// RowID hashes a row's kind, project key and sorted, side-qualified evidence keys.
func RowID(kind, project string, keys []string) string {
	sorted := slices.Clone(keys)
	slices.Sort(sorted)
	sorted = slices.Compact(sorted)
	parts := [][]byte{[]byte(kind), []byte(project)}
	for _, k := range sorted {
		parts = append(parts, []byte(k))
	}
	return "r-" + Hash(tagRow, parts...)
}

// ComparisonID hashes the schema major, algorithm, both side IDs, the canonical objective
// (WholeScope when descriptive) and the sorted digests of every detail row.
func ComparisonID(beforeID, afterID string, objective []byte, rowDigests []string) string {
	sorted := slices.Clone(rowDigests)
	slices.Sort(sorted)
	parts := [][]byte{[]byte(SchemaMajor), []byte(Algorithm), []byte(beforeID), []byte(afterID), objective}
	for _, d := range sorted {
		parts = append(parts, []byte(d))
	}
	return "x-" + Hash(tagComparison, parts...)
}

// Canonical encodes v as compact Go JSON without HTML escaping and without a trailing newline.
func Canonical(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// sortedUnique returns a sorted copy of values without duplicates and never nil.
func sortedUnique(values []string) []string {
	out := slices.Clone(values)
	slices.Sort(out)
	out = slices.Compact(out)
	if out == nil {
		out = []string{}
	}
	return out
}
