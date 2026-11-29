package cli

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/run"
)

var gitSHA = regexp.MustCompile(`^[a-fA-F0-9]{40}([a-fA-F0-9]{24})?$`)

func targetRevision(root string) string {
	git := filepath.Join(root, ".git")
	stat, err := os.Lstat(git)
	if err != nil {
		return ""
	}
	if !stat.IsDir() {
		pointer := readLine(git)
		path, ok := strings.CutPrefix(pointer, "gitdir: ")
		if !ok || path == "" {
			return ""
		}
		git = resolveRelative(root, path)
	}
	head := readLine(filepath.Join(git, "HEAD"))
	if gitSHA.MatchString(head) {
		return strings.ToLower(head)
	}
	ref, ok := strings.CutPrefix(head, "ref: ")
	if !ok || !strings.HasPrefix(ref, "refs/") || !safeRelative(ref) {
		return ""
	}
	common := git
	if pointer := readLine(filepath.Join(git, "commondir")); pointer != "" {
		common = resolveRelative(git, pointer)
	}
	for _, dir := range []string{git, common} {
		if sha := readLine(filepath.Join(dir, ref)); gitSHA.MatchString(sha) {
			return strings.ToLower(sha)
		}
	}
	file, err := os.Open(filepath.Join(common, "packed-refs"))
	if err != nil {
		return ""
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 2 && fields[1] == ref && gitSHA.MatchString(fields[0]) {
			return strings.ToLower(fields[0])
		}
	}
	return ""
}

func resolveRelative(base, name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(base, name)
}

func readLine(name string) string {
	data, err := run.ReadRegular(name)
	if err != nil || len(data) > 8192 {
		return ""
	}
	return strings.TrimSpace(string(data))
}
