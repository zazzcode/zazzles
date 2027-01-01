package langpy

import "testing"

func BenchmarkPythonRegexFlags(b *testing.B) {
	for _, tc := range []struct {
		name, option, flags string
		match               bool
	}{
		{"None", "", "", true},
		{"Short", ", re.I", "i", true},
		{"Long", ", re.IGNORECASE", "i", true},
		{"Mixed", ", re.M | re.I | re.IGNORECASE | re.M", "miim", true},
		{"First", ", other.I | re.M", "", false},
		{"Last", ", re.M | other.I", "", false},
	} {
		expr := "re.match(r'a', x" + tc.option + ")"
		b.Run("helper"+tc.name, func(b *testing.B) {
			f, call := regexFlagCall(b, expr)
			nodes, values, _ := f.callArguments(call)
			v, ok := f.regexMatch(call, "re.match", nodes, values)
			if ok != tc.match || ok && (v.regex == nil || v.regex.flags != tc.flags) {
				b.Fatal("wrong helper result")
			}
			b.ReportAllocs()
			for b.Loop() {
				f.regexMatch(call, "re.match", nodes, values)
			}
		})
		b.Run("caller"+tc.name, func(b *testing.B) {
			f, call := regexFlagCall(b, expr)
			v := f.call(call)
			if (v.regex != nil) != tc.match || tc.match && v.regex.flags != tc.flags {
				b.Fatal("wrong caller result")
			}
			b.ReportAllocs()
			for b.Loop() {
				f.call(call)
			}
		})
	}
}
