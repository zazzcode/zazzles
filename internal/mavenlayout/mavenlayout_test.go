package mavenlayout

import "testing"

func TestBelowTarget(t *testing.T) {
	for file, want := range map[string]bool{
		"pom.xml": false, "target/pom.xml": true, "app/target/classes/META-INF/pom.xml": true,
		"targets/pom.xml": false, "my-target/pom.xml": false, "app/target": false,
	} {
		if got := BelowTarget(file); got != want {
			t.Errorf("%s: %v", file, got)
		}
	}
}
