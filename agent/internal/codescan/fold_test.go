package codescan

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestProjectedReciprocalLinks(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "scan", "testdata", "saved-reports", "vuln-symfony")
	c, err := loadCapture(dir, new(budget))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.items) != 84 || c.counts.ContextualUses != 84 || c.counts.Representatives != 71 || c.counts.FoldedMembers != 13 {
		t.Fatalf("Symfony census changed: %+v", c.counts)
	}
	directional := 0
	for _, item := range c.items {
		f := c.index.findings[item.FindingID]
		if len(f.RelatedFindings) > 0 {
			directional++
		}
		ids := make([]string, 0, len(f.LinkedUseIDs))
		for _, useID := range f.LinkedUseIDs {
			ids = append(ids, c.index.byUse[useID].ID)
		}
		slices.Sort(ids)
		if !slices.Equal(item.LinkedFindingIDs, ids) {
			t.Errorf("projected links differ from only the saved reciprocal edges for %s", item.FindingID)
		}
		if item.WorkID != "sc-"+framedDigest("scan-work/v1", c.findingsDigest, f.ID) {
			t.Errorf("work ID changed for %s", f.ID)
		}
	}
	if directional != 6 {
		t.Fatalf("fixture no longer exercises six rows with directional relationship references: %d", directional)
	}
}

func TestSharedOutboundFold(t *testing.T) {
	for _, compatible := range []bool{true, false} {
		name := "matching"
		if !compatible {
			name = "incompatible final member"
		}
		t.Run(name, func(t *testing.T) {
			r, i := sharedOutboundFold(t, 27, compatible)
			err := validateFolds(r, i)
			if compatible && err != nil || !compatible && (err == nil || !strings.Contains(err.Error(), "incompatible finding group")) {
				t.Fatalf("fold compatibility %t: %v", compatible, err)
			}
		})
	}
}

func BenchmarkSharedOutboundFold(b *testing.B) {
	for _, compatible := range []bool{true, false} {
		name := "match"
		if !compatible {
			name = "last_mismatch"
		}
		b.Run(name, func(b *testing.B) {
			r, i := sharedOutboundFold(b, 128, compatible)
			b.ReportAllocs()
			b.ResetTimer()
			for n := 0; n < b.N; n++ {
				err := validateFolds(r, i)
				if compatible != (err == nil) {
					b.Fatalf("fold compatibility %t: %v", compatible, err)
				}
			}
		})
	}
}

func sharedOutboundFold(t testing.TB, members int, compatible bool) (report, reportIndex) {
	t.Helper()
	makeUse := func(contract string, additive string) scanUse {
		var u scanUse
		wire := fmt.Sprintf(`{"kind":"outbound_http_candidate","sink":{"span":{"file":"fixture.php","start_byte":7,"end_byte":8}},"outbound":{"destination_origin":"constant","contract_id":%q,"destination_provenance":{"operand":{"span":{"file":"fixture.php","start_byte":7,"end_byte":8}},"origins":[{"origin":"constant","source":{"span":{"file":"fixture.php","start_byte":5,"end_byte":6}}}],"binding":[{"kind":"sink_binding","span":{"file":"fixture.php"}}]},"additive":%q}}`, contract, additive)
		if err := json.Unmarshal([]byte(wire), &u); err != nil {
			t.Fatal(err)
		}
		return u
	}
	head := makeUse("fixture-contract", strings.Repeat("a", 1<<20))
	member := makeUse("fixture-contract", "")
	tail := makeUse("different-contract", "")
	r := report{Uses: make([]scanUse, 0, members+1), Findings: make([]scanFinding, 0, members+1)}
	i := reportIndex{uses: map[string]scanUse{}, byUse: map[string]scanFinding{}}
	delegate := scanFinding{ID: "finding:head", UseID: "use:head", Status: "not_applicable"}
	for n := 0; n < members; n++ {
		u := member
		if !compatible && n == members-1 {
			u = tail
		}
		u.ID = fmt.Sprintf("use:%d", n)
		f := scanFinding{ID: fmt.Sprintf("finding:%d", n), UseID: u.ID, Status: delegate.Status, GroupedInto: delegate.ID}
		i.uses[u.ID], i.byUse[u.ID] = u, f
		r.Uses, r.Findings = append(r.Uses, u), append(r.Findings, f)
		delegate.GroupedUseIDs = append(delegate.GroupedUseIDs, u.ID)
	}
	head.ID = delegate.UseID
	i.uses[head.ID], i.byUse[head.ID] = head, delegate
	r.Uses = append(r.Uses, head)
	r.Findings = append([]scanFinding{delegate}, r.Findings...)
	return r, i
}
