package codescan

import "bytes"

func bind(req Request, c capture) string {
	m := c.manifest
	if m == nil || m.Target == nil || m.Scope == nil || m.Coverage == nil {
		return "profile_incomplete"
	}
	p := c.pins()
	if req.FindingsSHA256 != p.FindingsSHA256 || req.ManifestSHA256 != str(p.ManifestSHA256) ||
		req.ScannerSHA256 != str(p.ScannerSHA256) || req.ScopeSHA256 != str(p.ScopeSHA256) ||
		req.InputsSHA256 != str(p.InputsSHA256) || req.RepositoryID != str(p.RepositoryID) {
		return "pin_mismatch"
	}
	if req.Revision != str(p.Revision) || req.Tree != str(p.Tree) {
		return "unbound_tree"
	}
	a, err := canonical(m.Scope.Applied)
	if err != nil {
		return "scope_unknown"
	}
	b, err := canonical(req.ExpectedScope)
	if err != nil || !bytes.Equal(a, b) {
		return "scope_unknown"
	}
	if m.Target.Worktree != "clean" {
		return "inputs_changed"
	}
	return verifyGit(req, *m.Target)
}
