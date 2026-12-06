package platform

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

//go:embed image-os-lifecycle.json
var imageLifecycleBytes []byte

const (
	debianLifecycleSource = "https://www.debian.org/releases/"
	alpineLifecycleSource = "https://www.alpinelinux.org/releases/"
)

type imageLifecycleRow struct {
	Name          string `json:"name"`
	Start         string `json:"start"`
	CommunityEnds string `json:"community_ends"`
	StandardEnds  string `json:"standard_ends"`
	ExtendedEnds  string `json:"extended_ends"`
	PaidEnds      string `json:"paid_ends"`
	After         string `json:"after"`
}

var imageLifecycle = loadImageLifecycle()

func loadImageLifecycle() (catalog struct {
	Checked string                       `json:"checked"`
	Debian  map[string]imageLifecycleRow `json:"debian"`
	Alpine  map[string]imageLifecycleRow `json:"alpine"`
}) {
	if err := json.Unmarshal(imageLifecycleBytes, &catalog); err != nil {
		panic("invalid embedded image OS lifecycle table")
	}
	return catalog
}

var versionedImageOS = regexp.MustCompile(`(?:^|-)(alpine|debian)([0-9]+(?:\.[0-9]+)*)(?:-|$)`)
var releaseNumber = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)*$`)

func DeclaredImageOS(image model.PlatformImage) *model.ImageOSVersion {
	tag := strings.ToLower(image.Tag)
	switch image.Repository {
	case "docker.io/library/debian", "docker.io/library/alpine":
		if first, _, _ := strings.Cut(tag, "-"); releaseNumber.MatchString(first) {
			return &model.ImageOSVersion{Distribution: strings.TrimPrefix(image.Repository, "docker.io/library/"), Release: first}
		}
	}
	if match := versionedImageOS.FindStringSubmatch(tag); match != nil {
		return &model.ImageOSVersion{Distribution: match[1], Release: match[2]}
	}
	var detected *model.ImageOSVersion
	for _, row := range imageLifecycle.Debian {
		if strings.Contains("-"+tag+"-", "-"+row.Name+"-") {
			if detected != nil {
				return nil
			}
			detected = &model.ImageOSVersion{Distribution: "debian", Release: row.Name}
		}
	}
	return detected
}

func RefreshImageLifecycle(report *model.ImageOSReport, now time.Time) {
	if report == nil {
		return
	}
	report.TableChecked = imageLifecycle.Checked
	report.TableSHA256 = strings.TrimPrefix(OCIHash(imageLifecycleBytes), "sha256:")
	date := now.UTC().Format(time.DateOnly)
	for i := range report.Declarations {
		if os := report.Declarations[i].Declared; os != nil {
			os.Lifecycle = assessImageLifecycle(*os, date)
		}
	}
	for i := range report.Subjects {
		if os := report.Subjects[i].Observed; os != nil {
			os.Lifecycle = assessImageLifecycle(*os, date)
		}
	}
}

func assessImageLifecycle(os model.ImageOSVersion, date string) model.ImageOSLifecycle {
	out := model.ImageOSLifecycle{Status: "unknown", Reason: "release_outside_lifecycle_table"}
	var row imageLifecycleRow
	switch os.Distribution {
	case "debian":
		out.Source = debianLifecycleSource
		major, _, _ := strings.Cut(os.Release, ".")
		row = imageLifecycle.Debian[major]
		if row.Start == "" {
			for _, candidate := range imageLifecycle.Debian {
				if candidate.Name == os.Release {
					row = candidate
					break
				}
			}
		}
	case "alpine":
		out.Source = alpineLifecycleSource
		parts := strings.Split(os.Release, ".")
		if len(parts) >= 2 {
			row = imageLifecycle.Alpine[strings.Join(parts[:2], ".")]
		}
	default:
		out.Reason = "distribution_outside_lifecycle_table"
		return out
	}
	if row.Start == "" || date < row.Start {
		return out
	}
	out.Reason = ""
	switch {
	case os.Distribution == "alpine" && (date < row.CommunityEnds || row.CommunityEnds == "" && date <= imageLifecycle.Checked):
		out.Status, out.SupportEnds = "main-and-community", row.CommunityEnds
	case date <= row.StandardEnds:
		out.Status, out.SupportEnds = "standard", row.StandardEnds
		if os.Distribution == "alpine" {
			out.Status = "main-only"
			if row.CommunityEnds == "" {
				out.Status, out.Reason = "main", "community_support_end_unknown"
			}
		}
	case date <= row.ExtendedEnds:
		out.Status, out.SupportEnds = "lts", row.ExtendedEnds
	case date <= row.PaidEnds:
		out.Status, out.SupportEnds = "third-party-paid-elts", row.PaidEnds
	case row.After != "":
		out.Status, out.SupportEnds = row.After, row.StandardEnds
	default:
		out.Status, out.SupportEnds = "end-of-life", row.StandardEnds
		if row.ExtendedEnds != "" {
			out.SupportEnds = row.ExtendedEnds
		}
	}
	return out
}
