package report

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func safePlatformValue(value string) bool {
	return len(value) <= 2048 && model.CleanText(value) == value
}

func safePlatformSource(source string) bool {
	if source == "" {
		return true
	}
	link, err := url.Parse(source)
	return err == nil && link.Scheme == "https" && link.Hostname() != "" && link.User == nil
}

func isPlatformSourceLink(source string) bool {
	return source != "" && safePlatformSource(source)
}

func safeRuntimeSource(source string) bool {
	return safePlatformSource(source) || relative(source) && safePlatformValue(source)
}

func validPlatform(p *model.Platform) bool {
	if p == nil {
		return true
	}
	if _, err := time.Parse(time.DateOnly, p.AsOf); err != nil || !digestPattern.MatchString(p.TableSHA256) ||
		p.Images == nil || p.Drivers == nil || p.Services == nil || p.Compatibility == nil ||
		slices.ContainsFunc(p.Limits, func(s string) bool { return !safePlatformValue(s) }) {
		return false
	}
	images := make(map[string]bool)
	for _, image := range p.Images {
		if image.ID == "" || images[image.ID] || !relative(image.File) || image.Line < 1 || image.Environment == "" ||
			!safePlatformValue(image.Reference) || !safePlatformValue(image.Repository) ||
			slices.ContainsFunc([]string{image.ID, image.Source, image.Role, image.State, image.Reason, image.Environment,
				image.Name, image.Tag, image.Digest, image.Platform}, func(s string) bool { return !safePlatformValue(s) }) {
			return false
		}
		images[image.ID] = true
	}
	for _, connection := range p.Connections {
		if !relative(connection.Project) || !relative(connection.File) || connection.Line < 1 ||
			connection.ImageID != "" && !images[connection.ImageID] {
			return false
		}
	}
	for _, driver := range p.Drivers {
		if !relative(driver.Project) || !relative(driver.Input) || driver.Package == "" || driver.Product == "" ||
			driver.RuntimeInput != "" && !relative(driver.RuntimeInput) ||
			driver.ReleaseAgeDays != nil && *driver.ReleaseAgeDays < 0 ||
			driver.OldLockedRelease != (driver.ReleaseAgeDays != nil && *driver.ReleaseAgeDays >= 365) ||
			slices.ContainsFunc([]string{driver.Package, driver.Product, driver.Version, driver.Ecosystem, driver.Scope,
				driver.Marker, driver.Role, driver.Runtime, driver.RuntimeVersion, driver.RuntimeConstraint, driver.ExtensionConstraint,
				driver.RuntimeOverride, driver.ExtensionOverride, driver.PublisherStatus, driver.Published, driver.Reason},
				func(s string) bool { return !safePlatformValue(s) }) {
			return false
		}
	}
	for _, r := range p.PHPRuntimes {
		if !relative(r.Project) || !safePlatformValue(r.Environment) || r.Environment == "" || !digestPattern.MatchString(r.SHA256) ||
			(r.PHP == "" && r.ExtMongoDB == "") || (r.PHP != "" && !model.IsVersion(r.PHP)) ||
			(r.ExtMongoDB != "" && !model.IsVersion(r.ExtMongoDB)) {
			return false
		}
	}
	for _, service := range p.Services {
		if !images[service.ImageID] || !safePlatformSource(service.Source) {
			return false
		}
	}
	for _, check := range p.Compatibility {
		if check.ImageID != "" && !images[check.ImageID] || !relative(check.Project) ||
			!safePlatformSource(check.Source) || !safeRuntimeSource(check.RuntimeSource) || !safeRuntimeSource(check.ExtensionSource) {
			return false
		}
	}
	return validImageOS(p.ImageOS, p.Images)
}

func summarizePlatform(b *strings.Builder, p *model.Platform) {
	if p == nil {
		return
	}
	fmt.Fprintf(b, "\n## Database and image declarations\n\n%d image declarations · %d database service declarations · %d locked driver records.\n",
		len(p.Images), len(p.Services), len(p.Drivers))
	for _, s := range p.Services {
		fmt.Fprintf(b, "\n- %s %s · %s · %s", markdown(s.Product), markdown(s.Version), markdown(s.Environment), markdown(s.Status))
		if s.EndOfLife != "" {
			fmt.Fprintf(b, " · End of life %s", markdown(s.EndOfLife))
		}
	}
	for _, row := range p.Compatibility {
		if row.Status == "incompatible" {
			fmt.Fprintf(b, "\n- %s %s · %s against %s in %s", markdown(row.Package), markdown(row.DriverVersion),
				markdown(row.Status), markdown(row.Server), markdown(row.Environment))
		}
	}
	for _, driver := range p.Drivers {
		if driver.OldLockedRelease || driver.PublisherStatus != "" {
			fmt.Fprintf(b, "\n- %s %s", markdown(driver.Package), markdown(driver.Version))
			if driver.OldLockedRelease {
				fmt.Fprintf(b, " · Old locked release, %d days since publication", *driver.ReleaseAgeDays)
			}
			if driver.PublisherStatus != "" {
				fmt.Fprintf(b, " · %s", markdown(statusLabel(driver.PublisherStatus)))
			}
		}
	}
	for _, image := range p.Images {
		if image.State == "floating" || image.State == "unresolved" {
			fmt.Fprintf(b, "\n- Image %s · %s · %s", markdown(image.File), markdown(image.Environment), markdown(image.State))
		}
	}
	for _, limit := range p.Limits {
		fmt.Fprintf(b, "\n- %s", markdown(limit))
	}
	b.WriteString("\n")
	summarizeImageOS(b, p.ImageOS, p.Images)
}
