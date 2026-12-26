package codescan

import "slices"

const (
	maxPacketEvidence = 128
	maxSameOperation  = 64
)

// location is a saved repository-relative span with the 06 file coordinate.
type location struct {
	Path      string  `json:"path"`
	FileID    string  `json:"file_id"`
	StartLine int     `json:"start_line"`
	EndLine   int     `json:"end_line"`
	SHA256    *string `json:"sha256"`
}

func spanLocation(s span, sha string) *location {
	coord := coordinate(s)
	if coord == nil {
		return nil
	}
	l := &location{Path: s.File, FileID: coord.FileID, StartLine: s.StartLine, EndLine: s.EndLine}
	if isHex(sha, 64) {
		l.SHA256 = &sha
	}
	return l
}

func evidenceLocation(e evidence) *location { return spanLocation(e.Span, e.SHA256) }

type packetEvidence struct {
	Role            string    `json:"role"`
	Kind            string    `json:"kind"`
	DependencyIndex *int      `json:"dependency_index"`
	Location        *location `json:"location"`
}

type evidenceKey struct {
	role, kind, path   string
	startByte, endByte int
}

// useEvidence lists the cited evidence of a use in a fixed order, drops
// repeats of an earlier role, kind and span, and keeps the first entries. A source_excerpt
// without text is left out: in the report it only names what the scan did not send of a
// file, so its place is no evidence.
func useEvidence(u scanUse) ([]packetEvidence, int) {
	var rows []packetEvidence
	seen := map[evidenceKey]bool{}
	add := func(role string, dependency *int, e evidence) {
		if e.Kind == "source_excerpt" && e.Text == "" {
			return
		}
		key := evidenceKey{role, e.Kind, e.Span.File, e.Span.StartByte, e.Span.EndByte}
		if seen[key] {
			return
		}
		seen[key] = true
		rows = append(rows, packetEvidence{Role: role, Kind: e.Kind, DependencyIndex: dependency, Location: evidenceLocation(e)})
	}
	add("sink", nil, u.Sink)
	for n, d := range u.Dependencies {
		add("dependency_source", &n, d.Source)
		for _, e := range d.Transfers {
			add("dependency_transfer", &n, e)
		}
	}
	for _, e := range u.Context {
		add("context", nil, e)
	}
	if u.Completeness != nil {
		roles := make([]string, 0, len(u.Completeness.Evidence))
		for role := range u.Completeness.Evidence {
			roles = append(roles, role)
		}
		slices.Sort(roles)
		for _, role := range roles {
			for _, e := range u.Completeness.Evidence[role] {
				add("completeness:"+role, nil, e)
			}
		}
	}
	return keepFirst(rows, maxPacketEvidence)
}

// keepFirst returns at most limit rows and how many it left out.
func keepFirst[T any](rows []T, limit int) ([]T, int) {
	if rows == nil {
		rows = []T{}
	}
	if len(rows) <= limit {
		return rows, 0
	}
	return rows[:limit], len(rows) - limit
}

type sinkKey struct {
	file               string
	startByte, endByte int
}

// operationSite is the operation of a use, as the scanner's OperationOf
// gives it: the file and byte range of a sink with a source span and digest.
// A sink without one, such as a setting without a range, is no operation, so
// two of them in one file share no site.
func operationSite(u scanUse) (sinkKey, bool) {
	if !sharedSourceBacked(u.Sink) {
		return sinkKey{}, false
	}
	s := u.Sink.Span
	return sinkKey{s.File, s.StartByte, s.EndByte}, true
}
