package report

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"os"
	"runtime/debug"
	"sync"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// NewReportRunManifest records only build-provided producer identity. Missing
// build facts are explicit nulls; the binary hash is optional if unavailable.
func NewReportRunManifest() analysis.RunManifest {
	identity := currentRunProducer()
	p := analysis.RunProducer{
		ScannerVersion: cloneRunIdentity(identity.ScannerVersion),
		BuildRevision:  cloneRunIdentity(identity.BuildRevision),
		BinarySHA256:   cloneRunIdentity(identity.BinarySHA256),
	}
	return analysis.RunManifest{
		Schema: analysis.RunSchemaV1, Profile: analysis.RunReportProfile,
		Producer: p, Limits: reportRunLimits(p),
	}
}

func cloneRunIdentity(value *string) *string {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

var currentRunProducer = sync.OnceValue(func() analysis.RunProducer {
	var p analysis.RunProducer
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "(devel)" && runIdentityValid(&v) {
			p.ScannerVersion = &v
		}
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" && runIdentityValid(&setting.Value) {
				p.BuildRevision = &setting.Value
				break
			}
		}
	}
	p.BinarySHA256 = runExecutableDigest()
	return p
})

func runExecutableDigest() *string {
	path, err := os.Executable()
	if err != nil {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	before, err := file.Stat()
	if err != nil || !before.Mode().IsRegular() {
		return nil
	}
	digest := sha256.New()
	size, err := io.Copy(digest, file)
	after, statErr := os.Stat(path)
	if err != nil || statErr != nil || !os.SameFile(before, after) || size != before.Size() ||
		before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return nil
	}
	value := fmt.Sprintf("%x", digest.Sum(nil))
	return &value
}

// WriteRunBundle writes a fresh report run and publishes its marker only
// after all existing artifacts are closed and their exact bytes verified.
// It prepares a copy of the report as a report of this run.
func WriteRunBundle(base string, r *analysis.AnalysisReport, m analysis.RunManifest) (string, error) {
	c := *r
	return writeBundle(base, PrepareFresh(&c), newRunPublication(m))
}

// WritePreparedRunBundle writes and publishes the run of a prepared report
// of this run.
func WritePreparedRunBundle(base string, p *Prepared, m analysis.RunManifest) (string, error) {
	return writeBundle(base, p, newRunPublication(m))
}

type runPublication struct {
	manifest analysis.RunManifest
	findings hash.Hash
	count    int64
	limit    int64
	// manifestLimit is RunManifestMaxBytes; a test lowers it.
	manifestLimit int
	before        func(stage, name string) error
	// wholeRead records that the check read findings.json whole, after
	// the passes did not accept it; tests read it.
	wholeRead bool
	// wholeReadAccepted records that the whole read accepted a file the
	// passes refused: a valid report that costs the old peak. The scanner
	// has no verbose or debug output to name it in, so tests read it.
	wholeReadAccepted bool
}

func newRunPublication(m analysis.RunManifest) *runPublication {
	return &runPublication{manifest: m, findings: sha256.New(), limit: analysis.RunFindingsMaxBytes, manifestLimit: analysis.RunManifestMaxBytes}
}

func (p *runPublication) check(stage, name string) error {
	if p != nil && p.before != nil {
		return p.before(stage, name)
	}
	return nil
}

func (p *runPublication) findingsWriter(w io.Writer) io.Writer {
	return runFindingsWriter{publication: p, destination: w}
}

type runFindingsWriter struct {
	publication *runPublication
	destination io.Writer
}

func (w runFindingsWriter) Write(b []byte) (int, error) {
	p := w.publication
	if int64(len(b)) > p.limit-p.count {
		return 0, runFormat("size_limit", "encoded findings exceeds byte limit")
	}
	n, err := w.destination.Write(b)
	p.count += int64(n)
	p.findings.Write(b[:n])
	return n, err
}

type preparedRun struct {
	files    runFiles
	marker   []byte
	findings runFile
	pair     validatedRun
}

// prepare reads and validates the exact closed JSON artifact once. Keep the
// opened directory and file snapshot through rendering and marker commit.
func (p *runPublication) prepare(dir string) (preparedRun, error) {
	p.manifest.Artifact = analysis.RunArtifact{
		Path: analysis.RunFindingsName, Bytes: p.count, SHA256: fmt.Sprintf("%x", p.findings.Sum(nil)),
		SchemaVersion: analysis.ReportSchemaVersion, PresentationVersion: 7,
	}
	manifest, err := canonicalRunJSON(p.manifest)
	if err != nil {
		return preparedRun{}, err
	}
	if len(manifest) > p.manifestLimit {
		return preparedRun{}, runFormat("size_limit", fmt.Sprintf("the run manifest needs %d bytes and the limit is %d; "+
			"%s is complete, but without a manifest the run cannot be validated or bound for remediation; "+
			"to get one, scan a part of the project with --entry or --route", len(manifest), p.manifestLimit, analysis.RunFindingsName))
	}
	files, err := openRunFiles(dir)
	if err != nil {
		return preparedRun{}, err
	}
	prepared, err := p.prepareFiles(files, manifest)
	if err != nil {
		files.root.Close()
	}
	return prepared, err
}

