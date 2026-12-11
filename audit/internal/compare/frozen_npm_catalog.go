package compare

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

// FrozenNPMCatalog is the explicitly complete source response pinned by the operator.
// Only the validated decoder can populate its matching tables.
type FrozenNPMCatalog struct {
	Authority  string
	CapturedAt string
	packages   map[string]frozenPackage
}

type frozenPackage struct {
	Coverage   string           `json:"coverage"`
	Versions   []string         `json:"versions,omitempty"`
	Advisories []frozenAdvisory `json:"advisories"`
}

type frozenAdvisory struct {
	Source   int    `json:"source"`
	Name     string `json:"name"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Severity string `json:"severity"`
	Range    string `json:"range"`
}

const frozenCatalogMaxBytes = 16 << 20

// FrozenNPMProfile marks an observed local Audit match in comparison captures.
const FrozenNPMProfile = "local_npm_snapshot_v1"

// ParseFrozenNPMCatalog validates the entire catalog, including packages absent from the start lock.
func ParseFrozenNPMCatalog(data []byte) (*FrozenNPMCatalog, error) {
	var src struct {
		SchemaVersion int                      `json:"schema_version"`
		Authority     string                   `json:"authority"`
		CapturedAt    string                   `json:"captured_at"`
		Predicate     string                   `json:"predicate"`
		Packages      map[string]frozenPackage `json:"packages"`
	}
	if len(data) > frozenCatalogMaxBytes || !json.Valid(data) {
		return nil, errors.New("invalid frozen npm catalog size or JSON")
	}
	if err := RejectDuplicateKeys(data); err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&src); err != nil {
		return nil, fmt.Errorf("invalid frozen npm catalog: %w", err)
	}
	// encoding/json folds field names. Comparing the decoded JSON shape to the typed
	// shape also rejects alternate case, explicit nulls and ambiguous field aliases.
	encoded, err := json.Marshal(src)
	if err != nil || !sameFrozenJSON(data, encoded) {
		return nil, errors.New("invalid frozen catalog field shape")
	}
	if src.SchemaVersion != 1 || src.Authority != "https://registry.npmjs.org" || src.Predicate != "npm-semver-v1" || src.Packages == nil {
		return nil, errors.New("unsupported frozen npm source, schema or predicate")
	}
	if _, err := time.Parse(time.RFC3339, src.CapturedAt); err != nil || !strings.HasSuffix(src.CapturedAt, "Z") {
		return nil, errors.New("invalid frozen npm source timestamp")
	}
	seen := map[int]bool{}
	aliases := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(src.Packages)) {
		p := src.Packages[name]
		if !model.IsNPMPackageName(name) || p.Advisories == nil {
			return nil, errors.New("missing explicit frozen package coverage")
		}
		switch p.Coverage {
		case "all_versions":
			if p.Versions != nil {
				return nil, errors.New("ambiguous frozen package coverage")
			}
		case "listed_versions":
			if len(p.Versions) == 0 {
				return nil, errors.New("missing frozen version coverage")
			}
			slices.Sort(p.Versions)
			for i, v := range p.Versions {
				if !model.IsVersion(v) || i > 0 && p.Versions[i-1] == v {
					return nil, errors.New("invalid frozen version coverage")
				}
			}
		default:
			return nil, errors.New("unknown frozen package coverage")
		}
		for _, a := range p.Advisories {
			if a.Name != name || a.Source <= 0 || a.Title == "" || model.CleanText(a.Title) != a.Title || model.SeverityRank(a.Severity) > 5 || a.URL == "" || model.AdvisoryURL(a.URL) != a.URL {
				return nil, errors.New("invalid frozen npm advisory identity")
			}
			if seen[a.Source] || aliases[a.URL] {
				return nil, errors.New("ambiguous frozen advisory identity")
			}
			seen[a.Source], aliases[a.URL] = true, true
			if !frozenPredicate(a.Range) {
				return nil, errors.New("unsupported frozen npm advisory range")
			}
		}
	}
	return &FrozenNPMCatalog{src.Authority, src.CapturedAt, src.Packages}, nil
}

func sameFrozenJSON(a, b []byte) bool {
	normalize := func(data []byte) []byte {
		var v any
		d := json.NewDecoder(bytes.NewReader(data))
		d.UseNumber()
		if d.Decode(&v) != nil {
			return nil
		}
		result, _ := json.Marshal(v)
		return result
	}
	return bytes.Equal(normalize(a), normalize(b))
}

// Limit the pinned semantics to fully specified comparators, conjunction, disjunction,
// and the wildcard. Unsupported npm shorthands produce a coverage hold.
var frozenComparator = regexp.MustCompile(`^(?:<=|>=|<|>|=|~|\^)?([0-9][0-9A-Za-z.+-]*)$`)

func frozenPredicate(predicate string) bool {
	if len(predicate) > 4096 {
		return false
	}
	for clause := range strings.SplitSeq(predicate, "||") {
		fields := strings.Fields(clause)
		if len(fields) == 0 {
			return false
		}
		for _, field := range fields {
			if field == "*" {
				continue
			}
			m := frozenComparator.FindStringSubmatch(field)
			if m == nil || !model.IsVersion(m[1]) {
				return false
			}
		}
		if _, known := npm.MatchRange("0.0.0", clause); !known {
			return false
		}
	}
	return true
}
