package digest

import (
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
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
	return RepositoryURL(b.in.Packages[name].Repository)
}

// targetFacts takes the target's runtime requirement, deprecation and publish time from the
// recommendation's release evidence, or from the saved candidate inputs for a step target.
func (b *projectBuilder) targetFacts(r *row) *Target {
	s, own := r.subject, r.own
	t := &Target{Version: own.target}
	found := false
	for _, id := range own.recommendations {
		var evidence []facts.RecommendationRelease
		if rec := b.recs[id]; rec != nil {
			evidence = rec.ReleaseEvidence
		} else if i := slices.IndexFunc(b.cand.Joint, func(j facts.JointRecommendation) bool { return j.ID == id }); i >= 0 {
			evidence = b.cand.Joint[i].ReleaseEvidence
		}
		for _, release := range evidence {
			if release.Package == s.name && release.Version == own.target {
				if len(release.Engines) > 0 {
					t.Runtime = maps.Clone(release.Engines)
				}
				t.Deprecated, found = release.Deprecated, true
			}
		}
	}
	if facts, ok := b.in.Packages[s.name].Releases[own.target]; ok {
		if !found {
			if len(facts.Engines) > 0 {
				t.Runtime = maps.Clone(facts.Engines)
			}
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
	t.RuntimeStatus = b.runtimeStatus(t.Runtime)
	return t
}

// runtimeStatus compares the target's runtime requirement with the project's current runtime
// and the recommended line. A Python current that is a line ("3.9") is checked over the line.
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
	if rt.Runtime == "python" && rt.Current != "" && strings.Count(rt.Current, ".") < 2 {
		// A Python current bound to a line is met only when the requirement admits the whole line.
		if on, _ := model.PythonSpecifierOnLine(requirement, rt.Current); on == model.LineAll {
			return runtimeMet
		}
	} else if rt.Current != "" {
		if matches, supported := b.policy.Match(rt.Current, requirement); supported && matches {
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
