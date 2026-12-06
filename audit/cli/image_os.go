package cli

import (
	"cmp"
	json "encoding/json/v2"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/platform"
)

const (
	imageBindingLimit    = 16 << 10
	imageReportLimit     = 16 << 20
	imageIndexLimit      = 2 << 20
	imageManifestLimit   = 1 << 20
	imageBindingCount    = 64
	imageProjectionLimit = 3 << 20
)

type imageBinding struct {
	ImageID           string `json:"image_id"`
	Repository        string `json:"repository"`
	ManifestDigest    string `json:"manifest_digest"`
	Platform          string `json:"platform"`
	Report            string `json:"report"`
	ReportSHA256      string `json:"report_sha256"`
	ScannerVersion    string `json:"scanner_version"`
	ScannedAt         string `json:"scanned_at"`
	DatabaseUpdatedAt string `json:"database_updated_at"`
	Complete          *bool  `json:"complete"`
	Index             string `json:"index"`
	Manifest          string `json:"manifest"`
}

func bindImageReports(fs *flag.FlagSet, paths *[]string) {
	fs.Func("image-report", "digest-bound Trivy image report binding (repeatable)", func(value string) error {
		if value == "" || len(*paths) == imageBindingCount {
			return errors.New("invalid image report binding argument")
		}
		*paths = append(*paths, value)
		return nil
	})
}

func collectImageReports(f *model.Findings, paths []string, now time.Time) {
	if f.Platform == nil {
		if len(paths) == 0 {
			return
		}
		f.Platform = &model.Platform{Images: []model.PlatformImage{}, Drivers: []model.PlatformDriver{}}
		refreshPlatform(f, now)
	}
	if len(f.Platform.Images) == 0 && len(paths) == 0 {
		return
	}
	images := make(map[string]model.PlatformImage, len(f.Platform.Images))
	for _, image := range f.Platform.Images {
		images[image.ID] = image
	}
	r := &model.ImageOSReport{}
	groups := make(map[[2]string]*imageReportGroup)
	remaining := imageProjectionLimit
	for _, path := range paths {
		assessment, association, reason := loadImageBinding(path, images)
		if reason != "" {
			r.Issues = append(r.Issues, invalidImageAssociation(association.ImageID, reason))
			continue
		}
		key := [2]string{assessment.ManifestDigest, assessment.Platform}
		group := groups[key]
		if group == nil {
			data, err := json.Marshal(assessment)
			if err != nil || len(data) > remaining {
				r.Issues = append(r.Issues, model.ImageOSIssue{ImageID: association.ImageID,
					Status: model.ImageOSIncomplete, Reason: "image_os_projection_limit"})
				continue
			}
			remaining -= len(data)
			group = &imageReportGroup{assessment: assessment}
			groups[key] = group
		}
		group.add(assessment, association)
	}
	attached := make(map[string]bool, len(images))
	for _, group := range groups {
		if group.conflict {
			for _, a := range group.associations {
				r.Issues = append(r.Issues, invalidImageAssociation(a.ImageID, "conflicting_reports_for_subject"))
			}
			continue
		}
		for _, a := range group.associations {
			attached[a.ImageID] = true
		}
		group.assessment.Associations = sortedImageAssociations(group.associations)
		r.Subjects = append(r.Subjects, group.assessment)
	}
	slices.SortFunc(r.Subjects, func(a, b model.ImageOSAssessment) int {
		return cmp.Or(cmp.Compare(a.ManifestDigest, b.ManifestDigest), cmp.Compare(a.Platform, b.Platform))
	})
	slices.SortFunc(r.Issues, func(a, b model.ImageOSIssue) int {
		return cmp.Or(cmp.Compare(a.ImageID, b.ImageID), cmp.Compare(a.Reason, b.Reason))
	})
	r.Issues = slices.Compact(r.Issues)
	issues := make(map[string]model.ImageOSIssue, len(r.Issues))
	for _, issue := range slices.Backward(r.Issues) {
		issues[issue.ImageID] = issue
	}
	for _, image := range f.Platform.Images {
		row := model.ImageOSDeclaration{ImageID: image.ID, Declared: platform.DeclaredImageOS(image)}
		if !attached[image.ID] {
			row.Status, row.Reason = model.ImageOSNoReport, "report_not_supplied"
			if image.Repository == "" {
				row.Reason = "no_external_image_subject"
			}
			if issue, ok := issues[image.ID]; ok {
				row.Status, row.Reason = issue.Status, issue.Reason
			}
		}
		r.Declarations = append(r.Declarations, row)
	}
	f.Platform.ImageOS = r
	platform.RefreshImageLifecycle(r, now)
}

type imageReportGroup struct {
	assessment   model.ImageOSAssessment
	associations []model.ImageOSAssociation
	conflict     bool
}

func (g *imageReportGroup) add(assessment model.ImageOSAssessment, a model.ImageOSAssociation) {
	g.conflict = g.conflict || g.assessment.Report != assessment.Report
	g.associations = append(g.associations, a)
}

