package nativecandidate

import (
	"cmp"
	"math"
	"slices"
)

type batchLedgerEntry struct {
	Recovery  bool     `json:"recovery,omitempty"`
	Version   int      `json:"version"`
	Ecosystem string   `json:"ecosystem"`
	Resolver  string   `json:"resolver"`
	Scope     string   `json:"scope"`
	Policy    string   `json:"policy"`
	Input     string   `json:"input"`
	Route     string   `json:"route"`
	GroupIDs  []string `json:"group_ids"`
	BatchSize int      `json:"batch_size"`
	Outcome   string   `json:"outcome"`
	Reason    string   `json:"reason,omitempty"`
	Cleared   int      `json:"cleared"`
	ResolveNS int64    `json:"resolver_ns"`
	AuditNS   int64    `json:"audit_ns"`
	CheckNS   int64    `json:"check_ns"`
}

func batchTier(route string) int {
	switch route {
	case "refresh":
		return 0
	case "parent_patch_minor":
		return 1
	case "in_range_override":
		return 2
	default:
		return 3
	}
}

type batchScore struct{ tries, success, cost, clears float64 }

func (s batchScore) rate() float64 {
	if s.tries == 0 {
		return 0
	}
	return s.success / s.tries
}
func (s batchScore) perClear() float64 {
	if s.clears == 0 {
		return math.Inf(1)
	}
	return s.cost / s.clears
}

func (e batchLedgerEntry) valid() bool {
	if e.Version != 1 || e.BatchSize <= 0 || len(e.GroupIDs) != e.BatchSize || e.Cleared < 0 ||
		e.ResolveNS < 0 || e.AuditNS < 0 || e.CheckNS < 0 || e.Route == "" {
		return false
	}
	seen := map[string]bool{}
	for _, id := range e.GroupIDs {
		if id == "" || seen[id] {
			return false
		}
		seen[id] = true
	}
	switch e.Outcome {
	case "accepted":
		return e.Cleared > 0
	case "rejected", "error":
		return e.Cleared == 0
	default:
		return false
	}
}

func (e batchLedgerEntry) compatible(id batchLedgerEntry) bool {
	return e.Ecosystem != "" && e.Ecosystem == id.Ecosystem &&
		e.Resolver != "" && e.Resolver == id.Resolver &&
		e.Scope != "" && e.Scope == id.Scope &&
		e.Policy != "" && e.Policy == id.Policy &&
		e.Input != "" && e.Input == id.Input
}

func orderBatchGroups(groups []batchGroup, prior []batchLedgerEntry, id batchLedgerEntry) ([]batchGroup, string) {
	scores := map[[2]string]batchScore{}
	history := "default"
	if prior != nil && len(prior) == 0 {
		history = "malformed"
	}
	for _, e := range prior {
		if !e.valid() {
			history = "malformed"
			clear(scores)
			break
		}
		if !e.compatible(id) {
			history = "incompatible"
			clear(scores)
			break
		}
		history = "compatible"
		// A multi-group outcome cannot attribute success or failure to one member.
		if e.Recovery || e.BatchSize != 1 || e.Outcome == "error" {
			continue
		}
		k := [2]string{e.Route, e.GroupIDs[0]}
		s := scores[k]
		s.tries++
		if e.Outcome == "accepted" {
			s.success++
			s.clears += float64(e.Cleared)
		}
		s.cost += float64(e.ResolveNS) + float64(e.AuditNS) + float64(e.CheckNS)
		scores[k] = s
	}
	out := slices.Clone(groups)
	slices.SortFunc(out, func(a, b batchGroup) int {
		sa, sb := scores[[2]string{a.Route, a.ID}], scores[[2]string{b.Route, b.ID}]
		return cmp.Or(
			cmp.Compare(batchTier(a.Route), batchTier(b.Route)),
			cmp.Compare(a.Priority, b.Priority),
			cmp.Compare(sb.rate(), sa.rate()),
			cmp.Compare(sa.perClear(), sb.perClear()),
			cmp.Compare(a.Route, b.Route),
			cmp.Compare(a.ID, b.ID),
		)
	})
	return out, history
}
