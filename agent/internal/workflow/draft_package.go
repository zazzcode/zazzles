package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	draftPackageTimeout = 10 * time.Second
	draftGitOutputLimit = 1 << 20
)

// DraftPackageProof records local Git identities and the digests of the package and its path set.
// PayloadSHA256 covers JSON with the draft payload and both trees. PathsSHA256 covers
// the JSON path array. Both digests use paths sorted in byte order.
type DraftPackageProof struct {
	Base          string   `json:"base"`
	Head          string   `json:"head"`
	BaseTree      string   `json:"base_tree"`
	HeadTree      string   `json:"head_tree"`
	PayloadSHA256 string   `json:"payload_sha256"`
	PathsSHA256   string   `json:"paths_sha256"`
	Paths         []string `json:"paths"`
}

// VerifyDraftPackage reads committed objects from an operator-selected local repository and Git executable.
func VerifyDraftPackage(ctx context.Context, gitBinary, repository string, payload DraftPayload) (DraftPackageProof, error) {
	var proof DraftPackageProof
	ctx, cancel := context.WithTimeout(ctx, draftPackageTimeout)
	defer cancel()
	expected, ok := sortedDraftPackagePaths(payload.Files)
	if !ok {
		return proof, errors.New("draft package requires a unique set of safe file paths")
	}
	if !draftPackagePayloadText(payload) {
		return proof, errors.New("draft package requires UTF-8 payload text")
	}
	if !gitRevision(payload.Base) || !gitRevision(payload.Head) || len(payload.Base) != len(payload.Head) || payload.Base == payload.Head {
		return proof, errors.New("draft package requires distinct full base and head commit IDs")
	}
	if !filepath.IsAbs(gitBinary) || filepath.Clean(gitBinary) != gitBinary {
		return proof, errors.New("draft package requires an absolute Git executable path")
	}
	gitBinary, err := filepath.EvalSymlinks(gitBinary)
	if err != nil {
		return proof, fmt.Errorf("resolve Git executable: %w", err)
	}
	if binary, err := os.Stat(gitBinary); err != nil || !binary.Mode().IsRegular() {
		return proof, errors.New("draft package requires a regular Git executable")
	}
	if !filepath.IsAbs(repository) || filepath.Clean(repository) != repository {
		return proof, errors.New("draft package requires a physical repository root")
	}
	physical, err := filepath.EvalSymlinks(repository)
	if err != nil || physical != repository {
		return proof, errors.New("draft package requires a physical repository root")
	}
	git := draftPackageGit{binary: gitBinary, repository: repository}
	root, err := git.run(ctx, "rev-parse", "--show-toplevel")
	if err != nil {
		return proof, fmt.Errorf("read Git worktree root: %w", err)
	}
	if root != repository+"\n" {
		return proof, errors.New("draft package requires the Git worktree root")
	}
	baseTree, err := git.commitTree(ctx, payload.Base)
	if err != nil {
		return proof, fmt.Errorf("verify draft base: %w", err)
	}
	headTree, err := git.commitTree(ctx, payload.Head)
	if err != nil {
		return proof, fmt.Errorf("verify draft head: %w", err)
	}
	if _, err := git.run(ctx, "merge-base", "--is-ancestor", payload.Base, payload.Head); err != nil {
		return proof, fmt.Errorf("verify draft base is an ancestor of head: %w", err)
	}
	changed, err := git.run(ctx, "diff-tree", "--no-commit-id", "-r", "--name-only", "-z",
		"--no-renames", "--no-ext-diff", "--no-textconv", "--no-relative", "--ignore-submodules=none", "-O"+os.DevNull,
		baseTree, headTree, "--")
	if err != nil {
		return proof, fmt.Errorf("read draft changed paths: %w", err)
	}
	changed, terminated := strings.CutSuffix(changed, "\x00")
	paths, ok := sortedDraftPackagePaths(strings.Split(changed, "\x00"))
	if !terminated || !ok || !slices.Equal(paths, expected) {
		return proof, errors.New("draft changed paths differ from the safe payload path set")
	}
	proof = DraftPackageProof{Base: payload.Base, Head: payload.Head, BaseTree: baseTree, HeadTree: headTree, Paths: paths}
	proof.PayloadSHA256, proof.PathsSHA256 = proof.digests(payload)
	return proof, nil
}

