package cli

import "testing"

// A line counts on the Python that the set is for, also when that is a newer one than the project has.
func TestPinSetLinesOnNewerPython(t *testing.T) {
	parallel(t)
	fakeTools(t)
	p := made()
	fix := p.Releases["a@2"]
	fix.Python = ">=3.10"
	p.Releases["a@2"] = fix
	for _, tc := range []struct{ python, condition, want string }{
		{"3.8", `python_version >= "3.9"`, "found; fix a 2; needed b 2; not checked c requirements.txt address"},
		{"3.8", `python_version < "3.9"`, "found; fix a 2; needed b 2"},
		{"3.12", `python_version < "3.9"`, "found; fix a 2; needed b 2"},
		{"3.12", `python_version >= "3.9"`, "found; fix a 2; needed b 2; not checked c requirements.txt address"},
	} {
		out, _ := setRun(t, p, map[string]string{".python-version": tc.python + "\n",
			"requirements.txt": "a==1\nb==1\nc @ https://example.com/c.zip ; " + tc.condition + "\n"})
		if got := setText(t, out); got != tc.want {
			t.Errorf("%s, %s:\ngot  %s\nwant %s", tc.python, tc.condition, got, tc.want)
		}
		if set := bundleFindings(t, out).Projects[0].PinSet; (tc.python == "3.8") != (set.Python == "3.11") {
			t.Errorf("%s: the set is for %s", tc.python, set.Python)
		}
	}
}
