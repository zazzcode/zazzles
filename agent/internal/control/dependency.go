package control

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"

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

// checkYarnLocks refuses a plan without a design that changes a yarn.lock other than the lock of
// a Yarn project the gate admitted (Audit 22 D-12). The admitted projects are read from the
// signed baseline inventory at the pinned base, never from the plan, so a held project's
// yarn.lock still needs a design. A plan that changes no yarn.lock reads nothing.
func (s *State) checkYarnLocks(ids []string, p *Plan) error {
	designed := len(ids) > 0 && !slices.ContainsFunc(ids, func(id string) bool { w := s.Items[id]; return w == nil || w.Design == nil })
	if designed || p == nil || !slices.ContainsFunc(p.Paths, func(f string) bool { return path.Base(f) == "yarn.lock" }) {
		return nil
	}
	var base intake.Request
	if json.Unmarshal(s.Genesis.Baseline, &base) != nil || base.Revision != s.Genesis.Base || base.Tree != s.Genesis.Tree {
		return errors.New("a yarn.lock plan needs the signed baseline inventory of the pinned base")
	}
	admitted, err := intake.AdmittedYarnLocks(s.Genesis.Repository, base)
	if err != nil {
		return fmt.Errorf("read the admitted Yarn projects: %w", err)
	}
	for _, f := range p.Paths {
		if path.Base(f) == "yarn.lock" && !slices.Contains(admitted, f) {
			return fmt.Errorf("yarn.lock of a held Yarn project requires design: %s", f)
		}
	}
	return nil
}