func sortedImageAssociations(all []model.ImageOSAssociation) []model.ImageOSAssociation {
	slices.SortFunc(all, func(a, b model.ImageOSAssociation) int {
		return cmp.Or(cmp.Compare(a.ImageID, b.ImageID), cmp.Compare(a.BindingSHA256, b.BindingSHA256))
	})
	return slices.CompactFunc(all, func(a, b model.ImageOSAssociation) bool {
		return a.ImageID == b.ImageID && a.BindingSHA256 == b.BindingSHA256
	})
}

func invalidImageAssociation(imageID, reason string) model.ImageOSIssue {
	return model.ImageOSIssue{ImageID: imageID, Status: model.ImageOSInvalid, Reason: reason}
}

func (b imageBinding) evidence() (model.ImageOSReportEvidence, bool) {
	scanned, err := time.Parse(time.RFC3339Nano, b.ScannedAt)
	if err != nil || scanned.IsZero() || b.Complete == nil || !model.IsVersion(b.ScannerVersion) {
		return model.ImageOSReportEvidence{}, false
	}
	e := model.ImageOSReportEvidence{SHA256: b.ReportSHA256, ScannerVersion: b.ScannerVersion,
		ScannedAt: scanned.UTC().Format(time.RFC3339Nano), Complete: *b.Complete}
	if b.DatabaseUpdatedAt != "" {
		updated, err := time.Parse(time.RFC3339Nano, b.DatabaseUpdatedAt)
		if err != nil || updated.IsZero() || updated.After(scanned) {
			return model.ImageOSReportEvidence{}, false
		}
		e.DatabaseUpdatedAt = updated.UTC().Format(time.RFC3339Nano)
	}
	return e, true
}

func loadImageBinding(source string, images map[string]model.PlatformImage) (model.ImageOSAssessment, model.ImageOSAssociation, string) {
	var result model.ImageOSAssessment
	var association model.ImageOSAssociation
	parent, err := canonicalOutput(filepath.Dir(source))
	if err != nil {
		return result, association, "unreadable_report_binding"
	}
	root, err := os.OpenRoot(parent)
	if err != nil {
		return result, association, "unreadable_report_binding"
	}
	defer root.Close()
	raw, err := readLocalImageFile(root, filepath.Base(source), imageBindingLimit)
	if err != nil {
		return result, association, "unreadable_report_binding"
	}
	var binding imageBinding
	if json.Unmarshal(raw, &binding, json.RejectUnknownMembers(true)) != nil {
		return result, association, "invalid_report_binding"
	}
	image, ok := images[binding.ImageID]
	if !ok {
		return result, association, "unknown_image_declaration"
	}
	association.ImageID = image.ID
	subject := platform.ImageSubject{Repository: binding.Repository, ManifestDigest: binding.ManifestDigest, Platform: binding.Platform}
	evidence, valid := binding.evidence()
	if !subject.Valid() || !valid {
		return result, association, "invalid_report_binding"
	}
	report, err := readLocalImageFile(root, binding.Report, imageReportLimit)
	if err != nil {
		return result, association, "unreadable_trivy_report"
	}
	if digest(report) != evidence.SHA256 {
		return result, association, "report_sha256_mismatch"
	}
	var manifest, index []byte
	if binding.Manifest != "" {
		manifest, err = readLocalImageFile(root, binding.Manifest, imageManifestLimit)
		if err != nil {
			return result, association, "unreadable_image_manifest"
		}
	}
	if binding.Index != "" {
		index, err = readLocalImageFile(root, binding.Index, imageIndexLimit)
		if err != nil {
			return result, association, "unreadable_image_index"
		}
	}
	result, checked, reason := platform.AssessImageReport(subject, image, evidence, report, manifest, index)
	if reason != "" {
		return result, association, reason
	}
	checked.BindingSHA256 = digest(raw)
	return result, checked, ""
}

func readLocalImageFile(root *os.Root, relative string, limit int64) ([]byte, error) {
	invalid := errors.New("invalid image evidence file")
	if len(relative) > 512 || !safeRelative(relative) || relative == "." || strings.ContainsFunc(relative, unicode.IsControl) {
		return nil, invalid
	}
	// Each component is checked from its parent root, keeping all opens inside
	// the binding directory and rejecting symlinked components.
	for strings.Contains(relative, "/") {
		component, rest, _ := strings.Cut(relative, "/")
		info, err := root.Lstat(component)
		if err != nil || !info.IsDir() {
			return nil, invalid
		}
		child, err := root.OpenRoot(component)
		if err != nil {
			return nil, invalid
		}
		defer child.Close()
		opened, err := child.Stat(".")
		if err != nil || !os.SameFile(info, opened) {
			return nil, invalid
		}
		root, relative = child, rest
	}
	info, err := root.Lstat(relative)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, invalid
	}
	file, err := root.Open(relative)
	if err != nil {
		return nil, invalid
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, invalid
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || len(data) == 0 || int64(len(data)) > limit {
		return nil, invalid
	}
	return data, nil
}
