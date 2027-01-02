package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/audit/internal/sbom"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/projectsettings"
)

func reportWith(args []string, env Env, stdout, stderr io.Writer) int {
	fs := flags("report", stderr)
	var project string
	fs.Func("report-project", "application directory for HTML settings only", func(value string) error {
		if value == "" || project != "" {
			return errors.New("provide one non-empty project directory")
		}
		project = value
		return nil
	})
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
	view, err := projectsettings.Resolve(project)
	if err != nil {
		return operational(stderr, err)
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
	plan := planReportDigest(out, f)
	f.RuntimeContext = plan.context
	remediation := planReportPlan(out, plan)
	defer remediation.close()
	names := []string{evidenceName, sbom.Filename, "report.html", "summary.md"}
	names = append(names, plan.names...)
	names = append(names, remediation.names()...)
	if err := publish(out, names, true, func(stage string) error {
		if err := plan.write(stage); err != nil {
			return err
		}
		e, err := writeEvidence(out, stage)
		if err != nil {
			return err
		}
		if e != nil && plan.inventory != nil {
			if err := plan.inventory.writeSBOM(stage, f); err != nil {
				return err
			}
		}
		if err := remediation.write(out, stage, runBuild(env), &plan.summary); err != nil {
			return err
		}
		return renderAt(stage, remediation.saved(out), f, *sourceURL, plan.view, e, view, &plan.summary, plan.manifest)
	}); err != nil {
		return operational(stderr, err)
	}
	if plan.manifest != nil {
		if err := writeRunManifest(out, *plan.manifest); err != nil {
			return operational(stderr, err)
		}
	}
	return finishWith(f, out, plan.summary, stdout, stderr)
}

// reportDigest is what report writes for the digest: digest.md re-rendered from the stored
// records, or, for a bundle without records, both files built from the companion and raw/.
type reportDigest struct {
	inventory *bundle
	names     []string
	markdown  []byte
	built     *digestOutput
	manifest  *manifest
	summary   digestSummary
	// view is what the report renders: the records and the in-memory placement's copy states.
	view *report.Digest
	// context is the lifecycle replay marker and candidate time run.json records; nil without a
	// readable run.json.
	context *model.RuntimeContext
	// unread says why raw/ could not be read when the records had to be built from it.
	unread error
}

func (d reportDigest) write(stage string) error {
	if d.built != nil {
		return d.built.write(stage)
	}
	if d.markdown != nil {
		return os.WriteFile(filepath.Join(stage, digestName), d.markdown, 0644)
	}
	return nil
}

// planReportDigest re-renders digest.md from dependencies.jsonl when run.json records it; it
// never rebuilds the records then. Without records it builds both files once, when raw/ is
// present and passes its digests; otherwise it writes neither and leaves one notice.
func planReportDigest(out string, f model.Findings) reportDigest {
	notice := reportDigest{summary: digestSummary{notice: "digest: not written (raw/ evidence is missing or fails its digests)"}}
	data, err := boundedRawFile(filepath.Join(out, "raw"), "run.json", schema.RunLimit)
	if err != nil {
		return notice
	}
	m, err := readManifest(data)
	if err != nil {
		return notice
	}
	notice.context = runtimeContext(m)
	companion := reportCompanion(out, f)
	b, rawErr := readBundle(filepath.Join(out, "raw"))
	var inventory *bundle
	if rawErr == nil && m.GeneratedAt == f.GeneratedAt && m.Target == f.Target && m.Scope == f.Scope && m.TargetRevision == f.TargetRevision {
		inventory = &b
		notice.inventory = inventory
	}
	if records, _, err := storedRecords(out, m); err == nil {
		source := b
		if rawErr != nil {
			if source, err = recordsSource(m, companion); err != nil {
				return notice
			}
		}
		// The header needs no trial replay: alternatives are already in the stored records.
		in := source.digestInputWithoutTrials(f, companion)
		result := depdigest.Build(in)
		markdown, overCap := depdigest.Render(result.Header, records)
		m.Digest = &digestFile{Path: digestName, SHA256: digest(markdown), OverCap: overCap}
		// Rule: per-copy lines come from this in-memory placement without trials; when its clears
		// differ from the stored records, the report falls back to the records' capped lists.
		view := &report.Digest{Header: result.Header, Records: records, Copies: result.Copies,
			Mismatch: result.Unbalanced != "" || report.Mismatched(records, result.Records)}
		return reportDigest{inventory: inventory, names: []string{digestName}, markdown: markdown, manifest: &m, view: view, context: notice.context,
			summary: digestSummary{verdict: result.Header.ConsoleLine(records, filepath.Join(out, digestName))}}
	}
	if rawErr != nil {
		notice.unread = rawErr
		return notice
	}
	built := b.buildDigest(f, companion, out)
	if built.unbalanced {
		return reportDigest{inventory: inventory, summary: built.summary, context: notice.context}
	}
	built.record(&b.Manifest)
	return reportDigest{inventory: inventory, names: []string{digestName, dependenciesName}, built: &built, manifest: &b.Manifest, summary: built.summary,
		view: built.view(), context: notice.context}
}

// reportCompanion reads remediation.json when findings.json records it and its digest matches.
// recordsSource is the bundle the stored records are rendered with when raw/ fails its checks:
// the manifest alone, with its saved runtime schedule snapshot restored and verified.
func recordsSource(m manifest, companion []byte) (bundle, error) {
	b := bundle{Manifest: m, Raw: map[string][]byte{}}
	err := b.loadRuntimeSchedules(companion)
	return b, err
}

func reportCompanion(out string, f model.Findings) []byte {
	if f.Remediation == nil || f.Remediation.Path != companionName {
		return nil
	}
	limit := int64(copyByteLimit)
	if f.Run.PrettyOutput() {
		limit = prettyCompanionLimit
	}
	data, err := boundedRawFile(out, companionName, limit)
	if err != nil || digest(data) != f.Remediation.SHA256 {
		return nil
	}
	return data
}

// writeRunManifest replaces raw/run.json with the manifest, indented as publish writes it.
func writeRunManifest(out string, m manifest) error {
	var buf bytes.Buffer
	e := json.NewEncoder(&buf)
	e.SetIndent("", "  ")
	if err := e.Encode(m); err != nil {
		return err
	}
	target := filepath.Join(out, "raw", "run.json")
	temporary := filepath.Join(out, "raw", ".run.json.next")
	if err := os.WriteFile(temporary, buf.Bytes(), 0644); err != nil {
		return err
	}
	return os.Rename(temporary, target)
}
