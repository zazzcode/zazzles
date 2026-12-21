package platform

import (
	"cmp"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	mongoProduct = "mongodb"
	mongoPHP     = "mongodb/mongodb"
	mongoPHPExt  = "ext-mongodb"
	phpEcosystem = "php"
)

//go:embed compatibility-mongodb.json
var compatibilityData []byte

type versionRule struct {
	Min           string   `json:"min"`
	Max           string   `json:"max"`
	Supported     []string `json:"supported"`
	Partial       []string `json:"partial"`
	MinimumPeer   string   `json:"minimum_peer"`
	MinimumSource string   `json:"minimum_source"`
	Source        string   `json:"source"`
}

type phpRequirement struct {
	Runtime   string `json:"runtime"`
	Extension string `json:"extension"`
	Source    string `json:"source"`
}

type compatibilityTable struct {
	Checked         string                    `json:"checked"`
	LifecycleSource string                    `json:"lifecycle_source"`
	EndOfLife       map[string]string         `json:"end_of_life"`
	Server          map[string][]versionRule  `json:"server_rules"`
	Runtime         map[string][]versionRule  `json:"runtime_rules"`
	PHPJointServer  []versionRule             `json:"php_joint_server_rules"`
	PHP             map[string]phpRequirement `json:"php_requirements"`
}

var mongoCompatibility = readCompatibilityTable()

func readCompatibilityTable() compatibilityTable {
	var table compatibilityTable
	if err := json.Unmarshal(compatibilityData, &table); err != nil {
		panic(err)
	}
	return table
}

// CompatibilityDataSHA256 binds compatibility results to the embedded vendor projection.
func CompatibilityDataSHA256() string {
	digest := sha256.Sum256(compatibilityData)
	return hex.EncodeToString(digest[:])
}

var mongoTag = regexp.MustCompile(`^([0-9]+\.[0-9]+(?:\.[0-9]+)?)(?:-(?:focal|jammy|noble|bionic|xenial|windowsservercore(?:-ltsc[0-9]{4})?))?$`)

func mongoImage(repository string) bool {
	repository = strings.TrimPrefix(repository, "docker.io/")
	switch repository {
	case "mongo", "library/mongo", "mongodb/mongodb-community-server", "mongodb/mongodb-enterprise-server":
		return true
	default:
		return false
	}
}

func serverDeclarations(images []model.PlatformImage, asOf time.Time) []model.PlatformService {
	var services []model.PlatformService
	for _, image := range images {
		if !mongoImage(image.Repository) {
			continue
		}
		service := model.PlatformService{
			ImageID: image.ID, Product: mongoProduct, Environment: image.Environment,
			Status: "unknown", Reason: "server_version_unresolved",
		}
		if match := mongoTag.FindStringSubmatch(image.Tag); len(match) > 0 && image.State != "unresolved" {
			service.Version = match[1]
			service.Source, service.Checked = mongoCompatibility.LifecycleSource, mongoCompatibility.Checked
			release, _ := parseCompatibilityVersion(service.Version)
			service.EndOfLife = mongoCompatibility.EndOfLife[release.minorLine()]
			service.Status, service.Reason = serviceLifecycle(service.EndOfLife, asOf)
		}
		services = append(services, service)
	}
	slices.SortFunc(services, func(a, b model.PlatformService) int { return cmp.Compare(a.ImageID, b.ImageID) })
	return services
}

func serviceLifecycle(date string, asOf time.Time) (string, string) {
	end, err := time.Parse(time.DateOnly, date)
	if err != nil || asOf.IsZero() {
		return "unknown", "lifecycle_date_unavailable"
	}
	checked, _ := time.Parse(time.DateOnly, mongoCompatibility.Checked)
	if asOf.UTC().After(checked.AddDate(0, 0, 180)) {
		return "unknown", "lifecycle_evidence_stale"
	}
	day, _ := time.Parse(time.DateOnly, asOf.UTC().Format(time.DateOnly))
	if day.After(end) {
		return "end-of-life", "published_end_of_life_passed"
	}
	return "supported", ""
}

