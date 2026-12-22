package main

import (
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

const (
	binDir            = ".zazzles/bin"
	skillDir          = ".agents/skills/remediate"
	guidesDir         = ".zazzles/docs/remediation"
	builderSkill      = ".agents/skills/zazzles-spec-builder/SKILL.md"
	builderGuide      = guidesDir + "/spec-builder.md"
	strategiesDir     = "references/strategies"
	setupPath         = ".zazzles/SETUP.md"
	separateSetupPath = ".zazzles/REMEDIATION.md"
)

const setupGuide = `# Remediation setup

From the repository root, open the [local remediation guide](docs/remediation/SKILL.md)
and follow the references for your task. For complex repairs, use the
[remediation spec builder](docs/remediation/spec-builder.md) with the
[specification guide](specs/README.md) and [index](specs/specs-index.md).
For project settings and standards, read the [policy guide](docs/remediation/references/project-settings.md).
Start with the [runtime check](docs/remediation/references/runtimes.md).
Address end-of-life runtimes before selecting package upgrades.
Plan small review units before implementing; slicing a finished branch is a
last resort. After independent review, pin the design in this repository and
implement, test and publish within your grant. The draft PR is the owner review gate.
No prior owner approval is needed for an authorized proposal unless explicit
target rules require it. Preserve signed decision gates and required human
reviews. Leave merging to authorized humans.

Keep each PR in draft through independent agent review, fixes and re-review.
Require a passing review on the final head. Only the owner, once satisfied,
can mark the PR ready.

Run the target-local tools from the repository root. They are built for one
computer and stay out of Git. In a fresh clone %[3]s does not exist: run
the install command below first. Run it again after Git brings other framework files.

%[1]ssh
./.zazzles/bin/remediate --help
./.zazzles/bin/audit version
%[1]s

To install or refresh this bundle, set ZAZZLES_INSTALLER in your shell to the absolute
path of agent/install/install.sh in the trusted Zazzles checkout. Run this
command from the application directory that contains this .zazzles folder.

%[1]ssh
"${ZAZZLES_INSTALLER:?Set ZAZZLES_INSTALLER to the trusted installer path}" install%[2]s --target .
%[1]s

Commit %[4]s with the installed guides. The installer needs it to
recognize them in a clone. Do not edit that file or the installed guides.
`

var (
	tools         = []string{"audit", "remediate"}
	referenceName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*\.md$`)
	//go:embed launcher.sh
	launcher string
)

type buildFunc func(source, tool string) ([]byte, error)

type bundle struct {
	release *release
	blobs   map[string][]byte
}

type release struct {
	ID          string                 `json:"bundle_sha256"`
	Executables []string               `json:"executables"`
	Files       map[string]fingerprint `json:"files"`
}

func build(source, tool string) ([]byte, error) {
	scratch, err := os.MkdirTemp("", "zazzles-build-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(scratch)
	output := filepath.Join(scratch, tool)
	cmdDir := "./agent/cmd/remediate"
	if tool == "audit" {
		cmdDir = "./audit/cmd/audit"
	}
	cmd := exec.Command("go", "build", "-trimpath", "-o", output, cmdDir)
	cmd.Dir = source
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOFLAGS=", "GOWORK=off", "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH)
	if combined, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("build %s: %w\n%s", tool, err, combined)
	}
	return os.ReadFile(output)
}

func capture(source, targetDir string, compile buildFunc, separate bool) (bundle, error) {
	var b bundle
	abs, err := filepath.Abs(source)
	if err != nil {
		return b, err
	}
	if strings.ContainsAny(abs+targetDir, "\r\n") {
		return b, fmt.Errorf("the source and target paths must not contain line breaks")
	}
	b = bundle{release: &release{Executables: executables(), Files: map[string]fingerprint{}}, blobs: map[string][]byte{}}
	if err := b.addGuides(filepath.Join(abs, "agent", "assets", "remediate")); err != nil {
		return bundle{}, err
	}
	flag, name := "", setupPath
	if separate {
		name = separateSetupPath
		flag = " --separate-setup"
	}
	setup := fmt.Sprintf(setupGuide, "```", flag, "`"+binDir+"/`", "`"+recordPath+"`")
	b.add(name, []byte(setup), 0o644)
	record, err := encodeState(newRecord(b.release.Files))
	if err != nil {
		return bundle{}, err
	}
	b.add(recordPath, record, 0o644)
	for _, tool := range tools {
		payload, err := compile(abs, tool)
		if err != nil {
			return bundle{}, err
		}
		if len(payload) == 0 {
			return bundle{}, fmt.Errorf("%s build returned an empty executable", tool)
		}
		private := path.Join(binDir, "."+tool)
		b.add(private, payload, 0o700)
		wrapper := strings.NewReplacer("@TOOL@", tool, "@SHA256@", b.release.Files[private].Digest).Replace(launcher)
		b.add(path.Join(binDir, tool), []byte(wrapper), 0o700)
	}
	b.release.ID = b.release.fileID()
	return b, b.release.validate()
}

func (b bundle) add(name string, content []byte, mode fs.FileMode) {
	hash := digest(content)
	b.release.Files[name] = fingerprint{Digest: hash, Mode: mode}
	b.blobs[hash] = content
}

func (b bundle) addGuides(assetDir string) error {
	builder := filepath.Join(filepath.Dir(assetDir), "zazzles-spec-builder")
	for _, dir := range []string{filepath.Dir(filepath.Dir(assetDir)), filepath.Dir(assetDir), assetDir, filepath.Join(assetDir, "references"), builder} {
		info, err := os.Lstat(dir)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("%s must be a real directory", dir)
		}
	}
	cards := []string{"SKILL.md"}
	for _, dir := range []string{"references", strategiesDir} {
		entries, err := os.ReadDir(filepath.Join(assetDir, filepath.FromSlash(dir)))
		if errors.Is(err, fs.ErrNotExist) && dir == strategiesDir {
			break
		}
		if err != nil {
			return err
		}
		for _, entry := range entries {
			name := path.Join(dir, entry.Name())
			// One directory of strategy cards is the only place below references.
			if name == strategiesDir && entry.Type() == fs.ModeDir {
				continue
			}
			if !entry.Type().IsRegular() || !referenceName.MatchString(entry.Name()) {
				return fmt.Errorf("invalid remediation reference %q", name)
			}
			cards = append(cards, name)
		}
	}
	for _, card := range cards {
		if err := b.addGuide(filepath.Join(assetDir, card), path.Join(skillDir, card), path.Join(guidesDir, card)); err != nil {
			return err
		}
	}
	return b.addGuide(filepath.Join(builder, "SKILL.md"), builderSkill, builderGuide)
}

