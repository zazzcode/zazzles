package freshness

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// TestJavaUpstreamStatus states the status rule of a Java line on OpenJDK's pages alone.
func TestJavaUpstreamStatus(t *testing.T) {
	const (
		updates  = "https://openjdk.org/projects/jdk-updates/"
		archive  = "https://openjdk.org/projects/jdk-updates/archive.html"
		releases = "https://openjdk.org/projects/jdk/"
		jdk8u    = "https://wiki.openjdk.org/display/jdk8u/Main"
	)
	s := Embedded()
	for _, tc := range []struct{ version, when, status, reason, page string }{
		{"8", "2026-12-26", "supported", "upstream_only", jdk8u},
		{"1.8.0_292", "2026-12-26", "supported", "upstream_only", jdk8u},
		{"11", "2026-12-26", "supported", "upstream_only", updates},
		{"25", "2027-01-15", "supported", "upstream_only", updates},
		// OpenJDK still lists 26 as active: the release of 27 and six months decide.
		{"26", "2027-02-01", "eol", "not_long_term", releases},
		{"26", "2026-09-17", "eol", "not_long_term", releases},
		{"26", "2026-09-16", "supported", "upstream_only", releases},
		// No page of update releases lists 12.
		{"12", "2026-12-26", "eol", "not_long_term", releases},
		{"27", "2026-12-26", "supported", "upstream_only", updates},
		{"24", "2026-12-26", "eol", "upstream_retired", updates},
		{"9", "2026-12-26", "eol", "upstream_retired", archive},
		{"7", "2026-12-26", "eol", "upstream_retired", "https://openjdk.org/projects/jdk7u/"},
		{"6", "2026-12-26", "eol", "older_than_oldest_listed_eol", updates},
		{"40", "2026-12-26", "unknown", "line_newer_than_schedule", updates},
		{"latest", "2026-12-26", "unknown", "unparsable_version", updates},
	} {
		got := s.Status("java", tc.version, at(tc.when))
		if got.Status != tc.status || !slices.Equal(got.Reasons, []string{tc.reason}) {
			t.Errorf("java %s at %s: %+v, want %s %s", tc.version, tc.when, got, tc.status, tc.reason)
		}
		if source := s.LineSource("java", tc.version); source == nil || source.URL != tc.page || *source.Retrieved != "2026-12-26" {
			t.Errorf("java %s source %+v, want %s", tc.version, source, tc.page)
		}
	}
	var longTerm []string
	for _, line := range s.Runtime("java").Lines {
		if line.LongTerm {
			longTerm = append(longTerm, line.Line)
		}
	}
	if !slices.Equal(longTerm, []string{"8", "11", "17", "21", "25"}) {
		t.Errorf("long-term lines %v", longTerm)
	}
}