// Evaluate matches declared MongoDB releases against published pairing and lifecycle evidence.
// The results distinguish an association inferred from the product from a linked declaration.
func Evaluate(images []model.PlatformImage, drivers []model.PlatformDriver, connections []model.PlatformConnection,
	runtimes []model.PHPRuntimeEvidence, projects []model.Project, asOf time.Time, groups ...model.CandidateGroupSummary,
) (services []model.PlatformService, checks []model.PlatformCompatibility) {
	services = serverDeclarations(images, asOf)
	seen := make(map[model.PlatformCompatibility]bool)
	for _, driver := range drivers {
		if driver.Product != mongoProduct {
			continue
		}
		appendDriverChecks(seen, driver, services, connections, runtimes, projects, groups)
	}
	for _, runtime := range runtimes {
		if runtime.ExtMongoDB == "" {
			continue
		}
		driver := model.PlatformDriver{
			Project: runtime.Project, Ecosystem: phpEcosystem, Product: mongoProduct,
			Package: mongoPHPExt, Version: runtime.ExtMongoDB, Runtime: "php", RuntimeVersion: runtime.PHP,
		}
		targets := associatedServices(driver, services, connections)
		matched := false
		for _, target := range targets {
			if target.service.Environment != runtime.Environment {
				continue
			}
			seen[driverCheck(driver, target, runtime, false)] = true
			matched = true
		}
		if !matched {
			target := associatedService{service: model.PlatformService{Environment: runtime.Environment}, strength: "unresolved"}
			seen[driverCheck(driver, target, runtime, false)] = true
		}
	}
	checks = make([]model.PlatformCompatibility, 0, len(seen))
	for check := range seen {
		checks = append(checks, check)
	}
	slices.SortFunc(checks, compareChecks)
	return services, checks
}

type associatedService struct {
	service  model.PlatformService
	strength string
}

func associatedServices(driver model.PlatformDriver, services []model.PlatformService,
	connections []model.PlatformConnection,
) []associatedService {
	linked := make(map[string]map[string]bool)
	for _, connection := range connections {
		if connection.Project != driver.Project || connection.Product != driver.Product || connection.ImageID == "" {
			continue
		}
		if linked[connection.Environment] == nil {
			linked[connection.Environment] = map[string]bool{}
		}
		linked[connection.Environment][connection.ImageID] = true
	}
	var results []associatedService
	for _, service := range services {
		association := "possible"
		if known := linked[service.Environment]; len(known) > 0 {
			if !known[service.ImageID] {
				continue
			}
			association = "linked"
		}
		results = append(results, associatedService{service: service, strength: association})
	}
	return results
}

func appendDriverChecks(seen map[model.PlatformCompatibility]bool, driver model.PlatformDriver, services []model.PlatformService,
	connections []model.PlatformConnection, runtimes []model.PHPRuntimeEvidence, projects []model.Project, groups []model.CandidateGroupSummary,
) {
	targets := associatedServices(driver, services, connections)
	if len(targets) == 0 {
		targets = []associatedService{{strength: "unresolved"}}
	}
	candidates := driverCandidates(driver, projects, groups)
	for _, target := range targets {
		runtime := matchingPHP(runtimes, driver, target.service.Environment)
		seen[driverCheck(driver, target, runtime, false)] = true
		for _, candidate := range candidates {
			hypothesis := driver
			hypothesis.Version, hypothesis.RuntimeConstraint, hypothesis.ExtensionConstraint = candidate, "", ""
			seen[driverCheck(hypothesis, target, runtime, true)] = true
		}
	}
}

func driverCandidates(driver model.PlatformDriver, projects []model.Project, groups []model.CandidateGroupSummary) []string {
	var targets []string
	for _, group := range groups {
		_, exact := parseCompatibilityVersion(group.Target)
		if exact && group.Target != driver.Version && group.Project == driver.Project && group.Ecosystem == driver.Ecosystem &&
			group.Package == driver.Package && group.Current == driver.Version {
			targets = append(targets, group.Target)
		}
	}
	for _, project := range projects {
		if project.Dir != driver.Project || project.Ecosystem != driver.Ecosystem {
			continue
		}
		for _, library := range project.Libraries {
			fix := library.Fix
			_, exact := parseCompatibilityVersion(fix.Target)
			if !exact || fix.Target == driver.Version {
				continue
			}
			switch {
			case library.Name == driver.Package && library.Version == driver.Version &&
				(fix.Package == "" || fix.Package == driver.Package):
				targets = append(targets, fix.Target)
			case fix.Package == driver.Package && slices.ContainsFunc(library.Paths, func(path model.Path) bool {
				return slices.Contains(path.Chain, driver.Package)
			}):
				targets = append(targets, fix.Target)
			}
		}
	}
	slices.Sort(targets)
	return slices.Compact(targets)
}

func matchingPHP(runtimes []model.PHPRuntimeEvidence, d model.PlatformDriver, environment string) model.PHPRuntimeEvidence {
	if d.Ecosystem == phpEcosystem {
		for _, runtime := range runtimes {
			if runtime.Project == d.Project && runtime.Environment == environment {
				return runtime
			}
		}
	}
	return model.PHPRuntimeEvidence{}
}

