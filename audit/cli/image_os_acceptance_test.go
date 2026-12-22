package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/platform"
)

func TestDistributionPackageFindings(t *testing.T) {
	parallel(t)
	fakeTools(t)
	manifest := fixtureManifest()
	child := "sha256:" + digest(manifest)
	for _, tc := range []struct {
		name, family, release, pkg, installed, fixed, advisory, lifecycle string
		wantFindings                                                      int
	}{
		{"debian-vulnerable", "debian", "12.5", "libgnutls30", "3.7.9-2+deb12u2", "3.7.9-2+deb12u3", "CVE-2024-28834", "lts", 2},
		{"debian-backport", "debian", "12.7", "libgnutls30", "3.7.9-2+deb12u3", "", "", "lts", 0},
		{"alpine-vulnerable", "alpine", "3.19.1", "busybox", "1.36.1-r15", "1.36.1-r19", "CVE-2023-42364", "on-request", 1},
		{"alpine-backport", "alpine", "3.19.6", "busybox", "1.36.1-r19", "", "", "on-request", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "target")
			put(t, filepath.Join(target, "Dockerfile"), []byte("FROM "+tc.family+":"+tc.release+"@"+child+"\n"))
			image := inventoriedImages(t, target, 1)[0]
			data := bytesForImageFixture(t, "trivy-captured-"+tc.name+".json", child)
			binding := fixtureImageBinding(t, dir, image.ID, data, manifest, nil)
			binding["repository"] = image.Repository
			var captured struct{ CreatedAt string }
			if err := json.Unmarshal(data, &captured); err != nil {
				t.Fatal(err)
			}
			binding["scanner_version"], binding["scanned_at"] = "0.77.0", captured.CreatedAt
			binding["database_updated_at"] = "2026-12-05T19:07:50.970129189Z"
			out := filepath.Join(dir, "result")
			expect(t, 3, testEnv(), "run", "--target", target, "--out", out, "--no-input", "--offline",
				"--image-report", writeImageBinding(t, dir, "binding", binding))
			subject := singleImageSubject(t, out)
			if subject.Status != model.ImageOSAssessed || subject.FindingCount == nil || *subject.FindingCount != tc.wantFindings ||
				subject.Observed == nil || subject.Observed.Distribution != tc.family || subject.Observed.Release != tc.release ||
				subject.Observed.Lifecycle.Status != tc.lifecycle || subject.Report.DatabaseUpdatedAt == "" {
				t.Fatalf("unexpected OS assessment: %+v", subject)
			}
			if !slices.ContainsFunc(subject.Packages, func(p model.ImageOSPackage) bool { return p.Name == tc.pkg && p.Revision == tc.installed }) {
				t.Fatalf("installed distro revision missing from inventory: %+v", subject.Packages)
			}
			if tc.family == "debian" && !slices.ContainsFunc(subject.Packages, func(p model.ImageOSPackage) bool { return p.Name == "bsdutils" && p.Revision == "1:2.38.1-5+deb12u1" }) {
				t.Fatalf("Debian epoch was not preserved: %+v", subject.Packages)
			}
			if tc.advisory != "" && !slices.ContainsFunc(subject.Findings, func(f model.ImageOSFinding) bool {
				return f.Package.Name == tc.pkg && f.Package.Revision == tc.installed && f.AdvisoryID == tc.advisory && f.FixedRevision == tc.fixed && f.Source == tc.family
			}) {
				t.Fatalf("vendor finding not preserved: %+v", subject.Findings)
			}
		})
	}
}

