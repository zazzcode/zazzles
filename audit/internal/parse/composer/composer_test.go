package composer

import (
	"slices"
	"testing"
)

func TestComposerReader(t *testing.T) {
	versions, dev, err := ReadLockfile(fixture(t, "vuln-symfony/composer.lock"))
	if err != nil {
		t.Fatal(err)
	}
	direct, err := ReadManifest(fixture(t, "vuln-symfony/composer.json"))
	if err != nil {
		t.Fatal(err)
	}
	e := Read(fixture(t, "outputs/trimmed.json"), versions, dev, direct)
	if e.Partial || len(e.Libraries) != 3 {
		t.Fatalf("unexpected reader output: %+v", e)
	}
	var withAdvisories, withReplacement, withoutReplacement bool
	for _, l := range e.Libraries {
		if len(l.Advisories) > 0 {
			withAdvisories = true
			if len(l.Advisories) != 2 || len(l.Fix.Unresolved) != 2 || l.Fix.Available {
				t.Fatalf("advisories or fix: %+v", l)
			}
			var withoutCVE bool
			for _, a := range l.Advisories {
				withoutCVE = withoutCVE || !slices.ContainsFunc(a.IDs, func(s string) bool {
					return len(s) >= 4 && s[:4] == "CVE-"
				})
				if len(a.IDs) < 2 || a.Title == "" || a.URL == "" || a.Affected == "" || a.Severity == "" {
					t.Fatalf("missing advisory fields: %+v", a)
				}
			}
			if !withoutCVE {
				t.Fatal("advisory without a CVE disappeared")
			}
		}
		if l.Abandoned != nil {
			withReplacement = withReplacement || l.Abandoned.Replacement == "Symfony"
			withoutReplacement = withoutReplacement || l.Abandoned.Replacement == ""
		}
	}
	if !withAdvisories || !withReplacement || !withoutReplacement {
		t.Fatalf("missing evidence: %+v", e)
	}
	e = Read(fixture(t, "outputs/clean.json"), versions, dev, direct)
	if e.Partial || len(e.Libraries) != 0 {
		t.Fatalf("clean output: %+v", e)
	}
	e = Read(fixture(t, "outputs/policy.json"), versions, dev, direct)
	if !e.Partial || len(e.Libraries) != 1 || e.Libraries[0].Abandoned == nil {
		t.Fatalf("policy output lost available evidence: %+v", e)
	}
}