func (b bundle) addGuide(file, skill, guide string) error {
	info, err := os.Lstat(file)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s must be a regular guide", file)
	}
	body, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	b.add(skill, body, 0o644)
	b.add(guide, body, 0o644)
	return nil
}

func executables() []string {
	var result []string
	for _, tool := range tools {
		result = append(result, path.Join(binDir, "."+tool), path.Join(binDir, tool))
	}
	slices.Sort(result)
	return result
}

func knownDigest(value string) bool {
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == 32 && value == strings.ToLower(value)
}

func (r *release) fileID() string {
	encoded, err := json.Marshal(r.Files)
	if err != nil {
		panic(err)
	}
	return digest(encoded)
}

func (r *release) validate() error {
	if r == nil {
		return nil
	}
	if r.ID != r.fileID() || !slices.Equal(r.Executables, executables()) {
		return fmt.Errorf("invalid bundle ID or executable allowlist")
	}
	for _, name := range executables() {
		if _, ok := r.Files[name]; !ok {
			return fmt.Errorf("missing managed file %s", name)
		}
	}
	return validateFiles(r.Files)
}

// validateFiles checks the paths, digests, modes and guide copies of a bundle.
func validateFiles(files map[string]fingerprint) error {
	_, normal := files[setupPath]
	_, separate := files[separateSetupPath]
	if normal == separate {
		return fmt.Errorf("expected exactly one managed setup guide")
	}
	for _, name := range []string{skillDir + "/SKILL.md", guidesDir + "/SKILL.md"} {
		if _, ok := files[name]; !ok {
			return fmt.Errorf("missing managed file %s", name)
		}
	}
	hasReference := false
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if strings.HasPrefix(name, skillDir+"/references/") {
			hasReference = true
		}
		file := files[name]
		want, paired, err := managedFile(name)
		if err != nil {
			return err
		}
		if !knownDigest(file.Digest) || file.Mode != want {
			return fmt.Errorf("invalid contents or mode for %s", name)
		}
		if paired != "" && files[paired] != file {
			return fmt.Errorf("guide copies differ for %s", name)
		}
	}
	if !hasReference {
		return fmt.Errorf("the bundle has no remediation references")
	}
	return nil
}

func managedFile(name string) (fs.FileMode, string, error) {
	switch {
	case slices.Contains(executables(), name):
		return 0o700, "", nil
	// Older releases lack both copies. If either is present, require its peer.
	case name == builderSkill:
		return 0o644, builderGuide, nil
	case name == builderGuide:
		return 0o644, builderSkill, nil
	// Releases before the committed record lack recordPath.
	case name == setupPath || name == separateSetupPath || name == recordPath:
		return 0o644, "", nil
	}
	for _, dirs := range [][2]string{{skillDir, guidesDir}, {guidesDir, skillDir}} {
		card, inGuide := strings.CutPrefix(name, dirs[0]+"/")
		ref, inRefs := strings.CutPrefix(card, "references/")
		if strategy, inStrategies := strings.CutPrefix(card, strategiesDir+"/"); inStrategies {
			ref = strategy
		}
		if inGuide && (card == "SKILL.md" || inRefs && referenceName.MatchString(ref)) {
			return 0o644, path.Join(dirs[1], card), nil
		}
	}
	return 0, "", fmt.Errorf("path %q is outside the bundle allowlist", name)
}
