package model

import "testing"

func TestPreRelease(t *testing.T) {
	for version, want := range map[string]bool{
		"1.0-rc-1": true, "1.0-M1": true, "2.0.0-alpha1": true, "1.0-beta-2": true, "1.0-SNAPSHOT": true, "1.0-b12": true,
		"1.0": false, "2.3.1.RELEASE": false, "2.0.Final": false, "33.8.0-jre": false, "1.0-sp-1": false, "20190722": false,
		"Neumann-SR1": false, "": false,
	} {
		if MavenPreRelease(version) != want {
			t.Errorf("MavenPreRelease(%q) is not %v", version, want)
		}
	}
}

func TestEligible(t *testing.T) {
	for _, c := range []struct {
		installed, release string
		want               bool
	}{
		{"2.3.1.RELEASE", "2.3.12.RELEASE", true},
		{"2.3.1.RELEASE", "2.4.0", true},
		{"1.9", "2.0.Final", true},
		{"32.0.0-jre", "33.8.0-jre", true},
		{"32.0.0-jre", "33.8.0-android", false},
		{"32.0.0-jre", "33.8.0-rc1", false},
		{"19.0", "33.8.0-jre", false},
		{"9.4.0.jre8", "9.5.0.jre8", true},
		{"9.4.0.jre8", "9.5.0.jre11", false},
		{"9.4.29.v20200521", "9.4.42.v20210604", true},
		{"9.4.29.v20200521", "9.4.42.v20210604-beta", false},
		{"1.0-rc-1", "1.0-rc-1", false},
		{"Neumann-SR1", "Neumann-SR9", false},
		{"1.0", "[1.0,2.0)", false},
		{"1.6.1", "20040902.021138", false},
		{"20040902.021138", "20040903.1", true},
		{"20190722", "20231013", true},
		{"20190722", "99999.1", false},
		{"20190722", "20231013-beta", false},
	} {
		if got := MavenEligible(c.installed, c.release); got != c.want {
			t.Errorf("MavenEligible(%q, %q) is %v", c.installed, c.release, got)
		}
	}
}