func TestPlatformCoverage(t *testing.T) {
	parallel(t)
	fakeTools(t)
	manifest := fixtureManifest()
	child := "sha256:" + digest(manifest)
	for _, tc := range []struct {
		name, status, reason string
		change               func(string) string
		complete             bool
		wantCount            *int
	}{
		{name: "absent", status: model.ImageOSNoReport, reason: "report not supplied"},
		{name: "filtered", status: model.ImageOSIncomplete, reason: "scan not confirmed unfiltered", change: func(s string) string { return s }, wantCount: new(1)},
		{name: "unsupported", status: model.ImageOSUnsupported, reason: "distribution not supported", complete: true,
			change: func(s string) string { return strings.Replace(s, `"Family": "debian"`, `"Family": "rocky"`, 1) }},
		{name: "wrong release", status: model.ImageOSIncomplete, reason: "os result release mismatch", complete: true,
			change: func(s string) string { return strings.Replace(s, "(debian 12.8)", "(debian 11.9)", 1) }},
		{name: "wrong result digest", status: model.ImageOSIncomplete, reason: "os result subject mismatch", complete: true,
			change: func(s string) string {
				return strings.Replace(s, "debian:12 (", "debian@sha256:"+strings.Repeat("c", 64)+" (", 1)
			}},
		{name: "missing inventory", status: model.ImageOSIncomplete, reason: "missing os package inventory", complete: true,
			change: func(s string) string {
				return strings.ReplaceAll(s, `[{"ID":"libexample@1:2.0-1+deb12u1", "Name":"libexample", "Version":"2.0", "Epoch":1, "Release":"1+deb12u1", "Arch":"amd64"}]`, "[]")
			}},
		{name: "complete zero", status: model.ImageOSAssessed, reason: "0 OS package findings", complete: true, wantCount: new(0),
			change: withoutFixtureVulnerabilities},
		{name: "invalid", status: model.ImageOSInvalid, reason: "report sha256 mismatch", complete: true, change: func(s string) string { return s }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "target")
			put(t, filepath.Join(target, "Dockerfile"), []byte("FROM debian:12\n"))
			image := inventoriedImages(t, target, 1)[0]
			out := filepath.Join(dir, "result")
			args := []string{"run", "--target", target, "--out", out, "--no-input", "--offline"}
			if tc.change != nil {
				data := []byte(tc.change(string(bytesForImageFixture(t, "trivy-debian-vulnerable.json", child))))
				binding := fixtureImageBinding(t, dir, image.ID, data, manifest, nil)
				binding["complete"] = tc.complete
				if tc.name == "invalid" {
					binding["report_sha256"] = strings.Repeat("0", 64)
				}
				args = append(args, "--image-report", writeImageBinding(t, dir, "binding", binding))
			}
			expect(t, 3, testEnv(), args...)
			r := findings(t, out).Platform.ImageOS
			if len(r.Declarations) != 1 || r.Declarations[0].Declared == nil || r.Declarations[0].Declared.Release != "12" {
				t.Fatalf("declared OS evidence missing: %+v", r.Declarations)
			}
			if len(r.Subjects) == 0 {
				if r.Declarations[0].Status != tc.status {
					t.Fatalf("coverage = %+v, want %s", r, tc.status)
				}
			} else if len(r.Subjects) != 1 || r.Subjects[0].Status != tc.status || !reflect.DeepEqual(r.Subjects[0].FindingCount, tc.wantCount) {
				t.Fatalf("coverage = %+v, want %s count %v", r.Subjects, tc.status, tc.wantCount)
			}
			// 09: services and images stay in report.html; summary.md carries the first screen.
			for _, file := range []string{"report.html"} {
				content := string(get(t, filepath.Join(out, file)))
				if !strings.Contains(content, tc.status) || !strings.Contains(content, tc.reason) {
					t.Fatalf("%s lacks coverage %s and reason %s", file, tc.status, tc.reason)
				}
			}
		})
	}
	t.Run("two platforms under one tag", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "target")
		put(t, filepath.Join(target, "Dockerfile"), []byte("FROM debian:12\n"))
		image := inventoriedImages(t, target, 1)[0]
		out := filepath.Join(dir, "result")
		args := []string{"run", "--target", target, "--out", out, "--no-input", "--offline"}
		for _, architecture := range []string{"amd64", "arm64"} {
			input := filepath.Join(dir, architecture)
			blob := fixtureManifest()
			if architecture == "arm64" {
				blob = append(blob, '\n')
			}
			data := bytesForImageFixture(t, "trivy-debian-vulnerable.json", "sha256:"+digest(blob))
			data = []byte(strings.ReplaceAll(string(data), `"architecture": "amd64"`, `"architecture": "`+architecture+`"`))
			binding := fixtureImageBinding(t, input, image.ID, data, blob, nil)
			binding["platform"] = "linux/" + architecture
			args = append(args, "--image-report", writeImageBinding(t, input, "binding", binding))
		}
		expect(t, 3, testEnv(), args...)
		s := findings(t, out).Platform.ImageOS.Subjects
		if len(s) != 2 || s[0].ManifestDigest == s[1].ManifestDigest || s[0].Platform == s[1].Platform ||
			s[0].Associations[0].ImageID != image.ID || s[1].Associations[0].ImageID != image.ID {
			t.Fatalf("two digest/platform subjects under one tag were not retained: %+v", s)
		}
	})
}

