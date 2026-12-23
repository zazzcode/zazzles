package cli

import (
	"strings"
	"testing"
)

func TestHelp(t *testing.T) {
	parallel(t)
	commands := []string{"run", "ingest", "enrich", "report", "query", "compare", "tools", "version"}
	for _, arg := range []string{"help", "-h", "--help"} {
		got := expect(t, 0, testEnv(), arg)
		for _, command := range commands {
			if strings.Count(got.stdout, "\n  "+command+" ") != 1 {
				t.Errorf("audit %s has no single line for %s:\n%s", arg, command, got.stdout)
			}
		}
		if got.stderr != "" {
			t.Errorf("audit %s writes to standard error: %s", arg, got.stderr)
		}
	}
	for _, command := range commands {
		got := expect(t, 0, testEnv(), command, "--help")
		if !strings.Contains(strings.ToLower(got.stdout), "usage") || strings.Contains(got.stdout, `"error"`) || got.stderr != "" {
			t.Errorf("audit %s --help: %+v", command, got)
		}
	}
	for _, args := range [][]string{{"query", "--help"}, {"query", "deps", "--help"}} {
		if got := expect(t, 0, testEnv(), args...); !strings.HasPrefix(got.stdout, "usage: audit query <summary|") || strings.Contains(got.stdout, "{") {
			t.Errorf("audit %v: %s", args, got.stdout)
		}
	}
	expect(t, 2, testEnv(), "unknown", "--help")
	expect(t, 2, testEnv(), "query", "unknown")
}
