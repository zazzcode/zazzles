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
	git, common := run.GitFolders(root)
	if git == "" {
		return ""
	}
	head := run.ReadLine(filepath.Join(git, "HEAD"))
	if gitSHA.MatchString(head) {
		return strings.ToLower(head)
	}
	ref, ok := strings.CutPrefix(head, "ref: ")
	if !ok || !strings.HasPrefix(ref, "refs/") || !safeRelative(ref) {
		return ""
	}
	for _, dir := range []string{git, common} {
		if sha := run.ReadLine(filepath.Join(dir, ref)); gitSHA.MatchString(sha) {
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
