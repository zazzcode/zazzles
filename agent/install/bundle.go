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
	ecosystemsDir     = "references/ecosystems"
	setupPath         = ".zazzles/SETUP.md"
	separateSetupPath = ".zazzles/REMEDIATION.md"
)

const setupGuide = `# Remediation setup

Start here for every audit, scan and repair in this project.

1. Read the [remediation guide](docs/remediation/SKILL.md) before you run anything. It
   holds the rules, what your request permits and the
   [order of a run](docs/remediation/SKILL.md#the-order-of-a-run).
2. Do [step 0, prepare the project's text](docs/remediation/references/prepare-text.md),
   also when the request does not mention it. It completes onboarding, which begins with a pull
   request of its own for the installation. Do not run Audit or a scan before the work
   record in ` + "`.zazzles/runs/`" + ` shows its result.
3. [Run Audit](docs/remediation/references/dependencies.md#run-audit) from the root of the
   repository. That section also says what to do when a package tool is missing, and how to
   save the plan in the project.

%[1]ssh
./.zazzles/bin/audit tools
./.zazzles/bin/audit run --target . --out .zazzles/runs/audit-before \
  --publisher-advisories --scope all --remediation-facts --package-freshness --no-input
%[1]s

4. Remediate from that saved folder in the order of the guide: [working tests](docs/remediation/references/tests.md),
   unused packages, then the pull requests of the [saved plan](docs/remediation/references/dependencies.md#apply-a-plan-row)
   in its order. The plan also says where an upgrade of an [end-of-life runtime](docs/remediation/references/runtimes.md) stands.
5. Open a [draft pull request](docs/remediation/references/stack.md#publish-and-maintain)
   for each unit as soon as it is ready for review. Only the owner marks a draft ready
   or merges it.

The team's own rules are in [standards](standards/README.md), and larger designs in
[specs](specs/README.md).

## Refresh

To refresh this bundle, set ZAZZLES_INSTALLER in your shell to the absolute
path of agent/install/install.sh in the trusted Zazzles checkout. Run this
command from the application directory that contains this .zazzles folder.

%[1]ssh
"${ZAZZLES_INSTALLER:?Set ZAZZLES_INSTALLER to the trusted installer path}" install%[2]s --target .
%[1]s
`

var (
	tools = []string{"audit", "remediate"}
	// The only directories below references. Each holds cards and nothing deeper.
	cardDirs      = []string{strategiesDir, ecosystemsDir}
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
	setup := fmt.Sprintf(setupGuide, "```", flag)
	b.add(name, []byte(setup), 0o644)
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
	for _, dir := range append([]string{"references"}, cardDirs...) {
		entries, err := os.ReadDir(filepath.Join(assetDir, filepath.FromSlash(dir)))
		if errors.Is(err, fs.ErrNotExist) && dir != "references" {
			continue
		}
		if err != nil {
			return err
		}
		for _, entry := range entries {
			name := path.Join(dir, entry.Name())
			if slices.Contains(cardDirs, name) && entry.Type() == fs.ModeDir {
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
	_, normal := r.Files[setupPath]
	_, separate := r.Files[separateSetupPath]
	if normal == separate {
		return fmt.Errorf("expected exactly one managed setup guide")
	}
	for _, name := range append(executables(), skillDir+"/SKILL.md", guidesDir+"/SKILL.md") {
		if _, ok := r.Files[name]; !ok {
			return fmt.Errorf("missing managed file %s", name)
		}
	}
	hasReference := false
	for _, name := range slices.Sorted(maps.Keys(r.Files)) {
		if strings.HasPrefix(name, skillDir+"/references/") {
			hasReference = true
		}
		file := r.Files[name]
		want, paired, err := managedFile(name)
		if err != nil {
			return err
		}
		if !knownDigest(file.Digest) || file.Mode != want {
			return fmt.Errorf("invalid contents or mode for %s", name)
		}
		if paired != "" && r.Files[paired] != file {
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
	case name == setupPath || name == separateSetupPath:
		return 0o644, "", nil
	}
	for _, dirs := range [][2]string{{skillDir, guidesDir}, {guidesDir, skillDir}} {
		card, inGuide := strings.CutPrefix(name, dirs[0]+"/")
		ref, inRefs := strings.CutPrefix(card, "references/")
		if dir, file := path.Split(card); slices.Contains(cardDirs, strings.TrimSuffix(dir, "/")) {
			ref = file
		}
		if inGuide && (card == "SKILL.md" || inRefs && referenceName.MatchString(ref)) {
			return 0o644, path.Join(dirs[1], card), nil
		}
	}
	return 0, "", fmt.Errorf("path %q is outside the bundle allowlist", name)
}
