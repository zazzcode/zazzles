package control

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/zazzcode/zazzles/agent/internal/comparison"
	"github.com/zazzcode/zazzles/agent/internal/intake"
)

// validateSource is the sole source-specific replay boundary. It checks the
// original signed inventory and the verifier's exact candidate and comparison.
func validateSource(g Genesis, a Action, head string) error {
	p := a.Proof
	var r comparison.Result
	var base, candidate intake.Request
	var feed comparison.Context
	if p == nil || json.Unmarshal(g.Baseline, &base) != nil || json.Unmarshal(p.Candidate, &candidate) != nil || json.Unmarshal(g.Feed, &feed) != nil ||
		json.Unmarshal(p.Receipt, &r) != nil || !bytes.Equal(wire(r), p.Receipt) || len(base.Bundles) != 2 || len(candidate.Bundles) != 2 ||
		base.Revision != g.Base || base.Tree != g.Tree || candidate.Revision != p.Commit || candidate.Tree != p.Tree {
		return errors.New("missing or invalid Audit verification inputs")
	}
	for _, side := range []struct {
		bundles            []intake.Bundle
		manifest, findings string
	}{
		{base.Bundles, r.BeforeManifestSHA256, r.BeforeFindingsSHA256}, {candidate.Bundles, r.AfterManifestSHA256, r.AfterFindingsSHA256},
	} {
		if !hash(side.manifest) || !hash(side.findings) {
			return errors.New("missing bundle digest")
		}
		for i, b := range side.bundles {
			if b.Scope != []string{"all", "production"}[i] || b.ManifestSHA256 != side.manifest || b.FindingsSHA256 != side.findings {
				return errors.New("scope or capture digest mismatch")
			}
		}
	}
	if a.Kind == "finish" {
		for _, pair := range p.Behavior {
			for _, run := range []Run{pair.Baseline, pair.Candidate} {
				if run.JournalHead != head || run.Capture != r.AfterManifestSHA256 {
					return errors.New("combined run must bind the latest head and integrated manifest")
				}
			}
		}
	}
	return r.Validate(feed, a.IDs, base.Projects, a.Kind == "finish")
}