func TestJavaLine(t *testing.T) {
	for _, tc := range []struct {
		version, line string
		exact         bool
	}{
		{"8", "8", false}, {"1.8", "8", false}, {"8.0", "8", false}, {"1.17", "17", false}, {"21-ea", "21", false},
		{"17.0.9", "17", true}, {"1.8.0_292", "8", true}, {"8u292-b10", "8", true}, {"21.0.2-tem", "21", true},
		{"temurin-21.0.2+13.0.LTS", "21", true}, {"openjdk64-11.0.2", "", false}, {"corretto-17", "17", false},
		{"", "", false}, {"latest", "", false}, {"17.x", "", false}, {"[17,18)", "", false}, {">=17", "", false},
		{"8, 11", "", false}, {"0", "", false}, {"22.3.r17-grl", "", false}, {"graalvm-22.3.1+java17", "", false},
		{"graalvm-ce-java11-21.3.0", "", false}, {"${jdk.level}", "", false},
		// The number of these names is the product's. The first two hold Java 21.
		{"23.1.13.1+1-nik", "", false}, {"23.1.13.1-fx+1-nik", "", false}, {"24.2.0.0-mandrel", "", false}, {"graalvm-19.0.0", "", false},
		{"mandrel-23.1.6.0-Final+java21", "", false}, {"22.3.1.fx-nik", "", false},
		// Names that no list has, also beside a listed one.
		{"25-acmejdk", "", false}, {"acme-jdk-17.0.9", "", false}, {"temurin-acme-17.0.9", "", false}, {"temurin-17.0.9-acme", "", false},
		{"acme-17.0.9-tem", "", false}, {"17.0.9+9-Acme-1", "", false}, {"jre-17", "", false}, {"22.3.1+java17", "", false},
		// A name that is joined to the digits of the build is a name too.
		{"23.1.13.1+1nik", "", false}, {"23.1.13.1+1_nik", "", false}, {"22.3.1+17.java11", "", false},
		// Words of the version and of its packaging are no names.
		{"25+36-LTS", "25", false}, {"17.0.9+11-LTS-201", "17", true}, {"28.0.0.0+ea.29-open", "28", true}, {"22-ea+31", "22", false},
		{"21.0.13.1-crac+6-librca", "21", true}, {"11.0.33.0-fx+10-zulu", "11", true}, {"zulu-jre-javafx-8.50.0.21", "8", true},
		{"semeru-openj9-8u302-b08_openj9-0.27.0", "8", true}, {"adoptopenjdk-jre-openj9-large_heap-11.0.11+9", "11", true},
		{"kona-17.0.19.b1", "17", true}, {"jetbrains-jre-21.0.7b1034.51", "21", true}, {"25.6.5.1-graalce", "25", true},
		{"17.0.12.fx-zulu", "17", true}, {"14.0.2.fx-librca", "14", true}, {"21.0.5.crac-zulu", "21", true},
	} {
		if line, exact := JavaLine(tc.version); line != tc.line || exact != tc.exact {
			t.Errorf("%q: line %q exact %t, want %q %t", tc.version, line, exact, tc.line, tc.exact)
		}
	}
}

// TestJavaVendorNames states every name whose number is Java's version. A name that is added to the
// list or lost from it fails here; the table of vendors in specification 37h is the source.
func TestJavaVendorNames(t *testing.T) {
	suffixes := strings.Fields("albba amzn dragonwell graal graalce jbr kona librca ms open oracle sapmchn sem tem zulu")
	prefixes := strings.Fields("adoptopenjdk corretto dragonwell graalvm-community jetbrains kona liberica microsoft openjdk oracle " +
		"oracle-graalvm sapmachine semeru temurin zulu")
	if got := slices.Sorted(maps.Keys(javaSuffixes)); !slices.Equal(got, suffixes) {
		t.Errorf("suffixes %v", got)
	}
	if got := slices.Sorted(maps.Keys(javaPrefixes)); !slices.Equal(got, prefixes) {
		t.Errorf("prefixes %v", got)
	}
	texts := []string{}
	for _, name := range suffixes {
		texts = append(texts, "17.0.21-"+name, "17.0.21.1+1-"+name)
	}
	for _, name := range prefixes {
		texts = append(texts, name+"-17.0.21", name+"-musl-17.0.21+10", strings.ToUpper(name)+"-17.0.21")
	}
	for _, word := range strings.Fields("jre musl openj9 large_heap certified javafx crac lite fiber") {
		texts = append(texts, "zulu-"+word+"-17.0.21")
	}
	for _, text := range texts {
		if line, exact := JavaLine(text); line != "17" || !exact {
			t.Errorf("%q: line %q exact %t", text, line, exact)
		}
	}
}

// TestJavaScheduleIsOptional keeps the snapshots of older bundles valid, and refuses Java lines
// without an upstream state, a listed page or a neighbor.
func TestJavaScheduleIsOptional(t *testing.T) {
	if Legacy().Runtime("java") != nil || Legacy().Validate() != nil || Legacy().LineSource("java", "8") != nil {
		t.Fatal("a snapshot without Java is not read as one")
	}
	for name, change := range map[string]func(rt *RuntimeSchedule){
		"upstream": func(rt *RuntimeSchedule) { rt.Lines[1].Upstream = "" },
		"page":     func(rt *RuntimeSchedule) { rt.Lines[1].Page = "https://example.org/" },
		"gap":      func(rt *RuntimeSchedule) { rt.Lines = slices.Delete(rt.Lines, 3, 4) },
	} {
		s, err := LoadSnapshot(Embedded().Bytes())
		if err != nil {
			t.Fatal(err)
		}
		change(s.Runtime("java"))
		s.raw = Canonical(s)
		if err := s.Validate(); err == nil || !strings.HasPrefix(err.Error(), "schedule_") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