func driverCheck(driver model.PlatformDriver, target associatedService, runtime model.PHPRuntimeEvidence,
	candidate bool,
) model.PlatformCompatibility {
	check := model.PlatformCompatibility{
		Project: driver.Project, Package: driver.Package, DriverVersion: driver.Version, Candidate: candidate,
		ImageID: target.service.ImageID, Environment: target.service.Environment, Server: target.service.Version,
		Association: target.strength, Status: "unknown", Checked: mongoCompatibility.Checked,
	}
	check.Status, check.Source = evaluateVersionPair(mongoCompatibility.Server[driver.Package], driver.Version, check.Server, false)
	if check.Status == "unknown" {
		check.Reason = compatibilityReason(driver, target)
	}
	switch {
	case model.NodeEcosystem(driver.Ecosystem) || driver.Ecosystem == "python":
		if driver.RuntimeVersion != "" {
			check.RuntimeBasis = "repository_declaration"
		}
		check.RuntimeStatus, check.RuntimeSource = evaluateVersionPair(mongoCompatibility.Runtime[driver.Package], driver.Version,
			driver.RuntimeVersion, driver.Ecosystem != "python")
	case driver.Ecosystem == phpEcosystem:
		evaluatePHP(&check, driver, runtime)
	}
	return check
}

func compatibilityReason(driver model.PlatformDriver, target associatedService) string {
	switch {
	case target.service.ImageID == "":
		return "server_declaration_unavailable"
	case target.service.Version == "":
		return "server_version_unresolved"
	case driver.Version == "":
		return "driver_version_unresolved"
	case driver.Role == "wrapper":
		return "wrapper_requires_driver_evidence"
	default:
		return "published_pair_unavailable"
	}
}

func evaluatePHP(check *model.PlatformCompatibility, driver model.PlatformDriver, observed model.PHPRuntimeEvidence) {
	runtimeRequirement, extensionRequirement := driver.RuntimeConstraint, driver.ExtensionConstraint
	if driver.Package == mongoPHP {
		known := mongoCompatibility.PHP[strings.TrimPrefix(driver.Version, "v")]
		if runtimeRequirement == "" {
			runtimeRequirement = known.Runtime
			check.RuntimeSource = known.Source
		} else {
			check.RuntimeSource = driver.Input
		}
		if extensionRequirement == "" {
			extensionRequirement = known.Extension
			check.ExtensionSource = known.Source
		} else {
			check.ExtensionSource = driver.Input
		}
	}
	if observed.PHP != "" {
		check.RuntimeBasis = "caller_supplied"
	}
	check.RuntimeStatus = composerPair(observed.PHP, runtimeRequirement)
	check.ExtensionStatus = composerPair(observed.ExtMongoDB, extensionRequirement)
	if driver.Package == mongoPHP && check.Status == "unknown" && check.ExtensionStatus == "supported" &&
		sameMinorRelease(driver.Version, observed.ExtMongoDB) {
		status, source := evaluateVersionPair(mongoCompatibility.PHPJointServer, driver.Version, check.Server, false)
		if status != "unknown" {
			check.Status, check.Source, check.Reason = status, source, ""
		}
	}
	if driver.Package == mongoPHPExt && driver.Version != "" {
		check.ExtensionStatus = ""
	}
}

func compareChecks(a, b model.PlatformCompatibility) int {
	return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.Package, b.Package),
		cmp.Compare(a.Environment, b.Environment), cmp.Compare(a.ImageID, b.ImageID),
		cmp.Compare(a.DriverVersion, b.DriverVersion), cmp.Compare(a.Association, b.Association),
		cmp.Compare(a.Status, b.Status), cmp.Compare(a.RuntimeStatus, b.RuntimeStatus),
		cmp.Compare(a.RuntimeBasis, b.RuntimeBasis),
		cmp.Compare(a.ExtensionStatus, b.ExtensionStatus), cmp.Compare(a.Reason, b.Reason),
		cmp.Compare(a.Source, b.Source), cmp.Compare(a.RuntimeSource, b.RuntimeSource),
		cmp.Compare(a.ExtensionSource, b.ExtensionSource), cmp.Compare(a.Checked, b.Checked),
		cmp.Compare(boolSort(a.Candidate), boolSort(b.Candidate)))
}

func boolSort(value bool) int {
	if value {
		return 1
	}
	return 0
}
