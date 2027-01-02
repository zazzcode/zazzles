package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

const usage = `Usage: agent/install/install.sh [install|verify|rollback|remove] (--target DIR|--detected) [--dry-run] [--separate-setup]

Use --separate-setup on install to write .zazzles/REMEDIATION.md instead of .zazzles/SETUP.md.
The default action is install. Repeat it to refresh the same bundle.
--detected uses the closest Git worktree root or the caller's current directory.
`

const nextStep = `Next: commit these files on a branch of their own and open a separate draft pull request, before any other change.
The team can then review the edits to AGENTS.md and CLAUDE.md, the skills, the strategy cards and the standards.
  git add .agents .zazzles AGENTS.md CLAUDE.md
Leave a file out that your project ignores. Then follow .zazzles/docs/remediation/SKILL.md. Its step 0 prepares the project's text and completes onboarding.`

type options struct {
	action, dir           string
	dryRun, separateSetup bool
}

func main() {
	source := os.Getenv("ZAZZLES_INSTALL_SOURCE")
	caller := os.Getenv("ZAZZLES_INSTALL_CALLER")
	if err := run(os.Args[1:], source, caller, build, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "install:", err)
		os.Exit(1)
	}
}

func arguments(args []string, caller string, out io.Writer) (options, error) {
	opt := options{action: "install"}
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		opt.action, args = args[0], args[1:]
	}
	switch opt.action {
	case "install", "verify", "rollback", "remove":
	default:
		return opt, fmt.Errorf("unknown action %q\n%s", opt.action, usage)
	}
	flags := flag.NewFlagSet("install", flag.ContinueOnError)
	flags.SetOutput(out)
	flags.Usage = func() { fmt.Fprint(out, usage) }
	flags.StringVar(&opt.dir, "target", "", "target directory")
	detected := flags.Bool("detected", false, "detect target from the current directory")
	flags.BoolVar(&opt.dryRun, "dry-run", false, "show the plan without writing files")
	flags.BoolVar(&opt.separateSetup, "separate-setup", false, "write the remediation guide alongside an existing setup guide")
	if err := flags.Parse(args); err != nil {
		return opt, err
	}
	if opt.separateSetup && opt.action != "install" || flags.NArg() != 0 || (opt.dir != "") == *detected || opt.action == "verify" && opt.dryRun {
		return opt, fmt.Errorf("invalid arguments\n%s", usage)
	}
	if caller == "" {
		var err error
		caller, err = os.Getwd()
		if err != nil {
			return opt, err
		}
	}
	if *detected {
		opt.dir = detectRoot(caller)
	} else if !filepath.IsAbs(opt.dir) {
		opt.dir = filepath.Join(caller, opt.dir)
	}
	opt.dir = filepath.Clean(opt.dir)
	return opt, nil
}

// settingsStay is said on a rollback: it restores the older tools and no file that belongs to the project.
const settingsStay = `keep .zazzles/settings.yaml: a rollback does not change it. An older tool stops with "invalid .zazzles/settings.yaml"
  at a setting that it does not know. Then take that setting out, such as audit_folder and scan_folder.
  Take out the line "reports:" or "plans:" too when no setting is left under it.
`

func detectRoot(caller string) string {
	for dir := caller; ; dir = filepath.Dir(dir) {
		info, err := os.Lstat(filepath.Join(dir, ".git"))
		if err == nil && (info.IsDir() || info.Mode().IsRegular()) {
			return dir
		}
		if dir == filepath.Dir(dir) {
			return caller
		}
	}
}

func run(args []string, source, caller string, compile buildFunc, out io.Writer) error {
	opt, err := arguments(args, caller, out)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	t, err := openTarget(opt.dir)
	if err != nil {
		return err
	}
	defer t.root.Close()
	return t.execute(opt, source, compile, out)
}

func (t target) execute(opt options, source string, compile buildFunc, out io.Writer) error {
	if _, err := t.planLayout(opt.action); err != nil {
		return err
	}
	pending, err := t.pending()
	if err != nil {
		return err
	}
	if pending != nil {
		if opt.action == "verify" || opt.dryRun {
			return fmt.Errorf("interrupted install transaction; repeat a write operation to recover")
		}
		unlock, err := t.acquire()
		if err != nil {
			return err
		}
		err = t.recover(out)
		unlock()
		if err != nil {
			return err
		}
	}
	m, err := t.loadManifest()
	if err != nil {
		return err
	}
	if opt.action == "verify" {
		return t.verify(m, out)
	}
	var b bundle
	if opt.action == "install" {
		if source == "" {
			return fmt.Errorf("use agent/install/install.sh from the trusted Zazzles checkout")
		}
		b, err = capture(source, opt.dir, compile, opt.separateSetup)
		if err != nil {
			return err
		}
	}
	tx, err := t.prepare(opt.action, m, b)
	if err != nil {
		return err
	}
	layout, err := t.planLayout(opt.action)
	if err != nil {
		return err
	}
	if opt.action == "rollback" {
		fmt.Fprint(out, settingsStay)
	}
	if opt.dryRun {
		fmt.Fprintf(out, "Dry run for %s\n", opt.dir)
		layout.say(out, "would ")
		tx.say(out, "would ")
		layout.agentFiles.say(out, "would ")
		return nil
	}
	if err := layout.apply(t); err != nil {
		return err
	}
	layout.say(out, "")
	if reflect.DeepEqual(tx.Before, tx.After) {
		if err := layout.agentFiles.apply(t); err != nil {
			return err
		}
		layout.agentFiles.say(out, "")
		if !layout.changed() {
			fmt.Fprintf(out, "No changes to %s\n", opt.dir)
		}
		return nil
	}
	unlock, err := t.acquire()
	if err != nil {
		return err
	}
	defer unlock()
	if err := t.begin(tx, b); err != nil {
		return err
	}
	if err := t.complete(tx); err != nil {
		return err
	}
	tx.say(out, "")
	// The section names files of the bundle, so it comes only after they are in place.
	if err := layout.agentFiles.apply(t); err != nil {
		return err
	}
	layout.agentFiles.say(out, "")
	fmt.Fprintf(out, "%s completed for %s\n", opt.action, opt.dir)
	if opt.action == "install" {
		fmt.Fprintln(out, nextStep)
	}
	return nil
}

func (t target) recover(out io.Writer) error {
	pending, err := t.pending()
	if err != nil || pending == nil {
		return err
	}
	if err := t.complete(*pending); err != nil {
		return fmt.Errorf("recover pending installation: %w", err)
	}
	fmt.Fprintln(out, "Recovered interrupted installation transaction")
	return nil
}

func (t target) verify(m manifest, out io.Writer) error {
	if m.Current == nil {
		return fmt.Errorf("no installed bundle")
	}
	if err := t.verifyLayout(); err != nil {
		return err
	}
	tx := transaction{Before: m, After: m}
	for _, name := range tx.paths() {
		if err := t.require(name, ownedFile(m.Current, name)); err != nil {
			return err
		}
	}
	if err := errors.Join(t.verifyArchive(m.Current), t.verifyArchive(m.Previous)); err != nil {
		return err
	}
	if pending, err := t.pending(); err != nil || pending != nil {
		return errors.Join(err, fmt.Errorf("installation changed during verification"))
	}
	check, err := t.loadManifest()
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(check, m) {
		return fmt.Errorf("installation changed during verification")
	}
	fmt.Fprintf(out, "Verified bundle %s\n", m.Current.ID)
	return nil
}