func (p DraftPackageProof) matches(payload DraftPayload) bool {
	if !draftPackagePayloadText(payload) || !gitRevision(p.Base) || !gitRevision(p.Head) || !gitRevision(p.BaseTree) || !gitRevision(p.HeadTree) ||
		len(p.Base) != len(p.Head) || len(p.BaseTree) != len(p.Base) || len(p.HeadTree) != len(p.Head) ||
		p.Base == p.Head || p.Base != payload.Base || p.Head != payload.Head {
		return false
	}
	paths, ok := sortedDraftPackagePaths(payload.Files)
	if !ok || !slices.Equal(paths, p.Paths) {
		return false
	}
	payloadDigest, pathsDigest := p.digests(payload)
	return p.PayloadSHA256 == payloadDigest && p.PathsSHA256 == pathsDigest
}

func (p DraftPackageProof) digests(payload DraftPayload) (string, string) {
	payload.Files = p.Paths
	packaged, _ := json.Marshal(struct {
		Payload  DraftPayload `json:"payload"`
		BaseTree string       `json:"base_tree"`
		HeadTree string       `json:"head_tree"`
	}{payload, p.BaseTree, p.HeadTree})
	paths, _ := json.Marshal(p.Paths)
	return hash(packaged), hash(paths)
}

func draftPackagePayloadText(payload DraftPayload) bool {
	return utf8.ValidString(payload.Repository) && utf8.ValidString(payload.BaseRef) && utf8.ValidString(payload.Branch) &&
		utf8.ValidString(payload.Title) && utf8.ValidString(payload.Body)
}

func sortedDraftPackagePaths(paths []string) ([]string, bool) {
	if len(paths) == 0 {
		return nil, false
	}
	sorted := slices.Clone(paths)
	slices.Sort(sorted)
	for i, file := range sorted {
		if !safePath(file) || file == "." || !utf8.ValidString(file) || strings.ContainsFunc(file, unicode.IsControl) || (i > 0 && file == sorted[i-1]) {
			return nil, false
		}
		for component := range strings.SplitSeq(file, "/") {
			if strings.EqualFold(component, ".git") {
				return nil, false
			}
		}
	}
	return sorted, true
}

type draftPackageGit struct {
	binary, repository string
}

func (g draftPackageGit) commitTree(ctx context.Context, revision string) (string, error) {
	commit, err := g.run(ctx, "rev-parse", "--verify", "--end-of-options", revision+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("read commit object: %w", err)
	}
	if commit != revision+"\n" {
		return "", errors.New("object ID did not resolve to the exact commit")
	}
	output, err := g.run(ctx, "rev-parse", "--verify", "--end-of-options", revision+"^{tree}")
	if err != nil {
		return "", fmt.Errorf("read commit tree: %w", err)
	}
	tree, terminated := strings.CutSuffix(output, "\n")
	if !terminated || !gitRevision(tree) || len(tree) != len(revision) {
		return "", errors.New("commit tree is unavailable")
	}
	return tree, nil
}

func (g draftPackageGit) run(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, g.binary, append([]string{
		"--no-pager", "--no-optional-locks", "-c", "core.commitGraph=false", "-c", "core.fsmonitor=false",
	}, args...)...)
	cmd.Dir = g.repository
	cmd.WaitDelay = time.Second
	// Block replacement history, user config, inherited environment and all fetch protocols.
	cmd.Env = []string{
		"LC_ALL=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_NO_REPLACE_OBJECTS=1", "GIT_GRAFT_FILE=" + os.DevNull,
		"GIT_TERMINAL_PROMPT=0", "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=",
	}
	var output draftGitOutput
	cmd.Stdout = &output
	err := cmd.Run()
	if output.exceeded {
		return "", errors.New("git output exceeded the draft package limit")
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return output.buffer.String(), err
}

type draftGitOutput struct {
	buffer   bytes.Buffer
	exceeded bool
}

func (o *draftGitOutput) Write(p []byte) (int, error) {
	if len(p) > draftGitOutputLimit-o.buffer.Len() {
		o.exceeded = true
		return 0, errors.New("git output exceeded the draft package limit")
	}
	return o.buffer.Write(p)
}
