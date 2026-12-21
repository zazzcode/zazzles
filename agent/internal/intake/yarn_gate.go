package intake

import (
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/internal/yarnlock"
	"gopkg.in/yaml.v3"
)

// The reasons that hold a Yarn project's recommendations (Audit 22 D-11). The first is always
// yarnCommandsUnverified; the second says why.
const (
	yarnCommandsUnverified = "yarn_commands_unverified"
	// yarnLineUnconfirmed: the Yarn that runs is not known, or its major has no confirmed
	// commands: the line from yarn.lock and the packageManager pin is 0 or not in
	// yarnlock.CommandLines, a yarnPath (or Yarn 1 yarn-path) names another major, no version
	// or no committed file in the tree, a manifest or Yarn settings file cannot be read, or
	// intake did not read the committed files.
	yarnLineUnconfirmed = "yarn_line_unconfirmed"
	// yarnZeroInstalls: the project installs from committed archives or generated Plug'n'Play
	// code, which a plan without a design may not change (D-12): .pnp.cjs, anything committed
	// where cacheFolder, pnpDataPath, pnpUnpluggedFolder or virtualFolder points (by default
	// .yarn/cache and its siblings), such a setting outside the tree, or a .yarnrc or .npmrc
	// yarn-offline-mirror.
	yarnZeroInstalls = "yarn_zero_installs"
)

// InspectCommitted is Inspect with each Yarn project's admission read from the committed files
// of the request's revision in repository (Audit 22 D-11). The revision's tree must be the
// request's, and each Yarn project's committed yarn.lock its pinned lock. Inspect alone cannot
// read those files, so it holds every Yarn project with yarn_line_unconfirmed.
func InspectCommitted(repository string, request Request) (Result, error) {
	if !slices.ContainsFunc(request.Projects, func(p Project) bool { return p.Ecosystem == "yarn" }) {
		return Inspect(request)
	}
	gates, err := newSnapshot(repository).yarnGates(request)
	if err != nil {
		return Result{Revision: request.Revision, Tree: request.Tree, Keys: []string{}, Reasons: []string{},
			Coverage: []Coverage{}, Associations: []Association{}, Strategy: []Strategy{}}, err
	}
	return inspect(request, gates)
}

// yarnHolds maps each held Yarn project of the inventory to its second reason. A Yarn project
// gates does not name is held with yarn_line_unconfirmed: its committed files were not read.
func yarnHolds(projects map[string]Project, gates map[string]string) map[string]string {
	held := map[string]string{}
	for id, p := range projects {
		if p.Ecosystem != "yarn" {
			continue
		}
		reason, read := gates[id]
		if !read {
			reason = yarnLineUnconfirmed
		}
		if reason != "" {
			held[id] = reason
		}
	}
	return held
}

// yarnGates reads, at the request's revision, the second reason that holds each Yarn project,
// "" for one admitted.
func (s *committedSnapshot) yarnGates(request Request) (map[string]string, error) {
	tree, list, err := s.revisionTree(request.Revision)
	if err != nil {
		return nil, err
	}
	if tree != request.Tree {
		return nil, fmt.Errorf("requested tree differs from the committed revision")
	}
	if err := s.indexTree(list); err != nil {
		return nil, err
	}
	gates := map[string]string{}
	for _, p := range request.Projects {
		if p.Ecosystem != "yarn" {
			continue
		}
		if !relativePath(p.Dir) {
			return nil, fmt.Errorf("invalid expected project identity %q", p.ID)
		}
		reason, err := s.yarnGate(p)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.ID, err)
		}
		gates[p.ID] = reason
	}
	return gates, nil
}

// settingsLimit bounds a Yarn settings file or manifest the gate reads. A larger one holds its
// project with yarn_line_unconfirmed; it does not fail the inspection.
const settingsLimit = 1 << 20

// yarnFolders are the Yarn settings that name committed install state, with the default each
// takes in the project directory: the package cache, the Plug'n'Play data file, unplugged
// packages and virtual packages. Any of them committed makes a zero-install project.
var yarnFolders = map[string]string{
	"cacheFolder": ".yarn/cache", "pnpDataPath": ".pnp.data.json",
	"pnpUnpluggedFolder": ".yarn/unplugged", "virtualFolder": ".yarn/__virtual__",
}

// AdmittedYarnLocks lists the yarn.lock of each Yarn project of request that the gate admits,
// read from the committed files of the request's revision in repository (Audit 22 D-12). A plan
// without a design may change only these yarn.lock files. It reads nothing for a request with no
// Yarn project.
func AdmittedYarnLocks(repository string, request Request) ([]string, error) {
	if !slices.ContainsFunc(request.Projects, func(p Project) bool { return p.Ecosystem == "yarn" }) {
		return nil, nil
	}
	gates, err := newSnapshot(repository).yarnGates(request)
	if err != nil {
		return nil, err
	}
	var admitted []string
	for _, p := range request.Projects {
		if reason, read := gates[p.ID]; p.Ecosystem == "yarn" && read && reason == "" {
			admitted = append(admitted, path.Join(p.Dir, yarnLock))
		}
	}
	return admitted, nil
}

