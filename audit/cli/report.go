package cli

import (
	"io"
	"net/url"
)

func reportCommand(args []string, stdout, stderr io.Writer) int {
	fs := flags("report", stderr)
	outName := fs.String("out", "", "audit output directory")
	sourceURL := fs.String("source-url", "", "HTTPS link to the audited source repository")
	if fs.Parse(args) != nil {
		return exitUsage
	}
	if *outName == "" || fs.NArg() != 0 {
		return usage(stderr, "report requires --out")
	}
	if *sourceURL != "" {
		u, err := url.Parse(*sourceURL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil ||
			u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
			return usage(stderr, "--source-url expects an HTTPS repository link without credentials, query or fragment")
		}
	}
	out, err := canonicalOutput(*outName)
	if err != nil {
		return operational(stderr, err)
	}
	f, err := loadFindings(out)
	if err != nil {
		return operational(stderr, err)
	}
	checkCompanionForReport(out, &f)
	names := []string{"report.html", "summary.md"}
	if err := publish(out, names, true, func(stage string) error { return renderAt(stage, f, *sourceURL) }); err != nil {
		return operational(stderr, err)
	}
	return finish(f, out, stdout, stderr)
}
