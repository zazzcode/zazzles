package langpy

import "testing"

func TestPythonHandlerImportUnpackSlots(t *testing.T) {
	const prefix = aroundFlask + "def present(x):\n    return escape(x)\n@app.get('/card')\ndef card():\n    from fields import original as present\n    return '<p>' + "
	const req = "def original(req,suffix=''):\n    return req.args['q']\n"
	const field = "def second(prefix,item):\n    return item['name']\ndef original(x):\n    return second({'name':'fixed'}, *[{'name':x}])\n"
	for _, tc := range []struct{ name, call, helper, want string }{
		{"known request", "present(request, **{'suffix':'!'})", req, "raw"},
		{"named request", "present(req=request, **{'suffix':'!'})", req, "raw"},
		{"project later field", "present(request.args['q'])", field, "unknown"},
		{"multiple possible fields", "present(request.args['q'])", "def second(first,second):\n    return second['name']\ndef original(x):\n    return second(*[{'name':'fixed'},{'name':x}])\n", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": prefix + tc.call + "\n", "fields.py": tc.helper})
			out := usesOf(r, "xss_candidate", "")
			if len(out) != 1 || out[0].XSS.Protection != tc.want {
				t.Fatalf("want %s, got %v", tc.want, readingEntries(t, r))
			}
			if tc.want == "unknown" {
				count := 0
				for _, gap := range out[0].Gaps {
					if gap.Kind == "python_parameter_unresolved" {
						count++
					}
				}
				if count != 1 {
					t.Errorf("want one explanation at the unpacked call, got %d", count)
				}
			}
		})
	}
}
