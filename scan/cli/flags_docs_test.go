package cli

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/docblock"
)

var updateFlagList = flag.Bool("update", false, "rewrite the generated flag list of docs/scan/running-scans.md")

const (
	flagListCommand = "go test ./scan/cli -run TestGeneratedFlags -update"
	flagListPage    = "../../docs/scan/running-scans.md"
)

type helpFlag struct{ name, value, usage string }

// helpFlags reads the flags that scan -h prints, in its order.
func helpFlags(t *testing.T) []helpFlag {
	t.Helper()
	t.Setenv("SCAN_FINDINGS_DIR", "") // a local default would show in the help
	var stderr bytes.Buffer
	if code := run([]string{"-h"}, io.Discard, &stderr); code != exitUsage {
		t.Fatalf("scan -h exited %d", code)
	}
	var out []helpFlag
	for line := range strings.SplitSeq(stderr.String(), "\n") {
		switch {
		case strings.HasPrefix(line, "  -"):
			name, value, _ := strings.Cut(strings.TrimPrefix(line, "  -"), " ")
			out = append(out, helpFlag{name: name, value: value})
		case strings.HasPrefix(line, "    \t") && len(out) > 0:
			last := &out[len(out)-1]
			last.usage = strings.TrimSpace(last.usage + " " + strings.TrimPrefix(line, "    \t"))
		}
	}
	return out
}

// TestGeneratedFlags keeps the flag list of the running-scans page equal to
// what scan -h prints. The hidden test flag stays out. -update rewrites it.
func TestGeneratedFlags(t *testing.T) {
	flags := helpFlags(t)
	if len(flags) == 0 {
		t.Fatal("scan -h printed no flags")
	}
	var b strings.Builder
	b.WriteString("| Flag | Value | Meaning |\n|---|---|---|\n")
	for _, f := range flags {
		if f.name == hiddenJudgeLimitFlag {
			t.Fatalf("scan -h prints the hidden flag --%s", f.name)
		}
		value := "—"
		if f.value != "" {
			value = "`" + f.value + "`"
		}
		fmt.Fprintf(&b, "| `--%s` | %s | %s |\n", f.name, value, docblock.Cell(f.usage))
	}
	if err := docblock.Sync(flagListPage, "scan-flags", flagListCommand, b.String(), *updateFlagList); err != nil {
		t.Fatal(err)
	}
}
