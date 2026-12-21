package report

import (
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/yarn"
)

// yarnScope reports whether a project's sections carry the note that Audit, not the lockfile,
// split its packages into production and development. The ecosystem names the lockfile the note
// speaks of, the saved scope rule records that Audit applied the manifest-root rule, and an
// audited project, or one with packages, is one whose packages the rule actually split.
func yarnScope(p model.Project) bool {
	return p.Ecosystem == model.EcosystemYarn && p.ScopeRule == yarn.ScopeRule &&
		(p.Status == "audited" || len(p.Libraries) > 0)
}

// yarnScoped holds the directory and ecosystem of every project whose sections carry the note.
func yarnScoped(f model.Findings) map[projectKey]bool {
	out := map[projectKey]bool{}
	for _, p := range f.Projects {
		if yarnScope(p) {
			out[projectKey{p.Dir, p.Ecosystem}] = true
		}
	}
	return out
}
