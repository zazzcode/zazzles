package intake

import (
	"encoding/json"
	"fmt"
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
	// yarnlock.CommandLines, a yarnPath (or Yarn 1 yarn-path) names another major or no
	// version, a Yarn settings file cannot be read, or intake did not read the committed files.
	yarnLineUnconfirmed = "yarn_line_unconfirmed"
	// yarnZeroInstalls: the project installs from committed archives or generated Plug'n'Play
	// code (.pnp.cjs, a file under .yarn/cache/, or a .yarnrc yarn-offline-mirror), which a
	// plan without a design may not change (D-12).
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

// yarnGate admits a Yarn project ("") when its line is confirmed, any yarnPath or yarn-path
// names a release of that major, and it is not a zero-install or offline-mirror project.
func (s *committedSnapshot) yarnGate(p Project) (string, error) {
	lockData, err := s.committedFile(path.Join(p.Dir, yarnLock))
	if err != nil || lockData == nil {
		return "", fmt.Errorf("committed yarn.lock cannot be read")
	}
	if digest(lockData) != p.ExpectedLockSHA256 {
		return "", fmt.Errorf("committed yarn.lock differs from the pinned lock")
	}
	manifest, err := s.committedFile(path.Join(p.Dir, "package.json"))
	if err != nil || manifest == nil {
		return "", fmt.Errorf("committed package.json cannot be read")
	}
	var m nodeManifest
	lock, lockErr := yarnlock.Read(lockData)
	if json.Unmarshal(manifest, &m) != nil || lockErr != nil {
		return yarnLineUnconfirmed, nil
	}
	line := yarnlock.Line(lock, m.Manager)
	if !slices.Contains(yarnlock.CommandLines, line) {
		return yarnLineUnconfirmed, nil
	}
	settings, err := s.yarnSettings(p.Dir)
	if err != nil {
		return "", err
	}
	for _, release := range []setting{settings.yarnPath, settings.yarnPathV1} {
		if !release.set {
			continue
		}
		version, ok := yarnlock.ReleaseVersion(release.value)
		if !ok || release.value == "" || !strings.HasPrefix(version, strconv.Itoa(line)+".") {
			return yarnLineUnconfirmed, nil
		}
	}
	if settings.unreadable {
		return yarnLineUnconfirmed, nil
	}
	if _, pnp := s.objects[path.Join(p.Dir, ".pnp.cjs")]; pnp || settings.offlineMirror {
		return yarnZeroInstalls, nil
	}
	cache := path.Join(p.Dir, ".yarn", "cache") + "/"
	for name, object := range s.objects {
		if strings.HasPrefix(name, cache) && object.kind == "blob" {
			return yarnZeroInstalls, nil
		}
	}
	return "", nil
}

// setting is one value of a Yarn settings file: set when the nearest file that names the key
// does, with its text.
type setting struct {
	value string
	set   bool
}

// yarnSettingsRead is what the gate reads from the committed Yarn settings files of a project
// directory and its ancestors, the files Yarn reads upward: the nearest yarnPath of a
// .yarnrc.yml, the nearest yarn-path of a .yarnrc, and whether any .yarnrc sets
// yarn-offline-mirror. unreadable marks a settings file that could not be read.
type yarnSettingsRead struct {
	yarnPath, yarnPathV1 setting
	offlineMirror        bool
	unreadable           bool
}

func (s *committedSnapshot) yarnSettings(dir string) (yarnSettingsRead, error) {
	var out yarnSettingsRead
	for current := dir; ; current = path.Dir(current) {
		berry, err := s.committedFile(path.Join(current, ".yarnrc.yml"))
		if err != nil {
			return out, err
		}
		if berry != nil && !out.yarnPath.set {
			var doc struct {
				YarnPath yaml.Node `yaml:"yarnPath"`
			}
			switch {
			case yaml.Unmarshal(berry, &doc) != nil:
				out.unreadable = true
			case doc.YarnPath.Kind != 0:
				out.yarnPath.set = true
				if doc.YarnPath.Kind == yaml.ScalarNode && doc.YarnPath.Tag == "!!str" {
					out.yarnPath.value = doc.YarnPath.Value
				}
			}
		}
		v1, err := s.committedFile(path.Join(current, ".yarnrc"))
		if err != nil {
			return out, err
		}
		if v1 != nil {
			if value, set := yarnrcValue(v1, "yarn-path"); set && !out.yarnPathV1.set {
				out.yarnPathV1 = setting{value: value, set: true}
			}
			if _, set := yarnrcValue(v1, "yarn-offline-mirror"); set {
				out.offlineMirror = true
			}
		}
		if current == "." {
			return out, nil
		}
	}
}

// committedFile reads a committed regular file by its path in the tree, nil when there is none.
func (s *committedSnapshot) committedFile(name string) ([]byte, error) {
	object, exists := s.objects[name]
	if !exists {
		return nil, nil
	}
	if object.kind != "blob" || (object.mode != "100644" && object.mode != "100755") {
		return nil, fmt.Errorf("committed Yarn input %q is not a regular blob", name)
	}
	blob, err := s.blob(object.id, 1<<20)
	if err != nil {
		return nil, fmt.Errorf("read committed Yarn input %q: %w", name, err)
	}
	return blob.data, nil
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
