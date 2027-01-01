package langpy

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The qualified fallback has its own vocabulary. In particular a bound
// logger accepts .warn(), but an imported warn with no method misses.
func TestPythonLogMethods(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		standard, fallback, packaged bool
	}{
		{"critical", true, true, true},
		{"debug", true, true, true},
		{"error", true, true, true},
		{"exception", true, true, true},
		{"info", true, true, true},
		{"log", true, true, true},
		{"warn", true, false, true},
		{"warning", true, true, true},
		{"fatal", false, false, true},
		{"notice", false, false, true},
		{"success", false, false, true},
		{"trace", false, false, true},
		{"Info", false, false, false},
		{"warned", false, false, false},
		{"other", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, "from kit import logger\ndef f(body):\n    logger."+tc.name+"(body)\n")
			f := pythonWitnessTestFlow(s, m, new(int))
			call := finalNameCalls(t, m.funcs["f"], 1)[0]
			check := func(site string, got, want bool) {
				t.Helper()
				if got != want {
					t.Errorf("%s matched %v, want %v", site, got, want)
				}
			}
			check("standard", f.logger("", "", pythonValue{binding: "logger"}, tc.name), tc.standard)
			check("qualified method", f.logger("logging.other", "", pythonValue{}, tc.name), tc.standard)
			check("qualified fallback", f.logger("logging."+tc.name, "", pythonValue{}, ""), tc.fallback)
			check("unprefixed fallback", f.logger(tc.name, "", pythonValue{binding: "logger"}, "other"), tc.fallback)
			check("package", f.logger("logging.info", "", pythonValue{binding: pyPackageLogger}, tc.name), tc.packaged)
			check("unbound", f.logger("other."+tc.name, "", pythonValue{}, tc.name), false)
			check("attribute", s.sensitiveLogCall(m, call), tc.standard)
			check("package chain", f.packageLogger(call, 0), !tc.packaged)
			holds, sites, _ := s.dangerousFunctions()
			key := pythonDefinition{m, m.funcs["f"]}.key()
			if holds[key] != tc.standard || len(sites[key]) != 0 && !tc.standard {
				t.Errorf("selection for %s: %v, sites %v", key, holds, sites)
			} else if tc.standard && (len(sites[key]) != 1 || sites[key][0] != parse.Span(m.file, call)) {
				t.Errorf("sites for %s: %v, want only %v", key, sites, parse.Span(m.file, call))
			}
		})
	}
}

func TestPythonLogPrecedence(t *testing.T) {
	f := &pythonFlow{module: &pythonModule{}}
	for _, tc := range []struct {
		label, q, binding, method string
		want                      bool
	}{
		{"directWins", "logging.trace", "logger", "warn", true},
		{"fallbackAfterMiss", "logging.info", "", "notice", true},
		{"packageMiss", "logging.info", pyPackageLogger, "", false},
		{"onlyOnePrefix", "logging.logging.info", "logger", "", false},
		{"wrongQualifier", "other.info", "logger", "", false},
		{"noPrefix", "info", "", "", false},
		{"case", "Logging.info", "", "info", false},
		{"empty", "", "logger", "", false},
		{"qualifiedAsMethod", "", "logger", "logging.info", false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			if got := f.logger(tc.q, "", pythonValue{binding: tc.binding}, tc.method); got != tc.want {
				t.Errorf("matched %v, want %v", got, tc.want)
			}
		})
	}
	pkg := pythonValue{binding: pyPackageLogger}
	if !f.logger("", "print", pkg, "other") {
		t.Error("builtin print lost precedence")
	}
	f.env = map[string]pythonValue{"print": {}}
	if f.logger("", "print", pkg, "other") {
		t.Error("shadowed print matched")
	}
}
