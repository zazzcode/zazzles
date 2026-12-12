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
	Repository string  `json:"repository"`
	Base       string  `json:"base"`
	BaseSHA    string  `json:"base_sha"`
	Layers     []Layer `json:"layers"`
	Observed   []Draft `json:"observed,omitempty"`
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

type StackReport struct {
	State string              `json:"state"`
	Paths map[string][]string `json:"paths"`
}

var destination = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*/[A-Za-z0-9_.-]+$`)

func validBranch(repo, branch string) bool {
	if branch == "" || branch == "HEAD" || strings.HasPrefix(branch, "-") {
		return false
	}
	_, err := gitRead(repo, 0, "check-ref-format", "refs/heads/"+branch)
	return err == nil
}

// CheckStack rejects stale edges and cycles. Branch names are labels, never
// revision expressions. Diff only the exact committed parent and child.
func CheckStack(repo string, plan StackPlan) (StackReport, error) {
	var zero StackReport
	if !destination.MatchString(plan.Repository) || !validBranch(repo, plan.Base) || !gitHex(plan.BaseSHA) || len(plan.Layers) == 0 {
		return zero, errors.New("expected repository, base, full revision and parent-first layers")
	}
	report := StackReport{State: "local", Paths: map[string][]string{}}
	tips := map[string]string{plan.Base: plan.BaseSHA}
	seen := map[string]bool{plan.BaseSHA: true}
	edges := map[string]Layer{}
	for _, l := range plan.Layers {
		if !validBranch(repo, l.Branch) || tips[l.Branch] != "" || !gitHex(l.Head) || seen[l.Head] || l.BaseSHA == "" || tips[l.Base] != l.BaseSHA {
			return zero, fmt.Errorf("duplicate layer or invalid parent for %q", l.Branch)
		}
		if _, err := gitRead(repo, 0, "merge-base", "--is-ancestor", l.BaseSHA, l.Head); err != nil {
			return zero, fmt.Errorf("unconfirmed ancestry for %q: %w", l.Branch, err)
		}
		paths, err := gitRead(repo, 4<<20, "diff", "--no-ext-diff", "--no-textconv", "--no-renames", "--name-only", "-z", l.BaseSHA, l.Head, "--")
		if err != nil || len(paths) == 0 || !utf8.Valid(paths) {
			return zero, fmt.Errorf("empty or unreadable layer %q", l.Branch)
		}
		report.Paths[l.Branch] = strings.Split(strings.TrimSuffix(string(paths), "\x00"), "\x00")
		tips[l.Branch], seen[l.Head], edges[l.Branch] = l.Head, true, l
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
