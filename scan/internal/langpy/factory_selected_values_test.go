package langpy

import "testing"

func TestPythonFactoryCaptureSelection(t *testing.T) {
	const open, raw = "GET /v0 xss=unknown", "GET /v0 xss=raw"
	const safeText = "'<p>{{ q }}</p>'"
	const rawText = "'<p>{{ q|safe }}</p>'"
	const choices = "[[" + safeText + "],[" + rawText + "]][i]"
	const install = "def install(i):\n    if os.environ.get('RAW'):\n        i = 1\n"
	for name, body := range map[string]string{
		"list":               "    wire(" + choices + "[0])",
		"field":              "    wire([{'p':" + safeText + "},{'p':" + rawText + "}][i]['p'])",
		"through assignment": "    pages = " + choices + "\n    wire(pages[0])",
		"iteration":          "    for page in " + choices + ":\n        wire(page)",
		"selected twice":     "    wire([" + choices + ",[" + rawText + "]][0][0])",
		"rebound list":       "    pages = [" + safeText + "]\n    if os.environ.get('T'):\n        pages = [" + rawText + "]\n    wire(pages[0])",
	} {
		t.Run(name, func(t *testing.T) {
			checkEntries(t, around(aroundFlask, "card", "", aroundPage, install+body+"\ninstall(0)\n"), open)
		})
	}
	const independent = "    wire([" + choices + ",[" + rawText + "]][1][0])\ninstall(0)\n"
	checkEntries(t, around(aroundFlask, "card", "", aroundPage, install+independent), raw, open)
	const page = "        return render_template_string(page, q=request.args['q'])\n"
	for name, change := range map[string]string{
		"escaped key":    "globals()['c\\x61rd'] = read()",
		"unknown key":    "globals()[key] = read()",
		"grouped target": "(globals())['card'] = read()",
		"augmented":      "globals()['card'] += read()",
		"delete":         "del globals()['card']",
	} {
		t.Run(name, func(t *testing.T) {
			checkEntries(t, around(aroundFlask+aroundCard+change+"\n", "page", "", page, "wire(card)\n"), open)
		})
	}
	for _, read := range []string{"snapshot = globals()['card']", "snapshot = (globals())['card']", "globals()['other'] = globals()['card']"} {
		checkEntries(t, around(aroundFlask+"card = "+rawText+"\n"+read+"\n", "page", "", page, "wire(card)\n"), raw, open)
	}
}