func (p *runPublication) prepareFiles(files runFiles, manifest []byte) (preparedRun, error) {
	if findings, pair, ok := p.streamedRun(files, manifest); ok {
		return preparedRun{files: files, marker: manifest, findings: findings, pair: pair}, nil
	}
	// The passes accept only a file that every check accepts. Anything
	// else is read whole and checked as before, so a changed, truncated,
	// oversized or invalid file fails with the code and message it had.
	p.wholeRead = true
	findings, err := files.read(analysis.RunFindingsName, p.limit, nil)
	if err != nil {
		return preparedRun{}, err
	}
	pair, err := checkedRunBytes(manifest, findings.data)
	if err != nil {
		return preparedRun{}, err
	}
	p.wholeReadAccepted = true
	// The bytes have been decoded and bound. The final check needs identity,
	// size and timestamps, so the raw buffer can be reclaimed before HTML.
	findings.data = nil
	return preparedRun{files: files, marker: manifest, findings: findings, pair: pair}, nil
}

// streamedRun runs every check of checkedRunBytes on the published findings
// without holding their bytes or a second buffer of them: three passes over
// the one open file (the document and its version marks, the token checks,
// the decode), each of which must read exactly the size and digest that the
// manifest records. The peak is then the scan's report and the decoded one,
// not also the whole file. It reports ok only when all checks pass.
func (p *runPublication) streamedRun(files runFiles, manifest []byte) (runFile, validatedRun, bool) {
	if code, _ := analysis.CheckRunJSON(manifest, false); code != "" {
		return runFile{}, validatedRun{}, false
	}
	m, err := decodeRunManifest(manifest)
	if err != nil {
		return runFile{}, validatedRun{}, false
	}
	var saved *analysis.AnalysisReport
	findings, err := files.stream(analysis.RunFindingsName, p.limit, m.Artifact.Bytes, m.Artifact.SHA256,
		func(r io.Reader) error { return passResult(analysis.RunFindingsHeadFrom(r)) },
		func(r io.Reader) error { return passResult(analysis.RunFindingsWireFrom(r)) },
		func(r io.Reader) (err error) {
			saved, err = analysis.DecodeRunFindingsFrom(r)
			return err
		})
	if err != nil {
		return runFile{}, validatedRun{}, false
	}
	// stream bound the size and digest; here boundRun checks only the decoded pair.
	pair, err := boundRun(manifest, m, saved, m.Artifact.Bytes, m.Artifact.SHA256)
	return findings, pair, err == nil
}

func passResult(ok bool) error {
	if !ok {
		return errNotAccepted
	}
	return nil
}

func (p *runPublication) publishMarker(f runFiles, manifest []byte, findings runFile) error {
	name := analysis.RunManifestName
	tempName := ".scan-run-" + rand.Text() + ".tmp"
	temp, err := f.root.OpenFile(tempName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer f.root.Remove(tempName)
	created, err := temp.Stat()
	if err != nil || !runRegularFile(created) {
		temp.Close()
		return runFormat("unsafe_file", "cannot verify private publication file")
	}
	buffer := bufio.NewWriter(temp)
	if err := writeBundleFile(name, func(w io.Writer) error {
		_, err := w.Write(manifest)
		return err
	}, buffer, buffer, temp, p); err != nil {
		return err
	}
	written, err := f.read(tempName, analysis.RunManifestMaxBytes, nil)
	if err != nil || !os.SameFile(created, written.info) || !bytes.Equal(manifest, written.data) {
		return runFormat("unsafe_file", "publication file content or identity changed")
	}
	if err := p.check("rename", name); err != nil {
		return err
	}
	if err := f.checkSnapshots(written, findings); err != nil {
		return err
	}
	// The private fresh directory has one publisher. Check the marker last
	// so an already published sibling is preserved.
	if _, err := f.root.Lstat(name); !os.IsNotExist(err) {
		return runFormat("unsafe_file", "publication marker must be absent before commit")
	}
	if err := runRenameExclusive(f.root, tempName, name); err != nil {
		return runFormat("unsafe_file", "publication marker could not be committed without replacement")
	}
	return nil
}
