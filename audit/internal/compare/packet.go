package compare

import (
	"regexp"
	"strings"
)

// Packet is the publishable form of a comparison: an allowlist of counts, precision, reason
// codes and hash identities. Package and member names, paths, versions, advisory text and
// registry details never enter it.
type Packet struct {
	Schema          string         `json:"schema"`
	Kind            string         `json:"kind"`
	Algorithm       string         `json:"algorithm"`
	BeforeID        string         `json:"before_id"`
	AfterID         string         `json:"after_id"`
	ObjectiveID     *string        `json:"objective_id"`
	ComparisonID    string         `json:"comparison_id"`
	Status          string         `json:"status"`
	StatusReasons   []string       `json:"status_reasons"`
	BindingStatus   string         `json:"binding_status"`
	BindingReasons  []string       `json:"binding_reasons"`
	ObjectiveResult *PacketVerdict `json:"objective_result"`
	Counts          Counts         `json:"counts"`
	Coverage        []PacketDim    `json:"coverage"`
	MovementCounts  MovementCounts `json:"movement_counts"`
	DetailCount     int            `json:"detail_count"`
	DetailSHA256    string         `json:"detail_sha256"`
	Rows            []PacketRow    `json:"rows"`
	Retrieved       int            `json:"retrieved"`
}

// PacketVerdict is the allowlisted objective verdict.
type PacketVerdict struct {
	Kind        string   `json:"kind"`
	Result      string   `json:"result"`
	Reasons     []string `json:"reasons"`
	Outcomes    []string `json:"target_outcomes"`
	Regressions int      `json:"regressions"`
	Collateral  int      `json:"collateral"`
}

// PacketDim is the allowlisted coverage rollup of one dimension.
type PacketDim struct {
	Dimension string   `json:"dimension"`
	Status    string   `json:"status"`
	Reasons   []string `json:"reasons"`
}

// PacketRow is the allowlisted view of one retrieved detail row.
type PacketRow struct {
	ID          string   `json:"id"`
	Kind        string   `json:"kind"`
	Precision   string   `json:"precision"`
	Association string   `json:"association"`
	Outcome     string   `json:"outcome,omitempty"`
	MatchBasis  string   `json:"match_basis,omitempty"`
	Reasons     []string `json:"reasons"`
}

var plainCode = regexp.MustCompile(`^[a-z0-9_+]+$`)

// codes keeps the code part of each reason (before any ':' qualifier) when it is a plain
// code, and drops everything else.
func codes(reasons []string) []string {
	out := []string{}
	for _, r := range reasons {
		code, _, _ := strings.Cut(r, ":")
		if plainCode.MatchString(code) {
			out = append(out, code)
		}
	}
	return sortedUnique(out)
}

// Sanitize builds the publishable packet of a result with the rows a reader retrieved.
func Sanitize(res *Result, retrieved []string) Packet {
	s := res.Summary
	p := Packet{Schema: Schema, Kind: "packet", Algorithm: s.Algorithm, BeforeID: s.BeforeID, AfterID: s.AfterID,
		ObjectiveID: s.ObjectiveID, ComparisonID: s.ComparisonID, Status: s.Status, StatusReasons: codes(s.StatusReasons),
		BindingStatus: s.Binding.Status, BindingReasons: codes(s.Binding.Reasons), Counts: s.Counts, MovementCounts: s.MovementCounts,
		DetailCount: s.DetailCount, DetailSHA256: s.DetailSHA256, Coverage: []PacketDim{}, Rows: []PacketRow{}}
	for _, c := range s.Coverage {
		p.Coverage = append(p.Coverage, PacketDim{Dimension: c.Dimension, Status: c.Status, Reasons: codes(c.Reasons)})
	}
	if v := s.ObjectiveResult; v != nil {
		pv := &PacketVerdict{Kind: v.Kind, Result: v.Result, Reasons: codes(v.Reasons), Outcomes: []string{},
			Regressions: v.Regressions, Collateral: v.Collateral}
		for _, t := range v.Targets {
			pv.Outcomes = append(pv.Outcomes, t.Outcome)
		}
		p.ObjectiveResult = pv
	}
	want := map[string]bool{}
	for _, id := range retrieved {
		want[id] = true
	}
	for _, r := range res.Rows {
		if !want[r.ID] {
			continue
		}
		p.Rows = append(p.Rows, PacketRow{ID: r.ID, Kind: r.Kind, Precision: r.Precision, Association: r.Association,
			Outcome: r.Outcome, MatchBasis: codesOne(r.MatchBasis), Reasons: codes(r.Reasons)})
	}
	p.Retrieved = len(p.Rows)
	return p
}

func codesOne(s string) string {
	if plainCode.MatchString(s) {
		return s
	}
	return ""
}