func withoutFixtureVulnerabilities(s string) string {
	start := strings.Index(s, `"Vulnerabilities": [`)
	end := strings.Index(s[start:], "\n      ]")
	return s[:start] + `"Vulnerabilities": []` + s[start+end+len("\n      ]"):]
}

func inventoriedImages(t *testing.T, target string, count int) []model.PlatformImage {
	t.Helper()
	images, _, _ := platform.Discover(target)
	if len(images) != count {
		t.Fatalf("want %d inventoried images: %+v", count, images)
	}
	return images
}

func singleImageSubject(t *testing.T, out string) model.ImageOSAssessment {
	t.Helper()
	r := findings(t, out).Platform.ImageOS
	if r == nil || len(r.Subjects) != 1 {
		t.Fatalf("missing sole image assessment: %+v", r)
	}
	return r.Subjects[0]
}

func TestImageFindingsReplay(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm")
	dir := t.TempDir()
	target := cloneFixture(t, dir, "npm/mixed")
	put(t, filepath.Join(target, "Dockerfile"), []byte("FROM debian:12\n"))
	image := inventoriedImages(t, target, 1)[0]
	input := filepath.Join(dir, "private-binding-directory")
	manifest := fixtureManifest()
	report := bytesForImageFixture(t, "trivy-debian-vulnerable.json", "sha256:"+digest(manifest))
	file := writeImageBinding(t, input, "binding", fixtureImageBinding(t, input, image.ID, report, manifest, nil))
	baseline := filepath.Join(dir, "baseline")
	capture := filepath.Join(dir, "capture")
	baselineCritical := filepath.Join(dir, "baseline-critical")
	captureCritical := filepath.Join(dir, "capture-critical")
	args := []string{"run", "--target", target, "--no-input", "--offline"}
	expect(t, 1, testEnv(), append(slices.Clone(args), "--out", baseline, "--fail-on", "moderate")...)
	fresh := invoke(ownEnv(t, testEnv()), append(slices.Clone(args), "--out", capture, "--fail-on", "moderate", "--image-report", file)...)
	if fresh.code != 1 {
		t.Fatalf("dependency gate changed: %+v", fresh)
	}
	expect(t, 0, testEnv(), append(slices.Clone(args), "--out", baselineCritical, "--scope", "dev", "--fail-on", "critical")...)
	expect(t, 0, testEnv(), append(slices.Clone(args), "--out", captureCritical, "--scope", "dev", "--fail-on", "critical", "--image-report", file)...)
	before, after := findings(t, baseline), findings(t, capture)
	if !reflect.DeepEqual(before.Totals, after.Totals) || !reflect.DeepEqual(before.Projects, after.Projects) ||
		!reflect.DeepEqual(before.GateHits(), after.GateHits()) {
		t.Fatal("image evidence changed ordinary dependency counts, findings or gate")
	}
	if subject := singleImageSubject(t, capture); subject.Status != model.ImageOSAssessed || len(subject.Findings) != 1 {
		t.Fatalf("test did not capture OS findings: %+v", subject)
	}
	for _, output := range []string{"raw/platform.json", "raw/run.json", "findings.json", "report.html", "summary.md"} {
		for _, forbidden := range []string{"private-frozen-env", "private-frozen-history", "private-other-result", "private-other-finding", "private-binding-directory"} {
			if strings.Contains(string(get(t, filepath.Join(capture, output))), forbidden) || strings.Contains(fresh.stderr, forbidden) {
				t.Fatalf("private image evidence leaked into %s or diagnostics", output)
			}
		}
	}
	if err := os.RemoveAll(input); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(target); err != nil {
		t.Fatal(err)
	}
	replay := filepath.Join(dir, "replay")
	expect(t, 1, testEnv(), "ingest", "--raw", filepath.Join(capture, "raw"), "--out", replay)
	f := findings(t, replay)
	if !reflect.DeepEqual(f.Platform, after.Platform) || !reflect.DeepEqual(f.Totals, after.Totals) {
		t.Fatal("offline replay changed captured evidence or totals")
	}
	for _, artifact := range []string{"raw/platform.json", "report.html", "summary.md"} {
		if string(withoutReplayMarker(get(t, filepath.Join(capture, artifact)))) != string(withoutReplayMarker(get(t, filepath.Join(replay, artifact)))) {
			t.Fatalf("offline replay changed %s", artifact)
		}
	}
}

