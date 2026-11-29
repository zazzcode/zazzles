package cli

import "io"

func reportCommand(args []string, stdout, stderr io.Writer) int {
	fs := flags("report", stderr)
	outName := fs.String("out", "", "audit output directory")
	if fs.Parse(args) != nil {
		return exitUsage
	}
	if *outName == "" || fs.NArg() != 0 {
		return usage(stderr, "report requires --out")
	}
	out, err := canonicalOutput(*outName)
	if err != nil {
		return operational(stderr, err)
	}
	f, err := loadFindings(out)
	if err != nil {
		return operational(stderr, err)
	}
	names := []string{"report.html", "summary.md"}
	if err := publish(out, names, true, func(stage string) error { return renderAt(stage, f) }); err != nil {
		return operational(stderr, err)
	}
	return finish(f, out, stdout, stderr)
}
