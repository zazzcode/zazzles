package report

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// A Yarn project read by OSV-Scanner names yarn.lock as its lockfile, beside its directory. The
// lockfile name is keyed by ecosystem, so a Yarn project with another manager's tool or
// lockfile is not safe; npm, pnpm and Composer are as before.
func TestSafeYarnProject(t *testing.T) {
	sum := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	for _, tc := range []struct {
		ecosystem, tool, lock string
		safe                  bool
	}{
		{"yarn", "osv-scanner", "web/yarn.lock", true},
		{"yarn", "osv-scanner", "web/package-lock.json", false},
		{"yarn", "osv-scanner", "yarn.lock", false},
		{"python", "osv-scanner", "web/yarn.lock", false},
		{"yarn", "yarn", "web/yarn.lock", false},
		{"yarn", "npm", "web/package-lock.json", false},
		{"yarn", "npm", "web/yarn.lock", false},
		{"yarn", "pnpm", "web/pnpm-lock.yaml", false},
		{"npm", "npm", "web/package-lock.json", true},
		{"pnpm", "pnpm", "web/pnpm-lock.yaml", true},
		{"npm", "osv-scanner", "web/yarn.lock", false},
		{"php", "composer", "web/composer.lock", true},
	} {
		p := model.Project{Dir: "web", Name: "web", Language: "JavaScript", Ecosystem: tc.ecosystem, Workspaces: []string{"."},
			Tool: model.Tool{Name: tc.tool}, Status: "audited", Lockfile: &model.File{Path: tc.lock, SHA256: sum}}
		if got := safeProject(p); got != tc.safe {
			t.Errorf("%s %s %s: safe %v, want %v", tc.ecosystem, tc.tool, tc.lock, got, tc.safe)
		}
	}
}
