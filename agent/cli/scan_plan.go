package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/agent/internal/scanplan"
)

const scanPlanUsage = `usage: remediate scan-plan <command> [flags]
  make --findings FILE [--target DIR] [--plans DIR] [--name APP]
`

const scanPlanMakeUsage = `usage: remediate scan-plan make --findings FILE [--target DIR] [--plans DIR] [--name APP]
`

func runScanPlan(args []string, out, diag io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(out, scanPlanUsage)
		return 0
	}
	switch args[0] {
	case "make":
		return runScanPlanMake(args[1:], out, diag)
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
	fs.StringVar(&opts.FindingsPath, "findings", "", "path to saved findings.json")
	fs.StringVar(&opts.TargetDir, "target", "", "target application directory (defaults to current directory)")
	fs.StringVar(&opts.PlansDir, "plans", "", "override plans directory")
	fs.StringVar(&opts.Name, "name", "", "override application name")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(out, scanPlanMakeUsage)
			fs.SetOutput(out)
			fs.PrintDefaults()
			return 0
		}
		io.Copy(diag, &flagDiag)
		return 1
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(diag, "unexpected arguments: %v\n", fs.Args())
		return 1
	}
	res, err := scanplan.Make(opts)
	if err != nil {
		fmt.Fprintln(diag, err)
		if errors.Is(err, scanplan.ErrPlanExists) || errors.Is(err, codescan.ErrScanNeedsCards) {
			return 3
		}
		return 1
	}
	if err := json.NewEncoder(out).Encode(res); err != nil {
		fmt.Fprintln(diag, err)
		return 1
	}
	return 0
}