func TestImageFindingsAcrossStacks(t *testing.T) {
	parallel(t)
	manifest := fixtureManifest()
	child := "sha256:" + digest(manifest)
	var baseline model.ImageOSAssessment
	for _, tc := range []struct {
		name, fixture, ecosystem, extra string
	}{
		{name: "container only"},
		{name: "JavaScript", fixture: "npm/mixed", ecosystem: "npm", extra: "index.js"},
		{name: "TypeScript", fixture: "pnpm/vuln-nextjs", ecosystem: "pnpm", extra: "index.ts"},
		{name: "Python", fixture: "pip-audit/threatbyte", ecosystem: "python"},
		{name: "PHP", fixture: "composer/dvwa/vulnerabilities/api", ecosystem: "php"},
		{name: "Symfony", fixture: "composer/vuln-symfony", ecosystem: "php"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeTools(t, "npm", "pnpm")
			dir := t.TempDir()
			target := filepath.Join(dir, "target")
			if tc.fixture != "" {
				target = cloneFixture(t, dir, tc.fixture)
			}
			wantExit := 0
			switch tc.ecosystem {
			case "":
				wantExit = 3
			case "python":
				pythonTool(t, "pip-audit", "2.10.1", "", get(t, filepath.Join(target, "audit.json")), 1)
			case "php":
				installImageComposerFixture(t, target, tc.name == "Symfony")
			}
			if tc.extra != "" {
				put(t, filepath.Join(target, tc.extra), []byte("export const auditFixture = true\n"))
			}
			put(t, filepath.Join(target, "Dockerfile"), []byte("FROM debian:12@"+child+"\n"))
			image := inventoriedImages(t, target, 1)[0]
			report := bytesForImageFixture(t, "trivy-debian-vulnerable.json", child)
			file := writeImageBinding(t, dir, "binding", fixtureImageBinding(t, dir, image.ID, report, manifest, nil))
			out := filepath.Join(dir, "audit")
			expect(t, wantExit, testEnv(), "run", "--target", target, "--out", out, "--no-input", "--offline", "--image-report", file)
			f := findings(t, out)
			if tc.ecosystem == "" && len(f.Projects) > 0 || tc.ecosystem != "" &&
				!slices.ContainsFunc(f.Projects, func(p model.Project) bool { return p.Ecosystem == tc.ecosystem && p.Status == "audited" }) {
				t.Fatalf("expected project ecosystem %q: %+v", tc.ecosystem, f.Projects)
			}
			subject := singleImageSubject(t, out)
			if subject.Status != model.ImageOSAssessed || len(subject.Findings) != 1 {
				t.Fatalf("missing assessed OS evidence: %+v", subject)
			}
			if tc.ecosystem == "" {
				baseline = subject
			} else if !reflect.DeepEqual(baseline, subject) {
				t.Fatalf("application ecosystem altered language-independent OS evidence: %+v", subject)
			}
		})
	}

	t.Run("mixed shared database image", func(t *testing.T) {
		fakeTools(t, "npm")
		dir := t.TempDir()
		target := filepath.Join(dir, "target")
		node := cloneFixture(t, target, "npm/mixed")
		php := cloneFixture(t, target, "composer/vuln-symfony")
		installImageComposerFixture(t, php, true)
		for _, project := range []string{node, php} {
			put(t, filepath.Join(project, "compose.yaml"), []byte("services:\n  db:\n    image: mongo:4.4@"+child+"\n"))
		}
		images := inventoriedImages(t, target, 2)
		report := bytesForImageFixture(t, "trivy-debian-vulnerable.json", child)
		report = []byte(strings.NewReplacer("debian:12", "mongo:4.4", "debian@", "mongo@").Replace(string(report)))
		out := filepath.Join(dir, "audit")
		args := []string{"run", "--target", target, "--out", out, "--no-input", "--offline"}
		for _, image := range images {
			binding := fixtureImageBinding(t, dir, image.ID, report, manifest, nil)
			binding["repository"] = image.Repository
			args = append(args, "--image-report", writeImageBinding(t, dir, image.ID, binding))
		}
		expect(t, 0, testEnv(), args...)
		f := findings(t, out)
		subject := singleImageSubject(t, out)
		if len(subject.Associations) != 2 || subject.Associations[0].ImageID == subject.Associations[1].ImageID ||
			len(subject.Findings) != 1 || len(f.Platform.Services) != 2 || len(f.Projects) < 2 {
			t.Fatalf("lost shared database declarations or duplicated the OS assessment: %+v", f.Platform)
		}
	})

	t.Run("build evidence stays on its declaration", func(t *testing.T) {
		fakeTools(t)
		dir := t.TempDir()
		target := filepath.Join(dir, "target")
		put(t, filepath.Join(target, "Dockerfile"), []byte("FROM debian:12 AS builder\nFROM debian:12\n"))
		images := inventoriedImages(t, target, 2)
		report := bytesForImageFixture(t, "trivy-debian-vulnerable.json", child)
		file := writeImageBinding(t, dir, "binding", fixtureImageBinding(t, dir, images[0].ID, report, manifest, nil))
		out := filepath.Join(dir, "audit")
		expect(t, 3, testEnv(), "run", "--target", target, "--out", out, "--no-input", "--offline", "--image-report", file)
		r := findings(t, out).Platform.ImageOS
		subject := singleImageSubject(t, out)
		if images[0].Role != "build" || images[1].Role != "final" || len(subject.Associations) != 1 ||
			subject.Associations[0].ImageID != images[0].ID || r.Declarations[1].Status != model.ImageOSNoReport {
			t.Fatal("a report supplied for a build image was attached to the final stage")
		}
	})
}

func installImageComposerFixture(t *testing.T, target string, symfony bool) {
	t.Helper()
	all, prod := composerFakePass{stdout: composerClean}, composerFakePass{stdout: composerClean}
	if symfony {
		all = composerFakePass{stdout: string(get(t, filepath.Join(target, "all.json"))), exit: 1}
		prod = composerFakePass{stdout: string(get(t, filepath.Join(target, "prod.json"))), exit: 1}
	}
	installFakeComposer(t, target, "", target, all, prod)
}
