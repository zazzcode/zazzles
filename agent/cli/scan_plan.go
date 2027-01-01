package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/agent/internal/scanplan"
)

const scanPlanUsage = `usage: remediate scan-plan <command> [flags]
  make --findings FILE [--target DIR] [--plans DIR] [--name APP] [--replace]
  show [--target DIR] [--plans DIR] [--phase N|next] [--item ID]
  check [--target DIR] [--plans DIR] [--source DIR]
  set REQUEST.json [--target DIR] [--plans DIR]
`

const (
	scanPlanMakeUsage  = "usage: remediate scan-plan make --findings FILE [--target DIR] [--plans DIR] [--name APP] [--replace]\n"
	scanPlanShowUsage  = "usage: remediate scan-plan show [--target DIR] [--plans DIR] [--phase N|next] [--item ID]\n"
	scanPlanCheckUsage = "usage: remediate scan-plan check [--target DIR] [--plans DIR] [--source DIR]\n"
	scanPlanSetUsage   = "usage: remediate scan-plan set [--target DIR] [--plans DIR] REQUEST.json\n"
)

func runScanPlan(args []string, out, diag io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(out, scanPlanUsage)
		return 0
	}
	switch args[0] {
	case "make":
		return runScanPlanMake(args[1:], out, diag)
	case "show":
		return runScanPlanShow(args[1:], out, diag)
	case "check":
		return runScanPlanCheck(args[1:], out, diag)
	case "set":
		return runScanPlanSet(args[1:], out, diag)
	default:
		fmt.Fprintf(diag, "unknown scan-plan command %q\n%s", args[0], scanPlanUsage)
		return 1
	}
}

func runScanPlanMake(args []string, out, diag io.Writer) int {
	fs := flag.NewFlagSet("scan-plan make", flag.ContinueOnError)
	var flagDiag bytes.Buffer
	fs.SetOutput(&flagDiag)
	var opts scanplan.MakeOptions
	var replace bool
	fs.StringVar(&opts.FindingsPath, "findings", "", "path to saved findings.json")
	fs.StringVar(&opts.TargetDir, "target", "", "target application directory (defaults to current directory)")
	fs.StringVar(&opts.PlansDir, "plans", "", "override plans directory")
	fs.StringVar(&opts.Name, "name", "", "override application name")
	fs.BoolVar(&replace, "replace", false, "archive previous plan/phases/work and build the next plan")
	if code, done := parseSubcommandFlags(fs, args, scanPlanMakeUsage, &flagDiag, out, diag); done {
		return code
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(diag, "unexpected arguments: %v\n", fs.Args())
		return 1
	}
	var (
		res scanplan.MakeResult
		err error
	)
	if replace {
		res, err = scanplan.MakeReplace(opts, time.Now())
	} else {
		res, err = scanplan.Make(opts)
	}
	if err != nil {
		return writeScanPlanError(err, diag)
	}
	return encodeLine(out, diag, res)
}

func runScanPlanShow(args []string, out, diag io.Writer) int {
	fs := flag.NewFlagSet("scan-plan show", flag.ContinueOnError)
	var flagDiag bytes.Buffer
	fs.SetOutput(&flagDiag)
	var opts scanplan.ShowOptions
	fs.StringVar(&opts.TargetDir, "target", "", "target application directory (defaults to current directory)")
	fs.StringVar(&opts.PlansDir, "plans", "", "override plans directory")
	fs.StringVar(&opts.Phase, "phase", "", "filter to phase number or \"next\"")
	fs.StringVar(&opts.Item, "item", "", "filter to one item ID (includes findings)")
	if code, done := parseSubcommandFlags(fs, args, scanPlanShowUsage, &flagDiag, out, diag); done {
		return code
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(diag, "unexpected arguments: %v\n", fs.Args())
		return 1
	}
	res, err := scanplan.Show(opts)
	if err != nil {
		return writeScanPlanError(err, diag)
	}
	if code := encodeLine(out, diag, res.Header); code != 0 {
		return code
	}
	for _, it := range res.Items {
		if code := encodeLine(out, diag, it); code != 0 {
			return code
		}
	}
	return 0
}

func runScanPlanCheck(args []string, out, diag io.Writer) int {
	fs := flag.NewFlagSet("scan-plan check", flag.ContinueOnError)
	var flagDiag bytes.Buffer
	fs.SetOutput(&flagDiag)
	var opts scanplan.CheckOptions
	fs.StringVar(&opts.TargetDir, "target", "", "target application directory (defaults to current directory)")
	fs.StringVar(&opts.PlansDir, "plans", "", "override plans directory")
	fs.StringVar(&opts.SourceDir, "source", "", "application checkout directory for source and spec checks")
	if code, done := parseSubcommandFlags(fs, args, scanPlanCheckUsage, &flagDiag, out, diag); done {
		return code
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(diag, "unexpected arguments: %v\n", fs.Args())
		return 1
	}
	res, err := scanplan.Check(opts)
	if err != nil {
		var ref *scanplan.RefusalError
		if errors.As(err, &ref) {
			_ = encodeLine(out, diag, res)
			for _, line := range ref.Lines {
				fmt.Fprintln(diag, line)
			}
			return 3
		}
		return writeScanPlanError(err, diag)
	}
	return encodeLine(out, diag, res)
}

func runScanPlanSet(args []string, out, diag io.Writer) int {
	fs := flag.NewFlagSet("scan-plan set", flag.ContinueOnError)
	var flagDiag bytes.Buffer
	fs.SetOutput(&flagDiag)
	var opts scanplan.SetOptions
	fs.StringVar(&opts.TargetDir, "target", "", "target application directory (defaults to current directory)")
	fs.StringVar(&opts.PlansDir, "plans", "", "override plans directory")
	// Accept REQUEST.json either before or after flags for ergonomic CLI use.
	reordered := reorderSinglePositional(args)
	if code, done := parseSubcommandFlags(fs, reordered, scanPlanSetUsage, &flagDiag, out, diag); done {
		return code
	}
	if fs.NArg() != 1 {
		fmt.Fprint(diag, scanPlanSetUsage)
		return 1
	}
	opts.RequestPath = fs.Arg(0)
	res, err := scanplan.Set(opts)
	if err != nil {
		return writeScanPlanError(err, diag)
	}
	return encodeLine(out, diag, res)
}

func reorderSinglePositional(args []string) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if len(a) > 1 && a[0] == '-' {
			flags = append(flags, a)
			if !bytes.ContainsRune([]byte(a), '=') && (a == "--target" || a == "-target" || a == "--plans" || a == "-plans") && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

func parseSubcommandFlags(fs *flag.FlagSet, args []string, usage string, flagDiag *bytes.Buffer, out, diag io.Writer) (int, bool) {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(out, usage)
			fs.SetOutput(out)
			fs.PrintDefaults()
			return 0, true
		}
		io.Copy(diag, flagDiag)
		return 1, true
	}
	return 0, false
}

func writeScanPlanError(err error, diag io.Writer) int {
	var ref *scanplan.RefusalError
	if errors.As(err, &ref) {
		for _, line := range ref.Lines {
			fmt.Fprintln(diag, line)
		}
		return 3
	}
	fmt.Fprintln(diag, err)
	if errors.Is(err, scanplan.ErrPlanExists) || errors.Is(err, codescan.ErrScanNeedsCards) {
		return 3
	}
	return 1
}

func encodeLine(out, diag io.Writer, v any) int {
	if err := json.NewEncoder(out).Encode(v); err != nil {
		fmt.Fprintln(diag, err)
		return 1
	}
	return 0
}
