package maven

import (
	"regexp"
	"slices"
	"strings"

	"deps.dev/util/maven"
)

// verdict is what the files of a project say about a profile.
type verdict int

const (
	notMet      verdict = iota // it has no condition, or a condition is not met
	met                        // every condition is met
	noJavaLevel                // it has a JDK condition and the project states no Java level
	notRead                    // a condition that the files cannot answer
)

// judged is a profile with its verdict and whether it is applied.
type judged struct {
	profile maven.Profile
	verdict verdict
	active  bool
}

// judgeProfiles decides which profiles of one POM are active. As in Maven, a profile that is
// active by default counts only when no other profile of the same POM is active.
func judgeProfiles(profiles []maven.Profile, javaLevel string) []judged {
	result := make([]judged, len(profiles))
	someMet := false
	for i, profile := range profiles {
		result[i] = judged{profile: profile, verdict: judge(profile.Activation, javaLevel)}
		result[i].active = result[i].verdict == met
		someMet = someMet || result[i].active
	}
	for i := range result {
		byDefault := result[i].verdict == notMet && result[i].profile.Activation.ActiveByDefault.Boolean()
		result[i].active = result[i].active || byDefault && !someMet
	}
	return result
}

// judge evaluates a condition only when the files answer it: a Java level and properties. The
// computer that audits says nothing about the one that builds, so a condition on the operating
// system or on a file decides the verdict whatever the other conditions say.
func judge(activation maven.Activation, javaLevel string) verdict {
	jdk, property := string(activation.JDK), activation.Property
	switch {
	case activation.OS != (maven.ActivationOS{}), activation.File != (maven.ActivationFile{}),
		holdsProperty(jdk), holdsProperty(string(property.Name)), holdsProperty(string(property.Value)):
		return notRead
	case jdk != "" && javaLevel == "":
		return noJavaLevel
	case jdk == "" && property == (maven.ActivationProperty{}):
		return notMet
	}
	if jdk != "" {
		// Maven reads a leading "!" as "not"; the library does not know it.
		condition, negated := strings.CutPrefix(jdk, "!")
		holds, err := conditionHolds(maven.Activation{JDK: maven.String(condition)}, javaLevel)
		if err != nil {
			return notRead
		}
		if holds == negated {
			return notMet
		}
	}
	if property != (maven.ActivationProperty{}) {
		if holds, err := conditionHolds(maven.Activation{Property: property}, "1"); err != nil || !holds {
			return notMet
		}
	}
	return met
}

// conditionHolds asks the library about one condition. It evaluates none without a Java version.
func conditionHolds(activation maven.Activation, java string) (bool, error) {
	marker := maven.Properties{Properties: []maven.Property{{Name: "active"}}}
	probe := maven.Project{Profiles: []maven.Profile{{Activation: activation, Properties: marker}}}
	err := probe.MergeProfiles(java, maven.ActivationOS{})
	return len(probe.Properties.Properties) > 0, err
}

// changesModel reports whether a profile holds anything that this package would apply.
func changesModel(p maven.Profile) bool {
	return len(p.Properties.Properties)+len(p.DependencyManagement.Dependencies)+len(p.Dependencies)+len(p.Repositories) > 0
}

// changesRequirements reports whether a profile holds anything that changes what a POM requires:
// a management entry, a property that a text of the model reads, or a declaration. For the POM of
// a package only a declaration that Maven follows counts; for the file itself every one does.
func changesRequirements(p maven.Profile, m *model, ofPackage bool) bool {
	if len(p.DependencyManagement.Dependencies) > 0 {
		return true
	}
	if slices.ContainsFunc(p.Dependencies, func(d maven.Dependency) bool { return !ofPackage || followed(d) }) {
		return true
	}
	return slices.ContainsFunc(p.Properties.Properties, func(property maven.Property) bool { return m.properties.asked[property.Name] })
}

// defaultProfile is Maven's own name for a profile without an id.
const defaultProfile = "default"

func profileName(p maven.Profile) string {
	if p.ID == "" {
		return defaultProfile
	}
	return string(p.ID)
}

// javaLevelProperties are the places that state the Java level, the first one first (D-3).
var javaLevelProperties = []string{"maven.compiler.release", "maven.compiler.target", "java.version"}

var numericVersion = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*$`)

// javaLevelOf returns the level that a merged POM states and the property that states it. A level
// below 9 has the old form 1.8, which conditions on old versions use.
func javaLevelOf(m *model) (level, property string) {
	for _, name := range javaLevelProperties {
		feature := javaFeature(m.text("${" + name + "}"))
		if feature == "" {
			continue
		}
		if len(feature) == 1 && feature < "9" {
			feature = "1." + feature
		}
		return feature, name
	}
	return "", ""
}

// javaFeature returns the Java line that a numeric level names: 8 for 1.8, 8 and 8.0. It is empty
// when the text names none.
func javaFeature(level string) string {
	if !numericVersion.MatchString(level) {
		return ""
	}
	numbers := strings.Split(level, ".")
	feature := strings.TrimLeft(numbers[0], "0")
	if feature == "1" && len(numbers) > 1 {
		feature = strings.TrimLeft(numbers[1], "0")
	}
	return feature
}
