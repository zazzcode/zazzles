package digest

import (
	"cmp"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// RepositoryURL validates and normalizes a package's repository value (model.RepositoryURL).
func RepositoryURL(raw string) string { return model.RepositoryURL(raw) }

// pointers are the repository and, on github.com and gitlab.com, its releases page.
func pointers(repository string) []Pointer {
	out := []Pointer{{Kind: "repository", URL: repository}}
	if u, err := url.Parse(repository); err == nil && (u.Hostname() == "github.com" || u.Hostname() == "gitlab.com") {
		out = append(out, Pointer{Kind: "releases", URL: repository + "/releases"})
	}
	return out
}

func (b *projectBuilder) repository(name string) string {
	if b.in.Packages == nil {
		return ""
	}
	return RepositoryURL(b.saved(name).Repository)
}

// saved gives the facts that the candidate inputs hold about a package, by the name it has in the registry
// (packageOf for a declared dependency).
func (b *projectBuilder) saved(name string) PackageFacts {
	return b.in.Packages[freshness.CandidateKey(cmp.Or(model.EcosystemOf(b.eco()).GraphName, b.eco()), name)]
}

// statedNeed copies what a release asks of the runtime, nil when it asks for nothing. The evaluator
// keeps the need of a PyPI release under the marker variable that it binds.
func statedNeed(engines map[string]string) map[string]string {
	if len(engines) == 0 {
		return nil
	}
	need := maps.Clone(engines)
	if python, ok := need["python_full_version"]; ok {
		delete(need, "python_full_version")
		need["python"] = python
	}
	return need
}

// targetFacts takes the target's runtime requirement, deprecation and publish time from the
// recommendation's release evidence, or from the saved candidate inputs for a step target. The
// evidence leaves out an empty requirement, so the saved inputs say whether that one was read.
func (b *projectBuilder) targetFacts(r *row) *Target {
	s, own := r.subject, r.own
	name := b.packageOf(s)
	t := &Target{Version: own.target}
	found, read := false, false
	for _, id := range own.recommendations {
		var evidence []facts.RecommendationRelease
		if rec := b.recs[id]; rec != nil {
			evidence = rec.ReleaseEvidence
		} else if i := slices.IndexFunc(b.cand.Joint, func(j facts.JointRecommendation) bool { return j.ID == id }); i >= 0 {
			evidence = b.cand.Joint[i].ReleaseEvidence
		}
		for _, release := range evidence {
			if release.Package == name && release.Version == own.target {
				if len(release.Engines) > 0 {
					t.Runtime = statedNeed(release.Engines)
				}
				t.Deprecated, found, read = release.Deprecated, true, true
			}
		}
	}
	if facts, ok := b.saved(name).Releases[own.target]; ok {
		if t.Runtime == nil {
			t.Runtime, read = statedNeed(facts.Engines), facts.Engines != nil
		}
		if !found {
			t.Deprecated = facts.Deprecated
		}
		t.Published = facts.Published
	}
	if s.opaque == nil && s.declared != "" && b.policy.Match != nil {
		if matches, supported := b.policy.Match(own.target, s.declared); supported {
			t.InDeclaredRange = &matches
		}
	}
	t.Compatibility = append([]string(nil), own.peers...)
	t.RuntimeStatus = runtimeUnknown
	if read {
		t.RuntimeStatus = b.runtimeStatus(t.Runtime)
	}
	return t
}

// runtimeStatus compares a requirement that was read with the project's current runtime and the
// recommended line. An empty one asks for nothing. A stated line counts as its newest release. A Python floor
// without a patch ("3.9") is checked over the line.
func (b *projectBuilder) runtimeStatus(requirements map[string]string) string {
	if b.cand == nil || b.cand.Runtime == nil {
		if len(requirements) == 0 {
			return runtimeMet
		}
		return runtimeUnknown
	}
	rt := b.cand.Runtime
	requirement, ok := requirements[rt.Runtime]
	if !ok || strings.TrimSpace(requirement) == "" {
		return runtimeMet
	}
	if b.policy.Match == nil {
		return runtimeUnknown
	}
	if rt.Runtime == "python" && rt.Current != "" && rt.CurrentBasis != "line" && strings.Count(rt.Current, ".") < 2 {
		// Such a floor is met only when the requirement admits the whole line.
		if on, _ := model.PythonSpecifierOnLine(requirement, rt.Current); on == model.LineAll {
			return runtimeMet
		}
	} else if rt.Current != "" {
		if matches, supported := b.policy.Match(rt.CurrentRelease(), requirement); supported && matches {
			return runtimeMet
		}
	} else if lines := b.in.RuntimeLines[rt.Runtime]; len(lines) > 0 && b.everyLine(rt.Runtime, lines, requirement) {
		// Unbound: a requirement every released line of the runtime schedule satisfies needs no move.
		return runtimeMet
	}
	if rt.Recommended == "" {
		return runtimeUnknown
	}
	if rt.Runtime == "python" {
		// A Python line is an interval of releases: the move is needed when the recommended
		// line admits the requirement in whole or in part.
		switch on, _ := model.PythonSpecifierOnLine(requirement, strings.TrimSuffix(rt.Recommended, ".x")); on {
		case model.LineAll, model.LineSome:
			return runtimeNeeds
		case model.LineNone:
			return runtimeExceeds
		}
		return runtimeUnknown
	}
	line := lineVersion(rt.Recommended)
	matches, supported := b.policy.Match(line, requirement)
	switch {
	case !supported:
		return runtimeUnknown
	case matches:
		return runtimeNeeds
	}
	return runtimeExceeds
}

// lineVersion turns a release line such as 24.x into its first version.
func lineVersion(line string) string {
	parts := strings.Split(strings.TrimSuffix(strings.TrimSuffix(line, ".x"), ".x"), ".")
	for len(parts) < 3 {
		parts = append(parts, "0")
	}
	return strings.Join(parts[:3], ".")
}

// everyLine reports whether a requirement admits every listed line: for Python every release
// of the line (model.PythonSpecifierOnLine), for Node and PHP the line's first release.
func (b *projectBuilder) everyLine(runtime string, lines []string, requirement string) bool {
	for _, line := range lines {
		if runtime == "python" {
			if on, _ := model.PythonSpecifierOnLine(requirement, line); on != model.LineAll {
				return false
			}
			continue
		}
		if matches, supported := b.policy.Match(lineVersion(line), requirement); !supported || !matches {
			return false
		}
	}
	return true
}
