// Command mavenaudit resolves the Maven projects of a directory against Maven Central and writes
// the inventory and the scanner's input of each. It is a check of the packages of this module and
// no part of Audit.
//
//	mavenaudit <directory> <output directory>
//	mavenaudit -inventory <file> <output directory>
//
// With -inventory it resolves nothing and asks nobody: it reads the CycloneDX document that a
// build wrote.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"example.test/resolver/cmd/internal/checkout"
	"example.test/resolver/inventory"
	"example.test/resolver/maven"
	"example.test/resolver/mavenproject"
)

func main() {
	supplied := flag.String("inventory", "", "a CycloneDX `file` that the project's build wrote, read in place of a directory")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: mavenaudit <directory> <output directory>\n       mavenaudit -inventory <file> <output directory>")
		flag.PrintDefaults()
	}
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var err error
	switch {
	case *supplied != "" && flag.NArg() == 1:
		err = runSupplied(*supplied, flag.Arg(0), os.Stdout)
	case *supplied == "" && flag.NArg() == 2:
		err = run(ctx, flag.Arg(0), flag.Arg(1), maven.NewHTTPRegistry("mavenaudit-check", nil), os.Stdout)
	default:
		flag.Usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "mavenaudit:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, dir, out string, registry maven.Registry, stdout io.Writer) error {
	files, projects, err := checkout.Read(dir, out)
	if err != nil {
		return err
	}
	documents := &counter{Registry: registry, seen: map[string]bool{}}
	summary := fmt.Sprintf("%d POM files, %d projects\n", len(files), len(projects))
	for n, p := range projects {
		text, err := audit(ctx, documents, files, p, filepath.Join(out, strconv.Itoa(n+1)))
		if err != nil {
			return err
		}
		summary += fmt.Sprintf("\nproject %d: %s\n%s", n+1, p.File, text)
	}
	return writeSummary(out, summary, stdout)
}

func writeSummary(out, summary string, stdout io.Writer) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "summary.txt"), []byte(summary), 0o644); err != nil {
		return err
	}
	_, err := io.WriteString(stdout, summary)
	return err
}

// counter counts the documents that were asked for.
type counter struct {
	maven.Registry
	mu   sync.Mutex
	seen map[string]bool
}

func (c *counter) Document(ctx context.Context, path string) ([]byte, bool, error) {
	c.mu.Lock()
	c.seen[path] = true
	c.mu.Unlock()
	return c.Registry.Document(ctx, path)
}

func audit(ctx context.Context, documents *counter, files map[string][]byte, p mavenproject.Project, out string) (string, error) {
	start, before := time.Now(), len(documents.seen)
	i, outcome := mavenproject.Resolve(ctx, documents, files, p)
	text := fmt.Sprintf("  outcome: %s\n", describe(outcome))
	text += fmt.Sprintf("  documents read: %d new, %d in all\n  seconds: %.1f\n", len(documents.seen)-before, len(documents.seen), time.Since(start).Seconds())
	if !outcome.KeepsLibraries() {
		return text, nil
	}
	return text + contents(i), writeInventory(out, i)
}

func writeInventory(out string, i inventory.Inventory) error {
	data, err := inventory.Encode(i)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "inventory.json"), data, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "bom.cdx.json"), mavenproject.ScannerInput(i), 0o644)
}

func describe(o mavenproject.Outcome) string {
	names := map[mavenproject.Class]string{mavenproject.Resolved: "resolved", mavenproject.Incomplete: "failed, libraries kept",
		mavenproject.Unresolvable: "failed, no libraries", mavenproject.Unreadable: "failed, no libraries (unreadable)"}
	return strings.TrimSuffix(names[o.Class]+": "+o.Reason, ": ")
}

func contents(i inventory.Inventory) string {
	text := fmt.Sprintf("  members: %d\n", len(i.Modules))
	for _, m := range i.Modules {
		text += fmt.Sprintf("    %s (%s): %d packages\n", m.Path, m.Manifest, len(m.Packages))
	}
	text += fmt.Sprintf("  limits: %d kinds\n", len(i.Limits))
	for _, l := range i.Limits {
		text += fmt.Sprintf("    %s: %d\n", l.Kind, len(l.Subjects))
	}
	return text
}