// yarnGate admits a Yarn project ("") when its line is confirmed, every yarnPath or yarn-path
// that applies names a committed release of that major, and nothing shows a zero-install or
// offline-mirror project. Settings apply from the project directory and its ancestors, and from
// each member's own directory: a hold from any of them holds the project. A settings file or
// manifest that cannot be read holds only this project; a yarn.lock that is not the pinned lock
// fails the inspection.
func (s *committedSnapshot) yarnGate(p Project) (string, error) {
	lockData, err := s.committedFile(path.Join(p.Dir, yarnLock), largeLimit)
	if err != nil || lockData == nil {
		return "", fmt.Errorf("committed yarn.lock cannot be read")
	}
	if digest(lockData) != p.ExpectedLockSHA256 {
		return "", fmt.Errorf("committed yarn.lock differs from the pinned lock")
	}
	manifest, err := s.committedFile(path.Join(p.Dir, "package.json"), settingsLimit)
	var m nodeManifest
	lock, lockErr := yarnlock.Read(lockData)
	if err != nil || manifest == nil || json.Unmarshal(manifest, &m) != nil || lockErr != nil {
		return yarnLineUnconfirmed, nil
	}
	line := yarnlock.Line(lock, m.Manager)
	if !slices.Contains(yarnlock.CommandLines, line) {
		return yarnLineUnconfirmed, nil
	}
	scopes := [][]string{nil}
	for dir := p.Dir; ; dir = path.Dir(dir) {
		scopes[0] = append(scopes[0], dir)
		if dir == "." {
			break
		}
	}
	for _, member := range p.Members {
		if member != "." {
			scopes = append(scopes, []string{path.Join(p.Dir, member)})
		}
	}
	zero := false
	for i, dirs := range scopes {
		settings := s.yarnSettings(dirs)
		if settings.unreadable || !s.releaseMatches(settings.yarnPath, line) || !s.releaseMatches(settings.yarnPathV1, line) {
			return yarnLineUnconfirmed, nil
		}
		zero = zero || s.zeroInstalls(dirs[0], settings, i == 0)
	}
	if zero {
		return yarnZeroInstalls, nil
	}
	return "", nil
}

// releaseMatches reports whether a yarnPath or yarn-path that is set names a release of line
// and resolves, from the settings file's directory, to a committed regular file in the tree.
func (s *committedSnapshot) releaseMatches(release setting, line int) bool {
	if !release.set {
		return true
	}
	version, ok := yarnlock.ReleaseVersion(release.value)
	if !ok || !strings.HasPrefix(version, strconv.Itoa(line)+".") {
		return false
	}
	name, ok := resolveSetting(release.dir, release.value)
	object, exists := s.objects[name]
	return ok && exists && object.kind == "blob" && (object.mode == "100644" || object.mode == "100755")
}

// zeroInstalls reports whether settings show install state committed with the project: an
// offline mirror, a folder setting that cannot be resolved inside the tree, or anything
// committed where a folder setting points. In the project directory (defaults) the folders'
// defaults and .pnp.cjs count too.
func (s *committedSnapshot) zeroInstalls(dir string, settings yarnSettingsRead, defaults bool) bool {
	if settings.offlineMirror || defaults && s.committedPresent(path.Join(dir, ".pnp.cjs")) {
		return true
	}
	for _, key := range slices.Sorted(maps.Keys(yarnFolders)) {
		target := path.Join(dir, yarnFolders[key])
		if f := settings.folders[key]; f.set {
			var ok bool
			if target, ok = resolveSetting(f.dir, f.value); !ok {
				return true
			}
		} else if !defaults {
			continue
		}
		if s.committedPresent(target) {
			return true
		}
	}
	return false
}

// committedPresent reports whether the tree holds anything at name: an entry there, or a file or
// symlink in place of one of its parent directories.
func (s *committedSnapshot) committedPresent(name string) bool {
	for prefix := name; prefix != "." && prefix != "/"; prefix = path.Dir(prefix) {
		if object, exists := s.objects[prefix]; exists && (prefix == name || object.kind != "tree") {
			return true
		}
	}
	return false
}

// resolveSetting resolves a path setting against the directory of the settings file that sets
// it. It fails for a value that is empty, absolute, home-relative, interpolated or a drive or
// URL, and for one that leaves the tree or names its root.
func resolveSetting(dir, value string) (string, bool) {
	if value == "" || path.IsAbs(value) || strings.HasPrefix(value, "~") || strings.ContainsAny(value, "$\\:\x00") {
		return "", false
	}
	name := path.Join(dir, value)
	if name == "." || name == ".." || strings.HasPrefix(name, "../") {
		return "", false
	}
	return name, true
}

// setting is one value of a Yarn settings file: set when the nearest file that names the key
// does, with its text ("" when it is not a string) and the file's directory.
type setting struct {
	value, dir string
	set        bool
}

