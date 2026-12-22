package run

import (
	"path/filepath"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/nodelocal"
)

// localPackages lists the directories, relative to the owner, of the local packages whose
// dependencies the owner's lockfile records: the package manager installs them from that
// lockfile, so the directory is part of the owner's project, as a workspace member is. The rule
// is nodelocal's, which the Remediation Agent's inventory shares: Yarn's followed file: and
// portal: entries and an npm v2 or v3 lockfile's linked directory with a package entry of its
// own.
//
// pnpm's importers are its members already. An owner that is not audited, a lockfile that
// cannot be read from disk and one whose fields nodelocal reads cannot be decoded list none, so
// the directory stays a project of its own. nodelocal decodes only an npm lockfile's version,
// packages, link and resolved fields: a v2 or v3 lockfile with a wrong-typed field elsewhere
// still lists its link targets, though the npm parser, which decodes every field, refuses it.
func localPackages(root string, p model.Project) []string {
	if p.Status != "" || p.Lockfile == nil {
		return nil
	}
	data, err := ReadRegular(filepath.Join(root, filepath.FromSlash(p.Lockfile.Path)))
	if err != nil {
		return nil
	}
	return nodelocal.Directories(p.Ecosystem, data)
}
