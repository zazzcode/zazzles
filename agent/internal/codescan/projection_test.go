package codescan

import (
	"slices"
	"testing"
)

func TestProjectionUsesTypedOperationKind(t *testing.T) {
	c, err := loadCapture("../../../scan/testdata/remediation/shared-helper/reference/before", new(budget))
	if err != nil {
		t.Fatal(err)
	}
	standalone, err := loadCapture("../../../scan/testdata/saved-reports/vulnerable-typescript-app", new(budget))
	if err != nil {
		t.Fatal(err)
	}
	// Exercise the coverage projection with a distinct typed operation on
	// the same indexed use as the validated portable pair.
	id := c.items[0].UseID
	u := c.index.uses[id]
	u.Sink.Kind = "html_output"
	c.index.uses[id] = u
	for i := range c.manifest.Claims {
		if c.manifest.Claims[i].UseID == id {
			c.manifest.Claims[i].Descriptor.Operation.Kind = nonempty(u.Sink.Kind)
		}
	}
	for _, tc := range []struct {
		name string
		c    capture
	}{{"coverage", c}, {"standalone", standalone}} {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.c
			items, counts, err := project(c.report, c.index, c.manifest, c.findingsDigest, new(budget))
			if err != nil || len(items) != len(c.items) || counts.ContextualUses != c.counts.ContextualUses ||
				counts.Representatives != c.counts.Representatives || counts.FoldedMembers != c.counts.FoldedMembers {
				t.Fatalf("fixture projection changed counts or failed: %v", err)
			}
			distinct := false
			for i, item := range items {
				use := c.index.uses[item.UseID]
				distinct = distinct || use.Sink.Kind != use.Kind
				if item.Kind != use.Kind || str(item.Claim.OperationKind) != use.Sink.Kind ||
					item.WorkID != c.items[i].WorkID || item.FindingID != c.items[i].FindingID {
					t.Fatal("typed operation did not preserve independent use kind and identity")
				}
			}
			if !distinct {
				t.Fatal("fixture must distinguish use and operation kinds")
			}
		})
	}
	t.Run("unsafe operation kind", func(t *testing.T) {
		id := c.items[0].UseID
		u := c.index.uses[id]
		u.Sink.Kind = "/private/untrusted"
		c.index.uses[id] = u
		items, _, err := project(c.report, c.index, nil, c.findingsDigest, new(budget))
		if err != nil || items[0].Claim.OperationKind != nil ||
			!slices.Contains(items[0].Claim.Unknowns, "operation_unrecorded") {
			t.Fatalf("unsafe operation kind must remain unknown: %v", err)
		}
	})
}