// yarnSettingsRead is what the gate reads from the committed Yarn settings files of a list of
// directories, nearest first: the nearest yarnPath and folder settings of a .yarnrc.yml, the
// nearest yarn-path of a .yarnrc, and whether any .yarnrc or .npmrc sets yarn-offline-mirror.
// unreadable marks a settings file that could not be read.
type yarnSettingsRead struct {
	yarnPath, yarnPathV1 setting
	folders              map[string]setting
	offlineMirror        bool
	unreadable           bool
}

func (s *committedSnapshot) yarnSettings(dirs []string) yarnSettingsRead {
	out := yarnSettingsRead{folders: map[string]setting{}}
	for _, dir := range dirs {
		berry, err := s.committedFile(path.Join(dir, ".yarnrc.yml"), settingsLimit)
		if err != nil {
			out.unreadable = true
		} else if berry != nil {
			out.berry(dir, berry)
		}
		for _, name := range []string{".yarnrc", ".npmrc"} {
			data, err := s.committedFile(path.Join(dir, name), settingsLimit)
			if err != nil {
				out.unreadable = true
				continue
			}
			if _, set := yarnrcValue(data, "yarn-offline-mirror"); set || npmrcSet(data, "yarn-offline-mirror") {
				out.offlineMirror = true
			}
			if value, set := yarnrcValue(data, "yarn-path"); set && name == ".yarnrc" && !out.yarnPathV1.set {
				out.yarnPathV1 = setting{value: value, dir: dir, set: true}
			}
		}
	}
	return out
}

// berry reads the settings of one .yarnrc.yml in dir that no nearer file set.
func (out *yarnSettingsRead) berry(dir string, data []byte) {
	var doc struct {
		YarnPath           yaml.Node `yaml:"yarnPath"`
		CacheFolder        yaml.Node `yaml:"cacheFolder"`
		PnpDataPath        yaml.Node `yaml:"pnpDataPath"`
		PnpUnpluggedFolder yaml.Node `yaml:"pnpUnpluggedFolder"`
		VirtualFolder      yaml.Node `yaml:"virtualFolder"`
	}
	if yaml.Unmarshal(data, &doc) != nil {
		out.unreadable = true
		return
	}
	read := func(node yaml.Node, current setting) setting {
		if current.set || node.Kind == 0 {
			return current
		}
		value := ""
		if node.Kind == yaml.ScalarNode && node.Tag == "!!str" {
			value = node.Value
		}
		return setting{value: value, dir: dir, set: true}
	}
	out.yarnPath = read(doc.YarnPath, out.yarnPath)
	for key, node := range map[string]yaml.Node{"cacheFolder": doc.CacheFolder, "pnpDataPath": doc.PnpDataPath,
		"pnpUnpluggedFolder": doc.PnpUnpluggedFolder, "virtualFolder": doc.VirtualFolder} {
		out.folders[key] = read(node, out.folders[key])
	}
}

// committedFile reads a committed regular file of at most limit bytes by its path in the tree,
// nil when there is none.
func (s *committedSnapshot) committedFile(name string, limit int) ([]byte, error) {
	object, exists := s.objects[name]
	if !exists {
		return nil, nil
	}
	if object.kind != "blob" || (object.mode != "100644" && object.mode != "100755") {
		return nil, fmt.Errorf("committed Yarn input %q is not a regular blob", name)
	}
	blob, err := s.blob(object.id, limit)
	if err != nil {
		return nil, fmt.Errorf("read committed Yarn input %q: %w", name, err)
	}
	return blob.data, nil
}

// npmrcSet reports whether an .npmrc, an ini file of key=value lines with # or ; comments, sets
// key.
func npmrcSet(data []byte, key string) bool {
	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if name, _, found := strings.Cut(line, "="); found && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, ";") &&
			strings.TrimSpace(name) == key {
			return true
		}
	}
	return false
}

// yarnrcValue is the value of key in a Yarn 1 .yarnrc: lines of a key and a value separated by
// spaces, either quoted, with # comments. The last line that names the key wins, as Yarn reads
// the file.
func yarnrcValue(data []byte, key string) (value string, set bool) {
	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, rest := yarnrcToken(line)
		if strings.TrimSuffix(name, ":") != key {
			continue
		}
		value, _ = yarnrcToken(strings.TrimSpace(rest))
		set = true
	}
	return value, set
}

// yarnrcToken splits the first token from a .yarnrc line: a quoted string, unquoted, or the
// text up to the first space or tab.
func yarnrcToken(line string) (token, rest string) {
	if strings.HasPrefix(line, `"`) {
		if quoted, err := strconv.QuotedPrefix(line); err == nil {
			unquoted, _ := strconv.Unquote(quoted)
			return unquoted, line[len(quoted):]
		}
	}
	if i := strings.IndexAny(line, " \t"); i >= 0 {
		return line[:i], line[i+1:]
	}
	return line, ""
}
