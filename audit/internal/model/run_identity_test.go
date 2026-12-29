package model

import "testing"

// TestRunIdentityIsWhole: a saved run has the ID, the time and the state of the checkout in their forms, or none of them.
func TestRunIdentityIsWhole(t *testing.T) {
	const id, at = "0198f2a0-5c1e-7a3b-8c4d-0123456789ab", "2026-12-29T15:38:00.123Z"
	saved := func(command, id, at, state string) *RunRecord {
		options := RunOptions{Scope: "all", Ecosystems: []string{}, PackageFreshnessInclude: []string{},
			AdvisoryOptions: AdvisoryOptions{Sources: []string{"osv"}, Offline: true, MaxAge: "24h0m0s"}}
		r := &RunRecord{ID: id, GeneratedAt: at, Worktree: state, Command: command}
		if command == "" {
			step := options.AdvisoryOptions
			r.Steps = []EnrichStep{{Command: "enrich", Build: RunBuild{AuditVersion: "dev"}, Options: step, Args: step.Arguments()}}
			return r
		}
		r.Options, r.Args, r.Build = &options, options.Arguments(), &RunBuild{AuditVersion: "dev"}
		return r
	}
	for _, tc := range []struct {
		name string
		run  *RunRecord
		want bool
	}{
		{"none of the three", saved("ingest", "", "", ""), true},
		{"none of the three, enriched only", saved("", "", "", ""), true},
		{"clean", saved("ingest", id, at, WorktreeClean), true},
		{"dirty", saved("ingest", id, at, WorktreeDirty), true},
		{"no Git", saved("ingest", id, at, WorktreeNoGit), true},
		{"not known", saved("ingest", id, at, WorktreeUnknown), true},
		{"no ID", saved("ingest", "", at, WorktreeClean), false},
		{"no time", saved("ingest", id, "", WorktreeClean), false},
		{"no state", saved("ingest", id, at, ""), false},
		{"another state", saved("ingest", id, at, "spotless"), false},
		{"another form of the time", saved("ingest", id, "2026-12-29", WorktreeClean), false},
		{"capital letters", saved("ingest", "0198F2A0-5C1E-7A3B-8C4D-0123456789AB", at, WorktreeClean), false},
		{"no hyphens", saved("ingest", "0198f2a05c1e7a3b8c4d0123456789ab", at, WorktreeClean), false},
		{"version 4", saved("ingest", "0198f2a0-5c1e-4a3b-8c4d-0123456789ab", at, WorktreeClean), false},
		{"another variant", saved("ingest", "0198f2a0-5c1e-7a3b-cc4d-0123456789ab", at, WorktreeClean), false},
		{"no UUID", saved("ingest", "run-1", at, WorktreeClean), false},
		{"on a record without the command of a run", saved("", id, at, WorktreeClean), false},
	} {
		if got := tc.run.ValidFor("dev", "all", "", "offline"); got != tc.want {
			t.Errorf("%s: valid %v, want %v", tc.name, got, tc.want)
		}
	}
}
