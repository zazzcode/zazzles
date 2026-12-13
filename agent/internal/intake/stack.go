package intake

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// StackPlan lists parent-first review units. Observations come from a separate
// authenticated host lookup. The checker has no publishing capability.
type StackPlan struct {
	Repository string      `json:"repository"`
	Base       string      `json:"base"`
	BaseSHA    string      `json:"base_sha"`
	Layers     []PlanLayer `json:"layers"`
	Observed   []Draft     `json:"observed,omitempty"`
}

type Layer struct {
	Base    string `json:"base"`
	BaseSHA string `json:"base_sha"`
	Branch  string `json:"branch"`
	Head    string `json:"head"`
}

type Draft struct {
	Layer
	Repository     string `json:"repository"`
	HeadRepository string `json:"head_repository"`
	Number         int    `json:"number"`
	State          string `json:"state"`
	Draft          bool   `json:"draft"`
}

// StackReport lists each layer's changed paths and an advisory size and
// depth summary. Advisories never change State.
type StackReport struct {
	State      string               `json:"state"`
	Paths      map[string][]string  `json:"paths"`
	Sizes      map[string]LayerSize `json:"sizes"`
	Advisories []Advisory           `json:"advisories"`
}

var destination = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*/[A-Za-z0-9_.-]+$`)

func validBranch(repo, branch string) bool {
	if branch == "" || branch == "HEAD" || strings.HasPrefix(branch, "-") {
		return false
	}
	_, err := gitRead(repo, 0, "check-ref-format", "refs/heads/"+branch)
	return err == nil
}

func exactCommit(repo, id string) bool {
	if !gitHex(id) {
		return false
	}
	data, err := gitRead(repo, 128, "rev-parse", "--verify", id+"^{commit}")
	return err == nil && strings.TrimSpace(string(data)) == id
}

// CheckStack rejects stale edges and cycles. Branch names are labels, never
// revision expressions. Diff only the exact committed parent and child.
func CheckStack(repo string, plan StackPlan) (StackReport, error) {
	var zero StackReport
	if !destination.MatchString(plan.Repository) || !validBranch(repo, plan.Base) || !exactCommit(repo, plan.BaseSHA) || len(plan.Layers) == 0 {
		return zero, errors.New("expected repository, base, full revision and parent-first layers")
	}
	report := StackReport{State: "local", Paths: map[string][]string{}, Sizes: map[string]LayerSize{}, Advisories: []Advisory{}}
	tips := map[string]string{plan.Base: plan.BaseSHA}
	depths := map[string]int{plan.Base: 0}
	seen := map[string]bool{plan.BaseSHA: true}
	edges := map[string]Layer{}
	for _, l := range plan.Layers {
		if !validBranch(repo, l.Branch) || tips[l.Branch] != "" || !exactCommit(repo, l.Head) || seen[l.Head] || l.BaseSHA == "" || tips[l.Base] != l.BaseSHA {
			return zero, fmt.Errorf("duplicate layer or invalid parent for %q", l.Branch)
		}
		if _, err := gitRead(repo, 0, "merge-base", "--is-ancestor", l.BaseSHA, l.Head); err != nil {
			return zero, fmt.Errorf("unconfirmed ancestry for %q: %w", l.Branch, err)
		}
		paths, err := gitRead(repo, 4<<20, "diff", "--no-ext-diff", "--no-textconv", "--no-renames", "--name-only", "-z", l.BaseSHA, l.Head, "--")
		if err != nil || len(paths) == 0 || !utf8.Valid(paths) {
			return zero, fmt.Errorf("empty or unreadable layer %q", l.Branch)
		}
		changed := strings.Split(strings.TrimSuffix(string(paths), "\x00"), "\x00")
		size, err := sizeLayer(l, changed, depths[l.Base]+1)
		if err != nil {
			return zero, fmt.Errorf("invalid review-unit declaration for %q: %w", l.Branch, err)
		}
		report.Paths[l.Branch], report.Sizes[l.Branch] = changed, size
		report.Advisories = append(report.Advisories, advise(l.Branch, size)...)
		tips[l.Branch], seen[l.Head], edges[l.Branch], depths[l.Branch] = l.Head, true, l.Layer, size.Depth
	}
	// Check every declared tip after collecting all heads. A later sibling
	// can itself be an undeclared prerequisite of an earlier branch.
	for _, l := range plan.Layers {
		commits, err := gitRead(repo, 4<<20, "rev-list", l.BaseSHA+".."+l.Head, "--")
		if err != nil {
			return zero, fmt.Errorf("cannot verify dependencies of %q: %w", l.Branch, err)
		}
		for _, id := range strings.Fields(string(commits)) {
			if id != l.Head && seen[id] {
				return zero, fmt.Errorf("branch %q includes undeclared layer %s", l.Branch, id)
			}
		}
	}
	if plan.Observed == nil {
		return report, nil
	}
	numbers := map[int]bool{}
	for _, d := range plan.Observed {
		l, ok := edges[d.Branch]
		if !ok || l != d.Layer || d.Repository != plan.Repository || d.HeadRepository != plan.Repository || d.Number < 1 || numbers[d.Number] || d.State != "open" || !d.Draft {
			return zero, fmt.Errorf("unexpected draft or changed edge for %q", d.Branch)
		}
		numbers[d.Number] = true
		delete(edges, d.Branch)
	}
	if len(edges) > 0 {
		return zero, errors.New("incomplete stack readback")
	}
	report.State = "matched_readback"
	return report, nil
}
